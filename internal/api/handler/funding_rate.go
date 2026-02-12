package handler

import (
	"net/http"

	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/internal/validator"
	"bitbucket.org/hyblock/go-api/pkg/constants"
	"bitbucket.org/hyblock/go-api/pkg/response"
)

// FundingRateHandler handles GET /v2/fundingRate (simple args + multi-exchange aggregation).
type FundingRateHandler struct {
	service *service.FundingRateService
}

// NewFundingRateHandler creates the handler with DI.
func NewFundingRateHandler(svc *service.FundingRateService) *FundingRateHandler {
	return &FundingRateHandler{service: svc}
}

// ServeHTTP implements http.Handler.
//
// @Summary      Get funding rate
// @Description  Returns funding rate data for the given coin and exchange(s).
//
// Example:
//
//	curl -X GET "http://localhost:8080/v2/fundingRate?coin=BTC&exchange=binance&limit=10" \
//	  -H "Authorization: Bearer YOUR_ACCESS_TOKEN" \
//	  -H "X-API-Key: YOUR_API_KEY"
//
// @Tags         funding-rate
// @Accept       json
// @Produce      json
// @Param        coin             query     string  true   "Coin symbol (e.g. BTC)"
// @Param        exchange         query     string  true   "Exchange (e.g. binance)"
// @Param        timeframe        query     string  false  "Timeframe: 1m, 5m, 15m, 1h, 4h, 1d"  default(1m)
// @Param        limit            query     string  false  "Limit: 5, 10, 20, 50, 100, 500, 1000"  default(50)
// @Param        startTime        query     string  false  "Start time (unix timestamp)"
// @Param        endTime          query     string  false  "End time (unix timestamp)"
// @Param        sort             query     string  false  "Sort: asc or desc"  default(asc)
// @Param        aggregationType  query     string  false  "Aggregation: sum or average"  default(sum)
// @Param        marketTypes      query     string  false  "Market types: all, perp_stable, perp_coin"  default(all)
// @Param        advanceFilter    query     string  false  "Advance filter: none or normalize"  default(none)
// @Success      200  {object}  response.FundingRateResponse
// @Failure      400  {object}  response.ErrorResponse
// @Failure      500  {object}  response.ErrorResponse
// @Router       /v2/fundingRate [get]
func (h *FundingRateHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}

	q := r.URL.Query()
	params, status, msg := validator.ValidateFundingRateQuery(
		q.Get("coin"),
		q.Get("exchange"),
		q.Get("timeframe"),
		q.Get("limit"),
		q.Get("startTime"),
		q.Get("endTime"),
		q.Get("sort"),
		q.Get("aggregationType"),
		q.Get("marketTypes"),
		q.Get("advanceFilter"),
	)
	if status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}

	data, err := h.service.Get(r.Context(), params)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}

	// Build response (same shape as Python)
	rows := make([]response.FundingRateRow, len(data))
	for i, row := range data {
		rows[i] = response.FundingRateRow{
			OpenDate:              int(row.OpenDate),
			FundingRate:           row.FundingRate,
			IndicativeFundingRate: row.IndicativeFundingRate,
		}
	}
	exchanges := make([]string, len(params.Exchanges))
	for i, ex := range params.Exchanges {
		if d, ok := constants.ExchangeMapping[ex]; ok {
			exchanges[i] = d
		} else {
			exchanges[i] = ex
		}
	}
	resp := response.FundingRateResponse{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: exchanges},
	}
	response.WriteJSON(w, http.StatusOK, resp)
}
