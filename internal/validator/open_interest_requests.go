// Package validator: open interest (openInterest, openInterestDelta, anchoredOIDelta).
// Python: OpenInterestRequest (advanceFilter none|normalize, marketTypes), OpenInterestDeltaRequest (advanceFilter anchor), AnchoredOIDeltaRequest (anchor).

package validator

import (
	"net/http"
	"strings"

	"bitbucket.org/hyblock/go-api/internal/api/pipeline"
	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/pkg/constants"
)

// buildOpenInterestParams builds params from base + exchanges and resolves time range. Returns original StartTime (before any anchor alignment).
func buildOpenInterestParams(b *IndicatorBaseParams, marketTypes string, exchanges []string) (p service.IndicatorQueryParams, originalStart int64, status int, msg string) {
	mt := marketTypes
	if mt == "" {
		mt = constants.MarketTypeAll
	}
	p = service.IndicatorQueryParams{
		Coin: b.Coin, Exchanges: exchanges, Limit: b.Limit, Timeframe: b.Timeframe, Sort: b.Sort, MarketTypes: mt,
	}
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

// -------------------------------- Open Interest Request --------------------------------
type OpenInterestRequest struct {
	IndicatorBaseParams
	MarketTypes   string `form:"marketTypes" validate:"omitempty,oneof=all perp_stable perp_coin"`
	AdvanceFilter string `form:"advanceFilter" validate:"omitempty,oneof=none normalize"`

	CatalogType string
	Params      service.IndicatorQueryParams
}

func (req *OpenInterestRequest) Bind(r *http.Request) error {
	q := r.URL.Query()
	fillIndicatorBase(q, &req.IndicatorBaseParams)
	req.MarketTypes = strings.TrimSpace(strings.ToLower(q.Get("marketTypes")))
	req.AdvanceFilter = strings.TrimSpace(strings.ToLower(q.Get("advanceFilter")))
	return nil
}

func (req *OpenInterestRequest) SetDefaults() {
	setIndicatorBaseDefaults(&req.IndicatorBaseParams)
	if req.MarketTypes == "" {
		req.MarketTypes = constants.MarketTypeAll
	}
	if req.AdvanceFilter == "" {
		req.AdvanceFilter = constants.AdvanceFilterNone
	}
}

func (req *OpenInterestRequest) Validate() error {
	status, msg := validateStruct(req)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}

	return nil
}

func (req *OpenInterestRequest) Transform() error {
	catalogType := req.CatalogType
	marketTypes := req.MarketTypes
	exchanges, status, msg := resolveExchangesForCatalog(req.Exchange, req.Coin, catalogType, marketTypes)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	p, _, status, msg := buildOpenInterestParams(&req.IndicatorBaseParams, marketTypes, exchanges)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	p.AdvanceFilter = req.AdvanceFilter
	req.Params = p
	return nil
}

// -------------------------------- Open Interest Delta Request --------------------------------
type OpenInterestDeltaRequest struct {
	IndicatorBaseParams
	MarketTypes   string `form:"marketTypes" validate:"omitempty,oneof=all perp_stable perp_coin"`
	AdvanceFilter string `form:"advanceFilter" validate:"omitempty,oneof=none anchor_1h anchor_4h anchor_1d"`

	CatalogType      string
	Params           service.IndicatorQueryParams
	OriginalOpenTime int64
}

func (req *OpenInterestDeltaRequest) Bind(r *http.Request) error {
	q := r.URL.Query()
	fillIndicatorBase(q, &req.IndicatorBaseParams)
	req.MarketTypes = strings.TrimSpace(strings.ToLower(q.Get("marketTypes")))
	req.AdvanceFilter = strings.TrimSpace(strings.ToLower(q.Get("advanceFilter")))
	return nil
}

func (req *OpenInterestDeltaRequest) SetDefaults() {
	setIndicatorBaseDefaults(&req.IndicatorBaseParams)
	if req.MarketTypes == "" {
		req.MarketTypes = constants.MarketTypeAll
	}
	if req.AdvanceFilter == "" {
		req.AdvanceFilter = AdvanceFilterNone
	}
}

func (req *OpenInterestDeltaRequest) Validate() error {
	status, msg := validateStruct(req)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	return nil
}

func (req *OpenInterestDeltaRequest) Transform() error {
	catalogType := req.CatalogType
	marketTypes := req.MarketTypes
	exchanges, status, msg := resolveExchangesForCatalog(req.Exchange, req.Coin, catalogType, marketTypes)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	p, originalOpenTime, status, msg := buildOpenInterestParams(&req.IndicatorBaseParams, marketTypes, exchanges)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	if req.AdvanceFilter != AdvanceFilterNone {
		if sec, ok := constants.AnchorSeconds[req.AdvanceFilter]; ok && sec > 0 {
			p.StartTime = p.StartTime - (p.StartTime % sec)
		}
	}
	req.Params = p
	req.OriginalOpenTime = originalOpenTime
	return nil
}

// -------------------------------- Anc	hored Open Interest Delta Request --------------------------------
type AnchoredOIDeltaRequest struct {
	IndicatorBaseParams
	MarketTypes string `form:"marketTypes" validate:"omitempty,oneof=all perp_stable perp_coin"`
	Anchor      string `form:"anchor" validate:"omitempty,oneof=1h 4h 1d"`

	CatalogType      string
	Params           service.IndicatorQueryParams
	OriginalOpenTime int64
}

func (req *AnchoredOIDeltaRequest) Bind(r *http.Request) error {
	q := r.URL.Query()
	fillIndicatorBase(q, &req.IndicatorBaseParams)
	req.MarketTypes = strings.TrimSpace(strings.ToLower(q.Get("marketTypes")))
	req.Anchor = strings.TrimSpace(strings.ToLower(q.Get("anchor")))
	return nil
}

func (req *AnchoredOIDeltaRequest) SetDefaults() {
	setIndicatorBaseDefaults(&req.IndicatorBaseParams)
	if req.MarketTypes == "" {
		req.MarketTypes = constants.MarketTypeAll
	}
	if req.Anchor == "" {
		req.Anchor = "1d"
	}
}

func (req *AnchoredOIDeltaRequest) Validate() error {
	status, msg := validateStruct(req)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	return nil
}

func (req *AnchoredOIDeltaRequest) Transform() error {
	catalogType := req.CatalogType
	marketTypes := req.MarketTypes
	exchanges, status, msg := resolveExchangesForCatalog(req.Exchange, req.Coin, catalogType, marketTypes)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	p, originalOpenTime, status, msg := buildOpenInterestParams(&req.IndicatorBaseParams, marketTypes, exchanges)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	sec := constants.AnchorSeconds[req.Anchor]
	if sec == 0 {
		sec = 86400
	}
	p.StartTime = p.StartTime - (p.StartTime % sec)
	req.Params = p
	req.OriginalOpenTime = originalOpenTime
	return nil
}
