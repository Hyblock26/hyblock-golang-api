package mongo

import (
	"context"
	"time"

	"bitbucket.org/hyblock/go-api/pkg/constants"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// TradeDBRow is one document from trade pipeline (OHLC from $d: open=$first 0, high=$max 1, low=$min 2, close=$last 3).
type TradeDBRow struct {
	ID    time.Time `bson:"_id"`
	Open  float64            `bson:"open,omitempty"`
	High  float64            `bson:"high,omitempty"`
	Low   float64            `bson:"low,omitempty"`
	Close float64            `bson:"close,omitempty"`
}

// GetTradeData runs aggregation for trade collection (klines OHLC).
// DB uses ts $lt endExclusive (current bucket start) so only completed buckets are included.
func (c *Client) GetTradeData(ctx context.Context, exchange, symbol, timeframe string, dbStartDate, startTime, endTime int64) ([]TradeDBRow, error) {
	interval := int64(constants.Intervals[timeframe])
	if interval <= 0 {
		interval = 60
	}
	endExclusive := endTime + interval
	match := bson.M{
		"metaData.exchange": exchange,
		"metaData.symbol":   symbol,
		"ts":                bson.M{"$gte": time.Unix(dbStartDate, 0).UTC(), "$lt": time.Unix(endExclusive, 0).UTC()},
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
		"_id":   groupID,
		"open":  bson.M{"$first": bson.M{"$arrayElemAt": []interface{}{"$d", 0}}},
		"high":  bson.M{"$max": bson.M{"$arrayElemAt": []interface{}{"$d", 1}}},
		"low":   bson.M{"$min": bson.M{"$arrayElemAt": []interface{}{"$d", 2}}},
		"close": bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$d", 3}}},
	}
	dataPipeline := mongo.Pipeline{
		{{Key: "$group", Value: groupStage}},
		{{Key: "$sort", Value: bson.M{"_id": 1}}},
	}
	facet := bson.M{"data": dataPipeline}
	coll := c.DB(constants.DBAnalytics).Collection(constants.CollectionTrade)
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
		Data []TradeDBRow `bson:"data"`
	}
	if err := cur.All(ctx, &result); err != nil {
		return nil, err
	}
	if len(result) == 0 || len(result[0].Data) == 0 {
		return nil, nil
	}
	return result[0].Data, nil
}
