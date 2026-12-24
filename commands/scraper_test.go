package commands

import (
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
)

const exchangeHost = "www.europound.es"

// exchangePage builds a page like europound.es, with the rates inside a script.
func exchangePage(offices string) string {
	return `<html><body>
<table><tr data-ep-rt-code="USD"><td><span data-ep-rt="buy">0,9040</span></td></tr></table>
<script id="europound-app-js-extra">
var EP_DATA = {"offices":` + offices + `,"currencies":[{"c":"USD","buy":0.904,"sell":0.95}]};
//# sourceURL=europound-app-js-extra
</script></body></html>`
}

const valenciaOffice = `[
	{"s":"no-rates","n":"Office without rates","r":[]},
	{"s":"malaga","n":"Malaga","r":{"USD":{"buy":0.907},"GBP":{"buy":1.165}}},
	{"s":"valencia","n":"Valencia Maria Cristina","r":{"USD":{"buy":0.905}}}
]`

func TestFindUsdBuyRate(t *testing.T) {
	tests := []struct {
		name    string
		html    string
		want    string
		wantErr bool
	}{
		{"uses the Valencia office", exchangePage(valenciaOffice), "0.905", false},
		{"script missing", `<html><body>new design</body></html>`, "", true},
		{"office missing", exchangePage(`[{"s":"malaga","r":{"USD":{"buy":0.907}}}]`), "", true},
		{"office without USD", exchangePage(`[{"s":"valencia","r":{"GBP":{"buy":1.165}}}]`), "", true},
		{"office without rates", exchangePage(`[{"s":"valencia","r":[]}]`), "", true},
		{"broken data", `<script id="europound-app-js-extra">var EP_DATA = {"offices":[</script>`, "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc, err := goquery.NewDocumentFromReader(strings.NewReader(tt.html))
			if err != nil {
				t.Fatal(err)
			}
			got, err := findUsdBuyRate(doc)
			if got != tt.want || (err != nil) != tt.wantErr {
				t.Errorf("got %q, err %v; want %q, error %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestScrapExchange(t *testing.T) {
	useFakeWeb(t, map[string]string{exchangeHost: exchangePage(valenciaOffice)})

	result, err := ScrapExchange()
	if err != nil {
		t.Fatal(err)
	}
	if result.Title != "0.905" {
		t.Errorf("got %q, want 0.905", result.Title)
	}
}

func TestScrapExchangeReportsChangedPage(t *testing.T) {
	useFakeWeb(t, map[string]string{exchangeHost: `<html><body>new design</body></html>`})

	if result, err := ScrapExchange(); err == nil {
		t.Errorf("got %q without an error, want an error", result.Title)
	}
}
