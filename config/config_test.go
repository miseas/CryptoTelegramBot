package config

import (
	"testing"
	"time"
)

func TestFromEnv(t *testing.T) {
	tests := []struct {
		name         string
		url          string
		interval     string
		wantURL      string
		wantInterval time.Duration
		wantErr      bool
	}{
		{"defaults", "", "", "https://api.binance.com", 60 * time.Second, false},
		{"custom values", "https://api.binance.us", "90", "https://api.binance.us", 90 * time.Second, false},
		{"slash at the end", "https://api.binance.us/", "", "https://api.binance.us", 60 * time.Second, false},
		{"address without https", "api.binance.us", "", "", 0, true},
		{"interval is not a number", "", "90s", "", 0, true},
		{"interval is zero", "", "0", "", 0, true},
		{"interval is negative", "", "-5", "", 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("TOKEN", "test-token")
			t.Setenv("BINANCE_URL", tt.url)
			t.Setenv("ALERT_INTERVAL_SECONDS", tt.interval)
			t.Setenv("TWELVE_DATA_API_KEY", " stock-key ")

			cfg, err := fromEnv()
			if tt.wantErr {
				if err == nil {
					t.Fatalf("got %+v, want an error", cfg)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if cfg.Token != "test-token" || cfg.StockAPIKey != "stock-key" || cfg.BinanceURL != tt.wantURL || cfg.AlertInterval != tt.wantInterval {
				t.Errorf("unexpected config: %+v", cfg)
			}
		})
	}
}
