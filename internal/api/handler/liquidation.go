package handler

import (
	"net/http"

	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/internal/data"
	"bitbucket.org/hyblock/go-api/internal/validator"
	"bitbucket.org/hyblock/go-api/pkg/response"
)

// LiquidationHandler handles GET /v2/liquidation.
type LiquidationHandler struct {
	service *service.LiquidationService
}

func NewLiquidationHandler(svc *service.LiquidationService) *LiquidationHandler {
	return &LiquidationHandler{service: svc}
}

func (h *LiquidationHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	q := r.URL.Query()
	params, status, msg := validator.ValidateNetLongShortQuery(q.Get("coin"), q.Get("exchange"), q.Get("limit"), q.Get("timestamp"))
	if status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	dataRows, err := h.service.Get(r.Context(), params)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	rows := make([]response.LiquidationRowResp, len(dataRows))
	for i, row := range dataRows {
		rows[i] = response.LiquidationRowResp{OpenDate: int(row.OpenDate), LongLiquidation: row.LongLiquidation, ShortLiquidation: row.ShortLiquidation}
	}
	response.WriteJSON(w, http.StatusOK, response.LiquidationResponse{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: mapExchanges(params.Exchanges)},
	})
}

// LiqLevelsCountHandler handles GET /v2/liqLevelsCount.
type LiqLevelsCountHandler struct {
	service *service.LiqLevelsService
}

func NewLiqLevelsCountHandler(svc *service.LiqLevelsService) *LiqLevelsCountHandler {
	return &LiqLevelsCountHandler{service: svc}
}

func (h *LiqLevelsCountHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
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
	metaType := q.Get("metaType")
	dataRows, err := h.service.Get(r.Context(), params, metaType)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	writeLiqLevelsResponse(w, params.Exchanges, dataRows)
}

// LiqLevelsSizeHandler handles GET /v2/liqLevelsSize.
type LiqLevelsSizeHandler struct {
	service *service.LiqLevelsService
}

func NewLiqLevelsSizeHandler(svc *service.LiqLevelsService) *LiqLevelsSizeHandler {
	return &LiqLevelsSizeHandler{service: svc}
}

func (h *LiqLevelsSizeHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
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
	metaType := q.Get("metaType")
	dataRows, err := h.service.Get(r.Context(), params, metaType)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	writeLiqLevelsResponse(w, params.Exchanges, dataRows)
}

func writeLiqLevelsResponse(w http.ResponseWriter, exchanges []string, dataRows []data.LiqLevelDeltaRow) {
	rows := make([]response.LiqLevelsRowResp, len(dataRows))
	for i, r := range dataRows {
		rows[i] = response.LiqLevelsRowResp{OpenDate: int(r.OpenDate), TotalSize: r.TotalSize, TotalCount: r.TotalCount, SizeDelta: r.SizeDelta, CountDelta: r.CountDelta}
	}
	response.WriteJSON(w, http.StatusOK, response.LiqLevelsResponse{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: mapExchanges(exchanges)},
	})
}

// AnchoredLiqLevelsCountHandler handles GET /v2/anchoredLiqLevelsCount.
type AnchoredLiqLevelsCountHandler struct {
	service *service.LiqLevelsService
}

func NewAnchoredLiqLevelsCountHandler(svc *service.LiqLevelsService) *AnchoredLiqLevelsCountHandler {
	return &AnchoredLiqLevelsCountHandler{service: svc}
}

func (h *AnchoredLiqLevelsCountHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	q := r.URL.Query()
	res, status, msg := validator.ValidateAnchoredCVDQuery(
		q.Get("coin"), q.Get("exchange"), q.Get("timeframe"), q.Get("limit"),
		q.Get("startTime"), q.Get("endTime"), q.Get("sort"), q.Get("marketTypes"),
		q.Get("bucket"), q.Get("anchor"),
	)
	if status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	metaType := q.Get("metaType")
	dataRows, err := h.service.GetAnchoredLiqLevels(r.Context(), res.Params, metaType, res.Anchor, res.OriginalOpenTime)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	writeLiqLevelsResponse(w, res.Params.Exchanges, dataRows)
}

// AnchoredLiqLevelsSizeHandler handles GET /v2/anchoredLiqLevelsSize.
type AnchoredLiqLevelsSizeHandler struct {
	service *service.LiqLevelsService
}

func NewAnchoredLiqLevelsSizeHandler(svc *service.LiqLevelsService) *AnchoredLiqLevelsSizeHandler {
	return &AnchoredLiqLevelsSizeHandler{service: svc}
}

func (h *AnchoredLiqLevelsSizeHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	q := r.URL.Query()
	res, status, msg := validator.ValidateAnchoredCVDQuery(
		q.Get("coin"), q.Get("exchange"), q.Get("timeframe"), q.Get("limit"),
		q.Get("startTime"), q.Get("endTime"), q.Get("sort"), q.Get("marketTypes"),
		q.Get("bucket"), q.Get("anchor"),
	)
	if status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	metaType := q.Get("metaType")
	dataRows, err := h.service.GetAnchoredLiqLevels(r.Context(), res.Params, metaType, res.Anchor, res.OriginalOpenTime)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	writeLiqLevelsResponse(w, res.Params.Exchanges, dataRows)
}
