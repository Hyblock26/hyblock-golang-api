package service

import (
	"context"
	"sort"

	"bitbucket.org/hyblock/go-api/internal/catalog"
	"bitbucket.org/hyblock/go-api/internal/data"
	"bitbucket.org/hyblock/go-api/internal/store/mongo"
	redisstore "bitbucket.org/hyblock/go-api/internal/store/redis"
	"bitbucket.org/hyblock/go-api/pkg/constants"
)

// MarginLendingRatioService implements MarginLendingRatio (candlestick marginLendingRatio) from margin_lending_ratio collection.
type MarginLendingRatioService struct {
	mongo *mongo.Client
	redis *redisstore.Client
}

// NewMarginLendingRatioService creates the service with injected stores.
func NewMarginLendingRatioService(mongo *mongo.Client, redis *redisstore.Client) *MarginLendingRatioService {
	return &MarginLendingRatioService{mongo: mongo, redis: redis}
}

// Get returns MarginLendingRatio (marginLendingRatio) for the single exchange.
func (s *MarginLendingRatioService) Get(ctx context.Context, params IndicatorQueryParams) ([]data.MarginLendingRatioRow, error) {
	if len(params.Exchanges) == 0 {
		return nil, nil
	}
	exchange := params.Exchanges[0]
	symbol := catalog.GetSymbol(exchange, params.Coin)
	redisData, err := getMarginLendingRatioRedisRows(ctx, s.redis, exchange, symbol, params.Timeframe, params.StartTime.Unix(), params.EndTime.Unix())
	if err != nil {
		return nil, err
	}
	// Data is stored at 1-min interval (Python: collection_interval_in_second = 60).
	dbStart := data.FindFirstMissingDateMarginLendingRatio(redisData, params.StartTime.Unix(), params.EndTime.Unix(), int64(params.Interval.Seconds()))
	var dbData []data.MarginLendingRatioRow
	if dbStart != nil {
		dbRaw, err := s.mongo.GetMarginLendingRatioData(ctx, exchange, symbol, params.Timeframe, *dbStart, params.StartTime.Unix(), params.EndTime.Unix())
		if err != nil {
			return nil, err
		}
		dbData = MarginLendingRatioDBToRows(dbRaw)
	}
	mergedData := data.MergeMarginLendingRatio(redisData, dbData)
	merged := data.FillMissingMergeMarginLendingRatioCandles(mergedData, params.StartTime.Unix(), params.EndTime.Unix(), int64(params.Interval.Seconds()))
	if len(merged) > params.Limit {
		merged = merged[len(merged)-params.Limit:]
	}
	if params.AdvanceFilter == constants.AdvanceFilterNormalize && len(merged) > 0 {
		merged = normalizeMarginLendingRatio(merged)
	}
	return merged, nil
}

func normalizeMarginLendingRatio(rows []data.MarginLendingRatioRow) []data.MarginLendingRatioRow {
	if len(rows) == 0 {
		return rows
	}
	minMLR, maxMLR := data.Float64Val(rows[0].MarginLendingRatio), data.Float64Val(rows[0].MarginLendingRatio)
	for _, r := range rows[1:] {
		v := data.Float64Val(r.MarginLendingRatio)
		if v < minMLR {
			minMLR = v
		}
		if v > maxMLR {
			maxMLR = v
		}
	}
	spanMLR := maxMLR - minMLR
	out := make([]data.MarginLendingRatioRow, len(rows))
	for i, r := range rows {
		out[i] = data.MarginLendingRatioRow{OpenDate: r.OpenDate}
		mlr := data.Float64Val(r.MarginLendingRatio)
		if spanMLR != 0 {
			v := (mlr - minMLR) / spanMLR * 100
			out[i].MarginLendingRatio = &v
		} else {
			out[i].MarginLendingRatio = data.Float64Ptr(0)
		}
	}
	return out
}

