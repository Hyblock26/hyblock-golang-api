package handler

import (
	"net/http"

	"bitbucket.org/hyblock/go-api/internal/api/pipeline"
	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/internal/validator"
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
// @Summary      Slippage
// @Description  Measures the difference between the expected execution price and the actual execution price of trades. High slippage can indicate low liquidity, delays, or large order impact.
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
// @Param        marketTypes   query  string  false  "Market types: all, perp_stable, perp_coin"  default(all)
// @Param        advanceFilter query  string  false  "none = raw values; normalize = scale series to 0–100 range"  default(none)
// @Param        tradeType     query  string  false  "Filter by side: all, buy, sell"  default(all)
// @Success      200  {object}  response.SlippageResponse
// @Failure      400  {object}  response.ErrorResponse
// @Failure      422  {object}  response.ErrorResponse
// @Failure      500  {object}  response.ErrorResponse
// @Router       /v2/slippage [get]
func (h *SlippageHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	raw := pipeline.Request(r.Context())
	req, ok := raw.(*validator.SlippageRequest)
	if !ok || req == nil {
		response.WriteError(w, http.StatusBadRequest, "INVALID_INPUT", "request not available")
		return
	}
	params := req.Params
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
