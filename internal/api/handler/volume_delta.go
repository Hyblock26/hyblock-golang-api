package handler

import (
	"net/http"

	"bitbucket.org/hyblock/go-api/internal/api/pipeline"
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
// @Summary      Volume delta
// @Description  Calculates the difference between buy and sell volume, revealing which side (buy or sell) holds dominance in the market.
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
// @Param        advanceFilter query  string  false  "none = raw; anchor_1h / anchor_4h / anchor_1d = anchored indicator with that window (UTC)"  default(none)
// @Param        bucket        query  string  false  "Bucket size(s): 1-7 or all, comma-separated. 1=0To100, 2=100To1k, 3=1kTo10k, 4=10kTo100k, 5=100kTo1M, 6=1MTo10M, 7=10MPlus"  default(all)
// @Success      200  {object}  response.VolumeDeltaResponse
// @Failure      400  {object}  response.ErrorResponse
// @Failure      422  {object}  response.ErrorResponse
// @Failure      500  {object}  response.ErrorResponse
// @Router       /v2/volumeDelta [get]
func (h *VolumeDeltaHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	raw := pipeline.Request(r.Context())
	req, ok := raw.(*validator.VolumeDeltaRequest)
	if !ok || req == nil {
		response.WriteError(w, http.StatusBadRequest, "INVALID_INPUT", "request not available")
		return
	}
	res := req.Result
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
