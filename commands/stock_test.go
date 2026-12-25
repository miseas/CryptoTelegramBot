package commands

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"cryptoTelegramBot/repo"
	"cryptoTelegramBot/utils"
)

const (
	quotePage = "api.twelvedata.com/quote"
	ratePage  = "api.twelvedata.com/exchange_rate"
	nvdaOpen  = `{"symbol":"NVDA","currency":"USD","close":"141.83000","percent_change":"0.72438","is_market_open":true}`
	eurUsd    = `{"symbol":"EUR/USD","rate":1.07047,"timestamp":1798211640}`
	rateError = `{"code":429,"message":"You have run out of API credits","status":"error"}`
)

var nvdaClosed = strings.Replace(nvdaOpen, `"is_market_open":true`, `"is_market_open":false`, 1)

// Monday 28 December 2026, 11:00 in New York
var duringMarket = time.Date(2026, 12, 28, 16, 0, 0, 0, time.UTC)

// useStocks prepares an empty cache, a key, a fixed time and the pages to answer with.
func useStocks(t *testing.T, at time.Time, pages map[string]string) {
	t.Helper()
	useFakeWeb(t, pages)
	resetStockCache()
	utils.StockAPIKey = "test-key"
	now = func() time.Time { return at }
	t.Cleanup(func() {
		resetStockCache()
		utils.StockAPIKey = ""
		now = time.Now
	})
}

func resetStockCache() {
	stockCache.quotes = map[string]cachedQuote{}
	stockCache.eurUsd, stockCache.eurUsdAt = 0, time.Time{}
}

