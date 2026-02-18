package service

import (
	"context"

	"bitbucket.org/hyblock/go-api/internal/catalog"
	"bitbucket.org/hyblock/go-api/internal/data"
	"bitbucket.org/hyblock/go-api/internal/store/mongo"
	redisstore "bitbucket.org/hyblock/go-api/internal/store/redis"
	"bitbucket.org/hyblock/go-api/pkg/constants"
)

// TopTraderService serves topTraderAccounts and topTraderPositions (single exchange).
type TopTraderService struct {
	mongo *mongo.Client
	redis *redisstore.Client
}

func NewTopTraderService(m *mongo.Client, r *redisstore.Client) *TopTraderService {
	return &TopTraderService{mongo: m, redis: r}
}

// Get returns merged rows for top trader (accounts if collection is top_traders_ls_acc, positions if top_traders_ls_pos).
func (s *TopTraderService) Get(ctx context.Context, params IndicatorQueryParams, collection string) ([]data.TopTraderRow, error) {
	if len(params.Exchanges) == 0 {
		return nil, nil
	}
	exchange := params.Exchanges[0]
	symbol := catalog.GetSymbol(exchange, params.Coin)
	indicator := constants.IndicatorTopTraderAcc
	if collection == constants.CollectionTopTradersPos {
		indicator = constants.IndicatorTopTraderPos
	}
	redisData, err := getTopTraderRedisRows(ctx, s.redis, indicator, exchange, symbol, params.Timeframe, params.StartTime, params.EndTime)
	if err != nil {
		return nil, err
	}
	// Data is stored at 5-min interval (Python: collection_interval_in_second = 300).
	collectionInterval := constants.CollectionIntervalFiveMin
	dbStart := data.FindFirstMissingDateTopTrader(redisData, params.StartTime, params.EndTime, collectionInterval)
	var dbData []data.TopTraderRow
	if dbStart != nil {
		dbRaw, err := s.mongo.GetTopTraderData(ctx, exchange, symbol, params.Timeframe, *dbStart, params.StartTime, params.EndTime, collection)
		if err != nil {
			return nil, err
		}
		dbData = topTraderDBToRows(dbRaw)
	}
	merged := data.MergeTopTrader(redisData, dbData)
	if len(merged) > params.Limit {
		merged = merged[len(merged)-params.Limit:]
	}
	return merged, nil
}

func getTopTraderRedisRows(ctx context.Context, r *redisstore.Client, indicator, exchange, symbol, timeframe string, startTime, endTime int64) ([]data.TopTraderRow, error) {
	rows, err := r.GetTopTraderData(ctx, indicator, exchange, symbol, timeframe, startTime, endTime)
	if err != nil {
		return nil, err
	}
	return topTraderRedisToRows(rows), nil
}

func topTraderRedisToRows(rows []redisstore.TopTraderDataRow) []data.TopTraderRow {
	out := make([]data.TopTraderRow, 0, len(rows))
	for _, r := range rows {
		if r.OpenDate <= 0 {
			continue
		}
		out = append(out, data.TopTraderRow{OpenDate: r.OpenDate, LongPct: r.LongAccountPct, ShortPct: r.ShortAccountPct, LsRatio: r.LongShortRatio})
	}
	return out
}

func topTraderDBToRows(rows []mongo.TopTraderDBRow) []data.TopTraderRow {
	out := make([]data.TopTraderRow, 0, len(rows))
	for _, r := range rows {
		openDate := r.ID.Unix()
		if r.ID.IsZero() || openDate <= 0 {
			continue
		}
		out = append(out, data.TopTraderRow{OpenDate: openDate, LongPct: r.LongAccountPct, ShortPct: r.ShortAccountPct, LsRatio: r.LongShortRatio})
	}
	return out
}

// GlobalAccountsService serves globalAccounts (single exchange).
type GlobalAccountsService struct {
	mongo *mongo.Client
	redis *redisstore.Client
}

func NewGlobalAccountsService(m *mongo.Client, r *redisstore.Client) *GlobalAccountsService {
	return &GlobalAccountsService{mongo: m, redis: r}
}

