package service

import (
	"context"

	"bitbucket.org/hyblock/go-api/internal/data"
	"bitbucket.org/hyblock/go-api/internal/store/mongo"
	redisstore "bitbucket.org/hyblock/go-api/internal/store/redis"
	"bitbucket.org/hyblock/go-api/pkg/constants"
)

// FearGreedService serves fearAndGreed (single exchange; collection interval 1d).
type FearGreedService struct {
	mongo *mongo.Client
	redis *redisstore.Client
}

func NewFearGreedService(m *mongo.Client, r *redisstore.Client) *FearGreedService {
	return &FearGreedService{mongo: m, redis: r}
}

// Get returns merged fear and greed rows (value 0-100). Uses 1d interval for DB/merge.
func (s *FearGreedService) Get(ctx context.Context, params IndicatorQueryParams) ([]data.FearGreedRow, error) {
	if len(params.Exchanges) == 0 {
		return nil, nil
	}
	exchange := params.Exchanges[0]
	symbol := constants.GetSymbol(exchange, params.Coin)
	interval := int64(86400) // 1d collection interval
	redisRows, err := s.redis.GetFearGreedData(ctx, exchange, symbol, params.Timeframe, params.StartTime, params.EndTime)
	if err != nil {
		return nil, err
	}
	redisData := fearGreedRedisToRows(redisRows)
	dbStart := data.FindFirstMissingDateFearGreed(redisData, params.StartTime, params.EndTime, interval)
	var dbData []data.FearGreedRow
	if dbStart != nil {
		dbRaw, err := s.mongo.GetFearGreedData(ctx, *dbStart, params.EndTime)
		if err != nil {
			return nil, err
		}
		dbData = fearGreedDBToRows(dbRaw)
	}
	merged := data.MergeFearGreed(redisData, dbData)
	if len(merged) > params.Limit {
		merged = merged[len(merged)-params.Limit:]
	}
	return merged, nil
}

func fearGreedRedisToRows(rows []redisstore.FearGreedDataRow) []data.FearGreedRow {
	out := make([]data.FearGreedRow, len(rows))
	for i, r := range rows {
		out[i] = data.FearGreedRow{OpenDate: r.OpenDate, Value: r.Value}
	}
	return out
}

func fearGreedDBToRows(rows []mongo.FearGreedDBRow) []data.FearGreedRow {
	out := make([]data.FearGreedRow, len(rows))
	for i, r := range rows {
		out[i] = data.FearGreedRow{OpenDate: r.ID.Unix(), Value: r.Value}
	}
	return out
}

// UserBotRatioService serves userBotRatio (single exchange).
type UserBotRatioService struct {
	mongo *mongo.Client
	redis *redisstore.Client
}

func NewUserBotRatioService(m *mongo.Client, r *redisstore.Client) *UserBotRatioService {
	return &UserBotRatioService{mongo: m, redis: r}
}

// Get returns merged user/bot ratio rows. Uses 1m interval.
func (s *UserBotRatioService) Get(ctx context.Context, params IndicatorQueryParams) ([]data.UserBotRatioRow, error) {
	if len(params.Exchanges) == 0 {
		return nil, nil
	}
	exchange := params.Exchanges[0]
	symbol := constants.GetSymbol(exchange, params.Coin)
	redisRows, err := s.redis.GetUserBotRatioData(ctx, exchange, symbol, params.Timeframe, params.StartTime, params.EndTime)
	if err != nil {
		return nil, err
	}
	redisData := userBotRatioRedisToRows(redisRows)
	dbStart := data.FindFirstMissingDateUserBotRatio(redisData, params.StartTime, params.EndTime, params.Interval)
	var dbData []data.UserBotRatioRow
	if dbStart != nil {
		dbRaw, err := s.mongo.GetUserBotRatioData(ctx, *dbStart, params.EndTime, 60)
		if err != nil {
			return nil, err
		}
		dbData = userBotRatioDBToRows(dbRaw)
	}
	merged := data.MergeUserBotRatio(redisData, dbData)
	if len(merged) > params.Limit {
		merged = merged[len(merged)-params.Limit:]
	}
	return merged, nil
}

func userBotRatioRedisToRows(rows []redisstore.UserBotRatioDataRow) []data.UserBotRatioRow {
	out := make([]data.UserBotRatioRow, len(rows))
	for i, r := range rows {
		out[i] = data.UserBotRatioRow{OpenDate: r.OpenDate, Users: r.Users, Bots: r.Bots, UbRatio: r.UbRatio}
	}
	return out
}

func userBotRatioDBToRows(rows []mongo.UserBotRatioDBRow) []data.UserBotRatioRow {
	out := make([]data.UserBotRatioRow, len(rows))
	for i, r := range rows {
		out[i] = data.UserBotRatioRow{OpenDate: r.ID.Unix(), Users: r.Users, Bots: r.Bots, UbRatio: r.UbRatio}
	}
	return out
}

// MarginLendingRatioService serves marginLendingRatio (single exchange; 5m collection interval).
type MarginLendingRatioService struct {
	mongo *mongo.Client
	redis *redisstore.Client
}

func NewMarginLendingRatioService(m *mongo.Client, r *redisstore.Client) *MarginLendingRatioService {
	return &MarginLendingRatioService{mongo: m, redis: r}
}

// Get returns merged margin lending ratio rows. Uses 5m (300s) interval for DB.
func (s *MarginLendingRatioService) Get(ctx context.Context, params IndicatorQueryParams) ([]data.MarginLendingRatioRow, error) {
	if len(params.Exchanges) == 0 {
		return nil, nil
	}
	exchange := params.Exchanges[0]
	symbol := constants.GetSymbol(exchange, params.Coin)
	interval := int64(300)
	redisRows, err := s.redis.GetMarginLendingRatioData(ctx, exchange, symbol, params.Timeframe, params.StartTime, params.EndTime)
	if err != nil {
		return nil, err
	}
	redisData := marginLendingRedisToRows(redisRows)
	dbStart := data.FindFirstMissingDateMarginLendingRatio(redisData, params.StartTime, params.EndTime, interval)
	var dbData []data.MarginLendingRatioRow
	if dbStart != nil {
		dbRaw, err := s.mongo.GetMarginLendingRatioData(ctx, *dbStart, params.EndTime)
		if err != nil {
			return nil, err
		}
		dbData = marginLendingDBToRows(dbRaw)
	}
	merged := data.MergeMarginLendingRatio(redisData, dbData)
	if len(merged) > params.Limit {
		merged = merged[len(merged)-params.Limit:]
	}
	return merged, nil
}

func marginLendingRedisToRows(rows []redisstore.MarginLendingRatioDataRow) []data.MarginLendingRatioRow {
	out := make([]data.MarginLendingRatioRow, len(rows))
	for i, r := range rows {
		out[i] = data.MarginLendingRatioRow{OpenDate: r.OpenDate, MarginLendingRatio: r.MarginLendingRatio}
	}
	return out
}

func marginLendingDBToRows(rows []mongo.MarginLendingRatioDBRow) []data.MarginLendingRatioRow {
	out := make([]data.MarginLendingRatioRow, len(rows))
	for i, r := range rows {
		out[i] = data.MarginLendingRatioRow{OpenDate: r.ID.Unix(), MarginLendingRatio: r.MarginLendingRatio}
	}
	return out
}
