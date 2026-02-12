package service

import (
	"context"

	"bitbucket.org/hyblock/go-api/internal/data"
	"bitbucket.org/hyblock/go-api/internal/store/mongo"
	redisstore "bitbucket.org/hyblock/go-api/internal/store/redis"
	"bitbucket.org/hyblock/go-api/pkg/constants"
)

// KlinesParams holds validated query params for /klines (single exchange).
type KlinesParams struct {
	Coin          string
	Exchange      string
	StartTime     int64
	EndTime       int64
	Interval      int64
	Timeframe     string
	Limit         int
	Sort          string // asc | desc
	AdvanceFilter string // none | normalize
}

// KlinesService implements klines (candlestick OHLC) from trade collection.
type KlinesService struct {
	mongo *mongo.Client
	redis *redisstore.Client
}

// NewKlinesService creates the service with injected stores.
func NewKlinesService(mongo *mongo.Client, redis *redisstore.Client) *KlinesService {
	return &KlinesService{mongo: mongo, redis: redis}
}

// Get returns klines (OHLC) for the single exchange.
func (s *KlinesService) Get(ctx context.Context, params KlinesParams) ([]data.TradeRow, error) {
	symbol := constants.GetSymbol(params.Exchange, params.Coin)
	redisData, err := s.redis.GetTradeData(ctx, params.Exchange, symbol, params.Timeframe, params.StartTime, params.EndTime)
	if err != nil {
		return nil, err
	}
	dbStart := data.FindFirstMissingDateTrade(redisData, params.StartTime, params.EndTime, params.Interval)
	var dbData []data.TradeRow
	if dbStart != nil {
		dbRaw, err := s.mongo.GetTradeData(ctx, params.Exchange, symbol, params.Timeframe, *dbStart, params.StartTime, params.EndTime)
		if err != nil {
			return nil, err
		}
		dbData = tradeDBToRows(dbRaw)
	}
	merged := data.MergeTrade(redisData, dbData)
	if len(merged) > params.Limit {
		merged = merged[len(merged)-params.Limit:]
	}
	if params.Sort == constants.SortDesc {
		data.ReverseSlice(merged)
	}
	if params.AdvanceFilter == constants.AdvanceFilterNormalize && len(merged) > 0 {
		merged = normalizeKlines(merged)
	}
	return merged, nil
}

// normalizeKlines min-max scales O, H, L, C to 0–100 per field.
func normalizeKlines(rows []data.TradeRow) []data.TradeRow {
	if len(rows) == 0 {
		return rows
	}
	minO, maxO := rows[0].Open, rows[0].Open
	minH, maxH := rows[0].High, rows[0].High
	minL, maxL := rows[0].Low, rows[0].Low
	minC, maxC := rows[0].Close, rows[0].Close
	for _, r := range rows[1:] {
		if r.Open < minO {
			minO = r.Open
		}
		if r.Open > maxO {
			maxO = r.Open
		}
		if r.High < minH {
			minH = r.High
		}
		if r.High > maxH {
			maxH = r.High
		}
		if r.Low < minL {
			minL = r.Low
		}
		if r.Low > maxL {
			maxL = r.Low
		}
		if r.Close < minC {
			minC = r.Close
		}
		if r.Close > maxC {
			maxC = r.Close
		}
	}
	out := make([]data.TradeRow, len(rows))
	spanO := maxO - minO
	spanH := maxH - minH
	spanL := maxL - minL
	spanC := maxC - minC
	for i, r := range rows {
		out[i] = data.TradeRow{OpenDate: r.OpenDate}
		if spanO != 0 {
			out[i].Open = (r.Open - minO) / spanO * 100
		} else {
			out[i].Open = r.Open
		}
		if spanH != 0 {
			out[i].High = (r.High - minH) / spanH * 100
		} else {
			out[i].High = r.High
		}
		if spanL != 0 {
			out[i].Low = (r.Low - minL) / spanL * 100
		} else {
			out[i].Low = r.Low
		}
		if spanC != 0 {
			out[i].Close = (r.Close - minC) / spanC * 100
		} else {
			out[i].Close = r.Close
		}
	}
	return out
}

func tradeDBToRows(rows []mongo.TradeDBRow) []data.TradeRow {
	out := make([]data.TradeRow, len(rows))
	for i, r := range rows {
		out[i] = data.TradeRow{
			OpenDate: r.ID.Unix(),
			Open:     r.Open,
			High:     r.High,
			Low:      r.Low,
			Close:    r.Close,
		}
	}
	return out
}
