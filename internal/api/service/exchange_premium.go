package service

import (
	"context"

	"bitbucket.org/hyblock/go-api/internal/data"
	"bitbucket.org/hyblock/go-api/pkg/constants"
)

// ExchangePremiumParams holds validated query params for /exchangePremium (two exchanges).
type ExchangePremiumParams struct {
	Coin          string
	Exchange1     string
	Exchange2     string
	StartTime     int64
	EndTime       int64
	Interval      int64
	Timeframe     string
	Limit         int
	Sort          string // asc | desc
	AdvanceFilter string // none | normalize
	Mode          string // constants.ExchangePremiumModeStandard or ExchangePremiumModePercentage
}

// ExchangePremiumService computes premium (price difference) between two exchanges using klines.
type ExchangePremiumService struct {
	klines *KlinesService
}

// NewExchangePremiumService creates the service with injected KlinesService.
func NewExchangePremiumService(klines *KlinesService) *ExchangePremiumService {
	return &ExchangePremiumService{klines: klines}
}

// Get returns premium data: for each matching timestamp, open/high/low/close = ex1 - ex2 (standard) or percentage.
func (s *ExchangePremiumService) Get(ctx context.Context, params ExchangePremiumParams) ([]data.TradeRow, error) {
	params1 := KlinesParams{
		Coin: params.Coin, Exchange: params.Exchange1,
		StartTime: params.StartTime, EndTime: params.EndTime,
		Interval: params.Interval, Timeframe: params.Timeframe, Limit: params.Limit,
		Sort: params.Sort, AdvanceFilter: params.AdvanceFilter,
	}
	params2 := KlinesParams{
		Coin: params.Coin, Exchange: params.Exchange2,
		StartTime: params.StartTime, EndTime: params.EndTime,
		Interval: params.Interval, Timeframe: params.Timeframe, Limit: params.Limit,
		Sort: params.Sort, AdvanceFilter: params.AdvanceFilter,
	}
	data1, err := s.klines.Get(ctx, params1)
	if err != nil {
		return nil, err
	}
	data2, err := s.klines.Get(ctx, params2)
	if err != nil {
		return nil, err
	}
	return twoPointerPremium(data1, data2, params.Mode), nil
}

// twoPointerPremium merges two sorted trade series by openDate and computes premium per OHLC (standard or percentage).
func twoPointerPremium(ex1, ex2 []data.TradeRow, mode string) []data.TradeRow {
	var out []data.TradeRow
	i, j := 0, 0
	for i < len(ex1) && j < len(ex2) {
		t1, t2 := ex1[i].OpenDate, ex2[j].OpenDate
		if t1 == t2 {
			o := premium(data.Float64Val(ex1[i].Open), data.Float64Val(ex2[j].Open), mode)
			h := premium(data.Float64Val(ex1[i].High), data.Float64Val(ex2[j].High), mode)
			l := premium(data.Float64Val(ex1[i].Low), data.Float64Val(ex2[j].Low), mode)
			c := premium(data.Float64Val(ex1[i].Close), data.Float64Val(ex2[j].Close), mode)
			row := data.TradeRow{OpenDate: t1, Open: &o, High: &h, Low: &l, Close: &c}
			out = append(out, row)
			i++
			j++
		} else if t1 < t2 {
			i++
		} else {
			j++
		}
	}
	return out
}

func premium(v1, v2 float64, mode string) float64 {
	if mode == constants.ExchangePremiumModePercentage {
		if v2 == 0 {
			return 0
		}
		return (v1 - v2) / v2 * 100
	}
	return v1 - v2
}
