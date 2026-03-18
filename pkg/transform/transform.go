package transform

import (
	"context"
	"math"
	"sort"
	"strconv"
	"strings"

	"bitbucket.org/hyblock/go-api/internal/catalog"
	"bitbucket.org/hyblock/go-api/internal/data"
	"bitbucket.org/hyblock/go-api/internal/store/mongo"
	"bitbucket.org/hyblock/go-api/pkg/constants"
)

const MAX_BUCKET_ITERATIONS = 10000

var RELATIVE_SCALING_FACTOR = map[string]float64{
	"binance": 1.0, // Add other exchanges as needed
}

var LVG_MAPPER = map[string]int{
	"l1": 0, "l2": 1, "l3": 2, "l4": 3, "l5": 4,
}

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

func FindExtremeHighsLows(data TransformedData) (float64, float64) {
	highestHigh := math.Inf(-1)
	lowestLow := math.Inf(1)
	for i := 0; i < len(data.High) && i < len(data.Low); i++ {
		if data.High[i] > highestHigh {
			highestHigh = data.High[i]
		}
		if data.Low[i] < lowestLow {
			lowestLow = data.Low[i]
		}
	}
	return highestHigh, lowestLow
}

func CalculateOHLCMetrics(
	tradeData TransformedData,
	lowestCoeff float64,
	highestCoeff float64,
	ohlcgraph string,
	exchange string,
) (globalLowest float64, globalHighest float64, openVal float64, floatLength int) {

	globalLowest = math.Inf(1)
	globalHighest = math.Inf(-1)
	floatLength = 0

	// --- float length (based on max of Low) ---
	if len(tradeData.Low) > 0 {
		maxVal := tradeData.Low[0]
		localMinLow := tradeData.Low[0]

		for _, v := range tradeData.Low {
			if v > maxVal {
				maxVal = v
			}
			if v < localMinLow {
				localMinLow = v
			}
		}

		// float length
		strVal := strconv.FormatFloat(maxVal, 'f', -1, 64)
		parts := strings.Split(strVal, ".")
		if len(parts) > 1 {
			floatLength = len(parts[1])
		} else {
			floatLength = 1
		}

		globalLowest = math.Min(globalLowest, localMinLow*lowestCoeff)
	}

	// --- max(high) ---
	if len(tradeData.High) > 0 {
		localMaxHigh := tradeData.High[0]
		for _, v := range tradeData.High {
			if v > localMaxHigh {
				localMaxHigh = v
			}
		}

		globalHighest = math.Max(globalHighest, localMaxHigh*highestCoeff)
	}

	// --- open value ---
	if ohlcgraph == exchange && len(tradeData.Open) > 0 {
		openVal = tradeData.Open[0]
	}

	return
}

func calculateAltBucketSize(
	lookBack string,
	highestHigh float64,
	lowestLow float64,
	roundCount int,
) float64 {
	diff := math.Abs(highestHigh - lowestLow)
	var tempBucket float64
	if lookBack == "bucket_size_1d" {
		tempBucket = diff * 0.04
	} else {
		tempBucket = diff * 0.02
	}
	roundVal := roundFloat(tempBucket, roundCount)
	if roundVal == 0 {
		return roundFloat(tempBucket, roundCount+2)
	}
	return roundVal
}

func roundFloat(val float64, precision int) float64 {
	pow := math.Pow(10, float64(precision))
	return math.Round(val*pow) / pow
}

func GetBucketSizes(
	ctx context.Context,
	params map[string]string,
	backendConfig *catalog.BackendConfig,
	highOfHigh float64,
	lowestOfLow float64,
	floatLength int,
	store *mongo.Client,
) float64 {
	coin := strings.ToLower(strings.TrimSpace(params["coin"]))
	lookback := strings.ToLower(strings.TrimSpace(params["lookback"]))
	if lookback == "" {
		return 0
	}

	timeframe := constants.LookbackMapper[lookback]
	if timeframe == "" {
		timeframe = lookback
	}

	bucketKey := constants.BucketMapping[timeframe]
	if bucketKey == "" {
		bucketKey = "bucket_size_1"
	}

	// If backend config already has the value, return it.
	if backendConfig != nil && backendConfig.BucketConfig != nil {
		if coinCfg, ok := backendConfig.BucketConfig[coin]; ok {
			if val, ok := coinCfg[bucketKey]; ok && val != 0 {
				return val
			}
		}
	}

	// Calculate and persist if missing.
	tempBucket := calculateAltBucketSize(bucketKey, highOfHigh, lowestOfLow, floatLength)
	if tempBucket == 0 {
		return 0
	}

	// Update in-memory config.
	if backendConfig != nil {
		if backendConfig.BucketConfig == nil {
			backendConfig.BucketConfig = make(map[string]map[string]float64)
		}
		if backendConfig.BucketConfig[coin] == nil {
			backendConfig.BucketConfig[coin] = make(map[string]float64)
		}
		backendConfig.BucketConfig[coin][bucketKey] = tempBucket
	}

	// Persist to Mongo if store provided.
	if store != nil {
		_ = store.UpdateBucketSize(ctx, coin, lookback, tempBucket)
	}

	return tempBucket
}

