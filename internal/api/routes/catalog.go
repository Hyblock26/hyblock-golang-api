package routes

import (
	"bitbucket.org/hyblock/go-api/internal/api/handler"
	"github.com/go-chi/chi/v5"
)

// MountCatalog mounts GET /v2/catalog (catalog of supported exchanges and coins).
func MountCatalog(r chi.Router, _ *Deps) {
	h := handler.NewCatalogHandler()
	r.Get("/catalog", h.ServeHTTP)
}