func getMarginLendingRatioRedisRows(ctx context.Context, redis *redisstore.Client, exchange, symbol, timeframe string, startTime, endTime int64) ([]data.MarginLendingRatioRow, error) {
	rows, err := redis.GetMarginLendingRatioData(ctx, exchange, symbol, timeframe, startTime, endTime)
	if err != nil {
		return nil, err
	}
	return MarginLendingRatioRedisToRows(rows), nil
}

func MarginLendingRatioRedisToRows(rows []redisstore.MarginLendingRatioRowData) []data.MarginLendingRatioRow {
	out := make([]data.MarginLendingRatioRow, len(rows))
	for i, r := range rows {
		mlr := r.MarginLendingRatio
		out[i] = data.MarginLendingRatioRow{OpenDate: r.OpenDate, MarginLendingRatio: &mlr}
	}
	return out
}

func MarginLendingRatioDBToRows(rows []mongo.MarginLendingRatioDBRow) []data.MarginLendingRatioRow {
	out := make([]data.MarginLendingRatioRow, len(rows))
	for i, r := range rows {
		mlr := r.MarginLendingRatio
		out[i] = data.MarginLendingRatioRow{OpenDate: r.ID.Unix(), MarginLendingRatio: &mlr}
	}
	return out
}

// FearAndGreedParams holds validated query params for /fearAndGreed (no exchange, no symbol).
type FearAndGreedParams struct {
	StartTime     int64
	EndTime       int64
	Interval      int64
	Timeframe     string
	Limit         int
	Sort          string // asc | desc
	AdvanceFilter string // none | normalize
}

// FearAndGreedService implements FearAndGreed (candlestick fearAndGreed) from fear_greed collection.
type FearAndGreedService struct {
	mongo *mongo.Client
	redis *redisstore.Client
}

// NewFearAndGreedServiceService creates the service with injected stores.
func NewFearAndGreedService(mongo *mongo.Client, redis *redisstore.Client) *FearAndGreedService {
	return &FearAndGreedService{mongo: mongo, redis: redis}
}

// Get returns FearAndGreed (marginLendingRatio) for the no exchange no symbol.
func (s *FearAndGreedService) Get(ctx context.Context, params FearAndGreedParams) ([]data.FearAndGreedRow, error) {
	exchange := "bitmex"
	symbol := "btc"
	redisData, err := getFearAndGreedRedisRows(ctx, s.redis, exchange, symbol, params.Timeframe, params.StartTime, params.EndTime)
	if err != nil {
		return nil, err
	}
	// Data is stored at 1-min interval (Python: collection_interval_in_second = 60).
	dbStart := data.FindFirstMissingDateFearAndGreed(redisData, params.StartTime, params.EndTime, params.Interval)
	var dbData []data.FearAndGreedRow
	if dbStart != nil {
		dbRaw, err := s.mongo.GetFearAndGreedDBRowData(ctx, params.Timeframe, *dbStart, params.StartTime, params.EndTime)
		if err != nil {
			return nil, err
		}
		dbData = FearAndGreedDBToRows(dbRaw)
	}
	mergedData := data.MergeFearAndGreed(redisData, dbData)
	merged := data.FillMissingMergeFearAndGreedCandles(mergedData, params.StartTime, params.EndTime, params.Interval)
	if len(merged) > params.Limit {
		merged = merged[len(merged)-params.Limit:]
	}
	if params.AdvanceFilter == constants.AdvanceFilterNormalize && len(merged) > 0 {
		merged = normalizeFearAndGreed(merged)
	}
	return merged, nil
}

func getFearAndGreedRedisRows(ctx context.Context, redis *redisstore.Client, exchange, symbol, timeframe string, startTime, endTime int64) ([]data.FearAndGreedRow, error) {
	rows, err := redis.GetFearAndGreedData(ctx, exchange, symbol, timeframe, startTime, endTime)
	if err != nil {
		return nil, err
	}
	return FearAndGreedRedisToRows(rows), nil
}

