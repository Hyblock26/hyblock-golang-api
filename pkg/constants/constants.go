package constants

import (
	"strconv"
	"strings"
	"time"
)

type CVDField string

const (
	CVDFieldBoth CVDField = ""     // fetch both (e.g. volumeDelta)
	CVDFieldBuy  CVDField = "buy"  // buy volume only
	CVDFieldSell CVDField = "sell" // sell volume only
)

// Orderflow indicators (same as Python COLLECTION / API_COLLECTION).
const (
	IndicatorBotTracker             = "GLB_BT"
	IndicatorSlippage               = "GLB_SLP"
	IndicatorTOC                    = "GLB_TCPR"
	IndicatorLimitMarketOrder       = "LM_ORDER"
	IndicatorPDL                    = "PDL"
	IndicatorPWL                    = "PWL"
	IndicatorPML                    = "PML"
	IndicatorBidAsk                 = "BID_ASK"
	IndicatorGlobalBidAsk           = "GLB_BIDASK"
	IndicatorTopTraderAcc           = "TOPLSA"
	IndicatorTopTraderPos           = "TOPLSP"
	IndicatorGlobalAccounts         = "GLSA"
	IndicatorNetLongShort           = "GLB_NLS"
	IndicatorTrueRetail             = "BINANCE_RALS"
	IndicatorWhaleRetail            = "BINANCE_RW"
	IndicatorOpenInterest           = "GLB_OI"
	IndicatorFundingRate            = "GLB_FR"
	IndicatorCVD                    = "GLB_CVD"
	IndicatorTrade                  = "TRADE"
	IndicatorVolitility             = "BVOL_DVOL"
	IndicatorMarginLendingRatio     = "OKX_MLR"
	IndicatorFearAndGreed           = "FNG"
	IndicatorUserBotRatio           = "UBR"
	IndicatorStableCoinPremium      = "P2P_PREMIUM"
	IndicatorLeaderboard            = "LDR_NOTIONAL"
	IndicatorWbtc                   = "WBTC"
	IndicatorLiquidation            = "GLB_LIQ"
	IndicatorAvgLvgUsed             = "OKX_TTALU"
	IndicatorAvgLvgDelta            = "OKX_TTALD"
	IndicatorTypeMarginUsed         = "OKX_TTMG"
	IndicatorTypeMarginUsedDelta    = "OKX_TTMD"
	IndicatorTypeLiqLevelLong       = "LIQ_LLLA"
	IndicatorTypeLiqLevelShort      = "LIQ_LLSA"
	IndicatorTypeLiquidationHeatmap = "TRADE"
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
	CollectionVolatility         = "volatility"
	CollectionMarginLendingRatio = "margin_lending_ratio"
	CollectionFearAndGreed       = "fear_greed"
	CollectionUserBotRatio       = "user_bot_ratio"
	CollectionStableCoinPremium  = "p2p_premium"
	CollectionLeaderboard        = "leaderboard"
	CollectionWbtcMintBurn       = "orders"
	CollectionLiquidation        = "global_liquidations"
	CollectionAverageLeverage    = "top_traders_avg_leverage_used"
	CollectionLiqLevelLong       = "liquidation_levels_long"
	CollectionLiqLevelShort      = "liquidation_levels_short"
	CollectionLiquidationHeatmap = "trade"
)

// IntervalDurations is the source of truth for timeframe → bucket duration. Use this for time arithmetic.
var IntervalDurations = map[string]time.Duration{
	"1m":  time.Minute,
	"5m":  5 * time.Minute,
	"15m": 15 * time.Minute,
	"1h":  time.Hour,
	"4h":  4 * time.Hour,
	"1d":  24 * time.Hour,
}

// IntervalDuration returns interval as time.Duration for the given timeframe. Use for time arithmetic. Default 1m if unknown.
func IntervalDuration(timeframe string) time.Duration {
	if d, ok := IntervalDurations[timeframe]; ok {
		return d
	}
	return time.Minute
}

// IntervalSeconds returns interval in seconds for the given timeframe. Use when int64 seconds are required (params, mongo). Default 60 if unknown.
func IntervalSeconds(timeframe string) int64 {
	return int64(IntervalDuration(timeframe).Seconds())
}

func CollectionOneHour(collection string, timeframe string) string {
	if timeframe == "1h" || timeframe == "4h" || timeframe == "1d" {
		return collection + "_1h"
	}
	return collection
}

