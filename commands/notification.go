package commands

import (
	"cryptoTelegramBot/repo"
	"cryptoTelegramBot/utils"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

const EXCHANGE_SYMBOL = "USDEUR"

func CreateNotification(user_id string, sym string, condition string, compare_value string) (string, error) {
	sym = strings.ToUpper(sym)
	p, err := utils.GetApiCall(sym)
	if p.Symbol == "" {
		return "", err
	}
	f_number, err := strconv.ParseFloat(compare_value, 32)
	log.Printf("%.2f", f_number)
	repo.DeleteNotification(user_id, sym, condition, f_number)
	repo.InsertNotification(user_id, sym, condition, f_number)
	return p.Symbol, err
}

func CreateExchangeNotification(user_id string, sym string, condition string, compare_value string) (string, error) {
	// hardcoded for now for one exchange price i want to track
	sym = EXCHANGE_SYMBOL
	sym = strings.ToUpper(sym)
	f_number, err := strconv.ParseFloat(compare_value, 32)
	log.Printf("%.2f", f_number)
	repo.DeleteNotification(user_id, sym, condition, f_number)
	repo.InsertNotification(user_id, sym, condition, f_number)
	return sym, err
}

func GetAllNotifications() []repo.CryptoNotification {
	notifications := repo.GetAllNotifications()
	return notifications
}

func GetNotificationsByUser(user_id string) string {
	var msg_notifications string
	notifications := repo.GetUserNotifications(user_id)
	if len(notifications) == 0 {
		return "Notifications not found"
	}

	for _, notif := range notifications {
		symbol := notif.Symbol
		if strings.HasPrefix(symbol, STOCK_PREFIX) {
			symbol = strings.TrimPrefix(symbol, STOCK_PREFIX) + " (stock, in dollars)"
		}
		msg_notifications += fmt.Sprintf("\n----\nSymbol: %s\nCondition: %s\nCompare Value: %f\n----", symbol, notif.CompareCondition, notif.CompareValue)
	}
	return msg_notifications
}

// CheckNotification returns the alert text, or an empty text when the alert must not fire.
// stockMaxAge comes from StockMaxAge and is only used for stocks.
func CheckNotification(notification repo.CryptoNotification, stockMaxAge time.Duration) (string, error) {
	if strings.HasPrefix(notification.Symbol, STOCK_PREFIX) {
		return checkStockNotification(notification, stockMaxAge)
	}
	if notification.Symbol == EXCHANGE_SYMBOL {
		result, err := ScrapExchange()
		if err != nil {
			return "", err
		}
		last, err := strconv.ParseFloat(result.Title, 32)
		if err != nil {
			return "", err
		}
		var alert_msg string
		if notification.CompareCondition == ">" && last > notification.CompareValue {
			alert_msg = fmt.Sprintf("🔊Current value of %s is higher than %.4f (Current: %.4f)",
				notification.Symbol, notification.CompareValue, last)
		} else if notification.CompareCondition == "<" && last < notification.CompareValue {
			alert_msg = fmt.Sprintf("🔊Current value of %s is lower than %.4f (Current: %.4f)",
				notification.Symbol, notification.CompareValue, last)
		}
		return alert_msg, err
	}
	p, err := utils.GetApiCall(notification.Symbol)
	if p.Symbol == "" {
		return "", err
	}
	last, err := strconv.ParseFloat(p.Last, 32)
	var alert_msg string
	if notification.CompareCondition == ">" && last > notification.CompareValue {
		alert_msg = fmt.Sprintf("🔊Current value of %s is higher than %s (Current: %s)",
			notification.Symbol, fmt.Sprintf("%.2f", notification.CompareValue), p.Last)
	} else if notification.CompareCondition == "<" && last < notification.CompareValue {
		alert_msg = fmt.Sprintf("🔊Current value of %s is lower than %s (Current: %s)",
			notification.Symbol, fmt.Sprintf("%.2f", notification.CompareValue), p.Last)
	}
	return alert_msg, err
}

func DeleteNotification(user_id string, sym string, condition string, compare_value string) string {
	sym = strings.ToUpper(sym)
	f_number, _ := strconv.ParseFloat(compare_value, 32)
	affected_rows, _ := repo.DeleteNotification(user_id, sym, condition, f_number)
	return fmt.Sprintf("Notifications removed: %d", affected_rows)
}

func UpdateNotificationCounter(notification repo.CryptoNotification) bool {
	deleted := false
	notification.Counter = notification.Counter - 1
	if notification.Counter <= 0 {
		repo.DeleteNotification(notification.UserId, notification.Symbol, notification.CompareCondition, notification.CompareValue)
		log.Println("Notification deleted after counter set to 0...")
		deleted = true
	} else {
		repo.UpdateNotification(notification)
	}

	return deleted
}
