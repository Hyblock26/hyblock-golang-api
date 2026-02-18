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
	if sec, ok := constants.AnchorSeconds[key]; ok && sec > 0 {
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
		redisRows, err := s.redis.GetCVDData(ctx, exchange, symbol, params.Timeframe, params.StartTime, params.EndTime, field, buckets)
		if err != nil {
			return nil, err
		}
		dbStart := data.FindFirstMissingDateCVD(redisRows, params.StartTime, params.EndTime, params.Interval)
		var dbData []data.CVDRow
		if dbStart != nil {
			dbRaw, err := s.mongo.GetCVDData(ctx, exchange, symbol, params.Timeframe, *dbStart, params.StartTime, params.EndTime, field, buckets)
			if err != nil {
				return nil, err
			}
			dbData = dbRowsToCVDRows(dbRaw, field)
		}
		return data.MergeCVD(redisRows, dbData), nil
	})
	if err != nil {
		return nil, err
	}
	agg := data.AggregateCVD(mergedPerExchange, params.StartTime, params.EndTime, params.Interval, field)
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
		minB, maxB := rows[0].BuyVolume, rows[0].BuyVolume
		for _, r := range rows[1:] {
			if r.BuyVolume < minB {
				minB = r.BuyVolume
			}
			if r.BuyVolume > maxB {
				maxB = r.BuyVolume
			}
		}
		span := maxB - minB
		for i, r := range rows {
			out[i] = data.CVDRow{OpenDate: r.OpenDate, SellVolume: r.SellVolume}
			if span != 0 {
				out[i].BuyVolume = (r.BuyVolume - minB) / span * 100
			} else {
				out[i].BuyVolume = r.BuyVolume
			}
		}
	case constants.CVDFieldSell:
		minS, maxS := rows[0].SellVolume, rows[0].SellVolume
		for _, r := range rows[1:] {
			if r.SellVolume < minS {
				minS = r.SellVolume
			}
			if r.SellVolume > maxS {
				maxS = r.SellVolume
			}
		}
		span := maxS - minS
		for i, r := range rows {
			out[i] = data.CVDRow{OpenDate: r.OpenDate, BuyVolume: r.BuyVolume}
			if span != 0 {
				out[i].SellVolume = (r.SellVolume - minS) / span * 100
			} else {
				out[i].SellVolume = r.SellVolume
			}
		}
	default:
		minB, maxB := rows[0].BuyVolume, rows[0].BuyVolume
		minS, maxS := rows[0].SellVolume, rows[0].SellVolume
		for _, r := range rows[1:] {
			if r.BuyVolume < minB {
				minB = r.BuyVolume
			}
			if r.BuyVolume > maxB {
				maxB = r.BuyVolume
			}
			if r.SellVolume < minS {
				minS = r.SellVolume
			}
			if r.SellVolume > maxS {
				maxS = r.SellVolume
			}
		}
		spanB := maxB - minB
		spanS := maxS - minS
		for i, r := range rows {
			out[i] = data.CVDRow{OpenDate: r.OpenDate}
			if spanB != 0 {
				out[i].BuyVolume = (r.BuyVolume - minB) / spanB * 100
			} else {
				out[i].BuyVolume = r.BuyVolume
			}
			if spanS != 0 {
				out[i].SellVolume = (r.SellVolume - minS) / spanS * 100
			} else {
				out[i].SellVolume = r.SellVolume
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
	fetchLimit := (params.EndTime-params.StartTime)/params.Interval + 1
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
		row.BuyVolume = buyVolume
	}
	if field != constants.CVDFieldBuy {
		row.SellVolume = sellVolume
	}
	return row
}