func TestGetStock(t *testing.T) {
	tests := []struct {
		name   string
		symbol string
		quote  string
		rate   string
		want   string
	}{
		{"open market", "nvda", nvdaOpen, eurUsd, "NVDA: $141.83 (€132.49)\nToday: +0.72%"},
		{"default stock", "", nvdaOpen, eurUsd, "NVDA: $141.83 (€132.49)\nToday: +0.72%"},
		{"closed market", "NVDA", nvdaClosed, eurUsd, "NVDA: $141.83 (€132.49)\nLast session: +0.72%\nThe US market is closed, this is the last price"},
		{"no euro rate", "NVDA", nvdaOpen, rateError, "NVDA: $141.83\nToday: +0.72%"},
		{"unknown symbol", "NVD.DE", `{"code":404,"message":"symbol is missing or invalid"}`, eurUsd, "Sorry I don't know NVD.DE. Only US stocks work. Example: NVDA"},
		{"not in dollars", "SAP", `{"symbol":"SAP","currency":"EUR","close":"189.72"}`, eurUsd, "Sorry, only US stocks work. Example: NVDA"},
		{"limit reached", "NVDA", rateError, eurUsd, "Too many stock requests. The free limit is 8 a minute and 800 a day, try again later"},
		{"wrong key", "NVDA", `{"code":401,"message":"apikey is incorrect"}`, eurUsd, "The stock price service rejected the key in .env"},
		{"not JSON", "NVDA", `<html>down</html>`, eurUsd, "Sorry, couldn't get the stock price right now"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			useStocks(t, duringMarket, map[string]string{quotePage: tt.quote, ratePage: tt.rate})
			if got := GetStock(tt.symbol); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestGetStockWithoutKeyMakesNoRequest(t *testing.T) {
	useStocks(t, duringMarket, nil)
	utils.StockAPIKey = ""
	if got := GetStock("NVDA"); !strings.Contains(got, "TWELVE_DATA_API_KEY is missing") {
		t.Errorf("got %q", got)
	}
}

func TestStockAlert(t *testing.T) {
	saturday := time.Date(2026, 12, 26, 16, 0, 0, 0, time.UTC)
	tests := []struct {
		name      string
		at        time.Time
		quote     string
		condition string
		value     float64
		want      string
	}{
		{"above", duringMarket, nvdaOpen, ">", 140, "🔊Current value of NVDA is higher than $140.00 (€130.78)\nCurrent: $141.83 (€132.49)"},
		{"not above", duringMarket, nvdaOpen, ">", 150, ""},
		{"below", duringMarket, nvdaOpen, "<", 150, "🔊Current value of NVDA is lower than $150.00 (€140.13)\nCurrent: $141.83 (€132.49)"},
		{"not below", duringMarket, nvdaOpen, "<", 140, ""},
		{"holiday", duringMarket, nvdaClosed, ">", 140, ""},
		{"weekend", saturday, nvdaOpen, ">", 140, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			useStocks(t, tt.at, map[string]string{quotePage: tt.quote, ratePage: eurUsd})
			got, err := CheckNotification(repo.CryptoNotification{
				Symbol: STOCK_PREFIX + "NVDA", CompareCondition: tt.condition, CompareValue: tt.value,
			}, time.Minute)
			if err != nil || got != tt.want {
				t.Errorf("got %q, err %v; want %q", got, err, tt.want)
			}
		})
	}
}

func TestIsUSMarketTime(t *testing.T) {
	for text, want := range map[string]bool{
		"2026-12-28T14:29:00Z": false, // winter: opens 14:30 UTC
		"2026-12-28T14:30:00Z": true,
		"2026-12-28T20:59:00Z": true,
		"2026-12-28T21:00:00Z": false,
		"2026-07-06T13:30:00Z": true, // summer: opens 13:30 UTC
		"2026-07-06T20:00:00Z": false,
		"2026-12-27T16:00:00Z": false, // Sunday
	} {
		at, err := time.Parse(time.RFC3339, text)
		if err != nil {
			t.Fatal(err)
		}
		if got := isUSMarketTime(at); got != want {
			t.Errorf("%s: got %v, want %v", text, got, want)
		}
	}
}

func TestCreateListAndDeleteStockNotification(t *testing.T) {
	useTempDB(t)
	useStocks(t, duringMarket, map[string]string{quotePage: nvdaOpen, ratePage: eurUsd})

	want := "Notification created: NVDA > $150.10 (€140.22)\nCurrent price: $141.83 (€132.49)\nIt is checked while the US market is open"
	for i := 0; i < 2; i++ {
		if got := CreateStockNotification(chatID, "nvda", ">", "150.1"); got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	}
	if saved := repo.GetUserNotifications(chatID); len(saved) != 1 || saved[0].Symbol != "STOCK:NVDA" {
		t.Fatalf("unexpected rows: %+v", saved)
	}
	if list := GetNotificationsByUser(chatID); !strings.Contains(list, "Symbol: NVDA (stock, in dollars)") {
		t.Errorf("unexpected list: %q", list)
	}
	if got := DeleteStockNotification(chatID, "NVDA", ">", "150.1"); got != "Notifications removed: 1" {
		t.Errorf("got %q", got)
	}
}

func TestCreateStockNotificationRejectsBadInput(t *testing.T) {
	useTempDB(t)
	useStocks(t, duringMarket, nil)
	for _, input := range [][2]string{{"=", "150"}, {">", "abc"}, {">", "150,5"}, {">", "-1"}, {">", "0"}, {">", "NaN"}, {">", "Inf"}} {
		if got := CreateStockNotification(chatID, "NVDA", input[0], input[1]); !strings.HasPrefix(got, "Invalid input") {
			t.Errorf("%v: got %q", input, got)
		}
	}
	if saved := repo.GetAllNotifications(); len(saved) != 0 {
		t.Errorf("saved %d rows", len(saved))
	}
}

func TestStockAlertsAreLimitedToFiveSymbols(t *testing.T) {
	useTempDB(t)
	useStocks(t, duringMarket, map[string]string{quotePage: nvdaOpen, ratePage: eurUsd})
	for _, symbol := range []string{"AAPL", "MSFT", "AMZN", "TSLA", "META"} {
		repo.InsertNotification(chatID, STOCK_PREFIX+symbol, ">", 1)
	}
	if got := CreateStockNotification(chatID, "NVDA", ">", "150"); !strings.Contains(got, "only allows alerts for 5") {
		t.Errorf("got %q", got)
	}
}

type countingWeb struct {
	next  http.RoundTripper
	count *int
}

func (c countingWeb) RoundTrip(req *http.Request) (*http.Response, error) {
	*c.count++
	if req.Header.Get("Authorization") != "apikey test-key" || strings.Contains(req.URL.String(), "test-key") {
		panic("the key must be sent in the header and never in the address")
	}
	return c.next.RoundTrip(req)
}

// A full market day must stay below 800 requests, for any number of stocks and any interval.
func TestStockAlertsStayBelowTheDailyLimit(t *testing.T) {
	symbols := []string{"NVDA", "AAPL", "MSFT", "AMZN", "TSLA"}
	open := time.Date(2026, 12, 28, 14, 30, 0, 0, time.UTC)
	for stocks := 1; stocks <= maxStockSymbols; stocks++ {
		for _, interval := range []time.Duration{10 * time.Second, 60 * time.Second, 90 * time.Second} {
			useStocks(t, open, map[string]string{quotePage: nvdaOpen, ratePage: eurUsd})
			requests := 0
			http.DefaultClient.Transport = countingWeb{http.DefaultClient.Transport, &requests}

			var alerts []repo.CryptoNotification
			for _, symbol := range symbols[:stocks] {
				// Two alerts for each stock must share one request
				alerts = append(alerts,
					repo.CryptoNotification{Symbol: STOCK_PREFIX + symbol, CompareCondition: ">", CompareValue: 1},
					repo.CryptoNotification{Symbol: STOCK_PREFIX + symbol, CompareCondition: "<", CompareValue: 1})
			}
			for at := open; at.Before(open.Add(24 * time.Hour)); at = at.Add(interval) {
				now = func() time.Time { return at }
				for _, alert := range alerts {
					if _, err := CheckNotification(alert, StockMaxAge(alerts)); err != nil {
						t.Fatal(err)
					}
				}
			}
			t.Logf("%d stocks every %s: %d requests", stocks, interval, requests)
			if requests > 750 || requests < 100 {
				t.Errorf("%d stocks every %s used %d requests", stocks, interval, requests)
			}
		}
	}
}
