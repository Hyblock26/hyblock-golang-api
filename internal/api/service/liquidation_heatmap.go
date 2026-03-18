package service

import (
	"context"
	"fmt"
	"time"

	"bitbucket.org/hyblock/go-api/internal/catalog"
	"bitbucket.org/hyblock/go-api/internal/data"
	"bitbucket.org/hyblock/go-api/internal/store/mongo"
	redisstore "bitbucket.org/hyblock/go-api/internal/store/redis"
	"bitbucket.org/hyblock/go-api/pkg/constants"
	"bitbucket.org/hyblock/go-api/pkg/transform"
)

// LiquidationHeatmapParams holds validated query params for /liquidation-heatmap (single exchange).
type LiquidationHeatmapParams struct {
	Coin      string
	Exchanges []string
	Lookback  string
	Leverage  string
	Ohlcgraph string
	Scaling   string
	Timestamp time.Time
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
	fmt.Println("params===============>>", params)
	var final []data.LiquidationHeatmapRow

	timeframe := constants.LookbackMapper[params.Lookback]
	timestamp := params.Timestamp
	// endTime := time.Unix(timestamp, 0).UTC()
	endTime := timestamp
	startTime := constants.FindStartTime(endTime, map[string]string{"lookback": params.Lookback})
	interval := constants.Intervals[timeframe]
	for _, exchange := range params.Exchanges {

		symbol := catalog.GetSymbol(exchange, params.Coin)
		redisData, err := s.redis.GetLiquidationHeatmapData(
			ctx,
			exchange,
			symbol,
			timeframe,
			startTime.Unix(),
			endTime.Unix(),
		)
		if err != nil {
			return nil, err
		}
		dbStart := data.FindFirstMissingDateLiquidationHeatmap(
			redisData,
			startTime.Unix(),
			endTime.Unix(),
			int64(interval),
		)
		var dbData []data.LiquidationHeatmapRow

		if dbStart != nil {

			dbRaw, err := s.mongo.GetLiquidationHeatmapData(
				ctx,
				exchange,
				symbol,
				timeframe,
				*dbStart,
				startTime.Unix(),
				endTime.Unix(),
			)

			if err != nil {
				return nil, err
			}

			dbData = liquidationHeatmapDBToRows(dbRaw)
		}

		merged := data.MergeLiquidationHeatmap(redisData, dbData)

		filled := data.FillMissingLiquidationHeatmapCandles(
			merged,
			startTime.Unix(),
			endTime.Unix(),
			int64(interval),
		)

		final = append(final, filled...)
	}
	return final, nil
}

// GetBucketSize calculates / persists the bucket size for a given coin/lookback.
func (s *LiquidationHeatmapService) GetBucketSize(
	ctx context.Context,
	params LiquidationHeatmapParams,
	backendConfig *catalog.BackendConfig,
	highOfHigh float64,
	lowestOfLow float64,
	floatLength int,
) float64 {
	return transform.GetBucketSizes(ctx, map[string]string{"coin": params.Coin, "lookback": params.Lookback}, backendConfig, highOfHigh, lowestOfLow, floatLength, s.mongo)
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