func FearAndGreedRedisToRows(rows []redisstore.FearAndGreedDataRowData) []data.FearAndGreedRow {
	out := make([]data.FearAndGreedRow, len(rows))
	for i, r := range rows {
		feargreed := r.FearAndGreed
		out[i] = data.FearAndGreedRow{OpenDate: r.OpenDate, FearAndGreed: &feargreed}
	}
	return out
}

func normalizeFearAndGreed(rows []data.FearAndGreedRow) []data.FearAndGreedRow {
	if len(rows) == 0 {
		return rows
	}
	minMLR, maxMLR := data.Float64Val(rows[0].FearAndGreed), data.Float64Val(rows[0].FearAndGreed)
	for _, r := range rows[1:] {
		v := data.Float64Val(r.FearAndGreed)
		if v < minMLR {
			minMLR = v
		}
		if v > maxMLR {
			maxMLR = v
		}
	}
	spanMLR := maxMLR - minMLR
	out := make([]data.FearAndGreedRow, len(rows))
	for i, r := range rows {
		out[i] = data.FearAndGreedRow{OpenDate: r.OpenDate}
		mlr := data.Float64Val(r.FearAndGreed)
		if spanMLR != 0 {
			v := (mlr - minMLR) / spanMLR * 100
			out[i].FearAndGreed = &v
		} else {
			out[i].FearAndGreed = data.Float64Ptr(0)
		}
	}
	return out
}

func FearAndGreedDBToRows(rows []mongo.FearAndGreedDBRow) []data.FearAndGreedRow {
	out := make([]data.FearAndGreedRow, len(rows))
	for i, r := range rows {
		feargreed := r.FearAndGreed
		out[i] = data.FearAndGreedRow{OpenDate: r.ID.Unix(), FearAndGreed: &feargreed}
	}
	return out
}

// UserBotRatioParams holds validated query params for /userBotRatio (no exchange, no symbol).
type UserBotRatioParams struct {
	StartTime     int64
	EndTime       int64
	Interval      int64
	Timeframe     string
	Limit         int
	Sort          string // asc | desc
	AdvanceFilter string // none | normalize
}

// UserBotRatioService implements UserBotRatio (candlestick userBotRatio) from user_bot_ratio collection.
type UserBotRatioService struct {
	mongo *mongo.Client
	redis *redisstore.Client
}

// NewUserBotRatioService creates the service with injected stores.
func NewUserBotRatioService(mongo *mongo.Client, redis *redisstore.Client) *UserBotRatioService {
	return &UserBotRatioService{mongo: mongo, redis: redis}
}

// Get returns UserBotRatio (userBotRatio) for the no exchange no symbol.
func (s *UserBotRatioService) Get(ctx context.Context, params UserBotRatioParams) ([]data.UserBotRatioRow, error) {
	exchange := "bitmex"
	symbol := "btc"
	redisData, err := getUserBotRatioRedisRows(ctx, s.redis, exchange, symbol, params.Timeframe, params.StartTime, params.EndTime)
	if err != nil {
		return nil, err
	}
	// Data is stored at 1-min interval (Python: collection_interval_in_second = 60).
	dbStart := data.FindFirstMissingDateUserBotRatio(redisData, params.StartTime, params.EndTime, params.Interval)
	var dbData []data.UserBotRatioRow
	if dbStart != nil {
		dbRaw, err := s.mongo.GetUserBotRatioDBRowData(ctx, params.Timeframe, *dbStart, params.StartTime, params.EndTime)
		if err != nil {
			return nil, err
		}
		dbData = UserBotRatioDBToRows(dbRaw)
	}
	mergedData := data.MergeUserBotRatio(redisData, dbData)
	merged := data.FillMissingMergeUserBotRatioCandles(mergedData, params.StartTime, params.EndTime, params.Interval)
	if len(merged) > params.Limit {
		merged = merged[len(merged)-params.Limit:]
	}
	if params.AdvanceFilter == constants.AdvanceFilterNormalize && len(merged) > 0 {
		merged = normalizeUserBotRatio(merged)
	}
	return merged, nil
}

