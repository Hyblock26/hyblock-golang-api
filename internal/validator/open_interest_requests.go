// Package validator: open interest (openInterest, openInterestDelta, anchoredOIDelta).
// Python: OpenInterestRequest (advanceFilter none|normalize, marketTypes), OpenInterestDeltaRequest (advanceFilter anchor), AnchoredOIDeltaRequest (anchor).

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

// openInterestBase holds common query params for all open interest endpoints.
type openInterestBase struct {
	Coin        string `form:"coin" validate:"required,min=1"`
	Exchange    string `form:"exchange"`
	Timeframe   string `form:"timeframe" validate:"omitempty,oneof=1m 5m 15m 1h 4h 1d"`
	Limit       int    `form:"limit" validate:"omitempty,oneof=5 10 20 50 100 500 1000"`
	StartTime   string `form:"startTime" validate:"omitempty,number"`
	EndTime     string `form:"endTime" validate:"omitempty,number"`
	Sort        string `form:"sort" validate:"omitempty,oneof=asc desc"`
	MarketTypes string `form:"marketTypes" validate:"omitempty,oneof=all perp_stable perp_coin"`
}

func bindOpenInterestBase(q url.Values) openInterestBase {
	b := openInterestBase{
		Coin:        strings.TrimSpace(strings.ToLower(q.Get("coin"))),
		Exchange:    strings.TrimSpace(q.Get("exchange")),
		Timeframe:   strings.TrimSpace(strings.ToLower(q.Get("timeframe"))),
		StartTime:   strings.TrimSpace(q.Get("startTime")),
		EndTime:     strings.TrimSpace(q.Get("endTime")),
		Sort:        strings.TrimSpace(strings.ToLower(q.Get("sort"))),
		MarketTypes: strings.TrimSpace(strings.ToLower(q.Get("marketTypes"))),
	}
	if b.Timeframe == "" {
		b.Timeframe = constants.Timeframe1m
	}
	if b.Sort == "" {
		b.Sort = constants.SortAsc
	}
	if b.MarketTypes == "" {
		b.MarketTypes = constants.MarketTypeAll
	}
	if l := q.Get("limit"); l != "" {
		if n, err := strconv.Atoi(strings.TrimSpace(l)); err == nil {
			b.Limit = n
		}
	}
	if b.Limit == 0 {
		b.Limit = constants.DefaultLimit
	}
	return b
}

// buildOpenInterestParams resolves time range and returns params and original StartTime (before any anchor alignment).
func buildOpenInterestParams(b *openInterestBase, catalogType string) (p service.IndicatorQueryParams, originalStart int64, status int, msg string) {
	p, status, msg = validateIndicatorBase(b.Coin, b.Exchange, strconv.Itoa(b.Limit), constants.AggregationSum, catalogType, b.MarketTypes)
	if status != 0 {
		return p, 0, status, msg
	}
	p.Timeframe = b.Timeframe
	p.Sort = b.Sort
	p.MarketTypes = b.MarketTypes
	p.Interval = int64(constants.Intervals[b.Timeframe])
	if p.Interval == 0 {
		p.Interval = 60
	}
	currentTs := nowUnix()
	if currentTs <= 0 {
		return service.IndicatorQueryParams{}, 0, http.StatusUnprocessableEntity, "invalid server time"
	}
	currentTs = roundDownTimestamp(currentTs, p.Interval)
	startPtr, endPtr, status, msg := parseTimeRange(b.StartTime, b.EndTime, p.Interval, currentTs)
	if status != 0 {
		return p, 0, status, msg
	}
	p.StartTime, p.EndTime = resolveTimeRange(startPtr, endPtr, p.Limit, p.Interval, currentTs)
	if p.StartTime < 0 || p.EndTime < 0 {
		return service.IndicatorQueryParams{}, 0, http.StatusUnprocessableEntity, "startTime and endTime must be valid (non-negative) unix timestamps"
	}
	return p, p.StartTime, 0, ""
}

// OpenInterestDeltaResult holds validated params, advanceFilter, and original open time for openInterestDelta slicing.
type OpenInterestDeltaResult struct {
	Params           service.IndicatorQueryParams
	AdvanceFilter    string
	OriginalOpenTime int64
}

// AnchoredOIDeltaResult holds validated params, anchor, and original open time for anchoredOIDelta slicing.
type AnchoredOIDeltaResult struct {
	Params           service.IndicatorQueryParams
	Anchor           string
	OriginalOpenTime int64
}

// OpenInterestRequest is the raw request for openInterest (Python OpenInterestRequest).
// advanceFilter: none | normalize; marketTypes: all | perp_stable | perp_coin. Multi-exchange.
type OpenInterestRequest struct {
	openInterestBase
	AdvanceFilter string `form:"advanceFilter" validate:"omitempty,oneof=none normalize"`
}

// BindOpenInterestRequest fills OpenInterestRequest from query.
func BindOpenInterestRequest(q url.Values) *OpenInterestRequest {
	req := &OpenInterestRequest{openInterestBase: bindOpenInterestBase(q)}
	req.AdvanceFilter = strings.TrimSpace(strings.ToLower(q.Get("advanceFilter")))
	if req.AdvanceFilter == "" {
		req.AdvanceFilter = constants.AdvanceFilterNone
	}
	return req
}

