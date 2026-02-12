package data

// BotTrackerRow is one row for bot tracker (total, buy, sell, delta).
type BotTrackerRow struct {
	OpenDate       int64
	TotalBotTrade  float64
	Buy            float64
	Sell           float64
	Delta          float64
}

// FindFirstMissingDateBT returns first timestamp in [startTime, endTime] not covered by rows.
func FindFirstMissingDateBT(rows []BotTrackerRow, startTime, endTime, interval int64) *int64 {
	return FindFirstMissingDateBy(rows, startTime, endTime, interval, func(r BotTrackerRow) int64 { return r.OpenDate })
}

// FindFirstMissingDateTOC returns first timestamp in [startTime, endTime] not covered by rows.
func FindFirstMissingDateTOC(rows []TOCRow, startTime, endTime, interval int64) *int64 {
	return FindFirstMissingDateBy(rows, startTime, endTime, interval, func(r TOCRow) int64 { return r.OpenDate })
}

// FindFirstMissingDateLMO returns first timestamp in [startTime, endTime] not covered by rows.
func FindFirstMissingDateLMO(rows []LimitMarketOrderRow, startTime, endTime, interval int64) *int64 {
	return FindFirstMissingDateBy(rows, startTime, endTime, interval, func(r LimitMarketOrderRow) int64 { return r.OpenDate })
}

// FindFirstMissingDateSlippage returns first timestamp in [startTime, endTime] not covered by rows.
func FindFirstMissingDateSlippage(rows []SlippageRow, startTime, endTime, interval int64) *int64 {
	return FindFirstMissingDateBy(rows, startTime, endTime, interval, func(r SlippageRow) int64 { return r.OpenDate })
}

// FindFirstMissingDatePreviousLevel returns first timestamp in [startTime, endTime] not covered by rows.
func FindFirstMissingDatePreviousLevel(rows []PreviousLevelRow, startTime, endTime, interval int64) *int64 {
	return FindFirstMissingDateBy(rows, startTime, endTime, interval, func(r PreviousLevelRow) int64 { return r.OpenDate })
}

// MergeOrderflow merges redis and db rows by OpenDate (DB wins on tie).
func MergeOrderflow(redisData, dbData []BotTrackerRow) []BotTrackerRow {
	return MergeByOpenDate(redisData, dbData, func(r BotTrackerRow) int64 { return r.OpenDate })
}

// AggregateBotTracker sums TotalBotTrade, Buy, Sell, Delta across exchanges per timestamp.
func AggregateBotTracker(datasets [][]BotTrackerRow, startTime, endTime, interval int64) []BotTrackerRow {
	pointers := make([]int, len(datasets))
	var result []BotTrackerRow
	for t := startTime; t <= endTime; t += interval {
		var total, buy, sell, delta float64
		matched := false
		for i, data := range datasets {
			p := pointers[i]
			for p < len(data) && data[p].OpenDate < t {
				p++
			}
			if p < len(data) && data[p].OpenDate == t {
				matched = true
				total += data[p].TotalBotTrade
				buy += data[p].Buy
				sell += data[p].Sell
				delta += data[p].Delta
				p++
			}
			pointers[i] = p
		}
		if matched {
			result = append(result, BotTrackerRow{OpenDate: t, TotalBotTrade: total, Buy: buy, Sell: sell, Delta: delta})
		}
	}
	return result
}

// TOCRow is one row for transfer of contracts / participation ratio.
type TOCRow struct {
	OpenDate              int64
	TransferOfContracts   float64
	ParticipationRatio    float64
	OIDelta               float64
	Volume                float64
}

func MergeTOC(redisData, dbData []TOCRow) []TOCRow {
	return MergeByOpenDate(redisData, dbData, func(r TOCRow) int64 { return r.OpenDate })
}

func AggregateTOC(datasets [][]TOCRow, startTime, endTime, interval int64) []TOCRow {
	pointers := make([]int, len(datasets))
	var result []TOCRow
	for t := startTime; t <= endTime; t += interval {
		var toc, oiDelta, vol float64
		matched := false
		for i, data := range datasets {
			p := pointers[i]
			for p < len(data) && data[p].OpenDate < t {
				p++
			}
			if p < len(data) && data[p].OpenDate == t {
				matched = true
				toc += data[p].TransferOfContracts
				oiDelta += data[p].OIDelta
				vol += data[p].Volume
				p++
			}
			pointers[i] = p
		}
		if matched {
			ratio := 0.0
			if vol != 0 {
				ratio = oiDelta / vol
				if ratio < -1 {
					ratio = -1
				}
				if ratio > 1 {
					ratio = 1
				}
			}
			result = append(result, TOCRow{OpenDate: t, TransferOfContracts: toc, ParticipationRatio: ratio, OIDelta: oiDelta, Volume: vol})
		}
	}
	return result
}

