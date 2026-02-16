// Package validator: global account (globalAccounts, anchoredGlobalAccounts) request: coin, exchange, timeframe, limit, startTime, endTime, sort, advanceFilter.
// Same pattern as top trader; advanceFilter: none | anchor_1h | anchor_4h | anchor_1d (Python GlobalAccountRequest / AdvanceFilterModel).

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

// GlobalAccountRequest is the raw request for globalAccounts.
// Params: coin, exchange, timeframe, limit, startTime, endTime, sort, advanceFilter (match Python GlobalAccountRequest).
type GlobalAccountRequest struct {
	Coin          string `form:"coin" validate:"required,min=1"`
	Exchange      string `form:"exchange"`
	Timeframe     string `form:"timeframe" validate:"omitempty,oneof=1m 5m 15m 1h 4h 1d"`
	Limit         int    `form:"limit" validate:"omitempty,oneof=5 10 20 50 100 500 1000"`
	StartTime     string `form:"startTime" validate:"omitempty,number"`
	EndTime       string `form:"endTime" validate:"omitempty,number"`
	Sort          string `form:"sort" validate:"omitempty,oneof=asc desc"`
	AdvanceFilter string `form:"advanceFilter" validate:"omitempty,oneof=none anchor_1h anchor_4h anchor_1d"`
}

// AnchoredGlobalAccountRequest is the raw request for anchoredGlobalAccounts (Python AnchoredGlobalAccountsRequest).
// Params: coin, exchange, timeframe, limit, startTime, endTime, sort, anchor (1h | 4h | 1d, default 1d).
type AnchoredGlobalAccountRequest struct {
	Coin      string `form:"coin" validate:"required,min=1"`
	Exchange  string `form:"exchange"`
	Timeframe string `form:"timeframe" validate:"omitempty,oneof=1m 5m 15m 1h 4h 1d"`
	Limit     int    `form:"limit" validate:"omitempty,oneof=5 10 20 50 100 500 1000"`
	StartTime string `form:"startTime" validate:"omitempty,number"`
	EndTime   string `form:"endTime" validate:"omitempty,number"`
	Sort      string `form:"sort" validate:"omitempty,oneof=asc desc"`
	Anchor    string `form:"anchor" validate:"omitempty,oneof=1h 4h 1d"`
}

// BindGlobalAccountRequest fills GlobalAccountRequest from query with defaults (Python GlobalAccountRequest).
func BindGlobalAccountRequest(q url.Values) *GlobalAccountRequest {
	req := &GlobalAccountRequest{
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

// ValidateGlobalAccountRequest runs go-validator on the request.
func ValidateGlobalAccountRequest(req *GlobalAccountRequest) (int, string) {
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

// TransformGlobalAccountRequest converts validated request to IndicatorQueryParams (single exchange).
// Uses catalog type CatalogTypeGlobalLongShort; requires exactly one exchange.
// Date handling matches Python: time range from resolveTimeRange; when advanceFilter is anchor_1h/anchor_4h/anchor_1d, startTime is aligned to anchor boundary.
func TransformGlobalAccountRequest(req *GlobalAccountRequest) (service.IndicatorQueryParams, int, string) {
	p, status, msg := validateIndicatorBase(req.Coin, req.Exchange, strconv.Itoa(req.Limit), constants.AggregationSum, constants.CatalogTypeGlobalAccounts, constants.MarketTypeAll)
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
	if req.AdvanceFilter != AdvanceFilterNone {
		if sec, ok := constants.AnchorSeconds[req.AdvanceFilter]; ok && sec > 0 {
			p.StartTime = p.StartTime - (p.StartTime % sec)
		}
	}
	return p, 0, ""
}

// BindAnchoredGlobalAccountRequest fills AnchoredGlobalAccountRequest from query (Python AnchoredGlobalAccountsRequest).
func BindAnchoredGlobalAccountRequest(q url.Values) *AnchoredGlobalAccountRequest {
	req := &AnchoredGlobalAccountRequest{
		Coin:      strings.TrimSpace(strings.ToLower(q.Get("coin"))),
		Exchange:  strings.TrimSpace(q.Get("exchange")),
		Timeframe: strings.TrimSpace(strings.ToLower(q.Get("timeframe"))),
		StartTime: strings.TrimSpace(q.Get("startTime")),
		EndTime:   strings.TrimSpace(q.Get("endTime")),
		Sort:      strings.TrimSpace(strings.ToLower(q.Get("sort"))),
		Anchor:    strings.TrimSpace(strings.ToLower(q.Get("anchor"))),
	}
	if req.Timeframe == "" {
		req.Timeframe = constants.Timeframe1m
	}
	if req.Sort == "" {
		req.Sort = constants.SortAsc
	}
	if req.Anchor == "" {
		req.Anchor = "1d"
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

// ValidateAnchoredGlobalAccountRequest runs go-validator on the request.
func ValidateAnchoredGlobalAccountRequest(req *AnchoredGlobalAccountRequest) (int, string) {
	if err := defaultValidate.Struct(req); err != nil {
		if errs, ok := err.(validator.ValidationErrors); ok && len(errs) > 0 {
			return http.StatusUnprocessableEntity, fieldErrorToMessage(errs[0])
		}
		return http.StatusUnprocessableEntity, err.Error()
	}
	return 0, ""
}

// TransformAnchoredGlobalAccountRequest converts validated request to IndicatorQueryParams (single exchange).
// Uses CatalogTypeGlobalLongShort; aligns startTime to anchor boundary (Python: params.anchor).
func TransformAnchoredGlobalAccountRequest(req *AnchoredGlobalAccountRequest) (service.IndicatorQueryParams, int, string) {
	p, status, msg := validateIndicatorBase(req.Coin, req.Exchange, strconv.Itoa(req.Limit), constants.AggregationSum, constants.CatalogTypeAnchoredGlobalAccounts, constants.MarketTypeAll)
	if status != 0 {
		return p, status, msg
	}
	if len(p.Exchanges) != 1 {
		return service.IndicatorQueryParams{}, http.StatusUnprocessableEntity, "Only a single exchange is allowed for this endpoint"
	}
	p.Timeframe = req.Timeframe
	p.Sort = req.Sort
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
	if sec, ok := constants.AnchorSeconds[req.Anchor]; ok && sec > 0 {
		p.StartTime = p.StartTime - (p.StartTime % sec)
	}
	return p, 0, ""
}
