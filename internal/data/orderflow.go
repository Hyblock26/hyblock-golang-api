package data

// BotTrackerRow is one row for bot tracker (total, buy, sell, delta). Nil pointer = missing.
type BotTrackerRow struct {
	OpenDate      int64
	TotalBotTrade *float64
	Buy           *float64
	Sell          *float64
	Delta         *float64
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

// FillMissingBotTrackerCandles returns one row per candle in [startTime, endTime); missing candles get nil for numeric fields.
// merged must be sorted by OpenDate ascending.
func FillMissingBotTrackerCandles(merged []BotTrackerRow, startTime, endTime, interval int64) []BotTrackerRow {
	var out []BotTrackerRow
	idx := 0
	for t := startTime; t < endTime; t += interval {
		if idx < len(merged) && merged[idx].OpenDate == t {
			out = append(out, merged[idx])
			idx++
			continue
		}
		out = append(out, BotTrackerRow{OpenDate: t, TotalBotTrade: nil, Buy: nil, Sell: nil, Delta: nil})
	}
	return out
}

// AggregateBotTracker sums TotalBotTrade, Buy, Sell, Delta across exchanges per timestamp.
func AggregateBotTracker(datasets [][]BotTrackerRow, startTime, endTime, interval int64) []BotTrackerRow {
	pointers := make([]int, len(datasets))
	var result []BotTrackerRow
	for t := startTime; t < endTime; t += interval {
		var total, buy, sell, delta float64
		matched := false
		for i, data := range datasets {
			p := pointers[i]
			for p < len(data) && data[p].OpenDate < t {
				p++
			}
			if p < len(data) && data[p].OpenDate == t {
				matched = true
				total += Float64Val(data[p].TotalBotTrade)
				buy += Float64Val(data[p].Buy)
				sell += Float64Val(data[p].Sell)
				delta += Float64Val(data[p].Delta)
				p++
			}
			pointers[i] = p
		}
		if matched {
			total2, buy2, sell2, delta2 := total, buy, sell, delta
			result = append(result, BotTrackerRow{OpenDate: t, TotalBotTrade: &total2, Buy: &buy2, Sell: &sell2, Delta: &delta2})
		}
	}
	return result
}

// TOCRow is one row for transfer of contracts / participation ratio. Nil pointer = missing.
type TOCRow struct {
	OpenDate            int64
	TransferOfContracts *float64
	ParticipationRatio  *float64
	OIDelta             *float64
	Volume              *float64
}

func MergeTOC(redisData, dbData []TOCRow) []TOCRow {
	return MergeByOpenDate(redisData, dbData, func(r TOCRow) int64 { return r.OpenDate })
}

// FillMissingTOCCandles returns one row per candle in [startTime, endTime); missing candles get nil for numeric fields.
func FillMissingTOCCandles(merged []TOCRow, startTime, endTime, interval int64) []TOCRow {
	var out []TOCRow
	idx := 0
	for t := startTime; t < endTime; t += interval {
		if idx < len(merged) && merged[idx].OpenDate == t {
			out = append(out, merged[idx])
			idx++
			continue
		}
		out = append(out, TOCRow{OpenDate: t, TransferOfContracts: nil, ParticipationRatio: nil, OIDelta: nil, Volume: nil})
	}
	return out
}

func AggregateTOC(datasets [][]TOCRow, startTime, endTime, interval int64) []TOCRow {
	pointers := make([]int, len(datasets))
	var result []TOCRow
	for t := startTime; t < endTime; t += interval {
		var toc, oiDelta, vol float64
		matched := false
		for i, data := range datasets {
			p := pointers[i]
			for p < len(data) && data[p].OpenDate < t {
				p++
			}
			if p < len(data) && data[p].OpenDate == t {
				matched = true
				toc += Float64Val(data[p].TransferOfContracts)
				oiDelta += Float64Val(data[p].OIDelta)
				vol += Float64Val(data[p].Volume)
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
			toc2, ratio2, oi2, vol2 := toc, ratio, oiDelta, vol
			result = append(result, TOCRow{OpenDate: t, TransferOfContracts: &toc2, ParticipationRatio: &ratio2, OIDelta: &oi2, Volume: &vol2})
		}
	}
	return result
}

// LimitMarketOrderRow is one row for limit/market order endpoints. Nil pointer = missing.
type LimitMarketOrderRow struct {
	OpenDate         int64
	BuySizeUSD       *float64
	SellSizeUSD      *float64
	BuyMarketCount   *float64
	SellMarketCount  *float64
	BuyLimitCount    *float64
	SellLimitCount   *float64
	BuyLimitSizeUSD  *float64
	SellLimitSizeUSD *float64
}

func MergeLMO(redisData, dbData []LimitMarketOrderRow) []LimitMarketOrderRow {
	return MergeByOpenDate(redisData, dbData, func(r LimitMarketOrderRow) int64 { return r.OpenDate })
}

// FillMissingLMOCandles returns one row per candle in [startTime, endTime); missing candles get nil for numeric fields.
func FillMissingLMOCandles(merged []LimitMarketOrderRow, startTime, endTime, interval int64) []LimitMarketOrderRow {
	var out []LimitMarketOrderRow
	idx := 0
	for t := startTime; t < endTime; t += interval {
		if idx < len(merged) && merged[idx].OpenDate == t {
			out = append(out, merged[idx])
			idx++
			continue
		}
		out = append(out, LimitMarketOrderRow{OpenDate: t, BuySizeUSD: nil, SellSizeUSD: nil, BuyMarketCount: nil, SellMarketCount: nil, BuyLimitCount: nil, SellLimitCount: nil, BuyLimitSizeUSD: nil, SellLimitSizeUSD: nil})
	}
	return out
}

func AggregateLMO(datasets [][]LimitMarketOrderRow, startTime, endTime, interval int64) []LimitMarketOrderRow {
	pointers := make([]int, len(datasets))
	var result []LimitMarketOrderRow
	for t := startTime; t < endTime; t += interval {
		var buySize, sellSize, buyM, sellM, buyL, sellL, buyLSize, sellLSize float64
		matched := false
		for i, data := range datasets {
			p := pointers[i]
			for p < len(data) && data[p].OpenDate < t {
				p++
			}
			if p < len(data) && data[p].OpenDate == t {
				matched = true
				buySize += Float64Val(data[p].BuySizeUSD)
				sellSize += Float64Val(data[p].SellSizeUSD)
				buyM += Float64Val(data[p].BuyMarketCount)
				sellM += Float64Val(data[p].SellMarketCount)
				buyL += Float64Val(data[p].BuyLimitCount)
				sellL += Float64Val(data[p].SellLimitCount)
				buyLSize += Float64Val(data[p].BuyLimitSizeUSD)
				sellLSize += Float64Val(data[p].SellLimitSizeUSD)
				p++
			}
			pointers[i] = p
		}
		if matched {
			bs, ss, bm, sm, bl, sl, bls, sls := buySize, sellSize, buyM, sellM, buyL, sellL, buyLSize, sellLSize
			result = append(result, LimitMarketOrderRow{
				OpenDate: t, BuySizeUSD: &bs, SellSizeUSD: &ss,
				BuyMarketCount: &bm, SellMarketCount: &sm,
				BuyLimitCount: &bl, SellLimitCount: &sl,
				BuyLimitSizeUSD: &bls, SellLimitSizeUSD: &sls,
			})
		}
	}
	return result
}

// SlippageRow is one row for slippage (tradeType "all" aggregation). Nil pointer = missing.
type SlippageRow struct {
	OpenDate  int64
	High      *float64
	Total     *float64
	SellHigh  *float64
	SellTotal *float64
	BuyHigh   *float64
	BuyTotal  *float64
}

func MergeSlippage(redisData, dbData []SlippageRow) []SlippageRow {
	return MergeByOpenDate(redisData, dbData, func(r SlippageRow) int64 { return r.OpenDate })
}

// FillMissingSlippageCandles returns one row per candle in [startTime, endTime); missing candles get nil for numeric fields.
func FillMissingSlippageCandles(merged []SlippageRow, startTime, endTime, interval int64) []SlippageRow {
	var out []SlippageRow
	idx := 0
	for t := startTime; t < endTime; t += interval {
		if idx < len(merged) && merged[idx].OpenDate == t {
			out = append(out, merged[idx])
			idx++
			continue
		}
		out = append(out, SlippageRow{OpenDate: t, High: nil, Total: nil, SellHigh: nil, SellTotal: nil, BuyHigh: nil, BuyTotal: nil})
	}
	return out
}

func AggregateSlippage(datasets [][]SlippageRow, startTime, endTime, interval int64) []SlippageRow {
	pointers := make([]int, len(datasets))
	var result []SlippageRow
	for t := startTime; t < endTime; t += interval {
		var high, total, sellHigh, sellTotal, buyHigh, buyTotal float64
		matched := false
		for i, data := range datasets {
			p := pointers[i]
			for p < len(data) && data[p].OpenDate < t {
				p++
			}
			if p < len(data) && data[p].OpenDate == t {
				matched = true
				high += Float64Val(data[p].High)
				total += Float64Val(data[p].Total)
				sellHigh += Float64Val(data[p].SellHigh)
				sellTotal += Float64Val(data[p].SellTotal)
				buyHigh += Float64Val(data[p].BuyHigh)
				buyTotal += Float64Val(data[p].BuyTotal)
				p++
			}
			pointers[i] = p
		}
		if matched {
			h, tot, sh, st, bh, bt := high, total, sellHigh, sellTotal, buyHigh, buyTotal
			result = append(result, SlippageRow{OpenDate: t, High: &h, Total: &tot, SellHigh: &sh, SellTotal: &st, BuyHigh: &bh, BuyTotal: &bt})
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
