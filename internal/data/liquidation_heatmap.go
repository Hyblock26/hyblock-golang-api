package data

// LiquidationHeatmapRow is one row for liquidation heatmap (OHLC). Nil pointer = missing.
type LiquidationHeatmapRow struct {
	OpenDate       int64
	Open           *float64
	High           *float64
	Low            *float64
	Close          *float64
	BuyVolume      *float64
	SellVolume     *float64
	ExchangeXIndex int
	Exchange       string
	LiqTypeArr     int64
}

// FindFirstMissingDateLiquidationHeatmap returns the first timestamp in [startTime, endTime] not covered by data.
func FindFirstMissingDateLiquidationHeatmap(data []LiquidationHeatmapRow, startTime, endTime, interval int64) *int64 {
	return FindFirstMissingDateBy(data, startTime, endTime, interval, func(r LiquidationHeatmapRow) int64 { return r.OpenDate })
}

// MergeLiquidationHeatmap merges redis and db liquidation heatmap rows by OpenDate (DB wins on tie).
func MergeLiquidationHeatmap(redisData, dbData []LiquidationHeatmapRow) []LiquidationHeatmapRow {
	return MergeByOpenDate(redisData, dbData, func(r LiquidationHeatmapRow) int64 { return r.OpenDate })
}

// FillMissingTradeCandles returns one row per candle in [startTime, endTime); missing candles get nil for numeric fields.
func FillMissingLiquidationHeatmapCandles(merged []LiquidationHeatmapRow, startTime, endTime, interval int64) []LiquidationHeatmapRow {
	var out []LiquidationHeatmapRow
	idx := 0
	for t := startTime; t < endTime; t += interval {
		if idx < len(merged) && merged[idx].OpenDate == t {
			out = append(out, merged[idx])
			idx++
			continue
		}
		out = append(out, LiquidationHeatmapRow{OpenDate: t, Open: nil, High: nil, Low: nil, Close: nil, BuyVolume: nil, SellVolume: nil})
	}
	return out
}
