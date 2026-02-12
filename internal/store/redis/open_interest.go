package redis

import (
	"context"
	"encoding/json"

	"bitbucket.org/hyblock/go-api/pkg/constants"
)

// OpenInterestDataRow is one row from Redis for open interest (open, high, low, close).
type OpenInterestDataRow struct {
	OpenDate int64
	Open     float64
	High     float64
	Low      float64
	Close    float64
}

// GetOpenInterestData fetches from Redis for global_open_interest.
func (c *Client) GetOpenInterestData(ctx context.Context, exchange, symbol, timeframe string, startTime, endTime int64) ([]OpenInterestDataRow, error) {
	raw, err := fetchOrderflow(ctx, c, constants.IndicatorOpenInterest, exchange, symbol, timeframe, startTime, endTime)
	if err != nil {
		return nil, err
	}
	out := make([]OpenInterestDataRow, 0, len(raw))
	for _, s := range raw {
		var m map[string]interface{}
		if json.Unmarshal([]byte(s), &m) != nil {
			continue
		}
		row := OpenInterestDataRow{OpenDate: parseOpenDate(m)}
		row.Open = ToFloat64(m["open"])
		row.High = ToFloat64(m["high"])
		row.Low = ToFloat64(m["low"])
		row.Close = ToFloat64(m["close"])
		out = append(out, row)
	}
	return out, nil
}
