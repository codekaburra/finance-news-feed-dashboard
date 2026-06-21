package sources

import (
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/mmcdole/gofeed"
	"newsbot/models"
)

var rssFeeds = []struct {
	name string
	url  string
}{
	// General finance & markets
	{"Reuters", "https://feeds.reuters.com/reuters/topNews"},
	{"Wall Street Journal", "https://feeds.a.dj.com/rss/RSSMarketsMain.xml"},
	{"MarketWatch", "https://feeds.marketwatch.com/marketwatch/topstories/"},
	{"CNBC Markets", "https://www.cnbc.com/id/100003114/device/rss/rss.html"},
	{"CNBC Finance", "https://www.cnbc.com/id/10000664/device/rss/rss.html"},
	{"Financial Times", "https://www.ft.com/rss/home"},
	{"Bloomberg Markets", "https://feeds.bloomberg.com/markets/news.rss"},
	{"Seeking Alpha", "https://seekingalpha.com/market_currents.xml"},

	// 繁體中文 Crypto
	{"動區動趨 BlockTempo", "https://www.blocktempo.com/feed/"},
	{"鏈新聞 Abmedia", "https://abmedia.io/feed"},
	{"PANews 繁體", "https://www.panewslab.com/zh/rss.xml"},
	{"Foresight News 繁體", "https://foresightnews.pro/rss"},

	// Crypto
	{"CoinDesk", "https://www.coindesk.com/arc/outboundfeeds/rss/"},
	{"Cointelegraph", "https://cointelegraph.com/rss"},
	{"Bitcoin Magazine", "https://bitcoinmagazine.com/.rss/full/"},
	{"Decrypt", "https://decrypt.co/feed"},
}

func FetchRSS(since time.Time) []models.Article {
	var (
		mu       sync.Mutex
		wg       sync.WaitGroup
		articles []models.Article
	)

	parser := gofeed.NewParser()
	parser.Client = &http.Client{Timeout: 15 * time.Second}

	for _, feed := range rssFeeds {
		wg.Add(1)
		go func(name, url string) {
			defer wg.Done()
			f, err := parser.ParseURL(url)
			if err != nil {
				log.Printf("rss fetch %s error: %v", name, err)
				return
			}
			var local []models.Article
			for _, item := range f.Items {
				pub := time.Now()
				if item.PublishedParsed != nil {
					pub = *item.PublishedParsed
				}
				if pub.Before(since) {
					continue
				}
				local = append(local, models.Article{
					Title:       item.Title,
					URL:         item.Link,
					Source:      name,
					PublishedAt: pub,
					Summary:     item.Description,
				})
			}
			mu.Lock()
			articles = append(articles, local...)
			mu.Unlock()
		}(feed.name, feed.url)
	}
	wg.Wait()
	return articles
}
