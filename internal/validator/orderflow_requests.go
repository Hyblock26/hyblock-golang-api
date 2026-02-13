// Package validator: orderflow request structs use go-playground/validator for param validation.
//
// # Bind, Validate, Transform
//
//   - Bind: Reads query params into a request struct and applies defaults (e.g. timeframe=1m, limit=50).
//     No validation; only parsing and defaulting.
//
//   - Validate: Runs go-validator struct tags (required, oneof, number, min). This is the single place
//     for format/enum validation. Returns (status, message) on failure.
//
//   - Transform: Converts the validated struct into service params. It does resolution only:
//     catalog (which exchanges, is coin allowed), bucket string → bucket labels, time strings →
//     start/end timestamps. It does NOT re-validate enums or required fields. It can still return
//     errors when resolution fails (e.g. "Invalid exchange(s)", "bucket must be one of...",
//     "startTime should not be a future date")—these are transformation/parsing failures, not
//     duplicate validation. Bucket has no struct tag, so bucket format is checked only in Transform
//     (parseBucket). Catalog and time-range rules exist only in Transform.
//
// Handler flow (catalogType selects which coin catalog to use per endpoint):
//
//	req := validator.BindOrderflowVolumeRequest(r.URL.Query())
//	if status, msg := validator.ValidateOrderflowVolumeRequest(req); status != 0 { ... }
//	params, status, msg := validator.TransformOrderflowVolumeRequest(req, constants.CatalogTypeBuyVolume)
package validator

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/internal/catalog"
	"bitbucket.org/hyblock/go-api/pkg/constants"
	"github.com/go-playground/validator/v10"
)

// OrderflowVolumeRequest is the raw request for buy volume, sell volume, volume ratio (orderflow with bucket).
// Validation is done via go-validator tags; transformation to service params is separate.
type OrderflowVolumeRequest struct {
	Coin          string `form:"coin" validate:"required,min=1"`
	Exchange      string `form:"exchange"`
	Timeframe     string `form:"timeframe" validate:"omitempty,oneof=1m 5m 15m 1h 4h 1d"`
	Limit         int    `form:"limit" validate:"omitempty,oneof=5 10 20 50 100 500 1000"`
	StartTime     string `form:"startTime" validate:"omitempty,number"`
	EndTime       string `form:"endTime" validate:"omitempty,number"`
	Sort          string `form:"sort" validate:"omitempty,oneof=asc desc"`
	MarketTypes   string `form:"marketTypes" validate:"omitempty,oneof=all perp_stable perp_coin"`
	AdvanceFilter string `form:"advanceFilter" validate:"omitempty,oneof=none normalize"`
	Bucket        string `form:"bucket"`
}

// VolumeDeltaRequest is for /volumeDelta. Embeds OrderflowVolumeRequest but overrides AdvanceFilter
// so validation uses oneof=none anchor_1h anchor_4h anchor_1d (tags only).
type VolumeDeltaRequest struct {
	OrderflowVolumeRequest
	AdvanceFilter string `form:"advanceFilter" validate:"omitempty,oneof=none anchor_1h anchor_4h anchor_1d"` // shadows embedded; volume-delta allowed values
}

// AnchoredCVDRequest is for /anchoredCVD; uses anchor instead of advanceFilter.
type AnchoredCVDRequest struct {
	Coin        string `form:"coin" validate:"required,min=1"`
	Exchange    string `form:"exchange"`
	Timeframe   string `form:"timeframe" validate:"omitempty,oneof=1m 5m 15m 1h 4h 1d"`
	Limit       int    `form:"limit" validate:"omitempty,oneof=5 10 20 50 100 500 1000"`
	StartTime   string `form:"startTime" validate:"omitempty,number"`
	EndTime     string `form:"endTime" validate:"omitempty,number"`
	Sort        string `form:"sort" validate:"omitempty,oneof=asc desc"`
	MarketTypes string `form:"marketTypes" validate:"omitempty,oneof=all perp_stable perp_coin"`
	Bucket      string `form:"bucket"`
	Anchor      string `form:"anchor" validate:"omitempty,oneof=1h 4h 1d"`
}

