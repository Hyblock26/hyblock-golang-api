// Package validator: net long short (netLongShort, netLongShortDelta, anchoredCLS, anchoredCLSD).
// Multi-exchange; advanceFilter for netLongShort/Delta (Python NetLongShortRequest); anchor for anchored (Python AnchoredGlobalLongShortRequest).

package validator

import (
	"net/http"
	"strings"

	"bitbucket.org/hyblock/go-api/internal/api/pipeline"
	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/pkg/constants"
)

// -------------------------------- Net Long Short Request --------------------------------
type NetLongShortRequest struct {
	IndicatorBaseParams

	AdvanceFilter string `form:"advanceFilter" validate:"omitempty,oneof=none anchor_1h anchor_4h anchor_1d"`
	MarketTypes   string `form:"marketTypes" validate:"omitempty,oneof=all perp_stable perp_coin"`

	CatalogType string
	Params      service.IndicatorQueryParams
}

func (req *NetLongShortRequest) Bind(r *http.Request) error {
	q := r.URL.Query()
	fillIndicatorBase(q, &req.IndicatorBaseParams)
	req.AdvanceFilter = strings.TrimSpace(strings.ToLower(q.Get("advanceFilter")))
	req.MarketTypes = strings.TrimSpace(strings.ToLower(q.Get("marketTypes")))
	return nil
}

func (req *NetLongShortRequest) SetDefaults() {
	setIndicatorBaseDefaults(&req.IndicatorBaseParams)
	if req.AdvanceFilter == "" {
		req.AdvanceFilter = AdvanceFilterNone
	}
	if req.MarketTypes == "" {
		req.MarketTypes = constants.MarketTypeAll
	}
}

func (req *NetLongShortRequest) Validate() error {
	status, msg := validateStruct(req)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	return nil
}

func (req *NetLongShortRequest) Transform() error {
	catalogType := req.CatalogType
	marketTypes := req.MarketTypes
	exchanges, status, msg := resolveExchangesForCatalog(req.Exchange, req.Coin, catalogType, marketTypes)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	p := service.IndicatorQueryParams{
		Coin: req.Coin, Exchanges: exchanges, Limit: req.Limit, Timeframe: req.Timeframe, Sort: req.Sort,
		AdvanceFilter: req.AdvanceFilter, MarketTypes: marketTypes,
	}
	p.Interval = int64(constants.Intervals[req.Timeframe])
	if p.Interval == 0 {
		p.Interval = 60
	}
	currentTs := nowUnix()
	if currentTs <= 0 {
		return &pipeline.PipelineError{Status: http.StatusUnprocessableEntity, Message: "invalid server time"}
	}
	currentTs = roundDownTimestamp(currentTs, p.Interval)
	startPtr, endPtr, status, msg := parseTimeRange(req.StartTime, req.EndTime, p.Interval, currentTs)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	p.StartTime, p.EndTime = resolveTimeRange(startPtr, endPtr, p.Limit, p.Interval, currentTs)
	if p.StartTime < 0 || p.EndTime < 0 {
		return &pipeline.PipelineError{Status: http.StatusUnprocessableEntity, Message: "startTime and endTime must be valid (non-negative) unix timestamps"}
	}
	if req.AdvanceFilter != AdvanceFilterNone {
		if sec, ok := constants.AnchorSeconds[req.AdvanceFilter]; ok && sec > 0 {
			p.StartTime = p.StartTime - (p.StartTime % sec)
		}
	}
	req.Params = p
	return nil
}

// -------------------------------- Anchored Net Long Short Request --------------------------------
type AnchoredNetLongShortRequest struct {
	IndicatorBaseParams

	Anchor      string `form:"anchor" validate:"omitempty,oneof=1h 4h 1d"`
	MarketTypes string `form:"marketTypes" validate:"omitempty,oneof=all perp_stable perp_coin"`

	CatalogType string
	Params      service.IndicatorQueryParams
}

func (req *AnchoredNetLongShortRequest) Bind(r *http.Request) error {
	q := r.URL.Query()
	fillIndicatorBase(q, &req.IndicatorBaseParams)
	req.Anchor = strings.TrimSpace(strings.ToLower(q.Get("anchor")))
	req.MarketTypes = strings.TrimSpace(strings.ToLower(q.Get("marketTypes")))
	return nil
}

func (req *AnchoredNetLongShortRequest) SetDefaults() {
	setIndicatorBaseDefaults(&req.IndicatorBaseParams)
	if req.Anchor == "" {
		req.Anchor = "1d"
	}
	if req.MarketTypes == "" {
		req.MarketTypes = constants.MarketTypeAll
	}
}

func (req *AnchoredNetLongShortRequest) Validate() error {
	status, msg := validateStruct(req)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	return nil
}

func (req *AnchoredNetLongShortRequest) Transform() error {
	catalogType := req.CatalogType
	if catalogType == "" {
		catalogType = constants.CatalogTypeGlobalNetLongShort
	}
	marketTypes := req.MarketTypes
	if marketTypes == "" {
		marketTypes = constants.MarketTypeAll
	}
	exchanges, status, msg := resolveExchangesForCatalog(req.Exchange, req.Coin, catalogType, marketTypes)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	p := service.IndicatorQueryParams{
		Coin: req.Coin, Exchanges: exchanges, Limit: req.Limit, Timeframe: req.Timeframe, Sort: req.Sort,
		MarketTypes: marketTypes,
	}
	p.Interval = int64(constants.Intervals[req.Timeframe])
	if p.Interval == 0 {
		p.Interval = 60
	}
	currentTs := nowUnix()
	if currentTs <= 0 {
		return &pipeline.PipelineError{Status: http.StatusUnprocessableEntity, Message: "invalid server time"}
	}
	currentTs = roundDownTimestamp(currentTs, p.Interval)
	startPtr, endPtr, status, msg := parseTimeRange(req.StartTime, req.EndTime, p.Interval, currentTs)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	p.StartTime, p.EndTime = resolveTimeRange(startPtr, endPtr, p.Limit, p.Interval, currentTs)
	if p.StartTime < 0 || p.EndTime < 0 {
		return &pipeline.PipelineError{Status: http.StatusUnprocessableEntity, Message: "startTime and endTime must be valid (non-negative) unix timestamps"}
	}
	if sec, ok := constants.AnchorSeconds[req.Anchor]; ok && sec > 0 {
		p.StartTime = p.StartTime - (p.StartTime % sec)
	}
	req.Params = p
	return nil
}
