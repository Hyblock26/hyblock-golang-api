package data

import "bitbucket.org/hyblock/go-api/pkg/constants"

// CVDRow is one row for CVD/orderflow (buyVolume, sellVolume; shared by all CVD indicators). Nil pointer = missing.
type CVDRow struct {
	OpenDate   int64
	BuyVolume  *float64
	SellVolume *float64
}

// FindFirstMissingDateCVD returns first timestamp not covered by data (same logic as FindFirstMissingDate).
func FindFirstMissingDateCVD(data []CVDRow, startTime, endTime, interval int64) *int64 {
	return FindFirstMissingDateBy(data, startTime, endTime, interval, func(r CVDRow) int64 { return r.OpenDate })
}

// MergeCVD merges redis and db CVD rows by OpenDate (DB wins on tie).
func MergeCVD(redisData, dbData []CVDRow) []CVDRow {
	return MergeByOpenDate(redisData, dbData, func(r CVDRow) int64 { return r.OpenDate })
}

// FillMissingCVDCandles returns one row per candle in [startTime, endTime); missing candles get nil for numeric fields.
func FillMissingCVDCandles(merged []CVDRow, startTime, endTime, interval int64) []CVDRow {
	var out []CVDRow
	idx := 0
	for t := startTime; t < endTime; t += interval {
		if idx < len(merged) && merged[idx].OpenDate == t {
			out = append(out, merged[idx])
			idx++
			continue
		}
		out = append(out, CVDRow{OpenDate: t, BuyVolume: nil, SellVolume: nil})
	}
	return out
}

// AggregateCVD sums the requested field(s) across exchanges per timestamp.
// field: "buy" = sum BuyVolume only, "sell" = sum SellVolume only, "" = sum both.
func AggregateCVD(datasets [][]CVDRow, startTime, endTime, interval int64, field constants.CVDField) []CVDRow {
	pointers := make([]int, len(datasets))
	var result []CVDRow
	aggBuy := field != constants.CVDFieldSell
	aggSell := field != constants.CVDFieldBuy
	for t := startTime; t < endTime; t += interval {
		var buySum, sellSum float64
		var hasAnyBuy, hasAnySell bool
		matched := false
		for i, data := range datasets {
			p := pointers[i]
			for p < len(data) && data[p].OpenDate < t {
				p++
			}
			if p < len(data) && data[p].OpenDate == t {
				matched = true
				if aggBuy && data[p].BuyVolume != nil {
					buySum += *data[p].BuyVolume
					hasAnyBuy = true
				}
				if aggSell && data[p].SellVolume != nil {
					sellSum += *data[p].SellVolume
					hasAnySell = true
				}
				p++
			}
			pointers[i] = p
		}
		if matched {
			var buyPtr, sellPtr *float64
			if hasAnyBuy {
				bu := buySum
				buyPtr = &bu
			}
			if hasAnySell {
				su := sellSum
				sellPtr = &su
			}
			result = append(result, CVDRow{OpenDate: t, BuyVolume: buyPtr, SellVolume: sellPtr})
		}
	}
	return result
}

// VolumeDeltaRow is one row for volumeDelta or anchoredCVD (cumulative delta) response.
type VolumeDeltaRow struct {
	OpenDate int64
	Delta    float64
}

// VolumeRatioRow is one row for volumeRatio response.
type VolumeRatioRow struct {
	OpenDate    int64
	VolumeRatio float64
}

// ToVolumeDelta converts CVD rows to per-row volume delta (buy - sell).
func ToVolumeDelta(rows []CVDRow) []VolumeDeltaRow {
	out := make([]VolumeDeltaRow, len(rows))
	for i, r := range rows {
		out[i] = VolumeDeltaRow{OpenDate: r.OpenDate, Delta: Float64Val(r.BuyVolume) - Float64Val(r.SellVolume)}
	}
	return out
}

// ToVolumeRatio converts CVD rows to volume ratio (buy-sell)/(buy+sell), 0 if total is 0.
func ToVolumeRatio(rows []CVDRow) []VolumeRatioRow {
	out := make([]VolumeRatioRow, len(rows))
	for i, r := range rows {
		buy, sell := Float64Val(r.BuyVolume), Float64Val(r.SellVolume)
		total := buy + sell
		if total == 0 {
			out[i] = VolumeRatioRow{OpenDate: r.OpenDate, VolumeRatio: 0}
		} else {
			out[i] = VolumeRatioRow{OpenDate: r.OpenDate, VolumeRatio: (buy - sell) / total}
		}
	}
	return out
}

// AccumulateAnchorCVD computes cumulative delta within each anchor period (resets at period boundary).
// Same logic as Python accumulate_anchor: each row gets the running sum of (buy-sell) for its period.
func AccumulateAnchorCVD(rows []CVDRow, periodSeconds int64) []VolumeDeltaRow {
	if periodSeconds <= 0 {
		return ToVolumeDelta(rows)
	}
	out := make([]VolumeDeltaRow, 0, len(rows))
	var lastAnchor int64 = -1
	var cumulative float64
	for _, r := range rows {
		buy, sell := Float64Val(r.BuyVolume), Float64Val(r.SellVolume)
		anchorTime := r.OpenDate - (r.OpenDate % periodSeconds)
		if lastAnchor < 0 || (r.OpenDate-lastAnchor) >= periodSeconds {
			cumulative = buy - sell
			lastAnchor = anchorTime
		} else {
			cumulative += buy - sell
		}
		out = append(out, VolumeDeltaRow{OpenDate: r.OpenDate, Delta: cumulative})
	}
	return out
}

// SliceFromOpenTime returns rows with OpenDate >= openTime (first index where openDate >= openTime to end).
func SliceFromOpenTime(rows []VolumeDeltaRow, openTime int64) []VolumeDeltaRow {
	for i, r := range rows {
		if r.OpenDate >= openTime {
			return rows[i:]
		}
	}
	return nil
}
