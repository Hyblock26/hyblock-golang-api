package catalog

import (
	"context"
	"strings"
	"sync"

	"bitbucket.org/hyblock/go-api/pkg/constants"
	"bitbucket.org/hyblock/go-api/pkg/logger"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

const (
	dbSettings          = "SETTINGS"
	colProfessionalAPIs = "professional_apis"
	colProductsCoinList = "products_coin_list"
	mapKeyCoinDetails   = "coin_details"
	mapKeyOIProfile     = "oiprofile"
)

// Loader holds catalog and coin symbol map loaded from DB (same as Python CatalogLoader).
type Loader struct {
	mu            sync.RWMutex
	catalog       map[string]map[string]map[string]bool // requestType -> exchange -> set of coins (baseasset lower)
	coinSymbolMap map[string]map[string]string          // exchange -> baseasset -> symbol
	loaded        bool
}

// NewLoader returns a new Loader (call Load to populate from DB).
func NewLoader() *Loader {
	return &Loader{
		catalog:       make(map[string]map[string]map[string]bool),
		coinSymbolMap: make(map[string]map[string]string),
	}
}

// professionalAPI doc from SETTINGS.professional_apis (minimal fields we need).
type professionalAPIDoc struct {
	ID                string                 `bson:"_id"`
	MapKey            string                 `bson:"map_key"`
	SupportedExchange []string               `bson:"supported_exchange"`
	LimitedCoins      map[string]interface{} `bson:"limited_coins"`
}

// productsCoinList doc: _id ("coin_details"|"oiprofile"). coin_details has exchange keys with array of {baseasset, name, mainchartlisting}; oiprofile has "precision" with exchange -> list of coin symbols.

// Load fetches professional_apis and products_coin_list from Mongo and populates the cache (same as Python lifespan + load_catalog).
// db should be the SETTINGS database (e.g. mongoClient.DB("SETTINGS")).
func (l *Loader) Load(ctx context.Context, db *mongo.Database) error {
	apisCol := db.Collection(colProfessionalAPIs)
	coinsCol := db.Collection(colProductsCoinList)

	// Fetch APIs with map_key coin_details or oiprofile (same as Python path_list).
	cursor, err := apisCol.Find(ctx, bson.M{"map_key": bson.M{"$in": []string{mapKeyCoinDetails, mapKeyOIProfile}}})
	if err != nil {
		return err
	}
	defer cursor.Close(ctx)

	var pathList []professionalAPIDoc
	if err := cursor.All(ctx, &pathList); err != nil {
		return err
	}

	// Pre-load coin_config for coin_details and oiprofile (same as Python coin_config).
	coinConfig := make(map[string]bson.M)
	for _, id := range []string{mapKeyCoinDetails, mapKeyOIProfile} {
		var doc bson.M
		err := coinsCol.FindOne(ctx, bson.M{"_id": id}).Decode(&doc)
		if err != nil {
			if err == mongo.ErrNoDocuments {
				continue
			}
			return err
		}
		coinConfig[id] = doc
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	for _, path := range pathList {
		requestType := path.ID
		exchangeInfo := path
		coinMapKey := exchangeInfo.MapKey

		configDoc := coinConfig[coinMapKey]
		if configDoc == nil {
			l.catalog[requestType] = map[string]map[string]bool{}
			continue
		}

		supportedExchanges := exchangeInfo.SupportedExchange
		if supportedExchanges == nil {
			supportedExchanges = []string{}
		}

		catalog := make(map[string]map[string]bool)
		coinSymbolMap := make(map[string]map[string]string)

		if coinMapKey == mapKeyCoinDetails {
			for _, exchange := range supportedExchanges {
				exchangeKey := strings.ToLower(strings.ReplaceAll(exchange, "_", ""))
				catalog[exchangeKey] = make(map[string]bool)
				coinSymbolMap[exchangeKey] = make(map[string]string)

				exchangeData, ok := configDoc[exchangeKey].(bson.A)
				if !ok {
					continue
				}
				for _, item := range exchangeData {
					entry, _ := item.(bson.M)
					if entry == nil {
						continue
					}
					baseasset, _ := entry["baseasset"].(string)
					name, _ := entry["name"].(string)
					mainchart, _ := entry["mainchartlisting"].(string)
					if mainchart == "" {
						mainchart = "true"
					}
					if baseasset == "" {
						continue
					}
					baseasset = strings.ToLower(baseasset)
					if mainchart != "false" {
						catalog[exchangeKey][baseasset] = true
						if name != "" {
							coinSymbolMap[exchangeKey][baseasset] = strings.ToLower(name)
						}
					}
				}
			}
		} else if coinMapKey == mapKeyOIProfile {
			precision, _ := configDoc["precision"].(bson.M)
			if precision != nil {
				for _, exchange := range supportedExchanges {
					exchangeKey := strings.ToLower(strings.ReplaceAll(exchange, "_", ""))
					catalog[exchangeKey] = make(map[string]bool)
					coinsRaw, ok := precision[exchangeKey]
					if !ok {
						continue
					}
					coinsArr, ok := coinsRaw.(bson.A)
					if !ok {
						continue
					}
					for _, c := range coinsArr {
						coinStr, ok := c.(string)
						if !ok {
							continue
						}
						coinStr = strings.ToLower(coinStr)
						coinStr = strings.ReplaceAll(coinStr, "usdt", "")
						coinStr = strings.ReplaceAll(coinStr, "usd", "")
						catalog[exchangeKey][coinStr] = true
					}
				}
			}
		}

		// Merge limited_coins (same as Python).
		for key, value := range exchangeInfo.LimitedCoins {
			keyLower := strings.ToLower(strings.ReplaceAll(key, "_", ""))
			if catalog[keyLower] == nil {
				catalog[keyLower] = make(map[string]bool)
			}
			if list, ok := value.(bson.A); ok {
				for _, entry := range list {
					if m, ok := entry.(bson.M); ok {
						if baseasset, ok := m["baseasset"].(string); ok && baseasset != "" {
							catalog[keyLower][strings.ToLower(baseasset)] = true
						}
					}
				}
			}
		}

		l.catalog[requestType] = catalog
		// Merge coin symbol map only for coin_details (Python builds cache_coin_symbol_map only there).
		for ex, m := range coinSymbolMap {
			if l.coinSymbolMap[ex] == nil {
				l.coinSymbolMap[ex] = make(map[string]string)
			}
			for k, v := range m {
				l.coinSymbolMap[ex][k] = v
			}
		}
	}

	l.loaded = true
	logger.Info("catalog loaded from database")
	return nil
}

// GetCatalog returns exchange -> set of coins for the request type. Falls back to constants.CatalogCoins if not loaded or missing.
func (l *Loader) GetCatalog(requestType string) map[string]map[string]bool {
	l.mu.RLock()
	defer l.mu.RUnlock()
	if l.loaded {
		if c, ok := l.catalog[requestType]; ok && len(c) > 0 {
			return c
		}
	}
	return constants.CatalogCoins
}

// GetCoinSymbolMap returns exchange -> baseasset -> symbol. Falls back to constants.CoinSymbolMap if not loaded.
func (l *Loader) GetCoinSymbolMap() map[string]map[string]string {
	l.mu.RLock()
	defer l.mu.RUnlock()
	if l.loaded && len(l.coinSymbolMap) > 0 {
		return l.coinSymbolMap
	}
	return constants.CoinSymbolMap
}

// GetSymbol returns the trading symbol for (exchange, coin). Uses loaded map or constants.GetSymbol.
func (l *Loader) GetSymbol(exchange, coin string) string {
	coin = toLower(coin)
	l.mu.RLock()
	mp := l.coinSymbolMap[exchange]
	l.mu.RUnlock()
	if mp != nil {
		if sym, ok := mp[coin]; ok {
			return sym
		}
	}
	return constants.GetSymbol(exchange, coin)
}

// Loaded reports whether the catalog was loaded from DB.
func (l *Loader) Loaded() bool {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.loaded
}

func toLower(s string) string {
	if s == "" {
		return s
	}
	return strings.ToLower(s)
}

// Default loader used by package-level GetCatalog / GetCoinSymbolMap (set by server at startup).
var (
	defaultLoader   *Loader
	defaultLoaderMu sync.RWMutex
)

// SetDefaultLoader sets the loader used by GetCatalog and GetCoinSymbolMap (call after Load).
func SetDefaultLoader(l *Loader) {
	defaultLoaderMu.Lock()
	defer defaultLoaderMu.Unlock()
	defaultLoader = l
}

// GetCatalog returns catalog for requestType using the default loader if set, else constants.CatalogCoins.
// Used by validators without passing Deps (e.g. ValidateIndicatorQuery).
func GetCatalog(requestType string) map[string]map[string]bool {
	defaultLoaderMu.RLock()
	l := defaultLoader
	defaultLoaderMu.RUnlock()
	if l != nil {
		return l.GetCatalog(requestType)
	}
	return constants.CatalogCoins
}

// GetCoinSymbolMap returns exchange -> baseasset -> symbol using default loader if set, else constants.CoinSymbolMap.
func GetCoinSymbolMap() map[string]map[string]string {
	defaultLoaderMu.RLock()
	l := defaultLoader
	defaultLoaderMu.RUnlock()
	if l != nil {
		return l.GetCoinSymbolMap()
	}
	return constants.CoinSymbolMap
}
