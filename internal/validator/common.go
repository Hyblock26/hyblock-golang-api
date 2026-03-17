// Package validator: common helpers shared by orderflow and orderbook (and other) request validators.

package validator

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"bitbucket.org/hyblock/go-api/internal/catalog"
	"bitbucket.org/hyblock/go-api/pkg/constants"
)

// Load catalog and market type
// Gets the catalog for catalogType (e.g. orderbook, orderflow) so it knows which exchanges support which coins.
// Normalizes marketTypesStr to a known value (default "all") and looks up which exchanges are allowed for that market type (e.g. all, perp_stable, perp_coin).
// Parse requested exchanges
// Uses parseExchangesWithRequested(exchangeStr) to split the comma-separated exchange string and get both the user-facing name and the canonical exchange id for each.
// When no exchanges are requested (len(exchanges) == 0)
// Picks all exchanges that:
// Are allowed for the chosen market type, and
// Support the given coin in this catalog.
// If none match, returns 422 with a message like "No exchanges available in '…' market for this coin".
// When specific exchanges are requested
// For each requested exchange it checks:
// In catalog: exchange exists in the catalog for this catalogType; if not, it’s added to invalid.
// Coin supported: that exchange supports this coin in the catalog; if not, adds coin@requestedName to invalidPair.
// When exchange is present it takes priority (marketType is ignored). When exchange is missing, marketType filters which exchanges are returned.
// If any invalid or invalidPair were collected, it returns 422 with the appropriate error message; otherwise it builds the list of canonical exchange names.
// Return
// On success: (result, 0, "") where result is the list of canonical exchange names to use downstream.
// On error: (nil, http.StatusUnprocessableEntity, msg).

func resolveExchangesForCatalog(exchangeStr, coin, catalogType, marketTypesStr string) ([]string, int, string) {
	catalogCoins := catalog.GetCatalog(catalogType)
	marketTypes := marketTypesStr
	allowedByMarketType := constants.MarketTypeExchanges[marketTypes]
	if allowedByMarketType == nil {
		allowedByMarketType = constants.MarketTypeExchanges[constants.MarketTypeAll]
	}
	exchanges := parseExchangesWithRequested(exchangeStr)
	var result []string
	var invalid, invalidPair, invalidForMarketType []string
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
		if !allowedByMarketType[ex] {
			invalidForMarketType = append(invalidForMarketType, reqName)
			continue
		}
		result = append(result, ex)
	}
	if len(invalid) > 0 {
		return nil, http.StatusUnprocessableEntity, "Invalid exchange(s): " + strings.Join(invalid, ", ")
	}
	if len(invalidPair) > 0 {
		return nil, http.StatusUnprocessableEntity, "Invalid coin '" + coin + "'. Not supported on exchange(s): " + strings.Join(invalidPair, ", ")
	}
	if len(invalidForMarketType) > 0 {
		return nil, http.StatusUnprocessableEntity, "Exchange(s) " + strings.Join(invalidForMarketType, ", ") + " are not supported in '" + marketTypes + "' market"
	}
	return result, 0, ""
}

func resolveExchangesForHeatmapCatalog(exchangeStr, coin, catalogType, marketTypesStr string) ([]string, int, string) {
	catalogCoins := catalog.GetCatalog(catalogType)
	// marketTypes := marketTypesStr
	// allowedByMarketType := constants.MarketTypeExchanges[marketTypes]
	// if allowedByMarketType == nil {
	// 	allowedByMarketType = constants.MarketTypeExchanges[constants.MarketTypeAll]
	// }
	exchanges := parseExchangesWithRequested(exchangeStr)
	var result []string
	var invalid, invalidPair []string
	// if len(exchanges) == 0 {
	// 	for ex := range catalogCoins {
	// 		if allowedByMarketType[ex] && catalogCoins[ex][coin] {
	// 			result = append(result, ex)
	// 		}
	// 	}
	// 	if len(result) == 0 {
	// 		return nil, http.StatusUnprocessableEntity, "No exchanges available in '" + marketTypes + "' market for this coin"
	// 	}
	// 	return result, 0, ""
	// }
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
		// if !allowedByMarketType[ex] {
		// 	invalidForMarketType = append(invalidForMarketType, reqName)
		// 	continue
		// }
		result = append(result, ex)
	}
	if len(invalid) > 0 {
		return nil, http.StatusUnprocessableEntity, "Invalid exchange(s): " + strings.Join(invalid, ", ")
	}
	if len(invalidPair) > 0 {
		return nil, http.StatusUnprocessableEntity, "Invalid coin '" + coin + "'. Not supported on exchange(s): " + strings.Join(invalidPair, ", ")
	}
	// if len(invalidForMarketType) > 0 {
	// 	return nil, http.StatusUnprocessableEntity, "Exchange(s) " + strings.Join(invalidForMarketType, ", ") + " are not supported in '" + marketTypes + "' market"
	// }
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
func parseTimeRange(startStr, endStr string, interval time.Duration, now time.Time) (*time.Time, *time.Time, int, string) {
	var start, end *time.Time
	if startStr != "" {
		ts, err := strconv.ParseInt(strings.TrimSpace(startStr), 10, 64)
		if err != nil {
			return nil, nil, http.StatusUnprocessableEntity, "startTime must be a valid unix timestamp. Received: " + startStr
		}
		t := RoundDownTime(time.Unix(ts, 0).UTC(), interval)
		if !t.Before(now) && t.Unix() != now.Unix() {
			return nil, nil, http.StatusUnprocessableEntity, "startTime should not be a future date. Received: " + startStr
		}
		start = &t
	}
	if endStr != "" {
		ts, err := strconv.ParseInt(strings.TrimSpace(endStr), 10, 64)
		if err != nil {
			return nil, nil, http.StatusUnprocessableEntity, "endTime must be a valid unix timestamp. Received: " + endStr
		}
		t := RoundDownTime(time.Unix(ts, 0).UTC(), interval)
		end = &t
	}
	if start != nil && end != nil && end.Before(*start) {
		return nil, nil, http.StatusUnprocessableEntity, "endTime should be greater than or equal to startTime. Received: startTime=" + startStr + ", endTime=" + endStr
	}
	return start, end, 0, ""
}

func resolveTimeRange(start, end *time.Time, limit int, interval time.Duration, now time.Time) (startTime, endTime time.Time) {
	lastCompleted := now.Add(-interval) // start of last completed bucket (current bucket open - interval)
	lim := int64(limit)

	var startT, endT time.Time
	switch {
	case start == nil && end == nil:
		endT = lastCompleted
		startT = endT.Add(-interval * time.Duration(lim))
	case start != nil && end == nil:
		startT = *start
		endT = startT.Add(interval * time.Duration(lim-1))
	case start == nil && end != nil:
		endT = *end
		startT = endT.Add(-interval * time.Duration(lim-1))
	default:
		startT = *start
		maxEndT := startT.Add(interval * time.Duration(lim-1))
		eT := *end
		if eT.After(maxEndT) {
			endT = maxEndT
		} else {
			endT = eT
		}
	}
	// Cap to last completed bucket (never include current in-progress candle)
	if endT.After(lastCompleted) {
		endT = lastCompleted
		if start == nil {
			startT = endT.Add(-interval * time.Duration(lim-1))
		}
	}
	if endT.Before(startT) {
		startT = endT.Add(-interval * time.Duration(lim-1))
	}
	// Return exclusive end for $lt: no params = current bucket start; with params = last candle open + interval
	return startT, endT.Add(interval)
}
