package handler

import (
	"net/http"

	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/internal/validator"
	"bitbucket.org/hyblock/go-api/pkg/constants"
	"bitbucket.org/hyblock/go-api/pkg/response"
)

// BuyVolumeHandler handles GET /v2/buyVolume (orderflow indicator; uses CVDService).
type BuyVolumeHandler struct {
	service *service.CVDService
}

// NewBuyVolumeHandler creates the handler with DI.
func NewBuyVolumeHandler(svc *service.CVDService) *BuyVolumeHandler {
	return &BuyVolumeHandler{service: svc}
}

// ServeHTTP implements http.Handler.
//
// @Summary      Get buy volume
// @Description  Aggregates the volume from market buy orders. Matches Python VolumeRequest (timeframe, startTime, endTime, sort, marketTypes, advanceFilter).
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
// @Param        bucket         query  string  false  "Bucket size range(s): 1-7 or all, comma-separated (1=0To100, 2=100To1k, 3=1kTo10k, 4=10kTo100k, 5=100kTo1M, 6=1MTo10M, 7=10MPlus)"  default(all)
// @Success      200  {object}  response.BuyVolumeResponse
// @Failure      400  {object}  response.ErrorResponse
// @Failure      500  {object}  response.ErrorResponse
// @Router       /v2/buyVolume [get]
func (h *BuyVolumeHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	q := r.URL.Query()
	req := validator.BindOrderflowVolumeRequest(q)
	if status, msg := validator.ValidateOrderflowVolumeRequest(req); status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	params, status, msg := validator.TransformOrderflowVolumeRequest(req, constants.CatalogTypeBuyVolume)
	if status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	data, err := h.service.Get(r.Context(), params, constants.CVDFieldBuy)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	rows := make([]response.BuyVolumeRow, len(data))
	for i, row := range data {
		rows[i] = response.BuyVolumeRow{OpenDate: int(row.OpenDate), BuyVolume: row.BuyVolume}
	}
	resp := response.BuyVolumeResponse{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: mapExchanges(params.Exchanges)},
	}
	response.WriteJSON(w, http.StatusOK, resp)
}
