// Package validator: whale retail (whaleRetailDelta, anchoredWhaleRetailDelta). Single exchange; advanceFilter / anchor (Python WhaleRetailRequest, AnchoredWhaleRetailRequest).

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

// WhaleRetailRequest is the raw request for whaleRetailDelta (Python WhaleRetailRequest).
type WhaleRetailRequest struct {
	Coin          string `form:"coin" validate:"required,min=1"`
	Exchange      string `form:"exchange"`
	Timeframe     string `form:"timeframe" validate:"omitempty,oneof=1m 5m 15m 1h 4h 1d"`
	Limit         int    `form:"limit" validate:"omitempty,oneof=5 10 20 50 100 500 1000"`
	StartTime     string `form:"startTime" validate:"omitempty,number"`
	EndTime       string `form:"endTime" validate:"omitempty,number"`
	Sort          string `form:"sort" validate:"omitempty,oneof=asc desc"`
	AdvanceFilter string `form:"advanceFilter" validate:"omitempty,oneof=none anchor_1h anchor_4h anchor_1d"`
}

// BindWhaleRetailRequest fills WhaleRetailRequest from query.
func BindWhaleRetailRequest(q url.Values) *WhaleRetailRequest {
	req := &WhaleRetailRequest{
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

// ValidateWhaleRetailRequest runs go-validator on the request.
func ValidateWhaleRetailRequest(req *WhaleRetailRequest) (int, string) {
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

// TransformWhaleRetailRequest converts to IndicatorQueryParams (single exchange).
func TransformWhaleRetailRequest(req *WhaleRetailRequest) (service.IndicatorQueryParams, int, string) {
	p, status, msg := validateIndicatorBase(req.Coin, req.Exchange, strconv.Itoa(req.Limit), constants.AggregationSum, constants.CatalogTypeWhaleRetail, constants.MarketTypeAll)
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

// AnchoredWhaleRetailRequest is the raw request for anchoredWhaleRetailDelta (Python AnchoredWhaleRetailRequest).
type AnchoredWhaleRetailRequest struct {
	Coin      string `form:"coin" validate:"required,min=1"`
	Exchange  string `form:"exchange"`
	Timeframe string `form:"timeframe" validate:"omitempty,oneof=1m 5m 15m 1h 4h 1d"`
	Limit     int    `form:"limit" validate:"omitempty,oneof=5 10 20 50 100 500 1000"`
	StartTime string `form:"startTime" validate:"omitempty,number"`
	EndTime   string `form:"endTime" validate:"omitempty,number"`
	Sort      string `form:"sort" validate:"omitempty,oneof=asc desc"`
	Anchor    string `form:"anchor" validate:"omitempty,oneof=1h 4h 1d"`
}

// BindAnchoredWhaleRetailRequest fills AnchoredWhaleRetailRequest from query.
func BindAnchoredWhaleRetailRequest(q url.Values) *AnchoredWhaleRetailRequest {
	req := &AnchoredWhaleRetailRequest{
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

// ValidateAnchoredWhaleRetailRequest runs go-validator on the request.
func ValidateAnchoredWhaleRetailRequest(req *AnchoredWhaleRetailRequest) (int, string) {
	if err := defaultValidate.Struct(req); err != nil {
		if errs, ok := err.(validator.ValidationErrors); ok && len(errs) > 0 {
			return http.StatusUnprocessableEntity, fieldErrorToMessage(errs[0])
		}
		return http.StatusUnprocessableEntity, err.Error()
	}
	return 0, ""
}

// TransformAnchoredWhaleRetailRequest converts to IndicatorQueryParams (single exchange); aligns startTime to anchor.
func TransformAnchoredWhaleRetailRequest(req *AnchoredWhaleRetailRequest) (service.IndicatorQueryParams, int, string) {
	p, status, msg := validateIndicatorBase(req.Coin, req.Exchange, strconv.Itoa(req.Limit), constants.AggregationSum, constants.CatalogTypeWhaleRetail, constants.MarketTypeAll)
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