// OrderflowNoBucketRequest is for botTracker, transferOfContracts, participationRatio (no bucket).
type OrderflowNoBucketRequest struct {
	Coin          string `form:"coin" validate:"required,min=1"`
	Exchange      string `form:"exchange"`
	Timeframe     string `form:"timeframe" validate:"omitempty,oneof=1m 5m 15m 1h 4h 1d"`
	Limit         int    `form:"limit" validate:"omitempty,oneof=5 10 20 50 100 500 1000"`
	StartTime     string `form:"startTime" validate:"omitempty,number"`
	EndTime       string `form:"endTime" validate:"omitempty,number"`
	Sort          string `form:"sort" validate:"omitempty,oneof=asc desc"`
	MarketTypes   string `form:"marketTypes" validate:"omitempty,oneof=all perp_stable perp_coin"`
	AdvanceFilter string `form:"advanceFilter" validate:"omitempty,oneof=none normalize"`
}

// SlippageRequest adds TradeType to OrderflowNoBucketRequest.
type SlippageRequest struct {
	OrderflowNoBucketRequest
	TradeType string `form:"tradeType" validate:"omitempty,oneof=all buy sell"`
}

var defaultValidate = validator.New()

// BindOrderflowVolumeRequest fills OrderflowVolumeRequest from query and applies defaults.
func BindOrderflowVolumeRequest(q url.Values) *OrderflowVolumeRequest {
	req := &OrderflowVolumeRequest{
		Coin:          strings.TrimSpace(strings.ToLower(q.Get("coin"))),
		Exchange:      strings.TrimSpace(q.Get("exchange")),
		Timeframe:     strings.TrimSpace(strings.ToLower(q.Get("timeframe"))),
		Limit:         0,
		StartTime:     strings.TrimSpace(q.Get("startTime")),
		EndTime:       strings.TrimSpace(q.Get("endTime")),
		Sort:          strings.TrimSpace(strings.ToLower(q.Get("sort"))),
		MarketTypes:   strings.TrimSpace(strings.ToLower(q.Get("marketTypes"))),
		AdvanceFilter: strings.TrimSpace(strings.ToLower(q.Get("advanceFilter"))),
		Bucket:        strings.TrimSpace(q.Get("bucket")),
	}
	if req.Timeframe == "" {
		req.Timeframe = constants.Timeframe1m
	}
	if req.Sort == "" {
		req.Sort = constants.SortAsc
	}
	if req.MarketTypes == "" {
		req.MarketTypes = constants.MarketTypeAll
	}
	if req.AdvanceFilter == "" {
		req.AdvanceFilter = constants.AdvanceFilterNone
	}
	if l := q.Get("limit"); l != "" {
		if n, err := strconv.Atoi(strings.TrimSpace(l)); err == nil {
			req.Limit = n
		}
	}
	if req.Limit == 0 {
		req.Limit = constants.DefaultLimit
	}
	return req
}

// ValidateOrderflowVolumeRequest runs go-validator on the request. Returns (httpStatus, message); 0 means valid.
func ValidateOrderflowVolumeRequest(req *OrderflowVolumeRequest) (int, string) {
	if err := defaultValidate.Struct(req); err != nil {
		if errs, ok := err.(validator.ValidationErrors); ok && len(errs) > 0 {
			e := errs[0]
			return http.StatusUnprocessableEntity, fieldErrorToMessage(e)
		}
		return http.StatusUnprocessableEntity, err.Error()
	}
	return 0, ""
}

// TransformOrderflowVolumeRequest converts validated request to service params.
// catalogType selects which coin catalog to use (e.g. CatalogTypeBuyVolume, CatalogTypeOrderflow). Empty defaults to CatalogTypeOrderflow.
func TransformOrderflowVolumeRequest(req *OrderflowVolumeRequest, catalogType string) (service.IndicatorQueryParams, int, string) {
	return toOrderflowParamsFromVolumeRequest(req.Coin, req.Exchange, req.MarketTypes, req.Limit, req.Timeframe, req.Sort, req.AdvanceFilter, req.Bucket, req.StartTime, req.EndTime, catalogType)
}

