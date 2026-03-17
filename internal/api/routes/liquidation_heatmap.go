package routes

import (
	"bitbucket.org/hyblock/go-api/internal/api/handler"
	"bitbucket.org/hyblock/go-api/internal/api/pipeline"
	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/internal/validator"
	"bitbucket.org/hyblock/go-api/pkg/constants"
	"github.com/go-chi/chi/v5"
)

// MountLiquidationHeatmap registers liquidation heatmap routes under r. Pipeline runs Bind → Validate → SetDefaults → Transform; handler reads req.Params.
func MountLiquidationHeatmap(r chi.Router, d *Deps) {
	svc := service.NewLiquidationHeatmapService(d.Mongo, d.Redis)
	h := handler.NewLiquidationHeatmapHandler(svc)

	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.LiquidationHeatmapRequest{CatalogType: constants.CatalogTypeLiquidationHeatmap}
	})).Get("/liquidationHeatmap", h.ServeHTTP)
}
