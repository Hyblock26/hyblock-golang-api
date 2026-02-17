package routes

import (
	"bitbucket.org/hyblock/go-api/internal/api/handler"
	"bitbucket.org/hyblock/go-api/internal/api/pipeline"
	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/internal/validator"
	"bitbucket.org/hyblock/go-api/pkg/constants"
	"github.com/go-chi/chi/v5"
)

// MountOpenInterest registers open interest routes under r.
func MountOpenInterest(r chi.Router, d *Deps) {
	svc := service.NewOpenInterestService(d.Mongo, d.Redis)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.OpenInterestRequest{CatalogType: constants.CatalogTypeGlobalOpenInterest}
	})).Get("/openInterest", handler.NewOpenInterestHandler(svc).ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.OpenInterestDeltaRequest{CatalogType: constants.CatalogTypeOpenInterestDelta}
	})).Get("/openInterestDelta", handler.NewOpenInterestDeltaHandler(svc).ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.AnchoredOIDeltaRequest{CatalogType: constants.CatalogTypeAnchoredOpenInterest}
	})).Get("/anchoredOIDelta", handler.NewAnchoredOIDeltaHandler(svc).ServeHTTP)
}