func getUserBotRatioRedisRows(ctx context.Context, redis *redisstore.Client, exchange, symbol, timeframe string, startTime, endTime int64) ([]data.UserBotRatioRow, error) {
	rows, err := redis.GetUserBotRatioData(ctx, exchange, symbol, timeframe, startTime, endTime)
	if err != nil {
		return nil, err
	}
	return UserBotRatioRedisToRows(rows), nil
}

func UserBotRatioRedisToRows(rows []redisstore.UserBotRatioDataRowData) []data.UserBotRatioRow {
	out := make([]data.UserBotRatioRow, len(rows))
	for i, r := range rows {
		users := r.Users
		bots := r.Bots
		ubRatio := r.UbRatio
		out[i] = data.UserBotRatioRow{OpenDate: r.OpenDate, Users: &users, Bots: &bots, UbRatio: &ubRatio}
	}
	return out
}

func normalizeUserBotRatio(rows []data.UserBotRatioRow) []data.UserBotRatioRow {
	if len(rows) == 0 {
		return rows
	}
	minUsers, maxUsers := data.Float64Val(rows[0].Users), data.Float64Val(rows[0].Users)
	for _, r := range rows[1:] {
		v := data.Float64Val(r.Users)
		if v < minUsers {
			minUsers = v
		}
		if v > maxUsers {
			maxUsers = v
		}
	}
	minBots, maxBots := data.Float64Val(rows[0].Bots), data.Float64Val(rows[0].Bots)
	for _, r := range rows[1:] {
		v := data.Float64Val(r.Bots)
		if v < minBots {
			minBots = v
		}
		if v > maxBots {
			maxBots = v
		}
	}
	minUbRatio, maxUbRatio := data.Float64Val(rows[0].UbRatio), data.Float64Val(rows[0].UbRatio)
	for _, r := range rows[1:] {
		v := data.Float64Val(r.UbRatio)
		if v < minUbRatio {
			minUbRatio = v
		}
		if v > maxUbRatio {
			maxUbRatio = v
		}
	}
	spanUsers := maxUsers - minUsers
	spanBots := maxBots - minBots
	spanUbRatio := maxUbRatio - minUbRatio
	out := make([]data.UserBotRatioRow, len(rows))
	for i, r := range rows {
		out[i] = data.UserBotRatioRow{OpenDate: r.OpenDate}
		users := data.Float64Val(r.Users)
		if spanUsers != 0 {
			v := (users - minUsers) / spanUsers * 100
			out[i].Users = &v
		} else {
			out[i].Users = data.Float64Ptr(0)
		}
		bots := data.Float64Val(r.Bots)
		if spanBots != 0 {
			v := (bots - minBots) / spanBots * 100
			out[i].Bots = &v
		} else {
			out[i].Bots = data.Float64Ptr(0)
		}
		ubRatio := data.Float64Val(r.UbRatio)
		if spanUbRatio != 0 {
			v := (ubRatio - minUbRatio) / spanUbRatio * 100
			out[i].UbRatio = &v
		} else {
			out[i].UbRatio = data.Float64Ptr(0)
		}
	}
	return out
}

func UserBotRatioDBToRows(rows []mongo.UserBotRatioDBRow) []data.UserBotRatioRow {
	out := make([]data.UserBotRatioRow, len(rows))
	for i, r := range rows {
		users := r.Users
		bots := r.Bots
		ubRatio := r.UbRatio
		out[i] = data.UserBotRatioRow{OpenDate: r.ID.Unix(), Users: &users, Bots: &bots, UbRatio: &ubRatio}
	}
	return out
}

// StableCoinPremiumParams holds validated query params for /stablecoinPremiumP2P (no exchange, no symbol).
type StableCoinPremiumParams struct {
	StartTime     int64
	EndTime       int64
	Interval      int64
	Timeframe     string
	Limit         int
	Sort          string // asc | desc
	AdvanceFilter string // none | normalize
}

