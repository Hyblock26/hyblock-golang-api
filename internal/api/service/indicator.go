package service

// IndicatorQueryParams holds validated query params shared by funding rate, orderflow,
// orderbook, longs_short, liquidation, open_interest, CVD, sentiment and other indicator endpoints.
type IndicatorQueryParams struct {
	Coin            string
	Exchanges       []string
	StartTime       int64
	EndTime         int64
	Interval        int64
	Timeframe       string
	Limit           int
	AggregationType string   // sum | average
	Sort            string   // asc | desc
	MarketTypes     string   // all | perp_stable | perp_coin
	AdvanceFilter   string   // none | normalize
	Buckets         []string // orderflow/CVD bucket labels (e.g. ["all"] or ["0To100","100To1k"]); nil/empty means all
	TradeType       string   // slippage: all | buy | sell
}
