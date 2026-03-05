package handler

import (
	"net/http"

	"bitbucket.org/hyblock/go-api/internal/api/pipeline"
	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/internal/data"
	"bitbucket.org/hyblock/go-api/internal/validator"
	"bitbucket.org/hyblock/go-api/pkg/response"
)

// LiquidationHandler handles GET /v2/liquidation (orderflow indicator; uses LiquidationService).
type LiquidationHandler struct {
	service *service.LiquidationService
}

// NewLiquidationHandler creates the handler with DI.
func NewLiquidationHandler(svc *service.LiquidationService) *LiquidationHandler {
	return &LiquidationHandler{service: svc}
}

// ServeHTTP implements http.Handler.
//
// @Summary      Liquidation
// @Description  Aggregates the liquidation data for a given coin, exchange, and timeframe.
// @Tags         orderflow
// @Accept       json
// @Produce      json
// @Param        coin          query  string  true   "Valid coin. Use /catalog to view supported coins and exchanges."
// @Param        exchange      query  string  false  "Valid exchange; single or comma-separated. Omit for all supported. Use /catalog for list."
// @Param        timeframe     query  string  false  "Timeframe: 1m, 5m, 15m, 1h, 4h, 1d"  default(1m)
// @Param        limit         query  string  false  "Limit size. Values: 5, 10, 20, 50, 100, 500, 1000"  default(50)
// @Param        startTime     query  string  false  "Start time (unix timestamp). Default: derived from endTime and limit."
// @Param        endTime       query  string  false  "End time (unix timestamp). Default: current time."
// @Param        sort          query  string  false  "asc = ascending (oldest first), desc = descending (newest first)"  default(asc)
// @Param        marketTypes   query  string  false  "Market types: all, spot, perpetuals"  default(all)
// @Param        advanceFilter query  string  false  "none = raw values; normalize = scale series to 0–100 range"  default(none)
// @Param        bucket        query  string  false  "Bucket size(s): 1-7 or all, comma-separated. 1=0To100, 2=100To1k, 3=1kTo10k, 4=10kTo100k, 5=100kTo1M, 6=1MTo10M, 7=10MPlus"  default(all)
// @Success      200  {object}  response.LiquidationResponse
// @Failure      400  {object}  response.ErrorResponse
// @Failure      422  {object}  response.ErrorResponse
// @Failure      500  {object}  response.ErrorResponse
// @Router       /v2/liquidation [get]
func (h *LiquidationHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	raw := pipeline.Request(r.Context())
	req, ok := raw.(*validator.LiquidationRequest)
	if !ok || req == nil || len(req.Params.Exchanges) == 0 {
		response.WriteError(w, http.StatusBadRequest, "INVALID_INPUT", "request not available")
		return
	}
	params := req.Params
	data, err := h.service.Get(r.Context(), params)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	rows := make([]response.LiquidationRow, len(data))
	for i, row := range data {
		rows[i] = response.LiquidationRow{OpenDate: int(row.OpenDate), LongLiquidation: row.LongLiquidation, ShortLiquidation: row.ShortLiquidation}
	}
	resp := response.LiquidationResponse{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: mapExchanges(params.Exchanges)},
	}
	response.WriteJSON(w, http.StatusOK, resp)
}

// AverageLeverageUsedHandler handles GET /v2/averageLeverageUsed (single exchange).
type AverageLeverageUsedHandler struct {
	service *service.AverageLeverageUsedService
}

func NewAverageLeverageUsedHandler(svc *service.AverageLeverageUsedService) *AverageLeverageUsedHandler {
	return &AverageLeverageUsedHandler{service: svc}
}

func (h *AverageLeverageUsedHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	raw := pipeline.Request(r.Context())
	req, ok := raw.(*validator.AvgLvgRequest)
	if !ok || req == nil || len(req.Params.Exchanges) == 0 {
		response.WriteError(w, http.StatusBadRequest, "INVALID_INPUT", "request not available")
		return
	}
	params := req.Params
	dataRows, err := h.service.Get(r.Context(), params)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	rows := make([]response.AvgLvgUsedRow, len(dataRows))
	for i, r := range dataRows {
		rows[i] = response.AvgLvgUsedRow{OpenDate: int(r.OpenDate), AvgLongLev: r.LongLeverage, AvgShortLev: r.ShortLeverage}
	}
	response.WriteJSON(w, http.StatusOK, response.AvgLvgUsedResponse{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: mapExchanges(params.Exchanges)},
	})
}

