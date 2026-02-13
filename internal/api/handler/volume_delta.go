package handler

import (
	"net/http"

	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/internal/validator"
	"bitbucket.org/hyblock/go-api/pkg/constants"
	"bitbucket.org/hyblock/go-api/pkg/response"
)

// VolumeDeltaHandler handles GET /v2/volumeDelta (orderflow; uses CVDService).
type VolumeDeltaHandler struct {
	service *service.CVDService
}

// NewVolumeDeltaHandler creates the handler with DI.
func NewVolumeDeltaHandler(svc *service.CVDService) *VolumeDeltaHandler {
	return &VolumeDeltaHandler{service: svc}
}

// ServeHTTP implements http.Handler.
//
// @Summary      Get volume delta
// @Description  Volume delta (buy - sell). Same query params as buy volume; advanceFilter: none, anchor_1h, anchor_4h, or anchor_1d.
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
// @Param        advanceFilter query  string  false  "none, anchor_1h, anchor_4h, anchor_1d"  default(none)
// @Param        bucket        query  string  false  "Bucket size range(s): 1-7 or all, comma-separated"  default(all)
// @Success      200  {object}  response.VolumeDeltaResponse
// @Failure      400  {object}  response.ErrorResponse
// @Failure      500  {object}  response.ErrorResponse
// @Router       /v2/volumeDelta [get]
func (h *VolumeDeltaHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	q := r.URL.Query()
	req := validator.BindVolumeDeltaRequest(q)
	if status, msg := validator.ValidateVolumeDeltaRequest(req); status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	res, status, msg := validator.TransformVolumeDeltaRequest(req, constants.CatalogTypeVolumeDelta)
	if status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	data, err := h.service.GetVolumeDelta(r.Context(), res.Params, res.AdvanceFilter, res.OriginalOpenTime)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	rows := make([]response.VolumeDeltaRow, len(data))
	for i, row := range data {
		rows[i] = response.VolumeDeltaRow{OpenDate: int(row.OpenDate), VolumeDelta: row.Delta}
	}
	exchanges := mapExchanges(res.Params.Exchanges)
	response.WriteJSON(w, http.StatusOK, response.VolumeDeltaResponse{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: exchanges},
	})
}

func mapExchanges(exchanges []string) []string {
	out := make([]string, len(exchanges))
	for i, ex := range exchanges {
		if d, ok := constants.ExchangeMapping[ex]; ok {
			out[i] = d
		} else {
			out[i] = ex
		}
	}
	return out
}
