package handler

import (
	"fmt"
	"net/http"

	"bitbucket.org/hyblock/go-api/internal/api/pipeline"
	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/internal/data"
	"bitbucket.org/hyblock/go-api/internal/validator"
	"bitbucket.org/hyblock/go-api/pkg/response"
)

type OrderbookHandler struct {
	service *service.OrderbookService
	mode    string
}

func NewOrderbookHandler(svc *service.OrderbookService, mode string) *OrderbookHandler {
	return &OrderbookHandler{service: svc, mode: mode}
}

func (h *OrderbookHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "BAD_REQUEST", "Method not allowed")
		return
	}
	raw := pipeline.Request(r.Context())
	obReq, ok := raw.(*validator.OrderbookRequest)
	if !ok || obReq == nil || len(obReq.Params.Exchanges) == 0 {
		response.WriteError(w, http.StatusBadRequest, "INVALID_INPUT", "request not available")
		return
	}
	params := obReq.Params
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

func writeOrderbookResponse(w http.ResponseWriter, mode string, exchanges []string, bidAskRows []data.BidAskRow) {
	switch mode {
	case "bidAsk":
		rows := make([]response.BidAskResponseRow, len(bidAskRows))
		for i, r := range bidAskRows {
			rows[i] = response.BidAskResponseRow{OpenDate: int(r.OpenDate), Bid: r.Bid, Ask: r.Ask}
		}
		response.WriteJSON(w, http.StatusOK, response.BidAskResponse{Data: rows, Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: exchanges}})
	case "bidAskRatio":
		rows := make([]response.BidAskRatioResponseRow, len(bidAskRows))
		for i, r := range bidAskRows {
			bid, ask := data.Float64Val(r.Bid), data.Float64Val(r.Ask)
			ratio := 0.0
			if bid+ask != 0 {
				ratio = (bid - ask) / (bid + ask)
			}
			rows[i] = response.BidAskRatioResponseRow{OpenDate: int(r.OpenDate), BidAskRatio: ratio}
		}
		response.WriteJSON(w, http.StatusOK, response.BidAskRatioResponseOB{Data: rows, Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: exchanges}})
	case "bidAskDelta":
		rows := make([]response.BidAskDeltaResponseRow, len(bidAskRows))
		for i, r := range bidAskRows {
			delta := data.Float64Val(r.Bid) - data.Float64Val(r.Ask)
			rows[i] = response.BidAskDeltaResponseRow{OpenDate: int(r.OpenDate), BidAskDelta: delta}
		}
		response.WriteJSON(w, http.StatusOK, response.BidAskDeltaResponseOB{Data: rows, Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: exchanges}})
	case "bidAskRatioDiff":
		if len(bidAskRows) == 0 {
			response.WriteJSON(w, http.StatusOK, response.BidAskRatioDiffResponseOB{Data: nil, Metadata: struct {
				Exchanges []string `json:"exchanges"`
			}{Exchanges: exchanges}})
			return
		}
		prevRatio := 0.0
		b0, a0 := data.Float64Val(bidAskRows[0].Bid), data.Float64Val(bidAskRows[0].Ask)
		if b0+a0 != 0 {
			prevRatio = (b0 - a0) / (b0 + a0)
		}
		rows := make([]response.BidAskRatioDiffResponseRow, 0, len(bidAskRows)-1)
		for i := 1; i < len(bidAskRows); i++ {
			r := bidAskRows[i]
			bid, ask := data.Float64Val(r.Bid), data.Float64Val(r.Ask)
			total := bid + ask
			ratio := 0.0
			if total != 0 {
				ratio = (bid - ask) / total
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
		rows := make([]response.CombinedBookResponseRow, len(bidAskRows))
		for i, r := range bidAskRows {
			sum := data.Float64Val(r.Bid) + data.Float64Val(r.Ask)
			rows[i] = response.CombinedBookResponseRow{OpenDate: int(r.OpenDate), CombinedBook: sum}
		}
		response.WriteJSON(w, http.StatusOK, response.CombinedBookResponseOB{Data: rows, Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: exchanges}})
	case "bidsIncreaseDecrease":
		if len(bidAskRows) == 0 {
			response.WriteJSON(w, http.StatusOK, response.BidsIncreaseDecreaseResponseOB{Data: nil, Metadata: struct {
				Exchanges []string `json:"exchanges"`
			}{Exchanges: exchanges}})
			return
		}
		prevBid := data.Float64Val(bidAskRows[0].Bid)
		rows := make([]response.BidsIncreaseDecreaseResponseRow, 0, len(bidAskRows)-1)
		for i := 1; i < len(bidAskRows); i++ {
			r := bidAskRows[i]
			bid := data.Float64Val(r.Bid)
			delta := bid - prevBid
			if bid != 0 {
				prevBid = bid
			}
			rows = append(rows, response.BidsIncreaseDecreaseResponseRow{OpenDate: int(r.OpenDate), BidsIncreaseDecrease: delta})
		}
		response.WriteJSON(w, http.StatusOK, response.BidsIncreaseDecreaseResponseOB{Data: rows, Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: exchanges}})
	case "asksIncreaseDecrease":
		if len(bidAskRows) == 0 {
			response.WriteJSON(w, http.StatusOK, response.AsksIncreaseDecreaseResponseOB{Data: nil, Metadata: struct {
				Exchanges []string `json:"exchanges"`
			}{Exchanges: exchanges}})
			return
		}
		prevAsk := data.Float64Val(bidAskRows[0].Ask)
		rows := make([]response.AsksIncreaseDecreaseResponseRow, 0, len(bidAskRows)-1)
		for i := 1; i < len(bidAskRows); i++ {
			r := bidAskRows[i]
			ask := data.Float64Val(r.Ask)
			delta := ask - prevAsk
			if ask != 0 {
				prevAsk = ask
			}
			rows = append(rows, response.AsksIncreaseDecreaseResponseRow{OpenDate: int(r.OpenDate), AsksIncreaseDecrease: delta})
		}
		response.WriteJSON(w, http.StatusOK, response.AsksIncreaseDecreaseResponseOB{Data: rows, Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: exchanges}})
	case "bidsAskSpread":
		rows := make([]response.BidsAskSpreadResponseRow, len(bidAskRows))
		fmt.Println(bidAskRows)
		for i, r := range bidAskRows {
			avgSpread := 0.0
			count := data.Float64Val(r.Count)
			if count > 0 {
				avgSpread = data.Float64Val(r.TotalSpread) / count
			} else if data.Float64Val(r.BestAskPrice) > 0 && data.Float64Val(r.BestBidPrice) > 0 {
				avgSpread = data.Float64Val(r.BestAskPrice) - data.Float64Val(r.BestBidPrice)
			}
			rows[i] = response.BidsAskSpreadResponseRow{OpenDate: int(r.OpenDate), Max: data.Float64Val(r.Max), AvgSpread: avgSpread}
		}
		response.WriteJSON(w, http.StatusOK, response.BidsAskSpreadResponseOB{Data: rows, Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: exchanges}})
	default:
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "unknown orderbook mode")
	}
}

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
	raw := pipeline.Request(r.Context())
	obReq, ok := raw.(*validator.OrderbookRequest)
	if !ok || obReq == nil || len(obReq.Params.Exchanges) == 0 {
		response.WriteError(w, http.StatusBadRequest, "INVALID_INPUT", "request not available")
		return
	}
	params := obReq.Params
	dataRows, err := h.service.Get(r.Context(), params)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	rows := make([]response.BestBidAskResponseRow, len(dataRows))
	for i, r := range dataRows {
		rows[i] = response.BestBidAskResponseRow{OpenDate: int(r.OpenDate), BestBid: data.Float64Val(r.BestBidPrice), BestAsk: data.Float64Val(r.BestAskPrice)}
	}
	response.WriteJSON(w, http.StatusOK, response.BestBidAskResponseOB{
		Data: rows,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: mapExchanges(params.Exchanges)},
	})
}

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
	raw := pipeline.Request(r.Context())
	obReq, ok := raw.(*validator.OrderbookRequest)
	if !ok || obReq == nil || len(obReq.Params.Exchanges) == 0 {
		response.WriteError(w, http.StatusBadRequest, "INVALID_INPUT", "request not available")
		return
	}
	params := obReq.Params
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

