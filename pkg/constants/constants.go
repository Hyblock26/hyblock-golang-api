package constants

type CVDField string

const (
	CVDFieldBoth CVDField = ""     // fetch both (e.g. volumeDelta)
	CVDFieldBuy  CVDField = "buy"  // buy volume only
	CVDFieldSell CVDField = "sell" // sell volume only
)

// Orderflow indicators (same as Python COLLECTION / API_COLLECTION).
const (
	IndicatorBotTracker         = "GLB_BT"
	IndicatorSlippage           = "GLB_SLP"
	IndicatorTOC                = "GLB_TCPR"
	IndicatorLimitMarketOrder   = "LM_ORDER"
	IndicatorPDL                = "PDL"
	IndicatorPWL                = "PWL"
	IndicatorPML                = "PML"
	IndicatorBidAsk             = "BID_ASK"
	IndicatorGlobalBidAsk       = "GLB_BIDASK"
	IndicatorTopTraderAcc       = "TOPLSA"
	IndicatorTopTraderPos       = "TOPLSP"
	IndicatorGlobalAccounts     = "GLSA"
	IndicatorNetLongShort       = "GLB_NLS"
	IndicatorTrueRetail         = "BINANCE_RALS"
	IndicatorWhaleRetail        = "BINANCE_RW"
	IndicatorOpenInterest       = "GLB_OI"
	IndicatorLiquidation        = "GLB_LIQ"
	IndicatorLiqLevelsLong      = "LIQ_LLLA"
	IndicatorLiqLevelsShort     = "LIQ_LLSA"
	IndicatorFearGreed          = "FNG"
	IndicatorUserBotRatio       = "UBR"
	IndicatorMarginLendingRatio = "OKX_MLR"
	IndicatorFundingRate        = "GLB_FR"
	IndicatorCVD                = "GLB_CVD"
	IndicatorTrade              = "TRADE"
)

// Depth keys for orderbook (same as Python DEPTH / GLOBAL_ORDERBOOK_DEPTH).
var DepthKeys = map[string]string{
	"quote": "quoteLevel", "full": "fullbook",
	"1": "depth1", "2": "depth2", "5": "depth5", "10": "depth10", "20": "depth20",
}

// Allowed depth values for orderbook (single or "start,end").
var AllowedDepths = []string{"1", "2", "5", "10", "20"}

// DepthKeyToDepthArrayIndex maps orderbook (per-coin) depth key to index in document's $depth array.
// Stored layout: depth = [ depth1, depth2, depth5, depth10, depth20, fullbook ] (each element is [bid, ask]).
// quoteLevel is a separate top-level field (array of 7: bid, ask, bestBidPrice, bestAskPrice, max, count, totalSpread).
var DepthKeyToDepthArrayIndex = map[string]int{
	"depth1": 0, "depth2": 1, "depth5": 2, "depth10": 3, "depth20": 4, "fullbook": 5,
}

// GlobalDepthKeyToDepthArrayIndex maps global orderbook depth key to index in document's $depth array.
// Stored layout: depth = [ default(bid,ask), depth1, depth2_5, depth5, depth10 ] (5 elements; no quoteLevel field).
// Index 0 = default/quote level, 1 = depth1, 2 = depth2_5, 3 = depth5, 4 = depth10. API "depth2" -> index 2.
var GlobalDepthKeyToDepthArrayIndex = map[string]int{
	"quoteLevel": 0, "depth1": 1, "depth2": 2, "depth5": 3, "depth10": 4, "depth20": 4,
}

// Collection names (same as Python COLLECTION).
const (
	CollectionFundingRate        = "global_funding_rate"
	CollectionCVD                = "global_cvd"
	CollectionTrade              = "trade"
	CollectionBotTracker         = "global_trade_bot"
	CollectionSlippage           = "global_slippage"
	CollectionTOC                = "global_transfer_of_contracts"
	CollectionLimitMarketOrder   = "global_limit_market_orders"
	CollectionPreviousLevels     = "previous_levels"
	CollectionOrderbook          = "orderbook"
	CollectionGlobalOrderbook    = "hbc_global_orderbook"
	CollectionTopTradersAcc      = "top_traders_ls_acc"
	CollectionTopTradersPos      = "top_traders_ls_pos"
	CollectionGlobalLongShort    = "global_long_short"
	CollectionGlobalNetLongShort = "global_net_long_short"
	CollectionTrueRetail         = "true_retail"
	CollectionWhaleRetail        = "retail_vs_whale"
	CollectionGlobalOpenInterest = "global_open_interest"
	CollectionGlobalLiquidations = "global_liquidations"
	CollectionLiqLevelsLong      = "liquidation_levels_long"
	CollectionLiqLevelsShort     = "liquidation_levels_short"
	CollectionFearGreed          = "fear_greed"
	CollectionUserBotRatio       = "user_bot_ratio"
	CollectionMarginLendingRatio = "margin_lending_ratio"
)