// BindOrderflowNoBucketRequest fills OrderflowNoBucketRequest from query with defaults.
func BindOrderflowNoBucketRequest(q url.Values) *OrderflowNoBucketRequest {
	req := &OrderflowNoBucketRequest{
		Coin:          strings.TrimSpace(strings.ToLower(q.Get("coin"))),
		Exchange:      strings.TrimSpace(q.Get("exchange")),
		Timeframe:     strings.TrimSpace(strings.ToLower(q.Get("timeframe"))),
		Limit:         0,
		StartTime:     strings.TrimSpace(q.Get("startTime")),
		EndTime:       strings.TrimSpace(q.Get("endTime")),
		Sort:          strings.TrimSpace(strings.ToLower(q.Get("sort"))),
		MarketTypes:   strings.TrimSpace(strings.ToLower(q.Get("marketTypes"))),
		AdvanceFilter: strings.TrimSpace(strings.ToLower(q.Get("advanceFilter"))),
	}
	if req.Timeframe == "" {
		req.Timeframe = constants.Timeframe1m
	}
	if req.Sort == "" {
		req.Sort = constants.SortAsc
	}
	if req.MarketTypes == "" {
		req.MarketTypes = constants.MarketTypeAll
	}
	if req.AdvanceFilter == "" {
		req.AdvanceFilter = constants.AdvanceFilterNone
	}
	if l := q.Get("limit"); l != "" {
		if n, err := strconv.Atoi(strings.TrimSpace(l)); err == nil {
			req.Limit = n
		}
	}
	if req.Limit == 0 {
		req.Limit = constants.DefaultLimit
	}
	return req
}

// ValidateOrderflowNoBucketRequest runs go-validator on the request.
func ValidateOrderflowNoBucketRequest(req *OrderflowNoBucketRequest) (int, string) {
	if err := defaultValidate.Struct(req); err != nil {
		if errs, ok := err.(validator.ValidationErrors); ok && len(errs) > 0 {
			return http.StatusUnprocessableEntity, fieldErrorToMessage(errs[0])
		}
		return http.StatusUnprocessableEntity, err.Error()
	}
	return 0, ""
}

// TransformOrderflowNoBucketRequest converts to service params (e.g. botTracker, TOC, participationRatio).
// catalogType selects which coin catalog to use. Empty defaults to CatalogTypeOrderflow.
func TransformOrderflowNoBucketRequest(req *OrderflowNoBucketRequest, catalogType string) (service.IndicatorQueryParams, int, string) {
	return toOrderflowParamsFromVolumeRequest(req.Coin, req.Exchange, req.MarketTypes, req.Limit, req.Timeframe, req.Sort, req.AdvanceFilter, "all", req.StartTime, req.EndTime, catalogType)
}

// BindVolumeDeltaRequest fills VolumeDeltaRequest from query; advanceFilter defaults to none.
func BindVolumeDeltaRequest(q url.Values) *VolumeDeltaRequest {
	base := BindOrderflowVolumeRequest(q)
	advance := strings.TrimSpace(strings.ToLower(q.Get("advanceFilter")))
	if advance == "" {
		advance = AdvanceFilterNone
	}
	return &VolumeDeltaRequest{
		OrderflowVolumeRequest: *base,
		AdvanceFilter:          advance,
	}
}

// ValidateVolumeDeltaRequest runs go-validator on the request (tags only).
func ValidateVolumeDeltaRequest(req *VolumeDeltaRequest) (int, string) {
	if err := defaultValidate.Struct(req); err != nil {
		if errs, ok := err.(validator.ValidationErrors); ok && len(errs) > 0 {
			return http.StatusUnprocessableEntity, fieldErrorToMessage(errs[0])
		}
		return http.StatusUnprocessableEntity, err.Error()
	}
	return 0, ""
}

