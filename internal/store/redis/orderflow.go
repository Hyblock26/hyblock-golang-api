package redis

import (
	"context"
	"encoding/json"
	"time"

	"bitbucket.org/hyblock/go-api/internal/data"
	"bitbucket.org/hyblock/go-api/pkg/constants"
)

func fetchOrderflow(ctx context.Context, c *Client, indicator, exchange, symbol, timeframe string, startTime, endTime int64) ([]string, error) {
	key := GetRedisKey(indicator, exchange, symbol, timeframe)
	min, max := startTime*1000, endTime*1000
	return c.ZRangeByScore(ctx, key, min, max)
}

func parseOpenDate(m map[string]interface{}) int64 {
	if id, ok := m["_id"]; ok {
		switch v := id.(type) {
		case string:
			t, _ := time.Parse(time.RFC3339, v)
			return t.Unix()
		case float64:
			// Redis may store _id as Unix seconds or milliseconds
			if v >= 1e12 {
				return int64(v) / 1000
			}
			return int64(v)
		}
	}
	return 0
}

// GetBotTrackerData fetches from Redis for global_trade_bot. Returns domain rows like GetCVDData/GetTradeData.
func (c *Client) GetBotTrackerData(ctx context.Context, exchange, symbol, timeframe string, startTime, endTime int64) ([]data.BotTrackerRow, error) {
	raw, err := fetchOrderflow(ctx, c, constants.IndicatorBotTracker, exchange, symbol, timeframe, startTime, endTime)
	if err != nil {
		return nil, err
	}
	out := make([]data.BotTrackerRow, 0, len(raw))
	for _, s := range raw {
		var m map[string]interface{}
		if json.Unmarshal([]byte(s), &m) != nil {
			continue
		}
		row := data.BotTrackerRow{OpenDate: parseOpenDate(m)}
		row.TotalBotTrade = ToFloat64(m["totalBotTrade"])
		row.Buy = ToFloat64(m["buy"])
		row.Sell = ToFloat64(m["sell"])
		row.Delta = ToFloat64(m["delta"])
		out = append(out, row)
	}
	return out, nil
}

// GetTOCData fetches from Redis for global_transfer_of_contracts. Returns domain rows like GetBotTrackerData.
func (c *Client) GetTOCData(ctx context.Context, exchange, symbol, timeframe string, startTime, endTime int64) ([]data.TOCRow, error) {
	raw, err := fetchOrderflow(ctx, c, constants.IndicatorTOC, exchange, symbol, timeframe, startTime, endTime)
	if err != nil {
		return nil, err
	}
	out := make([]data.TOCRow, 0, len(raw))
	for _, s := range raw {
		var m map[string]interface{}
		if json.Unmarshal([]byte(s), &m) != nil {
			continue
		}
		row := data.TOCRow{OpenDate: parseOpenDate(m)}
		row.TransferOfContracts = ToFloat64(m["transferOfContracts"])
		row.ParticipationRatio = ToFloat64(m["participationRatio"])
		row.OIDelta = ToFloat64(m["oiDelta"])
		row.Volume = ToFloat64(m["volume"])
		out = append(out, row)
	}
	return out, nil
}

// GetLimitMarketOrderData fetches from Redis for global_limit_market_orders. Returns domain rows.
// buckets: e.g. ["all"] or ["0To100","100To1k"]; data is nested per bucket (same as CVD formatCVDData).
func (c *Client) GetLimitMarketOrderData(ctx context.Context, exchange, symbol, timeframe string, startTime, endTime int64, buckets []string) ([]data.LimitMarketOrderRow, error) {
	raw, err := fetchOrderflow(ctx, c, constants.IndicatorLimitMarketOrder, exchange, symbol, timeframe, startTime, endTime)
	if err != nil {
		return nil, err
	}
	return formatLimitMarketOrderData(raw, buckets)
}

func formatLimitMarketOrderData(raw []string, buckets []string) ([]data.LimitMarketOrderRow, error) {
	out := make([]data.LimitMarketOrderRow, 0, len(raw))
	if len(buckets) == 0 {
		buckets = []string{"all"}
	}
	for _, s := range raw {
		var m map[string]interface{}
		if json.Unmarshal([]byte(s), &m) != nil {
			continue
		}
		row := data.LimitMarketOrderRow{OpenDate: parseOpenDate(m)}
		for _, key := range buckets {
			val, ok := m[key]
			if !ok {
				continue
			}
			var d []interface{}
			switch v := val.(type) {
			case []interface{}:
				d = v
			case map[string]interface{}:
				if inner, ok := v["d"].([]interface{}); ok {
					d = inner
				}
			}
			if len(d) >= 8 {
				row.BuySizeUSD += ToFloat64(d[0])
				row.SellSizeUSD += ToFloat64(d[1])
				row.BuyMarketCount += ToFloat64(d[2])
				row.SellMarketCount += ToFloat64(d[3])
				row.BuyLimitCount += ToFloat64(d[4])
				row.SellLimitCount += ToFloat64(d[5])
				row.BuyLimitSizeUSD += ToFloat64(d[6])
				row.SellLimitSizeUSD += ToFloat64(d[7])
			}
		}
		out = append(out, row)
	}
	return out, nil
}

// GetSlippageData fetches from Redis for global_slippage. Returns domain rows.
func (c *Client) GetSlippageData(ctx context.Context, exchange, symbol, timeframe string, startTime, endTime int64) ([]data.SlippageRow, error) {
	raw, err := fetchOrderflow(ctx, c, constants.IndicatorSlippage, exchange, symbol, timeframe, startTime, endTime)
	if err != nil {
		return nil, err
	}
	out := make([]data.SlippageRow, 0, len(raw))
	for _, s := range raw {
		var m map[string]interface{}
		if json.Unmarshal([]byte(s), &m) != nil {
			continue
		}
		row := data.SlippageRow{OpenDate: parseOpenDate(m)}
		row.High = ToFloat64(m["high"])
		row.Total = ToFloat64(m["total"])
		row.SellHigh = ToFloat64(m["sellhigh"])
		row.SellTotal = ToFloat64(m["selltotal"])
		row.BuyHigh = ToFloat64(m["buyhigh"])
		row.BuyTotal = ToFloat64(m["buytotal"])
		out = append(out, row)
	}
	return out, nil
}