// StableCoinPremiumService implements StableCoinPremium (candlestick stablecoinPremiumP2P) from p2p_premium collection.
type StableCoinPremiumService struct {
	mongo *mongo.Client
	redis *redisstore.Client
}

// NewStableCoinPremiumService creates the service with injected stores.
func NewStableCoinPremiumService(mongo *mongo.Client, redis *redisstore.Client) *StableCoinPremiumService {
	return &StableCoinPremiumService{mongo: mongo, redis: redis}
}

// Get returns StableCoinPremium (stablecoinPremiumP2P) for the no exchange no symbol.
func (s *StableCoinPremiumService) Get(ctx context.Context, params StableCoinPremiumParams) ([]data.StableCoinPremiumRow, error) {
	exchange := "bitmex"
	symbol := "btc"
	redisData, err := getStableCoinPremiumRedisRows(ctx, s.redis, exchange, symbol, params.Timeframe, params.StartTime, params.EndTime)
	if err != nil {
		return nil, err
	}
	// Data is stored at 1-min interval (Python: collection_interval_in_second = 60).
	dbStart := data.FindFirstMissingDateStableCoinPremium(redisData, params.StartTime, params.EndTime, params.Interval)
	var dbData []data.StableCoinPremiumRow
	if dbStart != nil {
		dbRaw, err := s.mongo.GetStableCoinPremiumDBRowData(ctx, params.Timeframe, *dbStart, params.StartTime, params.EndTime)
		if err != nil {
			return nil, err
		}
		dbData = StableCoinPremiumDBToRows(dbRaw)
	}
	mergedData := data.MergeStableCoinPremium(redisData, dbData)
	merged := data.FillMissingMergeStableCoinPremiumCandles(mergedData, params.StartTime, params.EndTime, params.Interval)
	if len(merged) > params.Limit {
		merged = merged[len(merged)-params.Limit:]
	}
	if params.AdvanceFilter == constants.AdvanceFilterNormalize && len(merged) > 0 {
		merged = normalizeStableCoinPremium(merged)
	}
	return merged, nil
}

func getStableCoinPremiumRedisRows(ctx context.Context, redis *redisstore.Client, exchange, symbol, timeframe string, startTime, endTime int64) ([]data.StableCoinPremiumRow, error) {
	rows, err := redis.GetStableCoinPremiumData(ctx, exchange, symbol, timeframe, startTime, endTime)
	if err != nil {
		return nil, err
	}
	return StableCoinPremiumRedisToRows(rows), nil
}

func StableCoinPremiumRedisToRows(rows []redisstore.StableCoinPremiumRowData) []data.StableCoinPremiumRow {
	out := make([]data.StableCoinPremiumRow, len(rows))
	for i, r := range rows {
		usdcPremium := r.UsdcPremium
		usdtPremium := r.UsdtPremium
		out[i] = data.StableCoinPremiumRow{OpenDate: r.OpenDate, UsdcPremium: &usdcPremium, UsdtPremium: &usdtPremium}
	}
	return out
}

