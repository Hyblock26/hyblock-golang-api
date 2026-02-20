// Package validator: klines request uses Bind/Validate/Transform (single exchange only).

package validator

import (
	"net/http"
	"strings"
	"time"

	"bitbucket.org/hyblock/go-api/internal/api/pipeline"
	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/internal/catalog"
	"bitbucket.org/hyblock/go-api/pkg/constants"
)

type VolatilityRequest struct {
	IndicatorBaseParams
	AdvanceFilter string `form:"advanceFilter" validate:"omitempty,oneof=none normalize"`
	CatalogType   string
	Params        service.BvolDvolParams
}

func (req *VolatilityRequest) Bind(r *http.Request) error {
	q := r.URL.Query()
	fillIndicatorBase(q, &req.IndicatorBaseParams)
	req.AdvanceFilter = strings.TrimSpace(strings.ToLower(q.Get("advanceFilter")))
	return nil
}

func (req *VolatilityRequest) SetDefaults() {
	setIndicatorBaseDefaults(&req.IndicatorBaseParams)
	if req.AdvanceFilter == "" {
		req.AdvanceFilter = constants.AdvanceFilterNone
	}
}

func (req *VolatilityRequest) Validate() error {
	status, msg := validateStruct(req)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	return nil
}

func (req *VolatilityRequest) Transform() error {
	params, status, msg := toBvolDvolParams(req.Coin, req.Exchange, req.Limit, req.Timeframe, req.Sort, req.AdvanceFilter, req.StartTime, req.EndTime, req.CatalogType)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	req.Params = params
	return nil
}

func toBvolDvolParams(coin, exchange string, limit int, timeframe, sort, advanceFilter, startTimeStr, endTimeStr string, catalogType string) (service.BvolDvolParams, int, string) {
	var out service.BvolDvolParams
	out.Coin = coin
	out.Limit = limit
	out.Timeframe = timeframe
	out.Sort = sort
	out.AdvanceFilter = advanceFilter
	catalogCoins := catalog.GetCatalog(catalogType)
	allowedByMarketType := constants.MarketTypeExchanges[constants.MarketTypeAll]
	exchanges := parseExchangesWithRequested(exchange)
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
			return out, http.StatusUnprocessableEntity, "Only a single exchange is allowed for bvol, dvol"
		}
		out.Exchange = list[0]
	} else {
		if len(exchanges) != 1 {
			return out, http.StatusUnprocessableEntity, "Only a single exchange is allowed for bvol, dvol"
		}
		part := exchanges[0]
		ex, req := part.Canonical, part.Requested
		allowed, inCatalog := catalogCoins[ex]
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
