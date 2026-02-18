package service

import (
	"context"

	"bitbucket.org/hyblock/go-api/internal/data"
	"bitbucket.org/hyblock/go-api/internal/store/mongo"
	redisstore "bitbucket.org/hyblock/go-api/internal/store/redis"
	"bitbucket.org/hyblock/go-api/pkg/constants"
)

// FundingRateService implements funding rate business logic (same as Python get_data).
type FundingRateService struct {
	mongo *mongo.Client
	redis *redisstore.Client
}

// NewFundingRateService creates the service with injected stores (DI).
func NewFundingRateService(mongo *mongo.Client, redis *redisstore.Client) *FundingRateService {
	return &FundingRateService{mongo: mongo, redis: redis}
}

// Get returns funding rate data for one or many exchanges (simple args or multi-exchange aggregation).
func (s *FundingRateService) Get(ctx context.Context, params IndicatorQueryParams) ([]data.FundingRow, error) {
	mergedPerExchange, err := FetchPerExchange(ctx, params.Exchanges, params.Coin, func(ctx context.Context, _ int, exchange, symbol string) ([]data.FundingRow, error) {
		redisData, err := s.redis.GetFundingRateData(ctx, exchange, symbol, params.Timeframe, params.StartTime, params.EndTime)
		if err != nil {
			return nil, err
		}
		dbStart := data.FindFirstMissingDate(redisData, params.StartTime, params.EndTime, params.Interval)
		var dbData []data.FundingRow
		if dbStart != nil {
			dbRaw, err := s.mongo.GetFundingRateData(ctx, exchange, symbol, params.Timeframe, *dbStart, params.StartTime, params.EndTime)
			if err != nil {
				return nil, err
			}
			dbData = dbRowsToFundingRows(dbRaw)
		}
		return data.MergeDBRedisData(redisData, dbData), nil
	})
	if err != nil {
		return nil, err
	}

	agg := data.AggregateNonNested(mergedPerExchange, params.StartTime, params.EndTime, params.Interval)

	if params.AggregationType == constants.AggregationAverage && len(params.Exchanges) > 0 {
		n := float64(len(params.Exchanges))
		for i := range agg {
			agg[i].FundingRate /= n
			agg[i].IndicativeFundingRate /= n
		}
	}

	agg = ApplyLimitAndSort(agg, params.Sort, params.Limit)

	if params.AdvanceFilter == constants.AdvanceFilterNormalize && len(agg) > 0 {
		agg = normalizeFundingRows(agg)
	}
	return agg, nil
}

func normalizeFundingRows(rows []data.FundingRow) []data.FundingRow {
	if len(rows) == 0 {
		return rows
	}
	minFR, maxFR := rows[0].FundingRate, rows[0].FundingRate
	minInd, maxInd := rows[0].IndicativeFundingRate, rows[0].IndicativeFundingRate
	for _, r := range rows[1:] {
		if r.FundingRate < minFR {
			minFR = r.FundingRate
		}
		if r.FundingRate > maxFR {
			maxFR = r.FundingRate
		}
		if r.IndicativeFundingRate < minInd {
			minInd = r.IndicativeFundingRate
		}
		if r.IndicativeFundingRate > maxInd {
			maxInd = r.IndicativeFundingRate
		}
	}
	spanFR := maxFR - minFR
	spanInd := maxInd - minInd
	out := make([]data.FundingRow, len(rows))
	for i, r := range rows {
		out[i] = data.FundingRow{OpenDate: r.OpenDate}
		if spanFR != 0 {
			out[i].FundingRate = (r.FundingRate - minFR) / spanFR * 100
		} else {
			out[i].FundingRate = 0
		}
		if spanInd != 0 {
			out[i].IndicativeFundingRate = (r.IndicativeFundingRate - minInd) / spanInd * 100
		} else {
			out[i].IndicativeFundingRate = 0
		}
	}
	return out
}

func dbRowsToFundingRows(rows []mongo.FundingRateDBRow) []data.FundingRow {
	out := make([]data.FundingRow, len(rows))
	for i, r := range rows {
		out[i] = data.FundingRow{
			OpenDate:              r.ID.Unix(),
			FundingRate:           r.DFundingRate,
			IndicativeFundingRate: r.DIndicativeFundingRate,
		}
	}
	return out
}
