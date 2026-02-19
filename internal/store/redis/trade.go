package redis

import (
	"context"
	"encoding/json"
	"time"

	"bitbucket.org/hyblock/go-api/internal/data"
	"bitbucket.org/hyblock/go-api/pkg/constants"
)

// GetTradeData fetches from Redis for klines (trade indicator). Returns domain rows like GetCVDData.
func (c *Client) GetTradeData(ctx context.Context, exchange, symbol, timeframe string, startTime, endTime int64) ([]data.TradeRow, error) {
	key := GetRedisKey(constants.IndicatorTrade, exchange, symbol, timeframe)
	min := startTime * 1000
	max := endTime*1000 - 1 // endTime exclusive
	raw, err := c.ZRangeByScore(ctx, key, min, max)
	if err != nil {
		return nil, err
	}
	return formatTradeData(raw)
}

func formatTradeData(raw []string) ([]data.TradeRow, error) {
	out := make([]data.TradeRow, 0, len(raw))
	for _, s := range raw {
		var m map[string]interface{}
		if err := json.Unmarshal([]byte(s), &m); err != nil {
			continue
		}
		var row data.TradeRow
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
			o, h, l, c := ToFloat64(d[0]), ToFloat64(d[1]), ToFloat64(d[2]), ToFloat64(d[3])
			row.Open, row.High, row.Low, row.Close = &o, &h, &l, &c
		}
		out = append(out, row)
	}
	return out, nil
}
