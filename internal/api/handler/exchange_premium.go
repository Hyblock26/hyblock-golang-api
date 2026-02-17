package handler

import (
	"net/http"

	"bitbucket.org/hyblock/go-api/internal/api/pipeline"
	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/internal/validator"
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
// @Summary      Exchange Premium
// @Description  Measures the price difference of an asset between two exchanges using closing prices, expressed as either a raw price difference or percentage premium. A positive value indicates the asset is trading higher on the reference exchange.
// @Tags         orderflow
// @Accept       json
// @Produce      json
// @Param        coin          query  string  true   "Valid coin. Use /catalog to view supported coins and exchanges."
// @Param        exchange1     query  string  true   "First exchange (e.g. binance). Single exchange only."
// @Param        exchange2     query  string  true   "Second exchange (e.g. bybit). Single exchange only."
// @Param        timeframe     query  string  false  "Timeframe: 1m, 5m, 15m, 1h, 4h, 1d"  default(1m)
// @Param        limit         query  string  false  "Limit size. Values: 5, 10, 20, 50, 100, 500, 1000"  default(50)
// @Param        startTime     query  string  false  "Start time (unix timestamp). Default: derived from endTime and limit."
// @Param        endTime       query  string  false  "End time (unix timestamp). Default: current time."
// @Param        sort          query  string  false  "asc = ascending (oldest first), desc = descending (newest first)"  default(asc)
// @Param        advanceFilter query  string  false  "none = raw values; normalize = scale series to 0–100 range"  default(none)
// @Param        mode          query  string  false  "standard = raw price difference; percentage = premium as percentage"  default(standard)
// @Success      200  {object}  response.ExchangePremiumResponse
// @Failure      400  {object}  response.ErrorResponse
// @Failure      422  {object}  response.ErrorResponse
// @Failure      500  {object}  response.ErrorResponse
// @Router       /v2/exchangePremium [get]
func (h *ExchangePremiumHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	raw := pipeline.Request(r.Context())
	req, ok := raw.(*validator.ExchangePremiumRequest)
	if !ok || req == nil {
		response.WriteError(w, http.StatusBadRequest, "INVALID_INPUT", "request not available")
		return
	}
	data, err := h.service.Get(r.Context(), req.Params)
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
	exchanges := mapExchanges([]string{req.Params.Exchange1, req.Params.Exchange2})
	response.WriteJSON(w, http.StatusOK, response.ExchangePremiumResponse{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: exchanges},
	})
}
