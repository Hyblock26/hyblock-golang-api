// Package validator: top trader (topTraderAccounts, topTraderPositions) request: coin, exchange, timeframe, limit, startTime, endTime, sort, advanceFilter.
// Same pattern as orderbook/orderflow; advanceFilter: none | anchor_1h | anchor_4h | anchor_1d (Python AdvanceFilterModel).

package validator

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/pkg/constants"
	"github.com/go-playground/validator/v10"
)

// TopTraderRequest is the raw request for topTraderAccounts and topTraderPositions.
// Params: coin, exchange, timeframe, limit, startTime, endTime, sort, advanceFilter (match Python TTRequest / AdvanceFilterModel).
type TopTraderRequest struct {
	Coin          string `form:"coin" validate:"required,min=1"`
	Exchange      string `form:"exchange"`
	Timeframe     string `form:"timeframe" validate:"omitempty,oneof=1m 5m 15m 1h 4h 1d"`
	Limit         int    `form:"limit" validate:"omitempty,oneof=5 10 20 50 100 500 1000"`
	StartTime     string `form:"startTime" validate:"omitempty,number"`
	EndTime       string `form:"endTime" validate:"omitempty,number"`
	Sort          string `form:"sort" validate:"omitempty,oneof=asc desc"`
	AdvanceFilter string `form:"advanceFilter" validate:"omitempty,oneof=none anchor_1h anchor_4h anchor_1d"`
}

