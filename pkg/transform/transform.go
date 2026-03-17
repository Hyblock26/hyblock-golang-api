package transform

import (
	"math"
	"sort"
	"strconv"

	"bitbucket.org/hyblock/go-api/internal/data"
	"bitbucket.org/hyblock/go-api/pkg/constants"
)

type TransformedData struct {
	Open           []float64 `json:"open"`
	Low            []float64 `json:"low"`
	High           []float64 `json:"high"`
	Close          []float64 `json:"close"`
	BuyVolume      []float64 `json:"buyVolume"`
	SellVolume     []float64 `json:"sellVolume"`
	X              []int64   `json:"x"`
	ExchangeXIndex int64     `json:"exchange_x_index"`
	Exchange       []string  `json:"exchange"`
	LiqTypeArr     []int64   `json:"liq_type_arr"`
}

func TransformTradeData(rows []data.LiquidationHeatmapRow) TransformedData {
	t := TransformedData{
		Open:       make([]float64, 0, len(rows)),
		Low:        make([]float64, 0, len(rows)),
		High:       make([]float64, 0, len(rows)),
		Close:      make([]float64, 0, len(rows)),
		BuyVolume:  make([]float64, 0, len(rows)),
		SellVolume: make([]float64, 0, len(rows)),
		X:          make([]int64, 0, len(rows)),
	}
	for _, r := range rows {
		open := 0.0
		if r.Open != nil {
			open = *r.Open
		}
		low := 0.0
		if r.Low != nil {
			low = *r.Low
		}
		high := 0.0
		if r.High != nil {
			high = *r.High
		}
		close := 0.0
		if r.Close != nil {
			close = *r.Close
		}
		buy := 0.0
		if r.BuyVolume != nil {
			buy = math.Round(*r.BuyVolume*100) / 100
		}
		sell := 0.0
		if r.SellVolume != nil {
			sell = math.Round(*r.SellVolume*100) / 100
		}
		t.Open = append(t.Open, open)
		t.Low = append(t.Low, low)
		t.High = append(t.High, high)
		t.Close = append(t.Close, close)
		t.BuyVolume = append(t.BuyVolume, buy)
		t.SellVolume = append(t.SellVolume, sell)
		t.X = append(t.X, r.OpenDate)
	}
	return t
}

func GetExchangeAlias(exchangeValue string) *string {
	for alias, fullName := range constants.ExchangeMapping {
		if fullName == exchangeValue {
			return &alias
		}
	}
	return nil
}

// GetLiqTypeArr extracts leverage levels from exchangeCfg["long"]
// and returns them sorted in descending order.
func GetLiqTypeArr(exchangeCfg map[string]interface{}) ([]int, error) {
	longRaw, ok := exchangeCfg["long"]
	if !ok {
		return nil, nil
	}
	longCfg, ok := longRaw.(map[string]interface{})
	if !ok {
		return nil, nil
	}
	liqTypeArr := make([]int, 0, len(longCfg))
	for k := range longCfg {
		val, err := strconv.Atoi(k)
		if err != nil {
			continue
		}
		liqTypeArr = append(liqTypeArr, val)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(liqTypeArr)))
	return liqTypeArr, nil
}

func MinInt64(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}

func MaxInt64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}

func FindExtremeHighsLows(dataList []data.LiquidationHeatmapRow) (float64, float64) {
	highestHigh := math.Inf(-1)
	lowestLow := math.Inf(1)
	for _, item := range dataList {
		if item.High != nil && *item.High > highestHigh {
			highestHigh = *item.High
		}
		if item.Low != nil && *item.Low < lowestLow {
			lowestLow = *item.Low
		}
	}
	return highestHigh, lowestLow
}
