package routes

import (
	"bitbucket.org/hyblock/go-api/internal/api/handler"
	"bitbucket.org/hyblock/go-api/internal/api/service"
	"github.com/go-chi/chi/v5"
)

// MountFundingRate registers funding rate routes under r. Creates service and handler from Deps.
func MountFundingRate(r chi.Router, d *Deps) {
	svc := service.NewFundingRateService(d.Mongo, d.Redis)
	h := handler.NewFundingRateHandler(svc)
	r.Get("/fundingRate", h.ServeHTTP)
}
