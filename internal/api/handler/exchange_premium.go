package handler

import (
	"net/http"

	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/internal/validator"
	"bitbucket.org/hyblock/go-api/pkg/constants"
	"bitbucket.org/hyblock/go-api/pkg/response"
)

// ExchangePremiumHandler handles GET /v2/exchangePremium (price difference between two exchanges).
type ExchangePremiumHandler struct {
	service *service.ExchangePremiumService
}

// NewExchangePremiumHandler creates the handler with DI.
func NewExchangePremiumHandler(svc *service.ExchangePremiumService) *ExchangePremiumHandler {
	return &ExchangePremiumHandler{service: svc}
}

// ServeHTTP implements http.Handler.
//
// @Summary      Get exchange premium
// @Description  Price difference (premium) between two exchanges. Params: coin, exchange1, exchange2, timeframe, limit, startTime, endTime, sort, advanceFilter, mode (standard|percentage).
// @Tags         orderflow
// @Accept       json
// @Produce      json
// @Param        coin          query  string  true   "Coin symbol (e.g. BTC)"
// @Param        exchange1     query  string  true   "First exchange (e.g. binance)"
// @Param        exchange2     query  string  true   "Second exchange (e.g. bybit)"
// @Param        timeframe     query  string  false  "Timeframe (1m, 5m, 15m, 1h, 4h, 1d)"  default(1m)
// @Param        limit         query  string  false  "Limit (5, 10, 20, 50, 100, 500, 1000)"  default(50)
// @Param        startTime     query  string  false  "Start time (unix timestamp)"
// @Param        endTime       query  string  false  "End time (unix timestamp)"
// @Param        sort          query  string  false  "Sort order (asc, desc)"  default(asc)
// @Param        advanceFilter query  string  false  "Advanced filter (none, normalize)"  default(none)
// @Param        mode          query  string  false  "Premium mode: standard or percentage"  default(standard)
// @Success      200  {object}  response.ExchangePremiumResponse
// @Failure      400  {object}  response.ErrorResponse
// @Failure      500  {object}  response.ErrorResponse
// @Router       /v2/exchangePremium [get]
func (h *ExchangePremiumHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	q := r.URL.Query()
	params, status, msg := validator.ValidateExchangePremiumQuery(
		q.Get("coin"),
		q.Get("exchange1"),
		q.Get("exchange2"),
		q.Get("timeframe"),
		q.Get("limit"),
		q.Get("startTime"),
		q.Get("endTime"),
		q.Get("sort"),
		q.Get("advanceFilter"),
		q.Get("mode"),
	)
	if status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	data, err := h.service.Get(r.Context(), params)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	rows := make([]response.ExchangePremiumRow, len(data))
	for i, row := range data {
		rows[i] = response.ExchangePremiumRow{
			OpenDate: int(row.OpenDate),
			Open:     row.Open,
			Close:    row.Close,
			High:     row.High,
			Low:      row.Low,
		}
	}
	ex1, ex2 := params.Exchange1, params.Exchange2
	if d, ok := constants.ExchangeMapping[ex1]; ok {
		ex1 = d
	}
	if d, ok := constants.ExchangeMapping[ex2]; ok {
		ex2 = d
	}
	response.WriteJSON(w, http.StatusOK, response.ExchangePremiumResponse{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: []string{ex1, ex2}},
	})
}
