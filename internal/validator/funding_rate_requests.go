// Package validator: funding rate request uses Bind/Validate/Transform like orderflow.

package validator

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/go-playground/validator/v10"
	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/internal/catalog"
	"bitbucket.org/hyblock/go-api/pkg/constants"
)

// FundingRateRequest is the raw request for GET /v2/fundingRate.
type FundingRateRequest struct {
	Coin             string `form:"coin" validate:"required,min=1"`
	Exchange         string `form:"exchange"`
	Timeframe        string `form:"timeframe" validate:"omitempty,oneof=1m 5m 15m 1h 4h 1d"`
	Limit            int    `form:"limit" validate:"omitempty,oneof=5 10 20 50 100 500 1000"`
	StartTime        string `form:"startTime" validate:"omitempty,number"`
	EndTime          string `form:"endTime" validate:"omitempty,number"`
	Sort             string `form:"sort" validate:"omitempty,oneof=asc desc"`
	AggregationType  string `form:"aggregationType" validate:"omitempty,oneof=sum average"`
	MarketTypes      string `form:"marketTypes" validate:"omitempty,oneof=all perp_stable perp_coin"`
	AdvanceFilter    string `form:"advanceFilter" validate:"omitempty,oneof=none normalize"`
}

// BindFundingRateRequest fills FundingRateRequest from query with defaults.
func BindFundingRateRequest(q url.Values) *FundingRateRequest {
	req := &FundingRateRequest{
		Coin:            strings.TrimSpace(strings.ToLower(q.Get("coin"))),
		Exchange:        strings.TrimSpace(q.Get("exchange")),
		Timeframe:       strings.TrimSpace(strings.ToLower(q.Get("timeframe"))),
		StartTime:       strings.TrimSpace(q.Get("startTime")),
		EndTime:         strings.TrimSpace(q.Get("endTime")),
		Sort:            strings.TrimSpace(strings.ToLower(q.Get("sort"))),
		AggregationType:  strings.TrimSpace(strings.ToLower(q.Get("aggregationType"))),
		MarketTypes:     strings.TrimSpace(strings.ToLower(q.Get("marketTypes"))),
		AdvanceFilter:   strings.TrimSpace(strings.ToLower(q.Get("advanceFilter"))),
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
	if req.AggregationType == "" {
		req.AggregationType = constants.AggregationSum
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

// ValidateFundingRateRequest runs go-validator on the request.
func ValidateFundingRateRequest(req *FundingRateRequest) (int, string) {
	if err := defaultValidate.Struct(req); err != nil {
		if errs, ok := err.(validator.ValidationErrors); ok && len(errs) > 0 {
			return http.StatusUnprocessableEntity, fieldErrorToMessage(errs[0])
		}
		return http.StatusUnprocessableEntity, err.Error()
	}
	return 0, ""
}

// TransformFundingRateRequest converts validated request to IndicatorQueryParams (transformation only).
func TransformFundingRateRequest(req *FundingRateRequest) (service.IndicatorQueryParams, int, string) {
	return toFundingRateParams(req.Coin, req.Exchange, req.MarketTypes, req.Limit, req.Timeframe, req.Sort, req.AggregationType, req.AdvanceFilter, req.StartTime, req.EndTime)
}

// toFundingRateParams does transformation only: catalog (funding rate) + time range. No duplicate validation.
func toFundingRateParams(coin, exchange, marketTypes string, limit int, timeframe, sort, aggregationType, advanceFilter, startTimeStr, endTimeStr string) (service.IndicatorQueryParams, int, string) {
	p := service.IndicatorQueryParams{
		Coin: coin, Limit: limit, Timeframe: timeframe, Sort: sort, MarketTypes: marketTypes, AdvanceFilter: advanceFilter, AggregationType: aggregationType,
	}
	catalogCoins := catalog.GetCatalog(constants.CatalogTypeFundingRate)
	allowedByMarketType := constants.MarketTypeExchanges[p.MarketTypes]
	if allowedByMarketType == nil {
		allowedByMarketType = constants.MarketTypeExchanges[constants.MarketTypeAll]
	}
	exchanges := parseExchangesWithRequested(exchange)
	var invalid, invalidPair []string
	if len(exchanges) == 0 {
		for ex := range catalogCoins {
			if allowedByMarketType[ex] && catalogCoins[ex][coin] {
				p.Exchanges = append(p.Exchanges, ex)
			}
		}
		if len(p.Exchanges) == 0 {
			return p, http.StatusUnprocessableEntity, "No exchanges available in '" + p.MarketTypes + "' market for this coin"
		}
	} else {
		for _, part := range exchanges {
			ex := part.Canonical
			req := part.Requested
			allowed, inCatalog := catalogCoins[ex]
			if !inCatalog {
				invalid = append(invalid, req)
				continue
			}
			if !allowed[coin] {
				invalidPair = append(invalidPair, coin+"@"+req)
				continue
			}
			if allowedByMarketType != nil && !allowedByMarketType[ex] {
				return p, http.StatusUnprocessableEntity, req + " is not a valid exchange in the " + p.MarketTypes + " marketTypes"
			}
			p.Exchanges = append(p.Exchanges, ex)
		}
		if len(invalid) > 0 {
			return p, http.StatusUnprocessableEntity, "Invalid exchange(s): " + strings.Join(invalid, ", ")
		}
		if len(invalidPair) > 0 {
			return p, http.StatusUnprocessableEntity, "Invalid coin '" + coin + "'. Not supported on exchange(s): " + strings.Join(invalidPair, ", ")
		}
	}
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
