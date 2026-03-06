package redis

import (
	"context"
	"encoding/json"
	"fmt"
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

type AvgLvgRowData struct {
	OpenDate      int64
	LongMargin    float64
	ShortMargin   float64
	LongLeverage  float64
	ShortLeverage float64
}

// GetAvgLvgData fetches from Redis for klines (AverageLeverage indicator). Returns domain rows like GetAvgLvgData.
func (c *Client) GetAvgLvgData(
	ctx context.Context,
	exchange, symbol, timeframe string,
	startTime, endTime int64,
	indicatorType string,
) ([]AvgLvgRowData, error) {
	var indicator string

	switch indicatorType {
	case "averageLeverageUsed":
		indicator = constants.IndicatorAvgLvgUsed
	case "averageLeverageDelta":
		indicator = constants.IndicatorAvgLvgDelta
	case "topTraderMarginUsed":
		indicator = constants.IndicatorTypeMarginUsed
	case "topTraderMarginUsedDelta":
		indicator = constants.IndicatorTypeMarginUsedDelta
	default:
		return nil, fmt.Errorf("invalid indicatorType: %s", indicatorType)
	}
	raw, err := fetchOrderflow(
		ctx,
		c,
		indicator,
		exchange,
		symbol,
		timeframe,
		startTime,
		endTime,
	)
	if err != nil {
		return nil, err
	}
	out := make([]AvgLvgRowData, 0, len(raw))
	for _, s := range raw {
		var m map[string]interface{}
		if json.Unmarshal([]byte(s), &m) != nil {
			continue
		}
		row := AvgLvgRowData{
			OpenDate: parseOpenDate(m),
		}
		switch indicatorType {
		case "averageLeverageUsed", "averageLeverageDelta":
			row.LongLeverage = ToFloat64(m["longLeverage"])
			row.ShortLeverage = ToFloat64(m["shortLeverage"])

		case "topTraderMarginUsed", "topTraderMarginUsedDelta":
			row.LongMargin = ToFloat64(m["longMargin"])
			row.ShortMargin = ToFloat64(m["shortMargin"])
		}
		out = append(out, row)
	}
	return out, nil
}

// GetLiqLevelCountSizeData fetches from Redis for liqLevelsCount and liqLevelsSize indicators and returns domain rows.

func (c *Client) GetLiqLevelCountSizeData(
	ctx context.Context,
	exchange, symbol, timeframe string,
	startTime, endTime int64,
) ([]data.LiqLevelCountSizeRow, error) {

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
	return formatLiqLevelCountSizeData(finalRaw)
}

func formatLiqLevelCountSizeData(raw []string) ([]data.LiqLevelCountSizeRow, error) {
	out := make([]data.LiqLevelCountSizeRow, 0, len(raw))
	for _, s := range raw {
		var m map[string]interface{}
		if err := json.Unmarshal([]byte(s), &m); err != nil {
			continue
		}
		var row data.LiqLevelCountSizeRow
		var countSum, sizeSum float64
		if id, ok := m["_id"]; ok {
			switch v := id.(type) {
			case string:
				t, _ := time.Parse(time.RFC3339, v)
				row.OpenDate = t.Unix()
			case float64:
				row.OpenDate = int64(v) / 1000
			}
		}
		row.TotalSize = &sizeSum
		row.TotalCount = &countSum
		out = append(out, row)
	}
	return out, nil
}
