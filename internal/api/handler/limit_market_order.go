package handler

import (
	"net/http"

	"bitbucket.org/hyblock/go-api/internal/api/pipeline"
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
// @Summary      Market Order Count
// @Description  Number of market orders (taker orders) per period, broken down by buy and sell. Useful for gauging aggressive order flow. The same parameters apply to marketOrderAverageSize, limitOrderCount, limitOrderAverageSize, buySellTradeCountRatio, limitOrderCountRatio, and marketOrderCountRatio.
// @Tags         orderflow
// @Accept       json
// @Produce      json
// @Param        coin          query  string  true   "Valid coin. Use /catalog to view supported coins and exchanges."
// @Param        exchange      query  string  false  "Valid exchange; single or comma-separated. Omit for all supported. Use /catalog for list."
// @Param        timeframe     query  string  false  "Timeframe: 1m, 5m, 15m, 1h, 4h, 1d"  default(1m)
// @Param        limit         query  string  false  "Limit size. Values: 5, 10, 20, 50, 100, 500, 1000"  default(50)
// @Param        startTime     query  string  false  "Start time (unix timestamp). Default: derived from endTime and limit."
// @Param        endTime       query  string  false  "End time (unix timestamp). Default: current time."
// @Param        sort          query  string  false  "asc = ascending (oldest first), desc = descending (newest first)"  default(asc)
// @Param        marketTypes   query  string  false  "Market types: all, spot, perpetuals"  default(all)
// @Param        advanceFilter query  string  false  "none = raw values; normalize = scale series to 0–100 range"  default(none)
// @Param        bucket        query  string  false  "Bucket size(s): 1-7 or all, comma-separated. 1=0To100, 2=100To1k, 3=1kTo10k, 4=10kTo100k, 5=100kTo1M, 6=1MTo10M, 7=10MPlus"  default(all)
// @Success      200  {object}  response.LimitMarketOrderResponse
// @Failure      400  {object}  response.ErrorResponse
// @Failure      422  {object}  response.ErrorResponse
// @Failure      500  {object}  response.ErrorResponse
// @Router       /v2/marketOrderCount [get]
func (h *LimitMarketOrderHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	raw := pipeline.Request(r.Context())
	req, ok := raw.(*validator.OrderflowVolumeRequest)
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
	buy := data.Float64Val(row.BuyMarketCount)
	sell := data.Float64Val(row.SellMarketCount)
	total := buy + sell
	delta := buy - sell
	return response.LimitMarketOrderRow{OpenDate: int(row.OpenDate), Buy: &buy, Sell: &sell, Total: &total, Delta: &delta}
}

func lmoMarketOrderAverageSize(row data.LimitMarketOrderRow) response.LimitMarketOrderRow {
	bs, bm, ss, sm := data.Float64Val(row.BuySizeUSD), data.Float64Val(row.BuyMarketCount), data.Float64Val(row.SellSizeUSD), data.Float64Val(row.SellMarketCount)
	buyAvg := safeDiv(bs, bm)
	sellAvg := safeDiv(ss, sm)
	totalCount := bm + sm
	totalAvg := safeDiv(bs+ss, totalCount)
	deltaAvg := safeDiv(bs-ss, totalCount)
	return response.LimitMarketOrderRow{OpenDate: int(row.OpenDate), Buy: &buyAvg, Sell: &sellAvg, Total: &totalAvg, Delta: &deltaAvg}
}

func lmoLimitOrderCount(row data.LimitMarketOrderRow) response.LimitMarketOrderRow {
	buy := data.Float64Val(row.BuyLimitCount)
	sell := data.Float64Val(row.SellLimitCount)
	total := buy + sell
	delta := buy - sell
	return response.LimitMarketOrderRow{OpenDate: int(row.OpenDate), Buy: &buy, Sell: &sell, Total: &total, Delta: &delta}
}

func lmoLimitOrderAverageSize(row data.LimitMarketOrderRow) response.LimitMarketOrderRow {
	bls, bl, sls, sl := data.Float64Val(row.BuyLimitSizeUSD), data.Float64Val(row.BuyLimitCount), data.Float64Val(row.SellLimitSizeUSD), data.Float64Val(row.SellLimitCount)
	buyAvg := safeDiv(bls, bl)
	sellAvg := safeDiv(sls, sl)
	totalCount := bl + sl
	totalAvg := safeDiv(bls+sls, totalCount)
	deltaAvg := safeDiv(bls-sls, totalCount)
	return response.LimitMarketOrderRow{OpenDate: int(row.OpenDate), Buy: &buyAvg, Sell: &sellAvg, Total: &totalAvg, Delta: &deltaAvg}
}

func safeDiv(num, den float64) float64 {
	if den == 0 {
		return 0
	}
	return num / den
}

func writeBuySellTradeCountRatioResponse(w http.ResponseWriter, _ []string, exchanges []string, dataRows []data.LimitMarketOrderRow) {
	marketRatio := ratio(dataRows, func(r data.LimitMarketOrderRow) (float64, float64) { return data.Float64Val(r.BuyMarketCount), data.Float64Val(r.SellMarketCount) })
	limitRatio := ratio(dataRows, func(r data.LimitMarketOrderRow) (float64, float64) { return data.Float64Val(r.BuyLimitCount), data.Float64Val(r.SellLimitCount) })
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
	ratios := ratio(dataRows, func(r data.LimitMarketOrderRow) (float64, float64) { return data.Float64Val(r.BuyLimitCount), data.Float64Val(r.SellLimitCount) })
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
	ratios := ratio(dataRows, func(r data.LimitMarketOrderRow) (float64, float64) { return data.Float64Val(r.BuyMarketCount), data.Float64Val(r.SellMarketCount) })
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
