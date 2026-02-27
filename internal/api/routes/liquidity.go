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

	liquidationH := handler.NewLiquidationHandler(liquidationSvc)

	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.LiquidationRequest{CatalogType: constants.CatalogTypeLiquidation}
	})).Get("/liquidation", liquidationH.ServeHTTP)
}
