package data

// BidAskRow is one row for orderbook (bid, ask and optional best/spread fields). Nil pointer = missing.
type BidAskRow struct {
	OpenDate     int64
	Bid          *float64
	Ask          *float64
	BestBidPrice *float64
	BestAskPrice *float64
	Max          *float64
	Count        *float64
	TotalSpread  *float64
}

// FindFirstMissingDateBidAsk returns first timestamp in [startTime, endTime] not covered by rows.
func FindFirstMissingDateBidAsk(rows []BidAskRow, startTime, endTime, interval int64) *int64 {
	return FindFirstMissingDateBy(rows, startTime, endTime, interval, func(r BidAskRow) int64 { return r.OpenDate })
}

// MergeBidAsk merges redis and db rows by OpenDate (DB wins on tie).
func MergeBidAsk(redisData, dbData []BidAskRow) []BidAskRow {
	return MergeByOpenDate(redisData, dbData, func(r BidAskRow) int64 { return r.OpenDate })
}

// FillMissingBidAskCandles returns one row per candle in [startTime, endTime); missing candles get nil for numeric fields.
func FillMissingBidAskCandles(merged []BidAskRow, startTime, endTime, interval int64) []BidAskRow {
	var out []BidAskRow
	idx := 0
	for t := startTime; t < endTime; t += interval {
		if idx < len(merged) && merged[idx].OpenDate == t {
			out = append(out, merged[idx])
			idx++
			continue
		}
		out = append(out, BidAskRow{OpenDate: t, Bid: nil, Ask: nil, BestBidPrice: nil, BestAskPrice: nil, Max: nil, Count: nil, TotalSpread: nil})
	}
	return out
}

// AggregateBidAsk sums bid/ask (and best/spread) across exchanges per timestamp.
func AggregateBidAsk(datasets [][]BidAskRow, startTime, endTime, interval int64) []BidAskRow {
	pointers := make([]int, len(datasets))
	var result []BidAskRow
	for t := startTime; t < endTime; t += interval {
		var bid, ask, bestBid, bestAsk, max, count, totalSpread float64
		matched := false
		for i, data := range datasets {
			p := pointers[i]
			for p < len(data) && data[p].OpenDate < t {
				p++
			}
			if p < len(data) && data[p].OpenDate == t {
				matched = true
				bid += Float64Val(data[p].Bid)
				ask += Float64Val(data[p].Ask)
				bestBid += Float64Val(data[p].BestBidPrice)
				bestAsk += Float64Val(data[p].BestAskPrice)
				if v := Float64Val(data[p].Max); v > max {
					max = v
				}
				count += Float64Val(data[p].Count)
				totalSpread += Float64Val(data[p].TotalSpread)
				p++
			}
			pointers[i] = p
		}
		if matched {
			bid2, ask2, bb2, ba2, max2, count2, ts2 := bid, ask, bestBid, bestAsk, max, count, totalSpread
			result = append(result, BidAskRow{
				OpenDate: t, Bid: &bid2, Ask: &ask2,
				BestBidPrice: &bb2, BestAskPrice: &ba2,
				Max: &max2, Count: &count2, TotalSpread: &ts2,
			})
		}
	}
	return result
}
