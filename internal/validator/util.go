package validator

import (
	"strings"
	"time"

	"bitbucket.org/hyblock/go-api/pkg/constants"
)

// normalizeExchange converts user input (display or canonical) to canonical exchange name.
// Same as Python: get_pattern_of_exchanges (display -> short) then lowercase; okx_qtrly -> okxqtrly.
func normalizeExchange(input string) string {
	input = strings.TrimSpace(strings.ToLower(input))
	if input == "" {
		return ""
	}
	if canonical, ok := constants.ReverseExchangeMapping[input]; ok {
		return canonical
	}
	if input == "okx_qtrly" {
		return "okxqtrly"
	}
	return input
}

// parseExchanges splits a comma-separated exchange string and returns deduplicated canonical exchange names.
func parseExchanges(s string) []string {
	parts := strings.Split(s, ",")
	var out []string
	seen := make(map[string]bool)
	for _, p := range parts {
		canonical := normalizeExchange(p)
		if canonical == "" {
			continue
		}
		if seen[canonical] {
			continue
		}
		seen[canonical] = true
		out = append(out, canonical)
	}
	return out
}

// nowUnix returns current UTC unix time. Overridable in tests.
var nowUnix = func() int64 {
	return time.Now().UTC().Unix()
}

// roundDownTimestamp rounds ts down to the previous multiple of interval.
func roundDownTimestamp(ts, interval int64) int64 {
	return ts - (ts % interval)
}
