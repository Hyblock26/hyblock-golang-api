package mongo

import (
	"context"
	"time"

	"bitbucket.org/hyblock/go-api/pkg/constants"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// longsShortPipeline runs $match + $facet (data: $group + $sort, last_item) for 5-min collections (top trader, global accounts, true retail, whale retail).
// Uses constants.CollectionIntervalFiveMin (300) for ts range offset (Python: collection_interval_in_second = 300).
func (c *Client) longsShortPipeline(ctx context.Context, exchange, symbol, timeframe string, dbStartDate, startTime, endTime int64, collection string, groupStage bson.M, result interface{}) error {
	interval := int64(constants.Intervals[timeframe])
	if interval == 0 {
		interval = 60
	}
	match := bson.M{
		"metaData.exchange": exchange,
		"metaData.symbol":   symbol,
		"ts":                TsRangeFromUnix(dbStartDate, startTime, endTime, interval, constants.CollectionIntervalFiveMin),
	}
	bin, ok := constants.BinSize[timeframe]
	if !ok {
		bin = constants.BinSize["1m"]
	}
	groupStage["_id"] = bson.M{
		"$dateTrunc": bson.M{"date": "$ts", "unit": bin.Unit, "binSize": bin.Size},
	}
	dataPipeline := mongo.Pipeline{
		{{Key: "$group", Value: groupStage}},
		{{Key: "$sort", Value: bson.M{"_id": 1}}},
	}
	lastItemPipeline := mongo.Pipeline{
		{{Key: "$sort", Value: bson.M{"ts": -1}}},
		{{Key: "$limit", Value: 1}},
	}
	facet := bson.M{"data": dataPipeline, "last_item": lastItemPipeline}
	coll := c.DB(constants.DBAnalytics).Collection(collection)

	cur, err := coll.Aggregate(ctx, mongo.Pipeline{
		{{Key: "$match", Value: match}},
		{{Key: "$sort", Value: bson.M{"ts": 1}}},
		{{Key: "$facet", Value: facet}},
	}, options.Aggregate())
	if err != nil {
		return err
	}
	defer cur.Close(ctx)
	if err := cur.All(ctx, result); err != nil {
		return err
	}
	return nil
}

// TopTraderDBRow is one document from top_traders_ls_acc or top_traders_ls_pos (longAccountPct, shortAccountPct, longShortRatio from $d 0,1,2).
type TopTraderDBRow struct {
	ID              time.Time `bson:"_id"`
	LongAccountPct  float64   `bson:"longAccountPct,omitempty"`
	ShortAccountPct float64   `bson:"shortAccountPct,omitempty"`
	LongShortRatio  float64   `bson:"longShortRatio,omitempty"`
}

// GetTopTraderData runs aggregation for top_traders_ls_acc or top_traders_ls_pos.
func (c *Client) GetTopTraderData(ctx context.Context, exchange, symbol, timeframe string, dbStartDate, startTime, endTime int64, collection string) ([]TopTraderDBRow, error) {
	groupStage := bson.M{
		"longAccountPct":  bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$d", 0}}},
		"shortAccountPct": bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$d", 1}}},
		"longShortRatio":  bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$d", 2}}},
	}
	var out []struct {
		Data []TopTraderDBRow `bson:"data"`
	}
	if err := c.longsShortPipeline(ctx, exchange, symbol, timeframe, dbStartDate, startTime, endTime, collection, groupStage, &out); err != nil {
		return nil, err
	}
	if len(out) == 0 || len(out[0].Data) == 0 {
		return nil, nil
	}
	return out[0].Data, nil
}

// GlobalAccountsDBRow is one document from global_long_short (same shape as TopTraderDBRow).
type GlobalAccountsDBRow struct {
	ID              time.Time `bson:"_id"`
	LongAccountPct  float64   `bson:"longAccountPct,omitempty"`
	ShortAccountPct float64   `bson:"shortAccountPct,omitempty"`
	LongShortRatio  float64   `bson:"longShortRatio,omitempty"`
}

// GetGlobalAccountsData runs aggregation for global_long_short.
func (c *Client) GetGlobalAccountsData(ctx context.Context, exchange, symbol, timeframe string, dbStartDate, startTime, endTime int64) ([]GlobalAccountsDBRow, error) {
	groupStage := bson.M{
		"longAccountPct":  bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$d", 0}}},
		"shortAccountPct": bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$d", 1}}},
		"longShortRatio":  bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$d", 2}}},
	}
	var out []struct {
		Data []GlobalAccountsDBRow `bson:"data"`
	}
	if err := c.longsShortPipeline(ctx, exchange, symbol, timeframe, dbStartDate, startTime, endTime, constants.CollectionGlobalLongShort, groupStage, &out); err != nil {
		return nil, err
	}
	if len(out) == 0 || len(out[0].Data) == 0 {
		return nil, nil
	}
	return out[0].Data, nil
}

// NetLongShortDBRow is one document from global_net_long_short (netLongs, netShorts from $d 0,1 $sum).
type NetLongShortDBRow struct {
	ID        time.Time `bson:"_id"`
	NetLongs  float64   `bson:"netLongs,omitempty"`
	NetShorts float64   `bson:"netShorts,omitempty"`
}

// netLongShortPipeline runs $match + $facet (data: $group + $sort, last_item) for global_net_long_short.
// Uses $sum in group stage (aggregate within bin). Collection interval 60s for ts range (1m storage).
func (c *Client) netLongShortPipeline(ctx context.Context, exchange, symbol, timeframe string, dbStartDate, startTime, endTime int64, groupStage bson.M, result interface{}) error {
	interval := int64(constants.Intervals[timeframe])
	if interval == 0 {
		interval = 60
	}
	offsetSec := int64(60)
	match := bson.M{
		"metaData.exchange": exchange,
		"metaData.symbol":   symbol,
		"ts":                TsRangeFromUnix(dbStartDate, startTime, endTime, interval, offsetSec),
	}
	bin, ok := constants.BinSize[timeframe]
	if !ok {
		bin = constants.BinSize["1m"]
	}
	groupStage["_id"] = bson.M{
		"$dateTrunc": bson.M{"date": "$ts", "unit": bin.Unit, "binSize": bin.Size},
	}
	dataPipeline := mongo.Pipeline{
		{{Key: "$group", Value: groupStage}},
		{{Key: "$sort", Value: bson.M{"_id": 1}}},
	}
	lastItemPipeline := mongo.Pipeline{
		{{Key: "$sort", Value: bson.M{"ts": -1}}},
		{{Key: "$limit", Value: 1}},
	}
	facet := bson.M{"data": dataPipeline, "last_item": lastItemPipeline}
	coll := c.DB(constants.DBAnalytics).Collection(constants.CollectionGlobalNetLongShort)
	cur, err := coll.Aggregate(ctx, mongo.Pipeline{
		{{Key: "$match", Value: match}},
		{{Key: "$sort", Value: bson.M{"ts": 1}}},
		{{Key: "$facet", Value: facet}},
	}, options.Aggregate())
	if err != nil {
		return err
	}
	defer cur.Close(ctx)
	return cur.All(ctx, result)
}

// GetNetLongShortData runs aggregation for global_net_long_short.
func (c *Client) GetNetLongShortData(ctx context.Context, exchange, symbol, timeframe string, dbStartDate, startTime, endTime int64) ([]NetLongShortDBRow, error) {
	groupStage := bson.M{
		"netLongs":  bson.M{"$sum": bson.M{"$arrayElemAt": []interface{}{"$d", 0}}},
		"netShorts": bson.M{"$sum": bson.M{"$arrayElemAt": []interface{}{"$d", 1}}},
	}
	var out []struct {
		Data []NetLongShortDBRow `bson:"data"`
	}
	if err := c.netLongShortPipeline(ctx, exchange, symbol, timeframe, dbStartDate, startTime, endTime, groupStage, &out); err != nil {
		return nil, err
	}
	if len(out) == 0 || len(out[0].Data) == 0 {
		return nil, nil
	}
	return out[0].Data, nil
}

// TrueRetailDBRow is one document from true_retail (longAccountPct, shortAccountPct from $d 0,1).
type TrueRetailDBRow struct {
	ID              time.Time `bson:"_id"`
	LongAccountPct  float64   `bson:"longAccountPct,omitempty"`
	ShortAccountPct float64   `bson:"shortAccountPct,omitempty"`
}

// GetTrueRetailData runs aggregation for true_retail.
func (c *Client) GetTrueRetailData(ctx context.Context, exchange, symbol, timeframe string, dbStartDate, startTime, endTime int64) ([]TrueRetailDBRow, error) {
	groupStage := bson.M{
		"longAccountPct":  bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$d", 0}}},
		"shortAccountPct": bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$d", 1}}},
	}
	var out []struct {
		Data []TrueRetailDBRow `bson:"data"`
	}
	if err := c.longsShortPipeline(ctx, exchange, symbol, timeframe, dbStartDate, startTime, endTime, constants.CollectionTrueRetail, groupStage, &out); err != nil {
		return nil, err
	}
	if len(out) == 0 || len(out[0].Data) == 0 {
		return nil, nil
	}
	return out[0].Data, nil
}

// WhaleRetailDBRow is one document from retail_vs_whale (rwValue from $d 0).
type WhaleRetailDBRow struct {
	ID      time.Time `bson:"_id"`
	RWValue float64   `bson:"rwValue,omitempty"`
}

// GetWhaleRetailData runs aggregation for retail_vs_whale.
func (c *Client) GetWhaleRetailData(ctx context.Context, exchange, symbol, timeframe string, dbStartDate, startTime, endTime int64) ([]WhaleRetailDBRow, error) {
	groupStage := bson.M{
		"rwValue": bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$d", 0}}},
	}
	var out []struct {
		Data []WhaleRetailDBRow `bson:"data"`
	}
	if err := c.longsShortPipeline(ctx, exchange, symbol, timeframe, dbStartDate, startTime, endTime, constants.CollectionWhaleRetail, groupStage, &out); err != nil {
		return nil, err
	}
	if len(out) == 0 || len(out[0].Data) == 0 {
		return nil, nil
	}
	return out[0].Data, nil
}
