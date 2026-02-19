package redis

import (
	"context"
	"encoding/json"
	"time"

	"bitbucket.org/hyblock/go-api/internal/data"
	"bitbucket.org/hyblock/go-api/pkg/constants"
)

// GetFundingRateData fetches from Redis and returns funding rate rows (same shape as data.FundingRow).
func (c *Client) GetFundingRateData(ctx context.Context, exchange, symbol, timeframe string, startTime, endTime int64) ([]data.FundingRow, error) {
	key := GetRedisKey(constants.IndicatorFundingRate, exchange, symbol, timeframe)
	min := startTime * 1000
	max := endTime*1000 - 1 // endTime exclusive
	raw, err := c.ZRangeByScore(ctx, key, min, max)
	if err != nil {
		return nil, err
	}
	return formatFundingRateData(raw)
}

func formatFundingRateData(raw []string) ([]data.FundingRow, error) {
	out := make([]data.FundingRow, 0, len(raw))
	for _, s := range raw {
		var m map[string]interface{}
		if err := json.Unmarshal([]byte(s), &m); err != nil {
			continue
		}
		row := data.FundingRow{}
		if id, ok := m["_id"]; ok {
			switch v := id.(type) {
			case string:
				t, _ := time.Parse(time.RFC3339, v)
				row.OpenDate = t.Unix()
			case float64:
				row.OpenDate = int64(v) / 1000
			}
		}
		if v, ok := m["fundingRate"]; ok {
			f := ToFloat64(v)
			row.FundingRate = &f
		}
		if v, ok := m["indicativeFundingRate"]; ok {
			f := ToFloat64(v)
			row.IndicativeFundingRate = &f
		}
		out = append(out, row)
	}
	return out, nil
}
