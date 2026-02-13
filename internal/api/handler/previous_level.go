package handler

import (
	"net/http"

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
// @Summary      Get previous levels (pdLevels)
// @Description  Returns previous level OHLC (open, high, low, eq). Same query params apply to /v2/pwLevels and /v2/pmLevels.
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
// @Param        advanceFilter query  string  false  "Advanced filter (none, normalize)"  default(none)
// @Success      200  {object}  response.PreviousLevelResponse
// @Failure      400  {object}  response.ErrorResponse
// @Failure      500  {object}  response.ErrorResponse
// @Router       /v2/pdLevels [get]
func (h *PreviousLevelHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	q := r.URL.Query()
	req := validator.BindPreviousLevelRequest(q)
	if status, msg := validator.ValidatePreviousLevelRequest(req); status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	params, status, msg := validator.TransformPreviousLevelRequest(req)
	if status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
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
