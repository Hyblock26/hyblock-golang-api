// Package validator: exchange premium request uses Bind/Validate/Transform (two single exchanges).

package validator

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"bitbucket.org/hyblock/go-api/internal/api/pipeline"
	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/pkg/constants"
)

var AllLeverages = []string{"l1", "l2", "l3", "l4", "l5"}

type LiquidationHeatmapRequest struct {
	Coin      string `form:"coin" validate:"required,min=1"`
	Exchange  string `form:"exchange"`
	Lookback  string `form:"lookback" validate:"omitempty,oneof=12h,1d,3d,7d,1m,3m,6m,1y,2y"`
	Leverage  string `form:"leverage" validate:"omitempty,oneof=L1,L2,L3,L4,L5"`
	Ohlcgraph string `form:"ohlcgraph"`
	Scaling   string `form:"scaling" validate:"omitempty oneof=relative,max"`
	Timestamp string `form:"timestamp" validate:"omitempty,number"`

	CatalogType string
	Params      service.LiquidationHeatmapParams
}

func (req *LiquidationHeatmapRequest) Bind(r *http.Request) error {
	q := r.URL.Query()

	req.Coin = strings.TrimSpace(strings.ToLower(q.Get("coin")))
	req.Exchange = strings.TrimSpace(strings.ToLower(q.Get("exchange")))
	req.Lookback = strings.TrimSpace(strings.ToLower(q.Get("lookback")))
	req.Ohlcgraph = strings.TrimSpace(strings.ToLower(q.Get("ohlcgraph")))
	req.Scaling = strings.TrimSpace(strings.ToLower(q.Get("scaling")))
	req.Timestamp = strings.TrimSpace(q.Get("timestamp"))
	lev := strings.TrimSpace(strings.ToLower(q.Get("leverage")))

	if lev == "" || lev == "all" {
		req.Leverage = "l1,l2,l3,l4,l5"
	} else {
		req.Leverage = lev
	}

	return nil
}

func (req *LiquidationHeatmapRequest) SetDefaults() {
	if req.Lookback == "" {
		req.Lookback = "12h"
	}
	if req.Leverage == "" || req.Leverage == "all" {
		req.Leverage = "l1,l2,l3,l4,l5"
	}
	if req.Scaling == "" {
		req.Scaling = "relative"
	}
	if req.Ohlcgraph == "" {
		req.Ohlcgraph = "binance"
	}
	if req.Timestamp == "" {
		mapped := constants.LookbackMapper[req.Lookback]
		interval := constants.IntervalDurations[mapped]
		intervalSeconds := int64(interval.Seconds())
		now := time.Now().UTC().Unix()
		rounded := now - (now % intervalSeconds)
		req.Timestamp = strconv.FormatInt(rounded, 10)
	}
}

func (req *LiquidationHeatmapRequest) Validate() error {
	if req.Coin == "" {
		return &pipeline.PipelineError{
			Status:  http.StatusUnprocessableEntity,
			Message: "Coin is required",
		}
	}
	if !constants.AllowedLookbacks[req.Lookback] {
		return &pipeline.PipelineError{
			Status:  http.StatusUnprocessableEntity,
			Message: fmt.Sprintf("Invalid lookback: %s", req.Lookback),
		}
	}
	levs := strings.Split(req.Leverage, ",")
	for _, lev := range levs {
		lev = strings.TrimSpace(lev)
		if constants.ValidLeverage[lev] != true {
			return &pipeline.PipelineError{
				Status:  http.StatusUnprocessableEntity,
				Message: fmt.Sprintf("%s is not a valid leverage", lev),
			}
		}
	}
	if req.Scaling != "relative" && req.Scaling != "max" {
		return &pipeline.PipelineError{
			Status:  http.StatusUnprocessableEntity,
			Message: "Invalid scaling",
		}
	}
	if req.Ohlcgraph != req.Exchange {
		return &pipeline.PipelineError{
			Status:  http.StatusUnprocessableEntity,
			Message: "ohlcgraph and exchange must be same",
		}
	}
	ts, err := strconv.ParseInt(req.Timestamp, 10, 64)
	if err != nil {
		return &pipeline.PipelineError{
			Status:  http.StatusUnprocessableEntity,
			Message: "Please enter the valid timestamp",
		}
	}
	if ts > time.Now().UTC().Unix() {
		return &pipeline.PipelineError{
			Status:  http.StatusUnprocessableEntity,
			Message: "Timestamp cannot be in the future",
		}
	}
	// Round timestamp to interval
	mappedLookback := constants.LookbackMapper[req.Lookback]
	interval := constants.IntervalDurations[mappedLookback]
	intervalSeconds := int64(interval.Seconds())
	rounded := ts - (ts % intervalSeconds)
	req.Timestamp = strconv.FormatInt(rounded, 10)

	return nil
}
func (req *LiquidationHeatmapRequest) Transform() error {
	catalogType := req.CatalogType
	exchanges, status, msg := resolveExchangesForHeatmapCatalog(
		req.Exchange,
		req.Coin,
		catalogType,
		"",
	)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	ts, err := strconv.ParseInt(req.Timestamp, 10, 64)
	if err != nil {
		return &pipeline.PipelineError{
			Status:  http.StatusUnprocessableEntity,
			Message: "Invalid timestamp",
		}
	}
	p := service.LiquidationHeatmapParams{
		Coin:      req.Coin,
		Exchanges: exchanges,
		Lookback:  req.Lookback,
		// Leverage:  req.Leverage,
		Ohlcgraph: req.Ohlcgraph,
		Scaling:   req.Scaling,
		Timestamp: time.Unix(ts, 0).UTC(),
	}
	req.Params = p
	return nil
}
