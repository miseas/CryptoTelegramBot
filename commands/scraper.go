package commands

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// Office whose rate is tracked: Valencia, Avenida Maria Cristina 7
const EXCHANGE_OFFICE = "valencia"

// ScraperResult holds the scraped content
type ScraperResult struct {
	Title   string
	Content string
}

// Scrape fetches content from a hardcoded URL and extracts HTML content
// Returns the scraped result and any error encountered
func ScrapExchange() (ScraperResult, error) {
	url := "https://www.europound.es/"

	// Make HTTP request
	resp, err := http.Get(url)
	if err != nil {
		return ScraperResult{}, err
	}
	defer resp.Body.Close()

	// Parse HTML document
	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return ScraperResult{}, err
	}

	title, err := findUsdBuyRate(doc)
	if err != nil {
		return ScraperResult{}, err
	}
	// log.Println("title: ", title)
	// content := doc.Find("body p").First().Text()
	// log.Println("content: ", content)
	return ScraperResult{
		Title: title,
	}, nil
}

// findUsdBuyRate returns the price the office pays when it buys USD, e.g. "0.905".
// The page keeps the rates of every office in a script: var EP_DATA = {"offices":[...]}
func findUsdBuyRate(doc *goquery.Document) (string, error) {
	script := doc.Find("script#europound-app-js-extra").Text()
	start := strings.Index(script, "{")
	if start == -1 {
		return "", errors.New("exchange rates not found, the website may have changed")
	}

	var data struct {
		Offices []struct {
			Slug  string          `json:"s"`
			Rates json.RawMessage `json:"r"` // only decoded for our office, others can be empty
		} `json:"offices"`
	}
	// Decode stops at the end of the object, so the rest of the script is ignored
	if err := json.NewDecoder(strings.NewReader(script[start:])).Decode(&data); err != nil {
		return "", err
	}

	for _, office := range data.Offices {
		if office.Slug != EXCHANGE_OFFICE {
			continue
		}
		var rates map[string]struct {
			Buy float64 `json:"buy"`
		}
		if err := json.Unmarshal(office.Rates, &rates); err != nil {
			return "", err
		}
		if rates["USD"].Buy > 0 {
			return strconv.FormatFloat(rates["USD"].Buy, 'f', -1, 64), nil
		}
	}
	return "", errors.New("USD rate not found for office " + EXCHANGE_OFFICE)
}
