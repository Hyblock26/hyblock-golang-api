package redis

import (
	"context"
	"encoding/json"
	"time"

	"bitbucket.org/hyblock/go-api/internal/data"
	"bitbucket.org/hyblock/go-api/pkg/constants"
)

// GetCVDData fetches from Redis for CVD indicators and returns domain rows.
// projectField: "buy" or "sell" to only parse that field; "" = both.
// buckets: e.g. ["all"] or ["0To100","100To1k"]; data is nested per bucket (Python outer_keys).
func (c *Client) GetCVDData(ctx context.Context, exchange, symbol, timeframe string, startTime, endTime int64, projectField constants.CVDField, buckets []string) ([]data.CVDRow, error) {
	key := GetRedisKey(constants.IndicatorCVD, exchange, symbol, timeframe)
	min := startTime * 1000
	max := endTime*1000 - 1 // endTime exclusive
	raw, err := c.ZRangeByScore(ctx, key, min, max)
	if err != nil {
		return nil, err
	}
	return formatCVDData(raw, projectField, buckets)
}

func formatCVDData(raw []string, projectField constants.CVDField, buckets []string) ([]data.CVDRow, error) {
	out := make([]data.CVDRow, 0, len(raw))
	needBuy := projectField != constants.CVDFieldSell
	needSell := projectField != constants.CVDFieldBuy
	if len(buckets) == 0 {
		buckets = []string{"all"}
	}
	for _, s := range raw {
		var m map[string]interface{}
		if err := json.Unmarshal([]byte(s), &m); err != nil {
			continue
		}
		var row data.CVDRow
		var buySum, sellSum float64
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
				if needBuy {
					if b, ok := v["buyVolume"]; ok {
						buySum += ToFloat64(b)
					}
				}
				if needSell {
					if b, ok := v["sellVolume"]; ok {
						sellSum += ToFloat64(b)
					}
				}
			case []interface{}:
				if len(v) >= 2 {
					if needBuy {
						buySum += ToFloat64(v[0])
					}
					if needSell {
						sellSum += ToFloat64(v[1])
					}
				} else if len(v) >= 1 && needBuy {
					buySum += ToFloat64(v[0])
				}
			}
		}
		row.BuyVolume = &buySum
		row.SellVolume = &sellSum
		out = append(out, row)
	}
	return out, nil
}
