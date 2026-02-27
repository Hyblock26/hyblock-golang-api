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
	if collection == constants.CollectionOneHour(constants.CollectionTopTradersPos, params.Timeframe) {
		indicator = constants.IndicatorTopTraderPos
	}
	redisData, err := getTopTraderRedisRows(ctx, s.redis, indicator, exchange, symbol, params.Timeframe, params.StartTime.Unix(), params.EndTime.Unix())
	if err != nil {
		return nil, err
	}
	// Data is stored at 5-min interval (Python: collection_interval_in_second = 300).
	collectionInterval := constants.CollectionIntervalFiveMin
	dbStart := data.FindFirstMissingDateTopTrader(redisData, params.StartTime.Unix(), params.EndTime.Unix(), collectionInterval)
	var dbData []data.TopTraderRow
	if dbStart != nil {
		dbRaw, err := s.mongo.GetTopTraderData(ctx, exchange, symbol, params.Timeframe, *dbStart, params.StartTime.Unix(), params.EndTime.Unix(), collection)
		if err != nil {
			return nil, err
		}
		dbData = topTraderDBToRows(dbRaw)
	}
	m := data.MergeTopTrader(redisData, dbData)
	merged := data.FillMissingTopTraderCandles(m, params.StartTime.Unix(), params.EndTime.Unix(), collectionInterval)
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
		lp, sp, ls := r.LongAccountPct, r.ShortAccountPct, r.LongShortRatio
		out = append(out, data.TopTraderRow{OpenDate: r.OpenDate, LongPct: &lp, ShortPct: &sp, LsRatio: &ls})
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
		lp, sp, ls := r.LongAccountPct, r.ShortAccountPct, r.LongShortRatio
		out = append(out, data.TopTraderRow{OpenDate: openDate, LongPct: &lp, ShortPct: &sp, LsRatio: &ls})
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
	redisData, err := getGlobalAccountsRedisRows(ctx, s.redis, exchange, symbol, params.Timeframe, params.StartTime.Unix(), params.EndTime.Unix())
	if err != nil {
		return nil, err
	}
	// Data is stored at 5-min interval (Python: collection_interval_in_second = 300).
	dbStart := data.FindFirstMissingDateTopTrader(redisData, params.StartTime.Unix(), params.EndTime.Unix(), constants.CollectionIntervalFiveMin)
	var dbData []data.TopTraderRow
	if dbStart != nil {
		dbRaw, err := s.mongo.GetGlobalAccountsData(ctx, exchange, symbol, params.Timeframe, *dbStart, params.StartTime.Unix(), params.EndTime.Unix())
		if err != nil {
			return nil, err
		}
		dbData = globalAccountsDBToRows(dbRaw)
	}
	m := data.MergeTopTrader(redisData, dbData)
	merged := data.FillMissingTopTraderCandles(m, params.StartTime.Unix(), params.EndTime.Unix(), constants.CollectionIntervalFiveMin)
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
		lp, sp, ls := r.LongAccountPct, r.ShortAccountPct, r.LongShortRatio
		out[i] = data.TopTraderRow{OpenDate: r.OpenDate, LongPct: &lp, ShortPct: &sp, LsRatio: &ls}
	}
	return out
}

func globalAccountsDBToRows(rows []mongo.GlobalAccountsDBRow) []data.TopTraderRow {
	out := make([]data.TopTraderRow, len(rows))
	for i, r := range rows {
		lp, sp, ls := r.LongAccountPct, r.ShortAccountPct, r.LongShortRatio
		out[i] = data.TopTraderRow{OpenDate: r.ID.Unix(), LongPct: &lp, ShortPct: &sp, LsRatio: &ls}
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
		redisRows, err := s.redis.GetNetLongShortData(ctx, exchange, symbol, params.Timeframe, params.StartTime.Unix(), params.EndTime.Unix())
		if err != nil {
			return nil, err
		}
		redisData := netLongShortRedisToRows(redisRows)
		dbStart := data.FindFirstMissingDateNetLongShort(redisData, params.StartTime.Unix(), params.EndTime.Unix(), int64(params.Interval.Seconds()))
		var dbData []data.NetLongShortRow
		if dbStart != nil {
			dbRaw, err := s.mongo.GetNetLongShortData(ctx, exchange, symbol, params.Timeframe, *dbStart, params.StartTime.Unix(), params.EndTime.Unix())
			if err != nil {
				return nil, err
			}
			dbData = netLongShortDBToRows(dbRaw)
		}
		m := data.MergeNetLongShort(redisData, dbData)
		return data.FillMissingNetLongShortCandles(m, params.StartTime.Unix(), params.EndTime.Unix(), int64(params.Interval.Seconds())), nil
	})
	if err != nil {
		return nil, err
	}

	var agg []data.NetLongShortRow
	if len(params.Exchanges) == 1 {
		agg = merged[0]
	} else {
		agg = data.AggregateNetLongShort(merged, params.StartTime.Unix(), params.EndTime.Unix(), int64(params.Interval.Seconds()))
	}

	agg = ApplyLimitAndSort(agg, params.Sort, params.Limit)
	return agg, nil
}

