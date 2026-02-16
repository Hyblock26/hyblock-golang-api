package handler

import (
	"fmt"
	"net/http"

	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/internal/data"
	"bitbucket.org/hyblock/go-api/internal/validator"
	"bitbucket.org/hyblock/go-api/pkg/constants"
	"bitbucket.org/hyblock/go-api/pkg/response"
)

// TopTraderAccountsHandler handles GET /v2/topTraderAccounts (single exchange).
type TopTraderAccountsHandler struct {
	service *service.TopTraderService
}

func NewTopTraderAccountsHandler(svc *service.TopTraderService) *TopTraderAccountsHandler {
	return &TopTraderAccountsHandler{service: svc}
}

func (h *TopTraderAccountsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	q := r.URL.Query()
	req := validator.BindTopTraderRequest(q)
	if status, msg := validator.ValidateTopTraderRequest(req); status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	params, status, msg := validator.TransformTopTraderRequest(req)
	if status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	fmt.Println("params", params)
	dataRows, err := h.service.Get(r.Context(), params, constants.CollectionTopTradersAcc)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	writeTopTraderAccountsResponse(w, params.Exchanges, dataRows)
}

// TopTraderPositionsHandler handles GET /v2/topTraderPositions (single exchange).
type TopTraderPositionsHandler struct {
	service *service.TopTraderService
}

func NewTopTraderPositionsHandler(svc *service.TopTraderService) *TopTraderPositionsHandler {
	return &TopTraderPositionsHandler{service: svc}
}

func (h *TopTraderPositionsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	q := r.URL.Query()
	req := validator.BindTopTraderRequest(q)
	if status, msg := validator.ValidateTopTraderRequest(req); status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	params, status, msg := validator.TransformTopTraderRequest(req)
	if status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	dataRows, err := h.service.Get(r.Context(), params, constants.CollectionTopTradersPos)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	writeTopTraderPositionsResponse(w, params.Exchanges, dataRows)
}

func writeTopTraderAccountsResponse(w http.ResponseWriter, exchanges []string, data []data.TopTraderRow) {
	rows := make([]response.TopTraderRowLS, len(data))
	for i, r := range data {
		rows[i] = response.TopTraderRowLS{OpenDate: int(r.OpenDate), LongPct: r.LongPct, ShortPct: r.ShortPct}
		rows[i].LsRatio = &data[i].LsRatio
	}
	response.WriteJSON(w, http.StatusOK, response.TopTraderAccountsResponse{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: mapExchanges(exchanges)},
	})
}

func writeTopTraderPositionsResponse(w http.ResponseWriter, exchanges []string, data []data.TopTraderRow) {
	rows := make([]response.TopTraderRowLS, len(data))
	for i, r := range data {
		rows[i] = response.TopTraderRowLS{OpenDate: int(r.OpenDate), LongPct: r.LongPct, ShortPct: r.ShortPct}
		rows[i].LsRatio = &data[i].LsRatio
	}
	response.WriteJSON(w, http.StatusOK, response.TopTraderPositionsResponse{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: mapExchanges(exchanges)},
	})
}

// AnchoredTopTraderAccountsHandler handles GET /v2/anchoredTopTraderAccounts (simplified: same as non-anchored for now).
type AnchoredTopTraderAccountsHandler struct {
	service *service.TopTraderService
}

func NewAnchoredTopTraderAccountsHandler(svc *service.TopTraderService) *AnchoredTopTraderAccountsHandler {
	return &AnchoredTopTraderAccountsHandler{service: svc}
}

func (h *AnchoredTopTraderAccountsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	q := r.URL.Query()
	req := validator.BindTopTraderRequest(q)
	if status, msg := validator.ValidateTopTraderRequest(req); status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	params, status, msg := validator.TransformTopTraderRequest(req)
	if status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	dataRows, err := h.service.Get(r.Context(), params, constants.CollectionTopTradersAcc)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	rows := make([]response.AnchoredTopTraderRowLS, len(dataRows))
	for i, r := range dataRows {
		rows[i] = response.AnchoredTopTraderRowLS{OpenDate: int(r.OpenDate), CumulativeLongPct: r.LongPct, CumulativeShortPct: r.ShortPct}
	}
	response.WriteJSON(w, http.StatusOK, response.AnchoredTopTraderPositionsResponse{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: mapExchanges(params.Exchanges)},
	})
}

