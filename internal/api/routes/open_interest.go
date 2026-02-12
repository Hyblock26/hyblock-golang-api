package routes

import (
	"bitbucket.org/hyblock/go-api/internal/api/handler"
	"bitbucket.org/hyblock/go-api/internal/api/service"
	"github.com/go-chi/chi/v5"
)

// MountOpenInterest registers open interest routes under r.
func MountOpenInterest(r chi.Router, d *Deps) {
	svc := service.NewOpenInterestService(d.Mongo, d.Redis)
	r.Get("/openInterest", handler.NewOpenInterestHandler(svc).ServeHTTP)
	r.Get("/openInterestDelta", handler.NewOpenInterestDeltaHandler(svc).ServeHTTP)
	r.Get("/anchoredOIDelta", handler.NewAnchoredOIDeltaHandler(svc).ServeHTTP)
}