// Intervals in seconds (same as Python INTERVALS).
var Intervals = map[string]int{
	"1m":  60,
	"5m":  300,
	"15m": 900,
	"1h":  3600,
	"4h":  14400,
	"1d":  86400,
}

// CollectionIntervalFiveMin is the storage interval in seconds for top trader, global accounts, true retail, whale retail (Python: collection_interval_in_second = 300).
const CollectionIntervalFiveMin int64 = 300

// Anchor period seconds (volumeDelta advanceFilter and anchoredCVD anchor). Keys: "1h","4h","1d" and "anchor_1h","anchor_4h","anchor_1d".
var AnchorSeconds = map[string]int64{
	"1h":        3600,
	"4h":        14400,
	"1d":        86400,
	"anchor_1h": 3600,
	"anchor_4h": 14400,
	"anchor_1d": 86400,
}

// BinSize for $dateTrunc: (binSize, unit).
var BinSize = map[string]struct {
	Size int
	Unit string
}{
	"1m":  {1, "minute"},
	"5m":  {5, "minute"},
	"15m": {15, "minute"},
	"1h":  {1, "hour"},
	"4h":  {4, "hour"},
	"1d":  {1, "day"},
}

// Mongo database names.
const (
	DBAnalytics = "ANALYTICS_DATA"
	DBSettings  = "SETTINGS"
)

// Allowed limits (same as Python).
var AllowedLimits = []int{5, 10, 20, 50, 100, 500, 1000}

// Default limit.
const DefaultLimit = 50

// Sort order (same as Python SortType).
const (
	SortAsc  = "asc"
	SortDesc = "desc"
)

// Timeframe values (same as Python Interval).
const (
	Timeframe1m  = "1m"
	Timeframe5m  = "5m"
	Timeframe15m = "15m"
	Timeframe1h  = "1h"
	Timeframe4h  = "4h"
	Timeframe1d  = "1d"
)

// Market types for perp/stable (same as Python MaketTypePerpStable).
const (
	MarketTypeAll        = "all"
	MarketTypePerpStable = "perp_stable"
	MarketTypePerpCoin   = "perp_coin"
)

// Advance filter for funding rate (same as Python AdvanceFilterWithoutAnchor).
const (
	AdvanceFilterNone      = "none"
	AdvanceFilterNormalize = "normalize"
)

// Aggregation type.
const (
	AggregationSum     = "sum"
	AggregationAverage = "average"
)

