package pipeline

import (
	"sort"
	"sync"
	"time"

	"newsbot/models"
	"newsbot/sources"
)

type SourceResult struct {
	Articles       []models.Article
	Market         models.MarketSnap
	CryptoStats    []*models.CryptoMetrics
	StockFearGreed *models.StockFearGreed
}

func Collect(since time.Time) SourceResult {
	var (
		mu       sync.Mutex
		wg       sync.WaitGroup
		articles []models.Article
		market   models.MarketSnap
	)

	type fetcher struct {
		name string
		fn   func() []models.Article
	}

	fetchers := []fetcher{
		{"rss", func() []models.Article { return sources.FetchRSS(since) }},
		{"coingecko_trending", sources.FetchTrending},
	}

	for _, f := range fetchers {
		wg.Add(1)
		go func(fn func() []models.Article) {
			defer wg.Done()
			result := fn()
			mu.Lock()
			articles = append(articles, result...)
			mu.Unlock()
		}(f.fn)
	}

	// Fetch market data + BTC concurrently
	var mwg sync.WaitGroup
	var cryptoStats []*models.CryptoMetrics
	var stockFG *models.StockFearGreed
	mwg.Add(5)
	go func() {
		defer mwg.Done()
		market.Stocks = sources.FetchStockQuotes()
	}()
	go func() {
		defer mwg.Done()
		market.DXY = sources.FetchDXY()
	}()
	go func() {
		defer mwg.Done()
		market.Crypto = sources.FetchCryptoPrices()
	}()
	go func() {
		defer mwg.Done()
		cryptoStats = sources.FetchCryptoStats()
	}()
	go func() {
		defer mwg.Done()
		stockFG = sources.FetchStockFearGreed()
	}()
	mwg.Wait()

	wg.Wait()

	// Sort newest first
	sort.Slice(articles, func(i, j int) bool {
		return articles[i].PublishedAt.After(articles[j].PublishedAt)
	})

	return SourceResult{Articles: articles, Market: market, CryptoStats: cryptoStats, StockFearGreed: stockFG}
}
