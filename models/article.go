package models

import "time"

type Article struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	URL         string    `json:"url"`
	Source      string    `json:"source"`
	PublishedAt time.Time `json:"published_at"`
	Summary     string    `json:"summary,omitempty"`
	SummaryZH   string    `json:"summary_zh,omitempty"`
	Keywords    []string  `json:"keywords,omitempty"`
	Tickers     []string  `json:"tickers,omitempty"`
	AssetType   string    `json:"asset_type,omitempty"` // "crypto", "stock", "general"
}

type Quote struct {
	Symbol  string  `json:"symbol"`
	Price   float64 `json:"price"`
	Change  float64 `json:"change"`
	ChangePct float64 `json:"change_pct"`
}

type MarketSnap struct {
	Stocks    []Quote   `json:"stocks"`
	Crypto    []Quote   `json:"crypto"`
	DXY       *Quote    `json:"dxy,omitempty"`
	FetchedAt time.Time `json:"fetched_at"`
}

type ModelAnalysis struct {
	Model          string   `json:"model"`
	SummaryEN      string   `json:"summary_en"`
	SummaryZH      string   `json:"summary_zh"`
	HighlightsEN   []string `json:"highlights_en"`
	HighlightsZH   []string `json:"highlights_zh"`
	Sentiment      string   `json:"sentiment"`
}

type Analysis struct {
	Models      []ModelAnalysis `json:"models"`
	GeneratedAt time.Time       `json:"generated_at"`
}

type CryptoMetrics struct {
	Symbol        string    `json:"symbol"`
	Price         float64   `json:"price"`
	Change24h     float64   `json:"change_24h"`
	FundingRate   float64   `json:"funding_rate"`
	OpenInterest  float64   `json:"open_interest_usd"`
	FearGreed     int       `json:"fear_greed,omitempty"`
	FearGreedText string    `json:"fear_greed_text,omitempty"`
	FetchedAt     time.Time `json:"fetched_at"`
}

type StockFearGreed struct {
	Score     float64 `json:"score"`
	Rating    string  `json:"rating"`
	FetchedAt time.Time `json:"fetched_at"`
}

type Digest struct {
	ID          string           `json:"id"`
	CreatedAt   time.Time        `json:"created_at"`
	Articles    []Article        `json:"articles"`
	Market      MarketSnap       `json:"market"`
	TotalCount  int              `json:"total_count"`
	CryptoStats    []*CryptoMetrics `json:"crypto_stats,omitempty"`
	StockFearGreed *StockFearGreed  `json:"stock_fear_greed,omitempty"`
	Analysis    *Analysis        `json:"analysis,omitempty"`
}
