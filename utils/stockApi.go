package utils

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"cryptoTelegramBot/model"
)

const stockURL = "https://api.twelvedata.com"

// StockAPIKey is the Twelve Data key. main sets it from the config.
var StockAPIKey string

var ErrNoStockKey = errors.New("TWELVE_DATA_API_KEY is not set in .env")

// StockError is an error answer from Twelve Data, for example 404 for an unknown symbol.
type StockError struct {
	Code    int
	Message string
}

func (e *StockError) Error() string {
	return fmt.Sprintf("Twelve Data error %d: %s", e.Code, e.Message)
}

// GetStockQuote returns the latest quote for a US stock. It costs 1 request of the daily limit.
func GetStockQuote(symbol string) (*model.StockQuote, error) {
	quote := &model.StockQuote{}
	if err := getStockData("/quote", symbol, quote); err != nil {
		return nil, err
	}
	return quote, nil
}

// GetEurUsd returns how many dollars one euro is worth. It costs 1 request of the daily limit.
func GetEurUsd() (float64, error) {
	var result struct {
		Rate float64 `json:"rate"`
	}
	if err := getStockData("/exchange_rate", "EUR/USD", &result); err != nil {
		return 0, err
	}
	if result.Rate <= 0 {
		return 0, errors.New("Twelve Data returned no EUR/USD rate")
	}
	return result.Rate, nil
}

func getStockData(path string, symbol string, result interface{}) error {
	if StockAPIKey == "" {
		return ErrNoStockKey
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, stockURL+path+"?symbol="+url.QueryEscape(symbol), nil)
	if err != nil {
		return err
	}
	// The key goes in a header because Go prints the full URL in its error messages
	req.Header.Set("Authorization", "apikey "+StockAPIKey)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return err
	}
	failure := StockError{}
	if err := json.Unmarshal(body, &failure); err != nil {
		return fmt.Errorf("Twelve Data answered %s without valid data", resp.Status)
	}
	if failure.Code != 0 {
		return &failure
	}
	return json.Unmarshal(body, result)
}
