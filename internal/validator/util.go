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

// ExchangePart holds requested (user-facing) and canonical (internal) exchange name.
type ExchangePart struct {
	Requested string
	Canonical string
}

// parseExchangesWithRequested returns requested and canonical so error messages can show what the user sent.
func parseExchangesWithRequested(s string) []ExchangePart {
	parts := strings.Split(s, ",")
	var out []ExchangePart
	seen := make(map[string]bool)
	for _, p := range parts {
		req := strings.TrimSpace(p)
		canonical := normalizeExchange(req)
		if canonical == "" {
			continue
		}
		if seen[canonical] {
			continue
		}
		seen[canonical] = true
		if req == "" {
			req = canonical
		}
		out = append(out, ExchangePart{Requested: req, Canonical: canonical})
	}
	return out
}

// RoundDownTime rounds t down to the start of its bucket using time.Duration.
func RoundDownTime(t time.Time, interval time.Duration) time.Time {
	return t.Truncate(interval).UTC()
}

// IntervalDuration returns interval seconds as time.Duration.
func IntervalDuration(intervalSec int64) time.Duration {
	if intervalSec <= 0 {
		intervalSec = 60
	}
	return time.Duration(intervalSec) * time.Second
}
