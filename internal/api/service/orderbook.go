package service

import (
	"context"

	"bitbucket.org/hyblock/go-api/internal/data"
	"bitbucket.org/hyblock/go-api/internal/store/mongo"
	redisstore "bitbucket.org/hyblock/go-api/internal/store/redis"
)

// OrderbookParams holds validated query params for orderbook endpoints (per-coin and global).
type OrderbookParams struct {
	Coin          string
	Exchanges     []string
	StartTime     int64
	EndTime       int64
	Interval      int64
	Timeframe     string
	Limit         int
	Sort          string   // asc | desc
	MarketTypes   string   // all | perp_stable | perp_coin
	AdvanceFilter string   // none | normalize
	Depth         []string // e.g. ["quoteLevel"] or ["depth1","depth5"]; nil for default
}

// OrderbookService serves per-coin orderbook endpoints (bidAsk, bidAskRatio, etc.).
type OrderbookService struct {
	mongo *mongo.Client
	redis *redisstore.Client
}

func NewOrderbookService(m *mongo.Client, r *redisstore.Client) *OrderbookService {
	return &OrderbookService{mongo: m, redis: r}
}

// Get returns merged and aggregated bid/ask rows for orderbook (per-coin).
func (s *OrderbookService) Get(ctx context.Context, params OrderbookParams) ([]data.BidAskRow, error) {
	merged, err := FetchPerExchange(ctx, params.Exchanges, params.Coin, func(ctx context.Context, _ int, exchange, symbol string) ([]data.BidAskRow, error) {
		redisData, err := getOrderbookRedisRows(ctx, s.redis, exchange, symbol, params.Timeframe, params.StartTime, params.EndTime, params.Depth)
		if err != nil {
			return nil, err
		}
		dbStart := data.FindFirstMissingDateBidAsk(redisData, params.StartTime, params.EndTime, params.Interval)
		var dbData []data.BidAskRow
		if dbStart != nil {
			dbRaw, err := s.mongo.GetOrderbookData(ctx, exchange, symbol, params.Timeframe, *dbStart, params.StartTime, params.EndTime, params.Depth)
			if err != nil {
				return nil, err
			}
			dbData = orderbookDBToRows(dbRaw)
		}
		m := data.MergeBidAsk(redisData, dbData)
		return data.FillMissingBidAskCandles(m, params.StartTime, params.EndTime, params.Interval), nil
	})
	if err != nil {
		return nil, err
	}
	var agg []data.BidAskRow
	if len(params.Exchanges) == 1 {
		agg = merged[0]
	} else {
		agg = data.AggregateBidAsk(merged, params.StartTime, params.EndTime, params.Interval)
	}
	return ApplyLimitAndSort(agg, params.Sort, params.Limit), nil
}

func getOrderbookRedisRows(ctx context.Context, r *redisstore.Client, exchange, symbol, timeframe string, startTime, endTime int64, depth []string) ([]data.BidAskRow, error) {
	rows, err := r.GetOrderbookData(ctx, exchange, symbol, timeframe, startTime, endTime, depth)
	if err != nil {
		return nil, err
	}
	return orderbookRedisToRows(rows), nil
}

func getGlobalOrderbookRedisRows(ctx context.Context, r *redisstore.Client, exchange, symbol, timeframe string, startTime, endTime int64, depth []string) ([]data.BidAskRow, error) {
	rows, err := r.GetGlobalOrderbookData(ctx, exchange, symbol, timeframe, startTime, endTime, depth)
	if err != nil {
		return nil, err
	}
	return orderbookRedisToRows(rows), nil
}

func orderbookRedisToRows(rows []redisstore.BidAskDataRow) []data.BidAskRow {
	out := make([]data.BidAskRow, len(rows))
	for i, r := range rows {
		bid, ask, bbp, bap, max, count, ts := r.Bid, r.Ask, r.BestBidPrice, r.BestAskPrice, r.Max, r.Count, r.TotalSpread
		out[i] = data.BidAskRow{
			OpenDate: r.OpenDate, Bid: &bid, Ask: &ask,
			BestBidPrice: &bbp, BestAskPrice: &bap,
			Max: &max, Count: &count, TotalSpread: &ts,
		}
	}
	return out
}

func orderbookDBToRows(rows []mongo.BidAskDBRow) []data.BidAskRow {
	out := make([]data.BidAskRow, len(rows))
	for i, r := range rows {
		bid, ask, bbp, bap, max, count, ts := r.Bid, r.Ask, r.BestBidPrice, r.BestAskPrice, r.Max, r.Count, r.TotalSpread
		out[i] = data.BidAskRow{
			OpenDate: r.ID.Unix(), Bid: &bid, Ask: &ask,
			BestBidPrice: &bbp, BestAskPrice: &bap,
			Max: &max, Count: &count, TotalSpread: &ts,
		}
	}
	return out
}

// GlobalOrderbookService serves global orderbook endpoints.
type GlobalOrderbookService struct {
	mongo *mongo.Client
	redis *redisstore.Client
}

func NewGlobalOrderbookService(m *mongo.Client, r *redisstore.Client) *GlobalOrderbookService {
	return &GlobalOrderbookService{mongo: m, redis: r}
}

// Get returns merged and aggregated bid/ask rows for global orderbook.
func (s *GlobalOrderbookService) Get(ctx context.Context, params OrderbookParams) ([]data.BidAskRow, error) {
	merged, err := FetchPerExchange(ctx, params.Exchanges, params.Coin, func(ctx context.Context, _ int, exchange, symbol string) ([]data.BidAskRow, error) {
		redisData, err := getGlobalOrderbookRedisRows(ctx, s.redis, exchange, symbol, params.Timeframe, params.StartTime, params.EndTime, params.Depth)
		if err != nil {
			return nil, err
		}
		dbStart := data.FindFirstMissingDateBidAsk(redisData, params.StartTime, params.EndTime, params.Interval)
		var dbData []data.BidAskRow
		if dbStart != nil {
			// Global orderbook collection stores docs with metaData.symbol = "all_coins" (same as Python).
			dbRaw, err := s.mongo.GetGlobalOrderbookData(ctx, exchange, "all_coins", params.Timeframe, *dbStart, params.StartTime, params.EndTime, params.Depth)
			if err != nil {
				return nil, err
			}
			dbData = orderbookDBToRows(dbRaw)
		}
		m := data.MergeBidAsk(redisData, dbData)
		return data.FillMissingBidAskCandles(m, params.StartTime, params.EndTime, params.Interval), nil
	})
	if err != nil {
		return nil, err
	}
	var agg []data.BidAskRow
	if len(params.Exchanges) == 1 {
		agg = merged[0]
	} else {
		agg = data.AggregateBidAsk(merged, params.StartTime, params.EndTime, params.Interval)
	}
	return ApplyLimitAndSort(agg, params.Sort, params.Limit), nil
}
