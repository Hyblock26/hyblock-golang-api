package routes

import (
	"bitbucket.org/hyblock/go-api/internal/api/handler"
	"bitbucket.org/hyblock/go-api/internal/api/service"
	"github.com/go-chi/chi/v5"
)

// MountSentiment registers sentiment indicator routes under r.
func MountSentiment(r chi.Router, d *Deps) {
	fearGreedSvc := service.NewFearGreedService(d.Mongo, d.Redis)
	userBotSvc := service.NewUserBotRatioService(d.Mongo, d.Redis)
	marginLendingSvc := service.NewMarginLendingRatioService(d.Mongo, d.Redis)

	r.Get("/fearAndGreed", handler.NewFearAndGreedHandler(fearGreedSvc).ServeHTTP)
	r.Get("/userBotRatio", handler.NewUserBotRatioHandler(userBotSvc).ServeHTTP)
	r.Get("/marginLendingRatio", handler.NewMarginLendingRatioHandler(marginLendingSvc).ServeHTTP)
}