func roundUp(val float64, bucketSize float64) float64 {
	return math.Ceil(val/bucketSize) * bucketSize
}

func roundDown(val float64, bucketSize float64) float64 {
	return math.Floor(val/bucketSize) * bucketSize
}

func findBucketIndex(resultantY []float64, price float64, bucketSize float64) int {
	if len(resultantY) == 0 {
		return 0
	}
	// Find the closest bucket
	minDiff := math.Inf(1)
	index := 0
	for i, y := range resultantY {
		diff := math.Abs(y - price)
		if diff < minDiff {
			minDiff = diff
			index = i
		}
	}
	return index
}

func AddLiquidationValues(tradeData []map[string]interface{}, params map[string]string, liqConfig map[string]interface{}) {
	liqTypes := []string{"long", "short"}

	for _, exchangeWiseData := range tradeData {
		data := exchangeWiseData["data"].(map[string]interface{})
		data["long"] = []interface{}{}
		data["short"] = []interface{}{}
		data["long_ti"] = []interface{}{}
		data["short_ti"] = []interface{}{}

		closeData := data["close"].([]float64)
		for index, value := range closeData {
			for _, liqType := range liqTypes {
				coin := params["coin"]
				exchange := exchangeWiseData["exchange"].(string)
				liqTypeArr := exchangeWiseData["liq_type_arr"].([]int)
				levData := make([]float64, len(liqTypeArr))
				for i, lev := range liqTypeArr {
					levStr := strconv.Itoa(lev)
					coeff := liqConfig[coin].(map[string]interface{})[exchange].(map[string]interface{})[liqType].(map[string]interface{})[levStr].(float64)
					levData[i] = coeff * value
				}
				longSlice := data[liqType].([]interface{})
				data[liqType] = append(longSlice, levData)
				tiData := make([]int, len(liqTypeArr))
				for i := range tiData {
					tiData[i] = index
				}
				tiSlice := data[liqType+"_ti"].([]interface{})
				data[liqType+"_ti"] = append(tiSlice, tiData)
			}
		}
	}
}

func AdjustExtremes(lowCoeff, highCoeff, highestY, lowestY float64) (float64, float64) {
	highPrice := highestY * highCoeff
	lowPrice := lowestY * lowCoeff
	return highPrice, lowPrice
}

func GenerateBucketList(highestHigh, lowestLow, priceBucketSize float64, roundCnt2 int) []float64 {
	bucketList := []float64{}
	highestHigh = roundUp(highestHigh, priceBucketSize)
	lowestLow = roundDown(lowestLow, priceBucketSize)
	i := 0
	temp := highestHigh
	for temp >= lowestLow {
		if i > MAX_BUCKET_ITERATIONS {
			return []float64{}
		}
		bucketList = append(bucketList, roundFloat(temp, roundCnt2))
		temp -= priceBucketSize
		i++
	}
	return bucketList
}

