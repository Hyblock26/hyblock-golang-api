package validator

import (
	"net/http"
	"strings"
	"time"

	v10 "github.com/go-playground/validator/v10"

	"bitbucket.org/hyblock/go-api/internal/api/pipeline"
	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/pkg/constants"
)

// ----------------------------- Liquidity Liquidation Request -------------------------------------------

type LiquidationRequest struct {
	IndicatorBaseParams

	MarketTypes   string `form:"marketTypes" validate:"omitempty,oneof=all perp_stable perp_coin"`
	AdvanceFilter string `form:"advanceFilter" validate:"omitempty,oneof=none normalize"`
	Bucket        string `form:"bucket"`

	CatalogType string
	Params      service.IndicatorQueryParams
}

func (req *LiquidationRequest) Bind(r *http.Request) error {
	q := r.URL.Query()
	fillIndicatorBase(q, &req.IndicatorBaseParams)
	req.MarketTypes = strings.TrimSpace(strings.ToLower(q.Get("marketTypes")))
	req.AdvanceFilter = strings.TrimSpace(strings.ToLower(q.Get("advanceFilter")))
	req.Bucket = strings.TrimSpace(q.Get("bucket"))
	return nil
}

func (req *LiquidationRequest) SetDefaults() {
	setIndicatorBaseDefaults(&req.IndicatorBaseParams)
	if req.MarketTypes == "" {
		req.MarketTypes = constants.MarketTypeAll
	}
	if req.AdvanceFilter == "" {
		req.AdvanceFilter = constants.AdvanceFilterNone
	}
	if req.Bucket == "" {
		req.Bucket = "all"
	}
}

func (req *LiquidationRequest) Validate() error {
	status, msg := validateStruct(req)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	return nil
}

func (req *LiquidationRequest) Transform() error {
	params, status, msg := toLiquidityParamsFromLiquidationRequest(req.Coin, req.Exchange, req.MarketTypes, req.Limit, req.Timeframe, req.Sort, req.AdvanceFilter, req.Bucket, req.StartTime, req.EndTime, req.CatalogType)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	req.Params = params
	return nil
}

func toLiquidityParamsFromLiquidationRequest(coin, exchange, marketTypes string, limit int, timeframe, sort, advanceFilter, bucketStr, startTimeStr, endTimeStr, catalogType string) (service.IndicatorQueryParams, int, string) {
	p := service.IndicatorQueryParams{
		Coin: coin, Limit: limit, Timeframe: timeframe, Sort: sort, MarketTypes: marketTypes, AdvanceFilter: advanceFilter,
	}
	exchanges, status, msg := resolveExchangesForCatalog(exchange, coin, catalogType, marketTypes)
	if status != 0 {
		return p, status, msg
	}
	p.Exchanges = exchanges

	buckets, status, msg := parseBucket(bucketStr)
	if status != 0 {
		return p, status, msg
	}
	p.Buckets = buckets
	intervalDur := constants.IntervalDuration(p.Timeframe)
	currentTs := time.Now().UTC().Truncate(intervalDur)
	startPtr, endPtr, status, msg := parseTimeRange(startTimeStr, endTimeStr, intervalDur, currentTs)
	if status != 0 {
		return p, status, msg
	}
	p.StartTime, p.EndTime = resolveTimeRange(startPtr, endPtr, p.Limit, intervalDur, currentTs)
	p.Interval = intervalDur
	return p, 0, ""
}

// -------------------------------- Average Leverage Request --------------------------------
type AvgLvgRequest struct {
	IndicatorBaseParams

	AdvanceFilter string `form:"advanceFilter" validate:"omitempty,oneof=none normalize"`

	CatalogType string
	Params      service.IndicatorQueryParams
}

func (req *AvgLvgRequest) Bind(r *http.Request) error {
	q := r.URL.Query()
	fillIndicatorBase(q, &req.IndicatorBaseParams)
	req.AdvanceFilter = strings.TrimSpace(strings.ToLower(q.Get("advanceFilter")))
	return nil
}

func (req *AvgLvgRequest) SetDefaults() {
	setIndicatorBaseDefaults(&req.IndicatorBaseParams)
	if req.AdvanceFilter == "" {
		req.AdvanceFilter = AdvanceFilterNone
	}
}

func (req *AvgLvgRequest) Validate() error {
	status, msg := validateStruct(req)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	return nil
}