// AnchoredTopTraderPositionsHandler handles GET /v2/anchoredTopTraderPositions (simplified: same as non-anchored for now).
type AnchoredTopTraderPositionsHandler struct {
	service *service.TopTraderService
}

func NewAnchoredTopTraderPositionsHandler(svc *service.TopTraderService) *AnchoredTopTraderPositionsHandler {
	return &AnchoredTopTraderPositionsHandler{service: svc}
}

func (h *AnchoredTopTraderPositionsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	q := r.URL.Query()
	req := validator.BindTopTraderRequest(q)
	if status, msg := validator.ValidateTopTraderRequest(req); status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	params, status, msg := validator.TransformTopTraderRequest(req)
	if status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	dataRows, err := h.service.Get(r.Context(), params, constants.CollectionTopTradersPos)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	rows := make([]response.AnchoredTopTraderRowLS, len(dataRows))
	for i, r := range dataRows {
		rows[i] = response.AnchoredTopTraderRowLS{OpenDate: int(r.OpenDate), CumulativeLongPct: r.LongPct, CumulativeShortPct: r.ShortPct}
	}
	response.WriteJSON(w, http.StatusOK, response.AnchoredTopTraderAccountsResponse{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: mapExchanges(params.Exchanges)},
	})
}

// GlobalAccountsHandler handles GET /v2/globalAccounts (single exchange).
type GlobalAccountsHandler struct {
	service *service.GlobalAccountsService
}

func NewGlobalAccountsHandler(svc *service.GlobalAccountsService) *GlobalAccountsHandler {
	return &GlobalAccountsHandler{service: svc}
}

func (h *GlobalAccountsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	q := r.URL.Query()
	req := validator.BindGlobalAccountRequest(q)
	if status, msg := validator.ValidateGlobalAccountRequest(req); status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	params, status, msg := validator.TransformGlobalAccountRequest(req)
	if status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	dataRows, err := h.service.Get(r.Context(), params)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	rows := make([]response.GlobalAccountsRowLS, len(dataRows))
	for i, r := range dataRows {
		rows[i] = response.GlobalAccountsRowLS{OpenDate: int(r.OpenDate), LongPct: r.LongPct, ShortPct: r.ShortPct}
		rows[i].LsRatio = &dataRows[i].LsRatio
	}
	response.WriteJSON(w, http.StatusOK, response.GlobalAccountsResponseLS{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: mapExchanges(params.Exchanges)},
	})
}

// AnchoredGlobalAccountsHandler handles GET /v2/anchoredGlobalAccounts (simplified: same shape as non-anchored).
type AnchoredGlobalAccountsHandler struct {
	service *service.GlobalAccountsService
}

func NewAnchoredGlobalAccountsHandler(svc *service.GlobalAccountsService) *AnchoredGlobalAccountsHandler {
	return &AnchoredGlobalAccountsHandler{service: svc}
}

func (h *AnchoredGlobalAccountsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	q := r.URL.Query()
	req := validator.BindAnchoredGlobalAccountRequest(q)
	if status, msg := validator.ValidateAnchoredGlobalAccountRequest(req); status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	params, status, msg := validator.TransformAnchoredGlobalAccountRequest(req)
	if status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	dataRows, err := h.service.Get(r.Context(), params)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	rows := make([]response.AnchoredGlobalAccountsRowLS, len(dataRows))
	for i, r := range dataRows {
		rows[i] = response.AnchoredGlobalAccountsRowLS{OpenDate: int(r.OpenDate), CumulativeLongPct: r.LongPct, CumulativeShortPct: r.ShortPct}
	}
	response.WriteJSON(w, http.StatusOK, response.AnchoredGlobalAccountsResponseLS{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: mapExchanges(params.Exchanges)},
	})
}

