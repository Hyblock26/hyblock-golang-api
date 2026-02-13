package handler

import (
	"net/http"

	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/internal/validator"
	"bitbucket.org/hyblock/go-api/pkg/constants"
	"bitbucket.org/hyblock/go-api/pkg/response"
)

// AnchoredCVDHandler handles GET /v2/anchoredCVD (orderflow; uses CVDService).
type AnchoredCVDHandler struct {
	service *service.CVDService
}

// NewAnchoredCVDHandler creates the handler with DI.
func NewAnchoredCVDHandler(svc *service.CVDService) *AnchoredCVDHandler {
	return &AnchoredCVDHandler{service: svc}
}

// ServeHTTP implements http.Handler.
//
// @Summary      Get anchored CVD
// @Description  Anchored cumulative volume delta. Same params as buy volume plus anchor (1h, 4h, 1d).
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
// @Param        bucket        query  string  false  "Bucket size range(s): 1-7 or all, comma-separated"  default(all)
// @Param        anchor        query  string  false  "Anchor period: 1h, 4h, or 1d"  default(1d)
// @Success      200  {object}  response.AnchoredCVDResponse
// @Failure      400  {object}  response.ErrorResponse
// @Failure      500  {object}  response.ErrorResponse
// @Router       /v2/anchoredCVD [get]
func (h *AnchoredCVDHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	q := r.URL.Query()
	req := validator.BindAnchoredCVDRequest(q)
	if status, msg := validator.ValidateAnchoredCVDRequest(req); status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	res, status, msg := validator.TransformAnchoredCVDRequest(req, constants.CatalogTypeAnchoredCVD)
	if status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	data, err := h.service.GetAnchoredCVD(r.Context(), res.Params, res.Anchor, res.OriginalOpenTime)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	rows := make([]response.AnchoredCVDRow, len(data))
	for i, row := range data {
		rows[i] = response.AnchoredCVDRow{OpenDate: int(row.OpenDate), CumulativeDelta: row.Delta}
	}
	exchanges := mapExchanges(res.Params.Exchanges)
	response.WriteJSON(w, http.StatusOK, response.AnchoredCVDResponse{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: exchanges},
	})
}
