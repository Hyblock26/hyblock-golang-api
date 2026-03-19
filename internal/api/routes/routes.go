package routes

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	httpSwagger "github.com/swaggo/http-swagger"
)

func Mount(r chi.Router, d *Deps) {
	r.Route("/professional-api", func(r chi.Router) {
		r.Mount("/swagger", httpSwagger.Handler(
			httpSwagger.URL("/professional-api/swagger/doc.json"),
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
			MountVolatility(r, d)
			MountSentiment(r, d)
			MountLiquidity(r, d)
			MountLiquidationHeatmap(r, d)
			MountLiquidationLevelTV(r, d)
		})
	})
}
