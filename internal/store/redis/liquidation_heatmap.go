package redis

import (
	"context"
	"encoding/json"
	"time"

	"bitbucket.org/hyblock/go-api/internal/data"
	"bitbucket.org/hyblock/go-api/pkg/constants"
)

// GetLiquidationHeatmapData fetches from Redis for klines (liquidation heatmap indicator). Returns domain rows like GetCVDData.
func (c *Client) GetLiquidationHeatmapData(ctx context.Context, exchange, symbol, timeframe string, startTime, endTime int64) ([]data.LiquidationHeatmapRow, error) {
	key := GetRedisKey(constants.IndicatorTypeLiquidationHeatmap, exchange, symbol, timeframe)
	min := startTime * 1000
	max := endTime*1000 - 1 // endTime exclusive
	raw, err := c.ZRangeByScore(ctx, key, min, max)
	if err != nil {
		return nil, err
	}
	return formatLiquidationHeatmapData(raw)
}

func formatLiquidationHeatmapData(raw []string) ([]data.LiquidationHeatmapRow, error) {
	out := make([]data.LiquidationHeatmapRow, 0, len(raw))
	for _, s := range raw {
		var m map[string]interface{}
		if err := json.Unmarshal([]byte(s), &m); err != nil {
			continue
		}
		var row data.LiquidationHeatmapRow
		if id, ok := m["_id"]; ok {
			switch v := id.(type) {
			case string:
				t, _ := time.Parse(time.RFC3339, v)
				row.OpenDate = t.Unix()
			case float64:
				row.OpenDate = int64(v) / 1000
			}
		}
		if d, ok := m["d"].([]interface{}); ok && len(d) >= 4 {
			o, h, l, c, bv, sv := ToFloat64(d[0]), ToFloat64(d[1]), ToFloat64(d[2]), ToFloat64(d[3]), ToFloat64(d[5]), ToFloat64(d[6])
			row.Open, row.High, row.Low, row.Close, row.BuyVolume, row.SellVolume = &o, &h, &l, &c, &bv, &sv
		}
		out = append(out, row)
	}
	return out, nil
}
