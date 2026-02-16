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

// OrderbookHandler is the shared handler for per-coin orderbook endpoints (bidAsk, bidAskRatio, bidAskDelta, etc.).
type OrderbookHandler struct {
	service *service.OrderbookService
	mode    string
}

func NewOrderbookHandler(svc *service.OrderbookService, mode string) *OrderbookHandler {
	return &OrderbookHandler{service: svc, mode: mode}
}

// catalogTypeForOrderbookMode returns the catalog type for an orderbook mode (Python: endpoint name -> collection/catalog).
func catalogTypeForOrderbookMode(mode string) string {
	switch mode {
	case "globalBidAsk":
		return constants.CatalogTypeGlobalBidAsk
	case "globalBidAskRatio":
		return constants.CatalogTypeGlobalBidAskRatio
	case "globalBidAskDelta":
		return constants.CatalogTypeGlobalBidAskDelta
	case "globalBidAskRatioIncreaseDecrease":
		return constants.CatalogTypeGlobalBidAskRatioIncreaseDecrease
	case "globalCombinedBook":
		return constants.CatalogTypeGlobalCombinedBook
	case "globalBidsIncreaseDecrease":
		return constants.CatalogTypeGlobalBidsIncreaseDecrease
	case "globalAsksIncreaseDecrease":
		return constants.CatalogTypeGlobalAsksIncreaseDecrease
	case "bidAsk":
		return constants.CatalogTypeBidAsk
	case "bidAskRatio":
		return constants.CatalogTypeBidAskRatio
	case "bidAskDelta":
		return constants.CatalogTypeBidAskDelta
	case "bidAskRatioDiff":
		return constants.CatalogTypeBidAskRatioDiff
	case "bidsAskSpread":
		return constants.CatalogTypeBidsAskSpread
	case "combinedBook":
		return constants.CatalogTypeCombinedBook
	case "bidsIncreaseDecrease":
		return constants.CatalogTypeBidsIncreaseDecrease
	case "asksIncreaseDecrease":
		return constants.CatalogTypeAsksIncreaseDecrease
	case "bestBidAsk":
		return constants.CatalogTypeBestBidAsk
	case "marketImbalanceIndex":
		return constants.CatalogTypeMarketImbalanceIndex
	default:
		return ""
	}
}

func (h *OrderbookHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	q := r.URL.Query()
	req := validator.BindOrderbookRequest(q)
	if status, msg := validator.ValidateOrderbookRequest(req); status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	params, status, msg := validator.TransformOrderbookRequest(req, catalogTypeForOrderbookMode(h.mode))
	if status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	// For bidAskRatioDiff, bidsIncreaseDecrease, asksIncreaseDecrease we need one extra candle (startTime - interval, limit+1).
	if h.mode == "bidAskRatioDiff" || h.mode == "bidsIncreaseDecrease" || h.mode == "asksIncreaseDecrease" {
		params.StartTime -= params.Interval
		params.Limit++
	}
	dataRows, err := h.service.Get(r.Context(), params)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	if h.mode != "bidAskRatioDiff" && h.mode != "bidsIncreaseDecrease" && h.mode != "asksIncreaseDecrease" {
		if len(dataRows) > params.Limit {
			dataRows = dataRows[len(dataRows)-params.Limit:]
		}
	}
	exchanges := mapExchanges(params.Exchanges)
	writeOrderbookResponse(w, h.mode, exchanges, dataRows)
}

