package service

import (
	"context"
	"sync"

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
	merged := make([][]data.OpenInterestRow, len(params.Exchanges))
	var wg sync.WaitGroup
	errCh := make(chan error, len(params.Exchanges))
	for i, exchange := range params.Exchanges {
		wg.Add(1)
		go func(idx int, exch string) {
			defer wg.Done()
			symbol := constants.GetSymbol(exch, params.Coin)
			redisRows, err := s.redis.GetOpenInterestData(ctx, exch, symbol, params.Timeframe, params.StartTime, params.EndTime)
			if err != nil {
				errCh <- err
				return
			}
			redisData := oiRedisToRows(redisRows)
			dbStart := data.FindFirstMissingDateOpenInterest(redisData, params.StartTime, params.EndTime, params.Interval)
			var dbData []data.OpenInterestRow
			if dbStart != nil {
				dbRaw, err := s.mongo.GetOpenInterestData(ctx, exch, symbol, params.Timeframe, *dbStart, params.StartTime, params.EndTime)
				if err != nil {
					errCh <- err
					return
				}
				dbData = oiDBToRows(dbRaw)
			}
			merged[idx] = data.MergeOpenInterest(redisData, dbData)
		}(i, exchange)
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		if err != nil {
			return nil, err
		}
	}
	agg := data.AggregateOpenInterest(merged, params.StartTime, params.EndTime, params.Interval)
	if len(agg) > params.Limit {
		agg = agg[len(agg)-params.Limit:]
	}
	return agg, nil
}

// GetOpenInterestDelta returns delta (close - open) per row, optionally with advanceFilter anchor.
func (s *OpenInterestService) GetOpenInterestDelta(ctx context.Context, params IndicatorQueryParams, advanceFilter string, originalOpenTime int64) ([]data.OpenInterestDeltaRow, error) {
	rows, err := s.Get(ctx, params)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	if advanceFilter != "" && advanceFilter != "none" {
		if sec, ok := constants.AnchorSeconds[advanceFilter]; ok && sec > 0 {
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
	if s, ok := constants.AnchorSeconds[anchor]; ok {
		sec = s
	}
	accumulated := data.AccumulateAnchorOIDelta(rows, sec)
	return data.SliceOIDeltaFromOpenTime(accumulated, originalOpenTime), nil
}

func oiRedisToRows(rows []redisstore.OpenInterestDataRow) []data.OpenInterestRow {
	out := make([]data.OpenInterestRow, len(rows))
	for i, r := range rows {
		out[i] = data.OpenInterestRow{OpenDate: r.OpenDate, Open: r.Open, High: r.High, Low: r.Low, Close: r.Close}
	}
	return out
}

func oiDBToRows(rows []mongo.OpenInterestDBRow) []data.OpenInterestRow {
	out := make([]data.OpenInterestRow, len(rows))
	for i, r := range rows {
		out[i] = data.OpenInterestRow{OpenDate: r.ID.Unix(), Open: r.Open, High: r.High, Low: r.Low, Close: r.Close}
	}
	return out
}
