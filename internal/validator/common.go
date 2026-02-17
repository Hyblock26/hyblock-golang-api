// Package validator: common helpers shared by orderflow and orderbook (and other) request validators.

package validator

import (
	"net/http"
	"strconv"
	"strings"

	"bitbucket.org/hyblock/go-api/internal/catalog"
	"bitbucket.org/hyblock/go-api/pkg/constants"
)

// resolveExchangesForCatalog resolves exchange list from catalog + market type + coin.
// Returns canonical exchange names or (nil, status, msg) on error. Shared by orderflow and orderbook transforms.
func resolveExchangesForCatalog(exchangeStr, coin, catalogType, marketTypesStr string) ([]string, int, string) {
	catalogCoins := catalog.GetCatalog(catalogType)
	marketTypes := marketTypesStr
	if marketTypes == "" {
		marketTypes = constants.MarketTypeAll
	}
	allowedByMarketType := constants.MarketTypeExchanges[marketTypes]
	if allowedByMarketType == nil {
		allowedByMarketType = constants.MarketTypeExchanges[constants.MarketTypeAll]
	}
	exchanges := parseExchangesWithRequested(exchangeStr)
	var result []string
	var invalid, invalidPair []string
	if len(exchanges) == 0 {
		for ex := range catalogCoins {
			if allowedByMarketType[ex] && catalogCoins[ex][coin] {
				result = append(result, ex)
			}
		}
		if len(result) == 0 {
			return nil, http.StatusUnprocessableEntity, "No exchanges available in '" + marketTypes + "' market for this coin"
		}
		return result, 0, ""
	}
	for _, part := range exchanges {
		ex, reqName := part.Canonical, part.Requested
		allowed, inCatalog := catalogCoins[ex]
		if !inCatalog {
			invalid = append(invalid, reqName)
			continue
		}
		if !allowed[coin] {
			invalidPair = append(invalidPair, coin+"@"+reqName)
			continue
		}
		if allowedByMarketType != nil && !allowedByMarketType[ex] {
			return nil, http.StatusUnprocessableEntity, reqName + " is not a valid exchange in the " + marketTypes + " marketTypes"
		}
		result = append(result, ex)
	}
	if len(invalid) > 0 {
		return nil, http.StatusUnprocessableEntity, "Invalid exchange(s): " + strings.Join(invalid, ", ")
	}
	if len(invalidPair) > 0 {
		return nil, http.StatusUnprocessableEntity, "Invalid coin '" + coin + "'. Not supported on exchange(s): " + strings.Join(invalidPair, ", ")
	}
	return result, 0, ""
}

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

// parseTimeRange parses startStr/endStr as unix timestamps and rounds down to interval. Returns (start, end, 0, "") or (nil, nil, status, msg) on error.
func parseTimeRange(startStr, endStr string, interval, currentTs int64) (*int64, *int64, int, string) {
	var start, end *int64
	if startStr != "" {
		ts, err := strconv.ParseInt(strings.TrimSpace(startStr), 10, 64)
		if err != nil {
			return nil, nil, http.StatusUnprocessableEntity, "startTime must be a valid unix timestamp. Received: " + startStr
		}
		t := roundDownTimestamp(ts, interval)
		start = &t
		if *start > currentTs {
			return nil, nil, http.StatusUnprocessableEntity, "startTime should not be a future date. Received: " + startStr
		}
	}
	if endStr != "" {
		ts, err := strconv.ParseInt(strings.TrimSpace(endStr), 10, 64)
		if err != nil {
			return nil, nil, http.StatusUnprocessableEntity, "endTime must be a valid unix timestamp. Received: " + endStr
		}
		t := roundDownTimestamp(ts, interval)
		end = &t
	}
	if start != nil && end != nil && *end < *start {
		return nil, nil, http.StatusUnprocessableEntity, "endTime should be greater than or equal to startTime. Received: startTime=" + startStr + ", endTime=" + endStr
	}
	return start, end, 0, ""
}

// resolveTimeRange computes startTime and endTime from optional start/end pointers, limit, interval, and currentTs.
func resolveTimeRange(start, end *int64, limit int, interval, currentTs int64) (startTime, endTime int64) {
	lim := int64(limit)
	switch {
	case start == nil && end == nil:
		endTime = currentTs
		startTime = endTime - (lim-1)*interval - interval
	case start != nil && end == nil:
		startTime = roundDownTimestamp(*start, interval)
		endTime = startTime + (lim-1)*interval
	case start == nil && end != nil:
		endTime = roundDownTimestamp(*end, interval)
		startTime = endTime - (lim-1)*interval
	default:
		startTime = roundDownTimestamp(*start, interval)
		maxEnd := startTime + (lim-1)*interval
		e := roundDownTimestamp(*end, interval)
		if e > maxEnd {
			endTime = maxEnd
		} else {
			endTime = e
		}
	}
	return startTime, endTime
}