// TransformVolumeDeltaRequest converts to VolumeDeltaResult (transformation only; tags are source of truth).
// catalogType selects which coin catalog to use (e.g. CatalogTypeVolumeDelta). Empty defaults to CatalogTypeOrderflow.
func TransformVolumeDeltaRequest(req *VolumeDeltaRequest, catalogType string) (VolumeDeltaResult, int, string) {
	params, status, msg := toOrderflowParamsFromVolumeRequest(req.Coin, req.Exchange, req.MarketTypes, req.Limit, req.Timeframe, req.Sort, req.AdvanceFilter, req.Bucket, req.StartTime, req.EndTime, catalogType)
	if status != 0 {
		return VolumeDeltaResult{}, status, msg
	}
	advanceFilter := req.AdvanceFilter
	if advanceFilter == "" {
		advanceFilter = AdvanceFilterNone
	}
	originalOpenTime := params.StartTime
	if advanceFilter != AdvanceFilterNone {
		sec := constants.AnchorSeconds[advanceFilter]
		if sec == 0 {
			sec = 3600
		}
		params.StartTime = params.StartTime - (params.StartTime % sec)
	}
	return VolumeDeltaResult{Params: params, AdvanceFilter: advanceFilter, OriginalOpenTime: originalOpenTime}, 0, ""
}

// BindAnchoredCVDRequest fills from query.
func BindAnchoredCVDRequest(q url.Values) *AnchoredCVDRequest {
	return &AnchoredCVDRequest{
		Coin:        strings.TrimSpace(strings.ToLower(q.Get("coin"))),
		Exchange:    strings.TrimSpace(q.Get("exchange")),
		Timeframe:   defaultStr(strings.TrimSpace(strings.ToLower(q.Get("timeframe"))), constants.Timeframe1m),
		Limit:       parseIntDefault(q.Get("limit"), constants.DefaultLimit),
		StartTime:   strings.TrimSpace(q.Get("startTime")),
		EndTime:     strings.TrimSpace(q.Get("endTime")),
		Sort:        defaultStr(strings.TrimSpace(strings.ToLower(q.Get("sort"))), constants.SortAsc),
		MarketTypes: defaultStr(strings.TrimSpace(strings.ToLower(q.Get("marketTypes"))), constants.MarketTypeAll),
		Bucket:      strings.TrimSpace(q.Get("bucket")),
		Anchor:      defaultStr(strings.TrimSpace(strings.ToLower(q.Get("anchor"))), "1d"),
	}
}

func defaultStr(v, d string) string {
	if v == "" {
		return d
	}
	return v
}

func parseIntDefault(s string, d int) int {
	s = strings.TrimSpace(s)
	if s == "" {
		return d
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return d
	}
	return n
}

// ValidateAnchoredCVDRequest runs validator on AnchoredCVDRequest.
func ValidateAnchoredCVDRequest(req *AnchoredCVDRequest) (int, string) {
	if err := defaultValidate.Struct(req); err != nil {
		if errs, ok := err.(validator.ValidationErrors); ok && len(errs) > 0 {
			return http.StatusUnprocessableEntity, fieldErrorToMessage(errs[0])
		}
		return http.StatusUnprocessableEntity, err.Error()
	}
	return 0, ""
}

// TransformAnchoredCVDRequest converts to AnchoredCVDResult (transformation only; tags are source of truth).
// catalogType selects which coin catalog to use (e.g. CatalogTypeCVD). Empty defaults to CatalogTypeOrderflow.
func TransformAnchoredCVDRequest(req *AnchoredCVDRequest, catalogType string) (AnchoredCVDResult, int, string) {
	params, status, msg := toOrderflowParamsFromVolumeRequest(req.Coin, req.Exchange, req.MarketTypes, req.Limit, req.Timeframe, req.Sort, constants.AdvanceFilterNone, req.Bucket, req.StartTime, req.EndTime, catalogType)
	if status != 0 {
		return AnchoredCVDResult{}, status, msg
	}
	anchor := req.Anchor
	originalOpenTime := params.StartTime
	sec := constants.AnchorSeconds[anchor]
	if sec == 0 {
		sec = 86400
	}
	params.StartTime = params.StartTime - (params.StartTime % sec)
	return AnchoredCVDResult{Params: params, Anchor: anchor, OriginalOpenTime: originalOpenTime}, 0, ""
}

// BindSlippageRequest fills SlippageRequest from query.
func BindSlippageRequest(q url.Values) *SlippageRequest {
	base := BindOrderflowNoBucketRequest(q)
	tradeType := strings.TrimSpace(strings.ToLower(q.Get("tradeType")))
	if tradeType == "" {
		tradeType = constants.TradeTypeAll
	}
	return &SlippageRequest{
		OrderflowNoBucketRequest: *base,
		TradeType:                tradeType,
	}
}

