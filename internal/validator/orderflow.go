package validator

import (
	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/pkg/constants"
)

// ValidateBotTrackerQuery parses query params for /botTracker. Same as buy volume except no bucket (coin, exchange, timeframe, limit, startTime, endTime, sort, marketTypes, advanceFilter).
func ValidateBotTrackerQuery(coin, exchange, timeframeStr, limitStr, startTimeStr, endTimeStr, sortStr, marketTypesStr, advanceFilterStr string) (service.IndicatorQueryParams, int, string) {
	return validateOrderflowNoBucket(coin, exchange, timeframeStr, limitStr, startTimeStr, endTimeStr, sortStr, marketTypesStr, advanceFilterStr)
}

// ValidateTOCQuery parses query params for /transferOfContracts. Same as buy volume except no bucket.
func ValidateTOCQuery(coin, exchange, timeframeStr, limitStr, startTimeStr, endTimeStr, sortStr, marketTypesStr, advanceFilterStr string) (service.IndicatorQueryParams, int, string) {
	return validateOrderflowNoBucket(coin, exchange, timeframeStr, limitStr, startTimeStr, endTimeStr, sortStr, marketTypesStr, advanceFilterStr)
}

// ValidateParticipationRatioQuery parses query params for /participationRatio. Same as buy volume except no bucket.
func ValidateParticipationRatioQuery(coin, exchange, timeframeStr, limitStr, startTimeStr, endTimeStr, sortStr, marketTypesStr, advanceFilterStr string) (service.IndicatorQueryParams, int, string) {
	return validateOrderflowNoBucket(coin, exchange, timeframeStr, limitStr, startTimeStr, endTimeStr, sortStr, marketTypesStr, advanceFilterStr)
}

// ValidateSlippageQuery parses query params for /slippage. Params: coin, exchange, timeframe, limit, startTime, endTime, sort, marketTypes, advanceFilter, tradeType.
func ValidateSlippageQuery(coin, exchange, timeframeStr, limitStr, startTimeStr, endTimeStr, sortStr, marketTypesStr, advanceFilterStr, tradeTypeStr string) (service.IndicatorQueryParams, int, string) {
	params, status, msg := validateOrderflowNoBucket(coin, exchange, timeframeStr, limitStr, startTimeStr, endTimeStr, sortStr, marketTypesStr, advanceFilterStr)
	if status != 0 {
		return params, status, msg
	}
	if v, status, msg := optStr(tradeTypeStr, constants.TradeTypeAll, constants.AllowedTradeTypes, "tradeType must be one of all, buy, or sell"); status != 0 {
		return service.IndicatorQueryParams{}, status, msg
	} else {
		params.TradeType = v
	}
	return params, 0, ""
}

// ValidatePreviousLevelQuery parses query params for /pdLevels, /pwLevels, /pmLevels: coin, exchange, timeframe, limit, startTime, endTime, sort, advanceFilter (none|normalize).
func ValidatePreviousLevelQuery(coin, exchange, timeframeStr, limitStr, startTimeStr, endTimeStr, sortStr, advanceFilterStr string) (service.KlinesParams, int, string) {
	return ValidateKlinesQuery(coin, exchange, timeframeStr, limitStr, startTimeStr, endTimeStr, sortStr, advanceFilterStr)
}

// validateOrderflowNoBucket is shared by botTracker, TOC, and participationRatio (no bucket param).
func validateOrderflowNoBucket(coin, exchange, timeframeStr, limitStr, startTimeStr, endTimeStr, sortStr, marketTypesStr, advanceFilterStr string) (service.IndicatorQueryParams, int, string) {
	params, status, msg := BuildVolumeBaseParams(coin, exchange, timeframeStr, limitStr, startTimeStr, endTimeStr, sortStr, marketTypesStr, "all")
	if status != 0 {
		return params, status, msg
	}
	if v, status, msg := optStr(advanceFilterStr, constants.AdvanceFilterNone, constants.AllowedAdvanceFilterNoneNormalize, "advanceFilter must be either none or normalize"); status != 0 {
		return service.IndicatorQueryParams{}, status, msg
	} else {
		params.AdvanceFilter = v
	}
	return params, 0, ""
}
