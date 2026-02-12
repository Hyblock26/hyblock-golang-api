package data

// BidAskRow is one row for orderbook (bid, ask and optional best/spread fields).
type BidAskRow struct {
	OpenDate      int64
	Bid           float64
	Ask           float64
	BestBidPrice  float64
	BestAskPrice  float64
	Max           float64
	Count         float64
	TotalSpread   float64
}

// FindFirstMissingDateBidAsk returns first timestamp in [startTime, endTime] not covered by rows.
func FindFirstMissingDateBidAsk(rows []BidAskRow, startTime, endTime, interval int64) *int64 {
	return FindFirstMissingDateBy(rows, startTime, endTime, interval, func(r BidAskRow) int64 { return r.OpenDate })
}

// MergeBidAsk merges redis and db rows by OpenDate (DB wins on tie).
func MergeBidAsk(redisData, dbData []BidAskRow) []BidAskRow {
	return MergeByOpenDate(redisData, dbData, func(r BidAskRow) int64 { return r.OpenDate })
}

// AggregateBidAsk sums bid/ask (and best/spread) across exchanges per timestamp.
func AggregateBidAsk(datasets [][]BidAskRow, startTime, endTime, interval int64) []BidAskRow {
	pointers := make([]int, len(datasets))
	var result []BidAskRow
	for t := startTime; t <= endTime; t += interval {
		var bid, ask, bestBid, bestAsk, max, count, totalSpread float64
		matched := false
		for i, data := range datasets {
			p := pointers[i]
			for p < len(data) && data[p].OpenDate < t {
				p++
			}
			if p < len(data) && data[p].OpenDate == t {
				matched = true
				bid += data[p].Bid
				ask += data[p].Ask
				bestBid += data[p].BestBidPrice
				bestAsk += data[p].BestAskPrice
				if data[p].Max > max {
					max = data[p].Max
				}
				count += data[p].Count
				totalSpread += data[p].TotalSpread
				p++
			}
			pointers[i] = p
		}
		if matched {
			result = append(result, BidAskRow{
				OpenDate: t, Bid: bid, Ask: ask,
				BestBidPrice: bestBid, BestAskPrice: bestAsk,
				Max: max, Count: count, TotalSpread: totalSpread,
			})
		}
	}
	return result
}