// LimitMarketOrderRow is one row for limit/market order endpoints.
type LimitMarketOrderRow struct {
	OpenDate         int64
	BuySizeUSD       float64
	SellSizeUSD      float64
	BuyMarketCount   float64
	SellMarketCount  float64
	BuyLimitCount    float64
	SellLimitCount   float64
	BuyLimitSizeUSD  float64
	SellLimitSizeUSD float64
}

func MergeLMO(redisData, dbData []LimitMarketOrderRow) []LimitMarketOrderRow {
	return MergeByOpenDate(redisData, dbData, func(r LimitMarketOrderRow) int64 { return r.OpenDate })
}

func AggregateLMO(datasets [][]LimitMarketOrderRow, startTime, endTime, interval int64) []LimitMarketOrderRow {
	pointers := make([]int, len(datasets))
	var result []LimitMarketOrderRow
	for t := startTime; t <= endTime; t += interval {
		var buySize, sellSize, buyM, sellM, buyL, sellL, buyLSize, sellLSize float64
		matched := false
		for i, data := range datasets {
			p := pointers[i]
			for p < len(data) && data[p].OpenDate < t {
				p++
			}
			if p < len(data) && data[p].OpenDate == t {
				matched = true
				buySize += data[p].BuySizeUSD
				sellSize += data[p].SellSizeUSD
				buyM += data[p].BuyMarketCount
				sellM += data[p].SellMarketCount
				buyL += data[p].BuyLimitCount
				sellL += data[p].SellLimitCount
				buyLSize += data[p].BuyLimitSizeUSD
				sellLSize += data[p].SellLimitSizeUSD
				p++
			}
			pointers[i] = p
		}
		if matched {
			result = append(result, LimitMarketOrderRow{
				OpenDate: t, BuySizeUSD: buySize, SellSizeUSD: sellSize,
				BuyMarketCount: buyM, SellMarketCount: sellM,
				BuyLimitCount: buyL, SellLimitCount: sellL,
				BuyLimitSizeUSD: buyLSize, SellLimitSizeUSD: sellLSize,
			})
		}
	}
	return result
}

// SlippageRow is one row for slippage (tradeType "all" aggregation).
type SlippageRow struct {
	OpenDate  int64
	High      float64
	Total     float64
	SellHigh  float64
	SellTotal float64
	BuyHigh   float64
	BuyTotal  float64
}

func MergeSlippage(redisData, dbData []SlippageRow) []SlippageRow {
	return MergeByOpenDate(redisData, dbData, func(r SlippageRow) int64 { return r.OpenDate })
}

func AggregateSlippage(datasets [][]SlippageRow, startTime, endTime, interval int64) []SlippageRow {
	pointers := make([]int, len(datasets))
	var result []SlippageRow
	for t := startTime; t <= endTime; t += interval {
		var high, total, sellHigh, sellTotal, buyHigh, buyTotal float64
		matched := false
		for i, data := range datasets {
			p := pointers[i]
			for p < len(data) && data[p].OpenDate < t {
				p++
			}
			if p < len(data) && data[p].OpenDate == t {
				matched = true
				high += data[p].High
				total += data[p].Total
				sellHigh += data[p].SellHigh
				sellTotal += data[p].SellTotal
				buyHigh += data[p].BuyHigh
				buyTotal += data[p].BuyTotal
				p++
			}
			pointers[i] = p
		}
		if matched {
			result = append(result, SlippageRow{OpenDate: t, High: high, Total: total, SellHigh: sellHigh, SellTotal: sellTotal, BuyHigh: buyHigh, BuyTotal: buyTotal})
		}
	}
	return result
}

// PreviousLevelRow is one row for pd/pw/pm levels.
type PreviousLevelRow struct {
	OpenDate int64
	PdOpen   float64
	PdHigh   float64
	PdLow    float64
	PdEq     float64
}

func MergePreviousLevel(redisData, dbData []PreviousLevelRow) []PreviousLevelRow {
	return MergeByOpenDate(redisData, dbData, func(r PreviousLevelRow) int64 { return r.OpenDate })
}
