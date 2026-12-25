package commands

import (
	"errors"
	"fmt"
	"log"
	"math"
	"strconv"
	"strings"
	"sync"
	"time"
	_ "time/tzdata" // the Docker image has no time zone files

	"cryptoTelegramBot/model"
	"cryptoTelegramBot/repo"
	"cryptoTelegramBot/utils"
)

const (
	DEFAULT_STOCK = "NVDA"
	// STOCK_PREFIX marks stock alerts in the symbol column, so NVDA is not looked up as crypto
	STOCK_PREFIX = "STOCK:"

	// The free Twelve Data plan allows 800 requests a day and 8 a minute.
	// The US market is open 390 minutes, so one request every 36 seconds uses 650 a day
	// and leaves the rest for /stock and the euro rate.
	stockRequestSpacing = 36 * time.Second
	maxStockSymbols     = 5

	stockCommandMaxAge = 15 * time.Second
	eurUsdMaxAge       = 10 * time.Minute
)

var errNotUSStock = errors.New("not a US stock")

type cachedQuote struct {
	quote *model.StockQuote
	at    time.Time
}

// stockCache is shared by the chat commands and the alert loop. The lock is held during
// the request, so two callers never spend two requests on the same price.
var stockCache = struct {
	sync.Mutex
	quotes   map[string]cachedQuote
	eurUsd   float64
	eurUsdAt time.Time
}{quotes: map[string]cachedQuote{}}

var newYork = mustLoadLocation("America/New_York")

// now is replaced in tests
var now = time.Now

func mustLoadLocation(name string) *time.Location {
	location, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return location
}

// GetStock returns the message for /stock
func GetStock(sym string) string {
	symbol := normalizeStock(sym)
	quote, price, err := getStockPrice(symbol, stockCommandMaxAge)
	if err != nil {
		return stockErrorMessage(symbol, err)
	}

	msg := fmt.Sprintf("%s: %s", quote.Symbol, formatUsd(price))
	change, err := strconv.ParseFloat(quote.PercentChange, 64)
	if quote.IsMarketOpen {
		if err == nil {
			msg += fmt.Sprintf("\nToday: %+.2f%%", change)
		}
		return msg
	}
	if err == nil {
		msg += fmt.Sprintf("\nLast session: %+.2f%%", change)
	}
	return msg + "\nThe US market is closed, this is the last price"
}

// CreateStockNotification saves a stock alert and returns the reply
func CreateStockNotification(user_id string, sym string, condition string, compare_value string) string {
	symbol := normalizeStock(sym)
	value, err := parseStockValue(compare_value)
	if err != nil || (condition != ">" && condition != "<") {
		return "Invalid input. Example: add-stock NVDA > 150 (price in dollars)"
	}
	quote, price, err := getStockPrice(symbol, stockCommandMaxAge)
	if err != nil {
		return stockErrorMessage(symbol, err)
	}

	stored := STOCK_PREFIX + quote.Symbol
	symbols := stockSymbols(repo.GetAllNotifications())
	if !symbols[stored] && len(symbols) >= maxStockSymbols {
		return fmt.Sprintf("Sorry, the free plan only allows alerts for %d different stocks", maxStockSymbols)
	}
	repo.DeleteNotification(user_id, stored, condition, value)
	repo.InsertNotification(user_id, stored, condition, value)
	return fmt.Sprintf("Notification created: %s %s %s\nCurrent price: %s\nIt is checked while the US market is open",
		quote.Symbol, condition, formatUsd(value), formatUsd(price))
}

// DeleteStockNotification removes a stock alert and returns the reply
func DeleteStockNotification(user_id string, sym string, condition string, compare_value string) string {
	value, err := parseStockValue(compare_value)
	if err != nil {
		return "Invalid input. Example: remove-stock NVDA > 150"
	}
	affected_rows, _ := repo.DeleteNotification(user_id, STOCK_PREFIX+normalizeStock(sym), condition, value)
	return fmt.Sprintf("Notifications removed: %d", affected_rows)
}

// StockMaxAge returns how old a price may be in the alert loop. It grows with the number
// of different stocks, so the alerts never use up the daily limit.
func StockMaxAge(notifications []repo.CryptoNotification) time.Duration {
	return time.Duration(len(stockSymbols(notifications))) * stockRequestSpacing
}

