package routes

import (
	"bitbucket.org/hyblock/go-api/internal/api/handler"
	"bitbucket.org/hyblock/go-api/internal/api/pipeline"
	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/internal/validator"
	"bitbucket.org/hyblock/go-api/pkg/constants"
	"github.com/go-chi/chi/v5"
)

// MountSentiment registers sentiment routes under r. Pipeline runs Bind → Validate → SetDefaults → Transform; handler reads req.Params.
func MountSentiment(r chi.Router, d *Deps) {
	marginLendingSvc := service.NewMarginLendingRatioService(d.Mongo, d.Redis)
	fearGreedSvc := service.NewFearAndGreedService(d.Mongo, d.Redis)
	userBotRatioSvc := service.NewUserBotRatioService(d.Mongo, d.Redis)
	stableCoinPremiumSvc := service.NewStableCoinPremiumService(d.Mongo, d.Redis)
	leaderboardNotionalSvc := service.NewLeaderboardService(d.Mongo, d.Redis, "notional")
	leaderboardRoeSvc := service.NewLeaderboardService(d.Mongo, d.Redis, "roe")
	wbtcMintBurnSvc := service.NewWbtcMintBurnService(d.Mongo, d.Redis)

	marginLengingH := handler.NewMarginLendingRatioHandler(marginLendingSvc)
	fearGreedH := handler.NewFearAndGreedHandler(fearGreedSvc)
	userBotRatioH := handler.NewUserBotRatioHandler(userBotRatioSvc)
	stableCoinPremiumH := handler.NewStableCoinPremiumHandler(stableCoinPremiumSvc)
	leaderboardNotionalH := handler.NewLeaderboardHandler(leaderboardNotionalSvc)
	leaderboardRoeH := handler.NewLeaderboardHandler(leaderboardRoeSvc)
	wbtcMintBurnH := handler.NewWbtcMintBurnHandler(wbtcMintBurnSvc)

	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.MarginLendingRatioRequest{CatalogType: constants.CatalogTypeMarginLendingRatio}
	})).Get("/marginLendingRatio", marginLengingH.ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.FearAndGreedRequest{CatalogType: constants.CatalogTypeFearAndGreed}
	})).Get("/fearAndGreed", fearGreedH.ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.UserBotRatioRequest{CatalogType: constants.CatalogTypeUserBotRatio}
	})).Get("/userBotRatio", userBotRatioH.ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.StableCoinPremiumRequest{CatalogType: constants.CatalogTypeStableCoinPremium}
	})).Get("/stablecoinPremiumP2P", stableCoinPremiumH.ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.LeaderboardRequest{CatalogType: constants.CatalogTypeLeaderboardNotional}
	})).Get("/leaderboardNotionalProfit", leaderboardNotionalH.ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.LeaderboardRequest{CatalogType: constants.CatalogTypeLeaderboardROE}
	})).Get("/leaderboardROEProfit", leaderboardRoeH.ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.WBTCRequest{CatalogType: constants.CatalogTypeWbtc}
	})).Get("/wbtcMintBurn", wbtcMintBurnH.ServeHTTP)
}
