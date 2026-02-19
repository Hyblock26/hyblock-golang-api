package redis

import (
	"context"
	"encoding/json"
	"time"

	"bitbucket.org/hyblock/go-api/internal/data"
	"bitbucket.org/hyblock/go-api/pkg/constants"
)

// endTime is exclusive; use max = endTime*1000-1 so ZRangeByScore returns ts < endTime.
func fetchOrderflow(ctx context.Context, c *Client, indicator, exchange, symbol, timeframe string, startTime, endTime int64) ([]string, error) {
	key := GetRedisKey(indicator, exchange, symbol, timeframe)
	min, max := startTime*1000, endTime*1000-1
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
		t, b, s, d := ToFloat64(m["totalBotTrade"]), ToFloat64(m["buy"]), ToFloat64(m["sell"]), ToFloat64(m["delta"])
		row.TotalBotTrade, row.Buy, row.Sell, row.Delta = &t, &b, &s, &d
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
		toc, pr, oi, vol := ToFloat64(m["transferOfContracts"]), ToFloat64(m["participationRatio"]), ToFloat64(m["oiDelta"]), ToFloat64(m["volume"])
		row.TransferOfContracts, row.ParticipationRatio, row.OIDelta, row.Volume = &toc, &pr, &oi, &vol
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
		var buySize, sellSize, buyM, sellM, buyL, sellL, buyLSize, sellLSize float64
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
				buySize += ToFloat64(d[0])
				sellSize += ToFloat64(d[1])
				buyM += ToFloat64(d[2])
				sellM += ToFloat64(d[3])
				buyL += ToFloat64(d[4])
				sellL += ToFloat64(d[5])
				buyLSize += ToFloat64(d[6])
				sellLSize += ToFloat64(d[7])
			}
		}
		row := data.LimitMarketOrderRow{OpenDate: parseOpenDate(m),
			BuySizeUSD: &buySize, SellSizeUSD: &sellSize,
			BuyMarketCount: &buyM, SellMarketCount: &sellM,
			BuyLimitCount: &buyL, SellLimitCount: &sellL,
			BuyLimitSizeUSD: &buyLSize, SellLimitSizeUSD: &sellLSize,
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
		h, tot, sh, st, bh, bt := ToFloat64(m["high"]), ToFloat64(m["total"]), ToFloat64(m["sellhigh"]), ToFloat64(m["selltotal"]), ToFloat64(m["buyhigh"]), ToFloat64(m["buytotal"])
		row.High, row.Total, row.SellHigh, row.SellTotal, row.BuyHigh, row.BuyTotal = &h, &tot, &sh, &st, &bh, &bt
		out = append(out, row)
	}
	return out, nil
}
