package validator

import (
	"net/http"
	"strconv"
	"strings"

	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/internal/catalog"
	"bitbucket.org/hyblock/go-api/pkg/constants"
)

// ValidateIndicatorQuery validates coin, exchange, limit, aggregationType, timestamp.
// Used by orderflow, orderbook, longs_short, and other indicator endpoints.
func ValidateIndicatorQuery(coin, exchange, limitStr, aggregationType, timestampStr string) (service.IndicatorQueryParams, int, string) {
	params, status, msg := validateIndicatorBase(coin, exchange, limitStr, aggregationType, constants.CatalogTypeFundingRate, "")
	if status != 0 {
		return params, status, msg
	}
	params.Timeframe = constants.Timeframe1m
	params.Interval = 60
	if iv := constants.Intervals[params.Timeframe]; iv > 0 {
		params.Interval = int64(iv)
	}
	now := nowUnix()
	endTime := roundDownTimestamp(now, params.Interval)
	if timestampStr != "" {
		ts, err := strconv.ParseInt(strings.TrimSpace(timestampStr), 10, 64)
		if err != nil {
			return service.IndicatorQueryParams{}, http.StatusUnprocessableEntity, "timestamp must be a valid unix timestamp"
		}
		if ts > now {
			return service.IndicatorQueryParams{}, http.StatusUnprocessableEntity, "startTime should not be a future date"
		}
		endTime = roundDownTimestamp(ts, params.Interval)
	}
	params.StartTime = endTime - int64(params.Limit-1)*params.Interval - params.Interval
	params.StartTime = roundDownTimestamp(params.StartTime, params.Interval)
	params.EndTime = params.StartTime + int64(params.Limit-1)*params.Interval
	return params, 0, ""
}

// validateIndicatorBase validates coin, exchange (catalog), limit, aggregationType.
// catalogType is the request type for catalog.GetCatalog; if empty, fundingRate is used.
// marketTypesStr: when exchange is omitted, exchanges default from MarketTypeExchanges[marketTypesStr] ∩ catalog; when exchange is set, each must be in that set. Use "" for "all".
// Shared by funding rate, klines, exchange premium, volume and other indicator validators.
func validateIndicatorBase(coin, exchange, limitStr, aggregationType, catalogType, marketTypesStr string) (service.IndicatorQueryParams, int, string) {
	p := service.IndicatorQueryParams{Sort: constants.SortAsc, MarketTypes: constants.MarketTypeAll, AdvanceFilter: constants.AdvanceFilterNone}
	coin = strings.TrimSpace(strings.ToLower(coin))
	if coin == "" {
		return p, http.StatusUnprocessableEntity, "Coin is required, coin cannot be empty"
	}
	if catalogType == "" {
		catalogType = constants.CatalogTypeFundingRate
	}
	catalogCoins := catalog.GetCatalog(catalogType)
	marketType := strings.TrimSpace(strings.ToLower(marketTypesStr))
	if marketType == "" {
		marketType = constants.MarketTypeAll
	}
	allowedByMarketType := constants.MarketTypeExchanges[marketType]
	if allowedByMarketType == nil {
		allowedByMarketType = constants.MarketTypeExchanges[constants.MarketTypeAll]
	}

	exchanges := parseExchanges(exchange)
	var invalid, invalidPair []string
	if len(exchanges) == 0 {
		// Fallback: use exchanges from market type that are in catalog and support the coin (same as Python).
		for ex := range catalogCoins {
			if allowedByMarketType[ex] && catalogCoins[ex][coin] {
				p.Exchanges = append(p.Exchanges, ex)
			}
		}
		if len(p.Exchanges) == 0 {
			return p, http.StatusUnprocessableEntity, "No exchanges available in '" + marketType + "' market for this coin"
		}
		p.Coin = coin
		p.MarketTypes = marketType
	} else {
		for _, ex := range exchanges {
			allowed, inCatalog := catalogCoins[ex]
			if !inCatalog {
				invalid = append(invalid, ex)
				continue
			}
			if !allowed[coin] {
				display := constants.ExchangeMapping[ex]
				if display == "" {
					display = ex
				}
				invalidPair = append(invalidPair, coin+"@"+display)
				continue
			}
			if allowedByMarketType != nil && !allowedByMarketType[ex] {
				display := constants.ExchangeMapping[ex]
				if display == "" {
					display = ex
				}
				return p, http.StatusUnprocessableEntity, display + " is not a valid exchange in the " + marketType + " marketTypes"
			}
			p.Exchanges = append(p.Exchanges, ex)
		}
		if len(invalid) > 0 {
			return p, http.StatusUnprocessableEntity, "Invalid exchange(s): " + strings.Join(invalid, ", ")
		}
		if len(invalidPair) > 0 {
			return p, http.StatusUnprocessableEntity, "Invalid coin '" + coin + "'. Not supported on exchange(s): " + strings.Join(invalidPair, ", ")
		}
		p.Coin = coin
		p.MarketTypes = marketType
	}

	p.Limit = constants.DefaultLimit
	if limitStr != "" {
		l, err := strconv.Atoi(strings.TrimSpace(limitStr))
		if err != nil {
			return p, http.StatusUnprocessableEntity, "limit must be one of 5, 10, 20, 50, 100, 500 or 1000"
		}
		for _, a := range constants.AllowedLimits {
			if l == a {
				p.Limit = l
				break
			}
		}
		if p.Limit != l {
			return p, http.StatusUnprocessableEntity, "limit must be one of 5, 10, 20, 50, 100, 500 or 1000"
		}
	}

	agg := constants.AggregationSum
	if aggregationType != "" {
		agg = strings.TrimSpace(strings.ToLower(aggregationType))
		if agg != constants.AggregationSum && agg != constants.AggregationAverage {
			return p, http.StatusUnprocessableEntity, "aggregationType must be sum or average"
		}
	}
	p.AggregationType = agg
	return p, 0, ""
}

// optStr returns (value, 0, "") when input is empty (use default) or in allowed set; otherwise (_, status, msg).
func optStr(input, defaultVal string, allowed map[string]bool, errMsg string) (string, int, string) {
	v := defaultVal
	if input != "" {
		v = strings.TrimSpace(strings.ToLower(input))
	}
	if !allowed[v] {
		return "", http.StatusUnprocessableEntity, errMsg
	}
	return v, 0, ""
}

func parseTimeRange(startStr, endStr string, interval, currentTs int64) (*int64, *int64, int, string) {
	var start, end *int64
	if startStr != "" {
		ts, err := strconv.ParseInt(strings.TrimSpace(startStr), 10, 64)
		if err != nil {
			return nil, nil, http.StatusUnprocessableEntity, "startTime must be a valid unix timestamp. Received: "+startStr
		}
		t := roundDownTimestamp(ts, interval)
		start = &t
		if *start > currentTs {
			return nil, nil, http.StatusUnprocessableEntity, "startTime should not be a future date. Received: "+startStr
		}
	}
	if endStr != "" {
		ts, err := strconv.ParseInt(strings.TrimSpace(endStr), 10, 64)
		if err != nil {
			return nil, nil, http.StatusUnprocessableEntity, "endTime must be a valid unix timestamp. Received: "+endStr
		}
		t := roundDownTimestamp(ts, interval)
		end = &t
	}
	if start != nil && end != nil && *end < *start {
		return nil, nil, http.StatusUnprocessableEntity, "endTime should be greater than or equal to startTime. Received: startTime=" + startStr + ", endTime=" + endStr
	}
	return start, end, 0, ""
}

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
