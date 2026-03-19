package routes

import (
	"bitbucket.org/hyblock/go-api/internal/api/handler"
	"bitbucket.org/hyblock/go-api/internal/api/pipeline"
	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/internal/validator"
	"bitbucket.org/hyblock/go-api/pkg/constants"
	"github.com/go-chi/chi/v5"
)

// MountLiquidationLevelTV registers funding rate routes under r. Pipeline runs Bind → Validate → SetDefaults → Transform; handler reads req.Params.
func MountLiquidationLevelTV(r chi.Router, d *Deps) {
	svc := service.NewLiquidationLevelTVService(d.Mongo, d.Redis)
	h := handler.NewLiquidationLevelTVHandler(svc)

	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.LiquidationLevelTVRequest{CatalogType: constants.CatalogTypeLiquidationLevelTV}
	})).Get("/liquidationLevelsTV", h.ServeHTTP)
}
