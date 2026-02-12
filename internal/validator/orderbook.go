package validator

import (
	"net/http"
	"strings"

	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/pkg/constants"
)

// ValidateOrderbookQuery parses and validates query params for orderbook (coin, exchange, limit, timestamp).
// Reuses IndicatorQueryParams; depth is optional (default quoteLevel).
func ValidateOrderbookQuery(coin, exchange, limitStr, timestampStr string) (service.IndicatorQueryParams, int, string) {
	return ValidateIndicatorQuery(coin, exchange, limitStr, "sum", timestampStr)
}

// ValidateOrderbookSingleExchangeQuery validates orderbook params with single exchange (e.g. bestBidAsk).
func ValidateOrderbookSingleExchangeQuery(coin, exchange, limitStr, timestampStr string) (service.IndicatorQueryParams, int, string) {
	params, status, msg := ValidateOrderbookQuery(coin, exchange, limitStr, timestampStr)
	if status != 0 {
		return params, status, msg
	}
	if len(params.Exchanges) > 1 {
		return service.IndicatorQueryParams{}, http.StatusUnprocessableEntity, "Only a single exchange is allowed for this endpoint"
	}
	return params, 0, ""
}

// ValidateGlobalOrderbookQuery parses and validates query params for global orderbook (exchange, coin optional default btc, limit, timestamp).
func ValidateGlobalOrderbookQuery(coin, exchange, limitStr, timestampStr string) (service.IndicatorQueryParams, int, string) {
	coin = strings.TrimSpace(strings.ToLower(coin))
	if coin == "" {
		coin = "btc"
	}
	return ValidateOrderbookQuery(coin, exchange, limitStr, timestampStr)
}

// ParseDepth parses depth string "0,5" or "1,5" to depth keys; returns nil for default (use quoteLevel).
func ParseDepth(depth string) []string {
	depth = strings.TrimSpace(depth)
	if depth == "" {
		return nil
	}
	parts := strings.Split(depth, ",")
	var list []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" || p == "0" {
			continue
		}
		if key, ok := constants.DepthKeys[p]; ok {
			list = append(list, key)
		}
	}
	if len(list) > 2 {
		return nil
	}
	return list
}
