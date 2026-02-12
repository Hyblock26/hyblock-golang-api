package data

// FearGreedRow is one row for fear and greed (openDate, value).
type FearGreedRow struct {
	OpenDate int64
	Value    float64
}

// FindFirstMissingDateFearGreed returns first timestamp in [startTime, endTime] not covered by rows.
func FindFirstMissingDateFearGreed(rows []FearGreedRow, startTime, endTime, interval int64) *int64 {
	return FindFirstMissingDateBy(rows, startTime, endTime, interval, func(r FearGreedRow) int64 { return r.OpenDate })
}

// MergeFearGreed merges redis and db rows by OpenDate (DB wins).
func MergeFearGreed(redisData, dbData []FearGreedRow) []FearGreedRow {
	return MergeByOpenDate(redisData, dbData, func(r FearGreedRow) int64 { return r.OpenDate })
}

// UserBotRatioRow is one row for user bot ratio (users, bots, ubRatio).
type UserBotRatioRow struct {
	OpenDate int64
	Users    float64
	Bots     float64
	UbRatio  float64
}

// FindFirstMissingDateUserBotRatio returns first timestamp not covered by rows.
func FindFirstMissingDateUserBotRatio(rows []UserBotRatioRow, startTime, endTime, interval int64) *int64 {
	return FindFirstMissingDateBy(rows, startTime, endTime, interval, func(r UserBotRatioRow) int64 { return r.OpenDate })
}

// MergeUserBotRatio merges redis and db rows by OpenDate.
func MergeUserBotRatio(redisData, dbData []UserBotRatioRow) []UserBotRatioRow {
	return MergeByOpenDate(redisData, dbData, func(r UserBotRatioRow) int64 { return r.OpenDate })
}

// MarginLendingRatioRow is one row for margin lending ratio.
type MarginLendingRatioRow struct {
	OpenDate          int64
	MarginLendingRatio float64
}

// FindFirstMissingDateMarginLendingRatio returns first timestamp not covered by rows.
func FindFirstMissingDateMarginLendingRatio(rows []MarginLendingRatioRow, startTime, endTime, interval int64) *int64 {
	return FindFirstMissingDateBy(rows, startTime, endTime, interval, func(r MarginLendingRatioRow) int64 { return r.OpenDate })
}

// MergeMarginLendingRatio merges redis and db rows by OpenDate.
func MergeMarginLendingRatio(redisData, dbData []MarginLendingRatioRow) []MarginLendingRatioRow {
	return MergeByOpenDate(redisData, dbData, func(r MarginLendingRatioRow) int64 { return r.OpenDate })
}
