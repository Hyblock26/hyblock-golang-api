package mongo

import (
	"context"
	"time"

	"bitbucket.org/hyblock/go-api/pkg/constants"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// BidAskDBRow is one document from orderbook/global_orderbook (quoteLevel: bid, ask, bestBidPrice, bestAskPrice, max, count, totalSpread).
type BidAskDBRow struct {
	ID           time.Time `bson:"_id"`
	Bid          float64   `bson:"bid,omitempty"`
	Ask          float64   `bson:"ask,omitempty"`
	BestBidPrice float64   `bson:"bestBidPrice,omitempty"`
	BestAskPrice float64   `bson:"bestAskPrice,omitempty"`
	Max          float64   `bson:"max,omitempty"`
	Count        float64   `bson:"count,omitempty"`
	TotalSpread  float64   `bson:"totalSpread,omitempty"`
}

// runBidAskPipeline runs $match + $facet (data: $group + $sort) and decodes into []BidAskDBRow.
func (c *Client) runBidAskPipeline(ctx context.Context, collection string, match bson.M, groupStage bson.M) ([]BidAskDBRow, error) {
	dataPipeline := mongo.Pipeline{
		{{Key: "$group", Value: groupStage}},
		{{Key: "$sort", Value: bson.M{"_id": 1}}},
	}
	facet := bson.M{"data": dataPipeline}
	coll := c.DB(constants.DBAnalytics).Collection(collection)
	cur, err := coll.Aggregate(ctx, mongo.Pipeline{
		{{Key: "$match", Value: match}},
		{{Key: "$sort", Value: bson.M{"ts": 1}}},
		{{Key: "$facet", Value: facet}},
	}, options.Aggregate())
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	var out []struct {
		Data []BidAskDBRow `bson:"data"`
	}
	if err := cur.All(ctx, &out); err != nil {
		return nil, err
	}
	if len(out) == 0 || len(out[0].Data) == 0 {
		return nil, nil
	}
	return out[0].Data, nil
}

// orderbookPipeline runs the per-coin orderbook aggregation.
// Storage: quoteLevel = 7-element array [bid, ask, bestBidPrice, bestAskPrice, max, count, totalSpread]; depth = [depth1, depth2, depth5, depth10, depth20, fullbook] (each [bid, ask]).
func (c *Client) orderbookPipeline(ctx context.Context, exchange, symbol, timeframe string, dbStartDate, startTime, endTime int64, depthKeys []string) ([]BidAskDBRow, error) {
	interval := constants.IntervalSeconds(timeframe)
	if interval <= 0 {
		interval = 60
	}
	match := bson.M{
		"metaData.exchange": exchange,
		"metaData.symbol":   symbol,
		"ts":                bson.M{"$gte": time.Unix(dbStartDate, 0).UTC(), "$lt": time.Unix(endTime, 0).UTC()},
	}
	bin, ok := constants.BinSize[timeframe]
	if !ok {
		bin = constants.BinSize["1m"]
	}
	depthKey := "quoteLevel"
	if len(depthKeys) > 0 && depthKeys[0] != "" {
		depthKey = depthKeys[0]
	}
	var bidAskArrayRef interface{}
	if depthKey == "quoteLevel" {
		bidAskArrayRef = "$quoteLevel"
	} else {
		idx, ok := constants.DepthKeyToDepthArrayIndex[depthKey]
		if !ok {
			idx = 0
		}
		bidAskArrayRef = bson.M{"$arrayElemAt": []interface{}{"$depth", idx}}
	}
	groupStage := bson.M{
		"_id":          bson.M{"$dateTrunc": bson.M{"date": "$ts", "unit": bin.Unit, "binSize": bin.Size}},
		"bid":          bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{bidAskArrayRef, 0}}},
		"ask":          bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{bidAskArrayRef, 1}}},
		"bestBidPrice": bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$quoteLevel", 2}}},
		"bestAskPrice": bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$quoteLevel", 3}}},
		"max":          bson.M{"$max": bson.M{"$arrayElemAt": []interface{}{"$quoteLevel", 4}}},
		"count":        bson.M{"$sum": bson.M{"$arrayElemAt": []interface{}{"$quoteLevel", 5}}},
		"totalSpread":  bson.M{"$sum": bson.M{"$arrayElemAt": []interface{}{"$quoteLevel", 6}}},
	}
	collection := constants.CollectionOneHour(constants.CollectionOrderbook, timeframe)
	return c.runBidAskPipeline(ctx, collection, match, groupStage)
}