func writeOrderbookResponse(w http.ResponseWriter, mode string, exchanges []string, data []data.BidAskRow) {
	switch mode {
	case "bidAsk":
		rows := make([]response.BidAskResponseRow, len(data))
		for i, r := range data {
			rows[i] = response.BidAskResponseRow{OpenDate: int(r.OpenDate), Bid: r.Bid, Ask: r.Ask}
		}
		response.WriteJSON(w, http.StatusOK, response.BidAskResponse{Data: rows, Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: exchanges}})
	case "bidAskRatio":
		rows := make([]response.BidAskRatioResponseRow, len(data))
		for i, r := range data {
			ratio := 0.0
			if r.Bid+r.Ask != 0 {
				ratio = (r.Bid - r.Ask) / (r.Bid + r.Ask)
			}
			rows[i] = response.BidAskRatioResponseRow{OpenDate: int(r.OpenDate), BidAskRatio: ratio}
		}
		response.WriteJSON(w, http.StatusOK, response.BidAskRatioResponseOB{Data: rows, Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: exchanges}})
	case "bidAskDelta":
		rows := make([]response.BidAskDeltaResponseRow, len(data))
		for i, r := range data {
			rows[i] = response.BidAskDeltaResponseRow{OpenDate: int(r.OpenDate), BidAskDelta: r.Bid - r.Ask}
		}
		response.WriteJSON(w, http.StatusOK, response.BidAskDeltaResponseOB{Data: rows, Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: exchanges}})
	case "bidAskRatioDiff":
		if len(data) == 0 {
			response.WriteJSON(w, http.StatusOK, response.BidAskRatioDiffResponseOB{Data: nil, Metadata: struct {
				Exchanges []string `json:"exchanges"`
			}{Exchanges: exchanges}})
			return
		}
		prevRatio := 0.0
		if data[0].Bid+data[0].Ask != 0 {
			prevRatio = (data[0].Bid - data[0].Ask) / (data[0].Bid + data[0].Ask)
		}
		rows := make([]response.BidAskRatioDiffResponseRow, 0, len(data)-1)
		for i := 1; i < len(data); i++ {
			r := data[i]
			total := r.Bid + r.Ask
			ratio := 0.0
			if total != 0 {
				ratio = (r.Bid - r.Ask) / total
			}
			diff := ratio - prevRatio
			if ratio == 0 {
				diff = prevRatio
			} else {
				prevRatio = ratio
			}
			rows = append(rows, response.BidAskRatioDiffResponseRow{OpenDate: int(r.OpenDate), BidAskRatioDiff: diff})
		}
		response.WriteJSON(w, http.StatusOK, response.BidAskRatioDiffResponseOB{Data: rows, Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: exchanges}})
	case "combinedBook":
		rows := make([]response.CombinedBookResponseRow, len(data))
		for i, r := range data {
			rows[i] = response.CombinedBookResponseRow{OpenDate: int(r.OpenDate), CombinedBook: r.Bid + r.Ask}
		}
		response.WriteJSON(w, http.StatusOK, response.CombinedBookResponseOB{Data: rows, Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: exchanges}})
	case "bidsIncreaseDecrease":
		if len(data) == 0 {
			response.WriteJSON(w, http.StatusOK, response.BidsIncreaseDecreaseResponseOB{Data: nil, Metadata: struct {
				Exchanges []string `json:"exchanges"`
			}{Exchanges: exchanges}})
			return
		}
		prevBid := data[0].Bid
		rows := make([]response.BidsIncreaseDecreaseResponseRow, 0, len(data)-1)
		for i := 1; i < len(data); i++ {
			r := data[i]
			delta := r.Bid - prevBid
			if r.Bid != 0 {
				prevBid = r.Bid
			}
			rows = append(rows, response.BidsIncreaseDecreaseResponseRow{OpenDate: int(r.OpenDate), BidsIncreaseDecrease: delta})
		}
		response.WriteJSON(w, http.StatusOK, response.BidsIncreaseDecreaseResponseOB{Data: rows, Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: exchanges}})
	case "asksIncreaseDecrease":
		if len(data) == 0 {
			response.WriteJSON(w, http.StatusOK, response.AsksIncreaseDecreaseResponseOB{Data: nil, Metadata: struct {
				Exchanges []string `json:"exchanges"`
			}{Exchanges: exchanges}})
			return
		}
		prevAsk := data[0].Ask
		rows := make([]response.AsksIncreaseDecreaseResponseRow, 0, len(data)-1)
		for i := 1; i < len(data); i++ {
			r := data[i]
			delta := r.Ask - prevAsk
			if r.Ask != 0 {
				prevAsk = r.Ask
			}
			rows = append(rows, response.AsksIncreaseDecreaseResponseRow{OpenDate: int(r.OpenDate), AsksIncreaseDecrease: delta})
		}
		response.WriteJSON(w, http.StatusOK, response.AsksIncreaseDecreaseResponseOB{Data: rows, Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: exchanges}})
	case "bidsAskSpread":
		rows := make([]response.BidsAskSpreadResponseRow, len(data))
		fmt.Println(data)
		for i, r := range data {
			avgSpread := 0.0
			if r.Count > 0 {
				avgSpread = r.TotalSpread / r.Count
			} else if r.BestAskPrice > 0 && r.BestBidPrice > 0 {
				avgSpread = r.BestAskPrice - r.BestBidPrice
			}
			rows[i] = response.BidsAskSpreadResponseRow{OpenDate: int(r.OpenDate), Max: r.Max, AvgSpread: avgSpread}
		}
		response.WriteJSON(w, http.StatusOK, response.BidsAskSpreadResponseOB{Data: rows, Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: exchanges}})
	default:
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "unknown orderbook mode")
	}
}

