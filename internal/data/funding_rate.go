package data

// FundingRow is a single row of funding rate data (openDate + rates).
type FundingRow struct {
	OpenDate              int64
	FundingRate           float64
	IndicativeFundingRate float64
}

// FindFirstMissingDate returns the first timestamp in [startTime, endTime] not covered by redisData (same as Python).
func FindFirstMissingDate(redisData []FundingRow, startTime, endTime, interval int64) *int64 {
	return FindFirstMissingDateBy(redisData, startTime, endTime, interval, func(r FundingRow) int64 { return r.OpenDate })
}

// MergeDBRedisData merges redis and db data by openDate, preferring DB (same as Python merge_db_redis_data).
func MergeDBRedisData(redisData, dbData []FundingRow) []FundingRow {
	return MergeByOpenDate(redisData, dbData, func(r FundingRow) int64 { return r.OpenDate })
}

// AggregateNonNested aggregates multiple exchange datasets by openDate (same as Python aggregate_non_nested_data).
func AggregateNonNested(exchangesData [][]FundingRow, startTime, endTime, interval int64) []FundingRow {
	pointers := make([]int, len(exchangesData))
	var result []FundingRow
	for t := startTime; t <= endTime; t += interval {
		row := FundingRow{OpenDate: t}
		var fr, ifr float64
		matched := false
		for i, data := range exchangesData {
			p := pointers[i]
			for p < len(data) && data[p].OpenDate < t {
				p++
			}
			if p < len(data) && data[p].OpenDate == t {
				matched = true
				fr += data[p].FundingRate
				ifr += data[p].IndicativeFundingRate
				p++
			}
			pointers[i] = p
		}
		if matched {
			row.FundingRate = fr
			row.IndicativeFundingRate = ifr
			result = append(result, row)
		}
	}
	return result
}