// ValidateSlippageRequest runs validator.
func ValidateSlippageRequest(req *SlippageRequest) (int, string) {
	if status, msg := ValidateOrderflowNoBucketRequest(&req.OrderflowNoBucketRequest); status != 0 {
		return status, msg
	}
	if err := defaultValidate.Struct(req); err != nil {
		if errs, ok := err.(validator.ValidationErrors); ok && len(errs) > 0 {
			return http.StatusUnprocessableEntity, fieldErrorToMessage(errs[0])
		}
		return http.StatusUnprocessableEntity, err.Error()
	}
	return 0, ""
}

// TransformSlippageRequest converts to service params with TradeType.
func TransformSlippageRequest(req *SlippageRequest, catalogType string) (service.IndicatorQueryParams, int, string) {
	params, status, msg := TransformOrderflowNoBucketRequest(&req.OrderflowNoBucketRequest, catalogType)
	if status != 0 {
		return params, status, msg
	}
	params.TradeType = req.TradeType
	return params, 0, ""
}

// PreviousLevelRequest is for /pdLevels, /pwLevels, /pmLevels (same params as klines: single exchange, timeframe, limit, startTime, endTime, sort, advanceFilter).
type PreviousLevelRequest struct {
	Coin          string `form:"coin" validate:"required,min=1"`
	Exchange      string `form:"exchange"`
	Timeframe     string `form:"timeframe" validate:"omitempty,oneof=1m 5m 15m 1h 4h 1d"`
	Limit         int    `form:"limit" validate:"omitempty,oneof=5 10 20 50 100 500 1000"`
	StartTime     string `form:"startTime" validate:"omitempty,number"`
	EndTime       string `form:"endTime" validate:"omitempty,number"`
	Sort          string `form:"sort" validate:"omitempty,oneof=asc desc"`
	AdvanceFilter string `form:"advanceFilter" validate:"omitempty,oneof=none normalize"`
}

// BindPreviousLevelRequest fills PreviousLevelRequest from query with defaults.
func BindPreviousLevelRequest(q url.Values) *PreviousLevelRequest {
	req := &PreviousLevelRequest{
		Coin:          strings.TrimSpace(strings.ToLower(q.Get("coin"))),
		Exchange:      strings.TrimSpace(q.Get("exchange")),
		Timeframe:     strings.TrimSpace(strings.ToLower(q.Get("timeframe"))),
		StartTime:     strings.TrimSpace(q.Get("startTime")),
		EndTime:       strings.TrimSpace(q.Get("endTime")),
		Sort:          strings.TrimSpace(strings.ToLower(q.Get("sort"))),
		AdvanceFilter: strings.TrimSpace(strings.ToLower(q.Get("advanceFilter"))),
	}
	if req.Timeframe == "" {
		req.Timeframe = constants.Timeframe1m
	}
	if req.Sort == "" {
		req.Sort = constants.SortAsc
	}
	if req.AdvanceFilter == "" {
		req.AdvanceFilter = constants.AdvanceFilterNone
	}
	if l := q.Get("limit"); l != "" {
		if n, err := strconv.Atoi(strings.TrimSpace(l)); err == nil {
			req.Limit = n
		}
	}
	if req.Limit == 0 {
		req.Limit = constants.DefaultLimit
	}
	return req
}

// ValidatePreviousLevelRequest runs go-validator on the request.
func ValidatePreviousLevelRequest(req *PreviousLevelRequest) (int, string) {
	if err := defaultValidate.Struct(req); err != nil {
		if errs, ok := err.(validator.ValidationErrors); ok && len(errs) > 0 {
			return http.StatusUnprocessableEntity, fieldErrorToMessage(errs[0])
		}
		return http.StatusUnprocessableEntity, err.Error()
	}
	return 0, ""
}

