package redis

import (
	"context"
	"encoding/json"
	"time"

	"bitbucket.org/hyblock/go-api/internal/data"
	"bitbucket.org/hyblock/go-api/pkg/constants"
)

// GetLiquidationLevelTVData fetches from Redis for liqLevelsCount and liqLevelsSize indicators and returns domain rows.

func (c *Client) GetLiquidationLevelTVData(
	ctx context.Context,
	exchange, symbol, timeframe string,
	startTime, endTime int64,
) ([]data.LiquidationLevelTVRow, error) {

	indicators := []string{
		constants.IndicatorTypeLiqLevelLong,
		constants.IndicatorTypeLiqLevelShort,
	}
	min := startTime * 1000
	max := endTime*1000 - 1

	var finalRaw []string
	for _, ind := range indicators {
		key := GetRedisKey(ind, exchange, symbol, timeframe)
		raw, err := c.ZRangeByScore(ctx, key, min, max)
		if err != nil {
			return nil, err
		}
		finalRaw = append(finalRaw, raw...)
	}
	return formatLiquidationLevelTVData(finalRaw)
}

func formatLiquidationLevelTVData(raw []string) ([]data.LiquidationLevelTVRow, error) {
	out := make([]data.LiquidationLevelTVRow, 0, len(raw))
	for _, s := range raw {
		var m map[string]interface{}
		if err := json.Unmarshal([]byte(s), &m); err != nil {
			continue
		}
		var row data.LiquidationLevelTVRow
		var price, oidelta, volume, size, duration, threshold, thresholdTwo, thresholdThree float64
		if id, ok := m["_id"]; ok {
			switch v := id.(type) {
			case string:
				t, _ := time.Parse(time.RFC3339, v)
				row.OpenDate = t.Unix()
			case float64:
				row.OpenDate = int64(v) / 1000
			}
		}
		row.Price = &price
		row.OiDelta = &oidelta
		row.Volume = &volume
		row.Size = &size
		row.Duration = &duration
		row.Threshold = &threshold
		row.ThresholdTwo = &thresholdTwo
		row.ThresholdThree = &thresholdThree
		out = append(out, row)
	}
	return out, nil
}
