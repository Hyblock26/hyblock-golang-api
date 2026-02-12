package redis

import (
	"context"
	"encoding/json"

	"bitbucket.org/hyblock/go-api/pkg/constants"
)

// FearGreedDataRow is one row from Redis for fear and greed (value).
type FearGreedDataRow struct {
	OpenDate int64
	Value    float64
}

// GetFearGreedData fetches from Redis for fear_greed.
func (c *Client) GetFearGreedData(ctx context.Context, exchange, symbol, timeframe string, startTime, endTime int64) ([]FearGreedDataRow, error) {
	raw, err := fetchOrderflow(ctx, c, constants.IndicatorFearGreed, exchange, symbol, timeframe, startTime, endTime)
	if err != nil {
		return nil, err
	}
	out := make([]FearGreedDataRow, 0, len(raw))
	for _, s := range raw {
		var m map[string]interface{}
		if json.Unmarshal([]byte(s), &m) != nil {
			continue
		}
		row := FearGreedDataRow{OpenDate: parseOpenDate(m)}
		row.Value = ToFloat64(m["value"])
		out = append(out, row)
	}
	return out, nil
}

// UserBotRatioDataRow is one row from Redis for user_bot_ratio.
type UserBotRatioDataRow struct {
	OpenDate int64
	Users    float64
	Bots     float64
	UbRatio  float64
}

// GetUserBotRatioData fetches from Redis for user_bot_ratio.
func (c *Client) GetUserBotRatioData(ctx context.Context, exchange, symbol, timeframe string, startTime, endTime int64) ([]UserBotRatioDataRow, error) {
	raw, err := fetchOrderflow(ctx, c, constants.IndicatorUserBotRatio, exchange, symbol, timeframe, startTime, endTime)
	if err != nil {
		return nil, err
	}
	out := make([]UserBotRatioDataRow, 0, len(raw))
	for _, s := range raw {
		var m map[string]interface{}
		if json.Unmarshal([]byte(s), &m) != nil {
			continue
		}
		row := UserBotRatioDataRow{OpenDate: parseOpenDate(m)}
		row.Users = ToFloat64(m["users"])
		row.Bots = ToFloat64(m["bots"])
		row.UbRatio = ToFloat64(m["ubRatio"])
		out = append(out, row)
	}
	return out, nil
}

// MarginLendingRatioDataRow is one row from Redis for margin_lending_ratio.
type MarginLendingRatioDataRow struct {
	OpenDate          int64
	MarginLendingRatio float64
}

// GetMarginLendingRatioData fetches from Redis for margin_lending_ratio.
func (c *Client) GetMarginLendingRatioData(ctx context.Context, exchange, symbol, timeframe string, startTime, endTime int64) ([]MarginLendingRatioDataRow, error) {
	raw, err := fetchOrderflow(ctx, c, constants.IndicatorMarginLendingRatio, exchange, symbol, timeframe, startTime, endTime)
	if err != nil {
		return nil, err
	}
	out := make([]MarginLendingRatioDataRow, 0, len(raw))
	for _, s := range raw {
		var m map[string]interface{}
		if json.Unmarshal([]byte(s), &m) != nil {
			continue
		}
		row := MarginLendingRatioDataRow{OpenDate: parseOpenDate(m)}
		row.MarginLendingRatio = ToFloat64(m["marginLendingRatio"])
		out = append(out, row)
	}
	return out, nil
}