// TransformPreviousLevelRequest converts validated request to KlinesParams (single exchange; used by previous level service).
// Previous levels are stored in 1d bins (Python: collection_interval_in_second=86400), so we resolve the time range
// using interval 86400 regardless of request timeframe—matching Python behavior where the DB/Redis query uses 1d.
func TransformPreviousLevelRequest(req *PreviousLevelRequest) (service.KlinesParams, int, string) {
	params, status, msg := toKlinesParams(req.Coin, req.Exchange, req.Limit, req.Timeframe, req.Sort, req.AdvanceFilter, req.StartTime, req.EndTime)
	if status != 0 {
		return params, status, msg
	}
	// Force 1d interval so start/end span full days and Mongo (1d $dateTrunc) returns data.
	const interval1d = 86400
	params.Interval = interval1d
	currentTs := roundDownTimestamp(nowUnix(), interval1d)
	startPtr, endPtr, status, msg := parseTimeRange(req.StartTime, req.EndTime, interval1d, currentTs)
	if status != 0 {
		return params, status, msg
	}
	params.StartTime, params.EndTime = resolveTimeRange(startPtr, endPtr, params.Limit, interval1d, currentTs)
	return params, 0, ""
}

func fieldErrorToMessage(e validator.FieldError) string {
	switch e.Tag() {
	case "required":
		return e.Field() + " is required"
	case "oneof":
		return e.Field() + " must be one of: " + e.Param()
	case "min":
		return e.Field() + " must be at least " + e.Param()
	case "number":
		return e.Field() + " must be a valid number"
	default:
		return e.Field() + " failed validation: " + e.Tag()
	}
}

// toOrderflowParamsFromVolumeRequest does transformation only: catalog resolution, time range, bucket.
// catalogType selects which coin catalog to use; empty defaults to CatalogTypeOrderflow.
func toOrderflowParamsFromVolumeRequest(coin, exchange, marketTypes string, limit int, timeframe, sort, advanceFilter, bucketStr, startTimeStr, endTimeStr, catalogType string) (service.IndicatorQueryParams, int, string) {
	p := service.IndicatorQueryParams{
		Coin: coin, Limit: limit, Timeframe: timeframe, Sort: sort, MarketTypes: marketTypes, AdvanceFilter: advanceFilter,
	}
	catalogCoins := catalog.GetCatalog(catalogType)
	allowedByMarketType := constants.MarketTypeExchanges[p.MarketTypes]
	if allowedByMarketType == nil {
		allowedByMarketType = constants.MarketTypeExchanges[constants.MarketTypeAll]
	}

	exchanges := parseExchangesWithRequested(exchange)

	var invalid, invalidPair []string
	if len(exchanges) == 0 {
		for ex := range catalogCoins {
			if allowedByMarketType[ex] && catalogCoins[ex][coin] {
				p.Exchanges = append(p.Exchanges, ex)
			}
		}
		if len(p.Exchanges) == 0 {
			return p, http.StatusUnprocessableEntity, "No exchanges available in '" + p.MarketTypes + "' market for this coin"
		}
	} else {
		for _, part := range exchanges {
			ex := part.Canonical
			req := part.Requested
			allowed, inCatalog := catalogCoins[ex]
			if !inCatalog {
				invalid = append(invalid, req)
				continue
			}
			if !allowed[coin] {
				invalidPair = append(invalidPair, coin+"@"+req)
				continue
			}
			if allowedByMarketType != nil && !allowedByMarketType[ex] {
				return p, http.StatusUnprocessableEntity, req + " is not a valid exchange in the " + p.MarketTypes + " marketTypes"
			}
			p.Exchanges = append(p.Exchanges, ex)
		}
		if len(invalid) > 0 {
			return p, http.StatusUnprocessableEntity, "Invalid exchange(s): " + strings.Join(invalid, ", ")
		}
		if len(invalidPair) > 0 {
			return p, http.StatusUnprocessableEntity, "Invalid coin '" + coin + "'. Not supported on exchange(s): " + strings.Join(invalidPair, ", ")
		}
	}

	buckets, status, msg := parseBucket(bucketStr)
	if status != 0 {
		return p, status, msg
	}
	p.Buckets = buckets
	interval := int64(constants.Intervals[p.Timeframe])
	if interval == 0 {
		interval = 60
	}
	p.Interval = interval
	currentTs := roundDownTimestamp(nowUnix(), interval)
	startPtr, endPtr, status, msg := parseTimeRange(startTimeStr, endTimeStr, interval, currentTs)
	if status != 0 {
		return p, status, msg
	}
	p.StartTime, p.EndTime = resolveTimeRange(startPtr, endPtr, p.Limit, interval, currentTs)
	return p, 0, ""
}
