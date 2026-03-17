package service

import (
	"context"
	"fmt"

	"bitbucket.org/hyblock/go-api/internal/catalog"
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
	symbol := catalog.GetSymbol(params.Exchange, params.Coin)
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
	m := data.MergeTrade(redisData, dbData)
	fmt.Println("interval: ", params.Interval)
	merged := data.FillMissingTradeCandles(m, params.StartTime, params.EndTime, params.Interval)
	merged = ApplyLimitAndSort(merged, params.Sort, params.Limit)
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
	minO := data.Float64Val(rows[0].Open)
	maxO := minO
	minH := data.Float64Val(rows[0].High)
	maxH := minH
	minL := data.Float64Val(rows[0].Low)
	maxL := minL
	minC := data.Float64Val(rows[0].Close)
	maxC := minC
	for _, r := range rows[1:] {
		o, h, l, c := data.Float64Val(r.Open), data.Float64Val(r.High), data.Float64Val(r.Low), data.Float64Val(r.Close)
		if o < minO {
			minO = o
		}
		if o > maxO {
			maxO = o
		}
		if h < minH {
			minH = h
		}
		if h > maxH {
			maxH = h
		}
		if l < minL {
			minL = l
		}
		if l > maxL {
			maxL = l
		}
		if c < minC {
			minC = c
		}
		if c > maxC {
			maxC = c
		}
	}
	spanO := maxO - minO
	spanH := maxH - minH
	spanL := maxL - minL
	spanC := maxC - minC
	out := make([]data.TradeRow, len(rows))
	for i, r := range rows {
		o, h, l, c := data.Float64Val(r.Open), data.Float64Val(r.High), data.Float64Val(r.Low), data.Float64Val(r.Close)
		var vo, vh, vl, vc float64
		if spanO != 0 {
			vo = (o - minO) / spanO * 100
		} else {
			vo = o
		}
		if spanH != 0 {
			vh = (h - minH) / spanH * 100
		} else {
			vh = h
		}
		if spanL != 0 {
			vl = (l - minL) / spanL * 100
		} else {
			vl = l
		}
		if spanC != 0 {
			vc = (c - minC) / spanC * 100
		} else {
			vc = c
		}
		out[i] = data.TradeRow{OpenDate: r.OpenDate, Open: &vo, High: &vh, Low: &vl, Close: &vc}
	}
	return out
}

func tradeDBToRows(rows []mongo.TradeDBRow) []data.TradeRow {
	out := make([]data.TradeRow, len(rows))
	for i, r := range rows {
		o, h, l, c := r.Open, r.High, r.Low, r.Close
		out[i] = data.TradeRow{
			OpenDate: r.ID.Unix(),
			Open:     &o,
			High:     &h,
			Low:      &l,
			Close:    &c,
		}
	}
	return out
}
