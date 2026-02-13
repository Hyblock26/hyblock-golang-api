package handler

import (
	"net/http"

	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/internal/validator"
	"bitbucket.org/hyblock/go-api/pkg/constants"
	"bitbucket.org/hyblock/go-api/pkg/response"
)

// SlippageHandler handles GET /v2/slippage.
type SlippageHandler struct {
	service *service.SlippageService
}

func NewSlippageHandler(svc *service.SlippageService) *SlippageHandler {
	return &SlippageHandler{service: svc}
}

// ServeHTTP implements http.Handler.
//
// @Summary      Get slippage
// @Description  Returns slippage metrics (high, max, total) for the given coin and exchange(s).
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
// @Param        tradeType     query  string  false  "Trade type (all, buy, sell)"  default(all)
// @Success      200  {object}  response.SlippageResponse
// @Failure      400  {object}  response.ErrorResponse
// @Failure      500  {object}  response.ErrorResponse
// @Router       /v2/slippage [get]
func (h *SlippageHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	q := r.URL.Query()
	req := validator.BindSlippageRequest(q)
	if status, msg := validator.ValidateSlippageRequest(req); status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	params, status, msg := validator.TransformSlippageRequest(req, constants.CatalogTypeSlippage)
	if status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	data, err := h.service.Get(r.Context(), params)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	rows := make([]response.SlippageRow, len(data))
	for i, row := range data {
		rows[i] = response.SlippageRow{
			OpenDate: int(row.OpenDate),
			High:     row.High,
			Max:      row.High,
			Total:    row.Total,
		}
	}
	response.WriteJSON(w, http.StatusOK, response.SlippageResponse{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: mapExchanges(params.Exchanges)},
	})
}
