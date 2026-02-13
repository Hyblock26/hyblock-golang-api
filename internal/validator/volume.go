package validator

import (
	"net/http"
	"strings"

	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/pkg/constants"
)

// AdvanceFilter values for volumeDelta (none or anchor window).
const (
	AdvanceFilterNone     = "none"
	AdvanceFilterAnchor1h = "anchor_1h"
	AdvanceFilterAnchor4h = "anchor_4h"
	AdvanceFilterAnchor1d = "anchor_1d"
)

var validAdvanceFiltersVolumeDelta = map[string]bool{
	AdvanceFilterNone: true, AdvanceFilterAnchor1h: true, AdvanceFilterAnchor4h: true, AdvanceFilterAnchor1d: true,
}

// VolumeDeltaResult holds validated params, advanceFilter, and original open time for slicing after anchor.
type VolumeDeltaResult struct {
	Params           service.IndicatorQueryParams
	AdvanceFilter    string
	OriginalOpenTime int64
}

// BuildVolumeBaseParams builds IndicatorQueryParams from coin, exchange, timeframe, limit, startTime, endTime, sort, marketTypes, bucket (no advanceFilter).
// Used by ValidateVolumeQuery and ValidateVolumeDeltaQuery.
func BuildVolumeBaseParams(coin, exchange, timeframeStr, limitStr, startTimeStr, endTimeStr, sortStr, marketTypesStr, bucketStr string) (service.IndicatorQueryParams, int, string) {
	params, status, msg := validateIndicatorBase(coin, exchange, limitStr, constants.AggregationSum, constants.CatalogTypeOrderflow, marketTypesStr)
	if status != 0 {
		return params, status, msg
	}
	if v, status, msg := optStr(timeframeStr, constants.Timeframe1m, constants.AllowedTimeframes, "timeframe must be one of 1m, 5m, 15m, 1h, 4h, 1d"); status != 0 {
		return service.IndicatorQueryParams{}, status, msg
	} else {
		params.Timeframe = v
	}
	if v, status, msg := optStr(sortStr, constants.SortAsc, constants.AllowedSort, "sort must be either asc or desc"); status != 0 {
		return service.IndicatorQueryParams{}, status, msg
	} else {
		params.Sort = v
	}
	if v, status, msg := optStr(marketTypesStr, constants.MarketTypeAll, constants.AllowedMarketTypesPerpStable, "marketTypes must be one of all, perp_stable, or perp_coin"); status != 0 {
		return service.IndicatorQueryParams{}, status, msg
	} else {
		params.MarketTypes = v
	}
	buckets, status, msg := parseBucket(bucketStr)
	if status != 0 {
		return service.IndicatorQueryParams{}, status, msg
	}
	params.Buckets = buckets
	interval := int64(constants.Intervals[params.Timeframe])
	if interval == 0 {
		interval = 60
	}
	params.Interval = interval
	currentTs := roundDownTimestamp(nowUnix(), interval)
	startPtr, endPtr, status, msg := parseTimeRange(startTimeStr, endTimeStr, interval, currentTs)
	if status != 0 {
		return service.IndicatorQueryParams{}, status, msg
	}
	params.StartTime, params.EndTime = resolveTimeRange(startPtr, endPtr, params.Limit, interval, currentTs)
	return params, 0, ""
}

// ValidateVolumeQuery validates query params for buy volume, sell volume (Python VolumeRequest).
// Params: coin, exchange, timeframe, limit, startTime, endTime, sort, marketTypes, advanceFilter (none|normalize), bucket (1-7 or all, comma-separated).
// aggregationType defaults to sum.
func ValidateVolumeQuery(coin, exchange, timeframeStr, limitStr, startTimeStr, endTimeStr, sortStr, marketTypesStr, advanceFilterStr, bucketStr string) (service.IndicatorQueryParams, int, string) {
	params, status, msg := BuildVolumeBaseParams(coin, exchange, timeframeStr, limitStr, startTimeStr, endTimeStr, sortStr, marketTypesStr, bucketStr)
	if status != 0 {
		return params, status, msg
	}
	if v, status, msg := optStr(advanceFilterStr, constants.AdvanceFilterNone, constants.AllowedAdvanceFilterNoneNormalize, "advanceFilter must be either none or normalize"); status != 0 {
		return service.IndicatorQueryParams{}, status, msg
	} else {
		params.AdvanceFilter = v
	}
	return params, 0, ""
}

