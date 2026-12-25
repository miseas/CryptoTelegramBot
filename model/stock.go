package model

// StockQuote is the Twelve Data quote response. Prices are strings, like in Price.
type StockQuote struct {
	Symbol        string `json:"symbol"`
	Currency      string `json:"currency"`
	Last          string `json:"close"`
	PercentChange string `json:"percent_change"`
	IsMarketOpen  bool   `json:"is_market_open"`
}
