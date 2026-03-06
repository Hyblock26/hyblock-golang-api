package data

// AvgLvgRow is one row for average leverage data. Nil pointer = missing.
type AvgLvgRow struct {
	OpenDate      int64
	LongMargin    *float64
	ShortMargin   *float64
	LongLeverage  *float64
	ShortLeverage *float64
}

// FindFirstMissingDateAvgLvg returns the first timestamp in [startTime, endTime] not covered by data.
func FindFirstMissingDateAvgLvg(data []AvgLvgRow, startTime, endTime, interval int64) *int64 {
	return FindFirstMissingDateBy(data, startTime, endTime, interval, func(r AvgLvgRow) int64 { return r.OpenDate })
}

// MergeAvgLvg merges redis and db AvgLvg rows by OpenDate (DB wins on tie).
func MergeAvgLvg(redisData, dbData []AvgLvgRow) []AvgLvgRow {
	return MergeByOpenDate(redisData, dbData, func(r AvgLvgRow) int64 { return r.OpenDate })
}

// FillMissingMergeAvgLvgCandles returns one row per candle in [startTime, endTime); missing candles get nil for numeric fields.
func FillMissingMergeAvgLvgCandles(merged []AvgLvgRow, startTime, endTime, interval int64) []AvgLvgRow {
	var out []AvgLvgRow
	idx := 0
	for t := startTime; t < endTime; t += interval {
		if idx < len(merged) && merged[idx].OpenDate == t {
			out = append(out, merged[idx])
			idx++
			continue
		}
		out = append(out, AvgLvgRow{OpenDate: t, LongMargin: nil, ShortMargin: nil, LongLeverage: nil, ShortLeverage: nil})
	}
	return out
}

// LiqLevelCountSizeRow is one row for top trader (longLiqLevelCount, shortLiqLevelCount, liqLevelCountDelta). Nil pointer = missing.
type LiqLevelCountSizeRow struct {
	OpenDate   int64
	TotalSize  *float64
	TotalCount *float64
}

// FindFirstMissingDateLiqLevelCountSize returns first timestamp in [startTime, endTime] not covered by rows.
func FindFirstMissingDateLiqLevelCountSize(rows []LiqLevelCountSizeRow, startTime, endTime, interval int64) *int64 {
	return FindFirstMissingDateBy(rows, startTime, endTime, interval, func(r LiqLevelCountSizeRow) int64 { return r.OpenDate })
}

// MergeLiqLevelCountSize merges redis and db rows by OpenDate (DB wins).
func MergeLiqLevelCountSize(redisData, dbData []LiqLevelCountSizeRow) []LiqLevelCountSizeRow {
	return MergeByOpenDate(redisData, dbData, func(r LiqLevelCountSizeRow) int64 { return r.OpenDate })
}

// FillMissingTopTraderCandles returns one row per candle in [startTime, endTime); missing candles get nil for numeric fields.
// func FillMissingLiqLevelCountSizeCandles(merged []LiqLevelCountSizeRow, startTime, endTime, interval int64) []LiqLevelCountSizeRow {
// 	var out []LiqLevelCountSizeRow
// 	idx := 0
// 	for t := startTime; t < endTime; t += interval {
// 		if idx < len(merged) && merged[idx].OpenDate == t {
// 			out = append(out, merged[idx])
// 			idx++
// 			continue
// 		}
// 		out = append(out, LiqLevelCountSizeRow{OpenDate: t, TotalSize: nil, TotalCount: nil})
// 	}
// 	return out
// }

func FillMissingLiqLevelCountSizeCandles(
	merged []LiqLevelCountSizeRow,
	startTime,
	endTime,
	interval int64,
) []LiqLevelCountSizeRow {

	var out []LiqLevelCountSizeRow
	idx := 0

	for t := startTime; t < endTime; t += interval {

		if idx < len(merged) && merged[idx].OpenDate == t {
			out = append(out, merged[idx])
			idx++
			continue
		}

		out = append(out, LiqLevelCountSizeRow{
			OpenDate:   t,
			TotalSize:  nil,
			TotalCount: nil,
		})
	}

	return out
}
