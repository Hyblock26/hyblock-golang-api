package handler

import (
	"net/http"

	"bitbucket.org/hyblock/go-api/internal/api/pipeline"
	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/internal/validator"
	"bitbucket.org/hyblock/go-api/pkg/constants"
	"bitbucket.org/hyblock/go-api/pkg/response"
)

// BvolHandler handles GET /v2/bvol (candlestick OHLC from trade collection).
type BvolHandler struct {
	service *service.BvolDvolService
}

// NewBvolHandler creates the handler with DI.
func NewBvolHandler(svc *service.BvolDvolService) *BvolHandler {
	return &BvolHandler{service: svc}
}

// ServeHTTP implements http.Handler.
//
// @Summary      Bvol
// @Description  Users can use Binance Volatility Inex to gauge market sentiments, improve risk management, and make more informed trading decisions on Binance Options. A high BVOL indicates that significant price changes are anticipated, while a low BVOL suggests minor price fluctuations are expected.price, and close is the last price.
// @Tags         Options
// @Accept       json
// @Produce      json
// @Param        coin          query  string  true   "Valid coin. Use /catalog to view supported coins and exchanges."
// @Param        exchange      query  string  true   "Single exchange (e.g. binance). Use /catalog for list."
// @Param        timeframe     query  string  false  "Timeframe: 1m, 5m, 15m, 1h, 4h, 1d"  default(1m)
// @Param        limit         query  string  false  "Limit size. Values: 5, 10, 20, 50, 100, 500, 1000"  default(50)
// @Param        startTime     query  string  false  "Start time (unix timestamp). Default: derived from endTime and limit."
// @Param        endTime       query  string  false  "End time (unix timestamp). Default: current time."
// @Param        sort          query  string  false  "asc = ascending (oldest first), desc = descending (newest first)"  default(asc)
// @Param        advanceFilter query  string  false  "none = raw values; normalize = scale series to 0–100 range"  default(none)
// @Success      200  {object}  response.BvolResponse
// @Failure      400  {object}  response.ErrorResponse
// @Failure      422  {object}  response.ErrorResponse
// @Failure      500  {object}  response.ErrorResponse
// @Router       /v2/bvol [get]
func (h *BvolHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	raw := pipeline.Request(r.Context())
	req, ok := raw.(*validator.VolatilityRequest)
	if !ok || req == nil {
		response.WriteError(w, http.StatusBadRequest, "INVALID_INPUT", "request not available")
		return
	}
	data, err := h.service.Get(r.Context(), req.Params)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	rows := make([]response.BvolRow, len(data))
	for i, row := range data {
		rows[i] = response.BvolRow{
			OpenDate: int(row.OpenDate),
			Open:     row.Open,
			Close:    row.Close,
			High:     row.High,
			Low:      row.Low,
		}
	}
	ex := req.Params.Exchange
	if d, ok := constants.ExchangeMapping[ex]; ok {
		ex = d
	}
	response.WriteJSON(w, http.StatusOK, response.BvolResponse{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: []string{ex}},
	})
}

// DvolHandler handles GET /v2/dvol (candlestick OHLC from trade collection).
type DvolHandler struct {
	service *service.BvolDvolService
}

// NewDvolHandler creates the handler with DI.
func NewDvolHandler(svc *service.BvolDvolService) *DvolHandler {
	return &DvolHandler{service: svc}
}

// ServeHTTP implements http.Handler.
//
// @Summary      Dvol
// @Description  This deribit implied volatility index uses the implied volatility smile of the relevant expiries to output one number that gives a gauge of the 30 day annualised implied volatility. The DVOL is forward-looking volatility. What does the calculated value mean? It gives the 30 day (forward-looking) annualised expectation of volatilit.
// @Tags         Options
// @Accept       json
// @Produce      json
// @Param        coin          query  string  true   "Valid coin. Use /catalog to view supported coins and exchanges."
// @Param        exchange      query  string  true   "Single exchange (e.g. binance). Use /catalog for list."
// @Param        timeframe     query  string  false  "Timeframe: 1m, 5m, 15m, 1h, 4h, 1d"  default(1m)
// @Param        limit         query  string  false  "Limit size. Values: 5, 10, 20, 50, 100, 500, 1000"  default(50)
// @Param        startTime     query  string  false  "Start time (unix timestamp). Default: derived from endTime and limit."
// @Param        endTime       query  string  false  "End time (unix timestamp). Default: current time."
// @Param        sort          query  string  false  "asc = ascending (oldest first), desc = descending (newest first)"  default(asc)
// @Param        advanceFilter query  string  false  "none = raw values; normalize = scale series to 0–100 range"  default(none)
// @Success      200  {object}  response.DvolResponse
// @Failure      400  {object}  response.ErrorResponse
// @Failure      422  {object}  response.ErrorResponse
// @Failure      500  {object}  response.ErrorResponse
// @Router       /v2/dvol [get]
func (h *DvolHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	raw := pipeline.Request(r.Context())
	req, ok := raw.(*validator.VolatilityRequest)
	if !ok || req == nil {
		response.WriteError(w, http.StatusBadRequest, "INVALID_INPUT", "request not available")
		return
	}
	data, err := h.service.Get(r.Context(), req.Params)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	rows := make([]response.DvolRow, len(data))
	for i, row := range data {
		rows[i] = response.DvolRow{
			OpenDate: int(row.OpenDate),
			Open:     row.Open,
			Close:    row.Close,
			High:     row.High,
			Low:      row.Low,
		}
	}
	ex := req.Params.Exchange
	if d, ok := constants.ExchangeMapping[ex]; ok {
		ex = d
	}
	response.WriteJSON(w, http.StatusOK, response.DvolResponse{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: []string{ex}},
	})
}
