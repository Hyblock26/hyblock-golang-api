package mongo

import (
	"context"
	"time"

	"bitbucket.org/hyblock/go-api/pkg/constants"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// orderflowPipeline runs $match + $facet (data: $group + $sort, last_item) for a collection; decodes data into result.
// collectionIntervalSec: 0 = use 60 (default). Use constants.CollectionIntervalFiveMin (300) for top trader, global accounts, true retail, whale retail (Python: collection_interval_in_second).
func (c *Client) orderflowPipeline(ctx context.Context, exchange, symbol, timeframe string, dbStartDate, startTime, endTime int64, collection string, groupStage bson.M, collectionIntervalSec int64, result interface{}) error {
	interval := int64(constants.Intervals[timeframe])
	if interval == 0 {
		interval = 60
	}
	offsetSec := int64(60)
	if collectionIntervalSec > 0 {
		offsetSec = collectionIntervalSec
	}
	match := bson.M{
		"metaData.exchange": exchange,
		"metaData.symbol":   symbol,
		"ts":                TsRangeFromUnix(dbStartDate, startTime, endTime, interval, offsetSec),
	}
	bin, ok := constants.BinSize[timeframe]
	if !ok {
		bin = constants.BinSize["1m"]
	}
	groupStage["_id"] = bson.M{
		"$dateTrunc": bson.M{"date": "$ts", "unit": bin.Unit, "binSize": bin.Size},
	}
	dataPipeline := mongo.Pipeline{
		{{Key: "$group", Value: groupStage}},
		{{Key: "$sort", Value: bson.M{"_id": 1}}},
	}
	lastItemPipeline := mongo.Pipeline{
		{{Key: "$sort", Value: bson.M{"ts": -1}}},
		{{Key: "$limit", Value: 1}},
	}
	facet := bson.M{"data": dataPipeline, "last_item": lastItemPipeline}
	coll := c.DB(constants.DBAnalytics).Collection(collection)
	cur, err := coll.Aggregate(ctx, mongo.Pipeline{
		{{Key: "$match", Value: match}},
		{{Key: "$sort", Value: bson.M{"ts": 1}}},
		{{Key: "$facet", Value: facet}},
	}, options.Aggregate())
	if err != nil {
		return err
	}
	defer cur.Close(ctx)
	// result must be *[]struct{ Data []T `bson:"data"` } so facet doc decodes correctly (same as CVD).
	if err := cur.All(ctx, result); err != nil {
		return err
	}
	return nil
}

// BotTrackerDBRow is one document from global_trade_bot (totalBotTrade, buy, sell, delta from $d 0..3).
type BotTrackerDBRow struct {
	ID            time.Time `bson:"_id"`
	TotalBotTrade float64   `bson:"totalBotTrade,omitempty"`
	Buy           float64   `bson:"buy,omitempty"`
	Sell          float64   `bson:"sell,omitempty"`
	Delta         float64   `bson:"delta,omitempty"`
}

// GetBotTrackerData runs aggregation for global_trade_bot.
func (c *Client) GetBotTrackerData(ctx context.Context, exchange, symbol, timeframe string, dbStartDate, startTime, endTime int64) ([]BotTrackerDBRow, error) {
	groupStage := bson.M{
		"totalBotTrade": bson.M{"$sum": bson.M{"$arrayElemAt": []interface{}{"$d", 0}}},
		"buy":           bson.M{"$sum": bson.M{"$arrayElemAt": []interface{}{"$d", 1}}},
		"sell":          bson.M{"$sum": bson.M{"$arrayElemAt": []interface{}{"$d", 2}}},
		"delta":         bson.M{"$sum": bson.M{"$arrayElemAt": []interface{}{"$d", 3}}},
	}
	var out []struct {
		Data []BotTrackerDBRow `bson:"data"`
	}
	if err := c.orderflowPipeline(ctx, exchange, symbol, timeframe, dbStartDate, startTime, endTime, constants.CollectionBotTracker, groupStage, 0, &out); err != nil {
		return nil, err
	}
	if len(out) == 0 || len(out[0].Data) == 0 {
		return nil, nil
	}
	return out[0].Data, nil
}

// TOCDBRow is one document from global_transfer_of_contracts.
type TOCDBRow struct {
	ID                  time.Time `bson:"_id"`
	TransferOfContracts float64   `bson:"transferOfContracts,omitempty"`
	ParticipationRatio  float64   `bson:"participationRatio,omitempty"`
	OIDelta             float64   `bson:"oiDelta,omitempty"`
	Volume              float64   `bson:"volume,omitempty"`
}

// GetTOCData runs aggregation for global_transfer_of_contracts.
func (c *Client) GetTOCData(ctx context.Context, exchange, symbol, timeframe string, dbStartDate, startTime, endTime int64) ([]TOCDBRow, error) {
	groupStage := bson.M{
		"transferOfContracts": bson.M{"$sum": bson.M{"$arrayElemAt": []interface{}{"$d", 0}}},
		"participationRatio":  bson.M{"$sum": bson.M{"$arrayElemAt": []interface{}{"$d", 1}}},
		"oiDelta":             bson.M{"$sum": bson.M{"$arrayElemAt": []interface{}{"$d", 2}}},
		"volume":              bson.M{"$sum": bson.M{"$arrayElemAt": []interface{}{"$d", 3}}},
	}
	var out []struct {
		Data []TOCDBRow `bson:"data"`
	}
	if err := c.orderflowPipeline(ctx, exchange, symbol, timeframe, dbStartDate, startTime, endTime, constants.CollectionTOC, groupStage, 0, &out); err != nil {
		return nil, err
	}
	if len(out) == 0 || len(out[0].Data) == 0 {
		return nil, nil
	}
	return out[0].Data, nil
}

// LimitMarketOrderDBRow is one document from global_limit_market_orders (8 fields from $d 0..7).
type LimitMarketOrderDBRow struct {
	ID               time.Time `bson:"_id"`
	BuySizeUSD       float64   `bson:"buySizeUSD,omitempty"`
	SellSizeUSD      float64   `bson:"sellSizeUSD,omitempty"`
	BuyMarketCount   float64   `bson:"buyMarketCount,omitempty"`
	SellMarketCount  float64   `bson:"sellMarketCount,omitempty"`
	BuyLimitCount    float64   `bson:"buyLimitCount,omitempty"`
	SellLimitCount   float64   `bson:"sellLimitCount,omitempty"`
	BuyLimitSizeUSD  float64   `bson:"buyLimitSizeUSD,omitempty"`
	SellLimitSizeUSD float64   `bson:"sellLimitSizeUSD,omitempty"`
}

// GetLimitMarketOrderData runs aggregation for global_limit_market_orders.
// buckets: e.g. ["all"] or ["0To100","100To1k"]; sums from those document keys (same as CVD).
func (c *Client) GetLimitMarketOrderData(ctx context.Context, exchange, symbol, timeframe string, dbStartDate, startTime, endTime int64, buckets []string) ([]LimitMarketOrderDBRow, error) {
	if len(buckets) == 0 {
		buckets = []string{"all"}
	}
	addElems := make([][]interface{}, 8)
	for i := range 8 {
		addElems[i] = make([]interface{}, 0, len(buckets))
		for _, key := range buckets {
			addElems[i] = append(addElems[i], bson.M{"$ifNull": []interface{}{bson.M{"$arrayElemAt": []interface{}{"$" + key, i}}, 0}})
		}
	}
	groupStage := bson.M{
		"buySizeUSD":       bson.M{"$sum": bson.M{"$add": addElems[0]}},
		"sellSizeUSD":      bson.M{"$sum": bson.M{"$add": addElems[1]}},
		"buyMarketCount":   bson.M{"$sum": bson.M{"$add": addElems[2]}},
		"sellMarketCount":  bson.M{"$sum": bson.M{"$add": addElems[3]}},
		"buyLimitCount":    bson.M{"$sum": bson.M{"$add": addElems[4]}},
		"sellLimitCount":   bson.M{"$sum": bson.M{"$add": addElems[5]}},
		"buyLimitSizeUSD":  bson.M{"$sum": bson.M{"$add": addElems[6]}},
		"sellLimitSizeUSD": bson.M{"$sum": bson.M{"$add": addElems[7]}},
	}
	var out []struct {
		Data []LimitMarketOrderDBRow `bson:"data"`
	}
	if err := c.orderflowPipeline(ctx, exchange, symbol, timeframe, dbStartDate, startTime, endTime, constants.CollectionLimitMarketOrder, groupStage, 0, &out); err != nil {
		return nil, err
	}
	if len(out) == 0 || len(out[0].Data) == 0 {
		return nil, nil
	}
	return out[0].Data, nil
}

// SlippageDBRow is one document from global_slippage.
type SlippageDBRow struct {
	ID        time.Time `bson:"_id"`
	High      float64   `bson:"high,omitempty"`
	Total     float64   `bson:"total,omitempty"`
	SellHigh  float64   `bson:"sellhigh,omitempty"`
	SellTotal float64   `bson:"selltotal,omitempty"`
	BuyHigh   float64   `bson:"buyhigh,omitempty"`
	BuyTotal  float64   `bson:"buytotal,omitempty"`
}

// GetSlippageData runs aggregation for global_slippage.
func (c *Client) GetSlippageData(ctx context.Context, exchange, symbol, timeframe string, dbStartDate, startTime, endTime int64) ([]SlippageDBRow, error) {
	groupStage := bson.M{
		"high":      bson.M{"$max": bson.M{"$arrayElemAt": []interface{}{"$d", 0}}},
		"total":     bson.M{"$sum": bson.M{"$arrayElemAt": []interface{}{"$d", 1}}},
		"sellhigh":  bson.M{"$max": bson.M{"$arrayElemAt": []interface{}{"$d", 2}}},
		"selltotal": bson.M{"$sum": bson.M{"$arrayElemAt": []interface{}{"$d", 8}}},
		"buyhigh":   bson.M{"$max": bson.M{"$arrayElemAt": []interface{}{"$d", 4}}},
		"buytotal":  bson.M{"$sum": bson.M{"$arrayElemAt": []interface{}{"$d", 5}}},
	}
	var out []struct {
		Data []SlippageDBRow `bson:"data"`
	}
	if err := c.orderflowPipeline(ctx, exchange, symbol, timeframe, dbStartDate, startTime, endTime, constants.CollectionSlippage, groupStage, 0, &out); err != nil {
		return nil, err
	}
	if len(out) == 0 || len(out[0].Data) == 0 {
		return nil, nil
	}
	return out[0].Data, nil
}

// PreviousLevelDBRow is one document from previous_levels (pdOpen, pdHigh, pdLow, pdEq).
type PreviousLevelDBRow struct {
	ID     time.Time `bson:"_id"`
	PdOpen float64   `bson:"pdOpen,omitempty"`
	PdHigh float64   `bson:"pdHigh,omitempty"`
	PdLow  float64   `bson:"pdLow,omitempty"`
	PdEq   float64   `bson:"pdEq,omitempty"`
}

// previousLevelTypeValues returns possible metaData.type values (Python may store "day"/"pd"/"PDL" etc.).
func previousLevelTypeValues(levelType string) []interface{} {
	switch levelType {
	case constants.PreviousLevelTypeDay:
		return []interface{}{"day", "pd", "PDL"}
	case constants.PreviousLevelTypeWeek:
		return []interface{}{"week", "pw", "PWL"}
	case constants.PreviousLevelTypeMonth:
		return []interface{}{"month", "pm", "PML"}
	default:
		return []interface{}{levelType}
	}
}

// GetPreviousLevelData runs aggregation for previous_levels (1d bin, $last from $d).
// DB range matches Python: ts $gte dbStartDate, $lte endTime. For pdLevels Python sets args["startTime"] = startTime - 86400
// and uses collection_interval_in_second=86400 so end_time = endTime (no extra offset). We pass offsetSec=86400 to match.
func (c *Client) GetPreviousLevelData(ctx context.Context, exchange, symbol string, dbStartDate, startTime, endTime int64, levelType string) ([]PreviousLevelDBRow, error) {
	typeValues := previousLevelTypeValues(levelType)
	match := bson.M{
		"metaData.exchange": exchange,
		"metaData.symbol":   symbol,
		"metaData.type":     bson.M{"$in": typeValues},
		"ts":                TsRangeFromUnix(dbStartDate, startTime, endTime, 86400, 86400), // offset 86400 so $lte = endTime (Python end_time)
	}
	bin := constants.BinSize["1d"]
	groupStage := bson.M{
		"_id":    bson.M{"$dateTrunc": bson.M{"date": "$ts", "unit": bin.Unit, "binSize": bin.Size}},
		"pdOpen": bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$d", 0}}},
		"pdHigh": bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$d", 1}}},
		"pdLow":  bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$d", 2}}},
		"pdEq":   bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$d", 4}}},
	}
	dataPipeline := mongo.Pipeline{
		{{Key: "$group", Value: groupStage}},
		{{Key: "$sort", Value: bson.M{"_id": 1}}},
	}
	lastItemPipeline := mongo.Pipeline{
		{{Key: "$sort", Value: bson.M{"ts": -1}}},
		{{Key: "$limit", Value: 1}},
	}
	facet := bson.M{"data": dataPipeline, "last_item": lastItemPipeline}
	coll := c.DB(constants.DBAnalytics).Collection(constants.CollectionPreviousLevels)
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
		Data []PreviousLevelDBRow `bson:"data"`
	}
	if err := cur.All(ctx, &result); err != nil {
		return nil, err
	}
	if len(result) == 0 || len(result[0].Data) == 0 {
		return nil, nil
	}
	return result[0].Data, nil
}
