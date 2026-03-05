package catalog

import (
	"context"
	"fmt"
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
	leaderboardUser     = "leaderboard"
	wbtcMember          = "members"
)

// Loader holds catalog and coin symbol map loaded from DB (same as Python CatalogLoader).
type Loader struct {
	mu            sync.RWMutex
	catalog       map[string]map[string]map[string]bool // requestType -> exchange -> set of coins (baseasset lower)
	coinSymbolMap map[string]map[string]string          // exchange -> baseasset -> symbol                    // leaderboard users
	loaded        bool
}

type LeaderboardLoader struct {
	mu      sync.RWMutex
	userMap map[string]bool
	loaded  bool
}

type WbtcMintBurnLoader struct {
	mu        sync.RWMutex
	memberMap map[string]bool
	loaded    bool
}

// NewLoader returns a new Loader (call Load to populate from DB).
func NewLoader() *Loader {
	return &Loader{
		catalog:       make(map[string]map[string]map[string]bool),
		coinSymbolMap: make(map[string]map[string]string),
	}
}

func NewLeaderboardLoader() *LeaderboardLoader {
	return &LeaderboardLoader{
		userMap: make(map[string]bool),
	}
}

func NewWbtcMintBurnLoader() *WbtcMintBurnLoader {
	return &WbtcMintBurnLoader{
		memberMap: make(map[string]bool),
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

		// canonicalKeyForCatalog maps display name (e.g. binance_perp_stable) to canonical (e.g. binance) so catalog keys match validator/service usage.
		canonicalKeyForCatalog := func(display string) string {
			displayLower := strings.ToLower(display)
			if c, ok := constants.ReverseExchangeMapping[displayLower]; ok {
				return c
			}
			return strings.ToLower(strings.ReplaceAll(display, "_", ""))
		}

		if coinMapKey == mapKeyCoinDetails {
			for _, exchange := range supportedExchanges {
				exchangeKey := strings.ToLower(strings.ReplaceAll(exchange, "_", ""))
				canonicalKey := canonicalKeyForCatalog(exchange)
				if catalog[canonicalKey] == nil {
					catalog[canonicalKey] = make(map[string]bool)
					coinSymbolMap[canonicalKey] = make(map[string]string)
				}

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
						catalog[canonicalKey][baseasset] = true
						if name != "" {
							coinSymbolMap[canonicalKey][baseasset] = strings.ToLower(name)
						}
					}
				}
			}
		} else if coinMapKey == mapKeyOIProfile {
			precision, _ := configDoc["precision"].(bson.M)
			if precision != nil {
				for _, exchange := range supportedExchanges {
					exchangeKey := strings.ToLower(strings.ReplaceAll(exchange, "_", ""))
					canonicalKey := canonicalKeyForCatalog(exchange)
					if catalog[canonicalKey] == nil {
						catalog[canonicalKey] = make(map[string]bool)
					}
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
						catalog[canonicalKey][coinStr] = true
					}
				}
			}
		}

		// Merge limited_coins (same as Python).
		for key, value := range exchangeInfo.LimitedCoins {
			canonicalKey := canonicalKeyForCatalog(key)
			if catalog[canonicalKey] == nil {
				catalog[canonicalKey] = make(map[string]bool)
			}
			if list, ok := value.(bson.A); ok {
				for _, entry := range list {
					if m, ok := entry.(bson.M); ok {
						if baseasset, ok := m["baseasset"].(string); ok && baseasset != "" {
							catalog[canonicalKey][strings.ToLower(baseasset)] = true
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

// Load fetches leaderboard users from ANALYTICS DB.
func (l *LeaderboardLoader) Load(ctx context.Context, db *mongo.Database) error {

	col := db.Collection(leaderboardUser)

	pipeline := mongo.Pipeline{
		{{Key: "$unwind", Value: "$b"}},
		{{
			Key: "$group",
			Value: bson.M{
				"_id": nil,
				"name": bson.M{
					"$addToSet": bson.M{
						"$arrayElemAt": bson.A{"$b", 2},
					},
				},
			},
		}},
		{{Key: "$project", Value: bson.M{"_id": 0, "name": 1}}},
	}
	cursor, err := col.Aggregate(ctx, pipeline)
	if err != nil {
		return err
	}
	defer cursor.Close(ctx)

	var result []struct {
		Name []string `bson:"name"`
	}

	if err := cursor.All(ctx, &result); err != nil {
		return err
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	for k := range l.userMap {
		delete(l.userMap, k)
	}

	if len(result) > 0 {
		for _, user := range result[0].Name {
			if user != "" {
				l.userMap[strings.ToLower(user)] = true
			}
		}
	}
	l.loaded = true
	logger.Info("leaderboard users loaded from ANALYTICS DB")

	return nil
}

// Load fetches wbtc member from WBTC DB.
func (l *WbtcMintBurnLoader) Load(ctx context.Context, db *mongo.Database) error {

	col := db.Collection(wbtcMember)
	fmt.Println("collection: ", col)
	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{
			"name": bson.M{"$ne": "Unknown"},
		}}},
		{{Key: "$group", Value: bson.M{
			"name": "$name",
		}}},
		{{Key: "$sort", Value: bson.M{
			"name": 1,
		}}},
	}
	cursor, err := col.Aggregate(ctx, pipeline)
	if err != nil {
		return err
	}
	defer cursor.Close(ctx)

	var result []struct {
		Name []string `bson:"name"`
	}

	if err := cursor.All(ctx, &result); err != nil {
		return err
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	for k := range l.memberMap {
		delete(l.memberMap, k)
	}

	if len(result) > 0 {
		for _, member := range result[0].Name {
			if member != "" {
				l.memberMap[strings.ToLower(member)] = true
			}
		}
	}
	fmt.Println("loaded wbtc members from WBTC DB with count", len(l.memberMap), "members", l.memberMap)
	l.loaded = true
	logger.Info("wbtc members loaded from WBTC DB")

	return nil
}

// GetAll returns cached leaderboard users.
func (l *LeaderboardLoader) GetAll() map[string]bool {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.userMap
}

// Exists checks if user exists in leaderboard.
func (l *LeaderboardLoader) Exists(user string) bool {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.userMap[strings.ToLower(user)]
}

// Loaded reports if data is loaded.
func (l *LeaderboardLoader) Loaded() bool {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.loaded
}

// GetAll returns cached wbtc members.
func (l *WbtcMintBurnLoader) GetAll() map[string]bool {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.memberMap
}

// Exists checks if user exists in wbtc members.
func (l *WbtcMintBurnLoader) Exists(member string) bool {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.memberMap[strings.ToLower(member)]
}

// Loaded reports if data is loaded.
func (l *WbtcMintBurnLoader) Loaded() bool {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.loaded
}

// GetCatalog returns exchange -> set of coins for the request type. Returns only DB-loaded data; empty if not loaded or missing type.
func (l *Loader) GetCatalog(requestType string) map[string]map[string]bool {
	l.mu.RLock()
	defer l.mu.RUnlock()
	if c, ok := l.catalog[requestType]; ok {
		return c
	}
	return nil
}

// GetCoinSymbolMap returns exchange -> baseasset -> symbol from DB. Returns nil if not loaded.
func (l *Loader) GetCoinSymbolMap() map[string]map[string]string {
	l.mu.RLock()
	defer l.mu.RUnlock()
	if !l.loaded || len(l.coinSymbolMap) == 0 {
		return nil
	}
	// fmt.Println("returning coinSymbolMap with exchanges", len(l.coinSymbolMap), l.coinSymbolMap)
	return l.coinSymbolMap
}

// GetSymbol returns the trading symbol for (exchange, coin) from DB-loaded map. Returns coin when not found.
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
	return coin
}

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

// GetCatalog returns catalog for requestType from the default loader (DB only). Nil/empty when not loaded or missing type.
func GetCatalog(requestType string) map[string]map[string]bool {
	defaultLoaderMu.RLock()
	l := defaultLoader
	defaultLoaderMu.RUnlock()
	if l != nil {
		return l.GetCatalog(requestType)
	}
	return nil
}

// GetCoinSymbolMap returns exchange -> baseasset -> symbol from default loader (DB only). Nil when not loaded.
func GetCoinSymbolMap() map[string]map[string]string {
	defaultLoaderMu.RLock()
	l := defaultLoader
	defaultLoaderMu.RUnlock()
	if l != nil {
		return l.GetCoinSymbolMap()
	}
	return nil
}

// GetSymbol returns the trading symbol for (exchange, coin). Uses DB-loaded map from default loader when set; otherwise falls back to constants.GetSymbol (hardcoded map). Prefer this over constants.GetSymbol so DB catalog is the source of truth at runtime.
func GetSymbol(exchange, coin string) string {
	defaultLoaderMu.RLock()
	l := defaultLoader
	defaultLoaderMu.RUnlock()
	if l != nil {
		return l.GetSymbol(exchange, coin)
	}
	return coin
}

var (
	defaultLeaderboardLoader   *LeaderboardLoader
	defaultLeaderboardLoaderMu sync.RWMutex
)

func SetDefaultLeaderboardLoader(l *LeaderboardLoader) {
	defaultLeaderboardLoaderMu.Lock()
	defer defaultLeaderboardLoaderMu.Unlock()
	defaultLeaderboardLoader = l
}

func GetLeaderboardUsers() map[string]bool {
	defaultLeaderboardLoaderMu.RLock()
	l := defaultLeaderboardLoader
	defaultLeaderboardLoaderMu.RUnlock()
	if l != nil {
		return l.GetAll()
	}
	return nil
}

func IsLeaderboardUser(user string) bool {
	defaultLeaderboardLoaderMu.RLock()
	l := defaultLeaderboardLoader
	defaultLeaderboardLoaderMu.RUnlock()
	if l != nil {
		return l.Exists(user)
	}
	return false
}

var (
	defaultWbtcMintBurnLoader   *WbtcMintBurnLoader
	defaultWbtcMintBurnLoaderMu sync.RWMutex
)

func SetDefaultWbtcMintBurnLoader(l *WbtcMintBurnLoader) {
	defaultWbtcMintBurnLoaderMu.Lock()
	defer defaultWbtcMintBurnLoaderMu.Unlock()
	defaultWbtcMintBurnLoader = l
}

func GetWbtcMintBurnMember() map[string]bool {
	defaultWbtcMintBurnLoaderMu.RLock()
	l := defaultWbtcMintBurnLoader
	defaultWbtcMintBurnLoaderMu.RUnlock()
	if l != nil {
		return l.GetAll()
	}
	return nil
}

func IsWbtcMintBurnUser(member string) bool {
	defaultWbtcMintBurnLoaderMu.RLock()
	l := defaultWbtcMintBurnLoader
	defaultWbtcMintBurnLoaderMu.RUnlock()
	if l != nil {
		return l.Exists(member)
	}
	return false
}
