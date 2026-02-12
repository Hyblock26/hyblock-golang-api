package routes

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	httpSwagger "github.com/swaggo/http-swagger"
)

// Mount registers all v2 API route groups onto r.
func Mount(r chi.Router, d *Deps) {
	r.Mount("/swagger", httpSwagger.Handler(
		httpSwagger.URL("/swagger/doc.json"),
	))

	r.Get("/v2/ping", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("success"))
	})

	r.Route("/v2", func(r chi.Router) {
		MountCatalog(r, d)
		MountFundingRate(r, d)
		MountOrderflow(r, d)
		MountOrderbook(r, d)
		MountLongsShort(r, d)
		MountOpenInterest(r, d)
		MountLiquidity(r, d)
		MountProfilesTool(r, d)
		MountPositionHeatmap(r, d)
		MountSentiment(r, d)
	})
}
