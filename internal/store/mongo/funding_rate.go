package mongo

import (
	"context"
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

// FacetResult is the result of $facet (data + last_item).
type FacetResult struct {
	Data     []FundingRateDBRow `bson:"data"`
	LastItem []struct {
		TS time.Time `bson:"ts"`
	} `bson:"last_item"`
}

// GetFundingRateData runs the same pipeline as Python get_db_data (get_pipeline + get_condition).
func (c *Client) GetFundingRateData(ctx context.Context, exchange, symbol, timeframe string, dbStartDate, startTime, endTime int64) ([]FundingRateDBRow, error) {
	interval := int64(constants.Intervals[timeframe])
	if interval == 0 {
		interval = 60
	}
	match := bson.M{
		"metaData.exchange": exchange,
		"metaData.symbol":   symbol,
		"ts":                TsRangeFromUnix(dbStartDate, startTime, endTime, interval, 60),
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

	lastItemPipeline := mongo.Pipeline{
		{{Key: "$sort", Value: bson.M{"ts": -1}}},
		{{Key: "$limit", Value: 1}},
	}

	facet := bson.M{
		"data":      dataPipeline,
		"last_item": lastItemPipeline,
	}

	coll := c.DB(constants.DBAnalytics).Collection(constants.CollectionFundingRate)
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
		Data     []FundingRateDBRow `bson:"data"`
		LastItem []bson.M           `bson:"last_item"`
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
