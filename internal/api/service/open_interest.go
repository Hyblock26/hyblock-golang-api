package service

import (
	"context"

	"bitbucket.org/hyblock/go-api/internal/data"
	"bitbucket.org/hyblock/go-api/internal/store/mongo"
	redisstore "bitbucket.org/hyblock/go-api/internal/store/redis"
	"bitbucket.org/hyblock/go-api/pkg/constants"
)

// OpenInterestService serves openInterest, openInterestDelta, anchoredOIDelta (multi-exchange).
type OpenInterestService struct {
	mongo *mongo.Client
	redis *redisstore.Client
}

func NewOpenInterestService(m *mongo.Client, r *redisstore.Client) *OpenInterestService {
	return &OpenInterestService{mongo: m, redis: r}
}

// Get returns merged and aggregated OHLC open interest rows.
func (s *OpenInterestService) Get(ctx context.Context, params IndicatorQueryParams) ([]data.OpenInterestRow, error) {
	merged, err := FetchPerExchange(ctx, params.Exchanges, params.Coin, func(ctx context.Context, _ int, exchange, symbol string) ([]data.OpenInterestRow, error) {
		redisRows, err := s.redis.GetOpenInterestData(ctx, exchange, symbol, params.Timeframe, params.StartTime.Unix(), params.EndTime.Unix())
		if err != nil {
			return nil, err
		}
		redisData := oiRedisToRows(redisRows)
		dbStart := data.FindFirstMissingDateOpenInterest(redisData, params.StartTime.Unix(), params.EndTime.Unix(), int64(params.Interval.Seconds()))
		var dbData []data.OpenInterestRow
		if dbStart != nil {
			dbRaw, err := s.mongo.GetOpenInterestData(ctx, exchange, symbol, params.Timeframe, *dbStart, params.StartTime.Unix(), params.EndTime.Unix())
			if err != nil {
				return nil, err
			}
			dbData = oiDBToRows(dbRaw)
		}
		merged := data.MergeOpenInterest(redisData, dbData)
		return data.FillMissingOpenInterestCandles(merged, params.StartTime.Unix(), params.EndTime.Unix(), int64(params.Interval.Seconds())), nil
	})
	if err != nil {
		return nil, err
	}
	var agg []data.OpenInterestRow
	if len(params.Exchanges) == 1 {
		agg = merged[0]
	} else {
		agg = data.AggregateOpenInterest(merged, params.StartTime.Unix(), params.EndTime.Unix(), int64(params.Interval.Seconds()))
	}
	agg = ApplyLimitAndSort(agg, params.Sort, params.Limit)
	return agg, nil
}

// GetOpenInterestDelta returns delta (close - open) per row, optionally with advanceFilter anchor.
func (s *OpenInterestService) GetOpenInterestDelta(ctx context.Context, params IndicatorQueryParams, advanceFilter string, originalOpenTime int64) ([]data.OpenInterestDeltaRow, error) {
	rows, err := s.Get(ctx, params)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	if advanceFilter != "" && advanceFilter != "none" {
		if sec, ok := constants.AnchorSeconds(advanceFilter); ok && sec > 0 {
			accumulated := data.AccumulateAnchorOIDelta(rows, sec)
			return data.SliceOIDeltaFromOpenTime(accumulated, originalOpenTime), nil
		}
	}
	out := data.ToOpenInterestDelta(rows)
	if len(out) > params.Limit {
		out = out[len(out)-params.Limit:]
	}
	return out, nil
}

// GetAnchoredOIDelta returns cumulative OI delta over anchor period.
func (s *OpenInterestService) GetAnchoredOIDelta(ctx context.Context, params IndicatorQueryParams, anchor string, originalOpenTime int64) ([]data.OpenInterestDeltaRow, error) {
	rows, err := s.Get(ctx, params)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	sec := int64(86400)
	if s, ok := constants.AnchorSeconds(anchor); ok {
		sec = s
	}
	accumulated := data.AccumulateAnchorOIDelta(rows, sec)
	return data.SliceOIDeltaFromOpenTime(accumulated, originalOpenTime), nil
}

func oiRedisToRows(rows []redisstore.OpenInterestDataRow) []data.OpenInterestRow {
	out := make([]data.OpenInterestRow, len(rows))
	for i, r := range rows {
		o, h, l, c := r.Open, r.High, r.Low, r.Close
		out[i] = data.OpenInterestRow{OpenDate: r.OpenDate, Open: &o, High: &h, Low: &l, Close: &c}
	}
	return out
}

func oiDBToRows(rows []mongo.OpenInterestDBRow) []data.OpenInterestRow {
	out := make([]data.OpenInterestRow, len(rows))
	for i, r := range rows {
		o, h, l, c := r.Open, r.High, r.Low, r.Close
		out[i] = data.OpenInterestRow{OpenDate: r.ID.Unix(), Open: &o, High: &h, Low: &l, Close: &c}
	}
	return out
}
