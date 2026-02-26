package handler

import (
	"net/http"

	"bitbucket.org/hyblock/go-api/internal/api/pipeline"
	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/internal/validator"
	"bitbucket.org/hyblock/go-api/pkg/response"
)

// MarginLendingRatioHandler handles GET /v2/marginLendingRatio (single exchange).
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
	raw := pipeline.Request(r.Context())
	req, ok := raw.(*validator.MarginLendingRatioRequest)
	if !ok || req == nil || len(req.Params.Exchanges) == 0 {
		response.WriteError(w, http.StatusBadRequest, "INVALID_INPUT", "request not available")
		return
	}
	params := req.Params
	dataRows, err := h.service.Get(r.Context(), params)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	rows := make([]response.MarginLendingRatioRow, len(dataRows))
	for i, r := range dataRows {
		rows[i] = response.MarginLendingRatioRow{OpenDate: int(r.OpenDate), MarginLendingRatio: r.MarginLendingRatio}
	}
	response.WriteJSON(w, http.StatusOK, response.MarginLendingRatioResponse{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: mapExchanges(params.Exchanges)},
	})
}

// FearAndGreedHandler handles GET /v2/fearAndGreed (no exchange, no symbol).
type FearAndGreedHandler struct {
	service *service.FearAndGreedService
}

func NewFearAndGreedHandler(svc *service.FearAndGreedService) *FearAndGreedHandler {
	return &FearAndGreedHandler{service: svc}
}

func (h *FearAndGreedHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	raw := pipeline.Request(r.Context())
	exchanges := []string{"bitmex"}
	req, ok := raw.(*validator.FearAndGreedRequest)
	if !ok || req == nil || len(exchanges) == 0 {
		response.WriteError(w, http.StatusBadRequest, "INVALID_INPUT", "request not available")
		return
	}
	params := req.Params
	dataRows, err := h.service.Get(r.Context(), params)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	rows := make([]response.FearAndGreedRow, len(dataRows))
	for i, r := range dataRows {
		rows[i] = response.FearAndGreedRow{OpenDate: int(r.OpenDate), FearAndGreed: r.FearAndGreed}
	}
	response.WriteJSON(w, http.StatusOK, response.FearAndGreedResponse{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: mapExchanges(exchanges)},
	})
}

// UserBotRatioHandler handles GET /v2/userBotRatio (no exchange, no symbol).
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
	raw := pipeline.Request(r.Context())
	exchanges := []string{"bitmex"}
	req, ok := raw.(*validator.UserBotRatioRequest)
	if !ok || req == nil || len(exchanges) == 0 {
		response.WriteError(w, http.StatusBadRequest, "INVALID_INPUT", "request not available")
		return
	}
	params := req.Params
	dataRows, err := h.service.Get(r.Context(), params)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	rows := make([]response.UserBotRatioRow, len(dataRows))
	for i, r := range dataRows {
		rows[i] = response.UserBotRatioRow{OpenDate: int(r.OpenDate), Users: r.Users, Bots: r.Bots, UbRatio: r.UbRatio}
	}
	response.WriteJSON(w, http.StatusOK, response.UserBotRatioResponse{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: mapExchanges(exchanges)},
	})
}

// StableCoinPremiumHandler handles GET /v2/stableCoinPremium (no exchange, no symbol).
type StableCoinPremiumHandler struct {
	service *service.StableCoinPremiumService
}

func NewStableCoinPremiumHandler(svc *service.StableCoinPremiumService) *StableCoinPremiumHandler {
	return &StableCoinPremiumHandler{service: svc}
}

func (h *StableCoinPremiumHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	raw := pipeline.Request(r.Context())
	exchanges := []string{"bitmex"}
	req, ok := raw.(*validator.StableCoinPremiumRequest)
	if !ok || req == nil || len(exchanges) == 0 {
		response.WriteError(w, http.StatusBadRequest, "INVALID_INPUT", "request not available")
		return
	}
	params := req.Params
	dataRows, err := h.service.Get(r.Context(), params)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	rows := make([]response.StableCoinPremiumRow, len(dataRows))
	for i, r := range dataRows {
		rows[i] = response.StableCoinPremiumRow{OpenDate: int(r.OpenDate), UsdcPremium: r.UsdcPremium, UsdtPremium: r.UsdtPremium}
	}
	response.WriteJSON(w, http.StatusOK, response.StableCoinPremiumResponse{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: mapExchanges(exchanges)},
	})
}

type LeaderboardHandler struct {
	service *service.LeaderboardService
}

func NewLeaderboardHandler(svc *service.LeaderboardService) *LeaderboardHandler {
	return &LeaderboardHandler{service: svc}
}

func (h *LeaderboardHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	raw := pipeline.Request(r.Context())
	exchanges := []string{"bitmex"}
	req, ok := raw.(*validator.LeaderboardRequest)
	if !ok || req == nil || len(exchanges) == 0 {
		response.WriteError(w, http.StatusBadRequest, "INVALID_INPUT", "request not available")
		return
	}
	params := req.Params
	dataRows, err := h.service.Get(r.Context(), params)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	rows := make([]response.LeaderboardRow, len(dataRows))
	for i, r := range dataRows {
		rows[i] = response.LeaderboardRow{OpenDate: int(r.OpenDate), Total: r.Total}
	}
	response.WriteJSON(w, http.StatusOK, response.LeaderboardResponse{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: mapExchanges(exchanges)},
	})
}

type WbtcMintBurnHandler struct {
	service *service.WbtcParamsService
}

func NewWbtcMintBurnHandler(svc *service.WbtcParamsService) *WbtcMintBurnHandler {
	return &WbtcMintBurnHandler{service: svc}
}

func (h *WbtcMintBurnHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	raw := pipeline.Request(r.Context())
	exchanges := []string{"bitmex"}
	req, ok := raw.(*validator.WBTCRequest)
	if !ok || req == nil || len(exchanges) == 0 {
		response.WriteError(w, http.StatusBadRequest, "INVALID_INPUT", "request not available")
		return
	}
	params := req.Params
	dataRows, err := h.service.Get(r.Context(), params)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	rows := make([]response.WbtcMintBurnRow, len(dataRows))
	for i, r := range dataRows {
		rows[i] = response.WbtcMintBurnRow{OpenDate: int(r.OpenDate), Mint: r.Mint, Burn: r.Burn}
	}
	response.WriteJSON(w, http.StatusOK, response.WbtcMintBurnResponse{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: mapExchanges(exchanges)},
	})
}