// NetLongShortHandler handles GET /v2/netLongShort (multi exchange).
type NetLongShortHandler struct {
	service *service.NetLongShortService
}

func NewNetLongShortHandler(svc *service.NetLongShortService) *NetLongShortHandler {
	return &NetLongShortHandler{service: svc}
}

func (h *NetLongShortHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	q := r.URL.Query()
	req := validator.BindNetLongShortRequest(q)
	if status, msg := validator.ValidateNetLongShortRequest(req); status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	params, status, msg := validator.TransformNetLongShortRequest(req)
	if status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	dataRows, err := h.service.Get(r.Context(), params)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	rows := make([]response.NetLongShortRowLS, len(dataRows))
	for i, r := range dataRows {
		rows[i] = response.NetLongShortRowLS{OpenDate: int(r.OpenDate), NetLongs: r.NetLongs, NetShorts: r.NetShorts}
	}
	response.WriteJSON(w, http.StatusOK, response.NetLongShortResponseLS{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: mapExchanges(params.Exchanges)},
	})
}

// NetLongShortDeltaHandler handles GET /v2/netLongShortDelta (multi exchange).
type NetLongShortDeltaHandler struct {
	service *service.NetLongShortService
}

func NewNetLongShortDeltaHandler(svc *service.NetLongShortService) *NetLongShortDeltaHandler {
	return &NetLongShortDeltaHandler{service: svc}
}

func (h *NetLongShortDeltaHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	q := r.URL.Query()
	req := validator.BindNetLongShortRequest(q)
	if status, msg := validator.ValidateNetLongShortRequest(req); status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	params, status, msg := validator.TransformNetLongShortRequest(req)
	if status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	dataRows, err := h.service.Get(r.Context(), params)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	rows := make([]response.NetLongShortDeltaRowLS, len(dataRows))
	for i, r := range dataRows {
		rows[i] = response.NetLongShortDeltaRowLS{OpenDate: int(r.OpenDate), NetLongShortDelta: r.NetLongs - r.NetShorts}
	}
	response.WriteJSON(w, http.StatusOK, response.NetLongShortDeltaResponseLS{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: mapExchanges(params.Exchanges)},
	})
}

// AnchoredCLSDHandler handles GET /v2/anchoredCLSD (simplified: same as netLongShortDelta for now).
type AnchoredCLSDHandler struct {
	service *service.NetLongShortService
}

func NewAnchoredCLSDHandler(svc *service.NetLongShortService) *AnchoredCLSDHandler {
	return &AnchoredCLSDHandler{service: svc}
}

func (h *AnchoredCLSDHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	q := r.URL.Query()
	req := validator.BindAnchoredNetLongShortRequest(q)
	if status, msg := validator.ValidateAnchoredNetLongShortRequest(req); status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	params, status, msg := validator.TransformAnchoredNetLongShortRequest(req)
	if status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	dataRows, err := h.service.Get(r.Context(), params)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	rows := make([]response.AnchoredCLSDRowLS, len(dataRows))
	for i, r := range dataRows {
		rows[i] = response.AnchoredCLSDRowLS{OpenDate: int(r.OpenDate), CumulativeLongShortDelta: r.NetLongs - r.NetShorts}
	}
	response.WriteJSON(w, http.StatusOK, response.AnchoredCLSDResponseLS{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: mapExchanges(params.Exchanges)},
	})
}

// AnchoredCLSHandler handles GET /v2/anchoredCLS (simplified: same as netLongShort for now).
type AnchoredCLSHandler struct {
	service *service.NetLongShortService
}

func NewAnchoredCLSHandler(svc *service.NetLongShortService) *AnchoredCLSHandler {
	return &AnchoredCLSHandler{service: svc}
}

