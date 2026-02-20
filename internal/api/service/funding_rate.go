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
		redisData, err := s.redis.GetFundingRateData(ctx, exchange, symbol, params.Timeframe, params.StartTime.Unix(), params.EndTime.Unix())
		if err != nil {
			return nil, err
		}
		dbStart := data.FindFirstMissingDate(redisData, params.StartTime.Unix(), params.EndTime.Unix(), int64(params.Interval.Seconds()))
		var dbData []data.FundingRow
		if dbStart != nil {
			dbRaw, err := s.mongo.GetFundingRateData(ctx, exchange, symbol, params.Timeframe, *dbStart, params.StartTime.Unix(), params.EndTime.Unix())
			if err != nil {
				return nil, err
			}
			dbData = dbRowsToFundingRows(dbRaw)
		}
		merged := data.MergeDBRedisData(redisData, dbData)
		return data.FillMissingFundingCandles(merged, params.StartTime.Unix(), params.EndTime.Unix(), int64(params.Interval.Seconds())), nil
	})
	if err != nil {
		return nil, err
	}

	var agg []data.FundingRow
	if len(params.Exchanges) == 1 {
		agg = mergedPerExchange[0]
	} else {
		agg = data.AggregateNonNested(mergedPerExchange, params.StartTime.Unix(), params.EndTime.Unix(), int64(params.Interval.Seconds()))
	}

	if params.AggregationType == constants.AggregationAverage && len(params.Exchanges) > 1 {
		n := float64(len(params.Exchanges))
		for i := range agg {
			if agg[i].FundingRate != nil {
				v := *agg[i].FundingRate / n
				agg[i].FundingRate = &v
			}
			if agg[i].IndicativeFundingRate != nil {
				v := *agg[i].IndicativeFundingRate / n
				agg[i].IndicativeFundingRate = &v
			}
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
	minFR, maxFR := data.Float64Val(rows[0].FundingRate), data.Float64Val(rows[0].FundingRate)
	minInd, maxInd := data.Float64Val(rows[0].IndicativeFundingRate), data.Float64Val(rows[0].IndicativeFundingRate)
	for _, r := range rows[1:] {
		v := data.Float64Val(r.FundingRate)
		if v < minFR {
			minFR = v
		}
		if v > maxFR {
			maxFR = v
		}
		w := data.Float64Val(r.IndicativeFundingRate)
		if w < minInd {
			minInd = w
		}
		if w > maxInd {
			maxInd = w
		}
	}
	spanFR := maxFR - minFR
	spanInd := maxInd - minInd
	out := make([]data.FundingRow, len(rows))
	for i, r := range rows {
		out[i] = data.FundingRow{OpenDate: r.OpenDate}
		fr := data.Float64Val(r.FundingRate)
		if spanFR != 0 {
			v := (fr - minFR) / spanFR * 100
			out[i].FundingRate = &v
		} else {
			out[i].FundingRate = data.Float64Ptr(0)
		}
		ir := data.Float64Val(r.IndicativeFundingRate)
		if spanInd != 0 {
			v := (ir - minInd) / spanInd * 100
			out[i].IndicativeFundingRate = &v
		} else {
			out[i].IndicativeFundingRate = data.Float64Ptr(0)
		}
	}
	return out
}

func dbRowsToFundingRows(rows []mongo.FundingRateDBRow) []data.FundingRow {
	out := make([]data.FundingRow, len(rows))
	for i, r := range rows {
		fr, ifr := r.DFundingRate, r.DIndicativeFundingRate
		out[i] = data.FundingRow{
			OpenDate:              r.ID.Unix(),
			FundingRate:           &fr,
			IndicativeFundingRate: &ifr,
		}
	}
	return out
}
