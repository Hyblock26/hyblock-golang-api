// Package validator: true retail (trueRetailLongShort). Single exchange; advanceFilter: none | normalize (Python AdvanceFilterWithoutAnchorModel).

package validator

import (
	"net/http"
	"strings"
	"time"

	"bitbucket.org/hyblock/go-api/internal/api/pipeline"
	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/pkg/constants"
)

// TrueRetailRequest is the raw request for trueRetailLongShort. advanceFilter: none | normalize only.
type TrueRetailRequest struct {
	IndicatorBaseParams
	AdvanceFilter string `form:"advanceFilter" validate:"omitempty,oneof=none normalize"`

	CatalogType string
	Params      service.IndicatorQueryParams
}

func (req *TrueRetailRequest) Bind(r *http.Request) error {
	q := r.URL.Query()
	fillIndicatorBase(q, &req.IndicatorBaseParams)
	req.AdvanceFilter = strings.TrimSpace(strings.ToLower(q.Get("advanceFilter")))
	return nil
}

func (req *TrueRetailRequest) SetDefaults() {
	setIndicatorBaseDefaults(&req.IndicatorBaseParams)
	if req.AdvanceFilter == "" {
		req.AdvanceFilter = constants.AdvanceFilterNone
	}
}

func (req *TrueRetailRequest) Validate() error {
	status, msg := validateStruct(req)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	if req.AdvanceFilter != "" && !constants.AllowedAdvanceFilterNoneNormalize[req.AdvanceFilter] {
		return &pipeline.PipelineError{Status: http.StatusUnprocessableEntity, Message: "advanceFilter must be one of none or normalize"}
	}
	return nil
}

func (req *TrueRetailRequest) Transform() error {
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
	req.Params = p
	return nil
}
