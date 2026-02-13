// Package validator: klines request uses Bind/Validate/Transform (single exchange only).

package validator

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/internal/catalog"
	"bitbucket.org/hyblock/go-api/pkg/constants"
	"github.com/go-playground/validator/v10"
)

// KlinesRequest is the raw request for GET /v2/klines (single exchange).
type KlinesRequest struct {
	Coin          string `form:"coin" validate:"required,min=1"`
	Exchange      string `form:"exchange"`
	Timeframe     string `form:"timeframe" validate:"omitempty,oneof=1m 5m 15m 1h 4h 1d"`
	Limit         int    `form:"limit" validate:"omitempty,oneof=5 10 20 50 100 500 1000"`
	StartTime     string `form:"startTime" validate:"omitempty,number"`
	EndTime       string `form:"endTime" validate:"omitempty,number"`
	Sort          string `form:"sort" validate:"omitempty,oneof=asc desc"`
	AdvanceFilter string `form:"advanceFilter" validate:"omitempty,oneof=none normalize"`
}

// BindKlinesRequest fills KlinesRequest from query with defaults.
func BindKlinesRequest(q url.Values) *KlinesRequest {
	req := &KlinesRequest{
		Coin:          strings.TrimSpace(strings.ToLower(q.Get("coin"))),
		Exchange:      strings.TrimSpace(q.Get("exchange")),
		Timeframe:     strings.TrimSpace(strings.ToLower(q.Get("timeframe"))),
		StartTime:     strings.TrimSpace(q.Get("startTime")),
		EndTime:       strings.TrimSpace(q.Get("endTime")),
		Sort:          strings.TrimSpace(strings.ToLower(q.Get("sort"))),
		AdvanceFilter: strings.TrimSpace(strings.ToLower(q.Get("advanceFilter"))),
	}
	if req.Timeframe == "" {
		req.Timeframe = constants.Timeframe1m
	}
	if req.Sort == "" {
		req.Sort = constants.SortAsc
	}
	if req.AdvanceFilter == "" {
		req.AdvanceFilter = constants.AdvanceFilterNone
	}
	if l := q.Get("limit"); l != "" {
		if n, err := strconv.Atoi(strings.TrimSpace(l)); err == nil {
			req.Limit = n
		}
	}
	if req.Limit == 0 {
		req.Limit = constants.DefaultLimit
	}
	return req
}

// ValidateKlinesRequest runs go-validator on the request.
func ValidateKlinesRequest(req *KlinesRequest) (int, string) {
	if err := defaultValidate.Struct(req); err != nil {
		if errs, ok := err.(validator.ValidationErrors); ok && len(errs) > 0 {
			return http.StatusUnprocessableEntity, fieldErrorToMessage(errs[0])
		}
		return http.StatusUnprocessableEntity, err.Error()
	}
	return 0, ""
}

// TransformKlinesRequest converts validated request to KlinesParams (single exchange required).
func TransformKlinesRequest(req *KlinesRequest) (service.KlinesParams, int, string) {
	return toKlinesParams(req.Coin, req.Exchange, req.Limit, req.Timeframe, req.Sort, req.AdvanceFilter, req.StartTime, req.EndTime)
}

// toKlinesParams does transformation only: catalog (orderflow) + single exchange + time range.
func toKlinesParams(coin, exchange string, limit int, timeframe, sort, advanceFilter, startTimeStr, endTimeStr string) (service.KlinesParams, int, string) {
	var out service.KlinesParams
	out.Coin = coin
	out.Limit = limit
	out.Timeframe = timeframe
	out.Sort = sort
	out.AdvanceFilter = advanceFilter
	catalogCoins := catalog.GetCatalog(constants.CatalogTypeKlines)
	allowedByMarketType := constants.MarketTypeExchanges[constants.MarketTypeAll]
	exchanges := parseExchangesWithRequested(exchange)
	if len(exchanges) == 0 {
		var list []string
		for ex := range catalogCoins {
			if allowedByMarketType[ex] && catalogCoins[ex][coin] {
				list = append(list, ex)
			}
		}
		if len(list) == 0 {
			return out, http.StatusUnprocessableEntity, "No exchanges available in 'all' market for this coin"
		}
		if len(list) != 1 {
			return out, http.StatusUnprocessableEntity, "Only a single exchange is allowed for klines"
		}
		out.Exchange = list[0]
	} else {
		if len(exchanges) != 1 {
			return out, http.StatusUnprocessableEntity, "Only a single exchange is allowed for klines"
		}
		part := exchanges[0]
		ex, req := part.Canonical, part.Requested
		allowed, inCatalog := catalogCoins[ex]
		if !inCatalog {
			return out, http.StatusUnprocessableEntity, "Invalid exchange(s): " + req
		}
		if !allowed[coin] {
			return out, http.StatusUnprocessableEntity, "Invalid coin '" + coin + "'. Not supported on exchange(s): " + req
		}
		out.Exchange = ex
	}
	interval := int64(constants.Intervals[out.Timeframe])
	if interval == 0 {
		interval = 60
	}
	out.Interval = interval
	currentTs := roundDownTimestamp(nowUnix(), interval)
	startPtr, endPtr, status, msg := parseTimeRange(startTimeStr, endTimeStr, interval, currentTs)
	if status != 0 {
		return out, status, msg
	}
	out.StartTime, out.EndTime = resolveTimeRange(startPtr, endPtr, out.Limit, interval, currentTs)
	return out, 0, ""
}
