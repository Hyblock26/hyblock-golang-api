package mongo

import (
	"context"
	"time"

	"bitbucket.org/hyblock/go-api/pkg/constants"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// simplePipeline runs $match (ts only) + $facet (data: $group + $sort) for collections without metaData.exchange/symbol (e.g. fear_greed).
func (c *Client) simplePipeline(ctx context.Context, dbStartDate, endTime int64, intervalSeconds int, collection string, groupStage bson.M, result interface{}) error {
	unit, binSize := "day", 1
	switch {
	case intervalSeconds <= 60:
		unit, binSize = "minute", 1
	case intervalSeconds <= 300:
		unit, binSize = "minute", 5
	case intervalSeconds <= 3600:
		unit, binSize = "hour", 1
	default:
		unit, binSize = "day", 1
	}
	match := bson.M{
		"ts": bson.M{
			"$gte": UnixToTime(dbStartDate),
			"$lte": UnixToTime(endTime),
		},
	}
	groupStage["_id"] = bson.M{
		"$dateTrunc": bson.M{"date": "$ts", "unit": unit, "binSize": binSize},
	}
	dataPipeline := mongo.Pipeline{
		{{Key: "$group", Value: groupStage}},
		{{Key: "$sort", Value: bson.M{"_id": 1}}},
	}
	coll := c.DB(constants.DBAnalytics).Collection(collection)
	cur, err := coll.Aggregate(ctx, mongo.Pipeline{
		{{Key: "$match", Value: match}},
		{{Key: "$sort", Value: bson.M{"ts": 1}}},
		{{Key: "$facet", Value: bson.M{"data": dataPipeline}}},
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

// FearGreedDBRow is one document from fear_greed (value from $d[0] $last).
type FearGreedDBRow struct {
	ID    time.Time `bson:"_id"`
	Value float64            `bson:"value,omitempty"`
}

// GetFearGreedData runs aggregation for fear_greed (ts-only match, 1d interval).
func (c *Client) GetFearGreedData(ctx context.Context, dbStartDate, endTime int64) ([]FearGreedDBRow, error) {
	groupStage := bson.M{
		"value": bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$d", 0}}},
	}
	var result []FearGreedDBRow
	if err := c.simplePipeline(ctx, dbStartDate, endTime, 86400, constants.CollectionFearGreed, groupStage, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// UserBotRatioDBRow is one document from user_bot_ratio (users, bots, ubRatio from $d 0,1,2 $last).
type UserBotRatioDBRow struct {
	ID       time.Time `bson:"_id"`
	Users    float64            `bson:"users,omitempty"`
	Bots     float64            `bson:"bots,omitempty"`
	UbRatio  float64            `bson:"ubRatio,omitempty"`
}

// GetUserBotRatioData runs aggregation for user_bot_ratio.
func (c *Client) GetUserBotRatioData(ctx context.Context, dbStartDate, endTime int64, intervalSeconds int) ([]UserBotRatioDBRow, error) {
	groupStage := bson.M{
		"users":   bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$d", 0}}},
		"bots":    bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$d", 1}}},
		"ubRatio": bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$d", 2}}},
	}
	var result []UserBotRatioDBRow
	if err := c.simplePipeline(ctx, dbStartDate, endTime, intervalSeconds, constants.CollectionUserBotRatio, groupStage, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// MarginLendingRatioDBRow is one document from margin_lending_ratio (marginLendingRatio $last 0).
type MarginLendingRatioDBRow struct {
	ID                 time.Time `bson:"_id"`
	MarginLendingRatio float64            `bson:"marginLendingRatio,omitempty"`
}

// GetMarginLendingRatioData runs aggregation for margin_lending_ratio (5m interval).
func (c *Client) GetMarginLendingRatioData(ctx context.Context, dbStartDate, endTime int64) ([]MarginLendingRatioDBRow, error) {
	groupStage := bson.M{
		"marginLendingRatio": bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$d", 0}}},
	}
	var result []MarginLendingRatioDBRow
	if err := c.simplePipeline(ctx, dbStartDate, endTime, 300, constants.CollectionMarginLendingRatio, groupStage, &result); err != nil {
		return nil, err
	}
	return result, nil
}
