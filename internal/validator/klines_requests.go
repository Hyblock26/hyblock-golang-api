// Package validator: klines request uses Bind/Validate/Transform (single exchange only).

package validator

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"bitbucket.org/hyblock/go-api/internal/api/pipeline"
	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/internal/catalog"
	"bitbucket.org/hyblock/go-api/pkg/constants"
)

type KlinesRequest struct {
	IndicatorBaseParams
	AdvanceFilter string `form:"advanceFilter" validate:"omitempty,oneof=none normalize"`
	Params        service.KlinesParams
}

func (req *KlinesRequest) Bind(r *http.Request) error {
	q := r.URL.Query()
	fillIndicatorBase(q, &req.IndicatorBaseParams)
	req.AdvanceFilter = strings.TrimSpace(strings.ToLower(q.Get("advanceFilter")))
	return nil
}

func (req *KlinesRequest) SetDefaults() {
	setIndicatorBaseDefaults(&req.IndicatorBaseParams)
	if req.AdvanceFilter == "" {
		req.AdvanceFilter = constants.AdvanceFilterNone
	}
}

func (req *KlinesRequest) Validate() error {
	status, msg := validateStruct(req)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	return nil
}

func (req *KlinesRequest) Transform() error {
	params, status, msg := toKlinesParams(req.Coin, req.Exchange, req.Limit, req.Timeframe, req.Sort, req.AdvanceFilter, req.StartTime, req.EndTime)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	req.Params = params
	return nil
}

func toKlinesParams(coin, exchange string, limit int, timeframe, sort, advanceFilter, startTimeStr, endTimeStr string) (service.KlinesParams, int, string) {
	var out service.KlinesParams
	out.Coin = coin
	out.Limit = limit
	out.Timeframe = timeframe
	out.Sort = sort
	out.AdvanceFilter = advanceFilter
	catalogCoins := catalog.GetCatalog(constants.CatalogTypeKlines)
	allowedByMarketType := constants.MarketTypeExchanges[constants.MarketTypeAll]
	exchanges := parseExchangesWithRequested(exchange)
	fmt.Println("exchanges", exchanges)
	if len(exchanges) == 0 {
		var list []string
		for ex := range catalogCoins {
			if allowedByMarketType[ex] && catalogCoins[ex][coin] {
				list = append(list, ex)
			}
		}
		if len(list) == 0 {
			return out, http.StatusUnprocessableEntity, "No exchanges available in 'all' market for this coin"
		}
		if len(list) != 1 {
			return out, http.StatusUnprocessableEntity, "Only a single exchange is allowed for klines"
		}
		out.Exchange = list[0]
	} else {
		if len(exchanges) != 1 {
			return out, http.StatusUnprocessableEntity, "Only a single exchange is allowed for klines"
		}
		part := exchanges[0]
		ex, req := part.Canonical, part.Requested
		allowed, inCatalog := catalogCoins[ex]
		fmt.Println("allowed", allowed[coin], inCatalog)
		if !inCatalog {
			return out, http.StatusUnprocessableEntity, "Invalid exchange(s): " + req
		}
		if !allowed[coin] {
			return out, http.StatusUnprocessableEntity, "Invalid coin '" + coin + "'. Not supported on exchange(s): " + req
		}
		out.Exchange = ex
	}
	intervalDur := constants.IntervalDuration(out.Timeframe)
	currentTs := time.Now().UTC().Truncate(intervalDur)
	startPtr, endPtr, status, msg := parseTimeRange(startTimeStr, endTimeStr, intervalDur, currentTs)
	if status != 0 {
		return out, status, msg
	}
	st, et := resolveTimeRange(startPtr, endPtr, out.Limit, intervalDur, currentTs)
	out.StartTime = st.Unix()
	out.EndTime = et.Unix()
	out.Interval = int64(intervalDur.Seconds())
	return out, 0, ""
}
