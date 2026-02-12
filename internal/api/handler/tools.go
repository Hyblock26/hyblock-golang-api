package handler

import (
	"net/http"

	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/internal/validator"
	"bitbucket.org/hyblock/go-api/pkg/response"
)

// ProfilesToolHandler handles GET /v2/profilesTool.
type ProfilesToolHandler struct {
	service *service.ProfilesToolService
}

func NewProfilesToolHandler(svc *service.ProfilesToolService) *ProfilesToolHandler {
	return &ProfilesToolHandler{service: svc}
}

func (h *ProfilesToolHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	q := r.URL.Query()
	params, status, msg := validator.ValidateProfilesToolQuery(
		q.Get("coin"),
		q.Get("exchange"),
		q.Get("lookback"),
		q.Get("profileType"),
		q.Get("precision"),
	)
	if status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	data, statusCode, err := h.service.Get(r.Context(), params.Coin, params.Exchange, params.Lookback, params.ProfileType, params.Precision)
	if err != nil {
		if statusCode != 0 {
			response.WriteError(w, statusCode, "UPSTREAM_ERROR", err.Error())
			return
		}
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	response.WriteJSON(w, http.StatusOK, data)
}

// PositionHeatmapHandler handles GET /v2/positionHeatmap.
type PositionHeatmapHandler struct {
	service *service.PositionHeatmapService
}

func NewPositionHeatmapHandler(svc *service.PositionHeatmapService) *PositionHeatmapHandler {
	return &PositionHeatmapHandler{service: svc}
}

func (h *PositionHeatmapHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	q := r.URL.Query()
	params, status, msg := validator.ValidatePositionHeatmapQuery(
		q.Get("coin"),
		q.Get("exchange"),
		q.Get("lookback"),
		q.Get("graphType"),
		q.Get("timestamp"),
	)
	if status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	data, statusCode, err := h.service.Get(r.Context(), params.Coin, params.Exchange, params.Lookback, params.GraphType)
	if err != nil {
		if statusCode != 0 {
			response.WriteError(w, statusCode, "UPSTREAM_ERROR", err.Error())
			return
		}
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	response.WriteJSON(w, http.StatusOK, data)
}