// BindTopTraderRequest fills TopTraderRequest from query with defaults (Python TTRequest).
func BindTopTraderRequest(q url.Values) *TopTraderRequest {
	req := &TopTraderRequest{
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
		req.AdvanceFilter = AdvanceFilterNone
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

// ValidateTopTraderRequest runs go-validator on the request.
func ValidateTopTraderRequest(req *TopTraderRequest) (int, string) {
	if err := defaultValidate.Struct(req); err != nil {
		if errs, ok := err.(validator.ValidationErrors); ok && len(errs) > 0 {
			return http.StatusUnprocessableEntity, fieldErrorToMessage(errs[0])
		}
		return http.StatusUnprocessableEntity, err.Error()
	}
	if req.AdvanceFilter != "" && !validAdvanceFiltersVolumeDelta[req.AdvanceFilter] {
		return http.StatusUnprocessableEntity, "advanceFilter must be one of none, anchor_1h, anchor_4h, or anchor_1d"
	}
	return 0, ""
}

// TransformTopTraderRequest converts validated request to IndicatorQueryParams (single exchange).
// Uses catalog type CatalogTypeTopTradersAcc; requires exactly one exchange.
// Date handling matches Python: time range from resolveTimeRange; when advanceFilter is anchor_1h/anchor_4h/anchor_1d, startTime is aligned to anchor boundary (open_time - open_time % period_seconds).
func TransformTopTraderRequest(req *TopTraderRequest) (service.IndicatorQueryParams, int, string) {
	p, status, msg := validateIndicatorBase(req.Coin, req.Exchange, strconv.Itoa(req.Limit), constants.AggregationSum, constants.CatalogTypeTopTradersAcc, constants.MarketTypeAll)
	if status != 0 {
		return p, status, msg
	}
	if len(p.Exchanges) != 1 {
		return service.IndicatorQueryParams{}, http.StatusUnprocessableEntity, "Only a single exchange is allowed for this endpoint"
	}
	p.Timeframe = req.Timeframe
	p.Sort = req.Sort
	p.AdvanceFilter = req.AdvanceFilter
	p.Interval = int64(constants.Intervals[req.Timeframe])
	if p.Interval == 0 {
		p.Interval = 60
	}
	currentTs := nowUnix()
	if currentTs <= 0 {
		return service.IndicatorQueryParams{}, http.StatusUnprocessableEntity, "invalid server time"
	}
	currentTs = roundDownTimestamp(currentTs, p.Interval)
	startPtr, endPtr, status, msg := parseTimeRange(req.StartTime, req.EndTime, p.Interval, currentTs)
	if status != 0 {
		return p, status, msg
	}
	p.StartTime, p.EndTime = resolveTimeRange(startPtr, endPtr, p.Limit, p.Interval, currentTs)
	if p.StartTime < 0 || p.EndTime < 0 {
		return service.IndicatorQueryParams{}, http.StatusUnprocessableEntity, "startTime and endTime must be valid (non-negative) unix timestamps"
	}
	// Python toptrader.py: when advanceFilter is anchor_1h/anchor_4h/anchor_1d, set startTime to last anchor boundary
	if req.AdvanceFilter != AdvanceFilterNone {
		if sec, ok := constants.AnchorSeconds[req.AdvanceFilter]; ok && sec > 0 {
			p.StartTime = p.StartTime - (p.StartTime % sec)
		}
	}
	return p, 0, ""
}

// BindAndValidateTopTrader binds query, validates, and transforms. Returns params and (0, "") on success; (status, msg) on error.
func BindAndValidateTopTrader(q url.Values) (service.IndicatorQueryParams, int, string) {
	req := BindTopTraderRequest(q)
	if status, msg := ValidateTopTraderRequest(req); status != 0 {
		return service.IndicatorQueryParams{}, status, msg
	}
	return TransformTopTraderRequest(req)
}

// TopTraderNoneNormalizeRequest is for whalePositionDominance and traderSentimentGap (Python AdvanceFilterWithoutAnchorModel).
// Same params as TopTraderRequest but advanceFilter restricted to none | normalize.
type TopTraderNoneNormalizeRequest struct {
	Coin          string `form:"coin" validate:"required,min=1"`
	Exchange      string `form:"exchange"`
	Timeframe     string `form:"timeframe" validate:"omitempty,oneof=1m 5m 15m 1h 4h 1d"`
	Limit         int    `form:"limit" validate:"omitempty,oneof=5 10 20 50 100 500 1000"`
	StartTime     string `form:"startTime" validate:"omitempty,number"`
	EndTime       string `form:"endTime" validate:"omitempty,number"`
	Sort          string `form:"sort" validate:"omitempty,oneof=asc desc"`
	AdvanceFilter string `form:"advanceFilter" validate:"omitempty,oneof=none normalize"`
}

// BindTopTraderNoneNormalizeRequest fills request from query (default advanceFilter none).
func BindTopTraderNoneNormalizeRequest(q url.Values) *TopTraderNoneNormalizeRequest {
	req := &TopTraderNoneNormalizeRequest{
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

// ValidateTopTraderNoneNormalizeRequest runs go-validator and restricts advanceFilter to none | normalize.
func ValidateTopTraderNoneNormalizeRequest(req *TopTraderNoneNormalizeRequest) (int, string) {
	if err := defaultValidate.Struct(req); err != nil {
		if errs, ok := err.(validator.ValidationErrors); ok && len(errs) > 0 {
			return http.StatusUnprocessableEntity, fieldErrorToMessage(errs[0])
		}
		return http.StatusUnprocessableEntity, err.Error()
	}
	if req.AdvanceFilter != "" && !constants.AllowedAdvanceFilterNoneNormalize[req.AdvanceFilter] {
		return http.StatusUnprocessableEntity, "advanceFilter must be one of none or normalize"
	}
	return 0, ""
}

// TransformTopTraderNoneNormalizeRequest converts to IndicatorQueryParams (single exchange, catalog TopTradersAcc; no anchor alignment).
func TransformTopTraderNoneNormalizeRequest(req *TopTraderNoneNormalizeRequest) (service.IndicatorQueryParams, int, string) {
	return TransformTopTraderNoneNormalizeRequestWithCatalog(req, constants.CatalogTypeTopTradersAcc)
}

// TransformTopTraderNoneNormalizeRequestWithCatalog converts to IndicatorQueryParams using the given catalog type (e.g. path: whalePositionDominance, traderSentimentGap).
func TransformTopTraderNoneNormalizeRequestWithCatalog(req *TopTraderNoneNormalizeRequest, catalogType string) (service.IndicatorQueryParams, int, string) {
	p, status, msg := validateIndicatorBase(req.Coin, req.Exchange, strconv.Itoa(req.Limit), constants.AggregationSum, catalogType, constants.MarketTypeAll)
	if status != 0 {
		return p, status, msg
	}
	if len(p.Exchanges) != 1 {
		return service.IndicatorQueryParams{}, http.StatusUnprocessableEntity, "Only a single exchange is allowed for this endpoint"
	}
	p.Timeframe = req.Timeframe
	p.Sort = req.Sort
	p.AdvanceFilter = req.AdvanceFilter
	p.Interval = int64(constants.Intervals[req.Timeframe])
	if p.Interval == 0 {
		p.Interval = 60
	}
	currentTs := nowUnix()
	if currentTs <= 0 {
		return service.IndicatorQueryParams{}, http.StatusUnprocessableEntity, "invalid server time"
	}
	currentTs = roundDownTimestamp(currentTs, p.Interval)
	startPtr, endPtr, status, msg := parseTimeRange(req.StartTime, req.EndTime, p.Interval, currentTs)
	if status != 0 {
		return p, status, msg
	}
	p.StartTime, p.EndTime = resolveTimeRange(startPtr, endPtr, p.Limit, p.Interval, currentTs)
	if p.StartTime < 0 || p.EndTime < 0 {
		return service.IndicatorQueryParams{}, http.StatusUnprocessableEntity, "startTime and endTime must be valid (non-negative) unix timestamps"
	}
	return p, 0, ""
}
