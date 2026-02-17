package routes

import (
	"bitbucket.org/hyblock/go-api/internal/api/handler"
	"bitbucket.org/hyblock/go-api/internal/api/pipeline"
	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/internal/validator"
	"bitbucket.org/hyblock/go-api/pkg/constants"
	"github.com/go-chi/chi/v5"
)

// MountOrderbook registers orderbook indicator routes under r (per-coin, global, marketImbalanceIndex).
func MountOrderbook(r chi.Router, d *Deps) {
	orderbookSvc := service.NewOrderbookService(d.Mongo, d.Redis)
	globalOrderbookSvc := service.NewGlobalOrderbookService(d.Mongo, d.Redis)

	// Per-coin orderbook: pipeline runs Bind → Validate → SetDefaults → Transform; handler reads req.Params.
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.OrderbookRequest{CatalogType: constants.CatalogTypeBidAsk}
	})).Get("/bidAsk", handler.NewOrderbookHandler(orderbookSvc, "bidAsk").ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.OrderbookRequest{CatalogType: constants.CatalogTypeBidAskRatio}
	})).Get("/bidAskRatio", handler.NewOrderbookHandler(orderbookSvc, "bidAskRatio").ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.OrderbookRequest{CatalogType: constants.CatalogTypeBidAskDelta}
	})).Get("/bidAskDelta", handler.NewOrderbookHandler(orderbookSvc, "bidAskDelta").ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.OrderbookRequest{CatalogType: constants.CatalogTypeBidAskRatioDiff}
	})).Get("/bidAskRatioDiff", handler.NewOrderbookHandler(orderbookSvc, "bidAskRatioDiff").ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.OrderbookRequest{CatalogType: constants.CatalogTypeBidsAskSpread}
	})).Get("/bidsAskSpread", handler.NewOrderbookHandler(orderbookSvc, "bidsAskSpread").ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.OrderbookRequest{CatalogType: constants.CatalogTypeCombinedBook}
	})).Get("/combinedBook", handler.NewOrderbookHandler(orderbookSvc, "combinedBook").ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.OrderbookRequest{CatalogType: constants.CatalogTypeBidsIncreaseDecrease}
	})).Get("/bidsIncreaseDecrease", handler.NewOrderbookHandler(orderbookSvc, "bidsIncreaseDecrease").ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.OrderbookRequest{CatalogType: constants.CatalogTypeAsksIncreaseDecrease}
	})).Get("/asksIncreaseDecrease", handler.NewOrderbookHandler(orderbookSvc, "asksIncreaseDecrease").ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.OrderbookRequest{CatalogType: constants.CatalogTypeBestBidAsk}
	})).Get("/bestBidAsk", handler.NewBestBidAskHandler(orderbookSvc).ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.OrderbookRequest{CatalogType: constants.CatalogTypeMarketImbalanceIndex}
	})).Get("/marketImbalanceIndex", handler.NewMarketImbalanceIndexHandler(orderbookSvc).ServeHTTP)

	// Global orderbook: pipeline runs Bind → SetDefaults (coin=btc when empty) → Validate → Transform.
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.OrderbookRequest{CatalogType: constants.CatalogTypeGlobalBidAsk}
	})).Get("/globalBidAsk", handler.NewGlobalOrderbookHandler(globalOrderbookSvc, "globalBidAsk").ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.OrderbookRequest{CatalogType: constants.CatalogTypeGlobalBidAskRatio}
	})).Get("/globalBidAskRatio", handler.NewGlobalOrderbookHandler(globalOrderbookSvc, "globalBidAskRatio").ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.OrderbookRequest{CatalogType: constants.CatalogTypeGlobalBidAskDelta}
	})).Get("/globalBidAskDelta", handler.NewGlobalOrderbookHandler(globalOrderbookSvc, "globalBidAskDelta").ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.OrderbookRequest{CatalogType: constants.CatalogTypeGlobalBidAskRatioIncreaseDecrease}
	})).Get("/globalBidAskRatioIncreaseDecrease", handler.NewGlobalOrderbookHandler(globalOrderbookSvc, "globalBidAskRatioIncreaseDecrease").ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.OrderbookRequest{CatalogType: constants.CatalogTypeGlobalCombinedBook}
	})).Get("/globalCombinedBook", handler.NewGlobalOrderbookHandler(globalOrderbookSvc, "globalCombinedBook").ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.OrderbookRequest{CatalogType: constants.CatalogTypeGlobalBidsIncreaseDecrease}
	})).Get("/globalBidsIncreaseDecrease", handler.NewGlobalOrderbookHandler(globalOrderbookSvc, "globalBidsIncreaseDecrease").ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.OrderbookRequest{CatalogType: constants.CatalogTypeGlobalAsksIncreaseDecrease}
	})).Get("/globalAsksIncreaseDecrease", handler.NewGlobalOrderbookHandler(globalOrderbookSvc, "globalAsksIncreaseDecrease").ServeHTTP)
}
