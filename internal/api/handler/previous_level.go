package handler

import (
	"net/http"

	"bitbucket.org/hyblock/go-api/internal/api/pipeline"
	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/internal/validator"
	"bitbucket.org/hyblock/go-api/pkg/response"
)

// PreviousLevelHandler handles GET /v2/pdLevels, /pwLevels, /pmLevels (same collection, filtered by metaData.type).
type PreviousLevelHandler struct {
	service   *service.PreviousLevelService
	levelType string // day | week | month (metaData.type)
}

func NewPreviousLevelHandler(svc *service.PreviousLevelService, levelType string) *PreviousLevelHandler {
	return &PreviousLevelHandler{service: svc, levelType: levelType}
}

// ServeHTTP implements http.Handler. Serves pdLevels, pwLevels, and pmLevels (same params; collection differs).
//
// @Summary      Previous Day Level
// @Description  Tracks key technical levels from the previous day (UTC): high, low, open, and equilibrium (average of high and low). Same query params apply to /v2/pwLevels (previous week) and /v2/pmLevels (previous month).
// @Tags         orderflow
// @Accept       json
// @Produce      json
// @Param        coin          query  string  true   "Valid coin. Use /catalog to view supported coins and exchanges."
// @Param        exchange      query  string  true   "Single exchange (e.g. binance). Use /catalog for list."
// @Param        timeframe     query  string  false  "Timeframe: 1m, 5m, 15m, 1h, 4h, 1d"  default(1m)
// @Param        limit         query  string  false  "Limit size. Values: 5, 10, 20, 50, 100, 500, 1000"  default(50)
// @Param        startTime     query  string  false  "Start time (unix timestamp). Default: derived from endTime and limit."
// @Param        endTime       query  string  false  "End time (unix timestamp). Default: current time."
// @Param        sort          query  string  false  "asc = ascending (oldest first), desc = descending (newest first)"  default(asc)
// @Param        advanceFilter query  string  false  "none = raw values; normalize = scale series to 0–100 range"  default(none)
// @Success      200  {object}  response.PreviousLevelResponse
// @Failure      400  {object}  response.ErrorResponse
// @Failure      422  {object}  response.ErrorResponse
// @Failure      500  {object}  response.ErrorResponse
// @Router       /v2/pdLevels [get]
func (h *PreviousLevelHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	raw := pipeline.Request(r.Context())
	req, ok := raw.(*validator.PreviousLevelRequest)
	if !ok || req == nil {
		response.WriteError(w, http.StatusBadRequest, "INVALID_INPUT", "request not available")
		return
	}
	params := req.Params
	data, err := h.service.Get(r.Context(), params, h.levelType)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	rows := make([]response.PreviousLevelRow, len(data))
	for i, row := range data {
		rows[i] = response.PreviousLevelRow{
			OpenDate: int(row.OpenDate),
			Open:     row.PdOpen,
			High:     row.PdHigh,
			Low:      row.PdLow,
			Eq:       row.PdEq,
		}
	}
	response.WriteJSON(w, http.StatusOK, response.PreviousLevelResponse{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: mapExchanges([]string{params.Exchange})},
	})
}