// ValidateVolumeDeltaQuery parses query params for /volumeDelta. Same base params as buy volume (timeframe, startTime, endTime, sort, marketTypes, bucket); advanceFilter: none | anchor_1h | anchor_4h | anchor_1d.
// When advanceFilter is an anchor, Params.StartTime is set to last anchor boundary; OriginalOpenTime is the requested window start for slicing.
func ValidateVolumeDeltaQuery(coin, exchange, timeframeStr, limitStr, startTimeStr, endTimeStr, sortStr, marketTypesStr, advanceFilterStr, bucketStr string) (VolumeDeltaResult, int, string) {
	params, status, msg := BuildVolumeBaseParams(coin, exchange, timeframeStr, limitStr, startTimeStr, endTimeStr, sortStr, marketTypesStr, bucketStr)
	if status != 0 {
		return VolumeDeltaResult{}, status, msg
	}
	advanceFilter := AdvanceFilterNone
	if advanceFilterStr != "" {
		advanceFilter = strings.TrimSpace(strings.ToLower(advanceFilterStr))
		if !validAdvanceFiltersVolumeDelta[advanceFilter] {
			return VolumeDeltaResult{}, http.StatusUnprocessableEntity,
				"advanceFilter must be one of none, anchor_1h, anchor_4h, or anchor_1d"
		}
	}
	originalOpenTime := params.StartTime
	if advanceFilter != AdvanceFilterNone {
		sec, ok := constants.AnchorSeconds[advanceFilter]
		if !ok {
			sec = 3600
		}
		params.StartTime = params.StartTime - (params.StartTime % sec)
	}
	return VolumeDeltaResult{Params: params, AdvanceFilter: advanceFilter, OriginalOpenTime: originalOpenTime}, 0, ""
}

// Valid anchor values for anchoredCVD (1h, 4h, 1d).
var validAnchors = map[string]bool{"1h": true, "4h": true, "1d": true}

// AnchoredCVDResult holds validated params, anchor, and original open time for slicing.
type AnchoredCVDResult struct {
	Params           service.IndicatorQueryParams
	Anchor           string
	OriginalOpenTime int64
}

// ValidateAnchoredCVDQuery parses query params for /anchoredCVD. Same params as buy volume except advanceFilter (coin, exchange, timeframe, limit, startTime, endTime, sort, marketTypes, bucket) plus anchor: 1h | 4h | 1d (default 1d).
func ValidateAnchoredCVDQuery(coin, exchange, timeframeStr, limitStr, startTimeStr, endTimeStr, sortStr, marketTypesStr, bucketStr, anchorStr string) (AnchoredCVDResult, int, string) {
	params, status, msg := BuildVolumeBaseParams(coin, exchange, timeframeStr, limitStr, startTimeStr, endTimeStr, sortStr, marketTypesStr, bucketStr)
	if status != 0 {
		return AnchoredCVDResult{}, status, msg
	}
	anchor := "1d"
	if anchorStr != "" {
		anchor = strings.TrimSpace(strings.ToLower(anchorStr))
		if !validAnchors[anchor] {
			return AnchoredCVDResult{}, http.StatusUnprocessableEntity,
				"anchor must be one of 1h, 4h, or 1d"
		}
	}
	originalOpenTime := params.StartTime
	sec, ok := constants.AnchorSeconds[anchor]
	if !ok {
		sec = 86400
	}
	params.StartTime = params.StartTime - (params.StartTime % sec)
	return AnchoredCVDResult{Params: params, Anchor: anchor, OriginalOpenTime: originalOpenTime}, 0, ""
}

// parseBucket parses bucket query param (e.g. "all", "1", "1,2,3"). Returns list of labels (e.g. ["all"] or ["0To100","100To1k"]).
func parseBucket(bucketStr string) ([]string, int, string) {
	if strings.TrimSpace(bucketStr) == "" {
		return []string{"all"}, 0, ""
	}
	parts := strings.Split(bucketStr, ",")
	out := make([]string, 0, len(parts))
	seen := make(map[string]bool)
	for _, p := range parts {
		k := strings.TrimSpace(strings.ToLower(p))
		if k == "" {
			continue
		}
		if !constants.AllowedBucketKeys[k] {
			return nil, http.StatusUnprocessableEntity, "bucket must be one of 1, 2, 3, 4, 5, 6, 7, or all (comma-separated). Received: " + bucketStr
		}
		label := constants.BucketLabels[k]
		if label == "" {
			label = k
		}
		if k == "all" {
			return []string{"all"}, 0, ""
		}
		if !seen[label] {
			seen[label] = true
			out = append(out, label)
		}
	}
	if len(out) == 0 {
		return []string{"all"}, 0, ""
	}
	return out, 0, ""
}
