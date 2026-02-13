// Package validator: exchange premium request uses Bind/Validate/Transform (two single exchanges).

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

// ExchangePremiumRequest is the raw request for GET /v2/exchangePremium (two exchanges).
type ExchangePremiumRequest struct {
	Coin          string `form:"coin" validate:"required,min=1"`
	Exchange1     string `form:"exchange1" validate:"required,min=1"`
	Exchange2     string `form:"exchange2" validate:"required,min=1"`
	Timeframe     string `form:"timeframe" validate:"omitempty,oneof=1m 5m 15m 1h 4h 1d"`
	Limit         int    `form:"limit" validate:"omitempty,oneof=5 10 20 50 100 500 1000"`
	StartTime     string `form:"startTime" validate:"omitempty,number"`
	EndTime       string `form:"endTime" validate:"omitempty,number"`
	Sort          string `form:"sort" validate:"omitempty,oneof=asc desc"`
	AdvanceFilter string `form:"advanceFilter" validate:"omitempty,oneof=none normalize"`
	Mode          string `form:"mode" validate:"omitempty,oneof=standard percentage"`
}

// BindExchangePremiumRequest fills ExchangePremiumRequest from query with defaults.
func BindExchangePremiumRequest(q url.Values) *ExchangePremiumRequest {
	req := &ExchangePremiumRequest{
		Coin:          strings.TrimSpace(strings.ToLower(q.Get("coin"))),
		Exchange1:     strings.TrimSpace(q.Get("exchange1")),
		Exchange2:     strings.TrimSpace(q.Get("exchange2")),
		Timeframe:     strings.TrimSpace(strings.ToLower(q.Get("timeframe"))),
		StartTime:     strings.TrimSpace(q.Get("startTime")),
		EndTime:       strings.TrimSpace(q.Get("endTime")),
		Sort:          strings.TrimSpace(strings.ToLower(q.Get("sort"))),
		AdvanceFilter: strings.TrimSpace(strings.ToLower(q.Get("advanceFilter"))),
		Mode:          strings.TrimSpace(strings.ToLower(q.Get("mode"))),
	}
	if req.Timeframe == "" {
		req.Timeframe = constants.Timeframe1m
	}
	if req.Sort == "" {
		req.Sort = constants.SortAsc
	}
	if req.AdvanceFilter == "" {
		req.AdvanceFilter = constants.AdvanceFilterNone
	}
	if req.Mode == "" {
		req.Mode = constants.ExchangePremiumModeStandard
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

// ValidateExchangePremiumRequest runs go-validator on the request and ensures exchange1 != exchange2.
func ValidateExchangePremiumRequest(req *ExchangePremiumRequest) (int, string) {
	if err := defaultValidate.Struct(req); err != nil {
		if errs, ok := err.(validator.ValidationErrors); ok && len(errs) > 0 {
			return http.StatusUnprocessableEntity, fieldErrorToMessage(errs[0])
		}
		return http.StatusUnprocessableEntity, err.Error()
	}
	e1 := strings.TrimSpace(strings.ToLower(req.Exchange1))
	e2 := strings.TrimSpace(strings.ToLower(req.Exchange2))
	if e1 == e2 {
		return http.StatusUnprocessableEntity, "exchange1 and exchange2 must be different"
	}
	return 0, ""
}

// TransformExchangePremiumRequest converts validated request to ExchangePremiumParams (transformation only).
func TransformExchangePremiumRequest(req *ExchangePremiumRequest) (service.ExchangePremiumParams, int, string) {
	return toExchangePremiumParams(req.Coin, req.Exchange1, req.Exchange2, req.Limit, req.Timeframe, req.Sort, req.AdvanceFilter, req.Mode, req.StartTime, req.EndTime)
}

// toExchangePremiumParams resolves two single exchanges (catalog), ensures they differ, then time range.
func toExchangePremiumParams(coin, ex1Str, ex2Str string, limit int, timeframe, sort, advanceFilter, mode, startTimeStr, endTimeStr string) (service.ExchangePremiumParams, int, string) {
	var out service.ExchangePremiumParams
	out.Coin = coin
	out.Limit = limit
	out.Timeframe = timeframe
	out.Sort = sort
	out.AdvanceFilter = advanceFilter
	out.Mode = mode
	catalogCoins := catalog.GetCatalog(constants.CatalogTypeExchangePremium)

	resolveOne := func(label, exchangeStr string) (canonical, requested string, status int, msg string) {
		parts := parseExchangesWithRequested(exchangeStr)
		if len(parts) != 1 {
			return "", "", http.StatusUnprocessableEntity, label + " must be a single exchange"
		}
		ex, req := parts[0].Canonical, parts[0].Requested
		allowed, inCatalog := catalogCoins[ex]
		if !inCatalog {
			return "", "", http.StatusUnprocessableEntity, "Invalid " + label + ": " + req
		}
		if !allowed[coin] {
			return "", "", http.StatusUnprocessableEntity, "Invalid coin '" + coin + "'. Not supported on " + label + ": " + req
		}
		return ex, req, 0, ""
	}

	ex1, req1, status, msg := resolveOne("exchange1", ex1Str)
	if status != 0 {
		return out, status, msg
	}
	ex2, req2, status, msg := resolveOne("exchange2", ex2Str)
	if status != 0 {
		return out, status, msg
	}
	if ex1 == ex2 {
		return out, http.StatusUnprocessableEntity, "exchange1 and exchange2 must be different (received: " + req1 + ", " + req2 + ")"
	}
	out.Exchange1 = ex1
	out.Exchange2 = ex2

	interval := int64(constants.Intervals[out.Timeframe])
	if interval == 0 {
		interval = 60
	}
	out.Interval = interval
	currentTs := roundDownTimestamp(nowUnix(), interval)
	startPtr, endPtr, status, msg := parseTimeRange(startTimeStr, endTimeStr, interval, currentTs)
	if status != 0 {
		return out, status, msg
	}
	out.StartTime, out.EndTime = resolveTimeRange(startPtr, endPtr, out.Limit, interval, currentTs)
	return out, 0, ""
}