func netLongShortRedisToRows(rows []redisstore.NetLongShortDataRow) []data.NetLongShortRow {
	out := make([]data.NetLongShortRow, len(rows))
	for i, r := range rows {
		nl, ns := r.NetLongs, r.NetShorts
		out[i] = data.NetLongShortRow{OpenDate: r.OpenDate, NetLongs: &nl, NetShorts: &ns}
	}
	return out
}

func netLongShortDBToRows(rows []mongo.NetLongShortDBRow) []data.NetLongShortRow {
	out := make([]data.NetLongShortRow, len(rows))
	for i, r := range rows {
		nl, ns := r.NetLongs, r.NetShorts
		out[i] = data.NetLongShortRow{OpenDate: r.ID.Unix(), NetLongs: &nl, NetShorts: &ns}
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
	redisRows, err := s.redis.GetTrueRetailData(ctx, exchange, symbol, params.Timeframe, params.StartTime.Unix(), params.EndTime.Unix())
	if err != nil {
		return nil, err
	}
	redisData := trueRetailRedisToRows(redisRows)
	// Data is stored at 5-min interval (Python: collection_interval_in_second = 300).
	dbStart := data.FindFirstMissingDateTrueRetail(redisData, params.StartTime.Unix(), params.EndTime.Unix(), constants.CollectionIntervalFiveMin)
	var dbData []data.TrueRetailRow
	if dbStart != nil {
		dbRaw, err := s.mongo.GetTrueRetailData(ctx, exchange, symbol, params.Timeframe, *dbStart, params.StartTime.Unix(), params.EndTime.Unix())
		if err != nil {
			return nil, err
		}
		dbData = trueRetailDBToRows(dbRaw)
	}
	m := data.MergeTrueRetail(redisData, dbData)
	merged := data.FillMissingTrueRetailCandles(m, params.StartTime.Unix(), params.EndTime.Unix(), constants.CollectionIntervalFiveMin)
	return ApplyLimitAndSort(merged, params.Sort, params.Limit), nil
}

func trueRetailRedisToRows(rows []redisstore.TrueRetailDataRow) []data.TrueRetailRow {
	out := make([]data.TrueRetailRow, len(rows))
	for i, r := range rows {
		lp, sp := r.LongAccountPct, r.ShortAccountPct
		out[i] = data.TrueRetailRow{OpenDate: r.OpenDate, LongPct: &lp, ShortPct: &sp}
	}
	return out
}

func trueRetailDBToRows(rows []mongo.TrueRetailDBRow) []data.TrueRetailRow {
	out := make([]data.TrueRetailRow, len(rows))
	for i, r := range rows {
		lp, sp := r.LongAccountPct, r.ShortAccountPct
		out[i] = data.TrueRetailRow{OpenDate: r.ID.Unix(), LongPct: &lp, ShortPct: &sp}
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
	redisRows, err := s.redis.GetWhaleRetailData(ctx, exchange, symbol, params.Timeframe, params.StartTime.Unix(), params.EndTime.Unix())
	if err != nil {
		return nil, err
	}
	redisData := whaleRetailRedisToRows(redisRows)
	// Data is stored at 5-min interval (Python: collection_interval_in_second = 300).
	dbStart := data.FindFirstMissingDateWhaleRetail(redisData, params.StartTime.Unix(), params.EndTime.Unix(), constants.CollectionIntervalFiveMin)
	var dbData []data.WhaleRetailRow
	if dbStart != nil {
		dbRaw, err := s.mongo.GetWhaleRetailData(ctx, exchange, symbol, params.Timeframe, *dbStart, params.StartTime.Unix(), params.EndTime.Unix())
		if err != nil {
			return nil, err
		}
		dbData = whaleRetailDBToRows(dbRaw)
	}
	m := data.MergeWhaleRetail(redisData, dbData)
	merged := data.FillMissingWhaleRetailCandles(m, params.StartTime.Unix(), params.EndTime.Unix(), constants.CollectionIntervalFiveMin)
	if len(merged) > params.Limit {
		merged = merged[len(merged)-params.Limit:]
	}
	return merged, nil
}

func whaleRetailRedisToRows(rows []redisstore.WhaleRetailDataRow) []data.WhaleRetailRow {
	out := make([]data.WhaleRetailRow, len(rows))
	for i, r := range rows {
		rw := r.RWValue
		out[i] = data.WhaleRetailRow{OpenDate: r.OpenDate, RWValue: &rw}
	}
	return out
}

func whaleRetailDBToRows(rows []mongo.WhaleRetailDBRow) []data.WhaleRetailRow {
	out := make([]data.WhaleRetailRow, len(rows))
	for i, r := range rows {
		rw := r.RWValue
		out[i] = data.WhaleRetailRow{OpenDate: r.ID.Unix(), RWValue: &rw}
	}
	return out
}
