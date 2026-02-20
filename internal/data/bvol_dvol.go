package data

// VolatilityRow is one row for klines/trade (OHLC). Nil pointer = missing.
type VolatilityRow struct {
	OpenDate int64
	Open     *float64
	High     *float64
	Low      *float64
	Close    *float64
}

// FindFirstMissingDateBvolDvol returns the first timestamp in [startTime, endTime] not covered by data.
func FindFirstMissingDateBvolDvol(data []VolatilityRow, startTime, endTime, interval int64) *int64 {
	return FindFirstMissingDateBy(data, startTime, endTime, interval, func(r VolatilityRow) int64 { return r.OpenDate })
}

// MergeBvolDvol merges redis and db bvol_dvol rows by OpenDate (DB wins on tie).
func MergeBvolDvol(redisData, dbData []VolatilityRow) []VolatilityRow {
	return MergeByOpenDate(redisData, dbData, func(r VolatilityRow) int64 { return r.OpenDate })
}

// FillMissingBvolDvolCandles returns one row per candle in [startTime, endTime); missing candles get nil for numeric fields.
func FillMissingBvolDvolCandles(merged []VolatilityRow, startTime, endTime, interval int64) []VolatilityRow {
	var out []VolatilityRow
	idx := 0
	for t := startTime; t < endTime; t += interval {
		if idx < len(merged) && merged[idx].OpenDate == t {
			out = append(out, merged[idx])
			idx++
			continue
		}
		out = append(out, VolatilityRow{OpenDate: t, Open: nil, High: nil, Low: nil, Close: nil})
	}
	return out
}
