package commands

import (
	"strings"
	"testing"

	"cryptoTelegramBot/repo"
)

const (
	binanceHost   = "api.binance.com"
	btcTicker     = `{"symbol":"BTCEUR","lastPrice":"45000.00000000","openPrice":"44000.00000000"}`
	unknownSymbol = `{"code":-1121,"msg":"Invalid symbol."}`
	chatID        = "-100123"
)

func TestCheckNotification(t *testing.T) {
	useFakeWeb(t, map[string]string{
		binanceHost:  btcTicker,
		exchangeHost: exchangePage(valenciaOffice),
	})

	tests := []struct {
		name      string
		symbol    string
		condition string
		value     float64
		want      string // text the alert must contain, empty when it must not fire
	}{
		{"crypto above", "BTCEUR", ">", 40000, "BTCEUR is higher than 40000.00"},
		{"crypto not above", "BTCEUR", ">", 50000, ""},
		{"crypto below", "BTCEUR", "<", 50000, "BTCEUR is lower than 50000.00"},
		{"crypto not below", "BTCEUR", "<", 40000, ""},
		{"crypto equal does not fire", "BTCEUR", ">", 45000, ""},
		{"exchange above", EXCHANGE_SYMBOL, ">", 0.835, "USDEUR is higher than 0.8350 (Current: 0.9050)"},
		{"exchange not above", EXCHANGE_SYMBOL, ">", 0.92, ""},
		{"exchange below", EXCHANGE_SYMBOL, "<", 0.92, "USDEUR is lower than 0.9200 (Current: 0.9050)"},
		{"exchange not below", EXCHANGE_SYMBOL, "<", 0.835, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := CheckNotification(repo.CryptoNotification{
				Symbol: tt.symbol, CompareCondition: tt.condition, CompareValue: tt.value,
			}, 0)
			if err != nil {
				t.Fatal(err)
			}
			if (got == "") != (tt.want == "") || !strings.Contains(got, tt.want) {
				t.Errorf("got %q, want it to contain %q", got, tt.want)
			}
		})
	}
}

func TestCheckNotificationReportsChangedExchangePage(t *testing.T) {
	useFakeWeb(t, map[string]string{exchangeHost: `<html></html>`})

	got, err := CheckNotification(repo.CryptoNotification{Symbol: EXCHANGE_SYMBOL, CompareCondition: ">", CompareValue: 0.1}, 0)
	if got != "" || err == nil {
		t.Errorf("got %q, err %v; want no alert and an error", got, err)
	}
}

func TestCreateListAndDeleteNotification(t *testing.T) {
	useTempDB(t)
	useFakeWeb(t, map[string]string{binanceHost: btcTicker})

	// 0.1 has no exact 32-bit value, so this also checks that add and remove round it the same way
	for i := 0; i < 2; i++ {
		if symbol, err := CreateNotification(chatID, "btceur", ">", "0.1"); symbol != "BTCEUR" || err != nil {
			t.Fatalf("got %q, err %v; want BTCEUR", symbol, err)
		}
	}
	if saved := repo.GetUserNotifications(chatID); len(saved) != 1 {
		t.Fatalf("adding the same alert twice saved %d rows, want 1", len(saved))
	}
	if list := GetNotificationsByUser(chatID); !strings.Contains(list, "Symbol: BTCEUR") {
		t.Errorf("list does not show the alert: %q", list)
	}

	if msg := DeleteNotification(chatID, "btceur", ">", "0.1"); msg != "Notifications removed: 1" {
		t.Errorf("got %q", msg)
	}
	if list := GetNotificationsByUser(chatID); list != "Notifications not found" {
		t.Errorf("got %q after deleting", list)
	}
}

func TestCreateNotificationRejectsUnknownSymbol(t *testing.T) {
	useTempDB(t)
	useFakeWeb(t, map[string]string{binanceHost: unknownSymbol})

	if symbol, _ := CreateNotification(chatID, "NOPE", ">", "1"); symbol != "" {
		t.Errorf("got %q, want an empty symbol", symbol)
	}
	if saved := repo.GetAllNotifications(); len(saved) != 0 {
		t.Errorf("saved %d rows for an unknown symbol", len(saved))
	}
}

func TestExchangeNotificationIsDeletedAfterThreeAlerts(t *testing.T) {
	useTempDB(t)

	if symbol, err := CreateExchangeNotification(chatID, "", ">", "0.835"); symbol != EXCHANGE_SYMBOL || err != nil {
		t.Fatalf("got %q, err %v", symbol, err)
	}
	for alert := 1; alert <= 3; alert++ {
		saved := repo.GetAllNotifications()
		if len(saved) != 1 {
			t.Fatalf("before alert %d: %d rows, want 1", alert, len(saved))
		}
		if deleted := UpdateNotificationCounter(saved[0]); deleted != (alert == 3) {
			t.Errorf("alert %d: deleted = %v", alert, deleted)
		}
	}
	if saved := repo.GetAllNotifications(); len(saved) != 0 {
		t.Errorf("%d rows left after the third alert", len(saved))
	}
}
