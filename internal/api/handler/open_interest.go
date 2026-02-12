package handler

import (
	"net/http"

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

func (h *OpenInterestHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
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
	rows := make([]response.OpenInterestRowResp, len(dataRows))
	for i, row := range dataRows {
		rows[i] = response.OpenInterestRowResp{OpenDate: int(row.OpenDate), Open: row.Open, Low: row.Low, High: row.High, Close: row.Close}
	}
	response.WriteJSON(w, http.StatusOK, response.OpenInterestResponse{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: mapExchanges(params.Exchanges)},
	})
}

// OpenInterestDeltaHandler handles GET /v2/openInterestDelta.
type OpenInterestDeltaHandler struct {
	service *service.OpenInterestService
}

func NewOpenInterestDeltaHandler(svc *service.OpenInterestService) *OpenInterestDeltaHandler {
	return &OpenInterestDeltaHandler{service: svc}
}

func (h *OpenInterestDeltaHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	q := r.URL.Query()
	res, status, msg := validator.ValidateVolumeDeltaQuery(
		q.Get("coin"),
		q.Get("exchange"),
		q.Get("timeframe"),
		q.Get("limit"),
		q.Get("startTime"),
		q.Get("endTime"),
		q.Get("sort"),
		q.Get("marketTypes"),
		q.Get("advanceFilter"),
		q.Get("bucket"),
	)
	if status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	dataRows, err := h.service.GetOpenInterestDelta(r.Context(), res.Params, res.AdvanceFilter, res.OriginalOpenTime)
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
		}{Exchanges: mapExchanges(res.Params.Exchanges)},
	})
}

// AnchoredOIDeltaHandler handles GET /v2/anchoredOIDelta.
type AnchoredOIDeltaHandler struct {
	service *service.OpenInterestService
}

func NewAnchoredOIDeltaHandler(svc *service.OpenInterestService) *AnchoredOIDeltaHandler {
	return &AnchoredOIDeltaHandler{service: svc}
}

func (h *AnchoredOIDeltaHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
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
	dataRows, err := h.service.GetAnchoredOIDelta(r.Context(), res.Params, res.Anchor, res.OriginalOpenTime)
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
		}{Exchanges: mapExchanges(res.Params.Exchanges)},
	})
}
