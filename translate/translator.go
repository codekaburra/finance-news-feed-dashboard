package translate

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"newsbot/models"
)

const ollamaURL = "http://localhost:11434/api/generate"
const model = "mistral"

type ollamaReq struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	Stream bool   `json:"stream"`
}

type ollamaResp struct {
	Response string `json:"response"`
}

func call(prompt string) (string, error) {
	body, _ := json.Marshal(ollamaReq{Model: model, Prompt: prompt, Stream: false})
	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Post(ollamaURL, "application/json", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	var r ollamaResp
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return "", err
	}
	return strings.TrimSpace(r.Response), nil
}

// EnrichArticle translates summary to ZH and extracts keywords.
// Only fills fields that are empty.
func EnrichArticle(a *models.Article) error {
	text := a.Summary
	if text == "" {
		text = a.Title
	}

	prompt := fmt.Sprintf(`Given this news article:
Title: %s
Summary: %s

Respond in this EXACT format (no extra text):
ZH: <繁體中文摘要，1-2句>
KEYWORDS: <keyword1>, <keyword2>, <keyword3>`, a.Title, text)

	raw, err := call(prompt)
	if err != nil {
		return err
	}

	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "ZH:") && a.SummaryZH == "" {
			a.SummaryZH = strings.TrimSpace(strings.TrimPrefix(line, "ZH:"))
		} else if strings.HasPrefix(line, "KEYWORDS:") && len(a.Keywords) == 0 {
			parts := strings.Split(strings.TrimPrefix(line, "KEYWORDS:"), ",")
			for _, p := range parts {
				p = strings.TrimSpace(p)
				if p != "" {
					a.Keywords = append(a.Keywords, p)
				}
			}
		}
	}
	return nil
}

// EnrichDigest enriches all articles missing ZH summary or keywords.
func EnrichDigest(articles []models.Article, onProgress func(i, total int)) []models.Article {
	total := 0
	for _, a := range articles {
		if a.SummaryZH == "" || len(a.Keywords) == 0 {
			total++
		}
	}

	done := 0
	for i := range articles {
		a := &articles[i]
		if a.SummaryZH != "" && len(a.Keywords) > 0 {
			continue
		}
		if err := EnrichArticle(a); err != nil {
			fmt.Printf("translate error [%s]: %v\n", a.Title, err)
		}
		done++
		if onProgress != nil {
			onProgress(done, total)
		}
	}
	return articles
}
