// Package validator: funding rate request uses Bind/Validate/Transform pipeline like orderflow.

package validator

import (
	"net/http"
	"strings"

	"bitbucket.org/hyblock/go-api/internal/api/pipeline"
	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/pkg/constants"
)

type FundingRateRequest struct {
	IndicatorBaseParams

	AggregationType string `form:"aggregationType" validate:"omitempty,oneof=sum average"`
	MarketTypes     string `form:"marketTypes" validate:"omitempty,oneof=all perp_stable perp_coin"`
	AdvanceFilter   string `form:"advanceFilter" validate:"omitempty,oneof=none normalize"`

	CatalogType string
	Params      service.IndicatorQueryParams
}

func (req *FundingRateRequest) Bind(r *http.Request) error {
	q := r.URL.Query()
	fillIndicatorBase(q, &req.IndicatorBaseParams)
	req.AggregationType = strings.TrimSpace(strings.ToLower(q.Get("aggregationType")))
	req.MarketTypes = strings.TrimSpace(strings.ToLower(q.Get("marketTypes")))
	req.AdvanceFilter = strings.TrimSpace(strings.ToLower(q.Get("advanceFilter")))
	return nil
}

func (req *FundingRateRequest) SetDefaults() {
	setIndicatorBaseDefaults(&req.IndicatorBaseParams)
	if req.MarketTypes == "" {
		req.MarketTypes = constants.MarketTypeAll
	}
	if req.AdvanceFilter == "" {
		req.AdvanceFilter = constants.AdvanceFilterNone
	}
	if req.AggregationType == "" {
		req.AggregationType = constants.AggregationSum
	}
}

func (req *FundingRateRequest) Validate() error {
	status, msg := validateStruct(req)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	return nil
}

func (req *FundingRateRequest) Transform() error {
	params, status, msg := toFundingRateParams(req.Coin, req.Exchange, req.MarketTypes, req.Limit, req.Timeframe, req.Sort, req.AggregationType, req.AdvanceFilter, req.StartTime, req.EndTime, req.CatalogType)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	req.Params = params
	return nil
}

func toFundingRateParams(coin, exchange, marketTypes string, limit int, timeframe, sort, aggregationType, advanceFilter, startTimeStr, endTimeStr, catalogType string) (service.IndicatorQueryParams, int, string) {
	p := service.IndicatorQueryParams{
		Coin: coin, Limit: limit, Timeframe: timeframe, Sort: sort, MarketTypes: marketTypes, AdvanceFilter: advanceFilter, AggregationType: aggregationType,
	}
	exchanges, status, msg := resolveExchangesForCatalog(exchange, coin, catalogType, marketTypes)
	if status != 0 {
		return p, status, msg
	}
	p.Exchanges = exchanges
	interval := int64(constants.Intervals[p.Timeframe])
	if interval == 0 {
		interval = 60
	}
	p.Interval = interval
	currentTs := roundDownTimestamp(nowUnix(), interval)
	startPtr, endPtr, status, msg := parseTimeRange(startTimeStr, endTimeStr, interval, currentTs)
	if status != 0 {
		return p, status, msg
	}
	p.StartTime, p.EndTime = resolveTimeRange(startPtr, endPtr, p.Limit, interval, currentTs)
	return p, 0, ""
}
