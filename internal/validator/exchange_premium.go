package validator

import (
	"net/http"
	"strings"

	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/pkg/constants"
)

// ValidateExchangePremiumQuery parses query params for /exchangePremium: coin, exchange1, exchange2, timeframe, limit, startTime, endTime, sort, advanceFilter (none|normalize), mode (standard|percentage).
func ValidateExchangePremiumQuery(coin, exchange1, exchange2, timeframeStr, limitStr, startTimeStr, endTimeStr, sortStr, advanceFilterStr, modeStr string) (service.ExchangePremiumParams, int, string) {
	coin = strings.TrimSpace(strings.ToLower(coin))
	if coin == "" {
		return service.ExchangePremiumParams{}, http.StatusUnprocessableEntity, "Coin is required, coin cannot be empty"
	}
	ex1 := strings.TrimSpace(strings.ToLower(exchange1))
	ex2 := strings.TrimSpace(strings.ToLower(exchange2))
	if ex1 == "" || ex2 == "" {
		return service.ExchangePremiumParams{}, http.StatusUnprocessableEntity, "Both exchange1 and exchange2 are required"
	}
	if strings.Contains(ex1, ",") || strings.Contains(ex2, ",") {
		return service.ExchangePremiumParams{}, http.StatusUnprocessableEntity, "Only a single exchange per field is allowed"
	}
	if ex1 == ex2 {
		return service.ExchangePremiumParams{}, http.StatusUnprocessableEntity, "exchange1 and exchange2 must be different"
	}

	base, status, msg := validateIndicatorBase(coin, ex1, limitStr, "", constants.CatalogTypeOrderflow)
	if status != 0 {
		return service.ExchangePremiumParams{}, status, msg
	}
	if len(base.Exchanges) != 1 {
		return service.ExchangePremiumParams{}, http.StatusUnprocessableEntity, "exchange1 must be a single valid exchange"
	}
	ex1 = base.Exchanges[0]

	base2, status, msg := validateIndicatorBase(coin, ex2, limitStr, "", constants.CatalogTypeOrderflow)
	if status != 0 {
		return service.ExchangePremiumParams{}, status, msg
	}
	if len(base2.Exchanges) != 1 {
		return service.ExchangePremiumParams{}, http.StatusUnprocessableEntity, "exchange2 must be a single valid exchange"
	}
	ex2 = base2.Exchanges[0]
	if ex1 == ex2 {
		return service.ExchangePremiumParams{}, http.StatusUnprocessableEntity, "exchange1 and exchange2 must be different"
	}

	mode, status, msg := optStr(modeStr, constants.ExchangePremiumModeStandard, constants.AllowedExchangePremiumModes, "mode must be standard or percentage")
	if status != 0 {
		return service.ExchangePremiumParams{}, status, msg
	}

	timeframe := "1m"
	if timeframeStr != "" {
		timeframe = strings.TrimSpace(strings.ToLower(timeframeStr))
		if !allowedTimeframes[timeframe] {
			return service.ExchangePremiumParams{}, http.StatusUnprocessableEntity, "timeframe must be one of 1m, 5m, 15m, 1h, 4h, 1d"
		}
	}
	interval := int64(constants.Intervals[timeframe])
	if interval == 0 {
		interval = 60
	}

	sort, status, msg := optStr(sortStr, constants.SortAsc, constants.AllowedSort, "sort must be either asc or desc")
	if status != 0 {
		return service.ExchangePremiumParams{}, status, msg
	}
	advanceFilter, status, msg := optStr(advanceFilterStr, constants.AdvanceFilterNone, constants.AllowedAdvanceFilterNoneNormalize, "advanceFilter must be either none or normalize")
	if status != 0 {
		return service.ExchangePremiumParams{}, status, msg
	}

	currentTs := roundDownTimestamp(nowUnix(), interval)
	startPtr, endPtr, status, msg := parseTimeRange(startTimeStr, endTimeStr, interval, currentTs)
	if status != 0 {
		return service.ExchangePremiumParams{}, status, msg
	}
	startTime, endTime := resolveTimeRange(startPtr, endPtr, base.Limit, interval, currentTs)

	return service.ExchangePremiumParams{
		Coin:          base.Coin,
		Exchange1:     ex1,
		Exchange2:     ex2,
		StartTime:     startTime,
		EndTime:       endTime,
		Interval:      interval,
		Timeframe:     timeframe,
		Limit:         base.Limit,
		Sort:          sort,
		AdvanceFilter: advanceFilter,
		Mode:          mode,
	}, 0, ""
}
