package utils

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetApiCallUsesConfiguredAddress(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v3/ticker/24hr" || r.URL.Query().Get("symbol") != "BTCUSDT" {
			t.Errorf("unexpected request: %s", r.URL)
		}
		w.Write([]byte(`{"symbol":"BTCUSDT","lastPrice":"49579.11"}`))
	}))
	defer server.Close()

	original := BinanceURL
	BinanceURL = server.URL
	defer func() { BinanceURL = original }()

	price, err := GetApiCall("btcusdt")
	if err != nil {
		t.Fatal(err)
	}
	if price.Symbol != "BTCUSDT" || price.Last != "49579.11" {
		t.Errorf("unexpected price: %+v", price)
	}
}
