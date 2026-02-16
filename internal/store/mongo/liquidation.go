package mongo

import (
	"context"
	"time"

	"bitbucket.org/hyblock/go-api/pkg/constants"
	"go.mongodb.org/mongo-driver/bson"
	drivermongo "go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// LiquidationDBRow is one document from global_liquidations (longLiquidation, shortLiquidation from $d 0,1).
type LiquidationDBRow struct {
	ID               time.Time `bson:"_id"`
	LongLiquidation  float64            `bson:"longLiquidation,omitempty"`
	ShortLiquidation float64            `bson:"shortLiquidation,omitempty"`
}

// GetLiquidationData runs aggregation for global_liquidations (single bucket; use "all" or first bucket).
func (c *Client) GetLiquidationData(ctx context.Context, exchange, symbol, timeframe string, dbStartDate, startTime, endTime int64) ([]LiquidationDBRow, error) {
	groupStage := bson.M{
		"longLiquidation":  bson.M{"$sum": bson.M{"$arrayElemAt": []interface{}{"$d", 0}}},
		"shortLiquidation": bson.M{"$sum": bson.M{"$arrayElemAt": []interface{}{"$d", 1}}},
	}
	var result []LiquidationDBRow
	if err := c.orderflowPipeline(ctx, exchange, symbol, timeframe, dbStartDate, startTime, endTime, constants.CollectionGlobalLiquidations, groupStage, 0, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// LiqLevelDBRow is one document from liquidation_levels_long or liquidation_levels_short (totalSize $last 0, totalCount $last 2).
type LiqLevelDBRow struct {
	ID         time.Time `bson:"_id"`
	TotalSize  float64            `bson:"totalSize,omitempty"`
	TotalCount float64            `bson:"totalCount,omitempty"`
}

// GetLiqLevelsData runs aggregation for liquidation_levels_long or liquidation_levels_short; metaType filters metaData.type (e.g. "high").
func (c *Client) GetLiqLevelsData(ctx context.Context, exchange, symbol, timeframe string, dbStartDate, startTime, endTime int64, collection, metaType string) ([]LiqLevelDBRow, error) {
	groupStage := bson.M{
		"totalSize":  bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$d", 0}}},
		"totalCount": bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$d", 2}}},
	}
	var result []LiqLevelDBRow
	if err := c.orderflowPipelineWithType(ctx, exchange, symbol, timeframe, dbStartDate, startTime, endTime, collection, metaType, groupStage, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// orderflowPipelineWithType is like orderflowPipeline but adds metaData.type match.
func (c *Client) orderflowPipelineWithType(ctx context.Context, exchange, symbol, timeframe string, dbStartDate, startTime, endTime int64, collection, metaType string, groupStage bson.M, result interface{}) error {
	interval := int64(constants.Intervals[timeframe])
	if interval == 0 {
		interval = 60
	}
	match := bson.M{
		"metaData.exchange": exchange,
		"metaData.symbol":   symbol,
		"metaData.type":    metaType,
		"ts":                TsRangeFromUnix(dbStartDate, startTime, endTime, interval, 60),
	}
	bin, ok := constants.BinSize[timeframe]
	if !ok {
		bin = constants.BinSize["1m"]
	}
	groupStage["_id"] = bson.M{
		"$dateTrunc": bson.M{"date": "$ts", "unit": bin.Unit, "binSize": bin.Size},
	}
	dataPipeline := drivermongo.Pipeline{
		{{Key: "$group", Value: groupStage}},
		{{Key: "$sort", Value: bson.M{"_id": 1}}},
	}
	lastItemPipeline := drivermongo.Pipeline{
		{{Key: "$sort", Value: bson.M{"ts": -1}}},
		{{Key: "$limit", Value: 1}},
	}
	facet := bson.M{"data": dataPipeline, "last_item": lastItemPipeline}
	coll := c.DB(constants.DBAnalytics).Collection(collection)
	cur, err := coll.Aggregate(ctx, drivermongo.Pipeline{
		{{Key: "$match", Value: match}},
		{{Key: "$sort", Value: bson.M{"ts": 1}}},
		{{Key: "$facet", Value: facet}},
	}, options.Aggregate())
	if err != nil {
		return err
	}
	defer cur.Close(ctx)
	var out []struct {
		Data bson.Raw `bson:"data"`
	}
	if err := cur.All(ctx, &out); err != nil {
		return err
	}
	if len(out) == 0 || len(out[0].Data) == 0 {
		return nil
	}
	return bson.Unmarshal(out[0].Data, result)
}