func normalizeStableCoinPremium(rows []data.StableCoinPremiumRow) []data.StableCoinPremiumRow {
	if len(rows) == 0 {
		return rows
	}
	minUsdcPremium, maxUsdcPremium := data.Float64Val(rows[0].UsdcPremium), data.Float64Val(rows[0].UsdcPremium)
	for _, r := range rows[1:] {
		v := data.Float64Val(r.UsdcPremium)
		if v < minUsdcPremium {
			minUsdcPremium = v
		}
		if v > maxUsdcPremium {
			maxUsdcPremium = v
		}
	}
	minUsdtPremium, maxUsdtPremium := data.Float64Val(rows[0].UsdtPremium), data.Float64Val(rows[0].UsdtPremium)
	for _, r := range rows[1:] {
		v := data.Float64Val(r.UsdtPremium)
		if v < minUsdtPremium {
			minUsdtPremium = v
		}
		if v > maxUsdtPremium {
			maxUsdtPremium = v
		}
	}
	spanUsdcPremium := maxUsdcPremium - minUsdcPremium
	spanUsdtPremium := maxUsdtPremium - minUsdtPremium
	out := make([]data.StableCoinPremiumRow, len(rows))
	for i, r := range rows {
		out[i] = data.StableCoinPremiumRow{OpenDate: r.OpenDate}
		usdcPremium := data.Float64Val(r.UsdcPremium)
		if spanUsdcPremium != 0 {
			v := (usdcPremium - minUsdcPremium) / spanUsdcPremium * 100
			out[i].UsdcPremium = &v
		} else {
			out[i].UsdcPremium = data.Float64Ptr(0)
		}
		usdtPremium := data.Float64Val(r.UsdtPremium)
		if spanUsdtPremium != 0 {
			v := (usdtPremium - minUsdtPremium) / spanUsdtPremium * 100
			out[i].UsdtPremium = &v
		} else {
			out[i].UsdtPremium = data.Float64Ptr(0)
		}
	}
	return out
}

func StableCoinPremiumDBToRows(rows []mongo.StableCoinPremiumDBRow) []data.StableCoinPremiumRow {
	out := make([]data.StableCoinPremiumRow, len(rows))
	for i, r := range rows {
		usdcPremium := r.UsdcPremium
		usdtPremium := r.UsdtPremium
		out[i] = data.StableCoinPremiumRow{OpenDate: r.ID.Unix(), UsdcPremium: &usdcPremium, UsdtPremium: &usdtPremium}
	}
	return out
}

type LeaderboardParams struct {
	StartTime     int64
	EndTime       int64
	Interval      int64
	Timeframe     string
	Limit         int
	Sort          string // asc | desc
	AdvanceFilter string // none | normalize
	User          string
}
type LeaderboardService struct {
	mongo           *mongo.Client
	redis           *redisstore.Client
	leaderboardType string
}

// NewLeaderboardService creates the service with injected stores.
func NewLeaderboardService(mongo *mongo.Client, redis *redisstore.Client, leaderboardType string) *LeaderboardService {
	return &LeaderboardService{mongo: mongo, redis: redis, leaderboardType: leaderboardType}
}

// Get returns StableCoinPremium (stablecoinPremiumP2P) for the no exchange no symbol.
func (s *LeaderboardService) Get(ctx context.Context, params LeaderboardParams) ([]data.LeaderboardRow, error) {
	exchange := "bitmex"
	symbol := "btc"
	redisData, err := getLeaderboardRedisRows(ctx, s.redis, exchange, symbol, params.Timeframe, params.StartTime, params.EndTime)
	if err != nil {
		return nil, err
	}
	// Data is stored at 1-min interval (Python: collection_interval_in_second = 60).
	dbStart := data.FindFirstMissingDateLeaderboard(redisData, params.StartTime, params.EndTime, params.Interval)
	var dbData []data.LeaderboardRow
	if dbStart != nil {

		dbRaw, err := s.mongo.GetLeaderboardDBRowData(ctx, params.Timeframe, *dbStart, params.StartTime, params.EndTime, s.leaderboardType, params.User)
		if err != nil {
			return nil, err
		}
		dbData = LeaderboardDBToRows(dbRaw)
	}
	mergedData := data.MergeLeaderboard(redisData, dbData)
	merged := data.FillMissingMergeLeaderboardCandles(mergedData, params.StartTime, params.EndTime, params.Interval)
	if len(merged) > params.Limit {
		merged = merged[len(merged)-params.Limit:]
	}
	if params.AdvanceFilter == constants.AdvanceFilterNormalize && len(merged) > 0 {
		merged = normalizeLeaderboard(merged)
	}
	return merged, nil
}

func getLeaderboardRedisRows(ctx context.Context, redis *redisstore.Client, exchange, symbol, timeframe string, startTime, endTime int64) ([]data.LeaderboardRow, error) {
	rows, err := redis.GetLeaderboardData(ctx, exchange, symbol, timeframe, startTime, endTime)
	if err != nil {
		return nil, err
	}
	return LeaderboardRedisToRows(rows), nil
}

