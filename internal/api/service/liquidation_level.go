package service

import (
	"context"
	"sort"

	"bitbucket.org/hyblock/go-api/internal/catalog"
	"bitbucket.org/hyblock/go-api/internal/data"
	"bitbucket.org/hyblock/go-api/internal/store/mongo"
	redisstore "bitbucket.org/hyblock/go-api/internal/store/redis"
)

// LiqLevelCountSizeService serves liqLevelsCount, liqLevelsSize (single exchange).
type LiqLevelCountSizeService struct {
	mongo *mongo.Client
	redis *redisstore.Client
}

func NewLiqLevelCountSizeService(m *mongo.Client, r *redisstore.Client) *LiqLevelCountSizeService {
	return &LiqLevelCountSizeService{mongo: m, redis: r}
}

func (s *LiqLevelCountSizeService) Get(ctx context.Context, params IndicatorQueryParams) ([][]data.LiqLevelCountSizeRow, error) {
	if len(params.Exchanges) == 0 {
		return nil, nil
	}
	exchange := params.Exchanges[0]
	symbol := catalog.GetSymbol(exchange, params.Coin)
	redisData, err := s.redis.GetLiqLevelCountSizeData(
		ctx,
		exchange,
		symbol,
		params.Timeframe,
		params.StartTime.Unix(),
		params.EndTime.Unix(),
	)
	if err != nil {
		return nil, err
	}
	dbStart := data.FindFirstMissingDateLiqLevelCountSize(
		redisData,
		params.StartTime.Unix(),
		params.EndTime.Unix(),
		int64(params.Interval.Seconds()),
	)
	var dbData [][]data.LiqLevelCountSizeRow
	if dbStart != nil {
		dbRaw, err := s.mongo.GetLiqLevelCountSizeData(
			ctx,
			exchange,
			symbol,
			params.Timeframe,
			*dbStart,
			params.StartTime.Unix(),
			params.EndTime.Unix(),
		)
		if err != nil {
			return nil, err
		}
		for _, rows := range dbRaw {
			dbData = append(dbData, liqLevelCountSizeDBToRows(rows))
		}
	}
	var longGroups [][]data.LiqLevelCountSizeRow
	var shortGroups [][]data.LiqLevelCountSizeRow
	for i, rows := range dbData {
		if i < 3 {
			longGroups = append(longGroups, rows)
		} else {
			shortGroups = append(shortGroups, rows)
		}
	}
	// Now structure becomes:
	// longDB  = [[long high], [long medium], [long low]]
	// shortDB = [[short high], [short medium], [short low]]
	longDB := aggregateTotalSizeAndCount(longGroups)
	shortDB := aggregateTotalSizeAndCount(shortGroups)
	longMerged := data.MergeLiqLevelCountSize(redisData, longDB)
	shortMerged := data.MergeLiqLevelCountSize(redisData, shortDB)
	longFinal := data.FillMissingLiqLevelCountSizeCandles(
		longMerged,
		params.StartTime.Unix(),
		params.EndTime.Unix(),
		int64(params.Interval.Seconds()),
	)
	shortFinal := data.FillMissingLiqLevelCountSizeCandles(
		shortMerged,
		params.StartTime.Unix(),
		params.EndTime.Unix(),
		int64(params.Interval.Seconds()),
	)
	if len(longFinal) > params.Limit {
		longFinal = longFinal[len(longFinal)-params.Limit:]
	}
	if len(shortFinal) > params.Limit {
		shortFinal = shortFinal[len(shortFinal)-params.Limit:]
	}

	result := [][]data.LiqLevelCountSizeRow{
		longFinal,
		shortFinal,
	}
	return result, nil
}

func liqLevelCountSizeDBToRows(rows []mongo.LiqLevelCountSizeDBRow) []data.LiqLevelCountSizeRow {
	out := make([]data.LiqLevelCountSizeRow, len(rows))
	for i, r := range rows {
		tc, ts := r.TotalCount, r.TotalSize
		out[i] = data.LiqLevelCountSizeRow{OpenDate: r.ID.Unix(), TotalCount: &tc, TotalSize: &ts}
	}
	return out
}

func aggregateTotalSizeAndCount(groups [][]data.LiqLevelCountSizeRow) []data.LiqLevelCountSizeRow {
	result := map[int64]data.LiqLevelCountSizeRow{}
	for _, group := range groups {
		for _, entry := range group {
			row := result[entry.OpenDate]
			row.OpenDate = entry.OpenDate
			if entry.TotalCount != nil {
				if row.TotalCount == nil {
					v := *entry.TotalCount
					row.TotalCount = &v
				} else {
					v := *row.TotalCount + *entry.TotalCount
					row.TotalCount = &v
				}
			}
			if entry.TotalSize != nil {
				if row.TotalSize == nil {
					v := *entry.TotalSize
					row.TotalSize = &v
				} else {
					v := *row.TotalSize + *entry.TotalSize
					row.TotalSize = &v
				}
			}
			result[entry.OpenDate] = row
		}
	}
	out := make([]data.LiqLevelCountSizeRow, 0, len(result))
	for _, v := range result {
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].OpenDate < out[j].OpenDate
	})
	return out
}
