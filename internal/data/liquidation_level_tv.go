package data

import (
	"strconv"
	"strings"
	"time"
)

// LiquidationLevelTVRow is one row for liquidity (Tier, Price, Leverage, Side, OpenDuration). Nil pointer = missing.

type LiquidationLevelTVRow struct {
	OpenDate       int64
	Price          *float64
	OiDelta        *float64
	Volume         *float64
	Size           *float64
	Duration       *float64
	Threshold      *float64
	ThresholdTwo   *float64
	ThresholdThree *float64
}

// MergeLiqLevelCountSize merges redis and db rows by OpenDate (DB wins).
func MergeLiquidationLevelTV(redisData, dbData []LiquidationLevelTVRow) []LiquidationLevelTVRow {
	return MergeByOpenDate(redisData, dbData, func(r LiquidationLevelTVRow) int64 { return r.OpenDate })
}

// Validation constants
const (
	MinOpenDuration     = 0
	MaxOpenDuration     = 99
	DefaultOpenDuration = 14
	OIDVExpectedLength  = 2
	MinOIDV             = -1.0
	MaxOIDV             = 1.0
)

// ValidateTimestamp checks if timestamp is valid Unix time.
func ValidateTimestamp(ts int64) bool {
	if ts <= 0 {
		return false
	}
	// Check if can create valid datetime
	_ = time.Unix(ts, 0)
	return true
}

// FloorToMinute floors timestamp to minute precision (removes seconds and microseconds).
func FloorToMinute(ts int64) int64 {
	dt := time.Unix(ts, 0).UTC()
	dt = dt.Truncate(time.Minute)
	return dt.Unix()
}

// FloorToTwoMinutes floors timestamp down by 2 minutes (used for current time).
func FloorToTwoMinutes(ts int64) int64 {
	// For 2-minute interval: remove 60 seconds, then floor to minute boundary
	adjusted := ts - 60
	dt := time.Unix(adjusted, 0).UTC()
	dt = dt.Truncate(time.Minute)
	return dt.Unix()
}

// ValidateOpenDuration validates openDuration is between min and max.
func ValidateOpenDuration(value string) (int, error) {
	if value == "" || value == " " {
		return DefaultOpenDuration, nil
	}

	duration, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil {
		return 0, err
	}

	if duration < MinOpenDuration || duration > MaxOpenDuration {
		return 0, newValidationError("Invalid openDuration: '" + value + "' must be between " + strconv.Itoa(MinOpenDuration) + " and " + strconv.Itoa(MaxOpenDuration) + ".")
	}

	return duration, nil
}

// ParseOIDV parses comma-separated oidv string into [2]float64.
// Returns sorted [min, max] pair.
func ParseOIDV(value string) ([2]float64, error) {
	if value == "" || value == " " {
		value = "-1,1"
	}

	parts := strings.Split(value, ",")
	if len(parts) != OIDVExpectedLength {
		return [2]float64{}, newValidationError("Invalid oidv: Must be exactly two comma-separated numbers in the range between -1 to 1.")
	}

	var values [2]float64
	for i, part := range parts {
		trimmed := strings.TrimSpace(part)
		val, err := strconv.ParseFloat(trimmed, 64)
		if err != nil {
			return [2]float64{}, newValidationError("Invalid oidv: Must be exactly two comma-separated numbers in the range between -1 to 1.")
		}
		values[i] = val
	}

	// Sort: ensure values[0] <= values[1]
	if values[0] > values[1] {
		values[0], values[1] = values[1], values[0]
	}

	// Validate range
	if values[0] < MinOIDV || values[1] > MaxOIDV {
		return [2]float64{}, newValidationError("Invalid oidv: '" + value + "' must be in the range between -1 to 1.")
	}

	return values, nil
}

// ValidateLeverage validates leverage value. Defaults to "all".
func ValidateLeverage(value string) (string, error) {
	if value == "" || value == " " {
		return "all", nil
	}
	value = strings.ToLower(strings.TrimSpace(value))
	validLeverages := map[string]bool{"low": true, "medium": true, "high": true, "all": true}
	if !validLeverages[value] {
		return "", newValidationError("Invalid leverage: must be one of [low medium high all]")
	}
	return value, nil
}

// ValidatePosition validates position value. Defaults to "all".
func ValidatePosition(value string) (string, error) {
	if value == "" || value == " " {
		return "all", nil
	}
	value = strings.ToLower(strings.TrimSpace(value))
	validPositions := map[string]bool{"long": true, "short": true, "all": true}
	if !validPositions[value] {
		return "", newValidationError("Invalid position: must be one of [long short all]")
	}
	return value, nil
}

// ValidateTier validates tier value. Defaults to "1".
func ValidateTier(value string) (string, error) {
	if value == "" || value == " " {
		return "1", nil
	}
	value = strings.TrimSpace(value)
	validTiers := map[string]bool{"1": true, "2": true, "3": true}
	if !validTiers[value] {
		return "", newValidationError("Invalid tier: must be one of [1 2 3]")
	}
	return value, nil
}

// ValidationError is a simple error type for validation failures
type ValidationError struct {
	message string
}

func (e ValidationError) Error() string {
	return e.message
}

func newValidationError(msg string) ValidationError {
	return ValidationError{message: msg}
}
