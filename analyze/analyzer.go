package analyze

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"newsbot/models"
)

const ollamaURL = "http://localhost:11434/api/generate"

var models_ = []string{"phi4", "mistral"}

type ollamaRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	Stream bool   `json:"stream"`
}

type ollamaResponse struct {
	Response string `json:"response"`
}

type modelResult struct {
	model    string
	analysis *models.Analysis
	err      error
}

func Analyze(articles []models.Article, market models.MarketSnap, cryptoStats []*models.CryptoMetrics) (*models.Analysis, error) {
	prompt := buildPrompt(articles, market, cryptoStats)

	results := make(chan modelResult, len(models_))

	// Run models sequentially to avoid OOM on limited RAM
	for _, m := range models_ {
		a, err := callModel(m, prompt)
		if err != nil {
			fmt.Printf("[%s] callModel error: %v\n", m, err)
		}
		results <- modelResult{model: m, analysis: a, err: err}
	}
	close(results)

	// Collect results from all models
	var analyses []models.ModelAnalysis
	for r := range results {
		if r.err != nil {
			fmt.Printf("model %s error: %v\n", r.model, r.err)
			continue
		}
		if len(r.analysis.Models) > 0 {
			ma := r.analysis.Models[0]
			ma.Model = r.model
			analyses = append(analyses, ma)
		}
	}

	if len(analyses) == 0 {
		return nil, fmt.Errorf("all models failed")
	}

	return &models.Analysis{
		Models:      analyses,
		GeneratedAt: time.Now(),
	}, nil
}

func callModel(model, prompt string) (*models.Analysis, error) {
	payload := ollamaRequest{
		Model:  model,
		Prompt: prompt,
		Stream: false,
	}
	body, _ := json.Marshal(payload)

	client := &http.Client{Timeout: 300 * time.Second}
	resp, err := client.Post(ollamaURL, "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("ollama request: %w", err)
	}
	defer resp.Body.Close()

	var result ollamaResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("ollama decode: %w", err)
	}

	// Write raw response to file for debugging
	os.WriteFile(fmt.Sprintf("debug_%s.txt", model), []byte(result.Response), 0644)
	return parseResponse(result.Response), nil
}

func buildPrompt(articles []models.Article, market models.MarketSnap, cryptoStats []*models.CryptoMetrics) string {
	var sb strings.Builder

	sb.WriteString("You are a financial news analyst. Analyze the following news and market data.\n\n")

	// Crypto metrics (BTC, ETH)
	for _, c := range cryptoStats {
		if c == nil || c.Price == 0 {
			continue
		}
		sign := "+"
		if c.Change24h < 0 {
			sign = ""
		}
		sb.WriteString(fmt.Sprintf("%s METRICS:\n", c.Symbol))
		sb.WriteString(fmt.Sprintf("- Price: $%.2f (%s%.2f%% 24h)\n", c.Price, sign, c.Change24h))
		if c.FundingRate != 0 {
			sb.WriteString(fmt.Sprintf("- Funding Rate: %.4f%%\n", c.FundingRate))
		}
		if c.OpenInterest > 0 {
			sb.WriteString(fmt.Sprintf("- Open Interest: $%.2fB\n", c.OpenInterest/1e9))
		}
		if c.FearGreed > 0 {
			sb.WriteString(fmt.Sprintf("- Fear & Greed Index: %d/100 (%s)\n", c.FearGreed, c.FearGreedText))
		}
		sb.WriteString("\n")
	}

	if len(market.Stocks) > 0 || len(market.Crypto) > 0 {
		sb.WriteString("MARKET DATA:\n")
		for _, q := range market.Stocks {
			sign := "+"
			if q.ChangePct < 0 {
				sign = ""
			}
			sb.WriteString(fmt.Sprintf("- %s: $%.2f (%s%.2f%%)\n", q.Symbol, q.Price, sign, q.ChangePct))
		}
		for _, q := range market.Crypto {
			sign := "+"
			if q.ChangePct < 0 {
				sign = ""
			}
			sb.WriteString(fmt.Sprintf("- %s: $%.2f (%s%.2f%%)\n", q.Symbol, q.Price, sign, q.ChangePct))
		}
		sb.WriteString("\n")
	}

	sb.WriteString("NEWS HEADLINES:\n")
	limit := 20
	if len(articles) < limit {
		limit = len(articles)
	}
	for i, a := range articles[:limit] {
		sb.WriteString(fmt.Sprintf("%d. [%s] %s\n", i+1, a.Source, a.Title))
	}

	sb.WriteString(`
You MUST respond using ONLY this exact format. Do not add any other text before or after:

SUMMARY_EN: your 2-3 sentence English summary here
SUMMARY_ZH: 你的2-3句繁體中文概述在這裡
HIGHLIGHTS_EN:
- key point 1 in English
- key point 2 in English
- key point 3 in English
HIGHLIGHTS_ZH:
- 繁體中文重點1
- 繁體中文重點2
- 繁體中文重點3
SENTIMENT: bullish
`)

	return sb.String()
}

func parseResponse(raw string) *models.Analysis {
	a := &models.Analysis{
		GeneratedAt: time.Now(),
	}
	var ma models.ModelAnalysis
	ma.Sentiment = "neutral"

	lines := strings.Split(raw, "\n")
	var inSection string

	for _, line := range lines {
		line = strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "SUMMARY_EN:"):
			ma.SummaryEN = strings.TrimSpace(strings.TrimPrefix(line, "SUMMARY_EN:"))
			inSection = ""
		case strings.HasPrefix(line, "SUMMARY_ZH:"):
			ma.SummaryZH = strings.TrimSpace(strings.TrimPrefix(line, "SUMMARY_ZH:"))
			inSection = ""
		case line == "HIGHLIGHTS_EN:":
			inSection = "en"
		case line == "HIGHLIGHTS_ZH:":
			inSection = "zh"
		case strings.HasPrefix(line, "SENTIMENT:"):
			inSection = ""
			s := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(line, "SENTIMENT:")))
			if s == "bullish" || s == "bearish" {
				ma.Sentiment = s
			}
		case strings.HasPrefix(line, "-") && inSection != "":
			point := strings.TrimSpace(strings.TrimPrefix(line, "-"))
			if point == "" {
				continue
			}
			if inSection == "en" {
				ma.HighlightsEN = append(ma.HighlightsEN, point)
			} else {
				ma.HighlightsZH = append(ma.HighlightsZH, point)
			}
		}
	}

	// Fallback: if summary is empty, use the raw response trimmed
	if ma.SummaryEN == "" && len(raw) > 0 {
		lines := strings.Split(strings.TrimSpace(raw), "\n")
		for _, l := range lines {
			l = strings.TrimSpace(l)
			if l != "" && !strings.HasPrefix(l, "-") {
				ma.SummaryEN = l
				break
			}
		}
	}

	a.Models = []models.ModelAnalysis{ma}
	return a
}
