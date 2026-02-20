package data

// FundingRow is a single row of funding rate data (openDate + rates). Nil pointer = missing.
type FundingRow struct {
	OpenDate              int64
	FundingRate           *float64
	IndicativeFundingRate *float64
}

func FindFirstMissingDate(redisData []FundingRow, startTime, endTime, interval int64) *int64 {
	return FindFirstMissingDateBy(redisData, startTime, endTime, interval, func(r FundingRow) int64 { return r.OpenDate })
}

func MergeDBRedisData(redisData, dbData []FundingRow) []FundingRow {
	return MergeByOpenDate(redisData, dbData, func(r FundingRow) int64 { return r.OpenDate })
}

// FillMissingFundingCandles returns one row per candle in [startTime, endTime); missing candles get nil for rate fields.
// merged must be sorted by OpenDate ascending.
func FillMissingFundingCandles(merged []FundingRow, startTime, endTime, interval int64) []FundingRow {
	var out []FundingRow
	idx := 0
	for t := startTime; t < endTime; t += interval {
		if idx < len(merged) && merged[idx].OpenDate == t {
			out = append(out, merged[idx])
			idx++
			continue
		}
		out = append(out, FundingRow{OpenDate: t, FundingRate: nil, IndicativeFundingRate: nil})
	}
	return out
}

func AggregateNonNested(exchangesData [][]FundingRow, startTime, endTime, interval int64) []FundingRow {
	pointers := make([]int, len(exchangesData))
	var result []FundingRow
	for t := startTime; t < endTime; t += interval {
		var fr, ifr float64
		var hasAnyFR, hasAnyIFR bool
		matched := false
		for i, data := range exchangesData {
			p := pointers[i]
			for p < len(data) && data[p].OpenDate < t {
				p++
			}
			if p < len(data) && data[p].OpenDate == t {
				matched = true
				if data[p].FundingRate != nil {
					fr += *data[p].FundingRate
					hasAnyFR = true
				}
				if data[p].IndicativeFundingRate != nil {
					ifr += *data[p].IndicativeFundingRate
					hasAnyIFR = true
				}
				p++
			}
			pointers[i] = p
		}
		if matched {
			var frPtr, ifrPtr *float64
			if hasAnyFR {
				fr2 := fr
				frPtr = &fr2
			}
			if hasAnyIFR {
				ifr2 := ifr
				ifrPtr = &ifr2
			}
			result = append(result, FundingRow{OpenDate: t, FundingRate: frPtr, IndicativeFundingRate: ifrPtr})
		}
	}
	return result
}
