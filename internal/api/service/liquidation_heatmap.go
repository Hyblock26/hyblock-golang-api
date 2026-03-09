package service

import (
	"context"
	"time"

	"bitbucket.org/hyblock/go-api/internal/catalog"
	"bitbucket.org/hyblock/go-api/internal/data"
	"bitbucket.org/hyblock/go-api/internal/store/mongo"
	redisstore "bitbucket.org/hyblock/go-api/internal/store/redis"
	"bitbucket.org/hyblock/go-api/pkg/constants"
)

// LiquidationHeatmapParams holds validated query params for /liquidation-heatmap (single exchange).
type LiquidationHeatmapParams struct {
	Coin      string
	Exchange  string
	Lookback  string
	Leverage  string
	Ohlcgraph string
	Scaling   string
	Timestamp int
}

// LiquidationHeatmapService implements liquidation heatmap data retrieval.
type LiquidationHeatmapService struct {
	mongo *mongo.Client
	redis *redisstore.Client
}

// NewLiquidationHeatmapService creates the service with injected stores.
func NewLiquidationHeatmapService(mongo *mongo.Client, redis *redisstore.Client) *LiquidationHeatmapService {
	return &LiquidationHeatmapService{mongo: mongo, redis: redis}
}

// Get returns liquidation heatmap data for the single exchange.
func (s *LiquidationHeatmapService) Get(ctx context.Context, params LiquidationHeatmapParams) ([]data.LiquidationHeatmapRow, error) {
	symbol := catalog.GetSymbol(params.Exchange, params.Coin)
	timeframe := constants.LookbackMapper[params.Lookback]
	timestamp := int64(params.Timestamp)
	endTime := time.Unix(timestamp, 0).UTC()
	startTime := constants.FindStartTime(endTime, map[string]string{"lookback": params.Lookback})

	redisData, err := s.redis.GetLiquidationHeatmapData(ctx, params.Exchange, symbol, timeframe, startTime, endTime)
	if err != nil {
		return nil, err
	}
	dbStart := data.FindFirstMissingDateLiquidationHeatmap(redisData, startTime, endTime, params.Interval)
	var dbData []data.LiquidationHeatmapRow
	if dbStart != nil {
		dbRaw, err := s.mongo.GetLiquidationHeatmapData(ctx, params.Exchange, symbol, params.Timeframe, *dbStart, startTime, endTime)
		if err != nil {
			return nil, err
		}
		dbData = liquidationHeatmapDBToRows(dbRaw)
	}
	m := data.MergeLiquidationHeatmap(redisData, dbData)
	merged := data.FillMissingTradeCandles(m, params.StartTime, params.EndTime, params.Interval)
	merged = ApplyLimitAndSort(merged, params.Sort, params.Limit)

	return merged, nil
}

func liquidationHeatmapDBToRows(rows []mongo.LiquidationHeatmapDBRow) []data.LiquidationHeatmapRow {
	out := make([]data.LiquidationHeatmapRow, len(rows))
	for i, r := range rows {
		o, h, l, c, bv, sv := r.Open, r.High, r.Low, r.Close, r.BuyVolume, r.SellVolume
		out[i] = data.LiquidationHeatmapRow{
			OpenDate:   r.ID.Unix(),
			Open:       &o,
			High:       &h,
			Low:        &l,
			Close:      &c,
			BuyVolume:  &bv,
			SellVolume: &sv,
		}
	}
	return out
}
