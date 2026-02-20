package service

import (
	"context"

	"bitbucket.org/hyblock/go-api/internal/catalog"
	"bitbucket.org/hyblock/go-api/internal/data"
	"bitbucket.org/hyblock/go-api/internal/store/mongo"
	redisstore "bitbucket.org/hyblock/go-api/internal/store/redis"
	"bitbucket.org/hyblock/go-api/pkg/constants"
)

// BvolDvolParams holds validated query params for /bvol and /dvol (single exchange).
type BvolDvolParams struct {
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

// BvolDvolService implements klines (candlestick OHLC) from trade collection.
type BvolDvolService struct {
	mongo *mongo.Client
	redis *redisstore.Client
}

// NewBvolDvolService creates the service with injected stores.
func NewBvolDvolService(mongo *mongo.Client, redis *redisstore.Client) *BvolDvolService {
	return &BvolDvolService{mongo: mongo, redis: redis}
}

// Get returns BvolDvol (OHLC) for the single exchange.
func (s *BvolDvolService) Get(ctx context.Context, params BvolDvolParams) ([]data.VolatilityRow, error) {
	symbol := catalog.GetSymbol(params.Exchange, params.Coin)
	redisData, err := s.redis.GetBvolDvolData(ctx, params.Exchange, symbol, params.Timeframe, params.StartTime, params.EndTime)
	if err != nil {
		return nil, err
	}
	dbStart := data.FindFirstMissingDateBvolDvol(redisData, params.StartTime, params.EndTime, params.Interval)
	var dbData []data.VolatilityRow
	if dbStart != nil {
		dbRaw, err := s.mongo.GetBvolDvolData(ctx, params.Exchange, symbol, params.Timeframe, *dbStart, params.StartTime, params.EndTime)
		if err != nil {
			return nil, err
		}
		dbData = bvolDvolDBToRows(dbRaw)
	}
	m := data.MergeBvolDvol(redisData, dbData)
	merged := data.FillMissingBvolDvolCandles(m, params.StartTime, params.EndTime, params.Interval)
	merged = ApplyLimitAndSort(merged, params.Sort, params.Limit)
	if params.AdvanceFilter == constants.AdvanceFilterNormalize && len(merged) > 0 {
		merged = normalizeBvolDvol(merged)
	}
	return merged, nil
}

// normalizeKlines min-max scales O, H, L, C to 0–100 per field.
func normalizeBvolDvol(rows []data.VolatilityRow) []data.VolatilityRow {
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
	out := make([]data.VolatilityRow, len(rows))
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
		out[i] = data.VolatilityRow{OpenDate: r.OpenDate, Open: &vo, High: &vh, Low: &vl, Close: &vc}
	}
	return out
}

func bvolDvolDBToRows(rows []mongo.BvolDvolDBRow) []data.VolatilityRow {
	out := make([]data.VolatilityRow, len(rows))
	for i, r := range rows {
		o, h, l, c := r.Open, r.High, r.Low, r.Close
		out[i] = data.VolatilityRow{
			OpenDate: r.ID.Unix(),
			Open:     &o,
			High:     &h,
			Low:      &l,
			Close:    &c,
		}
	}
	return out
}
