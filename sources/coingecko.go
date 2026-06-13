package sources

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"newsbot/models"
)

const coingeckoBase = "https://api.coingecko.com/api/v3"

func FetchCryptoPrices() []models.Quote {
	ids := "bitcoin,ethereum,solana,binancecoin,ripple,cardano,dogecoin,polkadot"
	url := coingeckoBase + "/simple/price?ids=" + ids + "&vs_currencies=usd&include_24hr_change=true"

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		log.Printf("coingecko prices error: %v", err)
		return nil
	}
	defer resp.Body.Close()

	var raw map[string]map[string]float64
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		log.Printf("coingecko decode error: %v", err)
		return nil
	}

	symbols := map[string]string{
		"bitcoin":      "BTC",
		"ethereum":     "ETH",
		"solana":       "SOL",
		"binancecoin":  "BNB",
		"ripple":       "XRP",
		"cardano":      "ADA",
		"dogecoin":     "DOGE",
		"polkadot":     "DOT",
	}

	var quotes []models.Quote
	for id, sym := range symbols {
		data, ok := raw[id]
		if !ok {
			continue
		}
		quotes = append(quotes, models.Quote{
			Symbol:    sym,
			Price:     data["usd"],
			ChangePct: data["usd_24h_change"],
		})
	}
	return quotes
}

func FetchTrending() []models.Article {
	url := coingeckoBase + "/search/trending"
	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		log.Printf("coingecko trending error: %v", err)
		return nil
	}
	defer resp.Body.Close()

	var result struct {
		Coins []struct {
			Item struct {
				Name   string `json:"name"`
				Symbol string `json:"symbol"`
				Slug   string `json:"id"`
			} `json:"item"`
		} `json:"coins"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		log.Printf("coingecko trending decode error: %v", err)
		return nil
	}

	var articles []models.Article
	for _, c := range result.Coins {
		articles = append(articles, models.Article{
			Title:     "Trending: " + c.Item.Name + " (" + c.Item.Symbol + ")",
			URL:       "https://www.coingecko.com/en/coins/" + c.Item.Slug,
			Source:    "CoinGecko Trending",
			PublishedAt: time.Now(),
			Tickers:   []string{c.Item.Symbol},
			AssetType: "crypto",
		})
	}
	return articles
}
