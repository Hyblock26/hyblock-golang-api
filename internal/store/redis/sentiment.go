package redis

import (
	"context"
	"encoding/json"

	"bitbucket.org/hyblock/go-api/pkg/constants"
)

type MarginLendingRatioRowData struct {
	OpenDate           int64
	MarginLendingRatio float64
}

// GetMarginLendingRatioData fetches from Redis for klines (MarginLendingRatio indicator). Returns domain rows like GetMarginLendingRatioData.
func (c *Client) GetMarginLendingRatioData(ctx context.Context, exchange, symbol, timeframe string, startTime, endTime int64) ([]MarginLendingRatioRowData, error) {
	raw, err := fetchOrderflow(ctx, c, constants.IndicatorMarginLendingRatio, exchange, symbol, timeframe, startTime, endTime)
	if err != nil {
		return nil, err
	}
	out := make([]MarginLendingRatioRowData, 0, len(raw))
	for _, s := range raw {
		var m map[string]interface{}
		if json.Unmarshal([]byte(s), &m) != nil {
			continue
		}
		row := MarginLendingRatioRowData{OpenDate: parseOpenDate(m)}
		row.MarginLendingRatio = ToFloat64(m["marginLendingRatio"])
		out = append(out, row)
	}
	return out, nil
}

type FearAndGreedDataRowData struct {
	OpenDate     int64
	FearAndGreed float64
}

// GetFearAndGreedData fetches from Redis for klines (FearAndGreed indicator). Returns domain rows like GetFearAndGreedData.
func (c *Client) GetFearAndGreedData(ctx context.Context, exchange, symbol, timeframe string, startTime, endTime int64) ([]FearAndGreedDataRowData, error) {
	raw, err := fetchOrderflow(ctx, c, constants.IndicatorFearAndGreed, exchange, symbol, timeframe, startTime, endTime)
	if err != nil {
		return nil, err
	}
	out := make([]FearAndGreedDataRowData, 0, len(raw))
	for _, s := range raw {
		var m map[string]interface{}
		if json.Unmarshal([]byte(s), &m) != nil {
			continue
		}
		row := FearAndGreedDataRowData{OpenDate: parseOpenDate(m)}
		row.FearAndGreed = ToFloat64(m["fearAndGreed"])
		out = append(out, row)
	}
	return out, nil
}

type UserBotRatioDataRowData struct {
	OpenDate int64
	Users    float64
	Bots     float64
	UbRatio  float64
}

// GetUserBotRatioData fetches from Redis for klines (UserBotRatio indicator). Returns domain rows like GetUserBotRatioData.
func (c *Client) GetUserBotRatioData(ctx context.Context, exchange, symbol, timeframe string, startTime, endTime int64) ([]UserBotRatioDataRowData, error) {
	raw, err := fetchOrderflow(ctx, c, constants.IndicatorUserBotRatio, exchange, symbol, timeframe, startTime, endTime)
	if err != nil {
		return nil, err
	}
	out := make([]UserBotRatioDataRowData, 0, len(raw))
	for _, s := range raw {
		var m map[string]interface{}
		if json.Unmarshal([]byte(s), &m) != nil {
			continue
		}
		row := UserBotRatioDataRowData{OpenDate: parseOpenDate(m)}
		row.Users = ToFloat64(m["Users"])
		row.Bots = ToFloat64(m["Bots"])
		row.UbRatio = ToFloat64(m["UbRatio"])
		out = append(out, row)
	}
	return out, nil
}

type StableCoinPremiumRowData struct {
	OpenDate    int64
	UsdtPremium float64
	UsdcPremium float64
}

// GetStableCoinPremiumData fetches from Redis for klines (StableCoinPremium indicator). Returns domain rows like GetStableCoinPremiumData.
func (c *Client) GetStableCoinPremiumData(ctx context.Context, exchange, symbol, timeframe string, startTime, endTime int64) ([]StableCoinPremiumRowData, error) {
	raw, err := fetchOrderflow(ctx, c, constants.IndicatorStableCoinPremium, exchange, symbol, timeframe, startTime, endTime)
	if err != nil {
		return nil, err
	}
	out := make([]StableCoinPremiumRowData, 0, len(raw))
	for _, s := range raw {
		var m map[string]interface{}
		if json.Unmarshal([]byte(s), &m) != nil {
			continue
		}
		row := StableCoinPremiumRowData{OpenDate: parseOpenDate(m)}
		row.UsdtPremium = ToFloat64(m["UsdtPremium"])
		row.UsdcPremium = ToFloat64(m["UsdcPremium"])
		out = append(out, row)
	}
	return out, nil
}

type LeaderboardRowData struct {
	OpenDate int64
	Total    float64
}

// GetLeaderboardData fetches from Redis for klines (Leaderboard indicator). Returns domain rows like GetLeaderboardData.
func (c *Client) GetLeaderboardData(ctx context.Context, exchange, symbol, timeframe string, startTime, endTime int64) ([]LeaderboardRowData, error) {
	raw, err := fetchOrderflow(ctx, c, constants.IndicatorLeaderboard, exchange, symbol, timeframe, startTime, endTime)
	if err != nil {
		return nil, err
	}
	out := make([]LeaderboardRowData, 0, len(raw))
	for _, s := range raw {
		var m map[string]interface{}
		if json.Unmarshal([]byte(s), &m) != nil {
			continue
		}
		row := LeaderboardRowData{OpenDate: parseOpenDate(m)}
		row.Total = ToFloat64(m["Total"])
		out = append(out, row)
	}
	return out, nil
}

type WbtcRowData struct {
	OpenDate int64
	Mint     float64
	Burn     float64
}

// GetWbtcData fetches from Redis for klines (Wbtc indicator). Returns domain rows like GetWbtcData.
func (c *Client) GetWbtcData(ctx context.Context, exchange, symbol, timeframe string, startTime, endTime int64) ([]WbtcRowData, error) {
	raw, err := fetchOrderflow(ctx, c, constants.IndicatorWbtc, exchange, symbol, timeframe, startTime, endTime)
	if err != nil {
		return nil, err
	}
	out := make([]WbtcRowData, 0, len(raw))
	for _, s := range raw {
		var m map[string]interface{}
		if json.Unmarshal([]byte(s), &m) != nil {
			continue
		}
		row := WbtcRowData{OpenDate: parseOpenDate(m)}
		row.Mint = ToFloat64(m["Mint"])
		row.Burn = ToFloat64(m["Burn"])
		out = append(out, row)
	}
	return out, nil
}