// BestBidAskHandler handles GET /v2/bestBidAsk (single exchange).
type BestBidAskHandler struct {
	service *service.OrderbookService
}

func NewBestBidAskHandler(svc *service.OrderbookService) *BestBidAskHandler {
	return &BestBidAskHandler{service: svc}
}

func (h *BestBidAskHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	q := r.URL.Query()
	req := validator.BindOrderbookRequest(q)
	if status, msg := validator.ValidateOrderbookRequest(req); status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	params, status, msg := validator.TransformOrderbookRequestSingleExchange(req, catalogTypeForOrderbookMode("bestBidAsk"))
	if status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	dataRows, err := h.service.Get(r.Context(), params)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	rows := make([]response.BestBidAskResponseRow, len(dataRows))
	for i, r := range dataRows {
		rows[i] = response.BestBidAskResponseRow{OpenDate: int(r.OpenDate), BestBid: r.BestBidPrice, BestAsk: r.BestAskPrice}
	}
	response.WriteJSON(w, http.StatusOK, response.BestBidAskResponseOB{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: mapExchanges(params.Exchanges)},
	})
}

// GlobalOrderbookHandler is the shared handler for global orderbook endpoints.
type GlobalOrderbookHandler struct {
	service *service.GlobalOrderbookService
	mode    string
}

func NewGlobalOrderbookHandler(svc *service.GlobalOrderbookService, mode string) *GlobalOrderbookHandler {
	return &GlobalOrderbookHandler{service: svc, mode: mode}
}

func (h *GlobalOrderbookHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	q := r.URL.Query()
	req := validator.BindGlobalOrderbookRequest(q)
	if status, msg := validator.ValidateOrderbookRequest(req); status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	params, status, msg := validator.TransformOrderbookRequest(req, catalogTypeForOrderbookMode(h.mode))
	if status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	if h.mode == "globalBidAskRatioIncreaseDecrease" {
		params.StartTime -= params.Interval
		params.Limit++
	}
	dataRows, err := h.service.Get(r.Context(), params)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	if h.mode != "globalBidAskRatioIncreaseDecrease" {
		if len(dataRows) > params.Limit {
			dataRows = dataRows[len(dataRows)-params.Limit:]
		}
	}
	exchanges := mapExchanges(params.Exchanges)
	writeGlobalOrderbookResponse(w, h.mode, exchanges, dataRows)
}

