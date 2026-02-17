package validator

import (
	"net/http"
	"strings"

	"bitbucket.org/hyblock/go-api/internal/api/pipeline"
	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/pkg/constants"
)

// -------------------------------- Global Account Request --------------------------------
type GlobalAccountRequest struct {
	IndicatorBaseParams

	AdvanceFilter string `form:"advanceFilter" validate:"omitempty,oneof=none anchor_1h anchor_4h anchor_1d"`

	CatalogType string
	Params      service.IndicatorQueryParams
}

func (req *GlobalAccountRequest) Bind(r *http.Request) error {
	q := r.URL.Query()
	fillIndicatorBase(q, &req.IndicatorBaseParams)
	req.AdvanceFilter = strings.TrimSpace(strings.ToLower(q.Get("advanceFilter")))
	return nil
}

func (req *GlobalAccountRequest) SetDefaults() {
	setIndicatorBaseDefaults(&req.IndicatorBaseParams)
	if req.AdvanceFilter == "" {
		req.AdvanceFilter = AdvanceFilterNone
	}
}

func (req *GlobalAccountRequest) Validate() error {
	status, msg := validateStruct(req)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	if req.AdvanceFilter != "" && !validAdvanceFiltersVolumeDelta[req.AdvanceFilter] {
		return &pipeline.PipelineError{Status: http.StatusUnprocessableEntity, Message: "advanceFilter must be one of none, anchor_1h, anchor_4h, or anchor_1d"}
	}
	return nil
}

func (req *GlobalAccountRequest) Transform() error {
	catalogType := req.CatalogType
	exchanges, status, msg := resolveExchangesForCatalog(req.Exchange, req.Coin, catalogType, constants.MarketTypeAll)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	if len(exchanges) != 1 {
		return &pipeline.PipelineError{Status: http.StatusUnprocessableEntity, Message: "Only a single exchange is allowed for this endpoint"}
	}
	p := service.IndicatorQueryParams{
		Coin: req.Coin, Exchanges: exchanges, Limit: req.Limit, Timeframe: req.Timeframe, Sort: req.Sort,
		AdvanceFilter: req.AdvanceFilter, MarketTypes: constants.MarketTypeAll,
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

// -------------------------------- Anchored Global Account Request --------------------------------
type AnchoredGlobalAccountRequest struct {
	IndicatorBaseParams

	Anchor string `form:"anchor" validate:"omitempty,oneof=1h 4h 1d"`

	CatalogType string
	Params      service.IndicatorQueryParams
}

func (req *AnchoredGlobalAccountRequest) Bind(r *http.Request) error {
	q := r.URL.Query()
	fillIndicatorBase(q, &req.IndicatorBaseParams)
	req.Anchor = strings.TrimSpace(strings.ToLower(q.Get("anchor")))
	return nil
}

func (req *AnchoredGlobalAccountRequest) SetDefaults() {
	setIndicatorBaseDefaults(&req.IndicatorBaseParams)
	if req.Anchor == "" {
		req.Anchor = "1d"
	}
}

func (req *AnchoredGlobalAccountRequest) Validate() error {
	status, msg := validateStruct(req)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	return nil
}

func (req *AnchoredGlobalAccountRequest) Transform() error {
	catalogType := req.CatalogType
	exchanges, status, msg := resolveExchangesForCatalog(req.Exchange, req.Coin, catalogType, constants.MarketTypeAll)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	if len(exchanges) != 1 {
		return &pipeline.PipelineError{Status: http.StatusUnprocessableEntity, Message: "Only a single exchange is allowed for this endpoint"}
	}
	p := service.IndicatorQueryParams{
		Coin: req.Coin, Exchanges: exchanges, Limit: req.Limit, Timeframe: req.Timeframe, Sort: req.Sort,
		MarketTypes: constants.MarketTypeAll,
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
