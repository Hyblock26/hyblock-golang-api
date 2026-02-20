package service

import (
	"context"

	"bitbucket.org/hyblock/go-api/internal/catalog"
	"bitbucket.org/hyblock/go-api/internal/data"
	"bitbucket.org/hyblock/go-api/internal/store/mongo"
	redisstore "bitbucket.org/hyblock/go-api/internal/store/redis"
	"bitbucket.org/hyblock/go-api/pkg/constants"
)

// BotTrackerService serves /botTracker from global_trade_bot.
type BotTrackerService struct {
	mongo *mongo.Client
	redis *redisstore.Client
}

func NewBotTrackerService(m *mongo.Client, r *redisstore.Client) *BotTrackerService {
	return &BotTrackerService{mongo: m, redis: r}
}

func (s *BotTrackerService) Get(ctx context.Context, params IndicatorQueryParams) ([]data.BotTrackerRow, error) {
	merged, err := FetchPerExchange(ctx, params.Exchanges, params.Coin, func(ctx context.Context, _ int, exchange, symbol string) ([]data.BotTrackerRow, error) {
		redisData, err := s.redis.GetBotTrackerData(ctx, exchange, symbol, params.Timeframe, params.StartTime.Unix(), params.EndTime.Unix())
		if err != nil {
			return nil, err
		}
		dbStart := data.FindFirstMissingDateBT(redisData, params.StartTime.Unix(), params.EndTime.Unix(), int64(params.Interval.Seconds()))
		var dbData []data.BotTrackerRow
		if dbStart != nil {
			dbRaw, err := s.mongo.GetBotTrackerData(ctx, exchange, symbol, params.Timeframe, *dbStart, params.StartTime.Unix(), params.EndTime.Unix())
			if err != nil {
				return nil, err
			}
			dbData = botTrackerDBToRows(dbRaw)
		}
		merged := data.MergeOrderflow(redisData, dbData)
		return data.FillMissingBotTrackerCandles(merged, params.StartTime.Unix(), params.EndTime.Unix(), int64(params.Interval.Seconds())), nil
	})
	if err != nil {
		return nil, err
	}

	var agg []data.BotTrackerRow
	if len(params.Exchanges) == 1 {
		agg = merged[0]
	} else {
		agg = data.AggregateBotTracker(merged, params.StartTime.Unix(), params.EndTime.Unix(), int64(params.Interval.Seconds()))
	}

	return ApplyLimitAndSort(agg, params.Sort, params.Limit), nil
}

func botTrackerDBToRows(rows []mongo.BotTrackerDBRow) []data.BotTrackerRow {
	out := make([]data.BotTrackerRow, len(rows))
	for i, r := range rows {
		t, b, s, d := r.TotalBotTrade, r.Buy, r.Sell, r.Delta
		out[i] = data.BotTrackerRow{OpenDate: r.ID.Unix(), TotalBotTrade: &t, Buy: &b, Sell: &s, Delta: &d}
	}
	return out
}

// TOCService serves /transferOfContracts and /participationRatio from global_transfer_of_contracts.
type TOCService struct {
	mongo *mongo.Client
	redis *redisstore.Client
}

func NewTOCService(m *mongo.Client, r *redisstore.Client) *TOCService {
	return &TOCService{mongo: m, redis: r}
}

func (s *TOCService) Get(ctx context.Context, params IndicatorQueryParams) ([]data.TOCRow, error) {
	merged, err := FetchPerExchange(ctx, params.Exchanges, params.Coin, func(ctx context.Context, _ int, exchange, symbol string) ([]data.TOCRow, error) {
		redisData, err := s.redis.GetTOCData(ctx, exchange, symbol, params.Timeframe, params.StartTime.Unix(), params.EndTime.Unix())
		if err != nil {
			return nil, err
		}
		dbStart := data.FindFirstMissingDateTOC(redisData, params.StartTime.Unix(), params.EndTime.Unix(), int64(params.Interval.Seconds()))
		var dbData []data.TOCRow
		if dbStart != nil {
			dbRaw, err := s.mongo.GetTOCData(ctx, exchange, symbol, params.Timeframe, *dbStart, params.StartTime.Unix(), params.EndTime.Unix())
			if err != nil {
				return nil, err
			}
			dbData = tocDBToRows(dbRaw)
		}
		merged := data.MergeTOC(redisData, dbData)
		return data.FillMissingTOCCandles(merged, params.StartTime.Unix(), params.EndTime.Unix(), int64(params.Interval.Seconds())), nil
	})
	if err != nil {
		return nil, err
	}
	agg := data.AggregateTOC(merged, params.StartTime.Unix(), params.EndTime.Unix(), int64(params.Interval.Seconds()))
	return ApplyLimitAndSort(agg, params.Sort, params.Limit), nil
}

