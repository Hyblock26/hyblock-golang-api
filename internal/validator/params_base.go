package validator

import (
	"net/url"
	"strconv"
	"strings"

	"bitbucket.org/hyblock/go-api/pkg/constants"
)

type IndicatorBaseParams struct {
	Coin      string `form:"coin" validate:"required,min=1"`
	Exchange  string `form:"exchange"`
	Timeframe string `form:"timeframe" validate:"omitempty,oneof=1m 5m 15m 1h 4h 1d"`
	Limit     int    `form:"limit" validate:"omitempty,oneof=5 10 20 50 100 500 1000"`
	StartTime string `form:"startTime" validate:"omitempty,number"`
	EndTime   string `form:"endTime" validate:"omitempty,number"`
	Sort      string `form:"sort" validate:"omitempty,oneof=asc desc"`
}

func fillIndicatorBase(q url.Values, b *IndicatorBaseParams) {
	b.Coin = strings.TrimSpace(strings.ToLower(q.Get("coin")))
	b.Exchange = strings.TrimSpace(q.Get("exchange"))
	b.Timeframe = strings.TrimSpace(strings.ToLower(q.Get("timeframe")))
	b.StartTime = strings.TrimSpace(q.Get("startTime"))
	b.EndTime = strings.TrimSpace(q.Get("endTime"))
	b.Sort = strings.TrimSpace(strings.ToLower(q.Get("sort")))
	if l := q.Get("limit"); l != "" {
		if n, err := strconv.Atoi(strings.TrimSpace(l)); err == nil {
			b.Limit = n
		}
	}
}

func setIndicatorBaseDefaults(b *IndicatorBaseParams) {
	if b.Timeframe == "" {
		b.Timeframe = constants.Timeframe1m
	}
	if b.Sort == "" {
		b.Sort = constants.SortAsc
	}
	if b.Limit == 0 {
		b.Limit = constants.DefaultLimit
	}
}
