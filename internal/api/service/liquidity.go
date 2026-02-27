package service

import (
	"context"

	"bitbucket.org/hyblock/go-api/internal/data"
	"bitbucket.org/hyblock/go-api/internal/store/mongo"
	redisstore "bitbucket.org/hyblock/go-api/internal/store/redis"
	"bitbucket.org/hyblock/go-api/pkg/constants"
)

// LiquidationService serves all liquidation/orderflow indicators that use global_liquidations (longLiquidation, shortLiquidation).
// One service per collection keeps fetch/merge/aggregate logic in one place.
type LiquidationService struct {
	mongo *mongo.Client
	redis *redisstore.Client
}

// NewLiquidationService creates the service with injected stores.
func NewLiquidationService(mongo *mongo.Client, redis *redisstore.Client) *LiquidationService {
	return &LiquidationService{mongo: mongo, redis: redis}
}

// Get returns liquidation rows. Pass field to fetch only that field from Mongo (smaller payload); Redis still returns full value.
func (s *LiquidationService) Get(ctx context.Context, params IndicatorQueryParams) ([]data.LiquidationRow, error) {
	buckets := params.Buckets
	if len(buckets) == 0 {
		buckets = []string{"all"}
	}
	mergedPerExchange, err := FetchPerExchange(ctx, params.Exchanges, params.Coin, func(ctx context.Context, _ int, exchange, symbol string) ([]data.LiquidationRow, error) {
		redisRows, err := s.redis.GetLiquidationData(ctx, exchange, symbol, params.Timeframe, params.StartTime.Unix(), params.EndTime.Unix(), buckets)
		if err != nil {
			return nil, err
		}
		dbStart := data.FindFirstMissingDateLiquidation(redisRows, params.StartTime.Unix(), params.EndTime.Unix(), int64(params.Interval.Seconds()))
		var dbData []data.LiquidationRow
		if dbStart != nil {
			dbRaw, err := s.mongo.GetLiquidationData(ctx, exchange, symbol, params.Timeframe, *dbStart, params.StartTime.Unix(), params.EndTime.Unix(), buckets)
			if err != nil {
				return nil, err
			}
			dbData = dbRowsToLiquidationRows(dbRaw)
		}
		merged := data.MergeLiquidation(redisRows, dbData)
		return data.FillMissingLiquidationCandles(merged, params.StartTime.Unix(), params.EndTime.Unix(), int64(params.Interval.Seconds())), nil
	})
	if err != nil {
		return nil, err
	}

	var agg []data.LiquidationRow
	if len(params.Exchanges) == 1 {
		agg = mergedPerExchange[0]
	} else {
		agg = data.AggregateLiquidation(mergedPerExchange, params.StartTime.Unix(), params.EndTime.Unix(), int64(params.Interval.Seconds()))
	}

	agg = ApplyLimitAndSort(agg, params.Sort, params.Limit)
	if params.AdvanceFilter == constants.AdvanceFilterNormalize && len(agg) > 0 {
		agg = normalizeLiquidationRows(agg)
	}
	return agg, nil
}

func normalizeLiquidationRows(rows []data.LiquidationRow) []data.LiquidationRow {
	if len(rows) == 0 {
		return rows
	}
	out := make([]data.LiquidationRow, len(rows))

	minL, maxL := data.Float64Val(rows[0].LongLiquidation), data.Float64Val(rows[0].LongLiquidation)
	minS, maxS := data.Float64Val(rows[0].ShortLiquidation), data.Float64Val(rows[0].ShortLiquidation)
	for _, r := range rows[1:] {
		b := data.Float64Val(r.LongLiquidation)
		if b < minL {
			minL = b
		}
		if b > maxL {
			maxL = b
		}
		s := data.Float64Val(r.ShortLiquidation)
		if s < minS {
			minS = s
		}
		if s > maxS {
			maxS = s
		}
	}
	spanL := maxL - minL
	spanS := maxS - minS
	for i, r := range rows {
		out[i] = data.LiquidationRow{OpenDate: r.OpenDate}
		l, s := data.Float64Val(r.LongLiquidation), data.Float64Val(r.ShortLiquidation)
		if spanL != 0 {
			v := (l - minL) / spanL * 100
			out[i].LongLiquidation = &v
		} else {
			out[i].LongLiquidation = data.Float64Ptr(l)
		}
		if spanS != 0 {
			v := (s - minS) / spanS * 100
			out[i].ShortLiquidation = &v
		} else {
			out[i].ShortLiquidation = data.Float64Ptr(s)
		}
	}
	return out
}

// dbRowsToCVDRows converts Mongo CVD documents to data.CVDRow (Mongo returns both fields; we apply field mask).
func dbRowsToLiquidationRows(rows []mongo.LiquidationDBRow) []data.LiquidationRow {
	out := make([]data.LiquidationRow, len(rows))
	for i, r := range rows {
		out[i] = dbRowToLiquidationRow(r.ID.Unix(), r.LongLiquidation, r.ShortLiquidation)
	}
	return out
}

func dbRowToLiquidationRow(openDate int64, longLiquidation, shortLiquidation float64) data.LiquidationRow {
	row := data.LiquidationRow{OpenDate: openDate}
	row.LongLiquidation = data.Float64Ptr(longLiquidation)
	row.ShortLiquidation = data.Float64Ptr(shortLiquidation)
	return row
}
