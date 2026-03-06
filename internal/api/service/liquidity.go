package service

import (
	"context"
	"sort"

	"bitbucket.org/hyblock/go-api/internal/catalog"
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

// AverageLeverageUsedService implements AverageLeverageUsed (candlestick averageLeverageUsed) from average_leverage_used collection.
type AverageLeverageUsedService struct {
	mongo          *mongo.Client
	redis          *redisstore.Client
	indicatoryType string
}

// NewAverageLeverageUsedService creates the service with injected stores.
func NewAverageLeverageUsedService(mongo *mongo.Client, redis *redisstore.Client, indicatorType string) *AverageLeverageUsedService {
	return &AverageLeverageUsedService{mongo: mongo, redis: redis, indicatoryType: indicatorType}
}

// Get returns AverageLeverageUsed (averageLeverageUsed) for the single exchange.
func (s *AverageLeverageUsedService) Get(ctx context.Context, params IndicatorQueryParams) ([]data.AvgLvgRow, error) {
	if len(params.Exchanges) == 0 {
		return nil, nil
	}
	exchange := params.Exchanges[0]
	symbol := catalog.GetSymbol(exchange, params.Coin)
	redisData, err := getAverageLeverageUsedRedisRows(ctx, s.redis, exchange, symbol, params.Timeframe, params.StartTime.Unix(), params.EndTime.Unix(), s.indicatoryType)
	if err != nil {
		return nil, err
	}
	// Data is stored at 1-min interval (Python: collection_interval_in_second = 60).
	dbStart := data.FindFirstMissingDateAvgLvg(redisData, params.StartTime.Unix(), params.EndTime.Unix(), int64(params.Interval.Seconds()))
	var dbData []data.AvgLvgRow
	if dbStart != nil {
		dbRaw, err := s.mongo.GetAvgLvgData(ctx, exchange, symbol, params.Timeframe, *dbStart, params.StartTime.Unix(), params.EndTime.Unix(), s.indicatoryType)
		if err != nil {
			return nil, err
		}
		dbData = AverageLeverageUsedDBToRows(dbRaw, s.indicatoryType)
	}
	mergedData := data.MergeAvgLvg(redisData, dbData)
	merged := data.FillMissingMergeAvgLvgCandles(mergedData, params.StartTime.Unix(), params.EndTime.Unix(), int64(params.Interval.Seconds()))
	if len(merged) > params.Limit {
		merged = merged[len(merged)-params.Limit:]
	}
	if params.AdvanceFilter == constants.AdvanceFilterNormalize && len(merged) > 0 {
		merged = normalizeAvgLvgUsed(merged, s.indicatoryType)
	}
	return merged, nil
}

func normalizeAvgLvgUsed(rows []data.AvgLvgRow, indicatorType string) []data.AvgLvgRow {
	if len(rows) == 0 {
		return rows
	}
	out := make([]data.AvgLvgRow, len(rows))
	switch indicatorType {

	// ✅ Leverage normalization
	case "averageLeverageUsed", "averageLeverageDelta":
		minLong, maxLong := data.Float64Val(rows[0].LongLeverage), data.Float64Val(rows[0].LongLeverage)
		minShort, maxShort := data.Float64Val(rows[0].ShortLeverage), data.Float64Val(rows[0].ShortLeverage)
		for _, r := range rows[1:] {
			v := data.Float64Val(r.LongLeverage)
			if v < minLong {
				minLong = v
			}
			if v > maxLong {
				maxLong = v
			}
			v = data.Float64Val(r.ShortLeverage)
			if v < minShort {
				minShort = v
			}
			if v > maxShort {
				maxShort = v
			}
		}
		spanLong := maxLong - minLong
		spanShort := maxShort - minShort
		for i, r := range rows {
			out[i] = data.AvgLvgRow{OpenDate: r.OpenDate}
			ll := data.Float64Val(r.LongLeverage)
			if spanLong != 0 {
				v := (ll - minLong) / spanLong * 100
				out[i].LongLeverage = &v
			} else {
				out[i].LongLeverage = data.Float64Ptr(0)
			}
			sl := data.Float64Val(r.ShortLeverage)
			if spanShort != 0 {
				v := (sl - minShort) / spanShort * 100
				out[i].ShortLeverage = &v
			} else {
				out[i].ShortLeverage = data.Float64Ptr(0)
			}
		}

	// ✅ Margin normalization
	case "topTraderMarginUsed", "topTraderMarginUsedDelta":
		minLong, maxLong := data.Float64Val(rows[0].LongMargin), data.Float64Val(rows[0].LongMargin)
		minShort, maxShort := data.Float64Val(rows[0].ShortMargin), data.Float64Val(rows[0].ShortMargin)
		for _, r := range rows[1:] {
			v := data.Float64Val(r.LongMargin)
			if v < minLong {
				minLong = v
			}
			if v > maxLong {
				maxLong = v
			}
			v = data.Float64Val(r.ShortMargin)
			if v < minShort {
				minShort = v
			}
			if v > maxShort {
				maxShort = v
			}
		}
		spanLong := maxLong - minLong
		spanShort := maxShort - minShort
		for i, r := range rows {
			out[i] = data.AvgLvgRow{OpenDate: r.OpenDate}
			ll := data.Float64Val(r.LongMargin)
			if spanLong != 0 {
				v := (ll - minLong) / spanLong * 100
				out[i].LongMargin = &v
			} else {
				out[i].LongMargin = data.Float64Ptr(0)
			}
			sl := data.Float64Val(r.ShortMargin)
			if spanShort != 0 {
				v := (sl - minShort) / spanShort * 100
				out[i].ShortMargin = &v
			} else {
				out[i].ShortMargin = data.Float64Ptr(0)
			}
		}
	default:
		return rows
	}
	return out
}

func getAverageLeverageUsedRedisRows(ctx context.Context, redis *redisstore.Client, exchange, symbol, timeframe string, startTime, endTime int64, indicatorType string) ([]data.AvgLvgRow, error) {
	rows, err := redis.GetAvgLvgData(ctx, exchange, symbol, timeframe, startTime, endTime, indicatorType)
	if err != nil {
		return nil, err
	}
	return AverageLeverageUsedRedisToRows(rows, indicatorType), nil
}

func AverageLeverageUsedRedisToRows(rows []redisstore.AvgLvgRowData, indicatorType string) []data.AvgLvgRow {
	out := make([]data.AvgLvgRow, len(rows))

	for i, r := range rows {
		switch indicatorType {

		case "averageLeverageUsed", "averageLeverageDelta":
			longLvg := r.LongLeverage
			shortLvg := r.ShortLeverage

			out[i] = data.AvgLvgRow{
				OpenDate:      r.OpenDate,
				LongLeverage:  &longLvg,
				ShortLeverage: &shortLvg,
			}

		case "topTraderMarginUsed", "topTraderMarginUsedDelta":
			longMar := r.LongMargin
			shortMar := r.ShortMargin

			out[i] = data.AvgLvgRow{
				OpenDate:    r.OpenDate,
				LongMargin:  &longMar,
				ShortMargin: &shortMar,
			}

		default:
			// Optional: handle unexpected indicatorType
			out[i] = data.AvgLvgRow{
				OpenDate: r.OpenDate,
			}
		}
	}

	return out
}

func AverageLeverageUsedDBToRows(rows []mongo.AvgLvgDBRow, indicatorType string) []data.AvgLvgRow {
	out := make([]data.AvgLvgRow, len(rows))

	for i, r := range rows {
		switch indicatorType {

		case "averageLeverageUsed", "averageLeverageDelta":
			longLvg := r.LongLeverage
			shortLvg := r.ShortLeverage

			out[i] = data.AvgLvgRow{
				OpenDate:      r.ID.Unix(),
				LongLeverage:  &longLvg,
				ShortLeverage: &shortLvg,
			}

		case "topTraderMarginUsed", "topTraderMarginUsedDelta":
			longMar := r.LongMargin
			shortMar := r.ShortMargin

			out[i] = data.AvgLvgRow{
				OpenDate:    r.ID.Unix(),
				LongMargin:  &longMar,
				ShortMargin: &shortMar,
			}
		}
	}

	return out
}

// LiqLevelCountSizeService serves liqLevelsCount, liqLevelsSize (single exchange).
type LiqLevelCountSizeService struct {
	mongo *mongo.Client
	redis *redisstore.Client
}

func NewLiqLevelCountSizeService(m *mongo.Client, r *redisstore.Client) *LiqLevelCountSizeService {
	return &LiqLevelCountSizeService{mongo: m, redis: r}
}

func normalizeLiqLevelCountSizeRows(rows []data.LiqLevelCountSizeRow) []data.LiqLevelCountSizeRow {
	if len(rows) == 0 {
		return rows
	}
	out := make([]data.LiqLevelCountSizeRow, len(rows))

	minC, maxC := data.Float64Val(rows[0].TotalCount), data.Float64Val(rows[0].TotalCount)
	minS, maxS := data.Float64Val(rows[0].TotalSize), data.Float64Val(rows[0].TotalSize)
	for _, r := range rows[1:] {
		b := data.Float64Val(r.TotalCount)
		if b < minC {
			minC = b
		}
		if b > maxC {
			maxC = b
		}
		s := data.Float64Val(r.TotalSize)
		if s < minS {
			minS = s
		}
		if s > maxS {
			maxS = s
		}
	}
	spanC := maxC - minC
	spanS := maxS - minS
	for i, r := range rows {
		out[i] = data.LiqLevelCountSizeRow{OpenDate: r.OpenDate}
		c, s := data.Float64Val(r.TotalCount), data.Float64Val(r.TotalSize)
		if spanC != 0 {
			v := (c - minC) / spanC * 100
			out[i].TotalCount = &v
		} else {
			out[i].TotalSize = data.Float64Ptr(c)
		}
		if spanS != 0 {
			v := (s - minS) / spanS * 100
			out[i].TotalSize = &v
		} else {
			out[i].TotalSize = data.Float64Ptr(s)
		}
	}
	return out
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
	if params.AdvanceFilter == constants.AdvanceFilterNormalize {
		if len(longFinal) > 0 {
			longFinal = normalizeLiqLevelCountSizeRows(longFinal)
		}
		if len(shortFinal) > 0 {
			shortFinal = normalizeLiqLevelCountSizeRows(shortFinal)
		}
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
