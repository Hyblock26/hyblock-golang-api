package service

import (
	"context"

	"bitbucket.org/hyblock/go-api/internal/data"
	"bitbucket.org/hyblock/go-api/internal/store/mongo"
	redisstore "bitbucket.org/hyblock/go-api/internal/store/redis"
	"bitbucket.org/hyblock/go-api/pkg/constants"
)

// anchorSecondsForAdvanceFilter maps volumeDelta advanceFilter and anchoredCVD anchor to seconds (uses constants.AnchorSeconds).
func anchorSecondsForAdvanceFilter(key string) int64 {
	if sec, ok := constants.AnchorSeconds(key); ok && sec > 0 {
		return sec
	}
	return 0
}

// CVDService serves all CVD/orderflow indicators that use global_cvd (buyVolume, sellVolume, volumeDelta, etc.).
// One service per collection keeps fetch/merge/aggregate logic in one place.
type CVDService struct {
	mongo *mongo.Client
	redis *redisstore.Client
}

// NewCVDService creates the service with injected stores.
func NewCVDService(mongo *mongo.Client, redis *redisstore.Client) *CVDService {
	return &CVDService{mongo: mongo, redis: redis}
}

// Get returns CVD rows. Pass field to fetch only that field from Mongo (smaller payload); Redis still returns full value.
func (s *CVDService) Get(ctx context.Context, params IndicatorQueryParams, field constants.CVDField) ([]data.CVDRow, error) {
	buckets := params.Buckets
	if len(buckets) == 0 {
		buckets = []string{"all"}
	}
	mergedPerExchange, err := FetchPerExchange(ctx, params.Exchanges, params.Coin, func(ctx context.Context, _ int, exchange, symbol string) ([]data.CVDRow, error) {
		redisRows, err := s.redis.GetCVDData(ctx, exchange, symbol, params.Timeframe, params.StartTime.Unix(), params.EndTime.Unix(), field, buckets)
		if err != nil {
			return nil, err
		}
		dbStart := data.FindFirstMissingDateCVD(redisRows, params.StartTime.Unix(), params.EndTime.Unix(), int64(params.Interval.Seconds()))
		var dbData []data.CVDRow
		if dbStart != nil {
			dbRaw, err := s.mongo.GetCVDData(ctx, exchange, symbol, params.Timeframe, *dbStart, params.StartTime.Unix(), params.EndTime.Unix(), field, buckets)
			if err != nil {
				return nil, err
			}
			dbData = dbRowsToCVDRows(dbRaw, field)
		}
		merged := data.MergeCVD(redisRows, dbData)
		return data.FillMissingCVDCandles(merged, params.StartTime.Unix(), params.EndTime.Unix(), int64(params.Interval.Seconds())), nil
	})
	if err != nil {
		return nil, err
	}

	var agg []data.CVDRow
	if len(params.Exchanges) == 1 {
		agg = mergedPerExchange[0]
	} else {
		agg = data.AggregateCVD(mergedPerExchange, params.StartTime.Unix(), params.EndTime.Unix(), int64(params.Interval.Seconds()), field)
	}

	agg = ApplyLimitAndSort(agg, params.Sort, params.Limit)
	if params.AdvanceFilter == constants.AdvanceFilterNormalize && len(agg) > 0 {
		agg = normalizeCVDRows(agg, field)
	}
	return agg, nil
}

func normalizeCVDRows(rows []data.CVDRow, field constants.CVDField) []data.CVDRow {
	if len(rows) == 0 {
		return rows
	}
	out := make([]data.CVDRow, len(rows))
	switch field {
	case constants.CVDFieldBuy:
		minB, maxB := data.Float64Val(rows[0].BuyVolume), data.Float64Val(rows[0].BuyVolume)
		for _, r := range rows[1:] {
			v := data.Float64Val(r.BuyVolume)
			if v < minB {
				minB = v
			}
			if v > maxB {
				maxB = v
			}
		}
		span := maxB - minB
		for i, r := range rows {
			out[i] = data.CVDRow{OpenDate: r.OpenDate, SellVolume: r.SellVolume}
			b := data.Float64Val(r.BuyVolume)
			if span != 0 {
				v := (b - minB) / span * 100
				out[i].BuyVolume = &v
			} else {
				out[i].BuyVolume = data.Float64Ptr(b)
			}
		}
	case constants.CVDFieldSell:
		minS, maxS := data.Float64Val(rows[0].SellVolume), data.Float64Val(rows[0].SellVolume)
		for _, r := range rows[1:] {
			v := data.Float64Val(r.SellVolume)
			if v < minS {
				minS = v
			}
			if v > maxS {
				maxS = v
			}
		}
		span := maxS - minS
		for i, r := range rows {
			out[i] = data.CVDRow{OpenDate: r.OpenDate, BuyVolume: r.BuyVolume}
			s := data.Float64Val(r.SellVolume)
			if span != 0 {
				v := (s - minS) / span * 100
				out[i].SellVolume = &v
			} else {
				out[i].SellVolume = data.Float64Ptr(s)
			}
		}
	default:
		minB, maxB := data.Float64Val(rows[0].BuyVolume), data.Float64Val(rows[0].BuyVolume)
		minS, maxS := data.Float64Val(rows[0].SellVolume), data.Float64Val(rows[0].SellVolume)
		for _, r := range rows[1:] {
			b := data.Float64Val(r.BuyVolume)
			if b < minB {
				minB = b
			}
			if b > maxB {
				maxB = b
			}
			s := data.Float64Val(r.SellVolume)
			if s < minS {
				minS = s
			}
			if s > maxS {
				maxS = s
			}
		}
		spanB := maxB - minB
		spanS := maxS - minS
		for i, r := range rows {
			out[i] = data.CVDRow{OpenDate: r.OpenDate}
			b, s := data.Float64Val(r.BuyVolume), data.Float64Val(r.SellVolume)
			if spanB != 0 {
				v := (b - minB) / spanB * 100
				out[i].BuyVolume = &v
			} else {
				out[i].BuyVolume = data.Float64Ptr(b)
			}
			if spanS != 0 {
				v := (s - minS) / spanS * 100
				out[i].SellVolume = &v
			} else {
				out[i].SellVolume = data.Float64Ptr(s)
			}
		}
	}
	return out
}

