package config

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

const (
	defaultBinanceURL    = "https://api.binance.com"
	defaultAlertInterval = 60 * time.Second
)

type Config struct {
	Token         string
	BinanceURL    string
	AlertInterval time.Duration
	StockAPIKey   string
}

func LoadConfig() *Config {
	// load .env file from given path
	err := godotenv.Load(".env")

	if err != nil {
		log.Fatalf("Error loading .env file")
	}

	cfg, err := fromEnv()
	if err != nil {
		log.Fatalf("Error in .env file: %v", err)
	}
	return cfg
}

// fromEnv reads the settings from the environment. Only TOKEN is required.
func fromEnv() (*Config, error) {
	cfg := &Config{
		Token:         os.Getenv("TOKEN"),
		BinanceURL:    defaultBinanceURL,
		AlertInterval: defaultAlertInterval,
		StockAPIKey:   strings.TrimSpace(os.Getenv("TWELVE_DATA_API_KEY")),
	}

	if url := os.Getenv("BINANCE_URL"); url != "" {
		if !strings.HasPrefix(url, "https://") {
			return nil, fmt.Errorf("BINANCE_URL must start with https://, got %q", url)
		}
		cfg.BinanceURL = strings.TrimRight(url, "/")
	}

	if value := os.Getenv("ALERT_INTERVAL_SECONDS"); value != "" {
		seconds, err := strconv.Atoi(value)
		if err != nil || seconds < 1 {
			return nil, fmt.Errorf("ALERT_INTERVAL_SECONDS must be a whole number above 0, got %q", value)
		}
		cfg.AlertInterval = time.Duration(seconds) * time.Second
	}

	return cfg, nil
}