// Catalog request types for exchange/coin validation (catalog.GetCatalog).
const (
	CatalogTypeFundingRate                       = "fundingRate"
	CatalogTypeOpenInterest                      = "openInterest"
	CatalogTypeOrderflow                         = "orderflow" // CVD, buy/sell volume, volume delta, etc.
	CatalogTypeBuyVolume                         = "buyVolume"
	CatalogTypeSellVolume                        = "sellVolume"
	CatalogTypeVolumeDelta                       = "volumeDelta"
	CatalogTypeVolumeRatio                       = "volumeRatio"
	CatalogTypeAnchoredCVD                       = "anchoredCVD"
	CatalogTypeMarginLendingRatio                = "marginLendingRatio"
	CatalogTypeCVD                               = "cvd"
	CatalogTypeTrade                             = "trade"
	CatalogTypeBotTracker                        = "botTracker"
	CatalogTypeSlippage                          = "slippage"
	CatalogTypeTOC                               = "transferOfContracts"
	CatalogTypeLimitMarketOrder                  = "limitMarketOrder"
	CatalogTypePreviousLevels                    = "previousLevels"
	CatalogTypeOrderbook                         = "orderbook"
	CatalogTypeGlobalOrderbook                   = "globalOrderbook"
	CatalogTypeTopTradersAcc                     = "topTraderAccounts"
	CatalogTypeTopTradersPos                     = "topTradersPos"
	CatalogTypeGlobalLongShort                   = "globalLongShort"
	CatalogTypeGlobalAccounts                    = "globalAccounts"
	CatalogTypeAnchoredGlobalAccounts            = "anchoredGlobalAccounts"
	CatalogTypeAnchoredGlobalAccountsDelta       = "anchoredGlobalAccountsDelta"
	CatalogTypeGlobalNetLongShort                = "netLongShort"
	CatalogTypeTrueRetail                        = "trueRetailLongShort"
	CatalogTypeWhaleRetail                       = "whaleRetailDelta"
	CatalogTypeAnchoredWhaleRetailDelta          = "anchoredWhaleRetailDelta"
	CatalogTypeWhalePositionDominance           = "whalePositionDominance"
	CatalogTypeTraderSentimentGap                = "traderSentimentGap"
	CatalogTypeGlobalOpenInterest                = "globalOpenInterest"
	CatalogTypeGlobalLiquidations                = "globalLiquidations"
	CatalogTypeLiqLevelsLong                     = "liqLevelsLong"
	CatalogTypeLiqLevelsShort                    = "liqLevelsShort"
	CatalogTypeFearGreed                         = "fearGreed"
	CatalogTypeUserBotRatio                      = "userBotRatio"
	CatalogTypeKlines                            = "klines"
	CatalogTypeExchangePremium                   = "exchangePremium"
	CatalogTypeParticipationRatio                = "participationRatio"
	CatalogTypeMarketOrderCount                  = "marketOrderCount"
	CatalogTypeMarketOrderAverageSize            = "marketOrderAverageSize"
	CatalogTypeLimitOrderCount                   = "limitOrderCount"
	CatalogTypeLimitOrderAverageSize             = "limitOrderAverageSize"
	CatalogTypeBuySellTradeCountRatio            = "buySellTradeCountRatio"
	CatalogTypeLimitOrderCountRatio              = "limitOrderCountRatio"
	CatalogTypeMarketOrderCountRatio             = "marketOrderCountRatio"
	CatalogTypeBestBidAsk                        = "bestBidAsk"
	CatalogTypeMarketImbalanceIndex              = "marketImbalanceIndex"
	CatalogTypeGlobalBidAsk                      = "globalBidAsk"
	CatalogTypeGlobalBidAskRatio                 = "globalBidAskRatio"
	CatalogTypeGlobalBidAskDelta                 = "globalBidAskDelta"
	CatalogTypeGlobalBidAskRatioIncreaseDecrease = "globalBidAskRatioIncreaseDecrease"
	CatalogTypeGlobalCombinedBook                = "globalCombinedBook"
	CatalogTypeGlobalBidsIncreaseDecrease        = "globalBidsIncreaseDecrease"
	CatalogTypeGlobalAsksIncreaseDecrease        = "globalAsksIncreaseDecrease"
	CatalogTypeBidAsk                            = "bidAsk"
	CatalogTypeBidAskRatio                       = "bidAskRatio"
	CatalogTypeBidAskDelta                       = "bidAskDelta"
	CatalogTypeBidAskRatioDiff                   = "bidAskRatioDiff"
	CatalogTypeBidsAskSpread                     = "bidsAskSpread"
	CatalogTypeCombinedBook                      = "combinedBook"
	CatalogTypeBidsIncreaseDecrease              = "bidsIncreaseDecrease"
	CatalogTypeAsksIncreaseDecrease              = "asksIncreaseDecrease"
)

// Allowed timeframes for validation (keys from enum).
var AllowedTimeframes = map[string]bool{
	Timeframe1m: true, Timeframe5m: true, Timeframe15m: true,
	Timeframe1h: true, Timeframe4h: true, Timeframe1d: true,
}

// Allowed sort for validation.
var AllowedSort = map[string]bool{SortAsc: true, SortDesc: true}

// Allowed marketTypes for validation.
var AllowedMarketTypesPerpStable = map[string]bool{
	MarketTypeAll: true, MarketTypePerpStable: true, MarketTypePerpCoin: true,
}

// MarketTypeExchanges maps market type (all, perp_stable, perp_coin) to allowed exchange IDs (canonical names). Same as Python MARKET_TYPE.
// Used to default exchanges when exchange param is omitted and to validate that requested exchanges belong to the chosen market type.
var MarketTypeExchanges = map[string]map[string]bool{
	MarketTypeAll: {
		"arkham": true, "arkhamspot": true, "binance": true, "binancecoinmargin": true, "binancespot": true,
		"bitfinex": true, "bitmex": true, "bybit": true, "coinbase": true, "deribit": true,
		"gemini": true, "huobi": true, "okx": true, "okxqtrly": true, "phemex": true,
	},
	MarketTypePerpStable: {
		"arkham": true, "binance": true, "bitfinex": true, "deribit": true, "phemex": true,
	},
	MarketTypePerpCoin: {
		"binancecoinmargin": true, "bitmex": true, "bybit": true, "huobi": true, "okx": true,
	},
}

