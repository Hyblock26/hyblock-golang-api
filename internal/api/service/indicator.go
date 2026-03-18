package service

import "time"

// IndicatorQueryParams holds validated query params shared by funding rate, orderflow,
// orderbook, longs_short, open_interest, CVD and other indicator endpoints.
type IndicatorQueryParams struct {
	Coin            string
	Exchanges       []string
	StartTime       time.Time
	EndTime         time.Time
	Interval        time.Duration
	Timeframe       string
	Limit           int
	AggregationType string   // sum | average
	Sort            string   // asc | desc
	MarketTypes     string   // all | perp_stable | perp_coin
	AdvanceFilter   string   // none | normalize
	Anchor          string   // 1h | 4h | 1d
	Buckets         []string // orderflow/CVD bucket labels (e.g. ["all"] or ["0To100","100To1k"]); nil/empty means all
	TradeType       string   // slippage: all | buy | sell
}
