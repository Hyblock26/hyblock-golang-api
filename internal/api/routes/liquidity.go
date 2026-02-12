package routes

import (
	"bitbucket.org/hyblock/go-api/internal/api/handler"
	"bitbucket.org/hyblock/go-api/internal/api/service"
	"github.com/go-chi/chi/v5"
)

// MountLiquidity registers liquidity routes under r (liquidation, liqLevelsCount, liqLevelsSize).
func MountLiquidity(r chi.Router, d *Deps) {
	liqSvc := service.NewLiquidationService(d.Mongo, d.Redis)
	liqLevelsSvc := service.NewLiqLevelsService(d.Mongo)
	r.Get("/liquidation", handler.NewLiquidationHandler(liqSvc).ServeHTTP)
	r.Get("/liqLevelsCount", handler.NewLiqLevelsCountHandler(liqLevelsSvc).ServeHTTP)
	r.Get("/liqLevelsSize", handler.NewLiqLevelsSizeHandler(liqLevelsSvc).ServeHTTP)
	r.Get("/anchoredLiqLevelsCount", handler.NewAnchoredLiqLevelsCountHandler(liqLevelsSvc).ServeHTTP)
	r.Get("/anchoredLiqLevelsSize", handler.NewAnchoredLiqLevelsSizeHandler(liqLevelsSvc).ServeHTTP)
}
