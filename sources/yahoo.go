package sources

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"newsbot/models"
)

var stockTickers = []string{"AAPL", "TSLA", "MSFT", "AMZN", "GOOGL", "META", "NVDA", "SPY", "AMD", "COIN", "MSTR", "DX-Y.NYB"}

// httpClient is a shared helper used across sources.
type httpClient struct {
	timeout time.Duration
}

func (c *httpClient) Get(url string) (*http.Response, error) {
	client := &http.Client{Timeout: c.timeout}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; newsbot/1.0)")
	return client.Do(req)
}

func FetchDXY() *models.Quote {
	quotes := fetchYahooQuotes([]string{"DX-Y.NYB"})
	for _, q := range quotes {
		q.Symbol = "DXY"
		return &q
	}
	return nil
}

func fetchYahooQuotes(tickers []string) []models.Quote {
	symbols := strings.Join(tickers, "%2C")
	url := fmt.Sprintf(
		"https://query1.finance.yahoo.com/v7/finance/quote?symbols=%s&fields=symbol,regularMarketPrice,regularMarketChange,regularMarketChangePercent",
		symbols,
	)
	client := &http.Client{Timeout: 15 * time.Second}
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; newsbot/1.0)")
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("yahoo finance error: %v", err)
		return nil
	}
	defer resp.Body.Close()

	var result struct {
		QuoteResponse struct {
			Result []struct {
				Symbol                     string  `json:"symbol"`
				RegularMarketPrice         float64 `json:"regularMarketPrice"`
				RegularMarketChange        float64 `json:"regularMarketChange"`
				RegularMarketChangePercent float64 `json:"regularMarketChangePercent"`
			} `json:"result"`
		} `json:"quoteResponse"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		log.Printf("yahoo decode error: %v", err)
		return nil
	}
	var quotes []models.Quote
	for _, r := range result.QuoteResponse.Result {
		quotes = append(quotes, models.Quote{
			Symbol:    r.Symbol,
			Price:     r.RegularMarketPrice,
			Change:    r.RegularMarketChange,
			ChangePct: r.RegularMarketChangePercent,
		})
	}
	return quotes
}

func FetchStockQuotes() []models.Quote {
	all := fetchYahooQuotes(stockTickers)
	var stocks []models.Quote
	for _, q := range all {
		if q.Symbol != "DX-Y.NYB" {
			stocks = append(stocks, q)
		}
	}
	return stocks
}