func writeGlobalOrderbookResponse(w http.ResponseWriter, mode string, exchanges []string, data []data.BidAskRow) {
	switch mode {
	case "globalBidAsk":
		rows := make([]response.GlobalBidAskResponseRow, len(data))
		for i, r := range data {
			rows[i] = response.GlobalBidAskResponseRow{OpenDate: int(r.OpenDate), GlobalBid: r.Bid, GlobalAsk: r.Ask}
		}
		response.WriteJSON(w, http.StatusOK, response.GlobalBidAskResponse{Data: rows, Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: exchanges}})
	case "globalBidAskRatio":
		rows := make([]response.GlobalBidAskRatioResponseRow, len(data))
		for i, r := range data {
			ratio := 0.0
			if r.Bid+r.Ask != 0 {
				ratio = (r.Bid - r.Ask) / (r.Bid + r.Ask)
			}
			rows[i] = response.GlobalBidAskRatioResponseRow{OpenDate: int(r.OpenDate), GlobalBidAskRatio: ratio}
		}
		response.WriteJSON(w, http.StatusOK, response.GlobalBidAskRatioResponse{Data: rows, Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: exchanges}})
	case "globalBidAskDelta":
		rows := make([]response.GlobalBidAskDeltaResponseRow, len(data))
		for i, r := range data {
			rows[i] = response.GlobalBidAskDeltaResponseRow{OpenDate: int(r.OpenDate), GlobalBidAskDelta: r.Bid - r.Ask}
		}
		response.WriteJSON(w, http.StatusOK, response.GlobalBidAskDeltaResponse{Data: rows, Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: exchanges}})
	case "globalBidAskRatioIncreaseDecrease":
		if len(data) == 0 {
			response.WriteJSON(w, http.StatusOK, response.GlobalBidAskRatioIncreaseDecreaseResponse{Data: nil, Metadata: struct {
				Exchanges []string `json:"exchanges"`
			}{Exchanges: exchanges}})
			return
		}
		prevRatio := 0.0
		if data[0].Bid+data[0].Ask != 0 {
			prevRatio = (data[0].Bid - data[0].Ask) / (data[0].Bid + data[0].Ask)
		}
		rows := make([]response.GlobalBidAskRatioIncreaseDecreaseResponseRow, 0, len(data)-1)
		for i := 1; i < len(data); i++ {
			r := data[i]
			total := r.Bid + r.Ask
			ratio := 0.0
			if total != 0 {
				ratio = (r.Bid - r.Ask) / total
			}
			diff := ratio - prevRatio
			if ratio != 0 {
				prevRatio = ratio
			}
			rows = append(rows, response.GlobalBidAskRatioIncreaseDecreaseResponseRow{OpenDate: int(r.OpenDate), GlobalBidAskRatioIncreaseDecrease: diff})
		}
		response.WriteJSON(w, http.StatusOK, response.GlobalBidAskRatioIncreaseDecreaseResponse{Data: rows, Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: exchanges}})
	case "globalCombinedBook":
		rows := make([]response.GlobalCombinedBookResponseRow, len(data))
		for i, r := range data {
			rows[i] = response.GlobalCombinedBookResponseRow{OpenDate: int(r.OpenDate), GlobalCombinedBook: r.Bid + r.Ask}
		}
		response.WriteJSON(w, http.StatusOK, response.GlobalCombinedBookResponse{Data: rows, Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: exchanges}})
	case "globalBidsIncreaseDecrease":
		rows := make([]response.GlobalBidsIncreaseDecreaseResponseRow, len(data))
		prevBid := 0.0
		for i, r := range data {
			delta := r.Bid - prevBid
			prevBid = r.Bid
			rows[i] = response.GlobalBidsIncreaseDecreaseResponseRow{OpenDate: int(r.OpenDate), GlobalBidsIncreaseDecrease: delta}
		}
		response.WriteJSON(w, http.StatusOK, response.GlobalBidsIncreaseDecreaseResponse{Data: rows, Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: exchanges}})
	case "globalAsksIncreaseDecrease":
		rows := make([]response.GlobalAsksIncreaseDecreaseResponseRow, len(data))
		prevAsk := 0.0
		for i, r := range data {
			delta := r.Ask - prevAsk
			prevAsk = r.Ask
			rows[i] = response.GlobalAsksIncreaseDecreaseResponseRow{OpenDate: int(r.OpenDate), GlobalAsksIncreaseDecrease: delta}
		}
		response.WriteJSON(w, http.StatusOK, response.GlobalAsksIncreaseDecreaseResponse{Data: rows, Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: exchanges}})
	default:
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "unknown global orderbook mode")
	}
}

// MarketImbalanceIndexHandler combines orderbook bid-ask ratio with orderflow (simplified: returns bid-ask ratio as index).
type MarketImbalanceIndexHandler struct {
	orderbookSvc *service.OrderbookService
}

func NewMarketImbalanceIndexHandler(orderbookSvc *service.OrderbookService) *MarketImbalanceIndexHandler {
	return &MarketImbalanceIndexHandler{orderbookSvc: orderbookSvc}
}

func (h *MarketImbalanceIndexHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	q := r.URL.Query()
	req := validator.BindOrderbookRequest(q)
	if status, msg := validator.ValidateOrderbookRequest(req); status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	params, status, msg := validator.TransformOrderbookRequest(req, catalogTypeForOrderbookMode("marketImbalanceIndex"))
	if status != 0 {
		response.WriteError(w, status, "INVALID_INPUT", msg)
		return
	}
	dataRows, err := h.orderbookSvc.Get(r.Context(), params)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	rows := make([]response.MarketImbalanceIndexResponseRow, len(dataRows))
	for i, r := range dataRows {
		ratio := 0.0
		if r.Bid+r.Ask != 0 {
			ratio = (r.Bid - r.Ask) / (r.Bid + r.Ask)
		}
		rows[i] = response.MarketImbalanceIndexResponseRow{OpenDate: int(r.OpenDate), MarketImbalanceIndex: ratio}
	}
	response.WriteJSON(w, http.StatusOK, response.MarketImbalanceIndexResponse{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: mapExchanges(params.Exchanges)},
	})
}