func (req *AvgLvgRequest) Transform() error {
	catalogType := req.CatalogType
	exchanges, status, msg := resolveExchangesForCatalog(req.Exchange, req.Coin, catalogType, "")
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	if len(exchanges) != 1 {
		return &pipeline.PipelineError{Status: http.StatusUnprocessableEntity, Message: "Only a single exchange is allowed for this endpoint"}
	}
	p := service.IndicatorQueryParams{
		Coin: req.Coin, Exchanges: exchanges, Limit: req.Limit, Timeframe: req.Timeframe, Sort: req.Sort,
		AdvanceFilter: req.AdvanceFilter,
	}
	intervalDur := constants.IntervalDuration(req.Timeframe)
	currentTs := time.Now().UTC().Truncate(intervalDur)
	startPtr, endPtr, status, msg := parseTimeRange(req.StartTime, req.EndTime, intervalDur, currentTs)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	p.StartTime, p.EndTime = resolveTimeRange(startPtr, endPtr, p.Limit, intervalDur, currentTs)
	p.Interval = intervalDur
	if req.AdvanceFilter != AdvanceFilterNone {
		if sec, ok := constants.AnchorSeconds(req.AdvanceFilter); ok && sec > 0 {
			u := p.StartTime.Unix()
			p.StartTime = time.Unix(u-(u%sec), 0).UTC()
		}
	}
	req.Params = p
	return nil
}

// -------------------------------- Liq Level Count Size Request --------------------------------
type LiqLevelCountSizeRequest struct {
	IndicatorBaseParams

	AdvanceFilter string `form:"advanceFilter" validate:"omitempty,oneof=none normalize anchor_1h anchor_4h anchor_1d"`

	CatalogType string
	Params      service.IndicatorQueryParams
}

func (req *LiqLevelCountSizeRequest) Bind(r *http.Request) error {
	q := r.URL.Query()

	fillIndicatorBase(q, &req.IndicatorBaseParams)
	req.AdvanceFilter = strings.TrimSpace(strings.ToLower(q.Get("advanceFilter")))
	return nil
}

func (req *LiqLevelCountSizeRequest) SetDefaults() {
	setIndicatorBaseDefaults(&req.IndicatorBaseParams)
	if req.AdvanceFilter == "" {
		req.AdvanceFilter = AdvanceFilterNone
	}
}

func (req *LiqLevelCountSizeRequest) Validate() error {
	status, msg := validateStruct(req)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	return nil
}

func (req *LiqLevelCountSizeRequest) Transform() error {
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
	intervalDur := constants.IntervalDuration(req.Timeframe)
	currentTs := time.Now().UTC().Truncate(intervalDur)
	startPtr, endPtr, status, msg := parseTimeRange(req.StartTime, req.EndTime, intervalDur, currentTs)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	p.StartTime, p.EndTime = resolveTimeRange(startPtr, endPtr, p.Limit, intervalDur, currentTs)
	p.Interval = intervalDur
	if req.AdvanceFilter != AdvanceFilterNone {
		if sec, ok := constants.AnchorSeconds(req.AdvanceFilter); ok && sec > 0 {
			u := p.StartTime.Unix()
			p.StartTime = time.Unix(u-(u%sec), 0).UTC()
		}
	}
	req.Params = p
	return nil
}

// -------------------------------- Anchored Liq Level Size Count Request --------------------------------
type AnchoredLiqLevelCountSizeRequest struct {
	IndicatorBaseParams

	Anchor string `form:"anchor" validate:"omitempty,oneof=1h 4h 1d"`

	CatalogType string
	Params      service.IndicatorQueryParams
}

func (req *AnchoredLiqLevelCountSizeRequest) Bind(r *http.Request) error {
	q := r.URL.Query()
	fillIndicatorBase(q, &req.IndicatorBaseParams)
	req.Anchor = strings.TrimSpace(strings.ToLower(q.Get("anchor")))
	return nil
}

func (req *AnchoredLiqLevelCountSizeRequest) SetDefaults() {
	setIndicatorBaseDefaults(&req.IndicatorBaseParams)
	if req.Anchor == "" {
		req.Anchor = "1d"
	}
}

func (req *AnchoredLiqLevelCountSizeRequest) Validate() error {
	if err := defaultValidate.StructPartial(req, "Coin", "Exchange", "Timeframe", "Limit", "Sort", "StartTime", "EndTime", "Anchor"); err != nil {
		if errs, ok := err.(v10.ValidationErrors); ok && len(errs) > 0 {
			return &pipeline.PipelineError{Status: http.StatusUnprocessableEntity, Message: fieldErrorToMessage(errs[0])}
		}
		return &pipeline.PipelineError{Status: http.StatusUnprocessableEntity, Message: err.Error()}
	}
	return nil
}

func (req *AnchoredLiqLevelCountSizeRequest) Transform() error {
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
		Anchor: req.Anchor,
	}
	intervalDur := constants.IntervalDuration(req.Timeframe)
	currentTs := time.Now().UTC().Truncate(intervalDur)
	startPtr, endPtr, status, msg := parseTimeRange(req.StartTime, req.EndTime, intervalDur, currentTs)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	p.StartTime, p.EndTime = resolveTimeRange(startPtr, endPtr, p.Limit, intervalDur, currentTs)
	p.Interval = intervalDur
	if sec, ok := constants.AnchorSeconds(req.Anchor); ok && sec > 0 {
		u := p.StartTime.Unix()
		p.StartTime = time.Unix(u-(u%sec), 0).UTC()
	}
	req.Params = p
	return nil
}
