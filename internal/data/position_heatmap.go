package data

// PositionHeatmapRow is one row for position heatmap (Size, StartingPrice, EndingPrice). Nil pointer = missing.

type PositionHeatmapRow struct {
	Size          *float64
	StartingPrice *float64
	EndingPrice   *float64
}
