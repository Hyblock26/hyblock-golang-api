package handler

import (
	"fmt"
	"net/http"
	"sort"

	"bitbucket.org/hyblock/go-api/internal/api/pipeline"
	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/internal/data"
	"bitbucket.org/hyblock/go-api/internal/validator"
	"bitbucket.org/hyblock/go-api/pkg/constants"
	"bitbucket.org/hyblock/go-api/pkg/response"
)

// LiqLevelCountHandler handles GET /v2/liqLevelsCount (single exchange).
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
	longData := dataRows[0]
	shortData := dataRows[1]

	// Apply accumulation if advanceFilter is set and not "none"
	if params.AdvanceFilter != "" && params.AdvanceFilter != constants.AdvanceFilterNone {
		longData = data.AccumulateAnchorLiqLevelCount(longData, int64(params.Interval.Seconds()))
		shortData = data.AccumulateAnchorLiqLevelCount(shortData, int64(params.Interval.Seconds()))
	}

	// // Merge high+medium+low
	// longAgg := aggregateByDate(longData)
	// shortAgg := aggregateByDate(shortData)

	// // Calculate Differences
	longDiff := calculateDifferences(longData)
	shortDiff := calculateDifferences(shortData)

	finalRows := calculateDelta(longDiff, shortDiff)

	response.WriteJSON(w, http.StatusOK, response.LiqLevelCountResponse{
		Data: finalRows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: mapExchanges(params.Exchanges)},
	})
}

// LiqLevelSizeHandler handles GET /v2/liqLevelsSize (single exchange).
type LiqLevelSizeHandler struct {
	service *service.LiqLevelCountSizeService
}

func NewLiqLevelSizeHandler(svc *service.LiqLevelCountSizeService) *LiqLevelSizeHandler {
	return &LiqLevelSizeHandler{service: svc}
}

func (h *LiqLevelSizeHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	raw := pipeline.Request(r.Context())
	req, ok := raw.(*validator.LiqLevelCountSizeRequest)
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
	longData := dataRows[0]
	shortData := dataRows[1]

	// Apply accumulation if advanceFilter is set and not "none"
	if params.AdvanceFilter != "" && params.AdvanceFilter != constants.AdvanceFilterNone {
		longData = data.AccumulateAnchorLiqLevelCount(longData, int64(params.Interval.Seconds()))
		shortData = data.AccumulateAnchorLiqLevelCount(shortData, int64(params.Interval.Seconds()))
	}

	longDiff := calculateDifferences(longData)
	shortDiff := calculateDifferences(shortData)
	finalRows := calculateSizeDelta(longDiff, shortDiff)

	fmt.Println("finalRows===>>", finalRows)
	response.WriteJSON(w, http.StatusOK, response.LiqLevelSizeResponse{
		Data: finalRows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: mapExchanges(params.Exchanges)},
	})
}

// AnchoredLiqLevelCountHandler handles GET /v2/anchoredLiqLevelsCount (single exchange).
type AnchoredLiqLevelCountHandler struct {
	service *service.LiqLevelCountSizeService
}

func NewAnchoredLiqLevelSizeHandler(svc *service.LiqLevelCountSizeService) *AnchoredLiqLevelCountHandler {
	return &AnchoredLiqLevelCountHandler{service: svc}
}

func (h *AnchoredLiqLevelCountHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	raw := pipeline.Request(r.Context())
	req, ok := raw.(*validator.AnchoredLiqLevelCountSizeRequest)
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
	longData := dataRows[0]
	shortData := dataRows[1]

	// Apply accumulation if advanceFilter is set and not "none"
	// if params.AdvanceFilter != "" && params.AdvanceFilter != constants.AdvanceFilterNone {
	// 	longData = data.AccumulateAnchorLiqLevelCount(longData, int64(params.Interval.Seconds()))
	// 	shortData = data.AccumulateAnchorLiqLevelCount(shortData, int64(params.Interval.Seconds()))
	// }

	longDiff := calculateDifferences(longData)
	shortDiff := calculateDifferences(shortData)

	finalRows := calculateDelta(longDiff, shortDiff)
	// if params.AdvanceFilter != "" && params.AdvanceFilter != "none" {
	// 	if sec, ok := constants.AnchorSeconds(params.AdvanceFilter); ok && sec > 0 {
	// 		accumulated := data.AccumulateAnchorOIDelta(rows, sec)
	// 		return data.SliceOIDeltaFromOpenTime(accumulated, originalOpenTime), nil
	// 	}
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
			OpenDate:           int(l.OpenDate),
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

func calculateSizeDelta(
	longRows,
	shortRows []data.LiqLevelCountSizeRow,
) []response.LiqLevelSizeRow {
	shortMap := make(map[int64]data.LiqLevelCountSizeRow)
	for _, s := range shortRows {
		shortMap[s.OpenDate] = s
	}
	var result []response.LiqLevelSizeRow
	for _, l := range longRows {
		s := shortMap[l.OpenDate]
		sizeDelta := data.Float64Val(l.TotalSize) - data.Float64Val(s.TotalSize)

		result = append(result, response.LiqLevelSizeRow{
			OpenDate:          int(l.OpenDate),
			LongLiqLevelSize:  data.Float64Val(l.TotalSize),
			ShortLiqLevelSize: data.Float64Val(s.TotalSize),
			LiqLevelSizeDelta: sizeDelta,
		})
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].OpenDate < result[j].OpenDate
	})

	return result
}
