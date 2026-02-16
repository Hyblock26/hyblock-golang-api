// Package validator: true retail (trueRetailLongShort). Single exchange; advanceFilter: none | normalize (Python AdvanceFilterWithoutAnchorModel).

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

// TrueRetailRequest is the raw request for trueRetailLongShort (Python TrueRetailLongShortRequest).
// advanceFilter: none | normalize only.
type TrueRetailRequest struct {
	Coin          string `form:"coin" validate:"required,min=1"`
	Exchange      string `form:"exchange"`
	Timeframe     string `form:"timeframe" validate:"omitempty,oneof=1m 5m 15m 1h 4h 1d"`
	Limit         int    `form:"limit" validate:"omitempty,oneof=5 10 20 50 100 500 1000"`
	StartTime     string `form:"startTime" validate:"omitempty,number"`
	EndTime       string `form:"endTime" validate:"omitempty,number"`
	Sort          string `form:"sort" validate:"omitempty,oneof=asc desc"`
	AdvanceFilter string `form:"advanceFilter" validate:"omitempty,oneof=none normalize"`
}

// BindTrueRetailRequest fills TrueRetailRequest from query.
func BindTrueRetailRequest(q url.Values) *TrueRetailRequest {
	req := &TrueRetailRequest{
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

// ValidateTrueRetailRequest runs go-validator on the request.
func ValidateTrueRetailRequest(req *TrueRetailRequest) (int, string) {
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

// TransformTrueRetailRequest converts to IndicatorQueryParams (single exchange).
func TransformTrueRetailRequest(req *TrueRetailRequest) (service.IndicatorQueryParams, int, string) {
	p, status, msg := validateIndicatorBase(req.Coin, req.Exchange, strconv.Itoa(req.Limit), constants.AggregationSum, constants.CatalogTypeTrueRetail, constants.MarketTypeAll)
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
