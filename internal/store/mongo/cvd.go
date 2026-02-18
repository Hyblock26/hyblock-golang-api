package mongo

import (
	"context"
	"time"

	"bitbucket.org/hyblock/go-api/pkg/constants"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// CVDDBRow is one document from CVD pipeline (buyVolume/sellVolume from $sum $arrayElemAt).
type CVDDBRow struct {
	ID          time.Time `bson:"_id"`
	DBuyVolume  float64   `bson:"d_buyVolume,omitempty"`
	DSellVolume float64   `bson:"d_sellVolume,omitempty"`
}

// GetCVDData runs aggregation for global_cvd. projectField: "buy" or "sell" returns only that field; "" = both.
// buckets: e.g. ["all"] or ["0To100","100To1k"]; sums from those document keys (Python outer_keys).
// DB uses ts $lt endExclusive (current bucket start) so only completed buckets are included.
func (c *Client) GetCVDData(ctx context.Context, exchange, symbol, timeframe string, dbStartDate, startTime, endTime int64, projectField constants.CVDField, buckets []string) ([]CVDDBRow, error) {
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
	if len(buckets) == 0 {
		buckets = []string{"all"}
	}
	groupStage := bson.M{"_id": groupID}
	addElemsBuy := make([]interface{}, 0, len(buckets))
	addElemsSell := make([]interface{}, 0, len(buckets))
	for _, key := range buckets {
		addElemsBuy = append(addElemsBuy, bson.M{"$ifNull": []interface{}{bson.M{"$arrayElemAt": []interface{}{"$" + key, 0}}, 0}})
		addElemsSell = append(addElemsSell, bson.M{"$ifNull": []interface{}{bson.M{"$arrayElemAt": []interface{}{"$" + key, 1}}, 0}})
	}
	if projectField != constants.CVDFieldSell {
		groupStage["d_buyVolume"] = bson.M{"$sum": bson.M{"$add": addElemsBuy}}
	}
	if projectField != constants.CVDFieldBuy {
		groupStage["d_sellVolume"] = bson.M{"$sum": bson.M{"$add": addElemsSell}}
	}
	dataPipeline := mongo.Pipeline{
		{{Key: "$group", Value: groupStage}},
		{{Key: "$sort", Value: bson.M{"_id": 1}}},
	}
	facet := bson.M{
		"data": dataPipeline,
	}
	coll := c.DB(constants.DBAnalytics).Collection(constants.CollectionCVD)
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
		Data []CVDDBRow `bson:"data"`
	}
	if err := cur.All(ctx, &result); err != nil {
		return nil, err
	}
	if len(result) == 0 || len(result[0].Data) == 0 {
		return nil, nil
	}
	return result[0].Data, nil
}
