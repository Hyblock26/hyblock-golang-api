package handler

import (
	"net/http"

	"bitbucket.org/hyblock/go-api/internal/api/pipeline"
	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/internal/validator"
	"bitbucket.org/hyblock/go-api/pkg/constants"
	"bitbucket.org/hyblock/go-api/pkg/response"
)

// SellVolumeHandler handles GET /v2/sellVolume (orderflow indicator; uses CVDService).
type SellVolumeHandler struct {
	service *service.CVDService
}

// NewSellVolumeHandler creates the handler with DI.
func NewSellVolumeHandler(svc *service.CVDService) *SellVolumeHandler {
	return &SellVolumeHandler{service: svc}
}

// ServeHTTP implements http.Handler.
//
// @Summary      Sell volume
// @Description  Aggregates the volume from market sell orders, summing the size of every market order on the sell side to reflect selling pressure.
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
// @Param        bucket        query  string  false  "Bucket size(s): 1-7 or all, comma-separated. 1=0To100, 2=100To1k, 3=1kTo10k, 4=10kTo100k, 5=100kTo1M, 6=1MTo10M, 7=10MPlus"  default(all)
// @Success      200  {object}  response.SellVolumeResponse
// @Failure      400  {object}  response.ErrorResponse
// @Failure      422  {object}  response.ErrorResponse
// @Failure      500  {object}  response.ErrorResponse
// @Router       /v2/sellVolume [get]
func (h *SellVolumeHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	raw := pipeline.Request(r.Context())
	req, ok := raw.(*validator.OrderflowVolumeRequest)
	if !ok || req == nil || len(req.Params.Exchanges) == 0 {
		response.WriteError(w, http.StatusBadRequest, "INVALID_INPUT", "request not available")
		return
	}
	params := req.Params
	data, err := h.service.Get(r.Context(), params, constants.CVDFieldSell)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	rows := make([]response.SellVolumeRow, len(data))
	for i, row := range data {
		rows[i] = response.SellVolumeRow{OpenDate: int(row.OpenDate), SellVolume: row.SellVolume}
	}
	resp := response.SellVolumeResponse{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: mapExchanges(params.Exchanges)},
	}
	response.WriteJSON(w, http.StatusOK, resp)
}
