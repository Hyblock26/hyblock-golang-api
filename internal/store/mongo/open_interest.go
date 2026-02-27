package mongo

import (
	"context"
	"time"

	"bitbucket.org/hyblock/go-api/pkg/constants"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// OpenInterestDBRow is one document from global_open_interest (open, high, low, close from $d 0..3).
type OpenInterestDBRow struct {
	ID    time.Time `bson:"_id"`
	Open  float64   `bson:"open,omitempty"`
	High  float64   `bson:"high,omitempty"`
	Low   float64   `bson:"low,omitempty"`
	Close float64   `bson:"close,omitempty"`
}

// openInterestPipeline runs $match + $facet for global_open_interest. endTime is exclusive; DB uses ts $lt endTime.
func (c *Client) openInterestPipeline(ctx context.Context, exchange, symbol, timeframe string, dbStartDate, startTime, endTime int64, groupStage bson.M, result interface{}) error {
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
	groupStage["_id"] = bson.M{
		"$dateTrunc": bson.M{"date": "$ts", "unit": bin.Unit, "binSize": bin.Size},
	}
	dataPipeline := mongo.Pipeline{
		{{Key: "$group", Value: groupStage}},
		{{Key: "$sort", Value: bson.M{"_id": 1}}},
	}
	facet := bson.M{"data": dataPipeline}
	collection := constants.CollectionOneHour(constants.CollectionGlobalOpenInterest, timeframe)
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
	return cur.All(ctx, result)
}

// GetOpenInterestData runs aggregation for global_open_interest.
func (c *Client) GetOpenInterestData(ctx context.Context, exchange, symbol, timeframe string, dbStartDate, startTime, endTime int64) ([]OpenInterestDBRow, error) {
	groupStage := bson.M{
		"open":  bson.M{"$first": bson.M{"$arrayElemAt": []interface{}{"$d", 0}}},
		"high":  bson.M{"$max": bson.M{"$arrayElemAt": []interface{}{"$d", 1}}},
		"low":   bson.M{"$min": bson.M{"$arrayElemAt": []interface{}{"$d", 2}}},
		"close": bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$d", 3}}},
	}
	var out []struct {
		Data []OpenInterestDBRow `bson:"data"`
	}
	if err := c.openInterestPipeline(ctx, exchange, symbol, timeframe, dbStartDate, startTime, endTime, groupStage, &out); err != nil {
		return nil, err
	}
	if len(out) == 0 || len(out[0].Data) == 0 {
		return nil, nil
	}
	return out[0].Data, nil
}