// Get returns merged rows for global accounts (longPct, shortPct, lsRatio).
func (s *GlobalAccountsService) Get(ctx context.Context, params IndicatorQueryParams) ([]data.TopTraderRow, error) {
	if len(params.Exchanges) == 0 {
		return nil, nil
	}
	exchange := params.Exchanges[0]
	symbol := catalog.GetSymbol(exchange, params.Coin)
	redisData, err := getGlobalAccountsRedisRows(ctx, s.redis, exchange, symbol, params.Timeframe, params.StartTime, params.EndTime)
	if err != nil {
		return nil, err
	}
	// Data is stored at 5-min interval (Python: collection_interval_in_second = 300).
	dbStart := data.FindFirstMissingDateTopTrader(redisData, params.StartTime, params.EndTime, constants.CollectionIntervalFiveMin)
	var dbData []data.TopTraderRow
	if dbStart != nil {
		dbRaw, err := s.mongo.GetGlobalAccountsData(ctx, exchange, symbol, params.Timeframe, *dbStart, params.StartTime, params.EndTime)
		if err != nil {
			return nil, err
		}
		dbData = globalAccountsDBToRows(dbRaw)
	}
	merged := data.MergeTopTrader(redisData, dbData)
	if len(merged) > params.Limit {
		merged = merged[len(merged)-params.Limit:]
	}
	return merged, nil
}

func getGlobalAccountsRedisRows(ctx context.Context, r *redisstore.Client, exchange, symbol, timeframe string, startTime, endTime int64) ([]data.TopTraderRow, error) {
	rows, err := r.GetGlobalAccountsData(ctx, exchange, symbol, timeframe, startTime, endTime)
	if err != nil {
		return nil, err
	}
	return globalAccountsRedisToRows(rows), nil
}

func globalAccountsRedisToRows(rows []redisstore.GlobalAccountsDataRow) []data.TopTraderRow {
	out := make([]data.TopTraderRow, len(rows))
	for i, r := range rows {
		out[i] = data.TopTraderRow{OpenDate: r.OpenDate, LongPct: r.LongAccountPct, ShortPct: r.ShortAccountPct, LsRatio: r.LongShortRatio}
	}
	return out
}

func globalAccountsDBToRows(rows []mongo.GlobalAccountsDBRow) []data.TopTraderRow {
	out := make([]data.TopTraderRow, len(rows))
	for i, r := range rows {
		out[i] = data.TopTraderRow{OpenDate: r.ID.Unix(), LongPct: r.LongAccountPct, ShortPct: r.ShortAccountPct, LsRatio: r.LongShortRatio}
	}
	return out
}

// NetLongShortService serves netLongShort and netLongShortDelta (multi exchange).
type NetLongShortService struct {
	mongo *mongo.Client
	redis *redisstore.Client
}

func NewNetLongShortService(m *mongo.Client, r *redisstore.Client) *NetLongShortService {
	return &NetLongShortService{mongo: m, redis: r}
}

// Get returns merged and aggregated net long/short rows.
func (s *NetLongShortService) Get(ctx context.Context, params IndicatorQueryParams) ([]data.NetLongShortRow, error) {
	merged, err := FetchPerExchange(ctx, params.Exchanges, params.Coin, func(ctx context.Context, _ int, exchange, symbol string) ([]data.NetLongShortRow, error) {
		redisRows, err := s.redis.GetNetLongShortData(ctx, exchange, symbol, params.Timeframe, params.StartTime, params.EndTime)
		if err != nil {
			return nil, err
		}
		redisData := netLongShortRedisToRows(redisRows)
		dbStart := data.FindFirstMissingDateNetLongShort(redisData, params.StartTime, params.EndTime, params.Interval)
		var dbData []data.NetLongShortRow
		if dbStart != nil {
			dbRaw, err := s.mongo.GetNetLongShortData(ctx, exchange, symbol, params.Timeframe, *dbStart, params.StartTime, params.EndTime)
			if err != nil {
				return nil, err
			}
			dbData = netLongShortDBToRows(dbRaw)
		}
		return data.MergeNetLongShort(redisData, dbData), nil
	})
	if err != nil {
		return nil, err
	}
	agg := data.AggregateNetLongShort(merged, params.StartTime, params.EndTime, params.Interval)
	if len(agg) > params.Limit {
		agg = agg[len(agg)-params.Limit:]
	}
	return agg, nil
}

func netLongShortRedisToRows(rows []redisstore.NetLongShortDataRow) []data.NetLongShortRow {
	out := make([]data.NetLongShortRow, len(rows))
	for i, r := range rows {
		out[i] = data.NetLongShortRow{OpenDate: r.OpenDate, NetLongs: r.NetLongs, NetShorts: r.NetShorts}
	}
	return out
}

func netLongShortDBToRows(rows []mongo.NetLongShortDBRow) []data.NetLongShortRow {
	out := make([]data.NetLongShortRow, len(rows))
	for i, r := range rows {
		out[i] = data.NetLongShortRow{OpenDate: r.ID.Unix(), NetLongs: r.NetLongs, NetShorts: r.NetShorts}
	}
	return out
}

// TrueRetailService serves trueRetailLongShort (single exchange).
type TrueRetailService struct {
	mongo *mongo.Client
	redis *redisstore.Client
}

