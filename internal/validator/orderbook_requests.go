// Package validator: orderbook request structs use Bind/Validate/Transform (go-playground/validator for format/enums).

package validator

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/internal/catalog"
	"bitbucket.org/hyblock/go-api/pkg/constants"
	"github.com/go-playground/validator/v10"
)

// OrderbookRequest is the raw request for orderbook endpoints.
// Params: coin, exchange, timeframe, limit, startTime, endTime, sort, depth, marketTypes, advanceFilter (match Python OBRequest).
type OrderbookRequest struct {
	Coin          string `form:"coin" validate:"required,min=1"`
	Exchange      string `form:"exchange"`
	Timeframe     string `form:"timeframe" validate:"omitempty,oneof=1m 5m 15m 1h 4h 1d"`
	Limit         int    `form:"limit" validate:"omitempty,oneof=5 10 20 50 100 500 1000"`
	StartTime     string `form:"startTime" validate:"omitempty,number"`
	EndTime       string `form:"endTime" validate:"omitempty,number"`
	Sort          string `form:"sort" validate:"omitempty,oneof=asc desc"`
	Depth         string `form:"depth"` // optional: quote, full, or one or two of 1,2,5,10,20 (e.g. 0,5 or 1,5); validated in Transform
	MarketTypes   string `form:"marketTypes" validate:"omitempty,oneof=all perp_stable perp_coin"`
	AdvanceFilter string `form:"advanceFilter" validate:"omitempty,oneof=none normalize"`
}

// BindOrderbookRequest fills OrderbookRequest from query with defaults (Python OBRequest).
func BindOrderbookRequest(q url.Values) *OrderbookRequest {
	req := &OrderbookRequest{
		Coin:          strings.TrimSpace(strings.ToLower(q.Get("coin"))),
		Exchange:      strings.TrimSpace(q.Get("exchange")),
		Timeframe:     strings.TrimSpace(strings.ToLower(q.Get("timeframe"))),
		StartTime:     strings.TrimSpace(q.Get("startTime")),
		EndTime:       strings.TrimSpace(q.Get("endTime")),
		Sort:          strings.TrimSpace(strings.ToLower(q.Get("sort"))),
		Depth:         strings.TrimSpace(q.Get("depth")),
		MarketTypes:   strings.TrimSpace(strings.ToLower(q.Get("marketTypes"))),
		AdvanceFilter: strings.TrimSpace(strings.ToLower(q.Get("advanceFilter"))),
	}
	if req.Timeframe == "" {
		req.Timeframe = constants.Timeframe1m
	}
	if req.Sort == "" {
		req.Sort = constants.SortAsc
	}
	if req.MarketTypes == "" {
		req.MarketTypes = constants.MarketTypeAll
	}
	if req.AdvanceFilter == "" {
		req.AdvanceFilter = constants.AdvanceFilterNone
	}
	if req.Depth == "" {
		req.Depth = "0,5"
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

// BindGlobalOrderbookRequest fills OrderbookRequest from query; defaults coin to "btc" when empty (global orderbook).
func BindGlobalOrderbookRequest(q url.Values) *OrderbookRequest {
	req := BindOrderbookRequest(q)
	if req.Coin == "" {
		req.Coin = "btc"
	}
	return req
}

// ValidateOrderbookRequest runs go-validator on the request.
func ValidateOrderbookRequest(req *OrderbookRequest) (int, string) {
	if err := defaultValidate.Struct(req); err != nil {
		if errs, ok := err.(validator.ValidationErrors); ok && len(errs) > 0 {
			return http.StatusUnprocessableEntity, fieldErrorToMessage(errs[0])
		}
		return http.StatusUnprocessableEntity, err.Error()
	}
	return 0, ""
}

// Valid depth values: quote, full, or one or two of 1, 2, 5, 10, 20 (comma-separated for range e.g. 0,5 or 1,5). Same as Python DEPTH.
const depthValidMsg = "depth must be quote, full, or one or two of 1, 2, 5, 10, 20 (e.g. 0,5 or 1,5)"

// validateOrderbookDepth returns (status, msg) if depth string is invalid; (0, "") if empty or valid.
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

// TransformOrderbookRequest converts validated request to OrderbookParams.
// catalogType is constants.CatalogTypeOrderbook (per-coin, bestBidAsk, marketImbalanceIndex) or constants.CatalogTypeGlobalOrderbook (global endpoints).
// Coin and Exchanges follow same pattern as CVD/orderflow: Coin lowercased from Bind; Exchanges are canonical names only; service uses GetSymbol(exch, params.Coin).
func TransformOrderbookRequest(req *OrderbookRequest, catalogType string) (service.OrderbookParams, int, string) {
	if status, msg := validateOrderbookDepth(req.Depth); status != 0 {
		return service.OrderbookParams{}, status, msg
	}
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
	catalogCoins := catalog.GetCatalog(catalogType)
	allowedByMarketType := constants.MarketTypeExchanges[p.MarketTypes]
	if allowedByMarketType == nil {
		allowedByMarketType = constants.MarketTypeExchanges[constants.MarketTypeAll]
	}
	exchanges := parseExchangesWithRequested(req.Exchange)

	var invalid, invalidPair []string
	if len(exchanges) == 0 {
		for ex := range catalogCoins {
			if allowedByMarketType[ex] && catalogCoins[ex][req.Coin] {
				p.Exchanges = append(p.Exchanges, ex)
			}
		}
		if len(p.Exchanges) == 0 {
			return p, http.StatusUnprocessableEntity, "No exchanges available in '" + p.MarketTypes + "' market for this coin"
		}
	} else {
		for _, part := range exchanges {
			ex, reqName := part.Canonical, part.Requested
			allowed, inCatalog := catalogCoins[ex]
			if !inCatalog {
				invalid = append(invalid, reqName)
				continue
			}
			if !allowed[req.Coin] {
				invalidPair = append(invalidPair, req.Coin+"@"+reqName)
				continue
			}
			if allowedByMarketType != nil && !allowedByMarketType[ex] {
				return p, http.StatusUnprocessableEntity, reqName + " is not a valid exchange in the " + p.MarketTypes + " marketTypes"
			}
			p.Exchanges = append(p.Exchanges, ex)
		}
		if len(invalid) > 0 {
			return p, http.StatusUnprocessableEntity, "Invalid exchange(s): " + strings.Join(invalid, ", ")
		}
		if len(invalidPair) > 0 {
			return p, http.StatusUnprocessableEntity, "Invalid coin '" + req.Coin + "'. Not supported on exchange(s): " + strings.Join(invalidPair, ", ")
		}
	}

	currentTs := roundDownTimestamp(nowUnix(), p.Interval)
	startPtr, endPtr, status, msg := parseTimeRange(req.StartTime, req.EndTime, p.Interval, currentTs)
	if status != 0 {
		return p, status, msg
	}
	p.StartTime, p.EndTime = resolveTimeRange(startPtr, endPtr, p.Limit, p.Interval, currentTs)
	return p, 0, ""
}

// TransformOrderbookRequestSingleExchange is for bestBidAsk: same as TransformOrderbookRequest but requires exactly one exchange.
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
