package mongo

import (
	"context"
	"time"

	"bitbucket.org/hyblock/go-api/pkg/constants"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// LiquidationLevelTVBRow is one document from the facet "data" (has _id as time, d_totalCount, d_totalSize ).
type LiquidationLevelTVBRow struct {
	ID             time.Time `bson:"_id"`
	Price          float64   `bson:"l_price,omitempty"`
	OiDelta        float64   `bson:"l_oiDelta,omitempty"`
	Volume         float64   `bson:"l_volume,omitempty"`
	Size           float64   `bson:"l_size,omitempty"`
	Duration       float64   `bson:"l_duration,omitempty"`
	Threshold      float64   `bson:"l_threshold,omitempty"`
	ThresholdTwo   float64   `bson:"l_thresholdTwo,omitempty"`
	ThresholdThree float64   `bson:"l_thresholdThree,omitempty"`
}

func (c *Client) GetLiquidationLevelTVData(
	ctx context.Context,
	exchange, symbol, timeframe string,
	dbStartDate, startTime, endTime int64,
) ([][]LiquidationLevelTVBRow, error) {

	metaTypes := []string{"high", "medium", "low"}
	collLong := constants.CollectionOneHour(constants.CollectionLiqLevelLong, timeframe)
	collShort := constants.CollectionOneHour(constants.CollectionLiqLevelShort, timeframe)
	collections := []string{collLong, collShort}

	matchBase := bson.M{
		"metaData.exchange": exchange,
		"metaData.symbol":   symbol,
		"ts": bson.M{
			"$gte": time.Unix(dbStartDate, 0).UTC(),
			// "$lt":  time.Unix(endTime, 0).UTC(),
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
	finalResult := make([][]LiquidationLevelTVBRow, 6)
	for collIndex, collName := range collections {
		coll := c.DB(constants.DBAnalytics).Collection(collName)
		for metaIndex, metaType := range metaTypes {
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
			cur, err := coll.Aggregate(ctx, pipeline)
			if err != nil {
				return nil, err
			}
			var rows []LiquidationLevelTVBRow
			if err := cur.All(ctx, &rows); err != nil {
				cur.Close(ctx)
				return nil, err
			}
			cur.Close(ctx)
			index := collIndex*3 + metaIndex
			finalResult[index] = rows
		}
	}
	return finalResult, nil
}