// GetVolumeDelta returns volume delta (buy - sell) per row, or anchored cumulative delta when advanceFilter is anchor_*.
func (s *CVDService) GetVolumeDelta(ctx context.Context, params IndicatorQueryParams, advanceFilter string, originalOpenTime int64) ([]data.VolumeDeltaRow, error) {
	rows, err := s.Get(ctx, params, constants.CVDFieldBoth)
	if err != nil {
		return nil, err
	}
	var out []data.VolumeDeltaRow
	if advanceFilter == "" || advanceFilter == constants.AdvanceFilterNone {
		out = data.ToVolumeDelta(rows)
	} else {
		sec := anchorSecondsForAdvanceFilter(advanceFilter)
		if sec == 0 {
			sec = 3600
		}
		out = data.AccumulateAnchorCVD(rows, sec)
		out = data.SliceFromOpenTime(out, originalOpenTime)
	}
	if len(out) > params.Limit {
		out = out[len(out)-params.Limit:]
	}
	return out, nil
}

// GetVolumeRatio returns (buy-sell)/(buy+sell) per row; 0 when total is 0.
func (s *CVDService) GetVolumeRatio(ctx context.Context, params IndicatorQueryParams) ([]data.VolumeRatioRow, error) {
	rows, err := s.Get(ctx, params, constants.CVDFieldBoth)
	if err != nil {
		return nil, err
	}
	return data.ToVolumeRatio(rows), nil
}

// GetAnchoredCVD returns cumulative volume delta per anchor period (1h, 4h, 1d), sliced from originalOpenTime.
func (s *CVDService) GetAnchoredCVD(ctx context.Context, params IndicatorQueryParams, anchor string, originalOpenTime int64) ([]data.VolumeDeltaRow, error) {
	displayLimit := params.Limit
	fetchLimit := int(params.EndTime.Sub(params.StartTime) / params.Interval) // endTime exclusive
	if fetchLimit > 10000 {
		fetchLimit = 10000
	}
	params.Limit = int(fetchLimit)
	rows, err := s.Get(ctx, params, constants.CVDFieldBoth)
	if err != nil {
		return nil, err
	}
	sec := anchorSecondsForAdvanceFilter(anchor)
	if sec == 0 {
		sec = 86400
	}
	out := data.AccumulateAnchorCVD(rows, sec)
	out = data.SliceFromOpenTime(out, originalOpenTime)
	if len(out) > displayLimit {
		out = out[len(out)-displayLimit:]
	}
	return out, nil
}

// dbRowsToCVDRows converts Mongo CVD documents to data.CVDRow (Mongo returns both fields; we apply field mask).
func dbRowsToCVDRows(rows []mongo.CVDDBRow, field constants.CVDField) []data.CVDRow {
	out := make([]data.CVDRow, len(rows))
	for i, r := range rows {
		out[i] = dbRowToCVDRow(r.ID.Unix(), r.DBuyVolume, r.DSellVolume, field)
	}
	return out
}

func dbRowToCVDRow(openDate int64, buyVolume, sellVolume float64, field constants.CVDField) data.CVDRow {
	row := data.CVDRow{OpenDate: openDate}
	if field != constants.CVDFieldSell {
		row.BuyVolume = data.Float64Ptr(buyVolume)
	}
	if field != constants.CVDFieldBuy {
		row.SellVolume = data.Float64Ptr(sellVolume)
	}
	return row
}
