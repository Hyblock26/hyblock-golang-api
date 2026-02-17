package routes

import (
	"bitbucket.org/hyblock/go-api/internal/api/handler"
	"bitbucket.org/hyblock/go-api/internal/api/pipeline"
	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/internal/validator"
	"bitbucket.org/hyblock/go-api/pkg/constants"
	"github.com/go-chi/chi/v5"
)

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

	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.OrderflowVolumeRequest{CatalogType: constants.CatalogTypeBuyVolume}
	})).Get("/buyVolume", buyVolumeH.ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.OrderflowVolumeRequest{CatalogType: constants.CatalogTypeSellVolume}
	})).Get("/sellVolume", sellVolumeH.ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.VolumeDeltaRequest{OrderflowVolumeRequest: validator.OrderflowVolumeRequest{CatalogType: constants.CatalogTypeVolumeDelta}}
	})).Get("/volumeDelta", volumeDeltaH.ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.OrderflowVolumeRequest{CatalogType: constants.CatalogTypeVolumeRatio}
	})).Get("/volumeRatio", volumeRatioH.ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.AnchoredCVDRequest{CatalogType: constants.CatalogTypeAnchoredCVD}
	})).Get("/anchoredCVD", anchoredCVDH.ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.KlinesRequest{}
	})).Get("/klines", klinesH.ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.ExchangePremiumRequest{CatalogType: constants.CatalogTypeExchangePremium}
	})).Get("/exchangePremium", exchangePremiumH.ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.OrderflowNoBucketRequest{CatalogType: constants.CatalogTypeBotTracker}
	})).Get("/botTracker", botTrackerH.ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.SlippageRequest{OrderflowNoBucketRequest: validator.OrderflowNoBucketRequest{CatalogType: constants.CatalogTypeSlippage}}
	})).Get("/slippage", slippageH.ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.OrderflowNoBucketRequest{CatalogType: constants.CatalogTypeTOC}
	})).Get("/transferOfContracts", transferOfContractsH.ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.OrderflowNoBucketRequest{CatalogType: constants.CatalogTypeParticipationRatio}
	})).Get("/participationRatio", participationRatioH.ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.OrderflowVolumeRequest{CatalogType: constants.CatalogTypeMarketOrderCount}
	})).Get("/marketOrderCount", marketOrderCountH.ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.OrderflowVolumeRequest{CatalogType: constants.CatalogTypeMarketOrderAverageSize}
	})).Get("/marketOrderAverageSize", marketOrderAverageSizeH.ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.OrderflowVolumeRequest{CatalogType: constants.CatalogTypeLimitOrderCount}
	})).Get("/limitOrderCount", limitOrderCountH.ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.OrderflowVolumeRequest{CatalogType: constants.CatalogTypeLimitOrderAverageSize}
	})).Get("/limitOrderAverageSize", limitOrderAverageSizeH.ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.OrderflowVolumeRequest{CatalogType: constants.CatalogTypeBuySellTradeCountRatio}
	})).Get("/buySellTradeCountRatio", buySellTradeCountRatioH.ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.OrderflowVolumeRequest{CatalogType: constants.CatalogTypeLimitOrderCountRatio}
	})).Get("/limitOrderCountRatio", limitOrderCountRatioH.ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.OrderflowVolumeRequest{CatalogType: constants.CatalogTypeMarketOrderCountRatio}
	})).Get("/marketOrderCountRatio", marketOrderCountRatioH.ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.PreviousLevelRequest{CatalogType: constants.CatalogTypePreviousDayLevels}
	})).Get("/pdLevels", pdLevelsH.ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.PreviousLevelRequest{CatalogType: constants.CatalogTypePreviousWeekLevels}
	})).Get("/pwLevels", pwLevelsH.ServeHTTP)
	r.With(pipeline.RequestMiddleware(func() interface{} {
		return &validator.PreviousLevelRequest{CatalogType: constants.CatalogTypePreviousMonthLevels}
	})).Get("/pmLevels", pmLevelsH.ServeHTTP)
}
