package routes

import (
	"bitbucket.org/hyblock/go-api/internal/api/handler"
	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/pkg/constants"
	"github.com/go-chi/chi/v5"
)

// MountLongsShort registers Longs & Shorts indicator routes under r.
func MountLongsShort(r chi.Router, d *Deps) {
	topTraderSvc := service.NewTopTraderService(d.Mongo, d.Redis)
	globalAccountsSvc := service.NewGlobalAccountsService(d.Mongo, d.Redis)
	netLongShortSvc := service.NewNetLongShortService(d.Mongo, d.Redis)
	whaleRetailSvc := service.NewWhaleRetailService(d.Mongo, d.Redis)
	trueRetailSvc := service.NewTrueRetailService(d.Mongo, d.Redis)

	r.Get("/topTraderAccounts", handler.NewTopTraderAccountsHandler(topTraderSvc).ServeHTTP)
	r.Get("/topTraderPositions", handler.NewTopTraderPositionsHandler(topTraderSvc).ServeHTTP)
	r.Get("/anchoredTopTraderAccounts", handler.NewAnchoredTopTraderAccountsHandler(topTraderSvc).ServeHTTP)
	r.Get("/anchoredTopTraderPositions", handler.NewAnchoredTopTraderPositionsHandler(topTraderSvc).ServeHTTP)
	r.Get("/globalAccounts", handler.NewGlobalAccountsHandler(globalAccountsSvc).ServeHTTP)
	r.Get("/anchoredGlobalAccounts", handler.NewAnchoredGlobalAccountsHandler(globalAccountsSvc).ServeHTTP)
	r.Get("/netLongShort", handler.NewNetLongShortHandler(netLongShortSvc).ServeHTTP)
	r.Get("/netLongShortDelta", handler.NewNetLongShortDeltaHandler(netLongShortSvc).ServeHTTP)
	r.Get("/anchoredCLSD", handler.NewAnchoredCLSDHandler(netLongShortSvc).ServeHTTP)
	r.Get("/anchoredCLS", handler.NewAnchoredCLSHandler(netLongShortSvc).ServeHTTP)
	r.Get("/whaleRetailDelta", handler.NewWhaleRetailDeltaHandler(whaleRetailSvc).ServeHTTP)
	r.Get("/anchoredWhaleRetailDelta", handler.NewAnchoredWhaleRetailDeltaHandler(whaleRetailSvc).ServeHTTP)
	r.Get("/trueRetailLongShort", handler.NewTrueRetailLongShortHandler(trueRetailSvc).ServeHTTP)
	r.Get("/whalePositionDominance", handler.NewWhalePositionDominanceHandler(topTraderSvc, constants.CatalogTypeWhalePositionDominance).ServeHTTP)
	r.Get("/traderSentimentGap", handler.NewTraderSentimentGapHandler(topTraderSvc, trueRetailSvc, constants.CatalogTypeTraderSentimentGap).ServeHTTP)
}
