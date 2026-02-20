package routes

import (
	"bitbucket.org/hyblock/go-api/internal/api/handler"
	"bitbucket.org/hyblock/go-api/internal/api/pipeline"
	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/internal/validator"
	"bitbucket.org/hyblock/go-api/pkg/constants"
	"github.com/go-chi/chi/v5"
)

// MountFundingRate registers funding rate routes under r. Pipeline runs Bind → Validate → SetDefaults → Transform; handler reads req.Params.
func MountFundingRate(r chi.Router, d *Deps) {
	svc := service.NewFundingRateService(d.Mongo, d.Redis)
	h := handler.NewFundingRateHandler(svc)

	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.FundingRateRequest{CatalogType: constants.CatalogTypeFundingRate}
	})).Get("/fundingRate", h.ServeHTTP)
}