// Allowed advanceFilter for validation.
var AllowedAdvanceFilterNoneNormalize = map[string]bool{
	AdvanceFilterNone: true, AdvanceFilterNormalize: true,
}

// Trade type for slippage (all, buy, sell).
const (
	TradeTypeAll  = "all"
	TradeTypeBuy  = "buy"
	TradeTypeSell = "sell"
)

// AllowedTradeTypes for slippage validation.
var AllowedTradeTypes = map[string]bool{
	TradeTypeAll: true, TradeTypeBuy: true, TradeTypeSell: true,
}

// Previous level type (metaData.type in previous_levels collection): day (pdLevels), week (pwLevels), month (pmLevels).
const (
	PreviousLevelTypeDay   = "day"
	PreviousLevelTypeWeek  = "week"
	PreviousLevelTypeMonth = "month"
)

// Exchange premium mode (standard = ex1-ex2, percentage = (ex1-ex2)/ex2*100).
const (
	ExchangePremiumModeStandard   = "standard"
	ExchangePremiumModePercentage = "percentage"
)

// Allowed exchange premium modes for validation.
var AllowedExchangePremiumModes = map[string]bool{
	ExchangePremiumModeStandard: true, ExchangePremiumModePercentage: true,
}

// Bucket size ranges for orderflow/CVD (same as Python BUCKET). Key: request param (1-7, all), Value: label for storage.
var BucketLabels = map[string]string{
	"all": "all",
	"1":   "0To100",
	"2":   "100To1k",
	"3":   "1kTo10k",
	"4":   "10kTo100k",
	"5":   "100kTo1M",
	"6":   "1MTo10M",
	"7":   "10MPlus",
}

// AllowedBucketKeys for validation (query param values: 1-7 and all).
var AllowedBucketKeys = map[string]bool{
	"all": true, "1": true, "2": true, "3": true, "4": true, "5": true, "6": true, "7": true,
}

// ExchangeMapping maps canonical (short) exchange name -> display name for API responses (same as Python exchange_mapping).
var ExchangeMapping = map[string]string{
	"arkham":            "arkham_perp_stable",
	"arkhamspot":        "arkham_spot",
	"binancecoinmargin": "binance_perp_coin",
	"binancespot":       "binance_spot",
	"binance":           "binance_perp_stable",
	"bitfinex":          "bitfinex_perp_stable",
	"bitmex":            "bitmex_perp_coin",
	"bybit":             "bybit_perp_coin",
	"coinbase":          "coinbase_spot",
	"deribit":           "deribit_perp_stable",
	"gemini":            "gemini_spot",
	"huobi":             "huobi_perp_coin",
	"okx":               "okx_perp_coin",
	"okxqtrly":          "okx_qtrly",
	"phemex":            "phemex_perp_stable",
}

// ReverseExchangeMapping maps display name -> canonical name for request normalization (same as Python reverse_exchange_mapping).
// Users can send either "binance" or "binance_perp_stable"; both normalize to "binance".
var ReverseExchangeMapping = map[string]string{
	"arkham_perp_stable":   "arkham",
	"arkham_spot":          "arkhamspot",
	"binance_perp_coin":    "binancecoinmargin",
	"binance_spot":         "binancespot",
	"binance_perp_stable":  "binance",
	"bitfinex_perp_stable": "bitfinex",
	"bitmex_perp_coin":     "bitmex",
	"bybit_perp_coin":      "bybit",
	"coinbase_spot":        "coinbase",
	"deribit_perp_stable":  "deribit",
	"gemini_spot":          "gemini",
	"huobi_perp_coin":      "huobi",
	"okx_perp_coin":        "okx",
	"okx_qtrly":            "okxqtrly",
	"phemex_perp_stable":   "phemex",
}