func LeaderboardRedisToRows(rows []redisstore.LeaderboardRowData) []data.LeaderboardRow {
	out := make([]data.LeaderboardRow, len(rows))
	for i, r := range rows {
		total := r.Total
		out[i] = data.LeaderboardRow{OpenDate: r.OpenDate, Total: &total}
	}
	return out
}

func normalizeLeaderboard(rows []data.LeaderboardRow) []data.LeaderboardRow {
	if len(rows) == 0 {
		return rows
	}
	minTotal, maxTotal := data.Float64Val(rows[0].Total), data.Float64Val(rows[0].Total)
	for _, r := range rows[1:] {
		v := data.Float64Val(r.Total)
		if v < minTotal {
			minTotal = v
		}
		if v > maxTotal {
			maxTotal = v
		}
	}
	spanTotal := maxTotal - minTotal
	out := make([]data.LeaderboardRow, len(rows))
	for i, r := range rows {
		out[i] = data.LeaderboardRow{OpenDate: r.OpenDate}
		total := data.Float64Val(r.Total)
		if spanTotal != 0 {
			v := (total - minTotal) / spanTotal * 100
			out[i].Total = &v
		} else {
			out[i].Total = data.Float64Ptr(0)
		}
	}
	return out
}

func LeaderboardDBToRows(rows []mongo.LeaderboardDBRow) []data.LeaderboardRow {
	out := make([]data.LeaderboardRow, len(rows))
	for i, r := range rows {
		total := r.Total
		out[i] = data.LeaderboardRow{OpenDate: r.ID.Unix(), Total: &total}
	}
	return out
}

type WbtcParams struct {
	StartTime     int64
	EndTime       int64
	Interval      int64
	Timeframe     string
	Limit         int
	Sort          string // asc | desc
	AdvanceFilter string // none | normalize
	Member        string
}
type WbtcParamsService struct {
	mongo *mongo.Client
	redis *redisstore.Client
}

// NewWbtcMintBurnService creates the service with injected stores.
func NewWbtcMintBurnService(mongo *mongo.Client, redis *redisstore.Client) *WbtcParamsService {
	return &WbtcParamsService{mongo: mongo, redis: redis}
}

// Get returns StableCoinPremium (stablecoinPremiumP2P) for the no exchange no symbol.
func (s *WbtcParamsService) Get(ctx context.Context, params WbtcParams) ([]data.WbtcRow, error) {
	exchange := "bitmex"
	symbol := "btc"
	redisData, err := getWbtcRedisRows(ctx, s.redis, exchange, symbol, params.Timeframe, params.StartTime, params.EndTime)
	if err != nil {
		return nil, err
	}
	// Data is stored at 1-min interval (Python: collection_interval_in_second = 60).
	dbStart := data.FindFirstMissingDateWbtc(redisData, params.StartTime, params.EndTime, params.Interval)
	var dbData []data.WbtcRow
	if dbStart != nil {

		dbRaw, err := s.mongo.GetWbtcMintBurnDBRowData(ctx, params.Timeframe, *dbStart, params.StartTime, params.EndTime, params.Member)
		if err != nil {
			return nil, err
		}
		dbData = WbtcDBToRows(dbRaw)
	}
	mergedData := data.MergeWbtc(redisData, dbData)
	merged := data.FillMissingMergeWbtcCandles(mergedData, params.StartTime, params.EndTime, params.Interval)
	if len(merged) > params.Limit {
		merged = merged[len(merged)-params.Limit:]
	}
	if params.AdvanceFilter == constants.AdvanceFilterNormalize && len(merged) > 0 {
		merged = normalizeWbtc(merged)
	}
	return merged, nil
}

