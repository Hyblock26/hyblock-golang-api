package routes

import (
	"bitbucket.org/hyblock/go-api/internal/api/handler"
	"bitbucket.org/hyblock/go-api/internal/api/pipeline"
	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/internal/validator"
	"bitbucket.org/hyblock/go-api/pkg/constants"
	"github.com/go-chi/chi/v5"
)

// MountLongsShort registers Longs & Shorts indicator routes under r. Pipeline runs Bind → Validate → SetDefaults → Transform; handlers read req.Params.
func MountLongsShort(r chi.Router, d *Deps) {
	topTraderSvc := service.NewTopTraderService(d.Mongo, d.Redis)
	globalAccountsSvc := service.NewGlobalAccountsService(d.Mongo, d.Redis)
	netLongShortSvc := service.NewNetLongShortService(d.Mongo, d.Redis)
	whaleRetailSvc := service.NewWhaleRetailService(d.Mongo, d.Redis)
	trueRetailSvc := service.NewTrueRetailService(d.Mongo, d.Redis)

	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.TopTraderRequest{CatalogType: constants.CatalogTypeTopTradersAcc}
	})).Get("/topTraderAccounts", handler.NewTopTraderAccountsHandler(topTraderSvc).ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.TopTraderRequest{CatalogType: constants.CatalogTypeTopTradersPos}
	})).Get("/topTraderPositions", handler.NewTopTraderPositionsHandler(topTraderSvc).ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.TopTraderRequest{CatalogType: constants.CatalogTypeAnchoredTopTradersAcc}
	})).Get("/anchoredTopTraderAccounts", handler.NewAnchoredTopTraderAccountsHandler(topTraderSvc).ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.TopTraderRequest{CatalogType: constants.CatalogTypeAnchoredTopTradersPos}
	})).Get("/anchoredTopTraderPositions", handler.NewAnchoredTopTraderPositionsHandler(topTraderSvc).ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.GlobalAccountRequest{CatalogType: constants.CatalogTypeGlobalAccounts}
	})).Get("/globalAccounts", handler.NewGlobalAccountsHandler(globalAccountsSvc).ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.AnchoredGlobalAccountRequest{CatalogType: constants.CatalogTypeAnchoredGlobalAccounts}
	})).Get("/anchoredGlobalAccounts", handler.NewAnchoredGlobalAccountsHandler(globalAccountsSvc).ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.NetLongShortRequest{CatalogType: constants.CatalogTypeGlobalNetLongShort}
	})).Get("/netLongShort", handler.NewNetLongShortHandler(netLongShortSvc).ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.NetLongShortRequest{CatalogType: constants.CatalogTypeGlobalNetLongShortDelta}
	})).Get("/netLongShortDelta", handler.NewNetLongShortDeltaHandler(netLongShortSvc).ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.AnchoredNetLongShortRequest{CatalogType: constants.CatalogTypeAnchoredCLSD}
	})).Get("/anchoredCLSD", handler.NewAnchoredCLSDHandler(netLongShortSvc).ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.AnchoredNetLongShortRequest{CatalogType: constants.CatalogTypeAnchoredCLS}
	})).Get("/anchoredCLS", handler.NewAnchoredCLSHandler(netLongShortSvc).ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.WhaleRetailRequest{CatalogType: constants.CatalogTypeWhaleRetail}
	})).Get("/whaleRetailDelta", handler.NewWhaleRetailDeltaHandler(whaleRetailSvc).ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.AnchoredWhaleRetailRequest{CatalogType: constants.CatalogTypeAnchoredWhaleRetailDelta}
	})).Get("/anchoredWhaleRetailDelta", handler.NewAnchoredWhaleRetailDeltaHandler(whaleRetailSvc).ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.TrueRetailRequest{CatalogType: constants.CatalogTypeTrueRetail}
	})).Get("/trueRetailLongShort", handler.NewTrueRetailLongShortHandler(trueRetailSvc).ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.TopTraderNoneNormalizeRequest{CatalogType: constants.CatalogTypeWhalePositionDominance}
	})).Get("/whalePositionDominance", handler.NewWhalePositionDominanceHandler(topTraderSvc).ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.TopTraderNoneNormalizeRequest{CatalogType: constants.CatalogTypeTraderSentimentGap}
	})).Get("/traderSentimentGap", handler.NewTraderSentimentGapHandler(topTraderSvc, trueRetailSvc).ServeHTTP)
}
