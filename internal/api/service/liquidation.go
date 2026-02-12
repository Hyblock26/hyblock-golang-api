package service

import (
	"context"
	"sync"

	"bitbucket.org/hyblock/go-api/internal/data"
	"bitbucket.org/hyblock/go-api/internal/store/mongo"
	redisstore "bitbucket.org/hyblock/go-api/internal/store/redis"
	"bitbucket.org/hyblock/go-api/pkg/constants"
)

// LiquidationService serves liquidation (multi-exchange).
type LiquidationService struct {
	mongo *mongo.Client
	redis *redisstore.Client
}

func NewLiquidationService(m *mongo.Client, r *redisstore.Client) *LiquidationService {
	return &LiquidationService{mongo: m, redis: r}
}

// Get returns merged and aggregated liquidation rows (long/short).
func (s *LiquidationService) Get(ctx context.Context, params IndicatorQueryParams) ([]data.LiquidationRow, error) {
	merged := make([][]data.LiquidationRow, len(params.Exchanges))
	var wg sync.WaitGroup
	errCh := make(chan error, len(params.Exchanges))
	for i, exchange := range params.Exchanges {
		wg.Add(1)
		go func(idx int, exch string) {
			defer wg.Done()
			symbol := constants.GetSymbol(exch, params.Coin)
			redisRows, err := s.redis.GetLiquidationData(ctx, exch, symbol, params.Timeframe, params.StartTime, params.EndTime)
			if err != nil {
				errCh <- err
				return
			}
			redisData := liqRedisToRows(redisRows)
			dbStart := data.FindFirstMissingDateLiquidation(redisData, params.StartTime, params.EndTime, params.Interval)
			var dbData []data.LiquidationRow
			if dbStart != nil {
				dbRaw, err := s.mongo.GetLiquidationData(ctx, exch, symbol, params.Timeframe, *dbStart, params.StartTime, params.EndTime)
				if err != nil {
					errCh <- err
					return
				}
				dbData = liqDBToRows(dbRaw)
			}
			merged[idx] = data.MergeLiquidation(redisData, dbData)
		}(i, exchange)
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		if err != nil {
			return nil, err
		}
	}
	agg := data.AggregateLiquidation(merged, params.StartTime, params.EndTime, params.Interval)
	if len(agg) > params.Limit {
		agg = agg[len(agg)-params.Limit:]
	}
	return agg, nil
}

func liqRedisToRows(rows []redisstore.LiquidationDataRow) []data.LiquidationRow {
	out := make([]data.LiquidationRow, len(rows))
	for i, r := range rows {
		out[i] = data.LiquidationRow{OpenDate: r.OpenDate, LongLiquidation: r.LongLiquidation, ShortLiquidation: r.ShortLiquidation}
	}
	return out
}

func liqDBToRows(rows []mongo.LiquidationDBRow) []data.LiquidationRow {
	out := make([]data.LiquidationRow, len(rows))
	for i, r := range rows {
		out[i] = data.LiquidationRow{OpenDate: r.ID.Unix(), LongLiquidation: r.LongLiquidation, ShortLiquidation: r.ShortLiquidation}
	}
	return out
}

// LiqLevelsService serves liqLevelsCount, liqLevelsSize (single exchange; long + short from Mongo).
type LiqLevelsService struct {
	mongo *mongo.Client
}

func NewLiqLevelsService(m *mongo.Client) *LiqLevelsService {
	return &LiqLevelsService{mongo: m}
}

// Get returns merged long+short liq levels with size/count deltas. metaType filters metaData.type (e.g. "high", "medium", "low"). Empty = "high" for default.
func (s *LiqLevelsService) Get(ctx context.Context, params IndicatorQueryParams, metaType string) ([]data.LiqLevelDeltaRow, error) {
	if len(params.Exchanges) == 0 {
		return nil, nil
	}
	if metaType == "" {
		metaType = "high"
	}
	exchange := params.Exchanges[0]
	symbol := constants.GetSymbol(exchange, params.Coin)
	dbStart := params.StartTime
	rawLong, err := s.mongo.GetLiqLevelsData(ctx, exchange, symbol, params.Timeframe, dbStart, params.StartTime, params.EndTime, constants.CollectionLiqLevelsLong, metaType)
	if err != nil {
		return nil, err
	}
	rawShort, err := s.mongo.GetLiqLevelsData(ctx, exchange, symbol, params.Timeframe, dbStart, params.StartTime, params.EndTime, constants.CollectionLiqLevelsShort, metaType)
	if err != nil {
		return nil, err
	}
	longRows := make([]data.LiqLevelRow, len(rawLong))
	for i, r := range rawLong {
		longRows[i] = data.LiqLevelRow{OpenDate: r.ID.Unix(), TotalSize: r.TotalSize, TotalCount: r.TotalCount}
	}
	shortRows := make([]data.LiqLevelRow, len(rawShort))
	for i, r := range rawShort {
		shortRows[i] = data.LiqLevelRow{OpenDate: r.ID.Unix(), TotalSize: r.TotalSize, TotalCount: r.TotalCount}
	}
	merged := data.MergeLiqLevelsByOpenDate(longRows, shortRows, params.StartTime, params.EndTime, params.Interval)
	withDeltas := data.LiqLevelsWithDeltas(merged)
	if len(withDeltas) > params.Limit {
		withDeltas = withDeltas[len(withDeltas)-params.Limit:]
	}
	return withDeltas, nil
}

// GetAnchoredLiqLevels returns cumulative totalSize/totalCount within each anchor period, sliced from original open time.
func (s *LiqLevelsService) GetAnchoredLiqLevels(ctx context.Context, params IndicatorQueryParams, metaType, anchor string, originalOpenTime int64) ([]data.LiqLevelDeltaRow, error) {
	if len(params.Exchanges) == 0 {
		return nil, nil
	}
	if metaType == "" {
		metaType = "high"
	}
	exchange := params.Exchanges[0]
	symbol := constants.GetSymbol(exchange, params.Coin)
	dbStart := params.StartTime
	rawLong, err := s.mongo.GetLiqLevelsData(ctx, exchange, symbol, params.Timeframe, dbStart, params.StartTime, params.EndTime, constants.CollectionLiqLevelsLong, metaType)
	if err != nil {
		return nil, err
	}
	rawShort, err := s.mongo.GetLiqLevelsData(ctx, exchange, symbol, params.Timeframe, dbStart, params.StartTime, params.EndTime, constants.CollectionLiqLevelsShort, metaType)
	if err != nil {
		return nil, err
	}
	longRows := make([]data.LiqLevelRow, len(rawLong))
	for i, r := range rawLong {
		longRows[i] = data.LiqLevelRow{OpenDate: r.ID.Unix(), TotalSize: r.TotalSize, TotalCount: r.TotalCount}
	}
	shortRows := make([]data.LiqLevelRow, len(rawShort))
	for i, r := range rawShort {
		shortRows[i] = data.LiqLevelRow{OpenDate: r.ID.Unix(), TotalSize: r.TotalSize, TotalCount: r.TotalCount}
	}
	merged := data.MergeLiqLevelsByOpenDate(longRows, shortRows, params.StartTime, params.EndTime, params.Interval)
	sec := int64(86400)
	if s, ok := constants.AnchorSeconds[anchor]; ok {
		sec = s
	}
	accumulated := data.AccumulateAnchorLiqLevels(merged, sec)
	sliced := data.SliceLiqLevelsFromOpenTime(accumulated, originalOpenTime)
	if len(sliced) > params.Limit {
		sliced = sliced[len(sliced)-params.Limit:]
	}
	return sliced, nil
}
