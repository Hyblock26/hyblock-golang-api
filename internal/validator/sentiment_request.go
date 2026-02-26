package validator

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"bitbucket.org/hyblock/go-api/internal/api/pipeline"
	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/internal/catalog"
	"bitbucket.org/hyblock/go-api/pkg/constants"
)

// -------------------------------- Margin Lending Ratio Request --------------------------------
type MarginLendingRatioRequest struct {
	IndicatorBaseParams

	AdvanceFilter string `form:"advanceFilter" validate:"omitempty,oneof=none normalize"`

	CatalogType string
	Params      service.IndicatorQueryParams
}

func (req *MarginLendingRatioRequest) Bind(r *http.Request) error {
	q := r.URL.Query()
	fillIndicatorBase(q, &req.IndicatorBaseParams)
	req.AdvanceFilter = strings.TrimSpace(strings.ToLower(q.Get("advanceFilter")))
	return nil
}

func (req *MarginLendingRatioRequest) SetDefaults() {
	setIndicatorBaseDefaults(&req.IndicatorBaseParams)
	if req.AdvanceFilter == "" {
		req.AdvanceFilter = AdvanceFilterNone
	}
}

func (req *MarginLendingRatioRequest) Validate() error {
	status, msg := validateStruct(req)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	return nil
}

func (req *MarginLendingRatioRequest) Transform() error {
	catalogType := req.CatalogType
	exchanges, status, msg := resolveExchangesForCatalog(req.Exchange, req.Coin, catalogType, "")
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	if len(exchanges) != 1 {
		return &pipeline.PipelineError{Status: http.StatusUnprocessableEntity, Message: "Only a single exchange is allowed for this endpoint"}
	}
	p := service.IndicatorQueryParams{
		Coin: req.Coin, Exchanges: exchanges, Limit: req.Limit, Timeframe: req.Timeframe, Sort: req.Sort,
		AdvanceFilter: req.AdvanceFilter,
	}
	intervalDur := constants.IntervalDuration(req.Timeframe)
	currentTs := time.Now().UTC().Truncate(intervalDur)
	startPtr, endPtr, status, msg := parseTimeRange(req.StartTime, req.EndTime, intervalDur, currentTs)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	p.StartTime, p.EndTime = resolveTimeRange(startPtr, endPtr, p.Limit, intervalDur, currentTs)
	p.Interval = intervalDur
	if req.AdvanceFilter != AdvanceFilterNone {
		if sec, ok := constants.AnchorSeconds(req.AdvanceFilter); ok && sec > 0 {
			u := p.StartTime.Unix()
			p.StartTime = time.Unix(u-(u%sec), 0).UTC()
		}
	}
	req.Params = p
	return nil
}

type FearAndGreedRequest struct {
	Timeframe     string `form:"timeframe" validate:"omitempty,oneof=1m 5m 15m 1h 4h 1d"`
	Limit         int    `form:"limit" validate:"omitempty,oneof=5 10 20 50 100 500 1000"`
	StartTime     string `form:"startTime" validate:"omitempty,number"`
	EndTime       string `form:"endTime" validate:"omitempty,number"`
	Sort          string `form:"sort" validate:"omitempty,oneof=asc desc"`
	AdvanceFilter string `form:"advanceFilter" validate:"omitempty,oneof=none normalize"`

	CatalogType string
	Params      service.FearAndGreedParams
}

func (req *FearAndGreedRequest) Bind(r *http.Request) error {
	q := r.URL.Query()
	req.Timeframe = strings.TrimSpace(strings.ToLower(q.Get("timeframe")))
	req.StartTime = strings.TrimSpace(q.Get("startTime"))
	req.EndTime = strings.TrimSpace(q.Get("endTime"))
	req.Sort = strings.TrimSpace(strings.ToLower(q.Get("sort")))
	req.AdvanceFilter = strings.TrimSpace(strings.ToLower(q.Get("advanceFilter")))
	if l := q.Get("limit"); l != "" {
		if n, err := strconv.Atoi(strings.TrimSpace(l)); err == nil {
			req.Limit = n
		}
	}
	return nil
}

func (req *FearAndGreedRequest) SetDefaults() {
	if req.Timeframe == "" {
		req.Timeframe = constants.Timeframe1m
	}
	if req.Sort == "" {
		req.Sort = constants.SortAsc
	}
	if req.AdvanceFilter == "" {
		req.AdvanceFilter = constants.AdvanceFilterNone
	}
	if req.Limit == 0 {
		req.Limit = constants.DefaultLimit
	}
}

func (req *FearAndGreedRequest) Validate() error {
	status, msg := validateStruct(req)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}

	return nil
}

func (req *FearAndGreedRequest) Transform() error {
	params, status, msg := toFearAndGreedParams(req.Limit, req.Timeframe, req.Sort, req.AdvanceFilter, req.StartTime, req.EndTime)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	req.Params = params
	return nil
}

