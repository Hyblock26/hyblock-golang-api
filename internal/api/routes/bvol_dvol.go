package routes

import (
	"bitbucket.org/hyblock/go-api/internal/api/handler"
	"bitbucket.org/hyblock/go-api/internal/api/pipeline"
	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/internal/validator"
	"bitbucket.org/hyblock/go-api/pkg/constants"
	"github.com/go-chi/chi/v5"
)

// MountVolatility registers open interest routes under r.
func MountVolatility(r chi.Router, d *Deps) {
	svc := service.NewBvolDvolService(d.Mongo, d.Redis)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.VolatilityRequest{CatalogType: constants.CatalogTypeBvol}
	})).Get("/bvol", handler.NewBvolHandler(svc).ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.VolatilityRequest{CatalogType: constants.CatalogTypeDvol}
	})).Get("/dvol", handler.NewDvolHandler(svc).ServeHTTP)
}
