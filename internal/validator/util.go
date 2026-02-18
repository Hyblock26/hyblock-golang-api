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

// parseExchanges splits a comma-separated exchange string and returns deduplicated canonical names.
func parseExchanges(s string) []string {
	parts := parseExchangesWithRequested(s)
	out := make([]string, len(parts))
	for i := range parts {
		out[i] = parts[i].Canonical
	}
	return out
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

// nowUnix returns current UTC unix time. Overridable in tests.
var nowUnix = func() int64 {
	return time.Now().UTC().Unix()
}

// roundDownTimestamp rounds ts down to the previous multiple of interval.
func roundDownTimestamp(ts, interval int64) int64 {
	return (ts - (ts % interval))
}

// RoundDownTime rounds t down to the start of its bucket (intervalSec seconds).
func RoundDownTime(t time.Time, intervalSec int64) time.Time {
	if intervalSec <= 0 {
		intervalSec = 60
	}
	sec := t.Unix()
	return time.Unix(roundDownTimestamp(sec, intervalSec), 0).UTC()
}

// LastCompletedBucketEnd returns the start of the last completed bucket before "now".
// currentTs is the start of the current (possibly incomplete) bucket; last completed is currentTs - interval.
func LastCompletedBucketEnd(currentTs, interval int64) int64 {
	if interval <= 0 {
		interval = 60
	}
	return currentTs - interval
}

// LastCompletedEndTime returns the start of the last completed bucket as time.Time.
func LastCompletedEndTime(now time.Time, intervalSec int64) time.Time {
	return time.Unix(LastCompletedBucketEnd(now.Unix(), intervalSec), 0).UTC()
}

// IntervalDuration returns interval seconds as time.Duration.
func IntervalDuration(intervalSec int64) time.Duration {
	if intervalSec <= 0 {
		intervalSec = 60
	}
	return time.Duration(intervalSec) * time.Second
}
