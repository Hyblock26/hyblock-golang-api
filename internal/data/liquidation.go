package data

// LiquidationRow is one row for global liquidations (long/short).
type LiquidationRow struct {
	OpenDate          int64
	LongLiquidation   float64
	ShortLiquidation  float64
}

// FindFirstMissingDateLiquidation returns first timestamp in [startTime, endTime] not covered by rows.
func FindFirstMissingDateLiquidation(rows []LiquidationRow, startTime, endTime, interval int64) *int64 {
	return FindFirstMissingDateBy(rows, startTime, endTime, interval, func(r LiquidationRow) int64 { return r.OpenDate })
}

// MergeLiquidation merges redis and db rows by OpenDate (DB wins).
func MergeLiquidation(redisData, dbData []LiquidationRow) []LiquidationRow {
	return MergeByOpenDate(redisData, dbData, func(r LiquidationRow) int64 { return r.OpenDate })
}

// AggregateLiquidation sums long/short across exchanges per timestamp.
func AggregateLiquidation(datasets [][]LiquidationRow, startTime, endTime, interval int64) []LiquidationRow {
	pointers := make([]int, len(datasets))
	var result []LiquidationRow
	for t := startTime; t <= endTime; t += interval {
		var longLiq, shortLiq float64
		matched := false
		for i, data := range datasets {
			p := pointers[i]
			for p < len(data) && data[p].OpenDate < t {
				p++
			}
			if p < len(data) && data[p].OpenDate == t {
				matched = true
				longLiq += data[p].LongLiquidation
				shortLiq += data[p].ShortLiquidation
				p++
			}
			pointers[i] = p
		}
		if matched {
			result = append(result, LiquidationRow{OpenDate: t, LongLiquidation: longLiq, ShortLiquidation: shortLiq})
		}
	}
	return result
}

// LiqLevelRow is one row for liquidation levels (totalSize, totalCount; long and short merged).
type LiqLevelRow struct {
	OpenDate   int64
	TotalSize  float64
	TotalCount float64
}

// LiqLevelDeltaRow adds deltas (sizeDelta, countDelta from previous bucket).
type LiqLevelDeltaRow struct {
	OpenDate    int64
	TotalSize   float64
	TotalCount  float64
	SizeDelta   float64
	CountDelta  float64
}

// MergeLiqLevelsByOpenDate merges long and short rows by OpenDate (sum totalSize, totalCount). Both slices must be sorted by OpenDate.
func MergeLiqLevelsByOpenDate(longRows, shortRows []LiqLevelRow, startTime, endTime, interval int64) []LiqLevelRow {
	pointers := [2]int{0, 0}
	datasets := [][]LiqLevelRow{longRows, shortRows}
	var result []LiqLevelRow
	for t := startTime; t <= endTime; t += interval {
		var size, count float64
		matched := false
		for i, data := range datasets {
			p := pointers[i]
			for p < len(data) && data[p].OpenDate < t {
				p++
			}
			if p < len(data) && data[p].OpenDate == t {
				matched = true
				size += data[p].TotalSize
				count += data[p].TotalCount
				p++
			}
			pointers[i] = p
		}
		if matched {
			result = append(result, LiqLevelRow{OpenDate: t, TotalSize: size, TotalCount: count})
		}
	}
	return result
}

// LiqLevelsWithDeltas computes size/count deltas (current - previous) from merged rows.
func LiqLevelsWithDeltas(rows []LiqLevelRow) []LiqLevelDeltaRow {
	out := make([]LiqLevelDeltaRow, len(rows))
	var prevSize, prevCount float64
	for i, r := range rows {
		out[i] = LiqLevelDeltaRow{
			OpenDate:   r.OpenDate,
			TotalSize:  r.TotalSize,
			TotalCount: r.TotalCount,
			SizeDelta:  r.TotalSize - prevSize,
			CountDelta: r.TotalCount - prevCount,
		}
		prevSize = r.TotalSize
		prevCount = r.TotalCount
	}
	return out
}

// AccumulateAnchorLiqLevels computes cumulative totalSize and totalCount within each anchor period (resets at period boundary).
func AccumulateAnchorLiqLevels(rows []LiqLevelRow, periodSeconds int64) []LiqLevelDeltaRow {
	out := make([]LiqLevelDeltaRow, 0, len(rows))
	var lastAnchor int64 = -1
	var cumSize, cumCount float64
	for _, r := range rows {
		anchorTime := r.OpenDate - (r.OpenDate % periodSeconds)
		if lastAnchor < 0 || (r.OpenDate-lastAnchor) >= periodSeconds {
			cumSize = r.TotalSize
			cumCount = r.TotalCount
			lastAnchor = anchorTime
		} else {
			cumSize += r.TotalSize
			cumCount += r.TotalCount
		}
		out = append(out, LiqLevelDeltaRow{OpenDate: r.OpenDate, TotalSize: cumSize, TotalCount: cumCount, SizeDelta: 0, CountDelta: 0})
	}
	return out
}

// SliceLiqLevelsFromOpenTime returns rows with OpenDate >= openTime.
func SliceLiqLevelsFromOpenTime(rows []LiqLevelDeltaRow, openTime int64) []LiqLevelDeltaRow {
	for i, r := range rows {
		if r.OpenDate >= openTime {
			return rows[i:]
		}
	}
	return nil
}
