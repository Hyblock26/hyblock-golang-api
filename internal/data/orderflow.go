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
		var hasAnyTotal, hasAnyBuy, hasAnySell, hasAnyDelta bool
		matched := false
		for i, data := range datasets {
			p := pointers[i]
			for p < len(data) && data[p].OpenDate < t {
				p++
			}
			if p < len(data) && data[p].OpenDate == t {
				matched = true
				if data[p].TotalBotTrade != nil {
					total += *data[p].TotalBotTrade
					hasAnyTotal = true
				}
				if data[p].Buy != nil {
					buy += *data[p].Buy
					hasAnyBuy = true
				}
				if data[p].Sell != nil {
					sell += *data[p].Sell
					hasAnySell = true
				}
				if data[p].Delta != nil {
					delta += *data[p].Delta
					hasAnyDelta = true
				}
				p++
			}
			pointers[i] = p
		}
		if matched {
			var totalPtr, buyPtr, sellPtr, deltaPtr *float64
			if hasAnyTotal {
				total2 := total
				totalPtr = &total2
			}
			if hasAnyBuy {
				buy2 := buy
				buyPtr = &buy2
			}
			if hasAnySell {
				sell2 := sell
				sellPtr = &sell2
			}
			if hasAnyDelta {
				delta2 := delta
				deltaPtr = &delta2
			}
			result = append(result, BotTrackerRow{OpenDate: t, TotalBotTrade: totalPtr, Buy: buyPtr, Sell: sellPtr, Delta: deltaPtr})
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
		var hasAnyTOC, hasAnyOIDelta, hasAnyVolume bool
		matched := false
		for i, data := range datasets {
			p := pointers[i]
			for p < len(data) && data[p].OpenDate < t {
				p++
			}
			if p < len(data) && data[p].OpenDate == t {
				matched = true
				if data[p].TransferOfContracts != nil {
					toc += *data[p].TransferOfContracts
					hasAnyTOC = true
				}
				if data[p].OIDelta != nil {
					oiDelta += *data[p].OIDelta
					hasAnyOIDelta = true
				}
				if data[p].Volume != nil {
					vol += *data[p].Volume
					hasAnyVolume = true
				}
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
			var tocPtr, ratioPtr, oiPtr, volPtr *float64
			if hasAnyTOC {
				toc2 := toc
				tocPtr = &toc2
			}
			if hasAnyVolume {
				ratio2 := ratio
				ratioPtr = &ratio2
			}
			if hasAnyOIDelta {
				oi2 := oiDelta
				oiPtr = &oi2
			}
			if hasAnyVolume {
				vol2 := vol
				volPtr = &vol2
			}
			result = append(result, TOCRow{OpenDate: t, TransferOfContracts: tocPtr, ParticipationRatio: ratioPtr, OIDelta: oiPtr, Volume: volPtr})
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
		var hasAnyBS, hasAnySS, hasAnyBM, hasAnySM, hasAnyBL, hasAnySL, hasAnyBLS, hasAnySLS bool
		matched := false
		for i, data := range datasets {
			p := pointers[i]
			for p < len(data) && data[p].OpenDate < t {
				p++
			}
			if p < len(data) && data[p].OpenDate == t {
				matched = true
				if data[p].BuySizeUSD != nil {
					buySize += *data[p].BuySizeUSD
					hasAnyBS = true
				}
				if data[p].SellSizeUSD != nil {
					sellSize += *data[p].SellSizeUSD
					hasAnySS = true
				}
				if data[p].BuyMarketCount != nil {
					buyM += *data[p].BuyMarketCount
					hasAnyBM = true
				}
				if data[p].SellMarketCount != nil {
					sellM += *data[p].SellMarketCount
					hasAnySM = true
				}
				if data[p].BuyLimitCount != nil {
					buyL += *data[p].BuyLimitCount
					hasAnyBL = true
				}
				if data[p].SellLimitCount != nil {
					sellL += *data[p].SellLimitCount
					hasAnySL = true
				}
				if data[p].BuyLimitSizeUSD != nil {
					buyLSize += *data[p].BuyLimitSizeUSD
					hasAnyBLS = true
				}
				if data[p].SellLimitSizeUSD != nil {
					sellLSize += *data[p].SellLimitSizeUSD
					hasAnySLS = true
				}
				p++
			}
			pointers[i] = p
		}
		if matched {
			var bsPtr, ssPtr, bmPtr, smPtr, blPtr, slPtr, blsPtr, slsPtr *float64
			if hasAnyBS {
				bs := buySize
				bsPtr = &bs
			}
			if hasAnySS {
				ss := sellSize
				ssPtr = &ss
			}
			if hasAnyBM {
				bm := buyM
				bmPtr = &bm
			}
			if hasAnySM {
				sm := sellM
				smPtr = &sm
			}
			if hasAnyBL {
				bl := buyL
				blPtr = &bl
			}
			if hasAnySL {
				sl := sellL
				slPtr = &sl
			}
			if hasAnyBLS {
				bls := buyLSize
				blsPtr = &bls
			}
			if hasAnySLS {
				sls := sellLSize
				slsPtr = &sls
			}
			result = append(result, LimitMarketOrderRow{
				OpenDate: t, BuySizeUSD: bsPtr, SellSizeUSD: ssPtr,
				BuyMarketCount: bmPtr, SellMarketCount: smPtr,
				BuyLimitCount: blPtr, SellLimitCount: slPtr,
				BuyLimitSizeUSD: blsPtr, SellLimitSizeUSD: slsPtr,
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
		var hasAnyHigh, hasAnyTotal, hasAnySellHigh, hasAnySellTotal, hasAnyBuyHigh, hasAnyBuyTotal bool
		matched := false
		for i, data := range datasets {
			p := pointers[i]
			for p < len(data) && data[p].OpenDate < t {
				p++
			}
			if p < len(data) && data[p].OpenDate == t {
				matched = true
				if data[p].High != nil {
					high += *data[p].High
					hasAnyHigh = true
				}
				if data[p].Total != nil {
					total += *data[p].Total
					hasAnyTotal = true
				}
				if data[p].SellHigh != nil {
					sellHigh += *data[p].SellHigh
					hasAnySellHigh = true
				}
				if data[p].SellTotal != nil {
					sellTotal += *data[p].SellTotal
					hasAnySellTotal = true
				}
				if data[p].BuyHigh != nil {
					buyHigh += *data[p].BuyHigh
					hasAnyBuyHigh = true
				}
				if data[p].BuyTotal != nil {
					buyTotal += *data[p].BuyTotal
					hasAnyBuyTotal = true
				}
				p++
			}
			pointers[i] = p
		}
		if matched {
			var hPtr, totPtr, shPtr, stPtr, bhPtr, btPtr *float64
			if hasAnyHigh {
				h := high
				hPtr = &h
			}
			if hasAnyTotal {
				tot := total
				totPtr = &tot
			}
			if hasAnySellHigh {
				sh := sellHigh
				shPtr = &sh
			}
			if hasAnySellTotal {
				st := sellTotal
				stPtr = &st
			}
			if hasAnyBuyHigh {
				bh := buyHigh
				bhPtr = &bh
			}
			if hasAnyBuyTotal {
				bt := buyTotal
				btPtr = &bt
			}
			result = append(result, SlippageRow{OpenDate: t, High: hPtr, Total: totPtr, SellHigh: shPtr, SellTotal: stPtr, BuyHigh: bhPtr, BuyTotal: btPtr})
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
