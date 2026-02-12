package mongo

import (
	"context"
	"time"

	"bitbucket.org/hyblock/go-api/pkg/constants"
	"go.mongodb.org/mongo-driver/bson"
)

// BidAskDBRow is one document from orderbook/global_orderbook (quoteLevel: bid, ask, bestBidPrice, bestAskPrice, max, count, totalSpread).
type BidAskDBRow struct {
	ID            time.Time `bson:"_id"`
	Bid           float64            `bson:"bid,omitempty"`
	Ask           float64            `bson:"ask,omitempty"`
	BestBidPrice  float64            `bson:"bestBidPrice,omitempty"`
	BestAskPrice  float64            `bson:"bestAskPrice,omitempty"`
	Max           float64            `bson:"max,omitempty"`
	Count         float64            `bson:"count,omitempty"`
	TotalSpread   float64            `bson:"totalSpread,omitempty"`
}

// GetOrderbookData runs aggregation for orderbook (quoteLevel: bid, ask, bestBidPrice, bestAskPrice, max, count, totalSpread).
func (c *Client) GetOrderbookData(ctx context.Context, exchange, symbol, timeframe string, dbStartDate, startTime, endTime int64) ([]BidAskDBRow, error) {
	groupStage := bson.M{
		"bid":          bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$quoteLevel", 0}}},
		"ask":          bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$quoteLevel", 1}}},
		"bestBidPrice": bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$quoteLevel", 2}}},
		"bestAskPrice": bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$quoteLevel", 3}}},
		"max":          bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$quoteLevel", 4}}},
		"count":        bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$quoteLevel", 5}}},
		"totalSpread":  bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$quoteLevel", 6}}},
	}
	var result []BidAskDBRow
	if err := c.orderflowPipeline(ctx, exchange, symbol, timeframe, dbStartDate, startTime, endTime, constants.CollectionOrderbook, groupStage, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetGlobalOrderbookData runs aggregation for global_orderbook (same shape as orderbook).
func (c *Client) GetGlobalOrderbookData(ctx context.Context, exchange, symbol, timeframe string, dbStartDate, startTime, endTime int64) ([]BidAskDBRow, error) {
	groupStage := bson.M{
		"bid":          bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$quoteLevel", 0}}},
		"ask":          bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$quoteLevel", 1}}},
		"bestBidPrice": bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$quoteLevel", 2}}},
		"bestAskPrice": bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$quoteLevel", 3}}},
		"max":          bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$quoteLevel", 4}}},
		"count":        bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$quoteLevel", 5}}},
		"totalSpread":  bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$quoteLevel", 6}}},
	}
	var result []BidAskDBRow
	if err := c.orderflowPipeline(ctx, exchange, symbol, timeframe, dbStartDate, startTime, endTime, constants.CollectionGlobalOrderbook, groupStage, &result); err != nil {
		return nil, err
	}
	return result, nil
}
