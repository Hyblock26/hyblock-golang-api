package redis

import (
	"strconv"
	"strings"
)

// GetRedisKey builds key same as Python: indicator:exchange:symbol:timeframe (uppercase).
func GetRedisKey(indicator, exchange, symbol, timeframe string) string {
	return strings.ToUpper(indicator + ":" + exchange + ":" + symbol + ":" + timeframe)
}

// ToFloat64 parses common numeric types from Redis JSON (shared by indicator formatters).
func ToFloat64(v interface{}) float64 {
	switch x := v.(type) {
	case float64:
		return x
	case float32:
		return float64(x)
	case int:
		return float64(x)
	case int64:
		return float64(x)
	case string:
		f, _ := strconv.ParseFloat(x, 64)
		return f
	}
	return 0
}
