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
// Uses time.Time internally for validation (start must not be after now).
func parseTimeRange(startStr, endStr string, interval, currentTs int64) (*int64, *int64, int, string) {
	now := time.Unix(currentTs, 0).UTC()
	var start, end *int64
	if startStr != "" {
		ts, err := strconv.ParseInt(strings.TrimSpace(startStr), 10, 64)
		if err != nil {
			return nil, nil, http.StatusUnprocessableEntity, "startTime must be a valid unix timestamp. Received: " + startStr
		}
		t := RoundDownTime(time.Unix(ts, 0).UTC(), interval)
		if !t.Before(now) && t.Unix() != now.Unix() {
			return nil, nil, http.StatusUnprocessableEntity, "startTime should not be a future date. Received: " + startStr
		}
		u := t.Unix()
		start = &u
	}
	if endStr != "" {
		ts, err := strconv.ParseInt(strings.TrimSpace(endStr), 10, 64)
		if err != nil {
			return nil, nil, http.StatusUnprocessableEntity, "endTime must be a valid unix timestamp. Received: " + endStr
		}
		t := RoundDownTime(time.Unix(ts, 0).UTC(), interval)
		u := t.Unix()
		end = &u
	}
	if start != nil && end != nil && *end < *start {
		return nil, nil, http.StatusUnprocessableEntity, "endTime should be greater than or equal to startTime. Received: startTime=" + startStr + ", endTime=" + endStr
	}
	return start, end, 0, ""
}

func resolveTimeRange(start, end *int64, limit int, interval, currentTs int64) (startTime, endTime int64) {
	now := time.Unix(currentTs, 0).UTC()
	lastCompleted := LastCompletedEndTime(now, interval)
	intervalDur := IntervalDuration(interval)
	lim := int64(limit)

	var startT, endT time.Time
	switch {
	case start == nil && end == nil:
		endT = lastCompleted
		startT = endT.Add(-intervalDur * time.Duration(lim))
	case start != nil && end == nil:
		startT = RoundDownTime(time.Unix(*start, 0).UTC(), interval)
		endT = startT.Add(intervalDur * time.Duration(lim-1))
	case start == nil && end != nil:
		endT = RoundDownTime(time.Unix(*end, 0).UTC(), interval)
		startT = endT.Add(-intervalDur * time.Duration(lim-1))
	default:
		startT = RoundDownTime(time.Unix(*start, 0).UTC(), interval)
		maxEndT := startT.Add(intervalDur * time.Duration(lim-1))
		eT := RoundDownTime(time.Unix(*end, 0).UTC(), interval)
		if eT.After(maxEndT) {
			endT = maxEndT
		} else {
			endT = eT
		}
	}
	// Cap to last completed bucket (never include current in-progress candle)
	if endT.After(lastCompleted) {
		endT = lastCompleted
		// Only recompute start when user did not provide startTime: then we want "last limit candles".
		// When user provided startTime, keep it so we return up to limit candles from their start (may be fewer if cap applied).
		if start == nil {
			startT = endT.Add(-intervalDur * time.Duration(lim-1))
		}
	}
	if endT.Before(startT) {
		startT = endT.Add(-intervalDur * time.Duration(lim-1))
	}
	return startT.Unix(), endT.Unix()
}
