package commands

import (
	"log"
	"net/http"

	"github.com/PuerkitoBio/goquery"
)

// ScraperResult holds the scraped content
type ScraperResult struct {
	Title   string
	Content string
}

// Scrape fetches content from a hardcoded URL and extracts HTML content
// Returns the scraped result and any error encountered
func ScrapExchange() (ScraperResult, error) {
	// TODO: Replace with your target URL
	url := "https://www.europound.es/es/inicio-2/?valor=2832"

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

	// Extract content from HTML
	// TODO: Customize selectors based on target website structure
	title := doc.Find(".list-money").Eq(1).Find("p").Eq(1).Text()
	log.Println("title: ", title)
	// content := doc.Find("body p").First().Text()
	// log.Println("content: ", content)
	return ScraperResult{
		Title: title,
	}, nil
}
