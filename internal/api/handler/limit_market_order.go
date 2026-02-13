package handler

import (
	"net/http"

	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/internal/data"
	"bitbucket.org/hyblock/go-api/internal/validator"
	"bitbucket.org/hyblock/go-api/pkg/constants"
	"bitbucket.org/hyblock/go-api/pkg/response"
)

// LimitMarketOrderHandler is the shared handler for the 7 limit/market order endpoints.
// Mode selects which field mapping to use: marketOrderCount, marketOrderAverageSize, limitOrderCount, limitOrderAverageSize, buySellTradeCountRatio, limitOrderCountRatio, marketOrderCountRatio.
type LimitMarketOrderHandler struct {
	service *service.LimitMarketOrderService
	mode    string
}

func NewLimitMarketOrderHandler(svc *service.LimitMarketOrderService, mode string) *LimitMarketOrderHandler {
	return &LimitMarketOrderHandler{service: svc, mode: mode}
}

// ServeHTTP implements http.Handler. Serves marketOrderCount, marketOrderAverageSize, limitOrderCount, limitOrderAverageSize, buySellTradeCountRatio, limitOrderCountRatio, marketOrderCountRatio.
//
// @Summary      Get market order count
// @Description  Market order count (buy, sell, total, delta) per period. Same params as buy volume (timeframe, limit, startTime, endTime, sort, marketTypes, advanceFilter, bucket). Same params apply to marketOrderAverageSize, limitOrderCount, limitOrderAverageSize, buySellTradeCountRatio, limitOrderCountRatio, marketOrderCountRatio.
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
// @Param        bucket        query  string  false  "Bucket size range(s): 1-7 or all, comma-separated"  default(all)
// @Success      200  {object}  response.LimitMarketOrderResponse
// @Failure      400  {object}  response.ErrorResponse
// @Failure      500  {object}  response.ErrorResponse
// @Router       /v2/marketOrderCount [get]
func (h *LimitMarketOrderHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	q := r.URL.Query()
	req := validator.BindOrderflowVolumeRequest(q)
	if status, msg := validator.ValidateOrderflowVolumeRequest(req); status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	catalogType := catalogTypeForLimitMarketOrderMode(h.mode)
	params, status, msg := validator.TransformOrderflowVolumeRequest(req, catalogType)
	if status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	dataRows, err := h.service.Get(r.Context(), params)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	exchanges := mapExchanges(params.Exchanges)
	switch h.mode {
	case "marketOrderCount":
		writeLimitMarketOrderResponse(w, params.Exchanges, exchanges, dataRows, lmoMarketOrderCount)
	case "marketOrderAverageSize":
		writeLimitMarketOrderResponse(w, params.Exchanges, exchanges, dataRows, lmoMarketOrderAverageSize)
	case "limitOrderCount":
		writeLimitMarketOrderResponse(w, params.Exchanges, exchanges, dataRows, lmoLimitOrderCount)
	case "limitOrderAverageSize":
		writeLimitMarketOrderResponse(w, params.Exchanges, exchanges, dataRows, lmoLimitOrderAverageSize)
	case "buySellTradeCountRatio":
		writeBuySellTradeCountRatioResponse(w, params.Exchanges, exchanges, dataRows)
	case "limitOrderCountRatio":
		writeLimitOrderCountRatioResponse(w, params.Exchanges, exchanges, dataRows)
	case "marketOrderCountRatio":
		writeMarketOrderCountRatioResponse(w, params.Exchanges, exchanges, dataRows)
	default:
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "unknown mode")
	}
}

// catalogTypeForLimitMarketOrderMode returns the catalog type for the given limit/market order mode.
func catalogTypeForLimitMarketOrderMode(mode string) string {
	switch mode {
	case "marketOrderCount":
		return constants.CatalogTypeMarketOrderCount
	case "marketOrderAverageSize":
		return constants.CatalogTypeMarketOrderAverageSize
	case "limitOrderCount":
		return constants.CatalogTypeLimitOrderCount
	case "limitOrderAverageSize":
		return constants.CatalogTypeLimitOrderAverageSize
	case "buySellTradeCountRatio":
		return constants.CatalogTypeBuySellTradeCountRatio
	case "limitOrderCountRatio":
		return constants.CatalogTypeLimitOrderCountRatio
	case "marketOrderCountRatio":
		return constants.CatalogTypeMarketOrderCountRatio
	default:
		return constants.CatalogTypeLimitMarketOrder
	}
}

func writeLimitMarketOrderResponse(w http.ResponseWriter, _ []string, exchanges []string, dataRows []data.LimitMarketOrderRow, mapRow func(data.LimitMarketOrderRow) response.LimitMarketOrderRow) {
	rows := make([]response.LimitMarketOrderRow, len(dataRows))
	for i, row := range dataRows {
		rows[i] = mapRow(row)
	}
	response.WriteJSON(w, http.StatusOK, response.LimitMarketOrderResponse{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: exchanges},
	})
}

