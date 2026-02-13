package handler

import (
	"net/http"

	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/internal/validator"
	"bitbucket.org/hyblock/go-api/pkg/constants"
	"bitbucket.org/hyblock/go-api/pkg/response"
)

// BotTrackerHandler handles GET /v2/botTracker.
type BotTrackerHandler struct {
	service *service.BotTrackerService
}

func NewBotTrackerHandler(svc *service.BotTrackerService) *BotTrackerHandler {
	return &BotTrackerHandler{service: svc}
}

// ServeHTTP implements http.Handler.
//
// @Summary      Get bot tracker
// @Description  Bot vs user trade metrics (total, buy, sell, delta). Same params as buy volume except no bucket (timeframe, limit, startTime, endTime, sort, marketTypes, advanceFilter).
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
// @Param        marketTypes   query  string  false  "Market types (all, perp_stable, perp_coin)"  default(all)
// @Param        advanceFilter query  string  false  "Advanced filter (none, normalize)"  default(none)
// @Success      200  {object}  response.BotTrackerResponse
// @Failure      400  {object}  response.ErrorResponse
// @Failure      500  {object}  response.ErrorResponse
// @Router       /v2/botTracker [get]
func (h *BotTrackerHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	q := r.URL.Query()
	req := validator.BindOrderflowNoBucketRequest(q)
	if status, msg := validator.ValidateOrderflowNoBucketRequest(req); status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	params, status, msg := validator.TransformOrderflowNoBucketRequest(req, constants.CatalogTypeBotTracker)
	if status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	data, err := h.service.Get(r.Context(), params)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	rows := make([]response.BotTrackerRow, len(data))
	for i, row := range data {
		rows[i] = response.BotTrackerRow{
			OpenDate: int(row.OpenDate),
			Total:    row.TotalBotTrade,
			Buy:      row.Buy,
			Sell:     row.Sell,
			Delta:    row.Delta,
		}
	}
	response.WriteJSON(w, http.StatusOK, response.BotTrackerResponse{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: mapExchanges(params.Exchanges)},
	})
}
