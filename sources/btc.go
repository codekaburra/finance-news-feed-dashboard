package sources

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"sync"
	"time"

	"newsbot/models"
)

var cryptoTargets = []struct {
	coingeckoID string
	symbol      string
	futuresPair string
}{
	{"bitcoin", "BTC", "BTCUSDT"},
	{"ethereum", "ETH", "ETHUSDT"},
}

func FetchCryptoStats() []*models.CryptoMetrics {
	// Fetch prices for all targets in one call
	prices := fetchCryptoPricesBulk()

	// Fetch Fear & Greed once (BTC-specific but applied to market)
	fg, fgText := fetchFearGreedIndex()

	var mu sync.Mutex
	var wg sync.WaitGroup
	var results []*models.CryptoMetrics

	for _, t := range cryptoTargets {
		wg.Add(1)
		go func(coingeckoID, symbol, pair string) {
			defer wg.Done()
			m := &models.CryptoMetrics{
				Symbol:    symbol,
				FetchedAt: time.Now(),
			}
			if p, ok := prices[coingeckoID]; ok {
				m.Price = p.price
				m.Change24h = p.change
			}
			fetchFuturesData(m, pair)
			if symbol == "BTC" {
				m.FearGreed = fg
				m.FearGreedText = fgText
			}
			mu.Lock()
			results = append(results, m)
			mu.Unlock()
		}(t.coingeckoID, t.symbol, t.futuresPair)
	}
	wg.Wait()

	// Sort BTC first
	sorted := make([]*models.CryptoMetrics, 0, len(results))
	for _, sym := range []string{"BTC", "ETH"} {
		for _, r := range results {
			if r.Symbol == sym {
				sorted = append(sorted, r)
			}
		}
	}
	return sorted
}

type priceData struct {
	price  float64
	change float64
}

func fetchCryptoPricesBulk() map[string]priceData {
	ids := "bitcoin,ethereum"
	url := fmt.Sprintf("https://api.coingecko.com/api/v3/simple/price?ids=%s&vs_currencies=usd&include_24hr_change=true", ids)
	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		log.Printf("crypto prices error: %v", err)
		return nil
	}
	defer resp.Body.Close()

	var raw map[string]map[string]float64
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil
	}
	result := make(map[string]priceData)
	for id, data := range raw {
		result[id] = priceData{price: data["usd"], change: data["usd_24h_change"]}
	}
	return result
}

func fetchFuturesData(m *models.CryptoMetrics, pair string) {
	client := &http.Client{Timeout: 15 * time.Second}

	// Funding rate
	frURL := fmt.Sprintf("https://fapi.binance.com/fapi/v1/fundingRate?symbol=%s&limit=1", pair)
	if resp, err := client.Get(frURL); err == nil {
		defer resp.Body.Close()
		var result []struct {
			FundingRate string `json:"fundingRate"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&result); err == nil && len(result) > 0 {
			if f, err := strconv.ParseFloat(result[0].FundingRate, 64); err == nil {
				m.FundingRate = f * 100
			}
		}
	}

	// Open interest
	oiURL := fmt.Sprintf("https://fapi.binance.com/fapi/v1/openInterest?symbol=%s", pair)
	if resp, err := client.Get(oiURL); err == nil {
		defer resp.Body.Close()
		var oi struct {
			OpenInterest string `json:"openInterest"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&oi); err == nil {
			if f, err := strconv.ParseFloat(oi.OpenInterest, 64); err == nil {
				m.OpenInterest = f * m.Price
			}
		}
	}
}

func fetchFearGreedIndex() (int, string) {
	url := "https://api.alternative.me/fng/?limit=1"
	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		log.Printf("fear & greed error: %v", err)
		return 0, ""
	}
	defer resp.Body.Close()

	var result struct {
		Data []struct {
			Value               string `json:"value"`
			ValueClassification string `json:"value_classification"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil || len(result.Data) == 0 {
		return 0, ""
	}
	v, err := strconv.Atoi(result.Data[0].Value)
	if err != nil {
		return 0, ""
	}
	return v, result.Data[0].ValueClassification
}
