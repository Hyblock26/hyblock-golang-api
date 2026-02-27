package validator

import (
	"net/http"
	"strings"
	"time"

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