func getWbtcRedisRows(ctx context.Context, redis *redisstore.Client, exchange, symbol, timeframe string, startTime, endTime int64) ([]data.WbtcRow, error) {
	rows, err := redis.GetWbtcData(ctx, exchange, symbol, timeframe, startTime, endTime)
	if err != nil {
		return nil, err
	}
	return WbtcRedisToRows(rows), nil
}

func WbtcRedisToRows(rows []redisstore.WbtcRowData) []data.WbtcRow {
	out := make([]data.WbtcRow, len(rows))
	for i, r := range rows {
		mint := r.Mint
		burn := r.Burn
		out[i] = data.WbtcRow{OpenDate: r.OpenDate, Mint: &mint, Burn: &burn}
	}
	return out
}

func normalizeWbtc(rows []data.WbtcRow) []data.WbtcRow {
	if len(rows) == 0 {
		return rows
	}
	minMint, maxMint := data.Float64Val(rows[0].Mint), data.Float64Val(rows[0].Mint)
	minBurn, maxBurn := data.Float64Val(rows[0].Burn), data.Float64Val(rows[0].Burn)
	for _, r := range rows[1:] {
		v := data.Float64Val(r.Mint)
		if v < minMint {
			minMint = v
		}
		if v > maxMint {
			maxMint = v
		}
		v = data.Float64Val(r.Burn)
		if v < minBurn {
			minBurn = v
		}
		if v > maxBurn {
			maxBurn = v
		}
	}
	spanMint := maxMint - minMint
	spanBurn := maxBurn - minBurn
	out := make([]data.WbtcRow, len(rows))
	for i, r := range rows {
		out[i] = data.WbtcRow{OpenDate: r.OpenDate}
		mint := data.Float64Val(r.Mint)
		burn := data.Float64Val(r.Burn)
		if spanMint != 0 {
			v := (mint - minMint) / spanMint * 100
			out[i].Mint = &v
		} else {
			out[i].Mint = data.Float64Ptr(0)
		}
		if spanBurn != 0 {
			v := (burn - minBurn) / spanBurn * 100
			out[i].Burn = &v
		} else {
			out[i].Burn = data.Float64Ptr(0)
		}
	}
	return out
}

// func WbtcDBToRows(rows []mongo.WbtcMintBurnDBRow) []data.WbtcRow {
// 	out := make([]data.WbtcRow, len(rows))
// 	for i, r := range rows {
// 		mintType := *r.Type
// 		totalAmount := *r.TotalAmount
// 		if mintType == "mint" {
// 			mint := totalAmount
// 			burn := 0.0
// 			out[i] = data.WbtcRow{OpenDate: r.ID.Unix(), Mint: &mint, Burn: &burn}
// 		} else {
// 			mint := 0.0
// 			burn := totalAmount
// 			out[i] = data.WbtcRow{OpenDate: r.ID.Unix(), Mint: &mint, Burn: &burn}
// 		}
// 	}
// 	return out
// }

func WbtcDBToRows(rows []mongo.WbtcMintBurnDBRow) []data.WbtcRow {

	aggregated := make(map[int64]*data.WbtcRow)

	for _, r := range rows {

		if r.Type == nil || r.TotalAmount == nil {
			continue
		}

		openDate := r.ID.Unix()
		mintType := *r.Type
		totalAmount := *r.TotalAmount

		// initialize if not exists
		if _, exists := aggregated[openDate]; !exists {
			mint := 0.0
			burn := 0.0
			aggregated[openDate] = &data.WbtcRow{
				OpenDate: openDate,
				Mint:     &mint,
				Burn:     &burn,
			}
		}

		// apply same mint/burn logic
		if mintType == "mint" {
			*aggregated[openDate].Mint += totalAmount
		} else {
			*aggregated[openDate].Burn += totalAmount
		}
	}

	// convert map → slice
	out := make([]data.WbtcRow, 0, len(aggregated))
	for _, v := range aggregated {
		out = append(out, *v)
	}

	// optional: keep sorted output
	sort.Slice(out, func(i, j int) bool {
		return out[i].OpenDate < out[j].OpenDate
	})

	return out
}