// AverageLeverageDeltaHandler handles GET /v2/averageLeverageDelta (single exchange).
type AverageLeverageDeltaHandler struct {
	service *service.AverageLeverageUsedService
}

func NewAverageLeverageDeltaHandler(svc *service.AverageLeverageUsedService) *AverageLeverageDeltaHandler {
	return &AverageLeverageDeltaHandler{service: svc}
}

func (h *AverageLeverageDeltaHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	raw := pipeline.Request(r.Context())
	req, ok := raw.(*validator.AvgLvgRequest)

	if !ok || req == nil || len(req.Params.Exchanges) == 0 {
		response.WriteError(w, http.StatusBadRequest, "INVALID_INPUT", "request not available")
		return
	}
	params := req.Params
	dataRows, err := h.service.Get(r.Context(), params)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	rows := make([]response.AvgLvgDeltaRow, len(dataRows))
	for i, r := range dataRows {
		delta := data.Float64Val(r.LongLeverage) - data.Float64Val(r.ShortLeverage)
		rows[i] = response.AvgLvgDeltaRow{OpenDate: int(r.OpenDate), AvgLevDelta: delta}
	}
	response.WriteJSON(w, http.StatusOK, response.AvgLvgDeltaResponse{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: mapExchanges(params.Exchanges)},
	})
}

// TopTraderMarginUsedHandler handles GET /v2/topTraderMarginUsed (single exchange).
type TopTraderMarginUsedHandler struct {
	service *service.AverageLeverageUsedService
}

func NewTopTraderMarginUsedHandler(svc *service.AverageLeverageUsedService) *TopTraderMarginUsedHandler {
	return &TopTraderMarginUsedHandler{service: svc}
}

func (h *TopTraderMarginUsedHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	raw := pipeline.Request(r.Context())
	req, ok := raw.(*validator.AvgLvgRequest)

	if !ok || req == nil || len(req.Params.Exchanges) == 0 {
		response.WriteError(w, http.StatusBadRequest, "INVALID_INPUT", "request not available")
		return
	}
	params := req.Params
	dataRows, err := h.service.Get(r.Context(), params)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	rows := make([]response.MarginUsedRow, len(dataRows))
	for i, r := range dataRows {
		lm := data.Float64Val(r.LongMargin)
		sm := data.Float64Val(r.ShortMargin)
		rows[i] = response.MarginUsedRow{OpenDate: int(r.OpenDate), LongMargin: lm, ShortMargin: sm}
	}
	response.WriteJSON(w, http.StatusOK, response.MarginUsedResponse{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: mapExchanges(params.Exchanges)},
	})
}

// TopTraderMarginUsedDeltaHandler handles GET /v2/topTraderMarginUsedDelta (single exchange).
type TopTraderMarginUsedDeltaHandler struct {
	service *service.AverageLeverageUsedService
}

func NewTopTraderMarginUsedDeltaHandler(svc *service.AverageLeverageUsedService) *TopTraderMarginUsedDeltaHandler {
	return &TopTraderMarginUsedDeltaHandler{service: svc}
}

func (h *TopTraderMarginUsedDeltaHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	raw := pipeline.Request(r.Context())
	req, ok := raw.(*validator.AvgLvgRequest)

	if !ok || req == nil || len(req.Params.Exchanges) == 0 {
		response.WriteError(w, http.StatusBadRequest, "INVALID_INPUT", "request not available")
		return
	}
	params := req.Params
	dataRows, err := h.service.Get(r.Context(), params)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	rows := make([]response.MarginDeltaRow, len(dataRows))
	for i, r := range dataRows {
		lm := data.Float64Val(r.LongMargin)
		sm := data.Float64Val(r.ShortMargin)
		delta := lm - sm
		rows[i] = response.MarginDeltaRow{OpenDate: int(r.OpenDate), TopTraderMarginDelta: delta}
	}
	response.WriteJSON(w, http.StatusOK, response.MarginDeltaResponse{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: mapExchanges(params.Exchanges)},
	})
}
