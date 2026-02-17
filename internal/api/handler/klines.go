package handler

import (
	"net/http"

	"bitbucket.org/hyblock/go-api/internal/api/pipeline"
	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/internal/validator"
	"bitbucket.org/hyblock/go-api/pkg/constants"
	"bitbucket.org/hyblock/go-api/pkg/response"
)

// KlinesHandler handles GET /v2/klines (candlestick OHLC from trade collection).
type KlinesHandler struct {
	service *service.KlinesService
}

// NewKlinesHandler creates the handler with DI.
func NewKlinesHandler(svc *service.KlinesService) *KlinesHandler {
	return &KlinesHandler{service: svc}
}

// ServeHTTP implements http.Handler.
//
// @Summary      Kline
// @Description  Candlestick price chart data. Open is the first price during the time period (candle), high is the highest price, low is the lowest price, and close is the last price.
// @Tags         orderflow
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
// @Success      200  {object}  response.KlinesResponse
// @Failure      400  {object}  response.ErrorResponse
// @Failure      422  {object}  response.ErrorResponse
// @Failure      500  {object}  response.ErrorResponse
// @Router       /v2/klines [get]
func (h *KlinesHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	raw := pipeline.Request(r.Context())
	req, ok := raw.(*validator.KlinesRequest)
	if !ok || req == nil {
		response.WriteError(w, http.StatusBadRequest, "INVALID_INPUT", "request not available")
		return
	}
	data, err := h.service.Get(r.Context(), req.Params)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	rows := make([]response.KlinesRow, len(data))
	for i, row := range data {
		rows[i] = response.KlinesRow{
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
	response.WriteJSON(w, http.StatusOK, response.KlinesResponse{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: []string{ex}},
	})
}
