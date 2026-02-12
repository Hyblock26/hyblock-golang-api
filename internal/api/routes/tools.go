package routes

import (
	"bitbucket.org/hyblock/go-api/internal/api/handler"
	"bitbucket.org/hyblock/go-api/internal/api/service"
	"github.com/go-chi/chi/v5"
)

// MountProfilesTool registers GET /v2/profilesTool (proxy to products API).
func MountProfilesTool(r chi.Router, d *Deps) {
	svc := service.NewProfilesToolService(d.ProductsBaseURL)
	r.Get("/profilesTool", handler.NewProfilesToolHandler(svc).ServeHTTP)
}

// MountPositionHeatmap registers GET /v2/positionHeatmap (proxy to products API).
func MountPositionHeatmap(r chi.Router, d *Deps) {
	svc := service.NewPositionHeatmapService(d.ProductsBaseURL)
	r.Get("/positionHeatmap", handler.NewPositionHeatmapHandler(svc).ServeHTTP)
}
