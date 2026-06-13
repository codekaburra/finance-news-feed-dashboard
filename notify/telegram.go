package notify

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"newsbot/models"
)

const telegramAPI = "https://api.telegram.org/bot%s/sendMessage"

func SendDigest(token, chatID string, digest models.Digest) error {
	if token == "" || chatID == "" {
		return nil
	}
	msg := formatDigest(digest)
	return sendMessage(token, chatID, msg)
}

func sendMessage(token, chatID, text string) error {
	// Telegram max message length is 4096 chars
	if len(text) > 4096 {
		text = text[:4093] + "..."
	}

	payload := map[string]string{
		"chat_id":    chatID,
		"text":       text,
		"parse_mode": "HTML",
	}
	body, _ := json.Marshal(payload)

	client := &http.Client{Timeout: 15 * time.Second}
	url := fmt.Sprintf(telegramAPI, token)
	resp, err := client.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("telegram post: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return fmt.Errorf("telegram returned status %d", resp.StatusCode)
	}
	return nil
}

func formatDigest(d models.Digest) string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("📰 <b>NewsBot Digest</b> — %s\n\n", d.CreatedAt.Format("Jan 2, 2006 15:04 UTC")))

	// Market summary
	if len(d.Market.Stocks) > 0 || len(d.Market.Crypto) > 0 {
		sb.WriteString("📊 <b>Markets</b>\n")
		for _, q := range d.Market.Stocks {
			sb.WriteString(formatQuote(q))
		}
		for _, q := range d.Market.Crypto {
			sb.WriteString(formatQuote(q))
		}
		sb.WriteString("\n")
	}

	// Top articles (max 10)
	sb.WriteString(fmt.Sprintf("🗞 <b>Top Stories</b> (%d total)\n", d.TotalCount))
	limit := 10
	if len(d.Articles) < limit {
		limit = len(d.Articles)
	}
	for i, a := range d.Articles[:limit] {
		badge := assetBadge(a.AssetType)
		sb.WriteString(fmt.Sprintf("%d. %s <a href=\"%s\">%s</a>", i+1, badge, a.URL, escapeHTML(a.Title)))
		if len(a.Tickers) > 0 {
			sb.WriteString(" <i>[" + strings.Join(a.Tickers, ", ") + "]</i>")
		}
		sb.WriteString("\n")
	}

	return sb.String()
}

func formatQuote(q models.Quote) string {
	sign := "+"
	emoji := "🟢"
	if q.ChangePct < 0 {
		sign = ""
		emoji = "🔴"
	}
	return fmt.Sprintf("%s <b>%s</b> $%.2f (%s%.2f%%)\n", emoji, q.Symbol, q.Price, sign, q.ChangePct)
}

func assetBadge(t string) string {
	switch t {
	case "crypto":
		return "🪙"
	case "stock":
		return "📈"
	default:
		return "📌"
	}
}

func escapeHTML(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	return s
}