func (h *AnchoredCLSHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	q := r.URL.Query()
	req := validator.BindAnchoredNetLongShortRequest(q)
	if status, msg := validator.ValidateAnchoredNetLongShortRequest(req); status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	params, status, msg := validator.TransformAnchoredNetLongShortRequest(req)
	if status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	dataRows, err := h.service.Get(r.Context(), params)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	rows := make([]response.AnchoredCLSRowLS, len(dataRows))
	for i, r := range dataRows {
		rows[i] = response.AnchoredCLSRowLS{OpenDate: int(r.OpenDate), CumulativeNetLongs: r.NetLongs, CumulativeNetShorts: r.NetShorts}
	}
	response.WriteJSON(w, http.StatusOK, response.AnchoredCLSResponseLS{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: mapExchanges(params.Exchanges)},
	})
}

// WhaleRetailDeltaHandler handles GET /v2/whaleRetailDelta (single exchange).
type WhaleRetailDeltaHandler struct {
	service *service.WhaleRetailService
}

func NewWhaleRetailDeltaHandler(svc *service.WhaleRetailService) *WhaleRetailDeltaHandler {
	return &WhaleRetailDeltaHandler{service: svc}
}

func (h *WhaleRetailDeltaHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	q := r.URL.Query()
	req := validator.BindWhaleRetailRequest(q)
	if status, msg := validator.ValidateWhaleRetailRequest(req); status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	params, status, msg := validator.TransformWhaleRetailRequest(req)
	if status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	dataRows, err := h.service.Get(r.Context(), params)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	rows := make([]response.WhaleRetailDeltaRowLS, len(dataRows))
	for i, r := range dataRows {
		rows[i] = response.WhaleRetailDeltaRowLS{OpenDate: int(r.OpenDate), WhaleRetailDelta: r.RWValue}
	}
	response.WriteJSON(w, http.StatusOK, response.WhaleRetailDeltaResponseLS{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: mapExchanges(params.Exchanges)},
	})
}

// AnchoredWhaleRetailDeltaHandler handles GET /v2/anchoredWhaleRetailDelta (simplified: same shape).
type AnchoredWhaleRetailDeltaHandler struct {
	service *service.WhaleRetailService
}

func NewAnchoredWhaleRetailDeltaHandler(svc *service.WhaleRetailService) *AnchoredWhaleRetailDeltaHandler {
	return &AnchoredWhaleRetailDeltaHandler{service: svc}
}

func (h *AnchoredWhaleRetailDeltaHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	q := r.URL.Query()
	req := validator.BindAnchoredWhaleRetailRequest(q)
	if status, msg := validator.ValidateAnchoredWhaleRetailRequest(req); status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	params, status, msg := validator.TransformAnchoredWhaleRetailRequest(req)
	if status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	dataRows, err := h.service.Get(r.Context(), params)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	rows := make([]response.AnchoredWhaleRetailDeltaRowLS, len(dataRows))
	for i, r := range dataRows {
		rows[i] = response.AnchoredWhaleRetailDeltaRowLS{OpenDate: int(r.OpenDate), CumulativeWhaleRetailDelta: r.RWValue}
	}
	response.WriteJSON(w, http.StatusOK, response.AnchoredWhaleRetailDeltaResponseLS{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: mapExchanges(params.Exchanges)},
	})
}

// TrueRetailLongShortHandler handles GET /v2/trueRetailLongShort (single exchange).
type TrueRetailLongShortHandler struct {
	service *service.TrueRetailService
}

func NewTrueRetailLongShortHandler(svc *service.TrueRetailService) *TrueRetailLongShortHandler {
	return &TrueRetailLongShortHandler{service: svc}
}

func (h *TrueRetailLongShortHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	q := r.URL.Query()
	req := validator.BindTrueRetailRequest(q)
	if status, msg := validator.ValidateTrueRetailRequest(req); status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	params, status, msg := validator.TransformTrueRetailRequest(req)
	if status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	dataRows, err := h.service.Get(r.Context(), params)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	rows := make([]response.TrueRetailLongShortRowLS, len(dataRows))
	for i, r := range dataRows {
		rows[i] = response.TrueRetailLongShortRowLS{OpenDate: int(r.OpenDate), LongPct: r.LongPct, ShortPct: r.ShortPct}
	}
	response.WriteJSON(w, http.StatusOK, response.TrueRetailLongShortResponseLS{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: mapExchanges(params.Exchanges)},
	})
}

