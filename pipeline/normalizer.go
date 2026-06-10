package pipeline

import (
	"regexp"
	"strings"

	"newsbot/models"
)

var (
	cryptoTickers = map[string]bool{
		"BTC": true, "ETH": true, "SOL": true, "BNB": true,
		"XRP": true, "ADA": true, "DOGE": true, "DOT": true,
		"MATIC": true, "AVAX": true, "LINK": true, "UNI": true,
	}
	stockTickers = map[string]bool{
		"AAPL": true, "TSLA": true, "MSFT": true, "AMZN": true,
		"GOOGL": true, "META": true, "NVDA": true, "SPY": true,
		"GOOG": true, "NFLX": true, "AMD": true, "INTC": true,
	}
	tickerRe = regexp.MustCompile(`\b([A-Z]{2,5})\b`)
)

func Normalize(articles []models.Article) []models.Article {
	for i := range articles {
		a := &articles[i]
		text := strings.ToUpper(a.Title + " " + a.Summary)
		matches := tickerRe.FindAllString(text, -1)

		seen := map[string]bool{}
		for _, m := range matches {
			if (cryptoTickers[m] || stockTickers[m]) && !seen[m] {
				a.Tickers = append(a.Tickers, m)
				seen[m] = true
			}
		}

		if a.AssetType == "" {
			a.AssetType = classifyAssetType(a.Tickers, a.Source)
		}
	}
	return articles
}

func classifyAssetType(tickers []string, source string) string {
	src := strings.ToLower(source)
	if strings.Contains(src, "coin") || strings.Contains(src, "crypto") {
		return "crypto"
	}
	for _, t := range tickers {
		if cryptoTickers[t] {
			return "crypto"
		}
		if stockTickers[t] {
			return "stock"
		}
	}
	return "general"
}
