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
	collection := constants.CollectionOneHour(constants.CollectionMarginLendingRatio, timeframe)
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
	collection := constants.CollectionOneHour(constants.CollectionUserBotRatio, timeframe)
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

// leaderboardDBRow is one document from the (has _id as time, total).
type LeaderboardDBRow struct {
	ID    time.Time `bson:"_id"`
	Total float64   `bson:"total,omitempty"`
}

// GetLeaderboardDBRowData aggregates leaderboard data.
// If user == "all" → sum(d[0])
// If user != "all" → sum of matching b[*][0] values
func (c *Client) GetLeaderboardDBRowData(
	ctx context.Context,
	timeframe string,
	dbStartDate, startTime, endTime int64,
	leaderboardType string,
	user string,
) ([]LeaderboardDBRow, error) {

	match := bson.M{
		"metaData.type": leaderboardType,
		"ts": bson.M{
			"$gte": time.Unix(dbStartDate, 0).UTC(),
			"$lt":  time.Unix(endTime, 0).UTC(),
		},
	}

	// Time bin config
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

	// Dynamic total expression
	var totalExpr interface{}

	if user == "all" {
		// Sum of d[0]
		totalExpr = bson.M{
			"$sum": bson.M{
				"$arrayElemAt": bson.A{"$d", 0},
			},
		}
	} else {
		// Sum of b[*][0] where b[*][2] == user
		totalExpr = bson.M{
			"$sum": bson.M{
				"$map": bson.M{
					"input": bson.M{
						"$filter": bson.M{
							"input": "$b",
							"as":    "item",
							"cond": bson.M{
								"$eq": bson.A{
									bson.M{"$arrayElemAt": bson.A{"$$item", 2}},
									user,
								},
							},
						},
					},
					"as": "filtered",
					"in": bson.M{
						"$arrayElemAt": bson.A{"$$filtered", 0},
					},
				},
			},
		}
	}

	groupStage := bson.M{
		"_id":   groupID,
		"total": totalExpr,
	}

	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: match}},
		{{Key: "$group", Value: groupStage}},
		{{Key: "$sort", Value: bson.M{"_id": 1}}},
	}

	coll := c.DB(constants.DBAnalytics).
		Collection(constants.CollectionLeaderboard)
	cursor, err := coll.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []LeaderboardDBRow
	if err := cursor.All(ctx, &results); err != nil {
		return nil, err
	}

	if len(results) == 0 {
		return nil, nil
	}
	return results, nil
}

// WbtcMintBurnDBRow is one document from the (has _id as time, total).
type WbtcMintBurnDBRow struct {
	ID          time.Time `bson:"_id"`
	Type        *string   `bson:"type,omitempty"`
	TotalAmount *float64  `bson:"totalAmount,omitempty"`
}

// GetWbtcMintBurnDBRowData aggregates wbtc mint/burn data.
func (c *Client) GetWbtcMintBurnDBRowData(
	ctx context.Context,
	timeframe string,
	dbStartDate, startTime, endTime int64,
	member string,
) ([]WbtcMintBurnDBRow, error) {

	// Match stage
	match := bson.M{
		"_id": bson.M{
			"$gte": time.Unix(startTime, 0).UTC(),
			"$lte": time.Unix(endTime, 0).UTC(),
		},
		"status": "completed",
	}

	if member != "all" {
		match["merchantName"] = member
	}

	// Time bin config
	bin, ok := constants.BinSize[timeframe]
	if !ok {
		bin = constants.BinSize["1m"]
	}

	groupID := bson.M{
		"$dateTrunc": bson.M{
			"date":    "$_id",
			"unit":    bin.Unit,
			"binSize": bin.Size,
		},
	}

	pipeline := mongo.Pipeline{
		// Match
		{{Key: "$match", Value: match}},

		// Project
		{{Key: "$project", Value: bson.M{
			"_id":  1,
			"type": 1,
			"totalAmount": bson.M{
				"$toDouble": "$amount",
			},
		}}},

		// Group by date + type
		{{Key: "$group", Value: bson.M{
			"_id":         bson.M{"date": groupID, "type": "$type"},
			"totalAmount": bson.M{"$sum": "$totalAmount"},
		}}},

		// Flatten so _id becomes only date
		{{Key: "$project", Value: bson.M{
			"_id":         "$_id.date",
			"type":        "$_id.type",
			"totalAmount": 1,
		}}},

		// Sort by _id (date)
		{{Key: "$sort", Value: bson.M{
			"_id": 1,
		}}},
	}
	coll := c.DB(constants.DBWbtc).
		Collection(constants.CollectionWbtcMintBurn)
	cursor, err := coll.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []WbtcMintBurnDBRow
	if err := cursor.All(ctx, &results); err != nil {
		return nil, err
	}

	if len(results) == 0 {
		return nil, nil
	}
	return results, nil
}