func NewTrueRetailService(m *mongo.Client, r *redisstore.Client) *TrueRetailService {
	return &TrueRetailService{mongo: m, redis: r}
}

// Get returns merged rows for true retail (longPct, shortPct).
func (s *TrueRetailService) Get(ctx context.Context, params IndicatorQueryParams) ([]data.TrueRetailRow, error) {
	if len(params.Exchanges) == 0 {
		return nil, nil
	}
	exchange := params.Exchanges[0]
	symbol := catalog.GetSymbol(exchange, params.Coin)
	redisRows, err := s.redis.GetTrueRetailData(ctx, exchange, symbol, params.Timeframe, params.StartTime, params.EndTime)
	if err != nil {
		return nil, err
	}
	redisData := trueRetailRedisToRows(redisRows)
	// Data is stored at 5-min interval (Python: collection_interval_in_second = 300).
	dbStart := data.FindFirstMissingDateTrueRetail(redisData, params.StartTime, params.EndTime, constants.CollectionIntervalFiveMin)
	var dbData []data.TrueRetailRow
	if dbStart != nil {
		dbRaw, err := s.mongo.GetTrueRetailData(ctx, exchange, symbol, params.Timeframe, *dbStart, params.StartTime, params.EndTime)
		if err != nil {
			return nil, err
		}
		dbData = trueRetailDBToRows(dbRaw)
	}
	merged := data.MergeTrueRetail(redisData, dbData)
	return ApplyLimitAndSort(merged, params.Sort, params.Limit), nil
}

func trueRetailRedisToRows(rows []redisstore.TrueRetailDataRow) []data.TrueRetailRow {
	out := make([]data.TrueRetailRow, len(rows))
	for i, r := range rows {
		out[i] = data.TrueRetailRow{OpenDate: r.OpenDate, LongPct: r.LongAccountPct, ShortPct: r.ShortAccountPct}
	}
	return out
}

func trueRetailDBToRows(rows []mongo.TrueRetailDBRow) []data.TrueRetailRow {
	out := make([]data.TrueRetailRow, len(rows))
	for i, r := range rows {
		out[i] = data.TrueRetailRow{OpenDate: r.ID.Unix(), LongPct: r.LongAccountPct, ShortPct: r.ShortAccountPct}
	}
	return out
}

// WhaleRetailService serves whaleRetailDelta (single exchange).
type WhaleRetailService struct {
	mongo *mongo.Client
	redis *redisstore.Client
}

func NewWhaleRetailService(m *mongo.Client, r *redisstore.Client) *WhaleRetailService {
	return &WhaleRetailService{mongo: m, redis: r}
}

// Get returns merged rows for whale retail (whaleRetailDelta = rwValue).
func (s *WhaleRetailService) Get(ctx context.Context, params IndicatorQueryParams) ([]data.WhaleRetailRow, error) {
	if len(params.Exchanges) == 0 {
		return nil, nil
	}
	exchange := params.Exchanges[0]
	symbol := catalog.GetSymbol(exchange, params.Coin)
	redisRows, err := s.redis.GetWhaleRetailData(ctx, exchange, symbol, params.Timeframe, params.StartTime, params.EndTime)
	if err != nil {
		return nil, err
	}
	redisData := whaleRetailRedisToRows(redisRows)
	// Data is stored at 5-min interval (Python: collection_interval_in_second = 300).
	dbStart := data.FindFirstMissingDateWhaleRetail(redisData, params.StartTime, params.EndTime, constants.CollectionIntervalFiveMin)
	var dbData []data.WhaleRetailRow
	if dbStart != nil {
		dbRaw, err := s.mongo.GetWhaleRetailData(ctx, exchange, symbol, params.Timeframe, *dbStart, params.StartTime, params.EndTime)
		if err != nil {
			return nil, err
		}
		dbData = whaleRetailDBToRows(dbRaw)
	}
	merged := data.MergeWhaleRetail(redisData, dbData)
	if len(merged) > params.Limit {
		merged = merged[len(merged)-params.Limit:]
	}
	return merged, nil
}

func whaleRetailRedisToRows(rows []redisstore.WhaleRetailDataRow) []data.WhaleRetailRow {
	out := make([]data.WhaleRetailRow, len(rows))
	for i, r := range rows {
		out[i] = data.WhaleRetailRow{OpenDate: r.OpenDate, RWValue: r.RWValue}
	}
	return out
}

func whaleRetailDBToRows(rows []mongo.WhaleRetailDBRow) []data.WhaleRetailRow {
	out := make([]data.WhaleRetailRow, len(rows))
	for i, r := range rows {
		out[i] = data.WhaleRetailRow{OpenDate: r.ID.Unix(), RWValue: r.RWValue}
	}
	return out
}
