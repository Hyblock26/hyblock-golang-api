package handler

import (
	"net/http"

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
// @Summary      Get klines (OHLC)
// @Description  Candlestick OHLC from the trade collection. Params: coin, exchange, timeframe, limit, startTime, endTime, sort, advanceFilter (none|normalize).
// @Tags         orderflow
// @Accept       json
// @Produce      json
// @Param        coin          query  string  true   "Coin symbol (e.g. BTC)"
// @Param        exchange      query  string  true   "Exchange (e.g. binance)"
// @Param        timeframe     query  string  false  "Timeframe (1m, 5m, 15m, 1h, 4h, 1d)"  default(1m)
// @Param        limit         query  string  false  "Limit (5, 10, 20, 50, 100, 500, 1000)"  default(50)
// @Param        startTime     query  string  false  "Start time (unix timestamp)"
// @Param        endTime       query  string  false  "End time (unix timestamp)"
// @Param        sort          query  string  false  "Sort order (asc, desc)"  default(asc)
// @Param        advanceFilter query  string  false  "Advanced filter (none, normalize)"  default(none)
// @Success      200  {object}  response.KlinesResponse
// @Failure      400  {object}  response.ErrorResponse
// @Failure      500  {object}  response.ErrorResponse
// @Router       /v2/klines [get]
func (h *KlinesHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	q := r.URL.Query()
	req := validator.BindKlinesRequest(q)
	if status, msg := validator.ValidateKlinesRequest(req); status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	params, status, msg := validator.TransformKlinesRequest(req)
	if status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	data, err := h.service.Get(r.Context(), params)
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
	ex := params.Exchange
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
