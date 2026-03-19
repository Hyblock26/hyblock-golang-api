// Package validator: liquidation level TV request validation (single exchange, timestamp-based).

package validator

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"bitbucket.org/hyblock/go-api/internal/api/pipeline"
	"bitbucket.org/hyblock/go-api/internal/api/service"
	"bitbucket.org/hyblock/go-api/internal/data"
	"bitbucket.org/hyblock/go-api/pkg/constants"
)

type LiquidationLevelTVRequest struct {
	Coin         string `form:"coin" validate:"required,min=1"`
	Exchange     string `form:"exchange" validate:"required,min=1"`
	Timestamp    string `form:"timestamp"`
	Leverage     string `form:"leverage"`
	Position     string `form:"position"`
	Tier         string `form:"tier"`
	OpenDuration string `form:"openDuration"`
	Oidv         string `form:"oidv"`

	CatalogType string
	Params      service.LiquidationLevelTVParams
}

func (req *LiquidationLevelTVRequest) Bind(r *http.Request) error {
	q := r.URL.Query()
	req.Coin = strings.TrimSpace(strings.ToLower(q.Get("coin")))
	req.Exchange = strings.TrimSpace(q.Get("exchange"))
	req.Timestamp = strings.TrimSpace(q.Get("timestamp"))
	req.Leverage = strings.TrimSpace(strings.ToLower(q.Get("leverage")))
	req.Position = strings.TrimSpace(strings.ToLower(q.Get("position")))
	req.Tier = strings.TrimSpace(q.Get("tier"))
	req.OpenDuration = strings.TrimSpace(q.Get("openDuration"))
	req.Oidv = strings.TrimSpace(q.Get("oidv"))
	return nil
}

func (req *LiquidationLevelTVRequest) SetDefaults() {
	if req.Leverage == "" {
		req.Leverage = "all"
	}
	if req.Position == "" {
		req.Position = "all"
	}
	if req.Tier == "" {
		req.Tier = "1"
	}
	if req.OpenDuration == "" {
		req.OpenDuration = "14"
	}
	if req.Oidv == "" {
		req.Oidv = "-1,1"
	}

	// Handle timestamp default (current time floored to 2 minutes)
	if req.Timestamp == "" {
		currentTime := time.Now().UTC().Unix()
		req.Timestamp = strconv.FormatInt(data.FloorToTwoMinutes(currentTime), 10)
	}
}

func (req *LiquidationLevelTVRequest) Validate() error {
	// Validate coin (required)
	if req.Coin == "" || req.Coin == " " {
		return &pipeline.PipelineError{Status: http.StatusUnprocessableEntity, Message: "Coin is required"}
	}

	// Validate exchange (required)
	if req.Exchange == "" || req.Exchange == " " {
		return &pipeline.PipelineError{Status: http.StatusUnprocessableEntity, Message: "Exchange is required"}
	}

	// Validate timestamp (optional - defaults to current time in SetDefaults)
	if req.Timestamp != "" {
		tsInt, err := strconv.ParseInt(req.Timestamp, 10, 64)
		if err != nil {
			return &pipeline.PipelineError{Status: http.StatusUnprocessableEntity, Message: "Invalid timestamp format: " + req.Timestamp}
		}
		if !data.ValidateTimestamp(tsInt) {
			return &pipeline.PipelineError{Status: http.StatusUnprocessableEntity, Message: "Invalid timestamp format: " + req.Timestamp}
		}

		// Check timestamp not in future
		currentTime := time.Now().UTC().Unix()
		if tsInt > currentTime {
			return &pipeline.PipelineError{Status: http.StatusUnprocessableEntity, Message: "Timestamp " + req.Timestamp + " is in the future."}
		}
	}

	// Validate leverage
	if _, err := data.ValidateLeverage(req.Leverage); err != nil {
		return &pipeline.PipelineError{Status: http.StatusUnprocessableEntity, Message: err.Error()}
	}

	// Validate position
	if _, err := data.ValidatePosition(req.Position); err != nil {
		return &pipeline.PipelineError{Status: http.StatusUnprocessableEntity, Message: err.Error()}
	}

	// Validate tier
	if _, err := data.ValidateTier(req.Tier); err != nil {
		return &pipeline.PipelineError{Status: http.StatusUnprocessableEntity, Message: err.Error()}
	}

	// Validate openDuration
	if _, err := data.ValidateOpenDuration(req.OpenDuration); err != nil {
		return &pipeline.PipelineError{Status: http.StatusUnprocessableEntity, Message: "openDuration must be an integer"}
	}

	// Validate oidv
	if _, err := data.ParseOIDV(req.Oidv); err != nil {
		return &pipeline.PipelineError{Status: http.StatusUnprocessableEntity, Message: err.Error()}
	}

	return nil
}

func (req *LiquidationLevelTVRequest) Transform() error {
	catalogType := req.CatalogType
	exchanges, status, msg := resolveExchangesForCatalog(req.Exchange, req.Coin, catalogType, constants.MarketTypeAll)
	if status != 0 {
		return &pipeline.PipelineError{Status: status, Message: msg}
	}
	if len(exchanges) != 1 {
		return &pipeline.PipelineError{Status: http.StatusUnprocessableEntity, Message: "Only a single exchange is allowed for this endpoint"}
	}

	// Parse and prepare normalized values
	leverage, _ := data.ValidateLeverage(req.Leverage)
	position, _ := data.ValidatePosition(req.Position)
	tier, _ := data.ValidateTier(req.Tier)
	openDuration, _ := data.ValidateOpenDuration(req.OpenDuration)
	oidv, _ := data.ParseOIDV(req.Oidv)

	// Floor timestamp to minute
	ts, _ := strconv.ParseInt(req.Timestamp, 10, 64)
	ts = data.FloorToMinute(ts)

	req.Params = service.LiquidationLevelTVParams{
		Coin:         req.Coin,
		Exchange:     exchanges[0],
		Timestamp:    ts,
		Leverage:     leverage,
		Position:     position,
		Tier:         tier,
		OpenDuration: openDuration,
		OIDVMin:      oidv[0],
		OIDVMax:      oidv[1],
	}

	return nil
}
