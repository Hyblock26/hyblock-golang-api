package handler

import (
	"net/http"
	"strconv"

	"bitbucket.org/hyblock/go-api/internal/api/pipeline"
	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/internal/validator"
	"bitbucket.org/hyblock/go-api/pkg/constants"
	"bitbucket.org/hyblock/go-api/pkg/response"
)

// LiquidationLevelTVHandler handles GET /v2/liquidationLevelsTV (timestamp-based liquidation levels).
type LiquidationLevelTVHandler struct {
	service *service.LiquidationLevelTVService
}

// NewLiquidationLevelTVHandler creates the handler with DI.
func NewLiquidationLevelTVHandler(svc *service.LiquidationLevelTVService) *LiquidationLevelTVHandler {
	return &LiquidationLevelTVHandler{service: svc}
}

// ServeHTTP implements http.Handler.
//
// @Summary      Liquidation Levels TV
// @Description  Liquidation levels at a specific timestamp, filtered by leverage, position, tier, and open duration.
// @Tags         liquidation
// @Accept       json
// @Produce      json
// @Param        coin          query  string  true   "Valid coin. Use /catalog to view supported coins and exchanges."
// @Param        exchange      query  string  true   "Single exchange (e.g. binance). Use /catalog for list."
// @Param        timestamp     query  string  false  "Unix timestamp (seconds). Default: current time floored to minute."
// @Param        leverage      query  string  false  "Leverage level: high, medium, low, or all"  default(all)
// @Param        position      query  string  false  "Position type: long, short, or all"  default(all)
// @Param        tier          query  string  false  "Liquidation tier: 1, 2, or 3"  default(1)
// @Param        openDuration  query  string  false  "Max open duration in days (1-99)"  default(14)
// @Param        oidv          query  string  false  "OI Delta ratio range: -1,1"  default(-1,1)
// @Success      200  {object}  response.LiquidationLevelsTVResponse
// @Failure      400  {object}  response.ErrorResponse
// @Failure      422  {object}  response.ErrorResponse
// @Failure      500  {object}  response.ErrorResponse
// @Router       /v2/liquidationLevelsTV [get]
func (h *LiquidationLevelTVHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}

	// Get validated request from pipeline context
	raw := pipeline.Request(r.Context())
	req, ok := raw.(*validator.LiquidationLevelTVRequest)
	if !ok || req == nil {
		response.WriteError(w, http.StatusBadRequest, "INVALID_INPUT", "request not available")
		return
	}

	// Call service to get filtered liquidation levels
	data, err := h.service.Get(r.Context(), req.Params)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}

	// Convert service results to response rows
	rows := make([]response.LiquidationLevelsTVRow, len(data))
	for i, result := range data {
		rows[i] = response.LiquidationLevelsTVRow{
			Timestamp:    result.Timestamp,
			CreationDate: result.CreationDate,
			Tier:         parseInt64(req.Params.Tier),
			Price:        result.Price,
			Leverage:     result.Leverage,
			Side:         result.Side,
			OpenDuration: int64(result.OpenDuration),
		}
	}

	// Map exchange name using constants
	ex := req.Params.Exchange
	if d, ok := constants.ExchangeMapping[ex]; ok {
		ex = d
	}

	// Return response
	response.WriteJSON(w, http.StatusOK, response.LiquidationLevelsTVResponse{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: []string{ex}},
	})
}

// parseInt64 converts a string to int64, returning 0 on error.
func parseInt64(s string) int64 {
	if s == "" {
		return 0
	}
	val, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0
	}
	return val
}