func toFearAndGreedParams(limit int, timeframe, sort, advanceFilter, startTimeStr, endTimeStr string) (service.FearAndGreedParams, int, string) {
	var out service.FearAndGreedParams
	out.Limit = limit
	out.Timeframe = timeframe
	out.Sort = sort
	out.AdvanceFilter = advanceFilter

	intervalDur := constants.IntervalDuration(out.Timeframe)
	currentTs := time.Now().UTC().Truncate(intervalDur)
	startPtr, endPtr, status, msg := parseTimeRange(startTimeStr, endTimeStr, intervalDur, currentTs)
	if status != 0 {
		return out, status, msg
	}
	st, et := resolveTimeRange(startPtr, endPtr, out.Limit, intervalDur, currentTs)
	out.StartTime = st.Unix()
	out.EndTime = et.Unix()
	out.Interval = int64(intervalDur.Seconds())
	return out, 0, ""
}

type UserBotRatioRequest struct {
	Timeframe     string `form:"timeframe" validate:"omitempty,oneof=1m 5m 15m 1h 4h 1d"`
	Limit         int    `form:"limit" validate:"omitempty,oneof=5 10 20 50 100 500 1000"`
	StartTime     string `form:"startTime" validate:"omitempty,number"`
	EndTime       string `form:"endTime" validate:"omitempty,number"`
	Sort          string `form:"sort" validate:"omitempty,oneof=asc desc"`
	AdvanceFilter string `form:"advanceFilter" validate:"omitempty,oneof=none normalize"`

	CatalogType string
	Params      service.UserBotRatioParams
}

func (req *UserBotRatioRequest) Bind(r *http.Request) error {
	q := r.URL.Query()
	req.Timeframe = strings.TrimSpace(strings.ToLower(q.Get("timeframe")))
	req.StartTime = strings.TrimSpace(q.Get("startTime"))
	req.EndTime = strings.TrimSpace(q.Get("endTime"))
	req.Sort = strings.TrimSpace(strings.ToLower(q.Get("sort")))
	req.AdvanceFilter = strings.TrimSpace(strings.ToLower(q.Get("advanceFilter")))
	if l := q.Get("limit"); l != "" {
		if n, err := strconv.Atoi(strings.TrimSpace(l)); err == nil {
			req.Limit = n
		}
	}
	return nil
}

func (req *UserBotRatioRequest) SetDefaults() {
	if req.Timeframe == "" {
		req.Timeframe = constants.Timeframe1m
	}
	if req.Sort == "" {
		req.Sort = constants.SortAsc
	}
	if req.AdvanceFilter == "" {
		req.AdvanceFilter = constants.AdvanceFilterNone
	}
	if req.Limit == 0 {
		req.Limit = constants.DefaultLimit
	}
}

func (req *UserBotRatioRequest) Validate() error {
	status, msg := validateStruct(req)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}

	return nil
}

func (req *UserBotRatioRequest) Transform() error {
	params, status, msg := toUserBotRatioParams(req.Limit, req.Timeframe, req.Sort, req.AdvanceFilter, req.StartTime, req.EndTime)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	req.Params = params
	return nil
}

func toUserBotRatioParams(limit int, timeframe, sort, advanceFilter, startTimeStr, endTimeStr string) (service.UserBotRatioParams, int, string) {
	var out service.UserBotRatioParams
	out.Limit = limit
	out.Timeframe = timeframe
	out.Sort = sort
	out.AdvanceFilter = advanceFilter

	intervalDur := constants.IntervalDuration(out.Timeframe)
	currentTs := time.Now().UTC().Truncate(intervalDur)
	startPtr, endPtr, status, msg := parseTimeRange(startTimeStr, endTimeStr, intervalDur, currentTs)
	if status != 0 {
		return out, status, msg
	}
	st, et := resolveTimeRange(startPtr, endPtr, out.Limit, intervalDur, currentTs)
	out.StartTime = st.Unix()
	out.EndTime = et.Unix()
	out.Interval = int64(intervalDur.Seconds())
	return out, 0, ""
}

type StableCoinPremiumRequest struct {
	Timeframe     string `form:"timeframe" validate:"omitempty,oneof=1m 5m 15m 1h 4h 1d"`
	Limit         int    `form:"limit" validate:"omitempty,oneof=5 10 20 50 100 500 1000"`
	StartTime     string `form:"startTime" validate:"omitempty,number"`
	EndTime       string `form:"endTime" validate:"omitempty,number"`
	Sort          string `form:"sort" validate:"omitempty,oneof=asc desc"`
	AdvanceFilter string `form:"advanceFilter" validate:"omitempty,oneof=none normalize"`

	CatalogType string
	Params      service.StableCoinPremiumParams
}

