package handler

import (
	"net/http"

	"bitbucket.org/hyblock/go-api/internal/api/pipeline"
	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/internal/validator"
	"bitbucket.org/hyblock/go-api/pkg/response"
)

// OpenInterestHandler handles GET /v2/openInterest.
type OpenInterestHandler struct {
	service *service.OpenInterestService
}

func NewOpenInterestHandler(svc *service.OpenInterestService) *OpenInterestHandler {
	return &OpenInterestHandler{service: svc}
}

// ServeHTTP implements http.Handler.
//
// @Summary      Open Interest
// @Description  Open Interest (OI) is the contracts (or positions) open (or outstanding) in the market. Returns OHLC series. Use advanceFilter `normalize` to scale the series to a 0–100 range; default `none` uses raw market values.
// @Tags         open-interest
// @Accept       json
// @Produce      json
// @Param        coin          query     string  true   "Valid coin. Use /catalog to view supported coins and exchanges."
// @Param        exchange      query     string  false  "Valid exchange; single or comma-separated. Omit for all supported. Use /catalog for list."
// @Param        timeframe     query     string  false  "Timeframe: 1m, 5m, 15m, 1h, 4h, 1d"  default(1m)
// @Param        limit         query     string  false  "Limit size. Values: 5, 10, 20, 50, 100, 500, 1000"  default(50)
// @Param        startTime     query     string  false  "Start time (unix timestamp). Default: derived from endTime and limit."
// @Param        endTime       query     string  false  "End time (unix timestamp). Default: current time."
// @Param        sort          query     string  false  "asc = ascending (oldest first), desc = descending (newest first)"  default(asc)
// @Param        marketTypes   query     string  false  "Market types: all, perp_stable, perp_coin (perp only)"  default(all)
// @Param        advanceFilter query     string  false  "none = raw values; normalize = scale series to 0–100 range per selection"  default(none)
// @Success      200  {object}  response.OpenInterestResponse
// @Failure      400  {object}  response.ErrorResponse
// @Failure      422  {object}  response.ErrorResponse
// @Failure      500  {object}  response.ErrorResponse
// @Router       /v2/openInterest [get]
func (h *OpenInterestHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	raw := pipeline.Request(r.Context())
	req, ok := raw.(*validator.OpenInterestRequest)
	if !ok || req == nil {
		response.WriteError(w, http.StatusBadRequest, "INVALID_INPUT", "request required")
		return
	}
	dataRows, err := h.service.Get(r.Context(), req.Params)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	rows := make([]response.OpenInterestRowResp, len(dataRows))
	for i, row := range dataRows {
		rows[i] = response.OpenInterestRowResp{OpenDate: int(row.OpenDate), Open: row.Open, Low: row.Low, High: row.High, Close: row.Close}
	}
	response.WriteJSON(w, http.StatusOK, response.OpenInterestResponse{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: mapExchanges(req.Params.Exchanges)},
	})
}

// OpenInterestDeltaHandler handles GET /v2/openInterestDelta.
type OpenInterestDeltaHandler struct {
	service *service.OpenInterestService
}

func NewOpenInterestDeltaHandler(svc *service.OpenInterestService) *OpenInterestDeltaHandler {
	return &OpenInterestDeltaHandler{service: svc}
}