func checkStockNotification(notification repo.CryptoNotification, maxAge time.Duration) (string, error) {
	if !isUSMarketTime(now()) {
		return "", nil
	}
	quote, price, err := getStockPrice(strings.TrimPrefix(notification.Symbol, STOCK_PREFIX), maxAge)
	if err != nil {
		return "", err
	}
	if !quote.IsMarketOpen { // holidays
		return "", nil
	}

	direction := ""
	if notification.CompareCondition == ">" && price > notification.CompareValue {
		direction = "higher"
	} else if notification.CompareCondition == "<" && price < notification.CompareValue {
		direction = "lower"
	} else {
		return "", nil
	}
	return fmt.Sprintf("🔊Current value of %s is %s than %s\nCurrent: %s",
		quote.Symbol, direction, formatUsd(notification.CompareValue), formatUsd(price)), nil
}

func getStockPrice(symbol string, maxAge time.Duration) (*model.StockQuote, float64, error) {
	stockCache.Lock()
	defer stockCache.Unlock()

	cached, ok := stockCache.quotes[symbol]
	if !ok || now().Sub(cached.at) >= maxAge {
		quote, err := utils.GetStockQuote(symbol)
		if err != nil {
			return nil, 0, err
		}
		cached = cachedQuote{quote, now()}
		stockCache.quotes[symbol] = cached
	}
	if cached.quote.Currency != "USD" {
		return nil, 0, errNotUSStock
	}
	price, err := strconv.ParseFloat(cached.quote.Last, 64)
	return cached.quote, price, err
}

// formatUsd returns "$141.83 (€132.49)". Without a euro rate it returns only the dollars.
func formatUsd(value float64) string {
	stockCache.Lock()
	defer stockCache.Unlock()

	if now().Sub(stockCache.eurUsdAt) >= eurUsdMaxAge {
		rate, err := utils.GetEurUsd()
		if err != nil {
			log.Println("Could not update the euro rate:", err) // keep using the last one
		} else {
			stockCache.eurUsd, stockCache.eurUsdAt = rate, now()
		}
	}
	if stockCache.eurUsd == 0 {
		return fmt.Sprintf("$%.2f", value)
	}
	return fmt.Sprintf("$%.2f (€%.2f)", value, value/stockCache.eurUsd)
}

func stockErrorMessage(symbol string, err error) string {
	log.Printf("Error getting stock %q: %v", symbol, err)
	var apiError *utils.StockError
	switch {
	case errors.Is(err, utils.ErrNoStockKey):
		return "Stock prices are not set up yet: TWELVE_DATA_API_KEY is missing in .env"
	case errors.Is(err, errNotUSStock):
		return "Sorry, only US stocks work. Example: NVDA"
	case errors.As(err, &apiError) && apiError.Code == 401:
		return "The stock price service rejected the key in .env"
	case errors.As(err, &apiError) && apiError.Code == 429:
		return "Too many stock requests. The free limit is 8 a minute and 800 a day, try again later"
	case errors.As(err, &apiError) && apiError.Code >= 400 && apiError.Code < 500:
		return "Sorry I don't know " + symbol + ". Only US stocks work. Example: NVDA"
	}
	return "Sorry, couldn't get the stock price right now"
}

// isUSMarketTime reports if t is inside normal US trading hours. It does not know holidays.
func isUSMarketTime(t time.Time) bool {
	t = t.In(newYork)
	minutes := t.Hour()*60 + t.Minute()
	return t.Weekday() != time.Saturday && t.Weekday() != time.Sunday && minutes >= 9*60+30 && minutes < 16*60
}

func stockSymbols(notifications []repo.CryptoNotification) map[string]bool {
	symbols := map[string]bool{}
	for _, notif := range notifications {
		if strings.HasPrefix(notif.Symbol, STOCK_PREFIX) {
			symbols[notif.Symbol] = true
		}
	}
	return symbols
}

func normalizeStock(sym string) string {
	sym = strings.ToUpper(strings.TrimSpace(sym))
	if sym == "" {
		return DEFAULT_STOCK
	}
	return sym
}

func parseStockValue(text string) (float64, error) {
	value, err := strconv.ParseFloat(text, 64)
	if err != nil || !(value > 0) || math.IsInf(value, 0) {
		return 0, fmt.Errorf("invalid price %q", text)
	}
	return value, nil
}