// WhalePositionDominanceHandler handles GET /v2/whalePositionDominance (topTraderPositions longPct - topTraderAccounts longPct).
type WhalePositionDominanceHandler struct {
	topTraderSvc *service.TopTraderService
	catalogType  string
}

func NewWhalePositionDominanceHandler(svc *service.TopTraderService, catalogType string) *WhalePositionDominanceHandler {
	return &WhalePositionDominanceHandler{topTraderSvc: svc, catalogType: catalogType}
}

func (h *WhalePositionDominanceHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	q := r.URL.Query()
	req := validator.BindTopTraderNoneNormalizeRequest(q)
	if status, msg := validator.ValidateTopTraderNoneNormalizeRequest(req); status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	params, status, msg := validator.TransformTopTraderNoneNormalizeRequestWithCatalog(req, h.catalogType)
	if status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	posRows, err := h.topTraderSvc.Get(r.Context(), params, constants.CollectionTopTradersPos)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	accRows, err := h.topTraderSvc.Get(r.Context(), params, constants.CollectionTopTradersAcc)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	rows := mergeLongPctDiff(posRows, accRows, func(pos, acc data.TopTraderRow) float64 { return pos.LongPct - acc.LongPct })
	response.WriteJSON(w, http.StatusOK, response.WhalePositionDominanceResponseLS{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: mapExchanges(params.Exchanges)},
	})
}

// TraderSentimentGapHandler handles GET /v2/traderSentimentGap (topTraderAccounts longPct - trueRetail longPct).
type TraderSentimentGapHandler struct {
	topTraderSvc  *service.TopTraderService
	trueRetailSvc *service.TrueRetailService
	catalogType   string
}

func NewTraderSentimentGapHandler(topSvc *service.TopTraderService, trueSvc *service.TrueRetailService, catalogType string) *TraderSentimentGapHandler {
	return &TraderSentimentGapHandler{topTraderSvc: topSvc, trueRetailSvc: trueSvc, catalogType: catalogType}
}

func (h *TraderSentimentGapHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	q := r.URL.Query()
	req := validator.BindTopTraderNoneNormalizeRequest(q)
	if status, msg := validator.ValidateTopTraderNoneNormalizeRequest(req); status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	params, status, msg := validator.TransformTopTraderNoneNormalizeRequestWithCatalog(req, h.catalogType)
	if status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	topRows, err := h.topTraderSvc.Get(r.Context(), params, constants.CollectionTopTradersAcc)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	trueRows, err := h.trueRetailSvc.Get(r.Context(), params)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	rows := mergeTopTraderTrueRetailDiff(topRows, trueRows)
	response.WriteJSON(w, http.StatusOK, response.TraderSentimentGapResponseLS{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: mapExchanges(params.Exchanges)},
	})
}

func mergeLongPctDiff(pos, acc []data.TopTraderRow, diffFn func(pos, acc data.TopTraderRow) float64) []response.WhalePositionDominanceRowLS {
	accByDate := make(map[int64]data.TopTraderRow)
	for _, r := range acc {
		accByDate[r.OpenDate] = r
	}
	var rows []response.WhalePositionDominanceRowLS
	for _, p := range pos {
		a, ok := accByDate[p.OpenDate]
		if !ok {
			continue
		}
		rows = append(rows, response.WhalePositionDominanceRowLS{OpenDate: int(p.OpenDate), WhalePositionDominance: diffFn(p, a)})
	}
	return rows
}

func mergeTopTraderTrueRetailDiff(top []data.TopTraderRow, trueRetail []data.TrueRetailRow) []response.TraderSentimentGapRowLS {
	trueByDate := make(map[int64]data.TrueRetailRow)
	for _, r := range trueRetail {
		trueByDate[r.OpenDate] = r
	}
	var rows []response.TraderSentimentGapRowLS
	for _, t := range top {
		tr, ok := trueByDate[t.OpenDate]
		if !ok {
			continue
		}
		rows = append(rows, response.TraderSentimentGapRowLS{OpenDate: int(t.OpenDate), TraderSentimentGap: t.LongPct - tr.LongPct})
	}
	return rows
}
