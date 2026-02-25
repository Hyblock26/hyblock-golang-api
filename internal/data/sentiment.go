package data

// MarginLendingRatioRow is one row for marginLendingRatio/sentiment (marginLendingRatio). Nil pointer = missing.
type MarginLendingRatioRow struct {
	OpenDate           int64
	MarginLendingRatio *float64
}

// FindFirstMissingDateMarginLendingRatio returns the first timestamp in [startTime, endTime] not covered by data.
func FindFirstMissingDateMarginLendingRatio(data []MarginLendingRatioRow, startTime, endTime, interval int64) *int64 {
	return FindFirstMissingDateBy(data, startTime, endTime, interval, func(r MarginLendingRatioRow) int64 { return r.OpenDate })
}

// MergeMarginLendingRatio merges redis and db MarginLendingRatio rows by OpenDate (DB wins on tie).
func MergeMarginLendingRatio(redisData, dbData []MarginLendingRatioRow) []MarginLendingRatioRow {
	return MergeByOpenDate(redisData, dbData, func(r MarginLendingRatioRow) int64 { return r.OpenDate })
}

// FillMissingMergeMarginLendingRatioCandles returns one row per candle in [startTime, endTime); missing candles get nil for numeric fields.
func FillMissingMergeMarginLendingRatioCandles(merged []MarginLendingRatioRow, startTime, endTime, interval int64) []MarginLendingRatioRow {
	var out []MarginLendingRatioRow
	idx := 0
	for t := startTime; t < endTime; t += interval {
		if idx < len(merged) && merged[idx].OpenDate == t {
			out = append(out, merged[idx])
			idx++
			continue
		}
		out = append(out, MarginLendingRatioRow{OpenDate: t, MarginLendingRatio: nil})
	}
	return out
}

// FearAndGreedRow is one row for marginLendingRatio/sentiment (marginLendingRatio). Nil pointer = missing.
type FearAndGreedRow struct {
	OpenDate     int64
	FearAndGreed *float64
}

// FindFirstMissingDateMarginLendingRatio returns the first timestamp in [startTime, endTime] not covered by data.
func FindFirstMissingDateFearAndGreed(data []FearAndGreedRow, startTime, endTime, interval int64) *int64 {
	return FindFirstMissingDateBy(data, startTime, endTime, interval, func(r FearAndGreedRow) int64 { return r.OpenDate })
}

// MergeFearAndGreed merges redis and db FearAndGreed rows by OpenDate (DB wins on tie).
func MergeFearAndGreed(redisData, dbData []FearAndGreedRow) []FearAndGreedRow {
	return MergeByOpenDate(redisData, dbData, func(r FearAndGreedRow) int64 { return r.OpenDate })
}

// FillMissingMergeFearAndGreedCandles returns one row per candle in [startTime, endTime); missing candles get nil for numeric fields.
func FillMissingMergeFearAndGreedCandles(merged []FearAndGreedRow, startTime, endTime, interval int64) []FearAndGreedRow {
	var out []FearAndGreedRow
	idx := 0
	for t := startTime; t < endTime; t += interval {
		if idx < len(merged) && merged[idx].OpenDate == t {
			out = append(out, merged[idx])
			idx++
			continue
		}
		out = append(out, FearAndGreedRow{OpenDate: t, FearAndGreed: nil})
	}
	return out
}

// UserBotRatioRow is one row for marginLendingRatio/sentiment (userBotRatio). Nil pointer = missing.
type UserBotRatioRow struct {
	OpenDate int64
	Users    *float64
	Bots     *float64
	UbRatio  *float64
}

// FindFirstMissingDateUserBotRatio returns the first timestamp in [startTime, endTime] not covered by data.
func FindFirstMissingDateUserBotRatio(data []UserBotRatioRow, startTime, endTime, interval int64) *int64 {
	return FindFirstMissingDateBy(data, startTime, endTime, interval, func(r UserBotRatioRow) int64 { return r.OpenDate })
}

// MergeUserBotRatio merges redis and db UserBotRatio rows by OpenDate (DB wins on tie).
func MergeUserBotRatio(redisData, dbData []UserBotRatioRow) []UserBotRatioRow {
	return MergeByOpenDate(redisData, dbData, func(r UserBotRatioRow) int64 { return r.OpenDate })
}

// FillMissingMergeUserBotRatioCandles returns one row per candle in [startTime, endTime); missing candles get nil for numeric fields.
func FillMissingMergeUserBotRatioCandles(merged []UserBotRatioRow, startTime, endTime, interval int64) []UserBotRatioRow {
	var out []UserBotRatioRow
	idx := 0
	for t := startTime; t < endTime; t += interval {
		if idx < len(merged) && merged[idx].OpenDate == t {
			out = append(out, merged[idx])
			idx++
			continue
		}
		out = append(out, UserBotRatioRow{OpenDate: t, Users: nil, Bots: nil, UbRatio: nil})
	}
	return out
}

// StableCoinPremiumRow is one row for marginLendingRatio/sentiment (stableCoinPremium). Nil pointer = missing.
type StableCoinPremiumRow struct {
	OpenDate    int64
	UsdcPremium *float64
	UsdtPremium *float64
}

// FindFirstMissingDateStableCoinPremium returns the first timestamp in [startTime, endTime] not covered by data.
func FindFirstMissingDateStableCoinPremium(data []StableCoinPremiumRow, startTime, endTime, interval int64) *int64 {
	return FindFirstMissingDateBy(data, startTime, endTime, interval, func(r StableCoinPremiumRow) int64 { return r.OpenDate })
}

// MergeStableCoinPremium merges redis and db StableCoinPremium rows by OpenDate (DB wins on tie).
func MergeStableCoinPremium(redisData, dbData []StableCoinPremiumRow) []StableCoinPremiumRow {
	return MergeByOpenDate(redisData, dbData, func(r StableCoinPremiumRow) int64 { return r.OpenDate })
}

// FillMissingMergeStableCoinPremiumCandles returns one row per candle in [startTime, endTime); missing candles get nil for numeric fields.
func FillMissingMergeStableCoinPremiumCandles(merged []StableCoinPremiumRow, startTime, endTime, interval int64) []StableCoinPremiumRow {
	var out []StableCoinPremiumRow
	idx := 0
	for t := startTime; t < endTime; t += interval {
		if idx < len(merged) && merged[idx].OpenDate == t {
			out = append(out, merged[idx])
			idx++
			continue
		}
		out = append(out, StableCoinPremiumRow{OpenDate: t, UsdcPremium: nil, UsdtPremium: nil})
	}
	return out
}
