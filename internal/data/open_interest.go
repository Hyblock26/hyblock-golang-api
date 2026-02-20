package data

// OpenInterestRow is one row for open interest (OHLC). Nil pointer = missing.
type OpenInterestRow struct {
	OpenDate int64
	Open     *float64
	High     *float64
	Low      *float64
	Close    *float64
}

// FindFirstMissingDateOpenInterest returns first timestamp in [startTime, endTime] not covered by rows.
func FindFirstMissingDateOpenInterest(rows []OpenInterestRow, startTime, endTime, interval int64) *int64 {
	return FindFirstMissingDateBy(rows, startTime, endTime, interval, func(r OpenInterestRow) int64 { return r.OpenDate })
}

// MergeOpenInterest merges redis and db rows by OpenDate (DB wins).
func MergeOpenInterest(redisData, dbData []OpenInterestRow) []OpenInterestRow {
	return MergeByOpenDate(redisData, dbData, func(r OpenInterestRow) int64 { return r.OpenDate })
}

// FillMissingOpenInterestCandles returns one row per candle in [startTime, endTime); missing candles get nil for numeric fields.
func FillMissingOpenInterestCandles(merged []OpenInterestRow, startTime, endTime, interval int64) []OpenInterestRow {
	var out []OpenInterestRow
	idx := 0
	for t := startTime; t < endTime; t += interval {
		if idx < len(merged) && merged[idx].OpenDate == t {
			out = append(out, merged[idx])
			idx++
			continue
		}
		out = append(out, OpenInterestRow{OpenDate: t, Open: nil, High: nil, Low: nil, Close: nil})
	}
	return out
}

// AggregateOpenInterest aggregates multiple exchange datasets by openDate.
func AggregateOpenInterest(datasets [][]OpenInterestRow, startTime, endTime, interval int64) []OpenInterestRow {
	pointers := make([]int, len(datasets))
	var result []OpenInterestRow
	for t := startTime; t < endTime; t += interval {
		var open, high, low, close float64
		var hasAnyOpen, hasAnyHigh, hasAnyLow, hasAnyClose bool
		matched := false
		for i, data := range datasets {
			p := pointers[i]
			for p < len(data) && data[p].OpenDate < t {
				p++
			}
			if p < len(data) && data[p].OpenDate == t {
				matched = true
				if data[p].Open != nil {
					open += *data[p].Open
					hasAnyOpen = true
				}
				if data[p].High != nil {
					high += *data[p].High
					hasAnyHigh = true
				}
				if data[p].Low != nil {
					low += *data[p].Low
					hasAnyLow = true
				}
				if data[p].Close != nil {
					close += *data[p].Close
					hasAnyClose = true
				}
				p++
			}
			pointers[i] = p
		}
		if matched {
			var oPtr, hPtr, lPtr, cPtr *float64
			if hasAnyOpen {
				o := open
				oPtr = &o
			}
			if hasAnyHigh {
				h := high
				hPtr = &h
			}
			if hasAnyLow {
				l := low
				lPtr = &l
			}
			if hasAnyClose {
				c := close
				cPtr = &c
			}
			result = append(result, OpenInterestRow{OpenDate: t, Open: oPtr, High: hPtr, Low: lPtr, Close: cPtr})
		}
	}
	return result
}

// OpenInterestDeltaRow is one row for openInterestDelta (close - open).
type OpenInterestDeltaRow struct {
	OpenDate          int64
	OpenInterestDelta float64
}

// ToOpenInterestDelta converts OHLC rows to delta (close - open) per row.
func ToOpenInterestDelta(rows []OpenInterestRow) []OpenInterestDeltaRow {
	out := make([]OpenInterestDeltaRow, len(rows))
	for i, r := range rows {
		out[i] = OpenInterestDeltaRow{OpenDate: r.OpenDate, OpenInterestDelta: Float64Val(r.Close) - Float64Val(r.Open)}
	}
	return out
}

// AccumulateAnchorOIDelta computes cumulative OI delta within each anchor period.
func AccumulateAnchorOIDelta(rows []OpenInterestRow, periodSeconds int64) []OpenInterestDeltaRow {
	out := make([]OpenInterestDeltaRow, 0, len(rows))
	var lastAnchor int64 = -1
	var cumulative float64
	for _, r := range rows {
		closeVal, openVal := Float64Val(r.Close), Float64Val(r.Open)
		anchorTime := r.OpenDate - (r.OpenDate % periodSeconds)
		if lastAnchor < 0 || (r.OpenDate-lastAnchor) >= periodSeconds {
			cumulative = closeVal - openVal
			lastAnchor = anchorTime
		} else {
			cumulative += closeVal - openVal
		}
		out = append(out, OpenInterestDeltaRow{OpenDate: r.OpenDate, OpenInterestDelta: cumulative})
	}
	return out
}

// SliceOIDeltaFromOpenTime returns rows with OpenDate >= openTime.
func SliceOIDeltaFromOpenTime(rows []OpenInterestDeltaRow, openTime int64) []OpenInterestDeltaRow {
	for i, r := range rows {
		if r.OpenDate >= openTime {
			return rows[i:]
		}
	}
	return nil
}
