package handler

import (
	"net/http"

	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/internal/validator"
	"bitbucket.org/hyblock/go-api/pkg/constants"
	"bitbucket.org/hyblock/go-api/pkg/response"
)

// TransferOfContractsHandler handles GET /v2/transferOfContracts.
type TransferOfContractsHandler struct {
	service *service.TOCService
}

func NewTransferOfContractsHandler(svc *service.TOCService) *TransferOfContractsHandler {
	return &TransferOfContractsHandler{service: svc}
}

// ServeHTTP implements http.Handler.
//
// @Summary      Get transfer of contracts
// @Description  Transfer of contracts. Same params as buy volume except no bucket (timeframe, limit, startTime, endTime, sort, marketTypes, advanceFilter).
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
// @Param        marketTypes   query  string  false  "Market types (all, perp_stable, perp_coin)"  default(all)
// @Param        advanceFilter query  string  false  "Advanced filter (none, normalize)"  default(none)
// @Success      200  {object}  response.TransferOfContractsResponse
// @Failure      400  {object}  response.ErrorResponse
// @Failure      500  {object}  response.ErrorResponse
// @Router       /v2/transferOfContracts [get]
func (h *TransferOfContractsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	q := r.URL.Query()
	req := validator.BindOrderflowNoBucketRequest(q)
	if status, msg := validator.ValidateOrderflowNoBucketRequest(req); status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	params, status, msg := validator.TransformOrderflowNoBucketRequest(req, constants.CatalogTypeTOC)
	if status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	data, err := h.service.Get(r.Context(), params)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	rows := make([]response.TransferOfContractsRow, len(data))
	for i, row := range data {
		rows[i] = response.TransferOfContractsRow{OpenDate: int(row.OpenDate), TransferOfContracts: row.TransferOfContracts}
	}
	response.WriteJSON(w, http.StatusOK, response.TransferOfContractsResponse{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: mapExchanges(params.Exchanges)},
	})
}
