package routes

import (
	"bitbucket.org/hyblock/go-api/internal/api/handler"
	"bitbucket.org/hyblock/go-api/internal/api/pipeline"
	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/internal/validator"
	"bitbucket.org/hyblock/go-api/pkg/constants"
	"github.com/go-chi/chi/v5"
)

// MountLiquidity registers liquidity routes under r. Pipeline runs Bind → Validate → SetDefaults → Transform; handler reads req.Params.
func MountLiquidity(r chi.Router, d *Deps) {
	liquidationSvc := service.NewLiquidationService(d.Mongo, d.Redis)
	avgLvgSvc := service.NewAverageLeverageUsedService(d.Mongo, d.Redis, constants.CatalogTypeAvgLvgUsed)
	avgLvgDeltaSvc := service.NewAverageLeverageUsedService(d.Mongo, d.Redis, constants.CatalogTypeAvgLvgDelta)
	topTraderMarginUsedSvc := service.NewAverageLeverageUsedService(d.Mongo, d.Redis, constants.CatalogTypeTopTraderMarginUsed)
	topTraderMarginUsedDeltaSvc := service.NewAverageLeverageUsedService(d.Mongo, d.Redis, constants.CatalogTypeMarginUsedDelta)
	liqLevelCountSvc := service.NewLiqLevelCountSizeService(d.Mongo, d.Redis)
	liqLevelSizeSvc := service.NewLiqLevelCountSizeService(d.Mongo, d.Redis)
	anchoredLiqLevelCountSvc := service.NewLiqLevelCountSizeService(d.Mongo, d.Redis)
	anchoredLiqLevelSizeSvc := service.NewLiqLevelCountSizeService(d.Mongo, d.Redis)

	liquidationH := handler.NewLiquidationHandler(liquidationSvc)
	avgLvgUsedH := handler.NewAverageLeverageUsedHandler(avgLvgSvc)
	avgLvgDeltaH := handler.NewAverageLeverageDeltaHandler(avgLvgDeltaSvc)
	topTraderMarginUsedH := handler.NewTopTraderMarginUsedHandler(topTraderMarginUsedSvc)
	topTraderMarginUsedDeltaH := handler.NewTopTraderMarginUsedDeltaHandler(topTraderMarginUsedDeltaSvc)
	liqLevelCountH := handler.NewLiqLevelCountHandler(liqLevelCountSvc)
	liqLevelSizeH := handler.NewLiqLevelSizeHandler(liqLevelSizeSvc)
	anchoredLiqLevelCountH := handler.NewAnchoredLiqLevelCountHandler(anchoredLiqLevelCountSvc)
	anchoredLiqLevelSizeH := handler.NewAnchoredLiqLevelSizeHandler(anchoredLiqLevelSizeSvc)
	// Note: order of routes matters for correct pipeline execution since they share the same service and thus same CatalogType in validator.
	// If a new route is added that uses the same service, add it here and ensure its CatalogType is handled in the service's Get method.

	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.LiquidationRequest{CatalogType: constants.CatalogTypeLiquidation}
	})).Get("/liquidation", liquidationH.ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.AvgLvgRequest{CatalogType: constants.CatalogTypeAvgLvgUsed}
	})).Get("/averageLeverageUsed", avgLvgUsedH.ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.AvgLvgRequest{CatalogType: constants.CatalogTypeAvgLvgDelta}
	})).Get("/averageLeverageDelta", avgLvgDeltaH.ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.AvgLvgRequest{CatalogType: constants.CatalogTypeTopTraderMarginUsed}
	})).Get("/topTraderMarginUsed", topTraderMarginUsedH.ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.AvgLvgRequest{CatalogType: constants.CatalogTypeMarginUsedDelta}
	})).Get("/topTraderMarginUsedDelta", topTraderMarginUsedDeltaH.ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.LiqLevelCountSizeRequest{CatalogType: constants.CatalogTypeLiqLevelCount}
	})).Get("/liqLevelsCount", liqLevelCountH.ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.LiqLevelCountSizeRequest{CatalogType: constants.CatalogTypeLiqLevelSize}
	})).Get("/liqLevelsSize", liqLevelSizeH.ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.AnchoredLiqLevelCountSizeRequest{CatalogType: constants.CatalogTypeAnchoredLiqLevelCount}
	})).Get("/anchoredLiqLevelsCount", anchoredLiqLevelCountH.ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.AnchoredLiqLevelCountSizeRequest{CatalogType: constants.CatalogTypeAnchoredLiqLevelSize}
	})).Get("/anchoredLiqLevelsSize", anchoredLiqLevelSizeH.ServeHTTP)
}
