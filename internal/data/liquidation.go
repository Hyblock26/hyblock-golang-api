package data

// LiquidationRow is one row for liquidation data (buyVolume, sellVolume; shared by all liquidation indicators). Nil pointer = missing.
type LiquidationRow struct {
	OpenDate         int64
	LongLiquidation  *float64
	ShortLiquidation *float64
}

// FindFirstMissingDateLiquidation returns first timestamp not covered by data (same logic as FindFirstMissingDate).
func FindFirstMissingDateLiquidation(data []LiquidationRow, startTime, endTime, interval int64) *int64 {
	return FindFirstMissingDateBy(data, startTime, endTime, interval, func(r LiquidationRow) int64 { return r.OpenDate })
}

// MergeLiquidation merges redis and db liquidation rows by OpenDate (DB wins on tie).
func MergeLiquidation(redisData, dbData []LiquidationRow) []LiquidationRow {
	return MergeByOpenDate(redisData, dbData, func(r LiquidationRow) int64 { return r.OpenDate })
}

// FillMissingLiquidationCandles returns one row per candle in [startTime, endTime); missing candles get nil for numeric fields.
func FillMissingLiquidationCandles(merged []LiquidationRow, startTime, endTime, interval int64) []LiquidationRow {
	var out []LiquidationRow
	idx := 0
	for t := startTime; t < endTime; t += interval {
		if idx < len(merged) && merged[idx].OpenDate == t {
			out = append(out, merged[idx])
			idx++
			continue
		}
		out = append(out, LiquidationRow{OpenDate: t, LongLiquidation: nil, ShortLiquidation: nil})
	}
	return out
}

// AggregateLiquidation sums the requested field(s) across exchanges per timestamp.
// field: "long" = sum LongLiquidation only, "short" = sum ShortLiquidation only, "" = sum both.
func AggregateLiquidation(datasets [][]LiquidationRow, startTime, endTime, interval int64) []LiquidationRow {
	pointers := make([]int, len(datasets))
	var result []LiquidationRow
	aggLong := true
	aggShort := true
	for t := startTime; t < endTime; t += interval {
		var longSum, shortSum float64
		var hasAnyLong, hasAnyShort bool
		matched := false
		for i, data := range datasets {
			p := pointers[i]
			for p < len(data) && data[p].OpenDate < t {
				p++
			}
			if p < len(data) && data[p].OpenDate == t {
				matched = true
				if aggLong && data[p].LongLiquidation != nil {
					longSum += *data[p].LongLiquidation
					hasAnyLong = true
				}
				if aggShort && data[p].ShortLiquidation != nil {
					shortSum += *data[p].ShortLiquidation
					hasAnyShort = true
				}
				p++
			}
			pointers[i] = p
		}
		if matched {
			var longPtr, shortPtr *float64
			if hasAnyLong {
				bu := longSum
				longPtr = &bu
			}
			if hasAnyShort {
				su := shortSum
				shortPtr = &su
			}
			result = append(result, LiquidationRow{OpenDate: t, LongLiquidation: longPtr, ShortLiquidation: shortPtr})
		}
	}
	return result
}
