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

// AnchoredCVDResult holds validated params, anchor, and original open time for slicing.
type AnchoredCVDResult struct {
	Params           service.IndicatorQueryParams
	Anchor           string
	OriginalOpenTime int64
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
