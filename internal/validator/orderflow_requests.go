package validator

import (
	"net/http"
	"strings"
	"time"

	"bitbucket.org/hyblock/go-api/internal/api/pipeline"
	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/pkg/constants"
)

// --------------------------------------------------------------------------------------------------
// ----------------------------- Orderflow Volume Request -------------------------------------------

type OrderflowVolumeRequest struct {
	IndicatorBaseParams

	MarketTypes   string `form:"marketTypes" validate:"omitempty,oneof=all spot perpetuals"`
	AdvanceFilter string `form:"advanceFilter" validate:"omitempty,oneof=none normalize"`
	Bucket        string `form:"bucket"`

	CatalogType string
	Params      service.IndicatorQueryParams
}

func (req *OrderflowVolumeRequest) Bind(r *http.Request) error {
	q := r.URL.Query()
	fillIndicatorBase(q, &req.IndicatorBaseParams)
	req.MarketTypes = strings.TrimSpace(strings.ToLower(q.Get("marketTypes")))
	req.AdvanceFilter = strings.TrimSpace(strings.ToLower(q.Get("advanceFilter")))
	req.Bucket = strings.TrimSpace(q.Get("bucket"))
	return nil
}

func (req *OrderflowVolumeRequest) SetDefaults() {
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

func (req *OrderflowVolumeRequest) Validate() error {
	status, msg := validateStruct(req)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	return nil
}

func (req *OrderflowVolumeRequest) Transform() error {
	params, status, msg := toOrderflowParamsFromVolumeRequest(req.Coin, req.Exchange, req.MarketTypes, req.Limit, req.Timeframe, req.Sort, req.AdvanceFilter, req.Bucket, req.StartTime, req.EndTime, req.CatalogType)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	req.Params = params
	return nil
}

// --------------------------------------------------------------------------------------------------
// ----------------------------- Volume Delta Request ----------------------------------------------

type VolumeDeltaRequest struct {
	OrderflowVolumeRequest
	AdvanceFilter string `form:"advanceFilter" validate:"omitempty,oneof=none anchor_1h anchor_4h anchor_1d"`
	Result        VolumeDeltaResult
}

func (req *VolumeDeltaRequest) Bind(r *http.Request) error {
	q := r.URL.Query()
	fillIndicatorBase(q, &req.IndicatorBaseParams)
	req.MarketTypes = strings.TrimSpace(strings.ToLower(q.Get("marketTypes")))
	req.Bucket = strings.TrimSpace(q.Get("bucket"))
	req.AdvanceFilter = strings.TrimSpace(strings.ToLower(q.Get("advanceFilter")))
	return nil
}

func (req *VolumeDeltaRequest) SetDefaults() {
	setIndicatorBaseDefaults(&req.IndicatorBaseParams)
	if req.MarketTypes == "" {
		req.MarketTypes = constants.MarketTypeAll
	}
	if req.Bucket == "" {
		req.Bucket = "all"
	}
	if req.AdvanceFilter == "" {
		req.AdvanceFilter = constants.AdvanceFilterNone
	}
}

func (req *VolumeDeltaRequest) Validate() error {
	status, msg := validateStruct(req)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	return nil
}

func (req *VolumeDeltaRequest) Transform() error {
	catalogType := req.CatalogType
	if catalogType == "" {
		catalogType = constants.CatalogTypeVolumeDelta
	}
	params, status, msg := toOrderflowParamsFromVolumeRequest(req.Coin, req.Exchange, req.MarketTypes, req.Limit, req.Timeframe, req.Sort, req.AdvanceFilter, req.Bucket, req.StartTime, req.EndTime, catalogType)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	advanceFilter := req.AdvanceFilter
	if advanceFilter == "" {
		advanceFilter = AdvanceFilterNone
	}
	originalOpenTime := params.StartTime.Unix()
	if advanceFilter != AdvanceFilterNone {
		sec, _ := constants.AnchorSeconds(advanceFilter)
		if sec == 0 {
			sec = 3600
		}
		u := params.StartTime.Unix()
		params.StartTime = time.Unix(u-(u%sec), 0).UTC()
	}
	req.Result = VolumeDeltaResult{Params: params, AdvanceFilter: advanceFilter, OriginalOpenTime: originalOpenTime}
	return nil
}

// --------------------------------------------------------------------------------------------------
// ----------------------------- Anchored CVD Request ----------------------------------------------
type AnchoredCVDRequest struct {
	IndicatorBaseParams

	MarketTypes string `form:"marketTypes" validate:"omitempty,oneof=all spot perpetuals"`
	Bucket      string `form:"bucket"`
	Anchor      string `form:"anchor" validate:"omitempty,oneof=1h 4h 1d"`

	CatalogType string
	Result      AnchoredCVDResult
}

func (req *AnchoredCVDRequest) Bind(r *http.Request) error {
	q := r.URL.Query()
	fillIndicatorBase(q, &req.IndicatorBaseParams)
	req.MarketTypes = strings.TrimSpace(strings.ToLower(q.Get("marketTypes")))
	req.Bucket = strings.TrimSpace(q.Get("bucket"))
	req.Anchor = strings.TrimSpace(strings.ToLower(q.Get("anchor")))
	return nil
}

func (req *AnchoredCVDRequest) SetDefaults() {
	setIndicatorBaseDefaults(&req.IndicatorBaseParams)
	if req.MarketTypes == "" {
		req.MarketTypes = constants.MarketTypeAll
	}
	if req.Bucket == "" {
		req.Bucket = "all"
	}
	if req.Anchor == "" {
		req.Anchor = "1d"
	}
}

func (req *AnchoredCVDRequest) Validate() error {
	status, msg := validateStruct(req)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	return nil
}

func (req *AnchoredCVDRequest) Transform() error {
	catalogType := req.CatalogType
	if catalogType == "" {
		catalogType = constants.CatalogTypeAnchoredCVD
	}
	params, status, msg := toOrderflowParamsFromVolumeRequest(req.Coin, req.Exchange, req.MarketTypes, req.Limit, req.Timeframe, req.Sort, constants.AdvanceFilterNone, req.Bucket, req.StartTime, req.EndTime, catalogType)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	anchor := req.Anchor
	originalOpenTime := params.StartTime.Unix()
	sec, _ := constants.AnchorSeconds(anchor)
	if sec == 0 {
		sec = 86400
	}
	u := params.StartTime.Unix()
	params.StartTime = time.Unix(u-(u%sec), 0).UTC()
	req.Result = AnchoredCVDResult{Params: params, Anchor: anchor, OriginalOpenTime: originalOpenTime}
	return nil
}

// --------------------------------------------------------------------------------------------------
// ----------------------------- Orderflow No Bucket Request ----------------------------------------

type OrderflowNoBucketRequest struct {
	IndicatorBaseParams

	MarketTypes   string `form:"marketTypes" validate:"omitempty,oneof=all spot perpetuals"`
	AdvanceFilter string `form:"advanceFilter" validate:"omitempty,oneof=none normalize"`

	CatalogType string
	Params      service.IndicatorQueryParams
}

func (req *OrderflowNoBucketRequest) Bind(r *http.Request) error {
	q := r.URL.Query()
	fillIndicatorBase(q, &req.IndicatorBaseParams)
	req.MarketTypes = strings.TrimSpace(strings.ToLower(q.Get("marketTypes")))
	req.AdvanceFilter = strings.TrimSpace(strings.ToLower(q.Get("advanceFilter")))
	return nil
}

func (req *OrderflowNoBucketRequest) SetDefaults() {
	setIndicatorBaseDefaults(&req.IndicatorBaseParams)
	if req.MarketTypes == "" {
		req.MarketTypes = constants.MarketTypeAll
	}
	if req.AdvanceFilter == "" {
		req.AdvanceFilter = constants.AdvanceFilterNone
	}
}

func (req *OrderflowNoBucketRequest) Validate() error {
	status, msg := validateStruct(req)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	return nil
}

func (req *OrderflowNoBucketRequest) Transform() error {
	params, status, msg := toOrderflowParamsFromVolumeRequest(req.Coin, req.Exchange, req.MarketTypes, req.Limit, req.Timeframe, req.Sort, req.AdvanceFilter, "all", req.StartTime, req.EndTime, req.CatalogType)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	req.Params = params
	return nil
}

// --------------------------------------------------------------------------------------------------
// ----------------------------- Orderflow TOC / Participation Ratio Request ------------------------
// Python: TOCPRRequest uses MarketTypesPerpStableRequestModel (all, perp_stable, perp_coin only).
type OrderflowTOCPRRequest struct {
	IndicatorBaseParams

	MarketTypes   string `form:"marketTypes" validate:"omitempty,oneof=all perp_stable perp_coin"`
	AdvanceFilter string `form:"advanceFilter" validate:"omitempty,oneof=none normalize"`

	CatalogType string
	Params      service.IndicatorQueryParams
}

func (req *OrderflowTOCPRRequest) Bind(r *http.Request) error {
	q := r.URL.Query()
	fillIndicatorBase(q, &req.IndicatorBaseParams)
	req.MarketTypes = strings.TrimSpace(strings.ToLower(q.Get("marketTypes")))
	req.AdvanceFilter = strings.TrimSpace(strings.ToLower(q.Get("advanceFilter")))
	return nil
}

func (req *OrderflowTOCPRRequest) SetDefaults() {
	setIndicatorBaseDefaults(&req.IndicatorBaseParams)
	if req.MarketTypes == "" {
		req.MarketTypes = constants.MarketTypeAll
	}
	if req.AdvanceFilter == "" {
		req.AdvanceFilter = constants.AdvanceFilterNone
	}
}

func (req *OrderflowTOCPRRequest) Validate() error {
	status, msg := validateStruct(req)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	return nil
}

func (req *OrderflowTOCPRRequest) Transform() error {
	params, status, msg := toOrderflowParamsFromVolumeRequest(req.Coin, req.Exchange, req.MarketTypes, req.Limit, req.Timeframe, req.Sort, req.AdvanceFilter, "all", req.StartTime, req.EndTime, req.CatalogType)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	req.Params = params
	return nil
}

// --------------------------------------------------------------------------------------------------
// ----------------------------- Slippage Request ---------------------------------------------------
type SlippageRequest struct {
	OrderflowNoBucketRequest
	TradeType string `form:"tradeType" validate:"omitempty,oneof=all buy sell"`
}

func (req *SlippageRequest) Bind(r *http.Request) error {
	q := r.URL.Query()
	fillIndicatorBase(q, &req.IndicatorBaseParams)
	req.MarketTypes = strings.TrimSpace(strings.ToLower(q.Get("marketTypes")))
	req.AdvanceFilter = strings.TrimSpace(strings.ToLower(q.Get("advanceFilter")))
	req.TradeType = strings.TrimSpace(strings.ToLower(q.Get("tradeType")))
	return nil
}

func (req *SlippageRequest) SetDefaults() {
	setIndicatorBaseDefaults(&req.IndicatorBaseParams)
	if req.TradeType == "" {
		req.TradeType = constants.TradeTypeAll
	}
}

func (req *SlippageRequest) Validate() error {
	status, msg := validateStruct(req)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	return nil
}

func (req *SlippageRequest) Transform() error {
	catalogType := req.CatalogType
	if catalogType == "" {
		catalogType = constants.CatalogTypeSlippage
	}
	params, status, msg := toOrderflowParamsFromVolumeRequest(req.Coin, req.Exchange, req.MarketTypes, req.Limit, req.Timeframe, req.Sort, req.AdvanceFilter, "all", req.StartTime, req.EndTime, catalogType)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	params.TradeType = req.TradeType
	req.Params = params
	return nil
}

// --------------------------------------------------------------------------------------------------
// ----------------------------- Previous Level Request ----------------------------------------------
type PreviousLevelRequest struct {
	IndicatorBaseParams

	AdvanceFilter string `form:"advanceFilter" validate:"omitempty,oneof=none normalize"`

	CatalogType string
	Params      service.KlinesParams
}

func (req *PreviousLevelRequest) Bind(r *http.Request) error {
	q := r.URL.Query()
	fillIndicatorBase(q, &req.IndicatorBaseParams)
	req.AdvanceFilter = strings.TrimSpace(strings.ToLower(q.Get("advanceFilter")))
	return nil
}

func (req *PreviousLevelRequest) SetDefaults() {
	setIndicatorBaseDefaults(&req.IndicatorBaseParams)
	if req.AdvanceFilter == "" {
		req.AdvanceFilter = constants.AdvanceFilterNone
	}
}

func (req *PreviousLevelRequest) Validate() error {
	status, msg := validateStruct(req)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	return nil
}

func (req *PreviousLevelRequest) Transform() error {
	exchanges, status, msg := resolveExchangesForCatalog(req.Exchange, req.Coin, req.CatalogType, constants.MarketTypeAll)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	if len(exchanges) != 1 {
		return &pipeline.PipelineError{Status: http.StatusUnprocessableEntity, Message: "Only a single exchange is allowed for previous levels"}
	}
	params := service.KlinesParams{
		Coin:          req.Coin,
		Exchange:      exchanges[0],
		Limit:         req.Limit,
		Timeframe:     req.Timeframe,
		Sort:          req.Sort,
		AdvanceFilter: req.AdvanceFilter,
	}
	// Force 1d interval so start/end span full days and Mongo (1d $dateTrunc) returns data.
	interval1d := 24 * time.Hour
	currentTs := time.Now().UTC().Truncate(interval1d)
	startPtr, endPtr, status, msg := parseTimeRange(req.StartTime, req.EndTime, interval1d, currentTs)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	st, et := resolveTimeRange(startPtr, endPtr, params.Limit, interval1d, currentTs)
	params.StartTime = st.Unix()
	params.EndTime = et.Unix()
	params.Interval = int64(interval1d.Seconds())
	req.Params = params
	return nil
}

func toOrderflowParamsFromVolumeRequest(coin, exchange, marketTypes string, limit int, timeframe, sort, advanceFilter, bucketStr, startTimeStr, endTimeStr, catalogType string) (service.IndicatorQueryParams, int, string) {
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
