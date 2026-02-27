package mongo

import (
	"context"
	"time"

	"bitbucket.org/hyblock/go-api/pkg/constants"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// LiquidationDBRow is one document from Liquidation pipeline (longLiquidation/shortLiquidation from $sum $arrayElemAt).
type LiquidationDBRow struct {
	ID               time.Time `bson:"_id"`
	LongLiquidation  float64   `bson:"d_longLiquidation,omitempty"`
	ShortLiquidation float64   `bson:"d_shortLiquidation,omitempty"`
}

// GetLiquidationData runs aggregation for liquidation data.
// endTime is exclusive; DB uses ts $lt endTime.
func (c *Client) GetLiquidationData(ctx context.Context, exchange, symbol, timeframe string, dbStartDate, startTime, endTime int64, buckets []string) ([]LiquidationDBRow, error) {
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
	groupID := bson.M{
		"$dateTrunc": bson.M{
			"date":    "$ts",
			"unit":    bin.Unit,
			"binSize": bin.Size,
		},
	}
	if len(buckets) == 0 {
		buckets = []string{"all"}
	}
	groupStage := bson.M{"_id": groupID}
	addElemsLong := make([]interface{}, 0, len(buckets))
	addElemsShort := make([]interface{}, 0, len(buckets))
	for _, key := range buckets {
		addElemsLong = append(addElemsLong, bson.M{"$ifNull": []interface{}{bson.M{"$arrayElemAt": []interface{}{"$" + key, 0}}, 0}})
		addElemsShort = append(addElemsShort, bson.M{"$ifNull": []interface{}{bson.M{"$arrayElemAt": []interface{}{"$" + key, 1}}, 0}})
	}
	groupStage["d_longLiquidation"] = bson.M{"$sum": bson.M{"$add": addElemsLong}}
	groupStage["d_shortLiquidation"] = bson.M{"$sum": bson.M{"$add": addElemsShort}}
	dataPipeline := mongo.Pipeline{
		{{Key: "$group", Value: groupStage}},
		{{Key: "$sort", Value: bson.M{"_id": 1}}},
	}
	facet := bson.M{
		"data": dataPipeline,
	}
	collection := constants.CollectionOneHour(constants.CollectionLiquidation, timeframe)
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
	var result []struct {
		Data []LiquidationDBRow `bson:"data"`
	}
	if err := cur.All(ctx, &result); err != nil {
		return nil, err
	}
	if len(result) == 0 || len(result[0].Data) == 0 {
		return nil, nil
	}
	return result[0].Data, nil
}
