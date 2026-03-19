package service

import (
	"context"
	"log"

	"bitbucket.org/hyblock/go-api/internal/catalog"
	"bitbucket.org/hyblock/go-api/internal/store/mongo"
	redisstore "bitbucket.org/hyblock/go-api/internal/store/redis"
	"go.mongodb.org/mongo-driver/bson"
)

// LiquidationLevelTVParams holds validated query params for /liquidationLevelsTV (single exchange, timestamp-based).
type LiquidationLevelTVParams struct {
	Coin         string
	Exchange     string
	Timestamp    int64
	Leverage     string
	Position     string
	Tier         string
	OpenDuration int
	OIDVMin      float64
	OIDVMax      float64
}

// LiquidationLevelTVResult represents a filtered and processed liquidation level entry.
type LiquidationLevelTVResult struct {
	Timestamp    int64   `json:"timestamp"`
	CreationDate int64   `json:"creationDate"`
	Tier         string  `json:"tier"`
	Price        float64 `json:"price"`
	Leverage     string  `json:"leverage"`
	Side         string  `json:"side"` // position (long/short)
	OpenDuration int     `json:"openDuration"`
}

// LiquidationLevelTVService queries and processes liquidation level data at specific timestamps.
type LiquidationLevelTVService struct {
	mongo *mongo.Client
	redis *redisstore.Client
}

// NewLiquidationLevelTVService creates the service with injected stores.
func NewLiquidationLevelTVService(mongo *mongo.Client, redis *redisstore.Client) *LiquidationLevelTVService {
	return &LiquidationLevelTVService{mongo: mongo, redis: redis}
}

// Get processes liquidation level data based on params and applies filtering logic.
// Implements the Python logic:
// 1. Queries MongoDB for each position/leverage combination
// 2. For each level in the "l" array, applies filters:
//   - Ratio filter: oidv[0] <= (oiDelta/volume) <= oidv[1]
//   - Threshold filter: size > threshold[tier]
//   - Duration filter: duration < openDurationInDays
//
// 3. Returns filtered results with transformed data
func (s *LiquidationLevelTVService) Get(ctx context.Context, params LiquidationLevelTVParams) ([]LiquidationLevelTVResult, error) {
	symbol := catalog.GetSymbol(params.Exchange, params.Coin)
	dbData, err := s.mongo.GetLiquidationLevelTVData(
		ctx,
		params.Exchange,
		symbol,
		params.Timestamp,
		params.Leverage,
		params.Position,
	)
	if err != nil {
		return nil, err
	}

	if len(dbData) == 0 {
		return []LiquidationLevelTVResult{}, nil
	}
	tierInt := parseTierToInt(params.Tier)
	openDurationInMinutes := params.OpenDuration * 1440
	var results []LiquidationLevelTVResult
	var positions []string
	if params.Position == "all" {
		positions = []string{"long", "short"}
	} else {
		positions = []string{params.Position}
	}
	var leverageValues []string
	if params.Leverage == "all" {
		leverageValues = []string{"high", "medium", "low"}
	} else {
		leverageValues = []string{params.Leverage}
	}
	docIndex := 0
	for _, pos := range positions {
		for _, lev := range leverageValues {
			if docIndex < len(dbData) {
				doc := dbData[docIndex]
				processedResults := processLiquidationLevelDocument(
					doc, pos, lev, params.Timestamp, params.Tier, tierInt,
					openDurationInMinutes, params.OIDVMin, params.OIDVMax,
				)
				results = append(results, processedResults...)
				docIndex++
			}
		}
	}
	return results, nil
}

