package sources

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"newsbot/models"
)

func FetchStockFearGreed() *models.StockFearGreed {
	// CNN Fear & Greed Index — public endpoint, no key required
	url := "https://production.dataviz.cnn.io/index/fearandgreed/graphdata"
	client := &http.Client{Timeout: 15 * time.Second}
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; newsbot/1.0)")
	req.Header.Set("Referer", "https://edition.cnn.com/")

	resp, err := client.Do(req)
	if err != nil {
		log.Printf("stock fear & greed error: %v", err)
		return nil
	}
	defer resp.Body.Close()

	var result struct {
		FearAndGreed struct {
			Score  float64 `json:"score"`
			Rating string  `json:"rating"`
		} `json:"fear_and_greed"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		log.Printf("stock fear & greed decode error: %v", err)
		return nil
	}

	return &models.StockFearGreed{
		Score:     result.FearAndGreed.Score,
		Rating:    result.FearAndGreed.Rating,
		FetchedAt: time.Now(),
	}
}
