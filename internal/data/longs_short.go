package data

// TopTraderRow is one row for top trader (longPct, shortPct, lsRatio). Nil pointer = missing.
type TopTraderRow struct {
	OpenDate int64
	LongPct  *float64
	ShortPct *float64
	LsRatio  *float64
}

// FindFirstMissingDateTopTrader returns first timestamp in [startTime, endTime] not covered by rows.
func FindFirstMissingDateTopTrader(rows []TopTraderRow, startTime, endTime, interval int64) *int64 {
	return FindFirstMissingDateBy(rows, startTime, endTime, interval, func(r TopTraderRow) int64 { return r.OpenDate })
}

// MergeTopTrader merges redis and db rows by OpenDate (DB wins).
func MergeTopTrader(redisData, dbData []TopTraderRow) []TopTraderRow {
	return MergeByOpenDate(redisData, dbData, func(r TopTraderRow) int64 { return r.OpenDate })
}

// FillMissingTopTraderCandles returns one row per candle in [startTime, endTime); missing candles get nil for numeric fields.
func FillMissingTopTraderCandles(merged []TopTraderRow, startTime, endTime, interval int64) []TopTraderRow {
	var out []TopTraderRow
	idx := 0
	for t := startTime; t < endTime; t += interval {
		if idx < len(merged) && merged[idx].OpenDate == t {
			out = append(out, merged[idx])
			idx++
			continue
		}
		out = append(out, TopTraderRow{OpenDate: t, LongPct: nil, ShortPct: nil, LsRatio: nil})
	}
	return out
}

// NetLongShortRow is one row for net long short (netLongs, netShorts). Nil pointer = missing.
type NetLongShortRow struct {
	OpenDate  int64
	NetLongs  *float64
	NetShorts *float64
}

// FindFirstMissingDateNetLongShort returns first timestamp in [startTime, endTime] not covered by rows.
func FindFirstMissingDateNetLongShort(rows []NetLongShortRow, startTime, endTime, interval int64) *int64 {
	return FindFirstMissingDateBy(rows, startTime, endTime, interval, func(r NetLongShortRow) int64 { return r.OpenDate })
}

// MergeNetLongShort merges redis and db rows by OpenDate.
func MergeNetLongShort(redisData, dbData []NetLongShortRow) []NetLongShortRow {
	return MergeByOpenDate(redisData, dbData, func(r NetLongShortRow) int64 { return r.OpenDate })
}

// FillMissingNetLongShortCandles returns one row per candle in [startTime, endTime); missing candles get nil for numeric fields.
func FillMissingNetLongShortCandles(merged []NetLongShortRow, startTime, endTime, interval int64) []NetLongShortRow {
	var out []NetLongShortRow
	idx := 0
	for t := startTime; t < endTime; t += interval {
		if idx < len(merged) && merged[idx].OpenDate == t {
			out = append(out, merged[idx])
			idx++
			continue
		}
		out = append(out, NetLongShortRow{OpenDate: t, NetLongs: nil, NetShorts: nil})
	}
	return out
}

// AggregateNetLongShort sums netLongs, netShorts across exchanges per timestamp.
func AggregateNetLongShort(datasets [][]NetLongShortRow, startTime, endTime, interval int64) []NetLongShortRow {
	pointers := make([]int, len(datasets))
	var result []NetLongShortRow
	for t := startTime; t < endTime; t += interval {
		var netLongs, netShorts float64
		var hasAnyNetLongs, hasAnyNetShorts bool
		matched := false
		for i, data := range datasets {
			p := pointers[i]
			for p < len(data) && data[p].OpenDate < t {
				p++
			}
			if p < len(data) && data[p].OpenDate == t {
				matched = true
				if data[p].NetLongs != nil {
					netLongs += *data[p].NetLongs
					hasAnyNetLongs = true
				}
				if data[p].NetShorts != nil {
					netShorts += *data[p].NetShorts
					hasAnyNetShorts = true
				}
				p++
			}
			pointers[i] = p
		}
		if matched {
			var nlPtr, nsPtr *float64
			if hasAnyNetLongs {
				nl := netLongs
				nlPtr = &nl
			}
			if hasAnyNetShorts {
				ns := netShorts
				nsPtr = &ns
			}
			result = append(result, NetLongShortRow{OpenDate: t, NetLongs: nlPtr, NetShorts: nsPtr})
		}
	}
	return result
}

// TrueRetailRow is one row for true retail (longPct, shortPct). Nil pointer = missing.
type TrueRetailRow struct {
	OpenDate int64
	LongPct  *float64
	ShortPct *float64
}

// FindFirstMissingDateTrueRetail returns first timestamp in [startTime, endTime] not covered by rows.
func FindFirstMissingDateTrueRetail(rows []TrueRetailRow, startTime, endTime, interval int64) *int64 {
	return FindFirstMissingDateBy(rows, startTime, endTime, interval, func(r TrueRetailRow) int64 { return r.OpenDate })
}

// MergeTrueRetail merges redis and db rows by OpenDate.
func MergeTrueRetail(redisData, dbData []TrueRetailRow) []TrueRetailRow {
	return MergeByOpenDate(redisData, dbData, func(r TrueRetailRow) int64 { return r.OpenDate })
}

// FillMissingTrueRetailCandles returns one row per candle in [startTime, endTime); missing candles get nil for numeric fields.
func FillMissingTrueRetailCandles(merged []TrueRetailRow, startTime, endTime, interval int64) []TrueRetailRow {
	var out []TrueRetailRow
	idx := 0
	for t := startTime; t < endTime; t += interval {
		if idx < len(merged) && merged[idx].OpenDate == t {
			out = append(out, merged[idx])
			idx++
			continue
		}
		out = append(out, TrueRetailRow{OpenDate: t, LongPct: nil, ShortPct: nil})
	}
	return out
}

// WhaleRetailRow is one row for whale retail (whaleRetailDelta / rwValue). Nil pointer = missing.
type WhaleRetailRow struct {
	OpenDate int64
	RWValue  *float64
}

// FindFirstMissingDateWhaleRetail returns first timestamp in [startTime, endTime] not covered by rows.
func FindFirstMissingDateWhaleRetail(rows []WhaleRetailRow, startTime, endTime, interval int64) *int64 {
	return FindFirstMissingDateBy(rows, startTime, endTime, interval, func(r WhaleRetailRow) int64 { return r.OpenDate })
}

// MergeWhaleRetail merges redis and db rows by OpenDate.
func MergeWhaleRetail(redisData, dbData []WhaleRetailRow) []WhaleRetailRow {
	return MergeByOpenDate(redisData, dbData, func(r WhaleRetailRow) int64 { return r.OpenDate })
}

// FillMissingWhaleRetailCandles returns one row per candle in [startTime, endTime); missing candles get nil for numeric fields.
func FillMissingWhaleRetailCandles(merged []WhaleRetailRow, startTime, endTime, interval int64) []WhaleRetailRow {
	var out []WhaleRetailRow
	idx := 0
	for t := startTime; t < endTime; t += interval {
		if idx < len(merged) && merged[idx].OpenDate == t {
			out = append(out, merged[idx])
			idx++
			continue
		}
		out = append(out, WhaleRetailRow{OpenDate: t, RWValue: nil})
	}
	return out
}