// ServeHTTP implements http.Handler.
//
// @Summary      Open Interest Delta
// @Description  Change in open interest over a specific time period. advanceFilter: `none` for raw delta; `anchor_1h` / `anchor_4h` / `anchor_1d` to compute anchored indicators with 1-hour, 4-hour, or 1-day anchor window (UTC).
// @Tags         open-interest
// @Accept       json
// @Produce      json
// @Param        coin          query     string  true   "Valid coin. Use /catalog to view supported coins and exchanges."
// @Param        exchange      query     string  false  "Valid exchange; single or comma-separated. Omit for all supported. Use /catalog for list."
// @Param        timeframe     query     string  false  "Timeframe: 1m, 5m, 15m, 1h, 4h, 1d"  default(1m)
// @Param        limit         query     string  false  "Limit size. Values: 5, 10, 20, 50, 100, 500, 1000"  default(50)
// @Param        startTime     query     string  false  "Start time (unix timestamp). Default: derived from endTime and limit."
// @Param        endTime       query     string  false  "End time (unix timestamp). Default: current time."
// @Param        sort          query     string  false  "asc = ascending (oldest first), desc = descending (newest first)"  default(asc)
// @Param        marketTypes   query     string  false  "Market types: all, perp_stable, perp_coin (perp only)"  default(all)
// @Param        advanceFilter query     string  false  "none = raw; anchor_1h / anchor_4h / anchor_1d = anchored indicator with that window (UTC)"  default(none)
// @Success      200  {object}  response.OpenInterestDeltaResponse
// @Failure      400  {object}  response.ErrorResponse
// @Failure      422  {object}  response.ErrorResponse
// @Failure      500  {object}  response.ErrorResponse
// @Router       /v2/openInterestDelta [get]
func (h *OpenInterestDeltaHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	raw := pipeline.Request(r.Context())
	req, ok := raw.(*validator.OpenInterestDeltaRequest)
	if !ok || req == nil {
		response.WriteError(w, http.StatusBadRequest, "INVALID_INPUT", "request required")
		return
	}
	dataRows, err := h.service.GetOpenInterestDelta(r.Context(), req.Params, req.AdvanceFilter, req.OriginalOpenTime)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	rows := make([]response.OpenInterestDeltaRowResp, len(dataRows))
	for i, row := range dataRows {
		rows[i] = response.OpenInterestDeltaRowResp{OpenDate: int(row.OpenDate), OpenInterestDelta: row.OpenInterestDelta}
	}
	response.WriteJSON(w, http.StatusOK, response.OpenInterestDeltaResponse{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: mapExchanges(req.Params.Exchanges)},
	})
}

// AnchoredOIDeltaHandler handles GET /v2/anchoredOIDelta.
type AnchoredOIDeltaHandler struct {
	service *service.OpenInterestService
}

func NewAnchoredOIDeltaHandler(svc *service.OpenInterestService) *AnchoredOIDeltaHandler {
	return &AnchoredOIDeltaHandler{service: svc}
}

// ServeHTTP implements http.Handler.
//
// @Summary      Anchored OI Delta
// @Description  Measures Open Interest Delta (OIDelta) anchored daily, 4-hourly, or hourly (UTC timezone), offering comparative insights into open interest changes against prior periods.
// @Tags         open-interest
// @Accept       json
// @Produce      json
// @Param        coin        query     string  true   "Valid coin. Use /catalog to view supported coins and exchanges."
// @Param        exchange    query     string  false  "Valid exchange; single or comma-separated. Omit for all supported. Use /catalog for list."
// @Param        timeframe   query     string  false  "Timeframe: 1m, 5m, 15m, 1h, 4h, 1d"  default(1m)
// @Param        limit       query     string  false  "Limit size. Values: 5, 10, 20, 50, 100, 500, 1000"  default(50)
// @Param        startTime   query     string  false  "Start time (unix timestamp). Default: derived from endTime and limit."
// @Param        endTime     query     string  false  "End time (unix timestamp). Default: current time."
// @Param        sort        query     string  false  "asc = ascending (oldest first), desc = descending (newest first)"  default(asc)
// @Param        marketTypes query     string  false  "Market types: all, perp_stable, perp_coin (perp only)"  default(all)
// @Param        anchor      query     string  false  "Anchor period (UTC): 1h = 1 hour, 4h = 4 hours, 1d = 1 day"  default(1d)
// @Success      200  {object}  response.AnchoredOIDeltaResponse
// @Failure      400  {object}  response.ErrorResponse
// @Failure      422  {object}  response.ErrorResponse
// @Failure      500  {object}  response.ErrorResponse
// @Router       /v2/anchoredOIDelta [get]
func (h *AnchoredOIDeltaHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	raw := pipeline.Request(r.Context())
	req, ok := raw.(*validator.AnchoredOIDeltaRequest)
	if !ok || req == nil {
		response.WriteError(w, http.StatusBadRequest, "INVALID_INPUT", "request required")
		return
	}
	dataRows, err := h.service.GetAnchoredOIDelta(r.Context(), req.Params, req.Anchor, req.OriginalOpenTime)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	rows := make([]response.AnchoredOIDeltaRowResp, len(dataRows))
	for i, row := range dataRows {
		rows[i] = response.AnchoredOIDeltaRowResp{OpenDate: int(row.OpenDate), CumulativeOIDelta: row.OpenInterestDelta}
	}
	response.WriteJSON(w, http.StatusOK, response.AnchoredOIDeltaResponse{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: mapExchanges(req.Params.Exchanges)},
	})
}
