package validator

import (
	"net/http"

	"bitbucket.org/hyblock/go-api/internal/api/service"
)

// ValidateLongsShortQuery parses and validates query params for Longs & Shorts (coin, exchange, limit, timestamp).
// Single exchange required for topTrader, globalAccounts, trueRetail, whaleRetail, whalePositionDominance, traderSentimentGap.
func ValidateLongsShortQuery(coin, exchange, limitStr, timestampStr string) (service.IndicatorQueryParams, int, string) {
	params, status, msg := ValidateIndicatorQuery(coin, exchange, limitStr, "sum", timestampStr)
	if status != 0 {
		return params, status, msg
	}
	if len(params.Exchanges) > 1 {
		return service.IndicatorQueryParams{}, http.StatusUnprocessableEntity, "Only a single exchange is allowed for this endpoint"
	}
	return params, 0, ""
}

// ValidateNetLongShortQuery parses and validates query params for netLongShort, netLongShortDelta, anchoredCLS, anchoredCLSD (multi-exchange allowed).
func ValidateNetLongShortQuery(coin, exchange, limitStr, timestampStr string) (service.IndicatorQueryParams, int, string) {
	return ValidateIndicatorQuery(coin, exchange, limitStr, "sum", timestampStr)
}
