package service

import (
	"context"
	"sync"

	"bitbucket.org/hyblock/go-api/internal/data"
	"bitbucket.org/hyblock/go-api/internal/store/mongo"
	redisstore "bitbucket.org/hyblock/go-api/internal/store/redis"
	"bitbucket.org/hyblock/go-api/pkg/constants"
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
	merged := make([][]data.BidAskRow, len(params.Exchanges))
	var wg sync.WaitGroup
	errCh := make(chan error, len(params.Exchanges))
	for i, exchange := range params.Exchanges {
		wg.Add(1)
		go func(idx int, exch string) {
			defer wg.Done()
			symbol := constants.GetSymbol(exch, params.Coin)
			redisData, err := getOrderbookRedisRows(ctx, s.redis, exch, symbol, params.Timeframe, params.StartTime, params.EndTime, params.Depth)
			if err != nil {
				errCh <- err
				return
			}
			dbStart := data.FindFirstMissingDateBidAsk(redisData, params.StartTime, params.EndTime, params.Interval)
			var dbData []data.BidAskRow
			if dbStart != nil {
				dbRaw, err := s.mongo.GetOrderbookData(ctx, exch, symbol, params.Timeframe, *dbStart, params.StartTime, params.EndTime, params.Depth)
				if err != nil {
					errCh <- err
					return
				}
				dbData = orderbookDBToRows(dbRaw)
			}
			merged[idx] = data.MergeBidAsk(redisData, dbData)
		}(i, exchange)
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		if err != nil {
			return nil, err
		}
	}
	agg := data.AggregateBidAsk(merged, params.StartTime, params.EndTime, params.Interval)
	if len(agg) > params.Limit {
		agg = agg[len(agg)-params.Limit:]
	}
	return agg, nil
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
		out[i] = data.BidAskRow{
			OpenDate: r.OpenDate, Bid: r.Bid, Ask: r.Ask,
			BestBidPrice: r.BestBidPrice, BestAskPrice: r.BestAskPrice,
			Max: r.Max, Count: r.Count, TotalSpread: r.TotalSpread,
		}
	}
	return out
}

func orderbookDBToRows(rows []mongo.BidAskDBRow) []data.BidAskRow {
	out := make([]data.BidAskRow, len(rows))
	for i, r := range rows {
		out[i] = data.BidAskRow{
			OpenDate: r.ID.Unix(), Bid: r.Bid, Ask: r.Ask,
			BestBidPrice: r.BestBidPrice, BestAskPrice: r.BestAskPrice,
			Max: r.Max, Count: r.Count, TotalSpread: r.TotalSpread,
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
	merged := make([][]data.BidAskRow, len(params.Exchanges))
	var wg sync.WaitGroup
	errCh := make(chan error, len(params.Exchanges))
	for i, exchange := range params.Exchanges {
		wg.Add(1)
		go func(idx int, exch string) {
			defer wg.Done()
			symbol := constants.GetSymbol(exch, params.Coin)
			redisData, err := getGlobalOrderbookRedisRows(ctx, s.redis, exch, symbol, params.Timeframe, params.StartTime, params.EndTime, params.Depth)
			if err != nil {
				errCh <- err
				return
			}
			dbStart := data.FindFirstMissingDateBidAsk(redisData, params.StartTime, params.EndTime, params.Interval)
			var dbData []data.BidAskRow
			if dbStart != nil {
				// Global orderbook collection stores docs with metaData.symbol = "all_coins" (same as Python).
				dbRaw, err := s.mongo.GetGlobalOrderbookData(ctx, exch, "all_coins", params.Timeframe, *dbStart, params.StartTime, params.EndTime, params.Depth)
				if err != nil {
					errCh <- err
					return
				}
				dbData = orderbookDBToRows(dbRaw)
			}
			merged[idx] = data.MergeBidAsk(redisData, dbData)
		}(i, exchange)
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		if err != nil {
			return nil, err
		}
	}
	agg := data.AggregateBidAsk(merged, params.StartTime, params.EndTime, params.Interval)
	if len(agg) > params.Limit {
		agg = agg[len(agg)-params.Limit:]
	}
	return agg, nil
}
