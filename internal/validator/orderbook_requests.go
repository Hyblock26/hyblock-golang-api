// Package validator: orderbook request structs use Bind/Validate/Transform (go-playground/validator for format/enums).

package validator

import (
	"net/http"
	"strings"

	"bitbucket.org/hyblock/go-api/internal/api/pipeline"
	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/pkg/constants"
)

type OrderbookRequest struct {
	IndicatorBaseParams

	Depth         string `form:"depth"` // optional: quote, full, or one or two of 1,2,5,10,20 (e.g. 0,5 or 1,5); validated in Validate
	MarketTypes   string `form:"marketTypes" validate:"omitempty,oneof=all perp_stable perp_coin"`
	AdvanceFilter string `form:"advanceFilter" validate:"omitempty,oneof=none normalize"`

	CatalogType string
	Params      service.OrderbookParams
}

func (req *OrderbookRequest) Bind(r *http.Request) error {
	q := r.URL.Query()
	fillIndicatorBase(q, &req.IndicatorBaseParams)
	req.Depth = strings.TrimSpace(q.Get("depth"))
	req.MarketTypes = strings.TrimSpace(strings.ToLower(q.Get("marketTypes")))
	req.AdvanceFilter = strings.TrimSpace(strings.ToLower(q.Get("advanceFilter")))
	return nil
}

func (req *OrderbookRequest) SetDefaults() {
	setIndicatorBaseDefaults(&req.IndicatorBaseParams)
	if req.MarketTypes == "" {
		req.MarketTypes = constants.MarketTypeAll
	}
	if req.AdvanceFilter == "" {
		req.AdvanceFilter = constants.AdvanceFilterNone
	}
	if req.Depth == "" {
		req.Depth = "0,5"
	}
	// Global orderbook endpoints default coin to btc when empty.
	if req.Coin == "" && isGlobalOrderbookCatalog(req.CatalogType) {
		req.Coin = "btc"
	}
}

func isGlobalOrderbookCatalog(catalogType string) bool {
	switch catalogType {
	case constants.CatalogTypeGlobalBidAsk, constants.CatalogTypeGlobalBidAskRatio,
		constants.CatalogTypeGlobalBidAskDelta, constants.CatalogTypeGlobalBidAskRatioIncreaseDecrease,
		constants.CatalogTypeGlobalCombinedBook, constants.CatalogTypeGlobalBidsIncreaseDecrease,
		constants.CatalogTypeGlobalAsksIncreaseDecrease:
		return true
	default:
		return false
	}
}

func (req *OrderbookRequest) Validate() error {
	status, msg := validateStruct(req)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	if status, msg := validateOrderbookDepth(req.Depth); status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	return nil
}

func (req *OrderbookRequest) Transform() error {
	var params service.OrderbookParams
	var status int
	var msg string
	if req.CatalogType == constants.CatalogTypeBestBidAsk {
		params, status, msg = TransformOrderbookRequestSingleExchange(req, req.CatalogType)
	} else {
		params, status, msg = TransformOrderbookRequest(req, req.CatalogType)
	}
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	req.Params = params
	return nil
}

const depthValidMsg = "depth must be quote, full, or one or two of 1, 2, 5, 10, 20 (e.g. 0,5 or 1,5)"

func validateOrderbookDepth(depth string) (int, string) {
	depth = strings.TrimSpace(depth)
	if depth == "" {
		return 0, ""
	}
	list := ParseDepth(depth)
	if list == nil || len(list) == 0 {
		return http.StatusUnprocessableEntity, depthValidMsg
	}
	if len(list) > 2 {
		return http.StatusUnprocessableEntity, depthValidMsg
	}
	return 0, ""
}

func TransformOrderbookRequest(req *OrderbookRequest, catalogType string) (service.OrderbookParams, int, string) {
	interval := int64(constants.Intervals[req.Timeframe])
	if interval == 0 {
		interval = 60
	}
	p := service.OrderbookParams{
		Coin:          req.Coin,
		Limit:         req.Limit,
		Timeframe:     req.Timeframe,
		Interval:      interval,
		Sort:          req.Sort,
		MarketTypes:   req.MarketTypes,
		AdvanceFilter: req.AdvanceFilter,
	}
	if req.Depth != "" {
		p.Depth = ParseDepth(req.Depth)
	}
	exchanges, status, msg := resolveExchangesForCatalog(req.Exchange, req.Coin, catalogType, p.MarketTypes)
	if status != 0 {
		return p, status, msg
	}
	p.Exchanges = exchanges

	currentTs := roundDownTimestamp(nowUnix(), p.Interval)
	startPtr, endPtr, status, msg := parseTimeRange(req.StartTime, req.EndTime, p.Interval, currentTs)
	if status != 0 {
		return p, status, msg
	}
	p.StartTime, p.EndTime = resolveTimeRange(startPtr, endPtr, p.Limit, p.Interval, currentTs)
	return p, 0, ""
}

func TransformOrderbookRequestSingleExchange(req *OrderbookRequest, catalogType string) (service.OrderbookParams, int, string) {
	params, status, msg := TransformOrderbookRequest(req, catalogType)
	if status != 0 {
		return params, status, msg
	}
	if len(params.Exchanges) != 1 {
		return service.OrderbookParams{}, http.StatusUnprocessableEntity, "Only a single exchange is allowed for this endpoint"
	}
	return params, 0, ""
}