// globalOrderbookPipeline runs the global orderbook aggregation.
// Storage: depth = [default, depth1, depth2_5, depth5, depth10] (5 elements, each [bid, ask]); no quoteLevel field. API "depth2" -> index 2.
func (c *Client) globalOrderbookPipeline(ctx context.Context, exchange, symbol, timeframe string, dbStartDate, startTime, endTime int64, depthKeys []string) ([]BidAskDBRow, error) {
	interval := constants.IntervalSeconds(timeframe)
	if interval <= 0 {
		interval = 60
	}
	match := bson.M{
		"ts": bson.M{"$gte": time.Unix(dbStartDate, 0).UTC(), "$lt": time.Unix(endTime, 0).UTC()},
	}
	bin, ok := constants.BinSize[timeframe]
	if !ok {
		bin = constants.BinSize["1m"]
	}
	depthKey := "quoteLevel"
	if len(depthKeys) > 0 && depthKeys[0] != "" {
		depthKey = depthKeys[0]
	}
	var bidAskArrayRef interface{}
	if depthKey == "quoteLevel" {
		bidAskArrayRef = bson.M{"$arrayElemAt": []interface{}{"$depth", 0}}
	} else {
		idx, ok := constants.GlobalDepthKeyToDepthArrayIndex[depthKey]
		if !ok {
			idx = 0
		}
		bidAskArrayRef = bson.M{"$arrayElemAt": []interface{}{"$depth", idx}}
	}
	groupStage := bson.M{
		"_id":          bson.M{"$dateTrunc": bson.M{"date": "$ts", "unit": bin.Unit, "binSize": bin.Size}},
		"bid":          bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{bidAskArrayRef, 0}}},
		"ask":          bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{bidAskArrayRef, 1}}},
		"bestBidPrice": bson.M{"$last": bson.M{"$literal": 0}},
		"bestAskPrice": bson.M{"$last": bson.M{"$literal": 0}},
		"max":          bson.M{"$max": bson.M{"$literal": 0}},
		"count":        bson.M{"$sum": bson.M{"$literal": 0}},
		"totalSpread":  bson.M{"$sum": bson.M{"$literal": 0}},
	}
	collection := constants.CollectionOneHour(constants.CollectionGlobalOrderbook, timeframe)
	return c.runBidAskPipeline(ctx, collection, match, groupStage)
}

// GetOrderbookData runs aggregation for per-coin orderbook (depth: quoteLevel, depth5, etc.).
func (c *Client) GetOrderbookData(ctx context.Context, exchange, symbol, timeframe string, dbStartDate, startTime, endTime int64, depth []string) ([]BidAskDBRow, error) {
	return c.orderbookPipeline(ctx, exchange, symbol, timeframe, dbStartDate, startTime, endTime, depth)
}

// GetGlobalOrderbookData runs aggregation for global_orderbook (depth: quoteLevel, depth1, depth2, depth5, depth10).
func (c *Client) GetGlobalOrderbookData(ctx context.Context, exchange, symbol, timeframe string, dbStartDate, startTime, endTime int64, depth []string) ([]BidAskDBRow, error) {
	return c.globalOrderbookPipeline(ctx, exchange, symbol, timeframe, dbStartDate, startTime, endTime, depth)
}
