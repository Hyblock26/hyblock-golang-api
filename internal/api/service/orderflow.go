package service

import (
	"context"
	"sync"

	"bitbucket.org/hyblock/go-api/internal/data"
	"bitbucket.org/hyblock/go-api/internal/store/mongo"
	redisstore "bitbucket.org/hyblock/go-api/internal/store/redis"
	"bitbucket.org/hyblock/go-api/pkg/constants"
)

// applySortAndLimit sorts the full result (reverse if desc), then applies limit to return the N most recent points.
func applySortAndLimit[T any](agg []T, sort string, limit int) []T {
	if sort == constants.SortDesc {
		for i, j := 0, len(agg)-1; i < j; i, j = i+1, j-1 {
			agg[i], agg[j] = agg[j], agg[i]
		}
	}
	if len(agg) > limit {
		if sort == constants.SortDesc {
			agg = agg[:limit]
		} else {
			agg = agg[len(agg)-limit:]
		}
	}
	return agg
}

// BotTrackerService serves /botTracker from global_trade_bot.
type BotTrackerService struct {
	mongo *mongo.Client
	redis *redisstore.Client
}

func NewBotTrackerService(m *mongo.Client, r *redisstore.Client) *BotTrackerService {
	return &BotTrackerService{mongo: m, redis: r}
}

func (s *BotTrackerService) Get(ctx context.Context, params IndicatorQueryParams) ([]data.BotTrackerRow, error) {
	merged := make([][]data.BotTrackerRow, len(params.Exchanges))
	var wg sync.WaitGroup
	errCh := make(chan error, len(params.Exchanges))
	for i, exchange := range params.Exchanges {
		wg.Add(1)
		go func(idx int, exch string) {
			defer wg.Done()
			symbol := constants.GetSymbol(exch, params.Coin)
			redisData, err := s.redis.GetBotTrackerData(ctx, exch, symbol, params.Timeframe, params.StartTime, params.EndTime)
			if err != nil {
				errCh <- err
				return
			}
			dbStart := data.FindFirstMissingDateBT(redisData, params.StartTime, params.EndTime, params.Interval)
			var dbData []data.BotTrackerRow
			if dbStart != nil {
				dbRaw, err := s.mongo.GetBotTrackerData(ctx, exch, symbol, params.Timeframe, *dbStart, params.StartTime, params.EndTime)
				if err != nil {
					errCh <- err
					return
				}
				dbData = botTrackerDBToRows(dbRaw)
			}
			merged[idx] = data.MergeOrderflow(redisData, dbData)
		}(i, exchange)
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		if err != nil {
			return nil, err
		}
	}
	agg := data.AggregateBotTracker(merged, params.StartTime, params.EndTime, params.Interval)
	return applySortAndLimit(agg, params.Sort, params.Limit), nil
}

