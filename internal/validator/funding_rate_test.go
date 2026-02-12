package validator

import (
	"net/http"
	"strings"
	"testing"
)

func TestValidateIndicatorQuery(t *testing.T) {
	// Override nowUnix for deterministic tests
	oldNow := nowUnix
	defer func() { nowUnix = oldNow }()
	nowUnix = func() int64 { return 1700000000 }

	tests := []struct {
		name           string
		coin           string
		exchange       string
		limitStr       string
		aggType        string
		tsStr          string
		wantStatus     int
		wantMsgContain string
	}{
		{
			name:           "missing coin",
			coin:           "",
			exchange:       "binance",
			wantStatus:     http.StatusUnprocessableEntity,
			wantMsgContain: "Coin is required",
		},
		{
			name:           "missing exchange",
			coin:           "btc",
			exchange:       "",
			wantStatus:     http.StatusUnprocessableEntity,
			wantMsgContain: "exchange",
		},
		{
			name:       "valid simple",
			coin:       "btc",
			exchange:   "binance",
			limitStr:   "10",
			wantStatus: 0,
		},
		{
			name:       "valid multi-exchange",
			coin:       "eth",
			exchange:   "binance,bybit",
			limitStr:   "50",
			aggType:    "average",
			wantStatus: 0,
		},
		{
			name:           "invalid limit",
			coin:           "btc",
			exchange:       "binance",
			limitStr:       "99",
			wantStatus:     http.StatusUnprocessableEntity,
			wantMsgContain: "limit",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			params, status, msg := ValidateIndicatorQuery(tt.coin, tt.exchange, tt.limitStr, tt.aggType, tt.tsStr)
			if status != tt.wantStatus {
				t.Errorf("status = %d, want %d", status, tt.wantStatus)
			}
			if tt.wantStatus != 0 && tt.wantMsgContain != "" && !strings.Contains(msg, tt.wantMsgContain) {
				t.Errorf("msg = %q, want contain %q", msg, tt.wantMsgContain)
			}
			if tt.wantStatus == 0 && len(params.Exchanges) == 0 {
				t.Error("expected non-empty exchanges")
			}
		})
	}
}

