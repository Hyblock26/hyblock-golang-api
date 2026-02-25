package mongo

import (
	"context"
	"time"

	"bitbucket.org/hyblock/go-api/pkg/constants"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// MarginLendingRatioDBRow is one document from the facet "data" (has _id as time, d_marginLendingRatio).
type MarginLendingRatioDBRow struct {
	ID                 time.Time `bson:"_id"`
	MarginLendingRatio float64   `bson:"marginLendingRatio,omitempty"`
}

// GetMarginLendingRatioData runs aggregation for trade collection (marginLendingRatio).
// endTime is exclusive; DB uses ts $lt endTime.
func (c *Client) GetMarginLendingRatioData(ctx context.Context, exchange, symbol, timeframe string, dbStartDate, startTime, endTime int64) ([]MarginLendingRatioDBRow, error) {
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
	groupStage := bson.M{
		"_id":                groupID,
		"marginLendingRatio": bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$d", 0}}},
	}
	dataPipeline := mongo.Pipeline{
		{{Key: "$group", Value: groupStage}},
		{{Key: "$sort", Value: bson.M{"_id": 1}}},
	}
	facet := bson.M{"data": dataPipeline}
	coll := c.DB(constants.DBAnalytics).Collection(constants.CollectionMarginLendingRatio)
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
		Data []MarginLendingRatioDBRow `bson:"data"`
	}
	if err := cur.All(ctx, &result); err != nil {
		return nil, err
	}
	if len(result) == 0 || len(result[0].Data) == 0 {
		return nil, nil
	}
	return result[0].Data, nil
}

// FearAndGreedDBRow is one document from the facet "data" (has _id as time, fearAndGreed).
type FearAndGreedDBRow struct {
	ID           time.Time `bson:"_id"`
	FearAndGreed float64   `bson:"fearAndGreed,omitempty"`
}

// GetFearAndGreedDBRowData runs aggregation for fearAndGreed collection (fearAndGreed).
// endTime is exclusive; DB uses ts $lt endTime.
func (c *Client) GetFearAndGreedDBRowData(ctx context.Context, timeframe string, dbStartDate, startTime, endTime int64) ([]FearAndGreedDBRow, error) {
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
	groupID := bson.M{
		"$dateTrunc": bson.M{
			"date":    "$ts",
			"unit":    bin.Unit,
			"binSize": bin.Size,
		},
	}
	groupStage := bson.M{
		"_id":          groupID,
		"fearAndGreed": bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$d", 0}}},
	}
	dataPipeline := mongo.Pipeline{
		{{Key: "$group", Value: groupStage}},
		{{Key: "$sort", Value: bson.M{"_id": 1}}},
	}
	facet := bson.M{"data": dataPipeline}
	coll := c.DB(constants.DBAnalytics).Collection(constants.CollectionFearAndGreed)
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
		Data []FearAndGreedDBRow `bson:"data"`
	}
	if err := cur.All(ctx, &result); err != nil {
		return nil, err
	}
	if len(result) == 0 || len(result[0].Data) == 0 {
		return nil, nil
	}
	return result[0].Data, nil
}

// UserBotRatioDBRow is one document from the facet "data" (has _id as time, d_users, d_bots, d_ubRatio).
type UserBotRatioDBRow struct {
	ID      time.Time `bson:"_id"`
	Users   float64   `bson:"d_users,omitempty"`
	Bots    float64   `bson:"d_bots,omitempty"`
	UbRatio float64   `bson:"d_ubRatio,omitempty"`
}

// GetUserBotRatioDBRowData runs aggregation for userBotRatio collection (userBotRatio).
// endTime is exclusive; DB uses ts $lt endTime.
func (c *Client) GetUserBotRatioDBRowData(ctx context.Context, timeframe string, dbStartDate, startTime, endTime int64) ([]UserBotRatioDBRow, error) {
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
	groupID := bson.M{
		"$dateTrunc": bson.M{
			"date":    "$ts",
			"unit":    bin.Unit,
			"binSize": bin.Size,
		},
	}
	groupStage := bson.M{
		"_id":       groupID,
		"d_users":   bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$d", 0}}},
		"d_bots":    bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$d", 1}}},
		"d_ubRatio": bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$d", 2}}},
	}
	dataPipeline := mongo.Pipeline{
		{{Key: "$group", Value: groupStage}},
		{{Key: "$sort", Value: bson.M{"_id": 1}}},
	}
	facet := bson.M{"data": dataPipeline}
	coll := c.DB(constants.DBAnalytics).Collection(constants.CollectionUserBotRatio)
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
		Data []UserBotRatioDBRow `bson:"data"`
	}
	if err := cur.All(ctx, &result); err != nil {
		return nil, err
	}
	if len(result) == 0 || len(result[0].Data) == 0 {
		return nil, nil
	}
	return result[0].Data, nil
}

// StableCoinPremiumDBRow is one document from the facet "data" (has _id as time, d_deviationFrom100Usdt, d_deviationFrom100Usdc).
type StableCoinPremiumDBRow struct {
	ID          time.Time `bson:"_id"`
	UsdtPremium float64   `bson:"d_deviationFrom100Usdt,omitempty"`
	UsdcPremium float64   `bson:"d_deviationFrom100Usdc,omitempty"`
}

// GetStableCoinPremiumDBRowData runs aggregation for stableCoinPremium collection (stableCoinPremium).
// endTime is exclusive; DB uses ts $lt endTime.
func (c *Client) GetStableCoinPremiumDBRowData(ctx context.Context, timeframe string, dbStartDate, startTime, endTime int64) ([]StableCoinPremiumDBRow, error) {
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
	groupID := bson.M{
		"$dateTrunc": bson.M{
			"date":    "$ts",
			"unit":    bin.Unit,
			"binSize": bin.Size,
		},
	}
	groupStage := bson.M{
		"_id":                    groupID,
		"d_deviationFrom100Usdt": bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$d", 4}}},
		"d_deviationFrom100Usdc": bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$d", 5}}},
	}
	dataPipeline := mongo.Pipeline{
		{{Key: "$group", Value: groupStage}},
		{{Key: "$sort", Value: bson.M{"_id": 1}}},
	}
	facet := bson.M{"data": dataPipeline}
	coll := c.DB(constants.DBAnalytics).Collection(constants.CollectionStableCoinPremium)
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
		Data []StableCoinPremiumDBRow `bson:"data"`
	}
	if err := cur.All(ctx, &result); err != nil {
		return nil, err
	}
	if len(result) == 0 || len(result[0].Data) == 0 {
		return nil, nil
	}
	return result[0].Data, nil
}
