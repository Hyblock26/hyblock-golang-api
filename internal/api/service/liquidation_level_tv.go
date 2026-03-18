package service

// LiquidationLevelTVParams holds validated query params for /liquidationLevelsTV (single exchange, timestamp-based).
type LiquidationLevelTVParams struct {
	Coin         string
	Exchange     string
	Timestamp    int64
	Leverage     string
	Position     string
	Tier         string
	OpenDuration int
	OIDVMin      float64
	OIDVMax      float64
}
