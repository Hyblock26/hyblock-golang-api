package validator

import (
	"net/http"
	"strings"
	"time"

	"bitbucket.org/hyblock/go-api/internal/api/pipeline"
	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/pkg/constants"
)

// -------------------------------- Top Trader Request --------------------------------
type TopTraderRequest struct {
	IndicatorBaseParams

	AdvanceFilter string `form:"advanceFilter" validate:"omitempty,oneof=none anchor_1h anchor_4h anchor_1d"`

	CatalogType string
	Params      service.IndicatorQueryParams
}

func (req *TopTraderRequest) Bind(r *http.Request) error {
	q := r.URL.Query()
	fillIndicatorBase(q, &req.IndicatorBaseParams)
	req.AdvanceFilter = strings.TrimSpace(strings.ToLower(q.Get("advanceFilter")))
	return nil
}

func (req *TopTraderRequest) SetDefaults() {
	setIndicatorBaseDefaults(&req.IndicatorBaseParams)
	if req.AdvanceFilter == "" {
		req.AdvanceFilter = AdvanceFilterNone
	}
}

func (req *TopTraderRequest) Validate() error {
	status, msg := validateStruct(req)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	return nil
}

func (req *TopTraderRequest) Transform() error {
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

// -------------------------------- Top Trader None Normalize Request --------------------------------
type TopTraderNoneNormalizeRequest struct {
	IndicatorBaseParams

	AdvanceFilter string `form:"advanceFilter" validate:"omitempty,oneof=none normalize"`

	CatalogType string
	Params      service.IndicatorQueryParams
}

func (req *TopTraderNoneNormalizeRequest) Bind(r *http.Request) error {
	q := r.URL.Query()
	fillIndicatorBase(q, &req.IndicatorBaseParams)
	req.AdvanceFilter = strings.TrimSpace(strings.ToLower(q.Get("advanceFilter")))
	return nil
}

func (req *TopTraderNoneNormalizeRequest) SetDefaults() {
	setIndicatorBaseDefaults(&req.IndicatorBaseParams)
	if req.AdvanceFilter == "" {
		req.AdvanceFilter = constants.AdvanceFilterNone
	}
}

func (req *TopTraderNoneNormalizeRequest) Validate() error {
	status, msg := validateStruct(req)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	return nil
}

func (req *TopTraderNoneNormalizeRequest) Transform() error {
	catalogType := req.CatalogType
	if catalogType == "" {
		catalogType = constants.CatalogTypeTopTradersAcc
	}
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
	req.Params = p
	return nil
}
