package utils

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"cryptoTelegramBot/model"
)

// BinanceURL is the address prices are read from. main sets it from the config.
var BinanceURL = "https://api.binance.com"

func GetApiCall(sym string) (*model.Price, error) {
	// resp, err := http.Get("https://bitex.la/api-v1/rest/btc_usd/market/ticker")
	var symbol string
	if sym == "" || len(sym) > 8 {
		symbol = "BTCEUR"
	} else {
		symbol = strings.ToUpper(sym)
	}

	resp, err := http.Get(BinanceURL + "/api/v3/ticker/24hr?symbol=" + symbol)
	p := &model.Price{}

	if err != nil {
		log.Println(err)
		return p, err
	}

	err = json.NewDecoder(resp.Body).Decode(p)
	return p, err
}
