package redis

import (
	"context"
	"encoding/json"

	"bitbucket.org/hyblock/go-api/pkg/constants"
)

// BidAskDataRow is one row from Redis for orderbook (bid, ask, bestBidPrice, bestAskPrice, max, count, totalSpread).
type BidAskDataRow struct {
	OpenDate      int64
	Bid           float64
	Ask           float64
	BestBidPrice  float64
	BestAskPrice  float64
	Max           float64
	Count         float64
	TotalSpread   float64
}

// GetOrderbookData fetches from Redis for orderbook (BID_ASK).
func (c *Client) GetOrderbookData(ctx context.Context, exchange, symbol, timeframe string, startTime, endTime int64) ([]BidAskDataRow, error) {
	raw, err := fetchOrderflow(ctx, c, constants.IndicatorBidAsk, exchange, symbol, timeframe, startTime, endTime)
	if err != nil {
		return nil, err
	}
	return parseBidAskRows(raw), nil
}

// GetGlobalOrderbookData fetches from Redis for global_orderbook (GLB_BIDASK).
func (c *Client) GetGlobalOrderbookData(ctx context.Context, exchange, symbol, timeframe string, startTime, endTime int64) ([]BidAskDataRow, error) {
	raw, err := fetchOrderflow(ctx, c, constants.IndicatorGlobalBidAsk, exchange, symbol, timeframe, startTime, endTime)
	if err != nil {
		return nil, err
	}
	return parseBidAskRows(raw), nil
}

func parseBidAskRows(raw []string) []BidAskDataRow {
	out := make([]BidAskDataRow, 0, len(raw))
	for _, s := range raw {
		var m map[string]interface{}
		if json.Unmarshal([]byte(s), &m) != nil {
			continue
		}
		row := BidAskDataRow{OpenDate: parseOpenDate(m)}
		row.Bid = ToFloat64(m["bid"])
		row.Ask = ToFloat64(m["ask"])
		row.BestBidPrice = ToFloat64(m["bestBidPrice"])
		row.BestAskPrice = ToFloat64(m["bestAskPrice"])
		row.Max = ToFloat64(m["max"])
		row.Count = ToFloat64(m["count"])
		row.TotalSpread = ToFloat64(m["totalSpread"])
		out = append(out, row)
	}
	return out
}
