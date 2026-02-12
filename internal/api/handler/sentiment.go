package handler

import (
	"net/http"

	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/internal/validator"
	"bitbucket.org/hyblock/go-api/pkg/response"
)

// FearAndGreedHandler handles GET /v2/fearAndGreed.
type FearAndGreedHandler struct {
	service *service.FearGreedService
}

func NewFearAndGreedHandler(svc *service.FearGreedService) *FearAndGreedHandler {
	return &FearAndGreedHandler{service: svc}
}

func (h *FearAndGreedHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	q := r.URL.Query()
	params, status, msg := validator.ValidateLongsShortQuery(q.Get("coin"), q.Get("exchange"), q.Get("limit"), q.Get("timestamp"))
	if status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	dataRows, err := h.service.Get(r.Context(), params)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	rows := make([]response.FearAndGreedRowResp, len(dataRows))
	for i, row := range dataRows {
		rows[i] = response.FearAndGreedRowResp{OpenDate: int(row.OpenDate), Value: row.Value}
	}
	response.WriteJSON(w, http.StatusOK, response.FearAndGreedResponse{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: mapExchanges(params.Exchanges)},
	})
}

// UserBotRatioHandler handles GET /v2/userBotRatio.
type UserBotRatioHandler struct {
	service *service.UserBotRatioService
}

func NewUserBotRatioHandler(svc *service.UserBotRatioService) *UserBotRatioHandler {
	return &UserBotRatioHandler{service: svc}
}

func (h *UserBotRatioHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	q := r.URL.Query()
	params, status, msg := validator.ValidateLongsShortQuery(q.Get("coin"), q.Get("exchange"), q.Get("limit"), q.Get("timestamp"))
	if status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	dataRows, err := h.service.Get(r.Context(), params)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	rows := make([]response.UserBotRatioRowResp, len(dataRows))
	for i, row := range dataRows {
		rows[i] = response.UserBotRatioRowResp{
			OpenDate: int(row.OpenDate),
			Users:    row.Users,
			Bots:     row.Bots,
			UbRatio:  row.UbRatio,
		}
	}
	response.WriteJSON(w, http.StatusOK, response.UserBotRatioResponse{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: mapExchanges(params.Exchanges)},
	})
}

// MarginLendingRatioHandler handles GET /v2/marginLendingRatio.
type MarginLendingRatioHandler struct {
	service *service.MarginLendingRatioService
}

func NewMarginLendingRatioHandler(svc *service.MarginLendingRatioService) *MarginLendingRatioHandler {
	return &MarginLendingRatioHandler{service: svc}
}

func (h *MarginLendingRatioHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	q := r.URL.Query()
	params, status, msg := validator.ValidateLongsShortQuery(q.Get("coin"), q.Get("exchange"), q.Get("limit"), q.Get("timestamp"))
	if status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	dataRows, err := h.service.Get(r.Context(), params)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	rows := make([]response.MarginLendingRatioRowResp, len(dataRows))
	for i, row := range dataRows {
		rows[i] = response.MarginLendingRatioRowResp{
			OpenDate:           int(row.OpenDate),
			MarginLendingRatio: row.MarginLendingRatio,
		}
	}
	response.WriteJSON(w, http.StatusOK, response.MarginLendingRatioResponse{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: mapExchanges(params.Exchanges)},
	})
}
