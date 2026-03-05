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

// AvgLvgDBRow is one document from the facet "data" (has _id as time, d_avgLvg ).
type AvgLvgDBRow struct {
	ID            time.Time `bson:"_id"`
	LongMargin    float64   `bson:"longMargin,omitempty"`
	ShortMargin   float64   `bson:"shortMargin,omitempty"`
	LongLeverage  float64   `bson:"longLeverage,omitempty"`
	ShortLeverage float64   `bson:"shortLeverage,omitempty"`
}

// GetAvgLvgData runs aggregation for average leverage data.
// endTime is exclusive; DB uses ts $lt endTime.
func (c *Client) GetAvgLvgData(ctx context.Context, exchange, symbol, timeframe string, dbStartDate, startTime, endTime int64, indicatorType string) ([]AvgLvgDBRow, error) {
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
		bin = constants.BinSize["5m"]
	}
	groupID := bson.M{
		"$dateTrunc": bson.M{
			"date":    "$ts",
			"unit":    bin.Unit,
			"binSize": bin.Size,
		},
	}
	groupStage := bson.M{
		"_id": groupID,
	}
	if indicatorType == "averageLeverageDelta" || indicatorType == "averageLeverageUsed" {
		groupStage["longLeverage"] = bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$d", 3}}}
		groupStage["shortLeverage"] = bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$d", 4}}}
	} else {
		groupStage["longMargin"] = bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$d", 0}}}
		groupStage["shortMargin"] = bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$d", 1}}}
	}
	dataPipeline := mongo.Pipeline{
		{{Key: "$group", Value: groupStage}},
		{{Key: "$sort", Value: bson.M{"_id": 1}}},
	}
	fmt.Println("dataPipeline: ", dataPipeline)
	facet := bson.M{"data": dataPipeline}
	coll := c.DB(constants.DBAnalytics).Collection(constants.CollectionAverageLeverage)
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
		Data []AvgLvgDBRow `bson:"data"`
	}
	if err := cur.All(ctx, &result); err != nil {
		return nil, err
	}
	if len(result) == 0 || len(result[0].Data) == 0 {
		return nil, nil
	}
	return result[0].Data, nil
}

// LiqLevelCountSizeDBRow is one document from the facet "data" (has _id as time, d_totalCount, d_totalSize ).
type LiqLevelCountSizeDBRow struct {
	ID         time.Time `bson:"_id"`
	TotalSize  float64   `bson:"d_totalSize,omitempty"`
	TotalCount float64   `bson:"d_totalCount,omitempty"`
}

// GetLiqLevelCountSizeData runs aggregation for liq level count size data.
// endTime is exclusive; DB uses ts $lt endTime.
func (c *Client) GetLiqLevelCountSizeData(
	ctx context.Context,
	exchange, symbol, timeframe string,
	dbStartDate, startTime, endTime int64,
) ([]LiqLevelCountSizeDBRow, error) {

	metaTypes := []string{"high", "medium", "low"}
	collLong := constants.CollectionOneHour(constants.CollectionLiqLevelLong, timeframe)
	collShort := constants.CollectionOneHour(constants.CollectionLiqLevelShort, timeframe)
	collections := []string{collLong, collShort}
	fmt.Println("collection: ", collections)
	matchBase := bson.M{
		"metaData.exchange": exchange,
		"metaData.symbol":   symbol,
		"ts": bson.M{
			"$gte": time.Unix(dbStartDate, 0).UTC(),
			"$lt":  time.Unix(endTime, 0).UTC(),
		},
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
	var finalResult []LiqLevelCountSizeDBRow

	// Iterate collections (long + short)
	for _, collName := range collections {
		coll := c.DB(constants.DBAnalytics).Collection(collName)
		// Iterate meta types (high, medium, low)
		for _, metaType := range metaTypes {
			match := bson.M{}
			for k, v := range matchBase {
				match[k] = v
			}
			match["metaData.type"] = metaType
			groupStage := bson.M{
				"_id":          groupID,
				"d_totalSize":  bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$d", 0}}},
				"d_totalCount": bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$d", 2}}},
			}
			pipeline := mongo.Pipeline{
				{{Key: "$match", Value: match}},
				{{Key: "$sort", Value: bson.M{"ts": 1}}},
				{{Key: "$group", Value: groupStage}},
			}
			fmt.Println("pipeline: ", pipeline, coll)
			cur, err := coll.Aggregate(ctx, pipeline)
			if err != nil {
				return nil, err
			}
			var rows []LiqLevelCountSizeDBRow
			if err := cur.All(ctx, &rows); err != nil {
				cur.Close(ctx)
				return nil, err
			}
			cur.Close(ctx)
			finalResult = append(finalResult, rows...)
		}
	}
	if len(finalResult) == 0 {
		return nil, nil
	}
	return finalResult, nil
}