func tocDBToRows(rows []mongo.TOCDBRow) []data.TOCRow {
	out := make([]data.TOCRow, len(rows))
	for i, r := range rows {
		toc, pr, oi, vol := r.TransferOfContracts, r.ParticipationRatio, r.OIDelta, r.Volume
		out[i] = data.TOCRow{OpenDate: r.ID.Unix(), TransferOfContracts: &toc, ParticipationRatio: &pr, OIDelta: &oi, Volume: &vol}
	}
	return out
}

// LimitMarketOrderService serves marketOrderCount, marketOrderAverageSize, limitOrderCount, limitOrderAverageSize, buySellTradeCountRatio, limitOrderCountRatio, marketOrderCountRatio.
type LimitMarketOrderService struct {
	mongo *mongo.Client
	redis *redisstore.Client
}

func NewLimitMarketOrderService(m *mongo.Client, r *redisstore.Client) *LimitMarketOrderService {
	return &LimitMarketOrderService{mongo: m, redis: r}
}

func (s *LimitMarketOrderService) Get(ctx context.Context, params IndicatorQueryParams) ([]data.LimitMarketOrderRow, error) {
	merged, err := FetchPerExchange(ctx, params.Exchanges, params.Coin, func(ctx context.Context, _ int, exchange, symbol string) ([]data.LimitMarketOrderRow, error) {
		redisData, err := s.redis.GetLimitMarketOrderData(ctx, exchange, symbol, params.Timeframe, params.StartTime.Unix(), params.EndTime.Unix(), params.Buckets)
		if err != nil {
			return nil, err
		}
		dbStart := data.FindFirstMissingDateLMO(redisData, params.StartTime.Unix(), params.EndTime.Unix(), int64(params.Interval.Seconds()))
		var dbData []data.LimitMarketOrderRow
		if dbStart != nil {
			dbRaw, err := s.mongo.GetLimitMarketOrderData(ctx, exchange, symbol, params.Timeframe, *dbStart, params.StartTime.Unix(), params.EndTime.Unix(), params.Buckets)
			if err != nil {
				return nil, err
			}
			dbData = lmoDBToRows(dbRaw)
		}
		merged := data.MergeLMO(redisData, dbData)
		return data.FillMissingLMOCandles(merged, params.StartTime.Unix(), params.EndTime.Unix(), int64(params.Interval.Seconds())), nil
	})
	if err != nil {
		return nil, err
	}
	agg := data.AggregateLMO(merged, params.StartTime.Unix(), params.EndTime.Unix(), int64(params.Interval.Seconds()))
	return ApplyLimitAndSort(agg, params.Sort, params.Limit), nil
}

func lmoDBToRows(rows []mongo.LimitMarketOrderDBRow) []data.LimitMarketOrderRow {
	out := make([]data.LimitMarketOrderRow, len(rows))
	for i, r := range rows {
		bs, ss, bm, sm, bl, sl, bls, sls := r.BuySizeUSD, r.SellSizeUSD, r.BuyMarketCount, r.SellMarketCount, r.BuyLimitCount, r.SellLimitCount, r.BuyLimitSizeUSD, r.SellLimitSizeUSD
		out[i] = data.LimitMarketOrderRow{
			OpenDate: r.ID.Unix(), BuySizeUSD: &bs, SellSizeUSD: &ss,
			BuyMarketCount: &bm, SellMarketCount: &sm,
			BuyLimitCount: &bl, SellLimitCount: &sl,
			BuyLimitSizeUSD: &bls, SellLimitSizeUSD: &sls,
		}
	}
	return out
}