func MarkCandleWithRespectiveOHLCCandle(tradeData []map[string]interface{}, args map[string]interface{}) {
	ohlcTrade := args["ohlcgraph_trade_data"].(map[string]interface{})["data"].(map[string]interface{})
	for _, trade := range tradeData {
		ohlcIndex := 0
		ohlcLength := len(ohlcTrade["x"].([]int64))
		tradeLength := len(trade["data"].(map[string]interface{})["x"].([]int64))
		tradeIndex := 0
		tradeDataMap := trade["data"].(map[string]interface{})
		ohlcIndexes := make([]int, tradeLength)
		for i := range ohlcIndexes {
			ohlcIndexes[i] = ohlcLength - 1
		}
		tradeDataMap["ohlc_indexes"] = ohlcIndexes
		for ohlcIndex < ohlcLength && tradeIndex < tradeLength {
			ohlcIndexes[tradeIndex] = ohlcIndex
			tradeX := tradeDataMap["x"].([]int64)[tradeIndex]
			ohlcX := ohlcTrade["x"].([]int64)[ohlcIndex]
			if tradeX < ohlcX {
				tradeIndex++
			} else if tradeX > ohlcX {
				ohlcIndex++
			} else {
				tradeIndex++
				ohlcIndex++
			}
		}
	}
}

func FindCandleIntersectingCandleIndex(tradeData map[string]interface{}, nextGreaterIndex []int, candleType string) {
	stack := []int{}
	tradeLen := len(tradeData["close"].([]float64))

	comparator := func(tradeIndex int) bool {
		if candleType == "sv" {
			return tradeData["high"].([]float64)[stack[len(stack)-1]] <= tradeData["high"].([]float64)[tradeIndex]
		} else if candleType == "lv" {
			return tradeData["low"].([]float64)[stack[len(stack)-1]] >= tradeData["low"].([]float64)[tradeIndex]
		}
		return false
	}

	for tradeIndex := tradeLen - 1; tradeIndex >= 0; tradeIndex-- {
		for len(stack) > 0 && comparator(tradeIndex) {
			stack = stack[:len(stack)-1]
		}
		if len(stack) > 0 {
			nextGreaterIndex[tradeIndex] = stack[len(stack)-1]
		}
		stack = append(stack, tradeIndex)
	}
}

func Comparator(price float64, traversedIndex int, levelType string, tradeData map[string]interface{}) bool {
	if levelType == "short" {
		return price > tradeData["high"].([]float64)[traversedIndex]
	} else if levelType == "long" {
		return price < tradeData["low"].([]float64)[traversedIndex]
	}
	return false
}

func FindLevelIntersectingCandleIndex(tradeData []map[string]interface{}, nextGreaterIndex []int, levelType string, args map[string]interface{}, result []map[string]interface{}) {
	var volType string
	if levelType == "short" {
		volType = "sellVolume"
	} else {
		volType = "buyVolume"
	}
	ohlcTrade := args["ohlcgraph_trade_data"].(map[string]interface{})["data"].(map[string]interface{})
	ohlcLen := len(ohlcTrade["x"].([]int64))
	lvgSet := make(map[int]bool)
	for _, lvg := range args["leverage"].([]string) {
		if idx, ok := LVG_MAPPER[lvg]; ok {
			lvgSet[idx] = true
		}
	}
	for _, trade := range tradeData {
		scalingFactor := RELATIVE_SCALING_FACTOR[trade["exchange"].(string)]
		if args["scaling"].(string) == "max" {
			scalingFactor = 1
		}
		tradeDataMap := trade["data"].(map[string]interface{})
		levelPrices := tradeDataMap[levelType].([]interface{})
		for index, levelPriceSlice := range levelPrices {
			levelPriceArr := levelPriceSlice.([]float64)
			for liqLvlIdx, liqPrice := range levelPriceArr {
				if !lvgSet[liqLvlIdx] {
					continue
				}
				resultantY := args["resultant_y"].([]float64)
				bucketSize := args["bucketSize"].(float64)
				targetBucketIndex := findBucketIndex(resultantY, liqPrice, bucketSize)
				if targetBucketIndex >= len(resultantY) {
					continue
				}
				bucketPrice := resultantY[targetBucketIndex]
				ohlcIndexes := tradeDataMap["ohlc_indexes"].([]int)
				traversedIndex := ohlcIndexes[index] + 1
				for traversedIndex < ohlcLen {
					if Comparator(bucketPrice, traversedIndex, levelType, ohlcTrade) {
						traversedIndex = nextGreaterIndex[traversedIndex]
						if traversedIndex == ohlcLen-1 {
							volData := tradeDataMap[volType].([]float64)
							size := result[targetBucketIndex]["size"].(float64)
							result[targetBucketIndex]["size"] = size + volData[index]/scalingFactor
							break
						}
					} else {
						break
					}
				}
			}
		}
	}
}
