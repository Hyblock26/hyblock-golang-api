package routes

import (
	"bitbucket.org/hyblock/go-api/internal/api/handler"
	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/pkg/constants"
	"github.com/go-chi/chi/v5"
)

// TODO: markettype calculation
// TODO: catalog validation
// MountOrderflow registers orderflow indicator routes under r.
func MountOrderflow(r chi.Router, d *Deps) {
	cvdSvc := service.NewCVDService(d.Mongo, d.Redis)
	klinesSvc := service.NewKlinesService(d.Mongo, d.Redis)
	exchangePremiumSvc := service.NewExchangePremiumService(klinesSvc)
	botTrackerSvc := service.NewBotTrackerService(d.Mongo, d.Redis)
	tocSvc := service.NewTOCService(d.Mongo, d.Redis)
	limitMarketOrderSvc := service.NewLimitMarketOrderService(d.Mongo, d.Redis)
	slippageSvc := service.NewSlippageService(d.Mongo, d.Redis)
	previousLevelSvc := service.NewPreviousLevelService(d.Mongo, d.Redis)

	buyVolumeH := handler.NewBuyVolumeHandler(cvdSvc)
	sellVolumeH := handler.NewSellVolumeHandler(cvdSvc)
	volumeDeltaH := handler.NewVolumeDeltaHandler(cvdSvc)
	volumeRatioH := handler.NewVolumeRatioHandler(cvdSvc)
	anchoredCVDH := handler.NewAnchoredCVDHandler(cvdSvc)
	klinesH := handler.NewKlinesHandler(klinesSvc)
	exchangePremiumH := handler.NewExchangePremiumHandler(exchangePremiumSvc)
	botTrackerH := handler.NewBotTrackerHandler(botTrackerSvc)
	transferOfContractsH := handler.NewTransferOfContractsHandler(tocSvc)
	participationRatioH := handler.NewParticipationRatioHandler(tocSvc)
	marketOrderCountH := handler.NewLimitMarketOrderHandler(limitMarketOrderSvc, "marketOrderCount")
	marketOrderAverageSizeH := handler.NewLimitMarketOrderHandler(limitMarketOrderSvc, "marketOrderAverageSize")
	limitOrderCountH := handler.NewLimitMarketOrderHandler(limitMarketOrderSvc, "limitOrderCount")
	limitOrderAverageSizeH := handler.NewLimitMarketOrderHandler(limitMarketOrderSvc, "limitOrderAverageSize")
	buySellTradeCountRatioH := handler.NewLimitMarketOrderHandler(limitMarketOrderSvc, "buySellTradeCountRatio")
	limitOrderCountRatioH := handler.NewLimitMarketOrderHandler(limitMarketOrderSvc, "limitOrderCountRatio")
	marketOrderCountRatioH := handler.NewLimitMarketOrderHandler(limitMarketOrderSvc, "marketOrderCountRatio")
	slippageH := handler.NewSlippageHandler(slippageSvc)
	pdLevelsH := handler.NewPreviousLevelHandler(previousLevelSvc, constants.PreviousLevelTypeDay)
	pwLevelsH := handler.NewPreviousLevelHandler(previousLevelSvc, constants.PreviousLevelTypeWeek)
	pmLevelsH := handler.NewPreviousLevelHandler(previousLevelSvc, constants.PreviousLevelTypeMonth)

	r.Get("/buyVolume", buyVolumeH.ServeHTTP)
	r.Get("/sellVolume", sellVolumeH.ServeHTTP)
	r.Get("/volumeDelta", volumeDeltaH.ServeHTTP)
	r.Get("/volumeRatio", volumeRatioH.ServeHTTP)
	r.Get("/anchoredCVD", anchoredCVDH.ServeHTTP)
	r.Get("/klines", klinesH.ServeHTTP)
	r.Get("/exchangePremium", exchangePremiumH.ServeHTTP)
	r.Get("/botTracker", botTrackerH.ServeHTTP)
	r.Get("/slippage", slippageH.ServeHTTP)
	r.Get("/transferOfContracts", transferOfContractsH.ServeHTTP)
	r.Get("/participationRatio", participationRatioH.ServeHTTP)
	r.Get("/marketOrderCount", marketOrderCountH.ServeHTTP)
	r.Get("/marketOrderAverageSize", marketOrderAverageSizeH.ServeHTTP)
	r.Get("/limitOrderCount", limitOrderCountH.ServeHTTP)
	r.Get("/limitOrderAverageSize", limitOrderAverageSizeH.ServeHTTP)
	r.Get("/buySellTradeCountRatio", buySellTradeCountRatioH.ServeHTTP)
	r.Get("/limitOrderCountRatio", limitOrderCountRatioH.ServeHTTP)
	r.Get("/marketOrderCountRatio", marketOrderCountRatioH.ServeHTTP)
	r.Get("/pdLevels", pdLevelsH.ServeHTTP)
	r.Get("/pwLevels", pwLevelsH.ServeHTTP)
	r.Get("/pmLevels", pmLevelsH.ServeHTTP)
}
