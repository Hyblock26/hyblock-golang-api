package routes

import (
	"bitbucket.org/hyblock/go-api/internal/api/handler"
	"bitbucket.org/hyblock/go-api/internal/api/service"
	"github.com/go-chi/chi/v5"
)

// MountOrderbook registers orderbook indicator routes under r (per-coin, global, marketImbalanceIndex).
func MountOrderbook(r chi.Router, d *Deps) {
	orderbookSvc := service.NewOrderbookService(d.Mongo, d.Redis)
	globalOrderbookSvc := service.NewGlobalOrderbookService(d.Mongo, d.Redis)

	// Per-coin orderbook
	r.Get("/bidAsk", handler.NewOrderbookHandler(orderbookSvc, "bidAsk").ServeHTTP)
	r.Get("/bidAskRatio", handler.NewOrderbookHandler(orderbookSvc, "bidAskRatio").ServeHTTP)
	r.Get("/bidAskDelta", handler.NewOrderbookHandler(orderbookSvc, "bidAskDelta").ServeHTTP)
	r.Get("/bidAskRatioDiff", handler.NewOrderbookHandler(orderbookSvc, "bidAskRatioDiff").ServeHTTP)
	r.Get("/bidsAskSpread", handler.NewOrderbookHandler(orderbookSvc, "bidsAskSpread").ServeHTTP)
	r.Get("/combinedBook", handler.NewOrderbookHandler(orderbookSvc, "combinedBook").ServeHTTP)
	r.Get("/bidsIncreaseDecrease", handler.NewOrderbookHandler(orderbookSvc, "bidsIncreaseDecrease").ServeHTTP)
	r.Get("/asksIncreaseDecrease", handler.NewOrderbookHandler(orderbookSvc, "asksIncreaseDecrease").ServeHTTP)
	r.Get("/bestBidAsk", handler.NewBestBidAskHandler(orderbookSvc).ServeHTTP)
	r.Get("/marketImbalanceIndex", handler.NewMarketImbalanceIndexHandler(orderbookSvc).ServeHTTP)

	// Global orderbook
	r.Get("/globalBidAsk", handler.NewGlobalOrderbookHandler(globalOrderbookSvc, "globalBidAsk").ServeHTTP)
	r.Get("/globalBidAskRatio", handler.NewGlobalOrderbookHandler(globalOrderbookSvc, "globalBidAskRatio").ServeHTTP)
	r.Get("/globalBidAskDelta", handler.NewGlobalOrderbookHandler(globalOrderbookSvc, "globalBidAskDelta").ServeHTTP)
	r.Get("/globalBidAskRatioIncreaseDecrease", handler.NewGlobalOrderbookHandler(globalOrderbookSvc, "globalBidAskRatioIncreaseDecrease").ServeHTTP)
	r.Get("/globalCombinedBook", handler.NewGlobalOrderbookHandler(globalOrderbookSvc, "globalCombinedBook").ServeHTTP)
	r.Get("/globalBidsIncreaseDecrease", handler.NewGlobalOrderbookHandler(globalOrderbookSvc, "globalBidsIncreaseDecrease").ServeHTTP)
	r.Get("/globalAsksIncreaseDecrease", handler.NewGlobalOrderbookHandler(globalOrderbookSvc, "globalAsksIncreaseDecrease").ServeHTTP)
}
