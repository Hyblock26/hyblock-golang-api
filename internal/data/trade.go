package data

// TradeRow is one row for klines/trade (OHLC).
type TradeRow struct {
	OpenDate int64
	Open     float64
	High     float64
	Low      float64
	Close    float64
}

// FindFirstMissingDateTrade returns the first timestamp in [startTime, endTime] not covered by data.
func FindFirstMissingDateTrade(data []TradeRow, startTime, endTime, interval int64) *int64 {
	return FindFirstMissingDateBy(data, startTime, endTime, interval, func(r TradeRow) int64 { return r.OpenDate })
}

// MergeTrade merges redis and db trade rows by OpenDate (DB wins on tie).
func MergeTrade(redisData, dbData []TradeRow) []TradeRow {
	return MergeByOpenDate(redisData, dbData, func(r TradeRow) int64 { return r.OpenDate })
}
