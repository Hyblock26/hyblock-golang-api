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
		var hasAnyBid, hasAnyAsk, hasAnyBestBid, hasAnyBestAsk, hasAnyMax, hasAnyCount, hasAnyTotalSpread bool
		matched := false
		for i, data := range datasets {
			p := pointers[i]
			for p < len(data) && data[p].OpenDate < t {
				p++
			}
			if p < len(data) && data[p].OpenDate == t {
				matched = true
				if data[p].Bid != nil {
					bid += *data[p].Bid
					hasAnyBid = true
				}
				if data[p].Ask != nil {
					ask += *data[p].Ask
					hasAnyAsk = true
				}
				if data[p].BestBidPrice != nil {
					bestBid += *data[p].BestBidPrice
					hasAnyBestBid = true
				}
				if data[p].BestAskPrice != nil {
					bestAsk += *data[p].BestAskPrice
					hasAnyBestAsk = true
				}
				if data[p].Max != nil {
					if v := *data[p].Max; v > max {
						max = v
					}
					hasAnyMax = true
				}
				if data[p].Count != nil {
					count += *data[p].Count
					hasAnyCount = true
				}
				if data[p].TotalSpread != nil {
					totalSpread += *data[p].TotalSpread
					hasAnyTotalSpread = true
				}
				p++
			}
			pointers[i] = p
		}
		if matched {
			var bidPtr, askPtr, bbPtr, baPtr, maxPtr, countPtr, tsPtr *float64
			if hasAnyBid {
				b := bid
				bidPtr = &b
			}
			if hasAnyAsk {
				a := ask
				askPtr = &a
			}
			if hasAnyBestBid {
				bb := bestBid
				bbPtr = &bb
			}
			if hasAnyBestAsk {
				ba := bestAsk
				baPtr = &ba
			}
			if hasAnyMax {
				m := max
				maxPtr = &m
			}
			if hasAnyCount {
				c := count
				countPtr = &c
			}
			if hasAnyTotalSpread {
				ts := totalSpread
				tsPtr = &ts
			}
			result = append(result, BidAskRow{
				OpenDate: t, Bid: bidPtr, Ask: askPtr,
				BestBidPrice: bbPtr, BestAskPrice: baPtr,
				Max: maxPtr, Count: countPtr, TotalSpread: tsPtr,
			})
		}
	}
	return result
}