// processLiquidationLevelDocument processes a single MongoDB document containing an "l" array.
// Applies filtering and returns matching results.
func processLiquidationLevelDocument(
	doc bson.M,
	position, leverage string,
	timestamp int64,
	tierStr string,
	tierInt int,
	openDurationInMinutes int,
	oidvMin, oidvMax float64,
) []LiquidationLevelTVResult {
	var results []LiquidationLevelTVResult

	// Extract "l" array from document
	lArray, ok := doc["l"].(bson.A)
	if !ok || len(lArray) == 0 {
		return results
	}

	validElementCount := 0

	// Process each level in the array
	// Array structure: [0]=price, [1]=oiDelta, [2]=volume, [3]=size, [4]=duration,
	//                  [5]=threshold, [6]=thresholdTwo, [7]=thresholdThree, [8]=timestamp (ignored)
	for idx, levelInterface := range lArray {
		if levelInterface == nil {
			continue
		}
		validElementCount++

		// Convert level to float64 slice (stops at 8 elements, ignoring date object)
		level := convertLevelToFloat64Slice(levelInterface, 8)
		if len(level) < 8 {
			continue
		}
		price := level[0]
		oiDelta := level[1]
		volume := level[2]
		size := level[3]
		duration := level[4]
		threshold := level[tierInt] // Select threshold based on tier (5, 6, or 7)

		// Apply filtering logic (all conditions must be true)

		// 1. Ratio filter: oidv[0] <= (oiDelta / volume) <= oidv[1]
		ratio := 0.0
		if volume != 0 {
			ratio = oiDelta / volume
		}
		inRatio := ratio >= oidvMin && ratio <= oidvMax

		// 2. Threshold filter: size > threshold
		inThreshold := size > threshold

		// 3. Duration filter: duration < openDurationInMinutes
		inDuration := int(duration) < openDurationInMinutes

		// Debug logging for first few levels
		if idx < 3 {
			log.Printf("[processLiquidationLevelDocument] Level %d - Price: %.2f, OIDV: %.4f (ratio filter: %v), Size: %.2f > Threshold: %.2f (size filter: %v), Duration: %d < %d (duration filter: %v)\n",
				idx, price, ratio, inRatio, size, threshold, inThreshold, int(duration), openDurationInMinutes, inDuration)
		}

		// If all filters pass, add to results
		if inRatio && inThreshold && inDuration {
			// Calculate creationDate: timestamp - duration (in minutes)
			creationDate := timestamp - int64(duration*60) // duration is in minutes, convert to seconds
			openDurationDays := int(duration) / 1440       // Convert minutes to days

			result := LiquidationLevelTVResult{
				Timestamp:    timestamp,
				CreationDate: creationDate,
				Tier:         tierStr,
				Price:        price,
				Leverage:     leverage,
				Side:         position,
				OpenDuration: openDurationDays,
			}
			results = append(results, result)
		}
	}
	return results
}

// convertLevelToFloat64Slice converts a level (which could be a bson.A or any interface) to a float64 slice.
// maxElements limits the number of elements extracted (e.g., 8 to skip the date object at index 8).
func convertLevelToFloat64Slice(levelInterface interface{}, maxElements int) []float64 {
	var level []float64
	if bsonArray, ok := levelInterface.(bson.A); ok {
		for i, v := range bsonArray {
			if i >= maxElements {
				break
			}
			if f, err := toFloat64(v); err == nil {
				level = append(level, f)
			}
		}
		return level
	}
	if arr, ok := levelInterface.([]interface{}); ok {
		for i, v := range arr {
			if i >= maxElements {
				break
			}
			if f, err := toFloat64(v); err == nil {
				level = append(level, f)
			}
		}
		return level
	}

	return nil
}

// convertLevelToFloat64Slice converts a level (which could be a bson.A or any interface) to a float64 slice.
// DEPRECATED: Use convertLevelToFloat64Slice with maxElements instead.
func convertLevelToFloat64SliceOld(levelInterface interface{}) []float64 {
	var level []float64

	// Try to convert as bson.A
	if bsonArray, ok := levelInterface.(bson.A); ok {
		for _, v := range bsonArray {
			if f, err := toFloat64(v); err == nil {
				level = append(level, f)
			}
		}
		return level
	}

	// Try to convert as []interface{}
	if arr, ok := levelInterface.([]interface{}); ok {
		for _, v := range arr {
			if f, err := toFloat64(v); err == nil {
				level = append(level, f)
			}
		}
		return level
	}

	return nil
}

// toFloat64 safely converts numeric values to float64. Returns error for non-numeric types.
func toFloat64(v interface{}) (float64, error) {
	switch val := v.(type) {
	case float64:
		return val, nil
	case float32:
		return float64(val), nil
	case int32:
		return float64(val), nil
	case int64:
		return float64(val), nil
	case int:
		return float64(val), nil
	default:
		return 0, unknownTypeError{} // Return error for unknown types (like date objects)
	}
}

type unknownTypeError struct{}

func (e unknownTypeError) Error() string {
	return "unknown type, cannot convert to float64"
}

// parseTierToInt converts tier string ("1", "2", "3") to array index (5, 6, 7).
// Threshold mapping:
// - Tier 1: index 5 (threshold)
// - Tier 2: index 6 (thresholdTwo)
// - Tier 3: index 7 (thresholdThree)
func parseTierToInt(tierStr string) int {
	switch tierStr {
	case "1":
		return 5 // threshold
	case "2":
		return 6 // thresholdTwo
	case "3":
		return 7 // thresholdThree
	default:
		return 5 // Default to tier 1
	}
}
