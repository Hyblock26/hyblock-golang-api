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
	// Determine positions to query
	var positions []string
	if position == "all" {
		positions = []string{"long", "short"}
	} else {
		positions = []string{position}
	}

	// Determine leverage values to query
	var leverageValues []string
	if leverage == "all" {
		leverageValues = []string{"high", "medium", "low"}
	} else {
		leverageValues = []string{leverage}
	}

	// Convert timestamp to UTC time
	queryTime := time.Unix(timestamp, 0).UTC()

	log.Printf("[LiquidationLevelTV] Query params - Exchange: %s, Symbol: %s, Timestamp: %v, Leverage: %s, Position: %s\n",
		exchange, symbol, queryTime, leverage, position)

	var allResults []bson.M

	// Query each position/leverage combination
	for _, pos := range positions {
		// Determine collection name based on position
		var collName string
		if pos == "long" {
			collName = constants.CollectionLiqLevelLong
		} else {
			collName = constants.CollectionLiqLevelShort
		}

		coll := c.DB(constants.DBAnalytics).Collection(collName)

		for _, lev := range leverageValues {
			log.Printf("[LiquidationLevelTV] Querying collection: %s, Position: %s, Leverage: %s\n", collName, pos, lev)

			// Build aggregation pipeline matching the MongoDB query
			pipeline := mongo.Pipeline{
				// Stage 1: Match documents - exchange, symbol, type, and timestamp >= queryTime
				{{Key: "$match", Value: bson.M{
					"metaData.exchange": exchange,
					"metaData.symbol":   symbol,
					"metaData.type":     lev,
					"ts":                bson.M{"$gte": time.Unix(timestamp, 0).UTC()},
				}}},
				// Stage 2: Project only needed fields
				{{Key: "$project", Value: bson.M{
					"l":        1,
					"metaData": 1,
					"ts":       1,
					"_id":      0,
				}}},
			}

			log.Printf("[LiquidationLevelTV] Executing aggregation pipeline for position: %s, leverage: %s\n", pos, lev)

			// Execute aggregation pipeline
			cur, err := coll.Aggregate(ctx, pipeline, options.Aggregate())
			if err != nil {
				log.Printf("[LiquidationLevelTV] ERROR during aggregation: %v\n", err)
				return nil, err
			}
			defer cur.Close(ctx)

			// Decode all results
			var docs []bson.M
			if err := cur.All(ctx, &docs); err != nil {
				log.Printf("[LiquidationLevelTV] ERROR decoding aggregation results: %v\n", err)
				cur.Close(ctx)
				return nil, err
			}

			if len(docs) > 0 {
				log.Printf("[LiquidationLevelTV] Found %d document(s) for Position: %s, Leverage: %s\n", len(docs), pos, lev)
				allResults = append(allResults, docs...)
			} else {
				log.Printf("[LiquidationLevelTV] No documents found for Position: %s, Leverage: %s\n", pos, lev)
			}
		}
	}

	log.Printf("[LiquidationLevelTV] Total results after aggregation: %d\n", len(allResults))

	return allResults, nil
}
