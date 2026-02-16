// Package validator: net long short (netLongShort, netLongShortDelta, anchoredCLS, anchoredCLSD).
// Multi-exchange; advanceFilter for netLongShort/Delta (Python NetLongShortRequest); anchor for anchored (Python AnchoredGlobalLongShortRequest).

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

// NetLongShortRequest is the raw request for netLongShort and netLongShortDelta (Python NetLongShortRequest).
// Params: coin, exchange, timeframe, limit, startTime, endTime, sort, advanceFilter, marketTypes (multi-exchange).
type NetLongShortRequest struct {
	Coin          string `form:"coin" validate:"required,min=1"`
	Exchange      string `form:"exchange"`
	Timeframe     string `form:"timeframe" validate:"omitempty,oneof=1m 5m 15m 1h 4h 1d"`
	Limit         int    `form:"limit" validate:"omitempty,oneof=5 10 20 50 100 500 1000"`
	StartTime     string `form:"startTime" validate:"omitempty,number"`
	EndTime       string `form:"endTime" validate:"omitempty,number"`
	Sort          string `form:"sort" validate:"omitempty,oneof=asc desc"`
	AdvanceFilter string `form:"advanceFilter" validate:"omitempty,oneof=none anchor_1h anchor_4h anchor_1d"`
	MarketTypes   string `form:"marketTypes" validate:"omitempty,oneof=all perp_stable perp_coin"`
}

// BindNetLongShortRequest fills NetLongShortRequest from query with defaults.
func BindNetLongShortRequest(q url.Values) *NetLongShortRequest {
	req := &NetLongShortRequest{
		Coin:          strings.TrimSpace(strings.ToLower(q.Get("coin"))),
		Exchange:      strings.TrimSpace(q.Get("exchange")),
		Timeframe:     strings.TrimSpace(strings.ToLower(q.Get("timeframe"))),
		StartTime:     strings.TrimSpace(q.Get("startTime")),
		EndTime:       strings.TrimSpace(q.Get("endTime")),
		Sort:          strings.TrimSpace(strings.ToLower(q.Get("sort"))),
		AdvanceFilter: strings.TrimSpace(strings.ToLower(q.Get("advanceFilter"))),
		MarketTypes:   strings.TrimSpace(strings.ToLower(q.Get("marketTypes"))),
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
	if req.MarketTypes == "" {
		req.MarketTypes = constants.MarketTypeAll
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

// ValidateNetLongShortRequest runs go-validator on the request.
func ValidateNetLongShortRequest(req *NetLongShortRequest) (int, string) {
	if err := defaultValidate.Struct(req); err != nil {
		if errs, ok := err.(validator.ValidationErrors); ok && len(errs) > 0 {
			return http.StatusUnprocessableEntity, fieldErrorToMessage(errs[0])
		}
		return http.StatusUnprocessableEntity, err.Error()
	}
	if req.AdvanceFilter != "" && !validAdvanceFiltersVolumeDelta[req.AdvanceFilter] {
		return http.StatusUnprocessableEntity, "advanceFilter must be one of none, anchor_1h, anchor_4h, or anchor_1d"
	}
	if req.MarketTypes != "" && !constants.AllowedMarketTypesPerpStable[req.MarketTypes] {
		return http.StatusUnprocessableEntity, "marketTypes must be one of all, perp_stable, or perp_coin"
	}
	return 0, ""
}

// TransformNetLongShortRequest converts validated request to IndicatorQueryParams (multi-exchange allowed).
func TransformNetLongShortRequest(req *NetLongShortRequest) (service.IndicatorQueryParams, int, string) {
	p, status, msg := validateIndicatorBase(req.Coin, req.Exchange, strconv.Itoa(req.Limit), constants.AggregationSum, constants.CatalogTypeGlobalNetLongShort, req.MarketTypes)
	if status != 0 {
		return p, status, msg
	}
	p.Timeframe = req.Timeframe
	p.Sort = req.Sort
	p.AdvanceFilter = req.AdvanceFilter
	p.MarketTypes = req.MarketTypes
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

// AnchoredNetLongShortRequest is the raw request for anchoredCLS and anchoredCLSD (Python AnchoredGlobalLongShortRequest).
// Params: coin, exchange, timeframe, limit, startTime, endTime, sort, anchor, marketTypes (multi-exchange).
type AnchoredNetLongShortRequest struct {
	Coin      string `form:"coin" validate:"required,min=1"`
	Exchange  string `form:"exchange"`
	Timeframe string `form:"timeframe" validate:"omitempty,oneof=1m 5m 15m 1h 4h 1d"`
	Limit     int    `form:"limit" validate:"omitempty,oneof=5 10 20 50 100 500 1000"`
	StartTime string `form:"startTime" validate:"omitempty,number"`
	EndTime   string `form:"endTime" validate:"omitempty,number"`
	Sort      string `form:"sort" validate:"omitempty,oneof=asc desc"`
	Anchor    string `form:"anchor" validate:"omitempty,oneof=1h 4h 1d"`
	MarketTypes string `form:"marketTypes" validate:"omitempty,oneof=all perp_stable perp_coin"`
}

// BindAnchoredNetLongShortRequest fills AnchoredNetLongShortRequest from query.
func BindAnchoredNetLongShortRequest(q url.Values) *AnchoredNetLongShortRequest {
	req := &AnchoredNetLongShortRequest{
		Coin:        strings.TrimSpace(strings.ToLower(q.Get("coin"))),
		Exchange:    strings.TrimSpace(q.Get("exchange")),
		Timeframe:   strings.TrimSpace(strings.ToLower(q.Get("timeframe"))),
		StartTime:   strings.TrimSpace(q.Get("startTime")),
		EndTime:     strings.TrimSpace(q.Get("endTime")),
		Sort:        strings.TrimSpace(strings.ToLower(q.Get("sort"))),
		Anchor:      strings.TrimSpace(strings.ToLower(q.Get("anchor"))),
		MarketTypes: strings.TrimSpace(strings.ToLower(q.Get("marketTypes"))),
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
	if req.MarketTypes == "" {
		req.MarketTypes = constants.MarketTypeAll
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

// ValidateAnchoredNetLongShortRequest runs go-validator on the request.
func ValidateAnchoredNetLongShortRequest(req *AnchoredNetLongShortRequest) (int, string) {
	if err := defaultValidate.Struct(req); err != nil {
		if errs, ok := err.(validator.ValidationErrors); ok && len(errs) > 0 {
			return http.StatusUnprocessableEntity, fieldErrorToMessage(errs[0])
		}
		return http.StatusUnprocessableEntity, err.Error()
	}
	if req.MarketTypes != "" && !constants.AllowedMarketTypesPerpStable[req.MarketTypes] {
		return http.StatusUnprocessableEntity, "marketTypes must be one of all, perp_stable, or perp_coin"
	}
	return 0, ""
}

// TransformAnchoredNetLongShortRequest converts validated request to IndicatorQueryParams (multi-exchange); aligns startTime to anchor.
func TransformAnchoredNetLongShortRequest(req *AnchoredNetLongShortRequest) (service.IndicatorQueryParams, int, string) {
	p, status, msg := validateIndicatorBase(req.Coin, req.Exchange, strconv.Itoa(req.Limit), constants.AggregationSum, constants.CatalogTypeGlobalNetLongShort, req.MarketTypes)
	if status != 0 {
		return p, status, msg
	}
	p.Timeframe = req.Timeframe
	p.Sort = req.Sort
	p.MarketTypes = req.MarketTypes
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