// SlippageService serves /slippage from global_slippage (tradeType "all" for simplicity).
type SlippageService struct {
	mongo *mongo.Client
	redis *redisstore.Client
}

func NewSlippageService(m *mongo.Client, r *redisstore.Client) *SlippageService {
	return &SlippageService{mongo: m, redis: r}
}

func (s *SlippageService) Get(ctx context.Context, params IndicatorQueryParams) ([]data.SlippageRow, error) {
	exchange := params.Exchanges[0]
	symbol := catalog.GetSymbol(exchange, params.Coin)
	redisData, err := s.redis.GetSlippageData(ctx, exchange, symbol, params.Timeframe, params.StartTime.Unix(), params.EndTime.Unix())
	if err != nil {
		return nil, err
	}
	dbStart := data.FindFirstMissingDateSlippage(redisData, params.StartTime.Unix(), params.EndTime.Unix(), int64(params.Interval.Seconds()))
	var dbData []data.SlippageRow
	if dbStart != nil {
		dbRaw, err := s.mongo.GetSlippageData(ctx, exchange, symbol, params.Timeframe, *dbStart, params.StartTime.Unix(), params.EndTime.Unix())
		if err != nil {
			return nil, err
		}
		dbData = slippageDBToRows(dbRaw)
	}
	merged := data.MergeSlippage(redisData, dbData)
	rows := data.FillMissingSlippageCandles(merged, params.StartTime.Unix(), params.EndTime.Unix(), int64(params.Interval.Seconds()))
	return ApplyLimitAndSort(rows, params.Sort, params.Limit), nil
}

func slippageDBToRows(rows []mongo.SlippageDBRow) []data.SlippageRow {
	out := make([]data.SlippageRow, len(rows))
	for i, r := range rows {
		h, tot, sh, st, bh, bt := r.High, r.Total, r.SellHigh, r.SellTotal, r.BuyHigh, r.BuyTotal
		out[i] = data.SlippageRow{OpenDate: r.ID.Unix(), High: &h, Total: &tot, SellHigh: &sh, SellTotal: &st, BuyHigh: &bh, BuyTotal: &bt}
	}
	return out
}

// PreviousLevelService serves /pdLevels, /pwLevels, /pmLevels from previous_levels (single exchange).
type PreviousLevelService struct {
	mongo *mongo.Client
	redis *redisstore.Client
}

func NewPreviousLevelService(m *mongo.Client, r *redisstore.Client) *PreviousLevelService {
	return &PreviousLevelService{mongo: m, redis: r}
}

// Get returns previous level rows from previous_levels (single collection, filtered by metaData.type). levelType is day | week | month.
// For day, startTime is adjusted by -86400 per Python behavior.
func (s *PreviousLevelService) Get(ctx context.Context, params KlinesParams, levelType string) ([]data.PreviousLevelRow, error) {
	exchange := params.Exchange
	symbol := catalog.GetSymbol(exchange, params.Coin)
	dbStart := params.StartTime
	if levelType == constants.PreviousLevelTypeDay {
		dbStart = params.StartTime - 86400 // previous day: adjust start like Python (start_time - 86400)
	}
	dbRaw, err := s.mongo.GetPreviousLevelData(ctx, exchange, symbol, dbStart, params.StartTime, params.EndTime, levelType)
	if err != nil {
		return nil, err
	}
	rows := previousLevelDBToRows(dbRaw)
	// Python: for pdLevels shifts openDate by +86400 so response aligns to "current" day
	if levelType == constants.PreviousLevelTypeDay {
		for i := range rows {
			rows[i].OpenDate += 86400
		}
	}
	return ApplyLimitAndSort(rows, params.Sort, params.Limit), nil
}

func previousLevelDBToRows(rows []mongo.PreviousLevelDBRow) []data.PreviousLevelRow {
	out := make([]data.PreviousLevelRow, len(rows))
	for i, r := range rows {
		out[i] = data.PreviousLevelRow{OpenDate: r.ID.Unix(), PdOpen: r.PdOpen, PdHigh: r.PdHigh, PdLow: r.PdLow, PdEq: r.PdEq}
	}
	return out
}
