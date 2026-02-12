package validator

import (
	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/pkg/constants"
)

// ValidateFundingRateQuery validates all funding rate query params. Matches Python FundingRateRequest.
func ValidateFundingRateQuery(coin, exchange, timeframeStr, limitStr, startTimeStr, endTimeStr, sortStr, aggregationType, marketTypesStr, advanceFilterStr string) (service.IndicatorQueryParams, int, string) {
	params, status, msg := validateIndicatorBase(coin, exchange, limitStr, aggregationType, constants.CatalogTypeFundingRate)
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
	if v, status, msg := optStr(advanceFilterStr, constants.AdvanceFilterNone, constants.AllowedAdvanceFilterNoneNormalize, "advanceFilter must be either none or normalize"); status != 0 {
		return service.IndicatorQueryParams{}, status, msg
	} else {
		params.AdvanceFilter = v
	}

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
