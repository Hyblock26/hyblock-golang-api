package validator

import (
	"net/http"
	"strings"

	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/pkg/constants"
)

var allowedTimeframes = map[string]bool{
	"1m": true, "5m": true, "15m": true, "1h": true, "4h": true, "1d": true,
}

// ValidateKlinesQuery parses query params for /klines: coin, exchange (parsed via validateIndicatorBase), timeframe, limit, startTime, endTime, sort, advanceFilter (none|normalize).
func ValidateKlinesQuery(coin, exchange, timeframeStr, limitStr, startTimeStr, endTimeStr, sortStr, advanceFilterStr string) (service.KlinesParams, int, string) {
	base, status, msg := validateIndicatorBase(coin, exchange, limitStr, "", constants.CatalogTypeOrderflow, "")
	if status != 0 {
		return service.KlinesParams{}, status, msg
	}
	if len(base.Exchanges) != 1 {
		return service.KlinesParams{}, http.StatusUnprocessableEntity, "Only a single exchange is allowed for klines"
	}

	timeframe := "1m"
	if timeframeStr != "" {
		timeframe = strings.TrimSpace(strings.ToLower(timeframeStr))
		if !allowedTimeframes[timeframe] {
			return service.KlinesParams{}, http.StatusUnprocessableEntity, "timeframe must be one of 1m, 5m, 15m, 1h, 4h, 1d"
		}
	}
	interval := int64(constants.Intervals[timeframe])
	if interval == 0 {
		interval = 60
	}

	sort := constants.SortAsc
	if sortStr != "" {
		sort = strings.TrimSpace(strings.ToLower(sortStr))
		if sort != constants.SortAsc && sort != constants.SortDesc {
			return service.KlinesParams{}, http.StatusUnprocessableEntity, "sort must be either asc or desc"
		}
	}

	advanceFilter := constants.AdvanceFilterNone
	if advanceFilterStr != "" {
		advanceFilter = strings.TrimSpace(strings.ToLower(advanceFilterStr))
		if !constants.AllowedAdvanceFilterNoneNormalize[advanceFilter] {
			return service.KlinesParams{}, http.StatusUnprocessableEntity, "advanceFilter must be either none or normalize"
		}
	}

	currentTs := roundDownTimestamp(nowUnix(), interval)
	startPtr, endPtr, status, msg := parseTimeRange(startTimeStr, endTimeStr, interval, currentTs)
	if status != 0 {
		return service.KlinesParams{}, status, msg
	}
	startTime, endTime := resolveTimeRange(startPtr, endPtr, base.Limit, interval, currentTs)

	return service.KlinesParams{
		Coin:          base.Coin,
		Exchange:      base.Exchanges[0],
		StartTime:     startTime,
		EndTime:       endTime,
		Interval:      interval,
		Timeframe:     timeframe,
		Limit:         base.Limit,
		Sort:          sort,
		AdvanceFilter: advanceFilter,
	}, 0, ""
}