func (req *StableCoinPremiumRequest) Bind(r *http.Request) error {
	q := r.URL.Query()
	req.Timeframe = strings.TrimSpace(strings.ToLower(q.Get("timeframe")))
	req.StartTime = strings.TrimSpace(q.Get("startTime"))
	req.EndTime = strings.TrimSpace(q.Get("endTime"))
	req.Sort = strings.TrimSpace(strings.ToLower(q.Get("sort")))
	req.AdvanceFilter = strings.TrimSpace(strings.ToLower(q.Get("advanceFilter")))
	if l := q.Get("limit"); l != "" {
		if n, err := strconv.Atoi(strings.TrimSpace(l)); err == nil {
			req.Limit = n
		}
	}
	return nil
}

func (req *StableCoinPremiumRequest) SetDefaults() {
	if req.Timeframe == "" {
		req.Timeframe = constants.Timeframe1m
	}
	if req.Sort == "" {
		req.Sort = constants.SortAsc
	}
	if req.AdvanceFilter == "" {
		req.AdvanceFilter = constants.AdvanceFilterNone
	}
	if req.Limit == 0 {
		req.Limit = constants.DefaultLimit
	}
}

func (req *StableCoinPremiumRequest) Validate() error {
	status, msg := validateStruct(req)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}

	return nil
}

func (req *StableCoinPremiumRequest) Transform() error {
	params, status, msg := toStableCoinPremiumParams(req.Limit, req.Timeframe, req.Sort, req.AdvanceFilter, req.StartTime, req.EndTime)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	req.Params = params
	return nil
}

func toStableCoinPremiumParams(limit int, timeframe, sort, advanceFilter, startTimeStr, endTimeStr string) (service.StableCoinPremiumParams, int, string) {
	var out service.StableCoinPremiumParams
	out.Limit = limit
	out.Timeframe = timeframe
	out.Sort = sort
	out.AdvanceFilter = advanceFilter

	intervalDur := constants.IntervalDuration(out.Timeframe)
	currentTs := time.Now().UTC().Truncate(intervalDur)
	startPtr, endPtr, status, msg := parseTimeRange(startTimeStr, endTimeStr, intervalDur, currentTs)
	if status != 0 {
		return out, status, msg
	}
	st, et := resolveTimeRange(startPtr, endPtr, out.Limit, intervalDur, currentTs)
	out.StartTime = st.Unix()
	out.EndTime = et.Unix()
	out.Interval = int64(intervalDur.Seconds())
	return out, 0, ""
}

type LeaderboardRequest struct {
	Timeframe     string `form:"timeframe" validate:"omitempty,oneof=1m 5m 15m 1h 4h 1d"`
	Limit         int    `form:"limit" validate:"omitempty,oneof=5 10 20 50 100 500 1000"`
	StartTime     string `form:"startTime" validate:"omitempty,number"`
	EndTime       string `form:"endTime" validate:"omitempty,number"`
	Sort          string `form:"sort" validate:"omitempty,oneof=asc desc"`
	AdvanceFilter string `form:"advanceFilter" validate:"omitempty,oneof=none normalize"`
	User          string `form:"user" validate:"omitempty"`
	CatalogType   string
	Params        service.LeaderboardParams
}

func (req *LeaderboardRequest) Bind(r *http.Request) error {
	q := r.URL.Query()
	req.Timeframe = strings.TrimSpace(strings.ToLower(q.Get("timeframe")))
	req.StartTime = strings.TrimSpace(q.Get("startTime"))
	req.EndTime = strings.TrimSpace(q.Get("endTime"))
	req.Sort = strings.TrimSpace(strings.ToLower(q.Get("sort")))
	req.AdvanceFilter = strings.TrimSpace(strings.ToLower(q.Get("advanceFilter")))
	req.User = strings.TrimSpace(q.Get("user"))
	if l := q.Get("limit"); l != "" {
		if n, err := strconv.Atoi(strings.TrimSpace(l)); err == nil {
			req.Limit = n
		}
	}
	return nil
}

func (req *LeaderboardRequest) SetDefaults() {
	if req.Timeframe == "" {
		req.Timeframe = constants.Timeframe1m
	}
	if req.Sort == "" {
		req.Sort = constants.SortAsc
	}
	if req.AdvanceFilter == "" {
		req.AdvanceFilter = constants.AdvanceFilterNone
	}
	if req.Limit == 0 {
		req.Limit = constants.DefaultLimit
	}
	if req.User == "" {
		req.User = "all"
	}
}

func (req *LeaderboardRequest) Validate() error {
	status, msg := validateStruct(req)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}

	return nil
}

func (req *LeaderboardRequest) Transform() error {
	params, status, msg := toLeaderboardParams(req.Limit, req.Timeframe, req.Sort, req.AdvanceFilter, req.StartTime, req.EndTime, req.User)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	req.Params = params
	return nil
}

