package data

import (
	"bitbucket.org/hyblock/go-api/pkg/response"
)

// anchorAccumulator is a small helper to accumulate values within an anchor period.
type anchorAccumulator[T any] struct {
	openDate func(T) int
	longVal  func(T) float64
	shortVal func(T) float64
	deltaVal func(T) float64

	setLong  func(*T, float64)
	setShort func(*T, float64)
	setDelta func(*T, float64)
}

func accumulateAnchorRows[T any](rows []T, periodSeconds int64, acc anchorAccumulator[T]) []T {
	out := make([]T, 0, len(rows))
	var lastAnchor int64 = -1
	var cumLong, cumShort, cumDelta float64

	for _, r := range rows {
		openDate := int64(acc.openDate(r))
		anchorTime := openDate - (openDate % periodSeconds)

		if lastAnchor < 0 || anchorTime != lastAnchor {
			cumLong = acc.longVal(r)
			cumShort = acc.shortVal(r)
			cumDelta = acc.deltaVal(r)
			lastAnchor = anchorTime
		} else {
			cumLong += acc.longVal(r)
			cumShort += acc.shortVal(r)
			cumDelta += acc.deltaVal(r)
		}

		updated := r
		acc.setLong(&updated, cumLong)
		acc.setShort(&updated, cumShort)
		acc.setDelta(&updated, cumDelta)

		out = append(out, updated)
	}

	return out
}

func AccumulateAnchorLiqLevelCountRows(rows []response.LiqLevelCountRow, periodSeconds int64) []response.LiqLevelCountRow {
	return accumulateAnchorRows(rows, periodSeconds, anchorAccumulator[response.LiqLevelCountRow]{
		openDate: func(r response.LiqLevelCountRow) int { return r.OpenDate },
		longVal:  func(r response.LiqLevelCountRow) float64 { return r.LongLiqLevelCount },
		shortVal: func(r response.LiqLevelCountRow) float64 { return r.ShortLiqLevelCount },
		deltaVal: func(r response.LiqLevelCountRow) float64 { return r.LiqLevelCountDelta },
		setLong:  func(r *response.LiqLevelCountRow, v float64) { r.LongLiqLevelCount = v },
		setShort: func(r *response.LiqLevelCountRow, v float64) { r.ShortLiqLevelCount = v },
		setDelta: func(r *response.LiqLevelCountRow, v float64) { r.LiqLevelCountDelta = v },
	})
}

func AccumulateAnchorLiqLevelSizeRows(rows []response.LiqLevelSizeRow, periodSeconds int64) []response.LiqLevelSizeRow {
	return accumulateAnchorRows(rows, periodSeconds, anchorAccumulator[response.LiqLevelSizeRow]{
		openDate: func(r response.LiqLevelSizeRow) int { return r.OpenDate },
		longVal:  func(r response.LiqLevelSizeRow) float64 { return r.LongLiqLevelSize },
		shortVal: func(r response.LiqLevelSizeRow) float64 { return r.ShortLiqLevelSize },
		deltaVal: func(r response.LiqLevelSizeRow) float64 { return r.LiqLevelSizeDelta },
		setLong:  func(r *response.LiqLevelSizeRow, v float64) { r.LongLiqLevelSize = v },
		setShort: func(r *response.LiqLevelSizeRow, v float64) { r.ShortLiqLevelSize = v },
		setDelta: func(r *response.LiqLevelSizeRow, v float64) { r.LiqLevelSizeDelta = v },
	})
}
