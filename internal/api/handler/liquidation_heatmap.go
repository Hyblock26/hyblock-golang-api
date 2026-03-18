package handler

import (
	"fmt"
	"math"
	"net/http"

	"bitbucket.org/hyblock/go-api/internal/api/pipeline"
	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/internal/catalog"
	"bitbucket.org/hyblock/go-api/internal/validator"
	"bitbucket.org/hyblock/go-api/pkg/response"
	"bitbucket.org/hyblock/go-api/pkg/transform"
)

// LiquidationHeatmapHandler handles GET /v2/liquidationHeatmap (candlestick OHLC from trade collection).
type LiquidationHeatmapHandler struct {
	service *service.LiquidationHeatmapService
}

// NewLiquidationHeatmapHandler creates the handler with DI.
func NewLiquidationHeatmapHandler(svc *service.LiquidationHeatmapService) *LiquidationHeatmapHandler {
	return &LiquidationHeatmapHandler{service: svc}
}

func (h *LiquidationHeatmapHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}

	raw := pipeline.Request(r.Context())

	req, ok := raw.(*validator.LiquidationHeatmapRequest)
	if !ok || req == nil {
		response.WriteError(w, http.StatusBadRequest, "INVALID_INPUT", "request not available")
		return
	}

	data, err := h.service.Get(r.Context(), req.Params)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}

	coin := req.Params.Coin
	ohlcgraph := req.Params.Ohlcgraph
	exchanges := req.Params.Exchanges
	tradeData := transform.TransformTradeData(data)
	resp := catalog.GetLiquidationHeatmapBackendConfig()
	liqConfig := resp.LiqConfig
	args := make(map[string]interface{})
	// lowestX := math.Inf(1)   // +infinity
	// highestX := math.Inf(-1) // -infinity

	// exchange alias
	ohlcGraph := transform.GetExchangeAlias(ohlcgraph)

	if ohlcGraph != nil {
		fmt.Println("params:", exchanges, *ohlcGraph)
	}

	// validate coin
	coinCfgRaw, ok := liqConfig[coin]
	// fmt.Println("coinconfig=======>>: ", coinCfgRaw)
	if !ok {
		response.WriteError(
			w,
			http.StatusUnprocessableEntity,
			"INVALID_INPUT",
			fmt.Sprintf("Unsupported coin for liquidation heatmap: %s", coin),
		)
		return
	}
	coinCfg, ok := coinCfgRaw.(map[string]interface{})
	if !ok {
		fmt.Println("invalid config format")
		return
	}
	// validate exchanges
	for _, exch := range exchanges {
		if exchCfgRaw, ok := coinCfg[exch]; ok {
			exchCfg, ok := exchCfgRaw.(map[string]interface{})
			_, longOk := exchCfg["long"]
			_, shortOk := exchCfg["short"]
			if !longOk || !shortOk {
				response.WriteError(
					w,
					http.StatusUnprocessableEntity,
					"INVALID_INPUT",
					fmt.Sprintf("Missing long/short config for exchange: %s", exch),
				)
				return
			}
			if !ok {
				fmt.Println("invalid exchange config")
				continue
			}
			if exch == *ohlcGraph {
				args["ohlcgraph_trade_data"] = tradeData
			}
			tradeData.ExchangeXIndex = 0
			tradeData.Exchange = []string{exch}
			liqTypes, err := transform.GetLiqTypeArr(exchCfg)
			liqTypesArr := make([]int64, len(liqTypes))
			for i, v := range liqTypes {
				liqTypesArr[i] = int64(v)
			}
			if err != nil {
				fmt.Println(err)
				return
			}
			tradeData.LiqTypeArr = liqTypesArr
			lowestX := tradeData.X[0]
			highestX := tradeData.X[len(tradeData.X)-1]

			highestY, lowestY := transform.FindExtremeHighsLows(tradeData)

			var highestCoeff float64 = math.Inf(-1)
			var lowestCoeff float64 = math.Inf(1)

			// extract short map safely
			if shortRaw, ok := exchCfg["short"].(map[string]interface{}); ok {
				for _, v := range shortRaw {
					if val, ok := v.(float64); ok {
						highestCoeff = math.Max(highestCoeff, val)
					}
				}
			}

			// extract long map safely
			if longRaw, ok := exchCfg["long"].(map[string]interface{}); ok {
				for _, v := range longRaw {
					if val, ok := v.(float64); ok {
						lowestCoeff = math.Min(lowestCoeff, val)
					}
				}
			}
			lowestLow, highestHigh, _, floatLength := transform.CalculateOHLCMetrics(
				tradeData,
				lowestCoeff,
				highestCoeff,
				*ohlcGraph,
				exch,
			)

			// Calculate bucket size and persist it if needed.
			bucketSize := h.service.GetBucketSize(
				r.Context(),
				req.Params,
				resp,
				highestHigh,
				lowestLow,
				floatLength,
			)
			_ = bucketSize

			fmt.Println("liq types:", tradeData.LiqTypeArr, lowestX, highestX, highestY, lowestY, highestCoeff, lowestCoeff, lowestLow, highestHigh, floatLength, bucketSize)
		} else {
			fmt.Println("unsupported exchange:", exch)
		}
	}

	// populate response rows
	rows := make([]response.LiquidationHeatmapRow, len(data))

	// for i, row := range data {
	// 	rows[i] = response.LiquidationHeatmapRow{
	// 		OpenDate: int(row.OpenDate),
	// 		Open:     row.Open,
	// 		Close:    row.Close,
	// 		High:     row.High,
	// 		Low:      row.Low,
	// 	}
	// }
	response.WriteJSON(w, http.StatusOK, response.LiquidationHeatmapResponse{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: []string{"binance"}},
	})
}
