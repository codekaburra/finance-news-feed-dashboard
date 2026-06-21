package main

import (
	"flag"
	"log"
	"time"

	"newsbot/analyze"
	"newsbot/dashboard"
	"newsbot/models"
	"newsbot/notify"
	"newsbot/output"
	"newsbot/pipeline"
	"newsbot/store"
	"newsbot/translate"
)

func telegramConfigured(cfg Config) bool {
	return cfg.TelegramBotToken != "" &&
		cfg.TelegramBotToken != "your_bot_token_here" &&
		cfg.TelegramChatID != "" &&
		cfg.TelegramChatID != "your_chat_id_here"
}

func main() {
	fetch      := flag.Bool("fetch",     false, "Fetch articles and market data, write digest")
	notify_    := flag.Bool("notify",    false, "Send latest digest to Telegram")
	serve      := flag.Bool("serve",     false, "Start the dashboard HTTP server")
	doAnalyze  := flag.Bool("analyze",   false, "Analyze latest digest with phi4 via Ollama")
	doTranslate := flag.Bool("translate", false, "Translate & extract keywords for articles missing ZH summary")
	flag.Parse()

	cfg := LoadConfig()

	db, err := store.Open("newsbot.db")
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer db.Close()

	if !*fetch && !*notify_ && !*serve && !*doAnalyze && !*doTranslate {
		log.Println("No flags provided. Use --fetch, --notify, --serve (combinable).")
		flag.Usage()
		return
	}

	// Start dashboard first so it's reachable immediately
	if *serve {
		go dashboard.Start(cfg.DashboardPort, cfg.OutputDir, db)
	}

	if *fetch {
		state := pipeline.LoadFetchState()
		log.Printf("Collecting from sources since %s…", state.LastFetchAt.Format("2006-01-02 15:04"))
		result := pipeline.Collect(state.LastFetchAt)
		pipeline.SaveFetchState()

		// Normalize all articles for display
		all := pipeline.Normalize(result.Articles)

		// Dedup only tracks what's new for Telegram notifications
		deduper := pipeline.NewDeduper()
		_ = deduper.Filter(all) // update seen list
		deduper.Save()

		result.Market.FetchedAt = time.Now()
		digest := output.NewDigest(all, result.Market)
		digest.CryptoStats = result.CryptoStats
		digest.StockFearGreed = result.StockFearGreed
		path, err := output.WriteDigest(cfg.OutputDir, digest)
		if err != nil {
			log.Fatalf("write digest: %v", err)
		}
		log.Printf("Digest written: %s (%d articles)", path, digest.TotalCount)

		// Save historical data to SQLite
		for _, q := range result.Market.Stocks {
			db.SavePrice(q.Symbol, q.Price, q.ChangePct)
		}
		for _, c := range result.CryptoStats {
			if c != nil && c.Price > 0 {
				db.SavePrice(c.Symbol, c.Price, c.Change24h)
			}
		}
		if result.StockFearGreed != nil && result.StockFearGreed.Score > 0 {
			db.SaveFearGreed("stock", result.StockFearGreed.Score, result.StockFearGreed.Rating)
		}
		for _, c := range result.CryptoStats {
			if c != nil && c.FearGreed > 0 {
				db.SaveFearGreed("crypto", float64(c.FearGreed), c.FearGreedText)
				break
			}
		}
	}

	if *doTranslate {
		d, err := output.LoadLatest(cfg.OutputDir)
		if err != nil {
			log.Fatalf("load latest digest: %v", err)
		}
		pending := 0
		for _, a := range d.Articles {
			if a.SummaryZH == "" || len(a.Keywords) == 0 {
				pending++
			}
		}
		log.Printf("Translating & extracting keywords for %d articles…", pending)
		d.Articles = translate.EnrichDigest(d.Articles, func(i, total int) {
			log.Printf("  [%d/%d] done", i, total)
		})
		if _, err := output.WriteDigest(cfg.OutputDir, *d); err != nil {
			log.Printf("write digest after translate: %v", err)
		} else {
			log.Println("Translation complete.")
		}
	}

	if *doAnalyze {
		d, err := output.LoadLatest(cfg.OutputDir)
		if err != nil {
			log.Fatalf("load latest digest: %v", err)
		}
		// Only analyze articles from the last 24 hours
		cutoff := time.Now().Add(-24 * time.Hour)
		var todayArticles []models.Article
		for _, a := range d.Articles {
			if a.PublishedAt.After(cutoff) {
				todayArticles = append(todayArticles, a)
			}
		}
		log.Printf("Analyzing %d articles from the last 24h (out of %d total)…", len(todayArticles), len(d.Articles))
		a, err := analyze.Analyze(todayArticles, d.Market, d.CryptoStats)
		if err != nil {
			log.Printf("analysis error: %v — skipping.", err)
		} else {
			d.Analysis = a
			if _, err := output.WriteDigest(cfg.OutputDir, *d); err != nil {
				log.Printf("write digest with analysis: %v", err)
			} else {
				for _, m := range a.Models {
					log.Printf("[%s] sentiment: %s | %s", m.Model, m.Sentiment, m.SummaryEN)
				}
				if err := db.SaveAnalysis(len(todayArticles), a.Models); err != nil {
					log.Printf("save analysis history: %v", err)
				}
			}
		}
	}

	if *notify_ {
		if !telegramConfigured(cfg) {
			log.Println("Telegram not configured — skipping notify.")
		} else {
			d, err := output.LoadLatest(cfg.OutputDir)
			if err != nil {
				log.Printf("load latest digest: %v — skipping notify.", err)
			} else if err := notify.SendDigest(cfg.TelegramBotToken, cfg.TelegramChatID, *d); err != nil {
				log.Printf("telegram notify error: %v — continuing.", err)
			} else {
				log.Println("Telegram notification sent.")
			}
		}
	}

	// Keep process alive for dashboard
	if *serve {
		select {}
	}
}