func toLeaderboardParams(limit int, timeframe, sort, advanceFilter, startTimeStr, endTimeStr, user string) (service.LeaderboardParams, int, string) {
	var out service.LeaderboardParams
	out.Limit = limit
	out.Timeframe = timeframe
	out.Sort = sort
	out.AdvanceFilter = advanceFilter
	out.User = user
	catalogUser := catalog.GetLeaderboardUsers()
	if user != "all" && !catalogUser[user] {
		fmt.Println("invalid user:", user, catalogUser[user])
		return out, http.StatusUnprocessableEntity, "invalid user"
	}
	intervalDur := constants.IntervalDuration(out.Timeframe)
	currentTs := time.Now().UTC().Truncate(intervalDur)
	startPtr, endPtr, status, msg := parseTimeRange(startTimeStr, endTimeStr, intervalDur, currentTs)
	if status != 0 {
		return out, status, msg
	}
	st, et := resolveTimeRange(startPtr, endPtr, out.Limit, intervalDur, currentTs)
	out.StartTime = st.Unix()
	out.EndTime = et.Unix()
	out.Interval = int64(intervalDur.Seconds())
	return out, 0, ""
}

type WBTCRequest struct {
	Timeframe     string `form:"timeframe" validate:"omitempty,oneof=1m 5m 15m 1h 4h 1d"`
	Limit         int    `form:"limit" validate:"omitempty,oneof=5 10 20 50 100 500 1000"`
	StartTime     string `form:"startTime" validate:"omitempty,number"`
	EndTime       string `form:"endTime" validate:"omitempty,number"`
	Sort          string `form:"sort" validate:"omitempty,oneof=asc desc"`
	AdvanceFilter string `form:"advanceFilter" validate:"omitempty,oneof=none normalize"`
	Member        string `form:"member" validate:"omitempty"`
	CatalogType   string
	Params        service.WbtcParams
}

func (req *WBTCRequest) Bind(r *http.Request) error {
	q := r.URL.Query()
	req.Timeframe = strings.TrimSpace(strings.ToLower(q.Get("timeframe")))
	req.StartTime = strings.TrimSpace(q.Get("startTime"))
	req.EndTime = strings.TrimSpace(q.Get("endTime"))
	req.Sort = strings.TrimSpace(strings.ToLower(q.Get("sort")))
	req.AdvanceFilter = strings.TrimSpace(strings.ToLower(q.Get("advanceFilter")))
	req.Member = strings.TrimSpace(q.Get("member"))
	if l := q.Get("limit"); l != "" {
		if n, err := strconv.Atoi(strings.TrimSpace(l)); err == nil {
			req.Limit = n
		}
	}
	return nil
}

func (req *WBTCRequest) SetDefaults() {
	if req.Timeframe == "" {
		req.Timeframe = constants.Timeframe1m
	}
	if req.Sort == "" {
		req.Sort = constants.SortAsc
	}
	if req.AdvanceFilter == "" {
		req.AdvanceFilter = constants.AdvanceFilterNone
	}
	if req.Limit == 0 {
		req.Limit = constants.DefaultLimit
	}
	if req.Member == "" {
		req.Member = "all"
	}
}

func (req *WBTCRequest) Validate() error {
	status, msg := validateStruct(req)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}

	return nil
}

func (req *WBTCRequest) Transform() error {
	params, status, msg := toWbtcParams(req.Limit, req.Timeframe, req.Sort, req.AdvanceFilter, req.StartTime, req.EndTime, req.Member)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	req.Params = params
	return nil
}

func toWbtcParams(limit int, timeframe, sort, advanceFilter, startTimeStr, endTimeStr, member string) (service.WbtcParams, int, string) {
	var out service.WbtcParams
	out.Limit = limit
	out.Timeframe = timeframe
	out.Sort = sort
	out.AdvanceFilter = advanceFilter
	out.Member = member
	catalogMember := catalog.GetWbtcMintBurnMember()
	fmt.Println("member:", catalogMember, catalogMember[member])
	if member != "all" && !catalogMember[member] {
		fmt.Println("invalid member:", member, catalogMember[member])
		return out, http.StatusUnprocessableEntity, "invalid member"
	}
	intervalDur := constants.IntervalDuration(out.Timeframe)
	currentTs := time.Now().UTC().Truncate(intervalDur)
	startPtr, endPtr, status, msg := parseTimeRange(startTimeStr, endTimeStr, intervalDur, currentTs)
	if status != 0 {
		return out, status, msg
	}
	st, et := resolveTimeRange(startPtr, endPtr, out.Limit, intervalDur, currentTs)
	out.StartTime = st.Unix()
	out.EndTime = et.Unix()
	out.Interval = int64(intervalDur.Seconds())
	return out, 0, ""
}
