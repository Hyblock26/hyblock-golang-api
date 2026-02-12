package redis

import (
	"context"
	"encoding/json"

	"bitbucket.org/hyblock/go-api/pkg/constants"
)

// TopTraderDataRow is one row from Redis for top trader (accounts/positions).
type TopTraderDataRow struct {
	OpenDate        int64
	LongAccountPct  float64
	ShortAccountPct float64
	LongShortRatio  float64
}

// GetTopTraderData fetches from Redis for top_traders_ls_acc or top_traders_ls_pos.
func (c *Client) GetTopTraderData(ctx context.Context, indicator, exchange, symbol, timeframe string, startTime, endTime int64) ([]TopTraderDataRow, error) {
	raw, err := fetchOrderflow(ctx, c, indicator, exchange, symbol, timeframe, startTime, endTime)
	if err != nil {
		return nil, err
	}
	out := make([]TopTraderDataRow, 0, len(raw))
	for _, s := range raw {
		var m map[string]interface{}
		if json.Unmarshal([]byte(s), &m) != nil {
			continue
		}
		row := TopTraderDataRow{OpenDate: parseOpenDate(m)}
		row.LongAccountPct = ToFloat64(m["longAccountPct"])
		row.ShortAccountPct = ToFloat64(m["shortAccountPct"])
		row.LongShortRatio = ToFloat64(m["longShortRatio"])
		out = append(out, row)
	}
	return out, nil
}

// GlobalAccountsDataRow is one row from Redis for global_long_short.
type GlobalAccountsDataRow struct {
	OpenDate        int64
	LongAccountPct  float64
	ShortAccountPct float64
	LongShortRatio  float64
}

// GetGlobalAccountsData fetches from Redis for global_long_short.
func (c *Client) GetGlobalAccountsData(ctx context.Context, exchange, symbol, timeframe string, startTime, endTime int64) ([]GlobalAccountsDataRow, error) {
	raw, err := fetchOrderflow(ctx, c, constants.IndicatorGlobalAccounts, exchange, symbol, timeframe, startTime, endTime)
	if err != nil {
		return nil, err
	}
	out := make([]GlobalAccountsDataRow, 0, len(raw))
	for _, s := range raw {
		var m map[string]interface{}
		if json.Unmarshal([]byte(s), &m) != nil {
			continue
		}
		row := GlobalAccountsDataRow{OpenDate: parseOpenDate(m)}
		row.LongAccountPct = ToFloat64(m["longAccountPct"])
		row.ShortAccountPct = ToFloat64(m["shortAccountPct"])
		row.LongShortRatio = ToFloat64(m["longShortRatio"])
		out = append(out, row)
	}
	return out, nil
}

// NetLongShortDataRow is one row from Redis for global_net_long_short.
type NetLongShortDataRow struct {
	OpenDate   int64
	NetLongs   float64
	NetShorts  float64
}

// GetNetLongShortData fetches from Redis for global_net_long_short.
func (c *Client) GetNetLongShortData(ctx context.Context, exchange, symbol, timeframe string, startTime, endTime int64) ([]NetLongShortDataRow, error) {
	raw, err := fetchOrderflow(ctx, c, constants.IndicatorNetLongShort, exchange, symbol, timeframe, startTime, endTime)
	if err != nil {
		return nil, err
	}
	out := make([]NetLongShortDataRow, 0, len(raw))
	for _, s := range raw {
		var m map[string]interface{}
		if json.Unmarshal([]byte(s), &m) != nil {
			continue
		}
		row := NetLongShortDataRow{OpenDate: parseOpenDate(m)}
		row.NetLongs = ToFloat64(m["netLongs"])
		row.NetShorts = ToFloat64(m["netShorts"])
		out = append(out, row)
	}
	return out, nil
}

// TrueRetailDataRow is one row from Redis for true_retail.
type TrueRetailDataRow struct {
	OpenDate        int64
	LongAccountPct  float64
	ShortAccountPct float64
}

// GetTrueRetailData fetches from Redis for true_retail.
func (c *Client) GetTrueRetailData(ctx context.Context, exchange, symbol, timeframe string, startTime, endTime int64) ([]TrueRetailDataRow, error) {
	raw, err := fetchOrderflow(ctx, c, constants.IndicatorTrueRetail, exchange, symbol, timeframe, startTime, endTime)
	if err != nil {
		return nil, err
	}
	out := make([]TrueRetailDataRow, 0, len(raw))
	for _, s := range raw {
		var m map[string]interface{}
		if json.Unmarshal([]byte(s), &m) != nil {
			continue
		}
		row := TrueRetailDataRow{OpenDate: parseOpenDate(m)}
		row.LongAccountPct = ToFloat64(m["longAccountPct"])
		row.ShortAccountPct = ToFloat64(m["shortAccountPct"])
		out = append(out, row)
	}
	return out, nil
}

// WhaleRetailDataRow is one row from Redis for retail_vs_whale.
type WhaleRetailDataRow struct {
	OpenDate int64
	RWValue  float64
}

// GetWhaleRetailData fetches from Redis for retail_vs_whale.
func (c *Client) GetWhaleRetailData(ctx context.Context, exchange, symbol, timeframe string, startTime, endTime int64) ([]WhaleRetailDataRow, error) {
	raw, err := fetchOrderflow(ctx, c, constants.IndicatorWhaleRetail, exchange, symbol, timeframe, startTime, endTime)
	if err != nil {
		return nil, err
	}
	out := make([]WhaleRetailDataRow, 0, len(raw))
	for _, s := range raw {
		var m map[string]interface{}
		if json.Unmarshal([]byte(s), &m) != nil {
			continue
		}
		row := WhaleRetailDataRow{OpenDate: parseOpenDate(m)}
		row.RWValue = ToFloat64(m["rwValue"])
		out = append(out, row)
	}
	return out, nil
}
