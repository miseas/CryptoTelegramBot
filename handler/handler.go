package handler

import (
	"log"
	"strings"
	"time"

	"cryptoTelegramBot/commands"

	tb "gopkg.in/tucnak/telebot.v2"
)

func LoadHandler(b *tb.Bot) map[string]func(m *tb.Message) {
	commandMap := make(map[string]func(m *tb.Message))

	commandMap["/price"] = func(m *tb.Message) {
		log.Println("PAYLOAD: " + m.Payload)
		symbol, price, _ := commands.GetPrice(m.Payload)
		if price == "" {
			b.Send(m.Chat, "Sorry I don't know "+m.Payload)
		} else {
			b.Send(m.Chat, symbol+"'s Current price is: "+price)
		}
	}

	commandMap["/historic"] = func(m *tb.Message) {
		log.Println("PAYLOAD: " + m.Payload)
		symbol, res, g, _ := commands.GetHistoric(m.Payload)
		if symbol == "" {
			b.Send(m.Chat, "Sorry I don't know "+m.Payload)
		} else {
			b.Send(m.Chat, symbol+"'s Price compared to yesterday is: "+res)
			b.Send(m.Chat, g)
		}
	}

	commandMap["/summary"] = func(m *tb.Message) {
		log.Println("PAYLOAD: " + m.Payload)
		symbol, p, h, _ := commands.GetSummary(m.Payload)
		if symbol == "" {
			b.Send(m.Chat, "Sorry I don't know "+m.Payload)
		} else {
			b.Send(m.Chat, symbol+"'s Current price is: "+p+"\n"+symbol+"'s Price compared to yesterday is: "+h)
		}
	}

	// commandMap["/notification"] = func(m *tb.Message) {
	// 	log.Println("PAYLOAD: " + m.Payload)
	// 	b.Send(m.Chat, "Sorry this is WIP")
	// }

	commandMap["/notification"] = func(m *tb.Message) {
		defer func() {
			if r := recover(); r != nil {
				log.Printf("Error processing notification command: %v", r)
				b.Send(m.Chat, "Invalid input. Usage: add|add-stock|add-exchange|remove|remove-stock|list <args>")
			}
		}()

		log.Println("PAYLOAD: " + m.Payload)
		slice := strings.Fields(m.Payload)
		if len(slice) == 0 {
			b.Send(m.Chat, "Commands: add, add-stock, add-exchange, remove, remove-stock, list")
			return
		}

		switch slice[0] {
		case "add":
			symbol, _ := commands.CreateNotification(m.Chat.Recipient(), slice[1], slice[2], slice[3])
			if symbol == "" {
				b.Send(m.Chat, "Sorry I don't know "+m.Payload)
			} else {
				b.Send(m.Chat, "Notification created for symbol: "+symbol)
			}
		case "add-exchange":
			// hardcoded for now for one exchange price i want to track
			symbol, _ := commands.CreateExchangeNotification(m.Chat.Recipient(), "", slice[1], slice[2])
			if symbol == "" {
				b.Send(m.Chat, "Sorry I don't know "+m.Payload)
			} else {
				b.Send(m.Chat, "Notification created for symbol: "+symbol)
			}
		case "add-stock":
			b.Send(m.Chat, commands.CreateStockNotification(m.Chat.Recipient(), slice[1], slice[2], slice[3]))
		case "remove-stock":
			b.Send(m.Chat, commands.DeleteStockNotification(m.Chat.Recipient(), slice[1], slice[2], slice[3]))
		case "remove":
			msg := commands.DeleteNotification(m.Chat.Recipient(), slice[1], slice[2], slice[3])
			b.Send(m.Chat, msg)
		case "list":
			msg := commands.GetNotificationsByUser(m.Chat.Recipient())
			b.Send(m.Chat, msg)
		default:
			b.Send(m.Chat, "I don't know the cmd: "+slice[0])
		}

	}

	commandMap["/stock"] = func(m *tb.Message) {
		log.Println("PAYLOAD: " + m.Payload)
		b.Send(m.Chat, commands.GetStock(m.Payload))
	}

	commandMap["/exchange"] = func(m *tb.Message) {
		result, err := commands.ScrapExchange()
		if err != nil {
			b.Send(m.Chat, "Sorry, couldn't fetch the content: "+err.Error())
		} else {
			// b.Send(m.Chat, "Title: "+result.Title+"\nContent: "+result.Content)
			b.Send(m.Chat, "Exchange Price: "+result.Title)
		}
	}

	return commandMap
}

func PullNotifications(channel chan string, b *tb.Bot, interval time.Duration) {
	log.Println("Start PullNotifications")
	for {
		select {
		// handle incoming updates
		default:
			time.Sleep(interval)
			notifications := commands.GetAllNotifications()
			stockMaxAge := commands.StockMaxAge(notifications)
			for _, notif := range notifications {
				// log.Printf("\n----\nId: %d\nUserId: %s\nSymbol: %s\nCompare Value: %f\n----", notif.Id, notif.UserId, notif.Symbol, notif.CompareValue)
				alert_msg, err := commands.CheckNotification(notif, stockMaxAge)
				if err != nil {
					log.Printf("Error checking %s: %v", notif.Symbol, err)
				}
				if alert_msg != "" {
					client := Client{Client_id: notif.UserId}
					b.Send(client, alert_msg)
					if commands.UpdateNotificationCounter(notif) {
						b.Send(client, "Notification deleted after being notified 3 times")
					}
				}
			}
		}
	}
}

type Client struct {
	Client_id string
}

func (c Client) Recipient() string {
	return c.Client_id
}