func lmoMarketOrderCount(row data.LimitMarketOrderRow) response.LimitMarketOrderRow {
	buy, sell := row.BuyMarketCount, row.SellMarketCount
	total := buy + sell
	delta := buy - sell
	return response.LimitMarketOrderRow{OpenDate: int(row.OpenDate), Buy: buy, Sell: sell, Total: total, Delta: delta}
}

func lmoMarketOrderAverageSize(row data.LimitMarketOrderRow) response.LimitMarketOrderRow {
	buyAvg := safeDiv(row.BuySizeUSD, row.BuyMarketCount)
	sellAvg := safeDiv(row.SellSizeUSD, row.SellMarketCount)
	totalCount := row.BuyMarketCount + row.SellMarketCount
	totalAvg := safeDiv(row.BuySizeUSD+row.SellSizeUSD, totalCount)
	deltaAvg := safeDiv(row.BuySizeUSD-row.SellSizeUSD, totalCount)
	return response.LimitMarketOrderRow{OpenDate: int(row.OpenDate), Buy: buyAvg, Sell: sellAvg, Total: totalAvg, Delta: deltaAvg}
}

func lmoLimitOrderCount(row data.LimitMarketOrderRow) response.LimitMarketOrderRow {
	buy, sell := row.BuyLimitCount, row.SellLimitCount
	total := buy + sell
	delta := buy - sell
	return response.LimitMarketOrderRow{OpenDate: int(row.OpenDate), Buy: buy, Sell: sell, Total: total, Delta: delta}
}

func lmoLimitOrderAverageSize(row data.LimitMarketOrderRow) response.LimitMarketOrderRow {
	buyAvg := safeDiv(row.BuyLimitSizeUSD, row.BuyLimitCount)
	sellAvg := safeDiv(row.SellLimitSizeUSD, row.SellLimitCount)
	totalCount := row.BuyLimitCount + row.SellLimitCount
	totalAvg := safeDiv(row.BuyLimitSizeUSD+row.SellLimitSizeUSD, totalCount)
	deltaAvg := safeDiv(row.BuyLimitSizeUSD-row.SellLimitSizeUSD, totalCount)
	return response.LimitMarketOrderRow{OpenDate: int(row.OpenDate), Buy: buyAvg, Sell: sellAvg, Total: totalAvg, Delta: deltaAvg}
}

func safeDiv(num, den float64) float64 {
	if den == 0 {
		return 0
	}
	return num / den
}

func writeBuySellTradeCountRatioResponse(w http.ResponseWriter, _ []string, exchanges []string, dataRows []data.LimitMarketOrderRow) {
	marketRatio := ratio(dataRows, func(r data.LimitMarketOrderRow) (float64, float64) { return r.BuyMarketCount, r.SellMarketCount })
	limitRatio := ratio(dataRows, func(r data.LimitMarketOrderRow) (float64, float64) { return r.BuyLimitCount, r.SellLimitCount })
	rows := make([]response.BuySellTradeCountRatioRow, len(dataRows))
	for i := range dataRows {
		rows[i] = response.BuySellTradeCountRatioRow{
			OpenDate:               int(dataRows[i].OpenDate),
			BuySellTradeCountRatio: (marketRatio[i] + limitRatio[i]) / 2,
		}
	}
	response.WriteJSON(w, http.StatusOK, response.BuySellTradeCountRatioResponse{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: exchanges},
	})
}

func writeLimitOrderCountRatioResponse(w http.ResponseWriter, _ []string, exchanges []string, dataRows []data.LimitMarketOrderRow) {
	ratios := ratio(dataRows, func(r data.LimitMarketOrderRow) (float64, float64) { return r.BuyLimitCount, r.SellLimitCount })
	rows := make([]response.LimitOrderCountRatioRow, len(dataRows))
	for i := range dataRows {
		rows[i] = response.LimitOrderCountRatioRow{OpenDate: int(dataRows[i].OpenDate), LimitOrderCountRatio: ratios[i]}
	}
	response.WriteJSON(w, http.StatusOK, response.LimitOrderCountRatioResponse{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: exchanges},
	})
}

func writeMarketOrderCountRatioResponse(w http.ResponseWriter, _ []string, exchanges []string, dataRows []data.LimitMarketOrderRow) {
	ratios := ratio(dataRows, func(r data.LimitMarketOrderRow) (float64, float64) { return r.BuyMarketCount, r.SellMarketCount })
	rows := make([]response.MarketOrderCountRatioRow, len(dataRows))
	for i := range dataRows {
		rows[i] = response.MarketOrderCountRatioRow{OpenDate: int(dataRows[i].OpenDate), MarketOrderCountRatio: ratios[i]}
	}
	response.WriteJSON(w, http.StatusOK, response.MarketOrderCountRatioResponse{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: exchanges},
	})
}

func ratio(dataRows []data.LimitMarketOrderRow, getBuySell func(data.LimitMarketOrderRow) (float64, float64)) []float64 {
	out := make([]float64, len(dataRows))
	for i, r := range dataRows {
		buy, sell := getBuySell(r)
		sum := buy + sell
		if sum == 0 {
			out[i] = 0
		} else {
			out[i] = (buy - sell) / sum
		}
	}
	return out
}