// ValidateOpenInterestRequest runs go-validator on the request.
func ValidateOpenInterestRequest(req *OpenInterestRequest) (int, string) {
	if err := defaultValidate.Struct(req); err != nil {
		if errs, ok := err.(validator.ValidationErrors); ok && len(errs) > 0 {
			return http.StatusUnprocessableEntity, fieldErrorToMessage(errs[0])
		}
		return http.StatusUnprocessableEntity, err.Error()
	}
	if req.AdvanceFilter != "" && !constants.AllowedAdvanceFilterNoneNormalize[req.AdvanceFilter] {
		return http.StatusUnprocessableEntity, "advanceFilter must be one of none or normalize"
	}
	if req.MarketTypes != "" && !constants.AllowedMarketTypesPerpStable[req.MarketTypes] {
		return http.StatusUnprocessableEntity, "marketTypes must be one of all, perp_stable, or perp_coin"
	}
	return 0, ""
}

// TransformOpenInterestRequest converts to IndicatorQueryParams (multi-exchange).
func TransformOpenInterestRequest(req *OpenInterestRequest) (service.IndicatorQueryParams, int, string) {
	p, _, status, msg := buildOpenInterestParams(&req.openInterestBase, constants.CatalogTypeGlobalOpenInterest)
	if status != 0 {
		return p, status, msg
	}
	p.AdvanceFilter = req.AdvanceFilter
	return p, 0, ""
}

// OpenInterestDeltaRequest is the raw request for openInterestDelta (Python OpenInterestDeltaRequest).
// advanceFilter: none | anchor_1h | anchor_4h | anchor_1d; marketTypes. Multi-exchange.
type OpenInterestDeltaRequest struct {
	openInterestBase
	AdvanceFilter string `form:"advanceFilter" validate:"omitempty,oneof=none anchor_1h anchor_4h anchor_1d"`
}

// BindOpenInterestDeltaRequest fills OpenInterestDeltaRequest from query.
func BindOpenInterestDeltaRequest(q url.Values) *OpenInterestDeltaRequest {
	req := &OpenInterestDeltaRequest{openInterestBase: bindOpenInterestBase(q)}
	req.AdvanceFilter = strings.TrimSpace(strings.ToLower(q.Get("advanceFilter")))
	if req.AdvanceFilter == "" {
		req.AdvanceFilter = AdvanceFilterNone
	}
	return req
}

// ValidateOpenInterestDeltaRequest runs go-validator on the request.
func ValidateOpenInterestDeltaRequest(req *OpenInterestDeltaRequest) (int, string) {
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

// TransformOpenInterestDeltaRequest converts to OpenInterestDeltaResult (params, advanceFilter, originalOpenTime for slicing).
func TransformOpenInterestDeltaRequest(req *OpenInterestDeltaRequest) (OpenInterestDeltaResult, int, string) {
	p, originalOpenTime, status, msg := buildOpenInterestParams(&req.openInterestBase, constants.CatalogTypeOpenInterestDelta)
	if status != 0 {
		return OpenInterestDeltaResult{}, status, msg
	}
	if req.AdvanceFilter != AdvanceFilterNone {
		if sec, ok := constants.AnchorSeconds[req.AdvanceFilter]; ok && sec > 0 {
			p.StartTime = p.StartTime - (p.StartTime % sec)
		}
	}
	return OpenInterestDeltaResult{Params: p, AdvanceFilter: req.AdvanceFilter, OriginalOpenTime: originalOpenTime}, 0, ""
}

// AnchoredOIDeltaRequest is the raw request for anchoredOIDelta (Python AnchoredOIDeltaRequest).
// anchor: 1h | 4h | 1d; marketTypes. Multi-exchange.
type AnchoredOIDeltaRequest struct {
	openInterestBase
	Anchor string `form:"anchor" validate:"omitempty,oneof=1h 4h 1d"`
}

// BindAnchoredOIDeltaRequest fills AnchoredOIDeltaRequest from query.
func BindAnchoredOIDeltaRequest(q url.Values) *AnchoredOIDeltaRequest {
	req := &AnchoredOIDeltaRequest{openInterestBase: bindOpenInterestBase(q)}
	req.Anchor = strings.TrimSpace(strings.ToLower(q.Get("anchor")))
	if req.Anchor == "" {
		req.Anchor = "1d"
	}
	return req
}

// ValidateAnchoredOIDeltaRequest runs go-validator on the request.
func ValidateAnchoredOIDeltaRequest(req *AnchoredOIDeltaRequest) (int, string) {
	if err := defaultValidate.Struct(req); err != nil {
		if errs, ok := err.(validator.ValidationErrors); ok && len(errs) > 0 {
			return http.StatusUnprocessableEntity, fieldErrorToMessage(errs[0])
		}
		return http.StatusUnprocessableEntity, err.Error()
	}
	if req.Anchor != "" && !validAnchors[req.Anchor] {
		return http.StatusUnprocessableEntity, "anchor must be one of 1h, 4h, or 1d"
	}
	if req.MarketTypes != "" && !constants.AllowedMarketTypesPerpStable[req.MarketTypes] {
		return http.StatusUnprocessableEntity, "marketTypes must be one of all, perp_stable, or perp_coin"
	}
	return 0, ""
}

// TransformAnchoredOIDeltaRequest converts to AnchoredOIDeltaResult (params, anchor, originalOpenTime for slicing).
func TransformAnchoredOIDeltaRequest(req *AnchoredOIDeltaRequest) (AnchoredOIDeltaResult, int, string) {
	p, originalOpenTime, status, msg := buildOpenInterestParams(&req.openInterestBase, constants.CatalogTypeAnchoredOpenInterest)
	if status != 0 {
		return AnchoredOIDeltaResult{}, status, msg
	}
	sec := constants.AnchorSeconds[req.Anchor]
	if sec == 0 {
		sec = 86400
	}
	p.StartTime = p.StartTime - (p.StartTime % sec)
	return AnchoredOIDeltaResult{Params: p, Anchor: req.Anchor, OriginalOpenTime: originalOpenTime}, 0, ""
}
