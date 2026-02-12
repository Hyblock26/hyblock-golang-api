package mongo

import (
	"context"
	"time"

	"bitbucket.org/hyblock/go-api/pkg/constants"
	"go.mongodb.org/mongo-driver/bson"
)

// TopTraderDBRow is one document from top_traders_ls_acc or top_traders_ls_pos (longAccountPct, shortAccountPct, longShortRatio from $d 0,1,2).
type TopTraderDBRow struct {
	ID              time.Time `bson:"_id"`
	LongAccountPct  float64            `bson:"longAccountPct,omitempty"`
	ShortAccountPct float64            `bson:"shortAccountPct,omitempty"`
	LongShortRatio  float64            `bson:"longShortRatio,omitempty"`
}

// GetTopTraderData runs aggregation for top_traders_ls_acc or top_traders_ls_pos.
func (c *Client) GetTopTraderData(ctx context.Context, exchange, symbol, timeframe string, dbStartDate, startTime, endTime int64, collection string) ([]TopTraderDBRow, error) {
	groupStage := bson.M{
		"longAccountPct":  bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$d", 0}}},
		"shortAccountPct": bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$d", 1}}},
		"longShortRatio":  bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$d", 2}}},
	}
	var result []TopTraderDBRow
	if err := c.orderflowPipeline(ctx, exchange, symbol, timeframe, dbStartDate, startTime, endTime, collection, groupStage, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GlobalAccountsDBRow is one document from global_long_short (same shape as TopTraderDBRow).
type GlobalAccountsDBRow struct {
	ID              time.Time `bson:"_id"`
	LongAccountPct  float64            `bson:"longAccountPct,omitempty"`
	ShortAccountPct float64            `bson:"shortAccountPct,omitempty"`
	LongShortRatio  float64            `bson:"longShortRatio,omitempty"`
}

// GetGlobalAccountsData runs aggregation for global_long_short.
func (c *Client) GetGlobalAccountsData(ctx context.Context, exchange, symbol, timeframe string, dbStartDate, startTime, endTime int64) ([]GlobalAccountsDBRow, error) {
	groupStage := bson.M{
		"longAccountPct":  bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$d", 0}}},
		"shortAccountPct": bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$d", 1}}},
		"longShortRatio":  bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$d", 2}}},
	}
	var result []GlobalAccountsDBRow
	if err := c.orderflowPipeline(ctx, exchange, symbol, timeframe, dbStartDate, startTime, endTime, constants.CollectionGlobalLongShort, groupStage, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// NetLongShortDBRow is one document from global_net_long_short (netLongs, netShorts from $d 0,1 $sum).
type NetLongShortDBRow struct {
	ID        time.Time `bson:"_id"`
	NetLongs  float64            `bson:"netLongs,omitempty"`
	NetShorts float64            `bson:"netShorts,omitempty"`
}

// GetNetLongShortData runs aggregation for global_net_long_short.
func (c *Client) GetNetLongShortData(ctx context.Context, exchange, symbol, timeframe string, dbStartDate, startTime, endTime int64) ([]NetLongShortDBRow, error) {
	groupStage := bson.M{
		"netLongs":  bson.M{"$sum": bson.M{"$arrayElemAt": []interface{}{"$d", 0}}},
		"netShorts": bson.M{"$sum": bson.M{"$arrayElemAt": []interface{}{"$d", 1}}},
	}
	var result []NetLongShortDBRow
	if err := c.orderflowPipeline(ctx, exchange, symbol, timeframe, dbStartDate, startTime, endTime, constants.CollectionGlobalNetLongShort, groupStage, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// TrueRetailDBRow is one document from true_retail (longAccountPct, shortAccountPct from $d 0,1).
type TrueRetailDBRow struct {
	ID              time.Time `bson:"_id"`
	LongAccountPct  float64            `bson:"longAccountPct,omitempty"`
	ShortAccountPct float64            `bson:"shortAccountPct,omitempty"`
}

// GetTrueRetailData runs aggregation for true_retail.
func (c *Client) GetTrueRetailData(ctx context.Context, exchange, symbol, timeframe string, dbStartDate, startTime, endTime int64) ([]TrueRetailDBRow, error) {
	groupStage := bson.M{
		"longAccountPct":  bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$d", 0}}},
		"shortAccountPct": bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$d", 1}}},
	}
	var result []TrueRetailDBRow
	if err := c.orderflowPipeline(ctx, exchange, symbol, timeframe, dbStartDate, startTime, endTime, constants.CollectionTrueRetail, groupStage, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// WhaleRetailDBRow is one document from retail_vs_whale (rwValue from $d 0).
type WhaleRetailDBRow struct {
	ID      time.Time `bson:"_id"`
	RWValue float64            `bson:"rwValue,omitempty"`
}

// GetWhaleRetailData runs aggregation for retail_vs_whale.
func (c *Client) GetWhaleRetailData(ctx context.Context, exchange, symbol, timeframe string, dbStartDate, startTime, endTime int64) ([]WhaleRetailDBRow, error) {
	groupStage := bson.M{
		"rwValue": bson.M{"$last": bson.M{"$arrayElemAt": []interface{}{"$d", 0}}},
	}
	var result []WhaleRetailDBRow
	if err := c.orderflowPipeline(ctx, exchange, symbol, timeframe, dbStartDate, startTime, endTime, constants.CollectionWhaleRetail, groupStage, &result); err != nil {
		return nil, err
	}
	return result, nil
}
