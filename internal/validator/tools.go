package validator

import (
	"net/http"
	"strconv"
	"strings"

	"bitbucket.org/hyblock/go-api/pkg/constants"
)

// ProfilesToolParams holds validated params for profilesTool (single exchange).
type ProfilesToolParams struct {
	Coin        string
	Exchange    string
	Lookback    string
	ProfileType string
	Precision   string
}

// ValidateProfilesToolQuery validates coin, exchange (single), lookback, profileType, precision.
func ValidateProfilesToolQuery(coin, exchange, lookback, profileType, precision string) (ProfilesToolParams, int, string) {
	coin = strings.TrimSpace(strings.ToLower(coin))
	if coin == "" {
		return ProfilesToolParams{}, http.StatusUnprocessableEntity, "Coin is required"
	}
	exchanges := parseExchanges(exchange)
	if len(exchanges) == 0 {
		return ProfilesToolParams{}, http.StatusUnprocessableEntity, "At least one exchange is required"
	}
	if len(exchanges) > 1 {
		return ProfilesToolParams{}, http.StatusUnprocessableEntity, "Only a single exchange is allowed"
	}
	lb := strings.TrimSpace(strings.ToLower(lookback))
	if lb == "" {
		lb = "1d"
	}
	ok := false
	for _, a := range constants.ProfilesLookbacks {
		if lb == a {
			ok = true
			break
		}
	}
	if !ok {
		return ProfilesToolParams{}, http.StatusUnprocessableEntity, "Invalid lookback for profiles tool"
	}
	pt := strings.TrimSpace(profileType)
	if pt == "" {
		return ProfilesToolParams{}, http.StatusUnprocessableEntity, "profileType is required"
	}
	ptLower := strings.ToLower(pt)
	ok = false
	for _, a := range constants.ProfilesTypes {
		if ptLower == strings.ToLower(a) {
			pt = a
			ok = true
			break
		}
	}
	if !ok {
		return ProfilesToolParams{}, http.StatusUnprocessableEntity, "Invalid profileType"
	}
	prec := strings.TrimSpace(precision)
	if prec == "" {
		prec = "2"
	}
	for _, a := range constants.ProfilesPrecision {
		if prec == a {
			return ProfilesToolParams{Coin: coin, Exchange: exchanges[0], Lookback: lb, ProfileType: pt, Precision: prec}, 0, ""
		}
	}
	return ProfilesToolParams{}, http.StatusUnprocessableEntity, "Invalid precision"
}

// PositionHeatmapParams holds validated params for positionHeatmap (single exchange).
type PositionHeatmapParams struct {
	Coin      string
	Exchange  string
	Lookback  string
	GraphType string
	Timestamp int64
}

// ValidatePositionHeatmapQuery validates coin, exchange (single), lookback, graphType, optional timestamp.
func ValidatePositionHeatmapQuery(coin, exchange, lookback, graphType, timestampStr string) (PositionHeatmapParams, int, string) {
	coin = strings.TrimSpace(strings.ToLower(coin))
	if coin == "" {
		return PositionHeatmapParams{}, http.StatusUnprocessableEntity, "Coin is required"
	}
	exchanges := parseExchanges(exchange)
	if len(exchanges) == 0 {
		return PositionHeatmapParams{}, http.StatusUnprocessableEntity, "At least one exchange is required"
	}
	if len(exchanges) > 1 {
		return PositionHeatmapParams{}, http.StatusUnprocessableEntity, "Only a single exchange is allowed"
	}
	lb := strings.TrimSpace(strings.ToLower(lookback))
	if lb == "" {
		lb = "12h"
	}
	ok := false
	for _, a := range constants.PositionHeatmapLookbacks {
		if lb == a {
			ok = true
			break
		}
	}
	if !ok {
		return PositionHeatmapParams{}, http.StatusUnprocessableEntity, "Invalid lookback for position heatmap"
	}
	gt := strings.TrimSpace(graphType)
	if gt == "" {
		return PositionHeatmapParams{}, http.StatusUnprocessableEntity, "graphType is required"
	}
	gtLower := strings.ToLower(gt)
	ok = false
	for _, a := range constants.PositionHeatmapGraphTypes {
		if gtLower == strings.ToLower(a) {
			gt = a
			ok = true
			break
		}
	}
	if !ok {
		return PositionHeatmapParams{}, http.StatusUnprocessableEntity, "Invalid graphType"
	}
	ts := int64(0)
	if timestampStr != "" {
		t, err := strconv.ParseInt(strings.TrimSpace(timestampStr), 10, 64)
		if err != nil {
			return PositionHeatmapParams{}, http.StatusUnprocessableEntity, "Invalid timestamp"
		}
		ts = t
	}
	return PositionHeatmapParams{Coin: coin, Exchange: exchanges[0], Lookback: lb, GraphType: gt, Timestamp: ts}, 0, ""
}
