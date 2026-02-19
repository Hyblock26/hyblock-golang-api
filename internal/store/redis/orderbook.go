package redis

import (
	"context"
	"encoding/json"
	"strings"

	"bitbucket.org/hyblock/go-api/pkg/constants"
)

// BidAskDataRow is one row from Redis for orderbook (bid, ask, bestBidPrice, bestAskPrice, max, count, totalSpread).
type BidAskDataRow struct {
	OpenDate     int64
	Bid          float64
	Ask          float64
	BestBidPrice float64
	BestAskPrice float64
	Max          float64
	Count        float64
	TotalSpread  float64
}

// GetOrderbookData fetches from Redis for orderbook (BID_ASK). depth selects which depth key to read (first used; empty => quoteLevel).
func (c *Client) GetOrderbookData(ctx context.Context, exchange, symbol, timeframe string, startTime, endTime int64, depth []string) ([]BidAskDataRow, error) {
	key := orderbookRedisKey(constants.IndicatorBidAsk, exchange, symbol, timeframe, depth)
	raw, err := fetchOrderbookByKey(ctx, c, key, startTime, endTime)
	if err != nil {
		return nil, err
	}
	return parseBidAskRows(raw), nil
}

// GetGlobalOrderbookData fetches from Redis for global_orderbook (GLB_BIDASK). depth selects which depth key (first used; empty => quoteLevel).
func (c *Client) GetGlobalOrderbookData(ctx context.Context, exchange, symbol, timeframe string, startTime, endTime int64, depth []string) ([]BidAskDataRow, error) {
	key := orderbookRedisKey(constants.IndicatorGlobalBidAsk, exchange, symbol, timeframe, depth)
	raw, err := fetchOrderbookByKey(ctx, c, key, startTime, endTime)
	if err != nil {
		return nil, err
	}
	return parseBidAskRows(raw), nil
}

// orderbookRedisKey builds key with optional depth suffix (aligned with Mongo: first depth or quoteLevel).
func orderbookRedisKey(indicator, exchange, symbol, timeframe string, depth []string) string {
	key := GetRedisKey(indicator, exchange, symbol, timeframe)
	depthKey := "quoteLevel"
	if len(depth) > 0 && depth[0] != "" {
		depthKey = depth[0]
	}
	if depthKey != "quoteLevel" {
		key += ":" + strings.ToUpper(depthKey)
	}
	return key
}

// fetchOrderbookByKey fetches orderbook data from Redis by key (orderbook-specific; does not use orderflow).
func fetchOrderbookByKey(ctx context.Context, c *Client, key string, startTime, endTime int64) ([]string, error) {
	min, max := startTime*1000, endTime*1000-1 // endTime exclusive
	return c.ZRangeByScore(ctx, key, min, max)
}

func parseBidAskRows(raw []string) []BidAskDataRow {
	out := make([]BidAskDataRow, 0, len(raw))
	for _, s := range raw {
		var m map[string]interface{}
		if json.Unmarshal([]byte(s), &m) != nil {
			continue
		}
		row := BidAskDataRow{OpenDate: parseOpenDate(m)}
		// Python stores DB docs in Redis with fields under "quoteLevel" (same shape as DB project stage).
		quote := asMap(m["quoteLevel"])
		row.Bid = ToFloat64(fallback(quote, m, "bid"))
		row.Ask = ToFloat64(fallback(quote, m, "ask"))
		row.BestBidPrice = ToFloat64(fallback(quote, m, "bestBidPrice"))
		row.BestAskPrice = ToFloat64(fallback(quote, m, "bestAskPrice"))
		row.Max = ToFloat64(fallback(quote, m, "max"))
		row.Count = ToFloat64(fallback(quote, m, "count"))
		row.TotalSpread = ToFloat64(fallback(quote, m, "totalSpread"))
		if row.TotalSpread == 0 {
			row.TotalSpread = ToFloat64(fallback(quote, m, "total_spread"))
		}
		out = append(out, row)
	}
	return out
}

func asMap(v interface{}) map[string]interface{} {
	if v == nil {
		return nil
	}
	m, _ := v.(map[string]interface{})
	return m
}

func fallback(quote, top map[string]interface{}, key string) interface{} {
	if quote != nil {
		if v, ok := quote[key]; ok && v != nil {
			return v
		}
	}
	if top != nil {
		return top[key]
	}
	return nil
}
