package handler

import (
	"net/http"

	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/internal/validator"
	"bitbucket.org/hyblock/go-api/pkg/constants"
	"bitbucket.org/hyblock/go-api/pkg/response"
)

// ParticipationRatioHandler handles GET /v2/participationRatio.
type ParticipationRatioHandler struct {
	service *service.TOCService
}

func NewParticipationRatioHandler(svc *service.TOCService) *ParticipationRatioHandler {
	return &ParticipationRatioHandler{service: svc}
}

// ServeHTTP implements http.Handler.
//
// @Summary      Get participation ratio
// @Description  Participation ratio. Same params as buy volume except no bucket (timeframe, limit, startTime, endTime, sort, marketTypes, advanceFilter).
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
// @Success      200  {object}  response.ParticipationRatioResponse
// @Failure      400  {object}  response.ErrorResponse
// @Failure      500  {object}  response.ErrorResponse
// @Router       /v2/participationRatio [get]
func (h *ParticipationRatioHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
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
	params, status, msg := validator.TransformOrderflowNoBucketRequest(req, constants.CatalogTypeParticipationRatio)
	if status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	data, err := h.service.Get(r.Context(), params)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	rows := make([]response.ParticipationRatioRow, len(data))
	for i, row := range data {
		rows[i] = response.ParticipationRatioRow{OpenDate: int(row.OpenDate), ParticipationRatio: row.ParticipationRatio}
	}
	response.WriteJSON(w, http.StatusOK, response.ParticipationRatioResponse{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: mapExchanges(params.Exchanges)},
	})
}