// CoinSymbolMap maps canonical exchange -> (baseasset/coin -> symbol for DB/Redis).
// Same as Python CatalogLoader.cache_coin_symbol_map from products_coin_list (baseasset -> entry.name).
// Binance perp stable uses USDT pairs (btc -> btcusdt); other exchanges may use usd or usdt.
var CoinSymbolMap = map[string]map[string]string{
	"binance":           {"btc": "btcusdt", "eth": "ethusdt", "alt": "altusdt", "aave": "aaveusdt", "aevo": "aevousdt"},
	"binancecoinmargin": {"btc": "btcusd", "eth": "ethusd"},
	"binancespot":       {"btc": "btcusdt", "eth": "ethusdt"},
	"bybit":             {"btc": "btcusdt", "eth": "ethusdt"},
	"bitmex":            {"btc": "xbtusd", "eth": "ethusd"},
	"okx":               {"btc": "btc-usdt-swap", "eth": "eth-usdt-swap"},
	"okxqtrly":          {"btc": "btc-usd-swap", "eth": "eth-usd-swap"},
	"deribit":           {"btc": "btc_perpetual", "eth": "eth_perpetual"},
	"huobi":             {"btc": "btc-usdt", "eth": "eth-usdt"},
	"bitfinex":          {"btc": "btcusdt", "eth": "ethusdt"},
	"arkham":            {"btc": "btcusdt", "eth": "ethusdt"},
	"arkhamspot":        {"btc": "btcusdt", "eth": "ethusdt"},
	"phemex":            {"btc": "btcusdt", "eth": "ethusdt"},
	"coinbase":          {"btc": "btc-usd", "eth": "eth-usd"},
	"gemini":            {"btc": "btcusd", "eth": "ethusd"},
}

// GetSymbol returns the trading symbol for (exchange, coin). Same as Python data_helper.get_symbol:
// uses CatalogLoader.get_coin_symbol_map() (exchange -> baseasset -> name); fallback to coin.
// E.g. binance perp stable: btc -> btcusdt. Accepts display name (e.g. binance_perp_stable); normalizes via ReverseExchangeMapping for lookup.
func GetSymbol(exchange, coin string) string {
	coin = toLower(coin)
	coins, ok := CoinSymbolMap[exchange]
	if !ok {
		return coin
	}
	if sym, ok := coins[coin]; ok {
		return sym
	}
	// Fallback by convention: binance/binancespot/arkham/phemex/bitfinex = USDT; bybit = USDT; bitmex = USD (XBT); etc.
	switch exchange {
	case "binance", "binancespot", "bybit", "arkham", "arkhamspot", "phemex", "bitfinex":
		return coin + "usdt"
	case "binancecoinmargin", "bitmex", "okxqtrly", "coinbase", "gemini":
		return coin + "usd"
	case "huobi":
		return coin + "-usdt"
	case "okx", "deribit":
		// already in map or unknown
	}
	return coin
}

func toLower(s string) string {
	if s == "" {
		return s
	}
	b := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		b[i] = c
	}
	return string(b)
}

// Profiles tool: lookback and profileType (Python LookbackOiProfile, ProfilesType).
var ProfilesLookbacks = []string{"d", "w", "m", "qtr", "y", "1d", "7d", "30d", "90d", "365d"}
var ProfilesTypes = []string{"buySell", "volume", "volumeDelta", "liquidations", "liquidationDelta", "netLongs", "netShorts", "netLongShortDelta", "openInterestDelta", "openPositions"}
var ProfilesPrecision = []string{"0", "1", "2", "3", "4", "5"}

// ProfileType to upstream API name (Python indicator_map in profiles_tool).
var ProfileTypeToAPI = map[string]string{
	"buySell": "buySell", "volume": "volume", "volumeDelta": "volumeDelta",
	"liquidations": "liquidation", "liquidationDelta": "liquidationDelta",
	"netLongs": "netLongs", "netShorts": "netShorts", "netLongShortDelta": "netLongShortDelta",
	"openInterestDelta": "oiDelta", "openPositions": "oiDeltaOpen",
}

// Position heatmap: lookback and graphType (Python lookback_map, indicator_map).
var PositionHeatmapLookbacks = []string{"12h", "1d", "3d", "7d", "1m", "3m", "6m", "1y", "2y"}
var PositionHeatmapGraphTypes = []string{"netLongs", "netShorts", "netLongShortDelta", "openInterest"}

var PositionHeatmapLookbackToAPI = map[string]string{
	"12h": "12_hours", "1d": "1_day", "3d": "3_days", "7d": "7_days",
	"1m": "1_month", "3m": "3_months", "6m": "6_months", "1y": "1_year", "2y": "2_year",
}
var PositionHeatmapGraphTypeToAPI = map[string]string{
	"netLongs": "net_longs", "netShorts": "net_shorts",
	"netLongShortDelta": "long_short_delta", "openInterest": "open_interest",
}
