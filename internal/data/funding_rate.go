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
		matched := false
		for i, data := range exchangesData {
			p := pointers[i]
			for p < len(data) && data[p].OpenDate < t {
				p++
			}
			if p < len(data) && data[p].OpenDate == t {
				matched = true
				fr += Float64Val(data[p].FundingRate)
				ifr += Float64Val(data[p].IndicativeFundingRate)
				p++
			}
			pointers[i] = p
		}
		if matched {
			fr2, ifr2 := fr, ifr
			result = append(result, FundingRow{OpenDate: t, FundingRate: &fr2, IndicativeFundingRate: &ifr2})
		}
	}
	return result
}
