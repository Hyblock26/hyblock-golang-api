package mongo

import (
	"context"
	"log"
	"time"

	"bitbucket.org/hyblock/go-api/pkg/constants"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func (c *Client) GetLiquidationLevelTVData(
	ctx context.Context,
	exchange, symbol string, timestamp int64,
	leverage, position string,
) ([]bson.M, error) {
	var positions []string
	if position == "all" {
		positions = []string{"long", "short"}
	} else {
		positions = []string{position}
	}

	var leverageValues []string
	if leverage == "all" {
		leverageValues = []string{"high", "medium", "low"}
	} else {
		leverageValues = []string{leverage}
	}

	queryTime := time.Unix(timestamp, 0).UTC()
	var allResults []bson.M
	for _, pos := range positions {
		var collName string
		if pos == "long" {
			collName = constants.CollectionLiqLevelLong
		} else {
			collName = constants.CollectionLiqLevelShort
		}
		coll := c.DB(constants.DBAnalytics).Collection(collName)
		for _, lev := range leverageValues {

			match := bson.M{
				"metaData.exchange": exchange,
				"metaData.symbol":   symbol,
				"metaData.type":     lev,
				"ts":                queryTime,
			}
			pipeline := mongo.Pipeline{
				{{Key: "$match", Value: match}},
				{{Key: "$project", Value: bson.M{
					"l":        1,
					"metaData": 1,
					"ts":       1,
					"_id":      0,
				}}},
				{{Key: "$sort", Value: bson.M{"ts": 1}}},
			}
			cur, err := coll.Aggregate(ctx, pipeline, options.Aggregate())
			if err != nil {
				return nil, err
			}
			defer cur.Close(ctx)
			var docs []bson.M
			if err := cur.All(ctx, &docs); err != nil {
				cur.Close(ctx)
				return nil, err
			}
			if len(docs) > 0 {
				allResults = append(allResults, docs...)
			} else {
				log.Printf("[LiquidationLevelTV] No documents found for Position: %s, Leverage: %s\n", pos, lev)
			}
		}
	}
	return allResults, nil
}
