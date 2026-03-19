package mongo

import (
	"context"
	"fmt"
	"time"

	"bitbucket.org/hyblock/go-api/pkg/constants"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// FundingRateDBRow is one document from the facet "data" (has _id as time, d_fundingRate, d_indicativeFundingRate).
type FundingRateDBRow struct {
	ID                     time.Time `bson:"_id"`
	DFundingRate           float64   `bson:"d_fundingRate,omitempty"`
	DIndicativeFundingRate float64   `bson:"d_indicativeFundingRate,omitempty"`
}

// GetFundingRateData runs the same pipeline as Python get_db_data (get_pipeline + get_condition).
// endTime is exclusive; DB uses ts $lt endTime.
func (c *Client) GetFundingRateData(ctx context.Context, exchange, symbol, timeframe string, dbStartDate, startTime, endTime int64) ([]FundingRateDBRow, error) {
	interval := constants.IntervalSeconds(timeframe)
	fmt.Println(startTime, endTime)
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
	groupStage := bson.M{
		"_id":                     groupID,
		"d_fundingRate":           bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$d", 0}}},
		"d_indicativeFundingRate": bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$d", 1}}},
	}

	dataPipeline := mongo.Pipeline{
		{{Key: "$group", Value: groupStage}},
		{{Key: "$sort", Value: bson.M{"_id": 1}}},
	}
	facet := bson.M{"data": dataPipeline}
	collection := constants.CollectionOneHour(constants.CollectionFundingRate, timeframe)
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
		Data []FundingRateDBRow `bson:"data"`
	}
	if err := cur.All(ctx, &result); err != nil {
		return nil, err
	}
	if len(result) == 0 {
		return nil, nil
	}
	if len(result[0].Data) == 0 {
		return nil, nil
	}
	return result[0].Data, nil
}