// CollectionIntervalFiveMin is the storage interval in seconds for top trader, global accounts, true retail, whale retail (Python: collection_interval_in_second = 300).
const CollectionIntervalFiveMin int64 = 300

// AnchorDurations is the source of truth for anchor/advanceFilter keys → duration. Use this for time arithmetic.
var AnchorDurations = map[string]time.Duration{
	"1h":        time.Hour,
	"4h":        4 * time.Hour,
	"1d":        24 * time.Hour,
	"anchor_1h": time.Hour,
	"anchor_4h": 4 * time.Hour,
	"anchor_1d": 24 * time.Hour,
}

// AnchorSeconds returns anchor period in seconds for the given key. Use when int64 seconds are required. ok is false if key is unknown.
func AnchorSeconds(key string) (int64, bool) {
	d, ok := AnchorDurations[key]
	if !ok {
		return 0, false
	}
	return int64(d.Seconds()), true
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
	DBWbtc      = "WBTC"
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

const (
	MarketTypeAll        = "all"
	MarketTypeSpot       = "spot"
	MarketTypePerpetuals = "perpetuals"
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
	CatalogTypeBuyVolume                         = "buyVolume"
	CatalogTypeSellVolume                        = "sellVolume"
	CatalogTypeVolumeDelta                       = "volumeDelta"
	CatalogTypeVolumeRatio                       = "volumeRatio"
	CatalogTypeAnchoredCVD                       = "anchoredCVD"
	CatalogTypeBotTracker                        = "botTracker"
	CatalogTypeSlippage                          = "slippage"
	CatalogTypeTOC                               = "transferOfContracts"
	CatalogTypeLimitMarketOrder                  = "limitMarketOrder"
	CatalogTypePreviousDayLevels                 = "pdLevels"
	CatalogTypePreviousWeekLevels                = "pwLevels"
	CatalogTypePreviousMonthLevels               = "pmLevels"
	CatalogTypeTopTradersAcc                     = "topTraderAccounts"
	CatalogTypeTopTradersPos                     = "topTraderPositions"
	CatalogTypeAnchoredTopTradersAcc             = "anchoredTopTraderAccounts"
	CatalogTypeAnchoredTopTradersPos             = "anchoredTopTraderPositions"
	CatalogTypeGlobalAccounts                    = "globalAccounts"
	CatalogTypeAnchoredGlobalAccounts            = "anchoredGlobalAccounts"
	CatalogTypeGlobalNetLongShort                = "netLongShort"
	CatalogTypeGlobalNetLongShortDelta           = "netLongShortDelta"
	CatalogTypeAnchoredCLSD                      = "anchoredCLSD"
	CatalogTypeAnchoredCLS                       = "anchoredCLS"
	CatalogTypeTrueRetail                        = "trueRetailLongShort"
	CatalogTypeWhaleRetail                       = "whaleRetailDelta"
	CatalogTypeAnchoredWhaleRetailDelta          = "anchoredWhaleRetailDelta"
	CatalogTypeWhalePositionDominance            = "whalePositionDominance"
	CatalogTypeTraderSentimentGap                = "traderSentimentGap"
	CatalogTypeGlobalOpenInterest                = "openInterest"
	CatalogTypeAnchoredOpenInterest              = "anchoredOIDelta"
	CatalogTypeOpenInterestDelta                 = "openInterestDelta"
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
	CatalogTypeBvol                              = "bvol"
	CatalogTypeDvol                              = "dvol"
	CatalogTypeMarginLendingRatio                = "marginLendingRatio"
	CatalogTypeFearAndGreed                      = "fearAndGreed"
	CatalogTypeUserBotRatio                      = "userBotRatio"
	CatalogTypeStableCoinPremium                 = "stablecoinPremiumP2P"
	CatalogTypeLeaderboardNotional               = "leaderboardNotionalProfit"
	CatalogTypeLeaderboardROE                    = "leaderboardROEProfit"
	CatalogTypeWbtc                              = "wbtcMintBurn"
	CatalogTypeLiquidation                       = "liquidation"
	CatalogTypeAvgLvgUsed                        = "averageLeverageUsed"
	CatalogTypeAvgLvgDelta                       = "averageLeverageDelta"
	CatalogTypeTopTraderMarginUsed               = "topTraderMarginUsed"
	CatalogTypeMarginUsedDelta                   = "topTraderMarginUsedDelta"
	CatalogTypeLiqLevelCount                     = "liqLevelsCount"
	CatalogTypeLiqLevelSize                      = "liqLevelsSize"
	CatalogTypeAnchoredLiqLevelCount             = "anchoredLiqLevelsCount"
	CatalogTypeAnchoredLiqLevelSize              = "anchoredLiqLevelsSize"
	CatalogTypeLiquidationHeatmap                = "liquidationHeatmap"
	CatalogTypeLiquidationLevelTV                = "liquidationLevelsTV"
)

// Allowed timeframes for validation (keys from enum).
var AllowedTimeframes = map[string]bool{
	Timeframe1m: true, Timeframe5m: true, Timeframe15m: true,
	Timeframe1h: true, Timeframe4h: true, Timeframe1d: true,
}

// Allowed sort for validation.
var AllowedSort = map[string]bool{SortAsc: true, SortDesc: true}

// Endpoint-wise marketTypes (Python: MarketTypesRequestModel = all, spot, perpetuals; MarketTypesPerpStableRequestModel = all, perp_stable, perp_coin).
// General (all, spot, perpetuals): orderbook, globalOrderbook, slippage, botTracker, buyVolume, sellVolume, volumeDelta, volumeRatio, anchoredCVD, limitMarketOrder, buySellTradeCountRatio, marketOrderCount, etc.
// Perp-only (all, perp_stable, perp_coin): fundingRate, openInterest, openInterestDelta, anchoredOIDelta, netLongShort, anchoredNetLongShort, transferOfContracts, participationRatio.
var AllowedMarketTypesPerpStable = map[string]bool{
	MarketTypeAll: true, MarketTypePerpStable: true, MarketTypePerpCoin: true,
}

var AllowedMarketTypesGeneral = map[string]bool{
	MarketTypeAll: true, MarketTypeSpot: true, MarketTypePerpetuals: true,
}

// MarketTypeExchanges maps market type to allowed exchange IDs (canonical names). Same as Python MARKET_TYPE.
// Keys: all, spot, perpetuals, perp_stable, perp_coin (professional-api-v2 src/app/core/constants.py).
var MarketTypeExchanges = map[string]map[string]bool{
	MarketTypeAll: {
		"arkham": true, "arkhamspot": true, "binance": true, "binancecoinmargin": true, "binancespot": true,
		"bitfinex": true, "bitmex": true, "bybit": true, "coinbase": true, "deribit": true,
		"gemini": true, "huobi": true, "okx": true, "okxqtrly": true, "phemex": true, "okxspot": true, "okxstable": true, "bybitspot": true, "bybitstable": true, "bitgetspot": true, "coinbaseadvancedspot": true, "coinbaseadvancedperpetuals": true, "bitget": true, "bitgetcoinmargin": true,
	},
	MarketTypeSpot: {
		"arkhamspot": true, "binancespot": true, "coinbase": true, "gemini": true, "bybitspot": true, "bitgetspot": true, "coinbaseadvancedspot": true,
	},
	MarketTypePerpetuals: {
		"arkham": true, "binance": true, "binancecoinmargin": true, "bitfinex": true, "bitmex": true,
		"bybit": true, "deribit": true, "huobi": true, "okx": true, "phemex": true, "coinbaseadvancedperpetuals": true, "bybitstable": true, "bitgetcoinmargin": true, "okxstable": true, "bitget": true,
	},
	MarketTypePerpStable: {
		"arkham": true, "binance": true, "bitfinex": true, "deribit": true, "phemex": true, "bybitstable": true, "bitget": true, "okxstable": true,
	},
	MarketTypePerpCoin: {
		"binancecoinmargin": true, "bitmex": true, "bybit": true, "huobi": true, "okx": true, "bitgetcoinmargin": true,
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
	"arkham":                     "arkham_perp_stable",
	"arkhamspot":                 "arkham_spot",
	"binancecoinmargin":          "binance_perp_coin",
	"binancespot":                "binance_spot",
	"binance":                    "binance_perp_stable",
	"bitfinex":                   "bitfinex_perp_stable",
	"bitmex":                     "bitmex_perp_coin",
	"bybit":                      "bybit_perp_coin",
	"coinbase":                   "coinbase_spot",
	"deribit":                    "deribit_perp_stable",
	"gemini":                     "gemini_spot",
	"huobi":                      "huobi_perp_coin",
	"okx":                        "okx_perp_coin",
	"okxqtrly":                   "okx_qtrly",
	"phemex":                     "phemex_perp_stable",
	"bybitspot":                  "bybit_spot",
	"bybitstable":                "bybit_perp_stable",
	"bitgetspot":                 "bitget_spot",
	"coinbaseadvancedspot":       "coinbaseadvanced_spot",
	"okxspot":                    "okx_spot",
	"okxstable":                  "okx_perp_stable",
	"bitget":                     "bitget_perp_stable",
	"bitgetcoinmargin":           "bitget_perp_coin",
	"coinbaseadvancedperpetuals": "coinbaseadvanced_perp_stable",
}

// ReverseExchangeMapping maps display name -> canonical name for request normalization (same as Python reverse_exchange_mapping).
// Users can send either "binance" or "binance_perp_stable"; both normalize to "binance".
var ReverseExchangeMapping = map[string]string{
	"arkham_perp_stable":           "arkham",
	"arkham_spot":                  "arkhamspot",
	"binance_perp_coin":            "binancecoinmargin",
	"binance_spot":                 "binancespot",
	"binance_perp_stable":          "binance",
	"bitfinex_perp_stable":         "bitfinex",
	"bitmex_perp_coin":             "bitmex",
	"bybit_perp_coin":              "bybit",
	"coinbase_spot":                "coinbase",
	"deribit_perp_stable":          "deribit",
	"gemini_spot":                  "gemini",
	"huobi_perp_coin":              "huobi",
	"okx_perp_coin":                "okx",
	"okx_qtrly":                    "okxqtrly",
	"phemex_perp_stable":           "phemex",
	"bybit_spot":                   "bybitspot",
	"bybit_perp_stable":            "bybitstable",
	"bitget_spot":                  "bitgetspot",
	"coinbaseadvanced_spot":        "coinbaseadvancedspot",
	"okx_spot":                     "okxspot",
	"okx_perp_stable":              "okxstable",
	"bitget_perp_stable":           "bitget",
	"bitget_perp_coin":             "bitgetcoinmargin",
	"coinbaseadvanced_perp_stable": "coinbaseadvancedperpetuals",
}

var LookbackMapper = map[string]string{
	"1d":   "5m",
	"1m":   "15m",
	"3m":   "1h",
	"6m":   "4h",
	"1y":   "1d",
	"2y":   "1d",
	"1mth": "15m",
	"3mth": "1h",
	"6mth": "4h",
	"7d":   "5m",
	"3d":   "5m",
	"12h":  "1m",
	"1yr":  "1d",
	"2yr":  "1d",
}

var ValidLeverage = map[string]bool{
	"l1": true,
	"l2": true,
	"l3": true,
	"l4": true,
	"l5": true,
}

var AllowedLookbacks = map[string]bool{
	"12h": true,
	"1d":  true,
	"3d":  true,
	"7d":  true,
	"1m":  true,
	"3m":  true,
	"6m":  true,
	"1y":  true,
	"2y":  true,
}
var Intervals = map[string]int64{
	"1m":  60,
	"5m":  300,
	"15m": 900,
	"1h":  3600,
	"4h":  14400,
	"1d":  86400,
}

var BucketMapping = map[string]string{
	"1m":  "bucket_size_1",
	"5m":  "bucket_size_5",
	"15m": "bucket_size_15",
	"1h":  "bucket_size_1h",
	"4h":  "bucket_size_4h",
	"1d":  "bucket_size_1d",
}

var Leverages = []string{"l1", "l2", "l3", "l4", "l5"}

func FindStartTime(endTime time.Time, args map[string]string) *time.Time {

	lookback := args["lookback"]

	if strings.Contains(lookback, "mth") {
		val, _ := strconv.Atoi(strings.ReplaceAll(strings.ReplaceAll(lookback, "mth", ""), "m", ""))
		t := endTime.AddDate(0, -val, 0)
		return &t
	}

	if strings.Contains(lookback, "m") {
		val, _ := strconv.Atoi(strings.ReplaceAll(lookback, "m", ""))
		t := endTime.AddDate(0, -val, 0)
		return &t
	}

	if strings.Contains(lookback, "d") {
		val, _ := strconv.Atoi(strings.ReplaceAll(lookback, "d", ""))
		t := endTime.AddDate(0, 0, -val)
		return &t
	}

	if strings.Contains(lookback, "h") {
		val, _ := strconv.Atoi(strings.ReplaceAll(lookback, "h", ""))
		t := endTime.Add(-time.Duration(val) * time.Hour)
		return &t
	}

	if strings.Contains(lookback, "y") {
		val, _ := strconv.Atoi(strings.ReplaceAll(strings.ReplaceAll(lookback, "yr", ""), "y", ""))
		t := endTime.AddDate(-val, 0, 0)
		return &t
	}

	return nil
}
