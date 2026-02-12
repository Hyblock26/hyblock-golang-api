package data

// TopTraderRow is one row for top trader (longPct, shortPct, lsRatio).
type TopTraderRow struct {
	OpenDate int64
	LongPct  float64
	ShortPct float64
	LsRatio  float64
}

// FindFirstMissingDateTopTrader returns first timestamp in [startTime, endTime] not covered by rows.
func FindFirstMissingDateTopTrader(rows []TopTraderRow, startTime, endTime, interval int64) *int64 {
	return FindFirstMissingDateBy(rows, startTime, endTime, interval, func(r TopTraderRow) int64 { return r.OpenDate })
}

// MergeTopTrader merges redis and db rows by OpenDate (DB wins).
func MergeTopTrader(redisData, dbData []TopTraderRow) []TopTraderRow {
	return MergeByOpenDate(redisData, dbData, func(r TopTraderRow) int64 { return r.OpenDate })
}

// NetLongShortRow is one row for net long short (netLongs, netShorts).
type NetLongShortRow struct {
	OpenDate  int64
	NetLongs  float64
	NetShorts float64
}

// FindFirstMissingDateNetLongShort returns first timestamp in [startTime, endTime] not covered by rows.
func FindFirstMissingDateNetLongShort(rows []NetLongShortRow, startTime, endTime, interval int64) *int64 {
	return FindFirstMissingDateBy(rows, startTime, endTime, interval, func(r NetLongShortRow) int64 { return r.OpenDate })
}

// MergeNetLongShort merges redis and db rows by OpenDate.
func MergeNetLongShort(redisData, dbData []NetLongShortRow) []NetLongShortRow {
	return MergeByOpenDate(redisData, dbData, func(r NetLongShortRow) int64 { return r.OpenDate })
}

// AggregateNetLongShort sums netLongs, netShorts across exchanges per timestamp.
func AggregateNetLongShort(datasets [][]NetLongShortRow, startTime, endTime, interval int64) []NetLongShortRow {
	pointers := make([]int, len(datasets))
	var result []NetLongShortRow
	for t := startTime; t <= endTime; t += interval {
		var netLongs, netShorts float64
		matched := false
		for i, data := range datasets {
			p := pointers[i]
			for p < len(data) && data[p].OpenDate < t {
				p++
			}
			if p < len(data) && data[p].OpenDate == t {
				matched = true
				netLongs += data[p].NetLongs
				netShorts += data[p].NetShorts
				p++
			}
			pointers[i] = p
		}
		if matched {
			result = append(result, NetLongShortRow{OpenDate: t, NetLongs: netLongs, NetShorts: netShorts})
		}
	}
	return result
}

// TrueRetailRow is one row for true retail (longPct, shortPct).
type TrueRetailRow struct {
	OpenDate int64
	LongPct  float64
	ShortPct float64
}

// FindFirstMissingDateTrueRetail returns first timestamp in [startTime, endTime] not covered by rows.
func FindFirstMissingDateTrueRetail(rows []TrueRetailRow, startTime, endTime, interval int64) *int64 {
	return FindFirstMissingDateBy(rows, startTime, endTime, interval, func(r TrueRetailRow) int64 { return r.OpenDate })
}

// MergeTrueRetail merges redis and db rows by OpenDate.
func MergeTrueRetail(redisData, dbData []TrueRetailRow) []TrueRetailRow {
	return MergeByOpenDate(redisData, dbData, func(r TrueRetailRow) int64 { return r.OpenDate })
}

// WhaleRetailRow is one row for whale retail (whaleRetailDelta / rwValue).
type WhaleRetailRow struct {
	OpenDate int64
	RWValue  float64
}

// FindFirstMissingDateWhaleRetail returns first timestamp in [startTime, endTime] not covered by rows.
func FindFirstMissingDateWhaleRetail(rows []WhaleRetailRow, startTime, endTime, interval int64) *int64 {
	return FindFirstMissingDateBy(rows, startTime, endTime, interval, func(r WhaleRetailRow) int64 { return r.OpenDate })
}

// MergeWhaleRetail merges redis and db rows by OpenDate.
func MergeWhaleRetail(redisData, dbData []WhaleRetailRow) []WhaleRetailRow {
	return MergeByOpenDate(redisData, dbData, func(r WhaleRetailRow) int64 { return r.OpenDate })
}