func botTrackerDBToRows(rows []mongo.BotTrackerDBRow) []data.BotTrackerRow {
	out := make([]data.BotTrackerRow, len(rows))
	for i, r := range rows {
		out[i] = data.BotTrackerRow{OpenDate: r.ID.Unix(), TotalBotTrade: r.TotalBotTrade, Buy: r.Buy, Sell: r.Sell, Delta: r.Delta}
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
	merged := make([][]data.TOCRow, len(params.Exchanges))
	var wg sync.WaitGroup
	errCh := make(chan error, len(params.Exchanges))
	for i, exchange := range params.Exchanges {
		wg.Add(1)
		go func(idx int, exch string) {
			defer wg.Done()
			symbol := constants.GetSymbol(exch, params.Coin)
			redisData, err := s.redis.GetTOCData(ctx, exch, symbol, params.Timeframe, params.StartTime, params.EndTime)
			if err != nil {
				errCh <- err
				return
			}
			dbStart := data.FindFirstMissingDateTOC(redisData, params.StartTime, params.EndTime, params.Interval)
			var dbData []data.TOCRow
			if dbStart != nil {
				dbRaw, err := s.mongo.GetTOCData(ctx, exch, symbol, params.Timeframe, *dbStart, params.StartTime, params.EndTime)
				if err != nil {
					errCh <- err
					return
				}
				dbData = tocDBToRows(dbRaw)
			}
			merged[idx] = data.MergeTOC(redisData, dbData)
		}(i, exchange)
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		if err != nil {
			return nil, err
		}
	}
	agg := data.AggregateTOC(merged, params.StartTime, params.EndTime, params.Interval)
	return applySortAndLimit(agg, params.Sort, params.Limit), nil
}

func tocDBToRows(rows []mongo.TOCDBRow) []data.TOCRow {
	out := make([]data.TOCRow, len(rows))
	for i, r := range rows {
		out[i] = data.TOCRow{OpenDate: r.ID.Unix(), TransferOfContracts: r.TransferOfContracts, ParticipationRatio: r.ParticipationRatio, OIDelta: r.OIDelta, Volume: r.Volume}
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
	merged := make([][]data.LimitMarketOrderRow, len(params.Exchanges))
	var wg sync.WaitGroup
	errCh := make(chan error, len(params.Exchanges))
	for i, exchange := range params.Exchanges {
		wg.Add(1)
		go func(idx int, exch string) {
			defer wg.Done()
			symbol := constants.GetSymbol(exch, params.Coin)
			redisData, err := s.redis.GetLimitMarketOrderData(ctx, exch, symbol, params.Timeframe, params.StartTime, params.EndTime, params.Buckets)
			if err != nil {
				errCh <- err
				return
			}
			dbStart := data.FindFirstMissingDateLMO(redisData, params.StartTime, params.EndTime, params.Interval)
			var dbData []data.LimitMarketOrderRow
			if dbStart != nil {
				dbRaw, err := s.mongo.GetLimitMarketOrderData(ctx, exch, symbol, params.Timeframe, *dbStart, params.StartTime, params.EndTime, params.Buckets)
				if err != nil {
					errCh <- err
					return
				}
				dbData = lmoDBToRows(dbRaw)
			}
			merged[idx] = data.MergeLMO(redisData, dbData)
		}(i, exchange)
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		if err != nil {
			return nil, err
		}
	}
	agg := data.AggregateLMO(merged, params.StartTime, params.EndTime, params.Interval)
	return applySortAndLimit(agg, params.Sort, params.Limit), nil
}

func lmoDBToRows(rows []mongo.LimitMarketOrderDBRow) []data.LimitMarketOrderRow {
	out := make([]data.LimitMarketOrderRow, len(rows))
	for i, r := range rows {
		out[i] = data.LimitMarketOrderRow{
			OpenDate: r.ID.Unix(), BuySizeUSD: r.BuySizeUSD, SellSizeUSD: r.SellSizeUSD,
			BuyMarketCount: r.BuyMarketCount, SellMarketCount: r.SellMarketCount,
			BuyLimitCount: r.BuyLimitCount, SellLimitCount: r.SellLimitCount,
			BuyLimitSizeUSD: r.BuyLimitSizeUSD, SellLimitSizeUSD: r.SellLimitSizeUSD,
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
	symbol := constants.GetSymbol(exchange, params.Coin)
	redisData, err := s.redis.GetSlippageData(ctx, exchange, symbol, params.Timeframe, params.StartTime, params.EndTime)
	if err != nil {
		return nil, err
	}
	dbStart := data.FindFirstMissingDateSlippage(redisData, params.StartTime, params.EndTime, params.Interval)
	var dbData []data.SlippageRow
	if dbStart != nil {
		dbRaw, err := s.mongo.GetSlippageData(ctx, exchange, symbol, params.Timeframe, *dbStart, params.StartTime, params.EndTime)
		if err != nil {
			return nil, err
		}
		dbData = slippageDBToRows(dbRaw)
	}
	rows := data.MergeSlippage(redisData, dbData)
	return applySortAndLimit(rows, params.Sort, params.Limit), nil
}

func slippageDBToRows(rows []mongo.SlippageDBRow) []data.SlippageRow {
	out := make([]data.SlippageRow, len(rows))
	for i, r := range rows {
		out[i] = data.SlippageRow{OpenDate: r.ID.Unix(), High: r.High, Total: r.Total, SellHigh: r.SellHigh, SellTotal: r.SellTotal, BuyHigh: r.BuyHigh, BuyTotal: r.BuyTotal}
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
	symbol := constants.GetSymbol(exchange, params.Coin)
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
	return applySortAndLimit(rows, params.Sort, params.Limit), nil
}

func previousLevelDBToRows(rows []mongo.PreviousLevelDBRow) []data.PreviousLevelRow {
	out := make([]data.PreviousLevelRow, len(rows))
	for i, r := range rows {
		out[i] = data.PreviousLevelRow{OpenDate: r.ID.Unix(), PdOpen: r.PdOpen, PdHigh: r.PdHigh, PdLow: r.PdLow, PdEq: r.PdEq}
	}
	return out
}