func writeGlobalOrderbookResponse(w http.ResponseWriter, mode string, exchanges []string, globalRows []data.BidAskRow) {
	switch mode {
	case "globalBidAsk":
		rows := make([]response.GlobalBidAskResponseRow, len(globalRows))
		for i, r := range globalRows {
			rows[i] = response.GlobalBidAskResponseRow{OpenDate: int(r.OpenDate), GlobalBid: r.Bid, GlobalAsk: r.Ask}
		}
		response.WriteJSON(w, http.StatusOK, response.GlobalBidAskResponse{Data: rows, Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: exchanges}})
	case "globalBidAskRatio":
		rows := make([]response.GlobalBidAskRatioResponseRow, len(globalRows))
		for i, r := range globalRows {
			bid, ask := data.Float64Val(r.Bid), data.Float64Val(r.Ask)
			ratio := 0.0
			if bid+ask != 0 {
				ratio = (bid - ask) / (bid + ask)
			}
			rows[i] = response.GlobalBidAskRatioResponseRow{OpenDate: int(r.OpenDate), GlobalBidAskRatio: ratio}
		}
		response.WriteJSON(w, http.StatusOK, response.GlobalBidAskRatioResponse{Data: rows, Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: exchanges}})
	case "globalBidAskDelta":
		rows := make([]response.GlobalBidAskDeltaResponseRow, len(globalRows))
		for i, r := range globalRows {
			delta := data.Float64Val(r.Bid) - data.Float64Val(r.Ask)
			rows[i] = response.GlobalBidAskDeltaResponseRow{OpenDate: int(r.OpenDate), GlobalBidAskDelta: delta}
		}
		response.WriteJSON(w, http.StatusOK, response.GlobalBidAskDeltaResponse{Data: rows, Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: exchanges}})
	case "globalBidAskRatioIncreaseDecrease":
		if len(globalRows) == 0 {
			response.WriteJSON(w, http.StatusOK, response.GlobalBidAskRatioIncreaseDecreaseResponse{Data: nil, Metadata: struct {
				Exchanges []string `json:"exchanges"`
			}{Exchanges: exchanges}})
			return
		}
		prevRatio := 0.0
		b0, a0 := data.Float64Val(globalRows[0].Bid), data.Float64Val(globalRows[0].Ask)
		if b0+a0 != 0 {
			prevRatio = (b0 - a0) / (b0 + a0)
		}
		rows := make([]response.GlobalBidAskRatioIncreaseDecreaseResponseRow, 0, len(globalRows)-1)
		for i := 1; i < len(globalRows); i++ {
			r := globalRows[i]
			bid, ask := data.Float64Val(r.Bid), data.Float64Val(r.Ask)
			total := bid + ask
			ratio := 0.0
			if total != 0 {
				ratio = (bid - ask) / total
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
		rows := make([]response.GlobalCombinedBookResponseRow, len(globalRows))
		for i, r := range globalRows {
			sum := data.Float64Val(r.Bid) + data.Float64Val(r.Ask)
			rows[i] = response.GlobalCombinedBookResponseRow{OpenDate: int(r.OpenDate), GlobalCombinedBook: sum}
		}
		response.WriteJSON(w, http.StatusOK, response.GlobalCombinedBookResponse{Data: rows, Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: exchanges}})
	case "globalBidsIncreaseDecrease":
		rows := make([]response.GlobalBidsIncreaseDecreaseResponseRow, len(globalRows))
		prevBid := 0.0
		for i, r := range globalRows {
			bid := data.Float64Val(r.Bid)
			delta := bid - prevBid
			prevBid = bid
			rows[i] = response.GlobalBidsIncreaseDecreaseResponseRow{OpenDate: int(r.OpenDate), GlobalBidsIncreaseDecrease: delta}
		}
		response.WriteJSON(w, http.StatusOK, response.GlobalBidsIncreaseDecreaseResponse{Data: rows, Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: exchanges}})
	case "globalAsksIncreaseDecrease":
		rows := make([]response.GlobalAsksIncreaseDecreaseResponseRow, len(globalRows))
		prevAsk := 0.0
		for i, r := range globalRows {
			ask := data.Float64Val(r.Ask)
			delta := ask - prevAsk
			prevAsk = ask
			rows[i] = response.GlobalAsksIncreaseDecreaseResponseRow{OpenDate: int(r.OpenDate), GlobalAsksIncreaseDecrease: delta}
		}
		response.WriteJSON(w, http.StatusOK, response.GlobalAsksIncreaseDecreaseResponse{Data: rows, Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: exchanges}})
	default:
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "unknown global orderbook mode")
	}
}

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
	raw := pipeline.Request(r.Context())
	obReq, ok := raw.(*validator.OrderbookRequest)
	if !ok || obReq == nil || len(obReq.Params.Exchanges) == 0 {
		response.WriteError(w, http.StatusBadRequest, "INVALID_INPUT", "request not available")
		return
	}
	params := obReq.Params
	dataRows, err := h.orderbookSvc.Get(r.Context(), params)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error())
		return
	}
	rows := make([]response.MarketImbalanceIndexResponseRow, len(dataRows))
	for i, r := range dataRows {
		bid, ask := data.Float64Val(r.Bid), data.Float64Val(r.Ask)
		ratio := 0.0
		if bid+ask != 0 {
			ratio = (bid - ask) / (bid + ask)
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
