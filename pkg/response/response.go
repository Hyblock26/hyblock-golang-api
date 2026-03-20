package response

import (
	"encoding/json"
	"net/http"
)

// ErrorDetail matches Python exception_helper detail shape.
type ErrorDetail struct {
	ErrorCode string `json:"error_code"`
	Message   string `json:"message"`
}

// ErrorResponse is the JSON body for error responses.
type ErrorResponse struct {
	Detail ErrorDetail `json:"detail"`
}

// FundingRateRow matches one row of funding rate data.
type FundingRateRow struct {
	OpenDate              int      `json:"openDate"`
	FundingRate           *float64 `json:"fundingRate"`
	IndicativeFundingRate *float64 `json:"indicativeFundingRate"`
}

// FundingRateResponse matches Python FundingRateResponse.
type FundingRateResponse struct {
	Data     []FundingRateRow `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// BuyVolumeRow is one row for buy volume response.
type BuyVolumeRow struct {
	OpenDate  int      `json:"openDate"`
	BuyVolume *float64 `json:"buyVolume"`
}

// BuyVolumeResponse matches Python buy volume response shape.
type BuyVolumeResponse struct {
	Data     []BuyVolumeRow `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// SellVolumeRow is one row for sell volume response.
type SellVolumeRow struct {
	OpenDate   int      `json:"openDate"`
	SellVolume *float64 `json:"sellVolume"`
}

// SellVolumeResponse matches Python sell volume response shape.
type SellVolumeResponse struct {
	Data     []SellVolumeRow `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// VolumeDeltaRow is one row for volumeDelta response.
type VolumeDeltaRow struct {
	OpenDate    int     `json:"openDate"`
	VolumeDelta float64 `json:"volumeDelta"`
}

// VolumeDeltaResponse matches Python VolumeDeltaResponse.
type VolumeDeltaResponse struct {
	Data     []VolumeDeltaRow `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// VolumeRatioRow is one row for volumeRatio response.
type VolumeRatioRow struct {
	OpenDate    int     `json:"openDate"`
	VolumeRatio float64 `json:"volumeRatio"`
}

// VolumeRatioResponse matches Python VolumeRatioResponse.
type VolumeRatioResponse struct {
	Data     []VolumeRatioRow `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// AnchoredCVDRow is one row for anchoredCVD response.
type AnchoredCVDRow struct {
	OpenDate        int     `json:"openDate"`
	CumulativeDelta float64 `json:"cumulativeDelta"`
}

// AnchoredCVDResponse matches Python AnchoredCVDResponse.
type AnchoredCVDResponse struct {
	Data     []AnchoredCVDRow `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// KlinesRow is one row for klines response (OHLC).
type KlinesRow struct {
	OpenDate int      `json:"openDate"`
	Open     *float64 `json:"open"`
	Close    *float64 `json:"close"`
	High     *float64 `json:"high"`
	Low      *float64 `json:"low"`
}

// KlinesResponse matches Python KlinesResponse.
type KlinesResponse struct {
	Data     []KlinesRow `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// ExchangePremiumRow is one row for exchangePremium response (premium OHLC).
type ExchangePremiumRow struct {
	OpenDate int      `json:"openDate"`
	Open     *float64 `json:"open"`
	Close    *float64 `json:"close"`
	High     *float64 `json:"high"`
	Low      *float64 `json:"low"`
}

// ExchangePremiumResponse matches Python ExchangePremiumResponse.
type ExchangePremiumResponse struct {
	Data     []ExchangePremiumRow `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// OpenInterestRowResp is one row for openInterest (OHLC).
type OpenInterestRowResp struct {
	OpenDate int      `json:"openDate"`
	Open     *float64 `json:"open"`
	Low      *float64 `json:"low"`
	High     *float64 `json:"high"`
	Close    *float64 `json:"close"`
}

// OpenInterestResponse matches Python OpenInterestResponse.
type OpenInterestResponse struct {
	Data     []OpenInterestRowResp `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// OpenInterestDeltaRowResp is one row for openInterestDelta.
type OpenInterestDeltaRowResp struct {
	OpenDate          int     `json:"openDate"`
	OpenInterestDelta float64 `json:"openInterestDelta"`
}

// OpenInterestDeltaResponse matches Python OpenInterestDeltaResponse.
type OpenInterestDeltaResponse struct {
	Data     []OpenInterestDeltaRowResp `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// AnchoredOIDeltaRowResp is one row for anchoredOIDelta.
type AnchoredOIDeltaRowResp struct {
	OpenDate          int     `json:"openDate"`
	CumulativeOIDelta float64 `json:"cumulativeOIDelta"`
}

// AnchoredOIDeltaResponse matches Python AnchoredOIDeltaResponse.
type AnchoredOIDeltaResponse struct {
	Data     []AnchoredOIDeltaRowResp `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// BotTrackerRow is one row for botTracker response.
type BotTrackerRow struct {
	OpenDate int      `json:"openDate"`
	Total    *float64 `json:"total"`
	Buy      *float64 `json:"buy"`
	Sell     *float64 `json:"sell"`
	Delta    *float64 `json:"delta"`
}

// BotTrackerResponse matches Python BotTrackerResponse.
type BotTrackerResponse struct {
	Data     []BotTrackerRow `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// TransferOfContractsRow is one row for transferOfContracts response.
type TransferOfContractsRow struct {
	OpenDate            int      `json:"openDate"`
	TransferOfContracts *float64 `json:"transferOfContracts"`
}

// TransferOfContractsResponse matches Python TransferOfContractsResponse.
type TransferOfContractsResponse struct {
	Data     []TransferOfContractsRow `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// ParticipationRatioRow is one row for participationRatio response.
type ParticipationRatioRow struct {
	OpenDate           int      `json:"openDate"`
	ParticipationRatio *float64 `json:"participationRatio"`
}

// ParticipationRatioResponse matches Python ParticipationRatioResponse.
type ParticipationRatioResponse struct {
	Data     []ParticipationRatioRow `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// LimitMarketOrderRow is one row for marketOrderCount, limitOrderCount, *AverageSize (buy, sell, total, delta).
type LimitMarketOrderRow struct {
	OpenDate int      `json:"openDate"`
	Buy      *float64 `json:"buy"`
	Sell     *float64 `json:"sell"`
	Total    *float64 `json:"total"`
	Delta    *float64 `json:"delta"`
}

// LimitMarketOrderResponse matches Python LimitMarketOrderResponse.
type LimitMarketOrderResponse struct {
	Data     []LimitMarketOrderRow `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// BuySellTradeCountRatioRow is one row for buySellTradeCountRatio response.
type BuySellTradeCountRatioRow struct {
	OpenDate               int     `json:"openDate"`
	BuySellTradeCountRatio float64 `json:"buySellTradeCountRatio"`
}

// BuySellTradeCountRatioResponse matches Python BuySellTradeCountRatioResponse.
type BuySellTradeCountRatioResponse struct {
	Data     []BuySellTradeCountRatioRow `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// LimitOrderCountRatioRow is one row for limitOrderCountRatio response.
type LimitOrderCountRatioRow struct {
	OpenDate             int     `json:"openDate"`
	LimitOrderCountRatio float64 `json:"limitOrderCountRatio"`
}

// LimitOrderCountRatioResponse matches Python LimitOrderCountRatioResponse.
type LimitOrderCountRatioResponse struct {
	Data     []LimitOrderCountRatioRow `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// MarketOrderCountRatioRow is one row for marketOrderCountRatio response.
type MarketOrderCountRatioRow struct {
	OpenDate              int     `json:"openDate"`
	MarketOrderCountRatio float64 `json:"marketOrderCountRatio"`
}

// MarketOrderCountRatioResponse matches Python MarketOrderCountRatioResponse.
type MarketOrderCountRatioResponse struct {
	Data     []MarketOrderCountRatioRow `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// SlippageRow is one row for slippage response (high, max, total).
type SlippageRow struct {
	OpenDate int      `json:"openDate"`
	High     *float64 `json:"high"`
	Max      *float64 `json:"max"`
	Total    *float64 `json:"total"`
}

// SlippageResponse matches Python SlippageResponse.
type SlippageResponse struct {
	Data     []SlippageRow `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// PreviousLevelRow is one row for pdLevels/pwLevels/pmLevels (open, high, low, eq).
type PreviousLevelRow struct {
	OpenDate int     `json:"openDate"`
	Open     float64 `json:"open"`
	High     float64 `json:"high"`
	Low      float64 `json:"low"`
	Eq       float64 `json:"eq"`
}

// PreviousLevelResponse matches Python PreviousLevelResponse.
type PreviousLevelResponse struct {
	Data     []PreviousLevelRow `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// Orderbook response types (per-coin and global).

// BidAskResponseRow is one row for bidAsk (openDate, bid, ask).
type BidAskResponseRow struct {
	OpenDate int      `json:"openDate"`
	Bid      *float64 `json:"bid"`
	Ask      *float64 `json:"ask"`
}

// BidAskResponse matches Python BidAskResponse.
type BidAskResponse struct {
	Data     []BidAskResponseRow `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// BidAskRatioResponseRow is one row for bidAskRatio.
type BidAskRatioResponseRow struct {
	OpenDate    int     `json:"openDate"`
	BidAskRatio float64 `json:"bidAskRatio"`
}

// BidAskRatioResponseOB matches Python BidAskRatioResponse (orderbook).
type BidAskRatioResponseOB struct {
	Data     []BidAskRatioResponseRow `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// BidAskDeltaResponseRow is one row for bidAskDelta.
type BidAskDeltaResponseRow struct {
	OpenDate    int     `json:"openDate"`
	BidAskDelta float64 `json:"bidAskDelta"`
}

// BidAskDeltaResponseOB matches Python BidAskDeltaResponse.
type BidAskDeltaResponseOB struct {
	Data     []BidAskDeltaResponseRow `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// BidAskRatioDiffResponseRow is one row for bidAskRatioDiff.
type BidAskRatioDiffResponseRow struct {
	OpenDate        int     `json:"openDate"`
	BidAskRatioDiff float64 `json:"bidAskRatioDiff"`
}

// BidAskRatioDiffResponseOB matches Python BidAskRatioDiffResponse.
type BidAskRatioDiffResponseOB struct {
	Data     []BidAskRatioDiffResponseRow `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// CombinedBookResponseRow is one row for combinedBook.
type CombinedBookResponseRow struct {
	OpenDate     int     `json:"openDate"`
	CombinedBook float64 `json:"combinedBook"`
}

// CombinedBookResponseOB matches Python CombinedBookResponse.
type CombinedBookResponseOB struct {
	Data     []CombinedBookResponseRow `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// BidsIncreaseDecreaseResponseRow is one row for bidsIncreaseDecrease.
type BidsIncreaseDecreaseResponseRow struct {
	OpenDate             int     `json:"openDate"`
	BidsIncreaseDecrease float64 `json:"bidsIncreaseDecrease"`
}

// BidsIncreaseDecreaseResponseOB matches Python BidsIncreaseDecreaseResponse.
type BidsIncreaseDecreaseResponseOB struct {
	Data     []BidsIncreaseDecreaseResponseRow `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// AsksIncreaseDecreaseResponseRow is one row for asksIncreaseDecrease.
type AsksIncreaseDecreaseResponseRow struct {
	OpenDate             int     `json:"openDate"`
	AsksIncreaseDecrease float64 `json:"asksIncreaseDecrease"`
}

// AsksIncreaseDecreaseResponseOB matches Python AsksIncreaseDecreaseResponse.
type AsksIncreaseDecreaseResponseOB struct {
	Data     []AsksIncreaseDecreaseResponseRow `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// BidsAskSpreadResponseRow is one row for bidsAskSpread (max, avgSpread).
type BidsAskSpreadResponseRow struct {
	OpenDate  int     `json:"openDate"`
	Max       float64 `json:"max"`
	AvgSpread float64 `json:"avgSpread"`
}

// BidsAskSpreadResponseOB matches Python BidsAskSpreadResponse.
type BidsAskSpreadResponseOB struct {
	Data     []BidsAskSpreadResponseRow `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// BestBidAskResponseRow is one row for bestBidAsk.
type BestBidAskResponseRow struct {
	OpenDate int     `json:"openDate"`
	BestBid  float64 `json:"bestBid"`
	BestAsk  float64 `json:"bestAsk"`
}

// BestBidAskResponseOB matches Python BestBidAskResponse.
type BestBidAskResponseOB struct {
	Data     []BestBidAskResponseRow `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// Global orderbook response types.

// GlobalBidAskResponseRow is one row for globalBidAsk.
type GlobalBidAskResponseRow struct {
	OpenDate  int      `json:"openDate"`
	GlobalBid *float64 `json:"globalBid"`
	GlobalAsk *float64 `json:"globalAsk"`
}

// GlobalBidAskResponse matches Python GlobalBidAskResponse.
type GlobalBidAskResponse struct {
	Data     []GlobalBidAskResponseRow `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// GlobalBidAskRatioResponseRow is one row for globalBidAskRatio.
type GlobalBidAskRatioResponseRow struct {
	OpenDate          int     `json:"openDate"`
	GlobalBidAskRatio float64 `json:"globalBidAskRatio"`
}

// GlobalBidAskRatioResponse matches Python GlobalBidAskRatioResponse.
type GlobalBidAskRatioResponse struct {
	Data     []GlobalBidAskRatioResponseRow `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// GlobalBidAskDeltaResponseRow is one row for globalBidAskDelta.
type GlobalBidAskDeltaResponseRow struct {
	OpenDate          int     `json:"openDate"`
	GlobalBidAskDelta float64 `json:"globalBidAskDelta"`
}

// GlobalBidAskDeltaResponse matches Python GlobalBidAskDeltaResponse.
type GlobalBidAskDeltaResponse struct {
	Data     []GlobalBidAskDeltaResponseRow `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// GlobalBidAskRatioIncreaseDecreaseResponseRow is one row for globalBidAskRatioIncreaseDecrease.
type GlobalBidAskRatioIncreaseDecreaseResponseRow struct {
	OpenDate                          int     `json:"openDate"`
	GlobalBidAskRatioIncreaseDecrease float64 `json:"globalBidAskRatioIncreaseDecrease"`
}

// GlobalBidAskRatioIncreaseDecreaseResponse matches Python response.
type GlobalBidAskRatioIncreaseDecreaseResponse struct {
	Data     []GlobalBidAskRatioIncreaseDecreaseResponseRow `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// GlobalCombinedBookResponseRow is one row for globalCombinedBook.
type GlobalCombinedBookResponseRow struct {
	OpenDate           int     `json:"openDate"`
	GlobalCombinedBook float64 `json:"globalCombinedBook"`
}

// GlobalCombinedBookResponse matches Python GlobalCombinedBookResponse.
type GlobalCombinedBookResponse struct {
	Data     []GlobalCombinedBookResponseRow `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// GlobalBidsIncreaseDecreaseResponseRow is one row for globalBidsIncreaseDecrease.
type GlobalBidsIncreaseDecreaseResponseRow struct {
	OpenDate                   int     `json:"openDate"`
	GlobalBidsIncreaseDecrease float64 `json:"globalBidsIncreaseDecrease"`
}

// GlobalBidsIncreaseDecreaseResponse matches Python response.
type GlobalBidsIncreaseDecreaseResponse struct {
	Data     []GlobalBidsIncreaseDecreaseResponseRow `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// GlobalAsksIncreaseDecreaseResponseRow is one row for globalAsksIncreaseDecrease.
type GlobalAsksIncreaseDecreaseResponseRow struct {
	OpenDate                   int     `json:"openDate"`
	GlobalAsksIncreaseDecrease float64 `json:"globalAsksIncreaseDecrease"`
}

// GlobalAsksIncreaseDecreaseResponse matches Python response.
type GlobalAsksIncreaseDecreaseResponse struct {
	Data     []GlobalAsksIncreaseDecreaseResponseRow `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// Longs & Shorts response types.

// TopTraderRowLS is one row for topTraderAccounts / topTraderPositions.
type TopTraderRowLS struct {
	OpenDate int      `json:"openDate"`
	LongPct  *float64 `json:"longPct"`
	ShortPct *float64 `json:"shortPct"`
	LsRatio  *float64 `json:"lsRatio,omitempty"`
}

// TopTraderAccountsResponse matches Python TopTraderAccountsResponse.
type TopTraderAccountsResponse struct {
	Data     []TopTraderRowLS `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// TopTraderPositionsResponse matches Python TopTraderPositionsResponse.
type TopTraderPositionsResponse struct {
	Data     []TopTraderRowLS `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// AnchoredTopTraderRowLS is one row for anchored top trader (cumulativeLongPct, cumulativeShortPct).
type AnchoredTopTraderRowLS struct {
	OpenDate           int      `json:"openDate"`
	CumulativeLongPct  *float64 `json:"cumulativeLongPct"`
	CumulativeShortPct *float64 `json:"cumulativeShortPct"`
}

// AnchoredTopTraderAccountsResponse matches Python AnchoredTopTraderAccountsResponse.
type AnchoredTopTraderAccountsResponse struct {
	Data     []AnchoredTopTraderRowLS `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// AnchoredTopTraderPositionsResponse matches Python AnchoredTopTraderPositionsResponse (same shape).
type AnchoredTopTraderPositionsResponse struct {
	Data     []AnchoredTopTraderRowLS `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// GlobalAccountsRowLS is one row for globalAccounts.
type GlobalAccountsRowLS struct {
	OpenDate int      `json:"openDate"`
	LongPct  *float64 `json:"longPct"`
	ShortPct *float64 `json:"shortPct"`
	LsRatio  *float64 `json:"lsRatio,omitempty"`
}

// GlobalAccountsResponseLS matches Python GlobalAccountsResponse.
type GlobalAccountsResponseLS struct {
	Data     []GlobalAccountsRowLS `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// AnchoredGlobalAccountsRowLS is one row for anchoredGlobalAccounts.
type AnchoredGlobalAccountsRowLS struct {
	OpenDate           int      `json:"openDate"`
	CumulativeLongPct  *float64 `json:"cumulativeLongPct"`
	CumulativeShortPct *float64 `json:"cumulativeShortPct"`
}

// AnchoredGlobalAccountsResponseLS matches Python AnchoredGlobalAccountsResponse.
type AnchoredGlobalAccountsResponseLS struct {
	Data     []AnchoredGlobalAccountsRowLS `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// NetLongShortRowLS is one row for netLongShort.
type NetLongShortRowLS struct {
	OpenDate  int      `json:"openDate"`
	NetLongs  *float64 `json:"netLongs"`
	NetShorts *float64 `json:"netShorts"`
}

// NetLongShortResponseLS matches Python NetLongShortResponse.
type NetLongShortResponseLS struct {
	Data     []NetLongShortRowLS `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// NetLongShortDeltaRowLS is one row for netLongShortDelta.
type NetLongShortDeltaRowLS struct {
	OpenDate          int     `json:"openDate"`
	NetLongShortDelta float64 `json:"netLongShortDelta"`
}

// NetLongShortDeltaResponseLS matches Python NetLongShortDeltaResponse.
type NetLongShortDeltaResponseLS struct {
	Data     []NetLongShortDeltaRowLS `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// AnchoredCLSRowLS is one row for anchoredCLS.
type AnchoredCLSRowLS struct {
	OpenDate            int      `json:"openDate"`
	CumulativeNetLongs  *float64 `json:"cumulativeNetLongs"`
	CumulativeNetShorts *float64 `json:"cumulativeNetShorts"`
}

// AnchoredCLSResponseLS matches Python AnchoredCLSResponse.
type AnchoredCLSResponseLS struct {
	Data     []AnchoredCLSRowLS `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// AnchoredCLSDRowLS is one row for anchoredCLSD.
type AnchoredCLSDRowLS struct {
	OpenDate                 int     `json:"openDate"`
	CumulativeLongShortDelta float64 `json:"cumulativeLongShortDelta"`
}

// AnchoredCLSDResponseLS matches Python AnchoredCLSDResponse.
type AnchoredCLSDResponseLS struct {
	Data     []AnchoredCLSDRowLS `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// WhaleRetailDeltaRowLS is one row for whaleRetailDelta.
type WhaleRetailDeltaRowLS struct {
	OpenDate         int      `json:"openDate"`
	WhaleRetailDelta *float64 `json:"whaleRetailDelta"`
}

// WhaleRetailDeltaResponseLS matches Python WhaleRetailDeltaResponse.
type WhaleRetailDeltaResponseLS struct {
	Data     []WhaleRetailDeltaRowLS `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// AnchoredWhaleRetailDeltaRowLS is one row for anchoredWhaleRetailDelta.
type AnchoredWhaleRetailDeltaRowLS struct {
	OpenDate                   int      `json:"openDate"`
	CumulativeWhaleRetailDelta *float64 `json:"cumulativeWhaleRetailDelta"`
}

// AnchoredWhaleRetailDeltaResponseLS matches Python AnchoredWhaleRetailDeltaResponse.
type AnchoredWhaleRetailDeltaResponseLS struct {
	Data     []AnchoredWhaleRetailDeltaRowLS `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// TrueRetailLongShortRowLS is one row for trueRetailLongShort.
type TrueRetailLongShortRowLS struct {
	OpenDate int      `json:"openDate"`
	LongPct  *float64 `json:"longPct"`
	ShortPct *float64 `json:"shortPct"`
}

// TrueRetailLongShortResponseLS matches Python TrueRetailLongShortResponse.
type TrueRetailLongShortResponseLS struct {
	Data     []TrueRetailLongShortRowLS `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// WhalePositionDominanceRowLS is one row for whalePositionDominance.
type WhalePositionDominanceRowLS struct {
	OpenDate               int     `json:"openDate"`
	WhalePositionDominance float64 `json:"whalePositionDominance"`
}

// WhalePositionDominanceResponseLS matches Python WhalePositionDominanceResponse.
type WhalePositionDominanceResponseLS struct {
	Data     []WhalePositionDominanceRowLS `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// TraderSentimentGapRowLS is one row for traderSentimentGap.
type TraderSentimentGapRowLS struct {
	OpenDate           int     `json:"openDate"`
	TraderSentimentGap float64 `json:"traderSentimentGap"`
}

// TraderSentimentGapResponseLS matches Python TraderSentimentGapResponse.
type TraderSentimentGapResponseLS struct {
	Data     []TraderSentimentGapRowLS `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// MarketImbalanceIndexResponseRow is one row for marketImbalanceIndex.
type MarketImbalanceIndexResponseRow struct {
	OpenDate             int     `json:"openDate"`
	MarketImbalanceIndex float64 `json:"marketImbalanceIndex"`
}

// MarketImbalanceIndexResponse matches Python MarketImbalanceIndexResponse.
type MarketImbalanceIndexResponse struct {
	Data     []MarketImbalanceIndexResponseRow `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// BvolRow is one row for bvol response (OHLC).
type BvolRow struct {
	OpenDate int      `json:"openDate"`
	Open     *float64 `json:"open"`
	Close    *float64 `json:"close"`
	High     *float64 `json:"high"`
	Low      *float64 `json:"low"`
}

// BvolResponse matches Python BvolResponse.
type BvolResponse struct {
	Data     []BvolRow `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// DvolRow is one row for dvol response (OHLC).
type DvolRow struct {
	OpenDate int      `json:"openDate"`
	Open     *float64 `json:"open"`
	Close    *float64 `json:"close"`
	High     *float64 `json:"high"`
	Low      *float64 `json:"low"`
}

// DvolResponse matches Python DvolResponse.
type DvolResponse struct {
	Data     []DvolRow `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// MarginLendingRatio is one row for marginlendingRatio response (OHLC).
type MarginLendingRatioRow struct {
	OpenDate           int      `json:"openDate"`
	MarginLendingRatio *float64 `json:"marginLendingRatio"`
}

// MarginLendingRatio matches Python marginLendingRatioResponse.
type MarginLendingRatioResponse struct {
	Data     []MarginLendingRatioRow `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// FearAndGreed is one row for marginlendingRatio response (fearAndGreed).
type FearAndGreedRow struct {
	OpenDate     int      `json:"openDate"`
	FearAndGreed *float64 `json:"fearAndGreed"`
}

// FearAndGreed matches Python FearAndGreedResponse.
type FearAndGreedResponse struct {
	Data     []FearAndGreedRow `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// UserBotRatioRow is one row for userBotRatio response.
type UserBotRatioRow struct {
	OpenDate int      `json:"openDate"`
	Users    *float64 `json:"users"`
	Bots     *float64 `json:"bots"`
	UbRatio  *float64 `json:"ubRatio"`
}

// UserBotRatioResponse matches Python UserBotRatioResponse.
type UserBotRatioResponse struct {
	Data     []UserBotRatioRow `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// StableCoinPremiumRow is one row for stablecoinPremiumP2P response.
type StableCoinPremiumRow struct {
	OpenDate    int      `json:"openDate"`
	UsdcPremium *float64 `json:"usdcPremium"`
	UsdtPremium *float64 `json:"usdtPremium"`
}

// StableCoinPremiumResponse matches Python StableCoinPremiumResponse.
type StableCoinPremiumResponse struct {
	Data     []StableCoinPremiumRow `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// LeaderboardRow is one row for leaderboard response.
type LeaderboardRow struct {
	OpenDate int      `json:"openDate"`
	Total    *float64 `json:"total"`
}

// LeaderboardResponse matches Python LeaderboardResponse.
type LeaderboardResponse struct {
	Data     []LeaderboardRow `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// WbtcMintBurnRow is one row for wbtc mint/burn response.
type WbtcMintBurnRow struct {
	OpenDate int      `json:"openDate"`
	Mint     *float64 `json:"mint"`
	Burn     *float64 `json:"burn"`
}

// WbtcMintBurnResponse matches Python WbtcMintBurnResponse.
type WbtcMintBurnResponse struct {
	Data     []WbtcMintBurnRow `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// LiquidationRow is one row for liquidation response.
type LiquidationRow struct {
	OpenDate         int      `json:"openDate"`
	LongLiquidation  *float64 `json:"longLiquidation"`
	ShortLiquidation *float64 `json:"shortLiquidation"`
}

// LiquidationResponse matches Python LiquidationResponse.
type LiquidationResponse struct {
	Data     []LiquidationRow `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// AvgLvgUsedRow is one row for average leverage used response.
type AvgLvgUsedRow struct {
	OpenDate    int      `json:"openDate"`
	AvgLongLev  *float64 `json:"avgLongLev"`
	AvgShortLev *float64 `json:"avgShortLev"`
}

// AvgLvgUsedResponse matches Python AvgLvgUsedResponse.
type AvgLvgUsedResponse struct {
	Data     []AvgLvgUsedRow `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// AvgLvgDeltaRow is one row for average leverage delta response.
type AvgLvgDeltaRow struct {
	OpenDate    int     `json:"openDate"`
	AvgLevDelta float64 `json:"avgLevDelta"`
}

// AvgLvgDeltaResponse matches Python AvgLvgDeltaResponse.
type AvgLvgDeltaResponse struct {
	Data     []AvgLvgDeltaRow `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// MarginUsedRow is one row for top trader margin used response.
type MarginUsedRow struct {
	OpenDate    int     `json:"openDate"`
	LongMargin  float64 `json:"longMargin"`
	ShortMargin float64 `json:"shortMargin"`
}

// MarginUsedResponse matches Python MarginUsedResponse.
type MarginUsedResponse struct {
	Data     []MarginUsedRow `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// MarginDeltaRow is one row for top trader margin delta response.
type MarginDeltaRow struct {
	OpenDate             int     `json:"openDate"`
	TopTraderMarginDelta float64 `json:"topTraderMarginDelta"`
}

// MarginDeltaResponse matches Python MarginDeltaResponse.
type MarginDeltaResponse struct {
	Data     []MarginDeltaRow `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// LiqLevelCountRow is one row for liqLevelsCount response.
type LiqLevelCountRow struct {
	OpenDate           int     `json:"openDate"`
	LongLiqLevelCount  float64 `json:"longLiqLevelCount"`
	ShortLiqLevelCount float64 `json:"shortLiqLevelCount"`
	LiqLevelCountDelta float64 `json:"liqLevelCountDelta"`
}

// LiqLevelCountResponse matches Python LiqLevelCountResponse.
type LiqLevelCountResponse struct {
	Data     []LiqLevelCountRow `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// LiqLevelSizeRow is one row for liqLevelsSize response.
type LiqLevelSizeRow struct {
	OpenDate          int     `json:"openDate"`
	LongLiqLevelSize  float64 `json:"longLiqLevelSize"`
	ShortLiqLevelSize float64 `json:"shortLiqLevelSize"`
	LiqLevelSizeDelta float64 `json:"liqLevelSizeDelta"`
}

// LiqLevelSizeResponse matches Python LiqLevelSizeResponse.
type LiqLevelSizeResponse struct {
	Data     []LiqLevelSizeRow `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// LiquidationHeatmapRow is one row for liquidation heatmap response.
type LiquidationHeatmapRow struct {
	EndingPrice   float64 `json:"endingPrice"`
	Side          string  `json:"side"`
	Size          float64 `json:"size"`
	StartingPrice float64 `json:"startingPrice"`
	Timestamp     int     `json:"timestamp"`
}

// LiquidationHeatmapResponse matches Python LiquidationHeatmapResponse.
type LiquidationHeatmapResponse struct {
	Data     []LiquidationHeatmapRow `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// LiquidationLevelsTVRow is one row for LiquidationLevelsTVRow response.
type LiquidationLevelsTVRow struct {
	Timestamp    int64   `json:"timestamp"`
	CreationDate int64   `json:"creationDate"`
	Tier         int64   `json:"tier"`
	Price        float64 `json:"price"`
	Leverage     string  `json:"leverage"`
	Side         string  `json:"side"`
	OpenDuration int64   `json:"openDuration"`
}

// LiquidationLevelsTVResponse matches Python LiquidationLevelsTVResponse.
type LiquidationLevelsTVResponse struct {
	Data     []LiquidationLevelsTVRow `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

// PositionHeatmapRow is one row for positionHeatmap response.
type PositionHeatmapRow struct {
	Size          int64   `json:"size"`
	StartingPrice float64 `json:"startingPrice"`
	EndingPrice   float64 `json:"endingPrice"`
}

// PositionHeatmapResponse matches Python positionHeatmap.
type PositionHeatmapResponse struct {
	Data     []PositionHeatmapRow `json:"data"`
	Metadata struct {
		Exchanges []string `json:"exchanges"`
	} `json:"metadata"`
}

func WriteJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// WriteError writes error response with error_code and message.
func WriteError(w http.ResponseWriter, status int, errorCode, message string) {
	WriteJSON(w, status, ErrorResponse{
		Detail: ErrorDetail{ErrorCode: errorCode, Message: message},
	})
}
