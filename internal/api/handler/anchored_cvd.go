package handler

import (
	"net/http"

	"bitbucket.org/hyblock/go-api/internal/api/pipeline"
	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/internal/validator"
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
// @Summary      Anchored CVD
// @Description  Calculates the Cumulative Volume Delta (CVD), anchored daily, 4-hourly, or hourly (UTC timezone), enabling users to easily track volume shifts relative to previous periods for trend analysis.
// @Tags         orderflow
// @Accept       json
// @Produce      json
// @Param        coin        query  string  true   "Valid coin. Use /catalog to view supported coins and exchanges."
// @Param        exchange    query  string  false  "Valid exchange; single or comma-separated. Omit for all supported. Use /catalog for list."
// @Param        timeframe   query  string  false  "Timeframe: 1m, 5m, 15m, 1h, 4h, 1d"  default(1m)
// @Param        limit       query  string  false  "Limit size. Values: 5, 10, 20, 50, 100, 500, 1000"  default(50)
// @Param        startTime   query  string  false  "Start time (unix timestamp). Default: derived from endTime and limit."
// @Param        endTime     query  string  false  "End time (unix timestamp). Default: current time."
// @Param        sort        query  string  false  "asc = ascending (oldest first), desc = descending (newest first)"  default(asc)
// @Param        marketTypes query  string  false  "Market types: all, perp_stable, perp_coin"  default(all)
// @Param        bucket      query  string  false  "Bucket size(s): 1-7 or all, comma-separated. 1=0To100, 2=100To1k, 3=1kTo10k, 4=10kTo100k, 5=100kTo1M, 6=1MTo10M, 7=10MPlus"  default(all)
// @Param        anchor      query  string  false  "Anchor period (UTC): 1h = 1 hour, 4h = 4 hours, 1d = 1 day"  default(1d)
// @Success      200  {object}  response.AnchoredCVDResponse
// @Failure      400  {object}  response.ErrorResponse
// @Failure      422  {object}  response.ErrorResponse
// @Failure      500  {object}  response.ErrorResponse
// @Router       /v2/anchoredCVD [get]
func (h *AnchoredCVDHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	raw := pipeline.Request(r.Context())
	req, ok := raw.(*validator.AnchoredCVDRequest)
	if !ok || req == nil {
		response.WriteError(w, http.StatusBadRequest, "INVALID_INPUT", "request not available")
		return
	}
	res := req.Result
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
