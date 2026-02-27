package redis

import (
	"context"
	"encoding/json"
	"time"

	"bitbucket.org/hyblock/go-api/internal/data"
	"bitbucket.org/hyblock/go-api/pkg/constants"
)

// GetLiquidationData fetches from Redis for liquidation indicators and returns domain rows.
// projectField: "long" or "short" to only parse that field; "" = both.
// buckets: e.g. ["all"] or ["0To100","100To1k"]; data is nested per bucket (Python outer_keys).
func (c *Client) GetLiquidationData(ctx context.Context, exchange, symbol, timeframe string, startTime, endTime int64, buckets []string) ([]data.LiquidationRow, error) {
	key := GetRedisKey(constants.IndicatorLiquidation, exchange, symbol, timeframe)
	min := startTime * 1000
	max := endTime*1000 - 1 // endTime exclusive
	raw, err := c.ZRangeByScore(ctx, key, min, max)
	if err != nil {
		return nil, err
	}
	return formatLiquidationData(raw, buckets)
}

func formatLiquidationData(raw []string, buckets []string) ([]data.LiquidationRow, error) {
	out := make([]data.LiquidationRow, 0, len(raw))

	if len(buckets) == 0 {
		buckets = []string{"all"}
	}
	for _, s := range raw {
		var m map[string]interface{}
		if err := json.Unmarshal([]byte(s), &m); err != nil {
			continue
		}
		var row data.LiquidationRow
		var longSum, shortSum float64
		if id, ok := m["_id"]; ok {
			switch v := id.(type) {
			case string:
				t, _ := time.Parse(time.RFC3339, v)
				row.OpenDate = t.Unix()
			case float64:
				row.OpenDate = int64(v) / 1000
			}
		}
		for _, key := range buckets {
			val, ok := m[key]
			if !ok {
				continue
			}
			switch v := val.(type) {
			case map[string]interface{}:
				if b, ok := v["longLiquidation"]; ok {
					longSum += ToFloat64(b)
				}
				if b, ok := v["shortLiquidation"]; ok {
					shortSum += ToFloat64(b)
				}
			case []interface{}:
				if len(v) >= 2 {
					longSum += ToFloat64(v[0])
					shortSum += ToFloat64(v[1])
				} else if len(v) >= 1 {
					longSum += ToFloat64(v[0])
				}
			}
		}
		row.LongLiquidation = &longSum
		row.ShortLiquidation = &shortSum
		out = append(out, row)
	}
	return out, nil
}
