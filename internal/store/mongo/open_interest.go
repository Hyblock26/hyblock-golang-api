package mongo

import (
	"context"
	"time"

	"bitbucket.org/hyblock/go-api/pkg/constants"
	"go.mongodb.org/mongo-driver/bson"
)

// OpenInterestDBRow is one document from global_open_interest (open, high, low, close from $d 0..3).
type OpenInterestDBRow struct {
	ID    time.Time `bson:"_id"`
	Open  float64            `bson:"open,omitempty"`
	High  float64            `bson:"high,omitempty"`
	Low   float64            `bson:"low,omitempty"`
	Close float64            `bson:"close,omitempty"`
}

// GetOpenInterestData runs aggregation for global_open_interest.
func (c *Client) GetOpenInterestData(ctx context.Context, exchange, symbol, timeframe string, dbStartDate, startTime, endTime int64) ([]OpenInterestDBRow, error) {
	groupStage := bson.M{
		"open":  bson.M{"$first": bson.M{"$arrayElemAt": []interface{}{"$d", 0}}},
		"high":  bson.M{"$max": bson.M{"$arrayElemAt": []interface{}{"$d", 1}}},
		"low":   bson.M{"$min": bson.M{"$arrayElemAt": []interface{}{"$d", 2}}},
		"close": bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$d", 3}}},
	}
	var result []OpenInterestDBRow
	if err := c.orderflowPipeline(ctx, exchange, symbol, timeframe, dbStartDate, startTime, endTime, constants.CollectionGlobalOpenInterest, groupStage, 0, &result); err != nil {
		return nil, err
	}
	return result, nil
}
