package handler

import (
	"fmt"
	"net/http"
	"sort"

	"bitbucket.org/hyblock/go-api/internal/api/pipeline"
	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/internal/data"
	"bitbucket.org/hyblock/go-api/internal/validator"
	"bitbucket.org/hyblock/go-api/pkg/response"
)

// LiqLevelCountHandler handles GET /v2/topTraderMarginUsedDelta (single exchange).
type LiqLevelCountHandler struct {
	service *service.LiqLevelCountSizeService
}

func NewLiqLevelCountHandler(svc *service.LiqLevelCountSizeService) *LiqLevelCountHandler {
	return &LiqLevelCountHandler{service: svc}
}

func (h *LiqLevelCountHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	raw := pipeline.Request(r.Context())
	req, ok := raw.(*validator.LiqLevelCountSizeRequest)
	fmt.Println("request: ", req)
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
	// rows := make([]response.LiqLevelCountRow, len(dataRows))
	if len(dataRows) < 6 {
		response.WriteJSON(w, http.StatusOK, response.LiqLevelCountResponse{
			Data: []response.LiqLevelCountRow{},
			Metadata: struct {
				Exchanges []string `json:"exchanges"`
			}{
				Exchanges: mapExchanges(params.Exchanges),
			},
		})
		return
	}
	longData := dataRows[0:3]
	shortData := dataRows[3:6]

	// Merge high+medium+low
	longAgg := aggregateByDate(longData)
	shortAgg := aggregateByDate(shortData)

	// Calculate Differences
	longDiff := calculateDifferences(longAgg)
	shortDiff := calculateDifferences(shortAgg)

	finalRows := calculateDelta(longDiff, shortDiff)

	// for i, r := range dataRows {
	// 	lm := data.Float64Val(r.LongMargin)
	// 	sm := data.Float64Val(r.ShortMargin)
	// 	delta := lm - sm
	// 	rows[i] = response.LiqLevelCountRow{OpenDate: int(r.OpenDate), TopTraderMarginDelta: delta}
	// }
	response.WriteJSON(w, http.StatusOK, response.LiqLevelCountResponse{
		Data: finalRows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: mapExchanges(params.Exchanges)},
	})
}

func aggregateByDate(rows []data.LiqLevelCountSizeRow) []data.LiqLevelCountSizeRow {

	result := make(map[int64]*data.LiqLevelCountSizeRow)
	for _, r := range rows {
		if _, ok := result[r.OpenDate]; !ok {
			result[r.OpenDate] = &data.LiqLevelCountSizeRow{
				OpenDate:   r.OpenDate,
				TotalSize:  data.Float64Ptr(0),
				TotalCount: data.Float64Ptr(0),
			}
		}
		size := data.Float64Val(result[r.OpenDate].TotalSize) + data.Float64Val(r.TotalSize)
		count := data.Float64Val(result[r.OpenDate].TotalCount) + data.Float64Val(r.TotalCount)
		result[r.OpenDate].TotalSize = &size
		result[r.OpenDate].TotalCount = &count
	}
	var out []data.LiqLevelCountSizeRow
	for _, v := range result {
		out = append(out, *v)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].OpenDate < out[j].OpenDate
	})
	return out
}

func calculateDifferences(rows []data.LiqLevelCountSizeRow) []data.LiqLevelCountSizeRow {
	var prevSize, prevCount float64
	for i := range rows {
		currSize := data.Float64Val(rows[i].TotalSize)
		currCount := data.Float64Val(rows[i].TotalCount)

		diffSize := currSize - prevSize
		diffCount := currCount - prevCount

		rows[i].TotalSize = &diffSize
		rows[i].TotalCount = &diffCount

		prevSize = currSize
		prevCount = currCount
	}
	return rows
}
func calculateDelta(
	longRows,
	shortRows []data.LiqLevelCountSizeRow,
) []response.LiqLevelCountRow {
	shortMap := make(map[int64]data.LiqLevelCountSizeRow)
	for _, s := range shortRows {
		shortMap[s.OpenDate] = s
	}
	var result []response.LiqLevelCountRow
	for _, l := range longRows {
		s := shortMap[l.OpenDate]
		// sizeDelta := data.Float64Val(l.TotalSize) - data.Float64Val(s.TotalSize)
		countDelta := data.Float64Val(l.TotalCount) - data.Float64Val(s.TotalCount)

		result = append(result, response.LiqLevelCountRow{
			OpenDate: int(l.OpenDate),
			// LongLiqLevelSize:   data.Float64Val(l.TotalSize),
			// ShortLiqLevelSize:  data.Float64Val(s.TotalSize),
			// LiqLevelSizeDelta:  sizeDelta,
			LongLiqLevelCount:  data.Float64Val(l.TotalCount),
			ShortLiqLevelCount: data.Float64Val(s.TotalCount),
			LiqLevelCountDelta: countDelta,
		})
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].OpenDate < result[j].OpenDate
	})

	return result
}
