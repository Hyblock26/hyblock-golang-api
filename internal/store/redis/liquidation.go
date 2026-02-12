package redis

import (
	"context"
	"encoding/json"

	"bitbucket.org/hyblock/go-api/pkg/constants"
)

// LiquidationDataRow is one row from Redis for global_liquidations.
type LiquidationDataRow struct {
	OpenDate          int64
	LongLiquidation   float64
	ShortLiquidation  float64
}

// GetLiquidationData fetches from Redis for global_liquidations.
func (c *Client) GetLiquidationData(ctx context.Context, exchange, symbol, timeframe string, startTime, endTime int64) ([]LiquidationDataRow, error) {
	raw, err := fetchOrderflow(ctx, c, constants.IndicatorLiquidation, exchange, symbol, timeframe, startTime, endTime)
	if err != nil {
		return nil, err
	}
	out := make([]LiquidationDataRow, 0, len(raw))
	for _, s := range raw {
		var m map[string]interface{}
		if json.Unmarshal([]byte(s), &m) != nil {
			continue
		}
		row := LiquidationDataRow{OpenDate: parseOpenDate(m)}
		row.LongLiquidation = ToFloat64(m["longLiquidation"])
		row.ShortLiquidation = ToFloat64(m["shortLiquidation"])
		out = append(out, row)
	}
	return out, nil
}
