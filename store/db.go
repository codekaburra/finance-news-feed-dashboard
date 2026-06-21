package store

import (
	"database/sql"
	"encoding/json"
	"time"

	_ "modernc.org/sqlite"
)

type DB struct {
	db *sql.DB
}

func Open(path string) (*DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	s := &DB{db: db}
	if err := s.migrate(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *DB) Close() {
	s.db.Close()
}

func (s *DB) migrate() error {
	_, err := s.db.Exec(`
		CREATE TABLE IF NOT EXISTS price_history (
			id        INTEGER PRIMARY KEY AUTOINCREMENT,
			symbol    TEXT NOT NULL,
			price     REAL NOT NULL,
			change_pct REAL NOT NULL,
			ts        INTEGER NOT NULL
		);
		CREATE INDEX IF NOT EXISTS idx_price_symbol_ts ON price_history(symbol, ts);

		CREATE TABLE IF NOT EXISTS fear_greed_history (
			id     INTEGER PRIMARY KEY AUTOINCREMENT,
			source TEXT NOT NULL,
			score  REAL NOT NULL,
			rating TEXT NOT NULL,
			ts     INTEGER NOT NULL
		);
		CREATE INDEX IF NOT EXISTS idx_fg_source_ts ON fear_greed_history(source, ts);

		CREATE TABLE IF NOT EXISTS analysis_history (
			id            INTEGER PRIMARY KEY AUTOINCREMENT,
			ts            INTEGER NOT NULL,
			article_count INTEGER NOT NULL DEFAULT 0,
			models_json   TEXT NOT NULL
		);
		CREATE INDEX IF NOT EXISTS idx_analysis_ts ON analysis_history(ts);
	`)
	return err
}

type PricePoint struct {
	Time      int64   `json:"time"`
	Symbol    string  `json:"symbol"`
	Price     float64 `json:"price"`
	ChangePct float64 `json:"change_pct"`
}

type FearGreedPoint struct {
	Time   int64   `json:"time"`
	Source string  `json:"source"`
	Score  float64 `json:"score"`
	Rating string  `json:"rating"`
}

func (s *DB) SavePrice(symbol string, price, changePct float64) error {
	_, err := s.db.Exec(
		`INSERT INTO price_history (symbol, price, change_pct, ts) VALUES (?, ?, ?, ?)`,
		symbol, price, changePct, time.Now().Unix(),
	)
	return err
}

func (s *DB) SaveFearGreed(source string, score float64, rating string) error {
	_, err := s.db.Exec(
		`INSERT INTO fear_greed_history (source, score, rating, ts) VALUES (?, ?, ?, ?)`,
		source, score, rating, time.Now().Unix(),
	)
	return err
}

func (s *DB) GetPriceHistory(symbol string, days int) ([]PricePoint, error) {
	cutoff := time.Now().AddDate(0, 0, -days).Unix()
	rows, err := s.db.Query(
		`SELECT ts, price, change_pct FROM price_history WHERE symbol=? AND ts>=? ORDER BY ts ASC`,
		symbol, cutoff,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var points []PricePoint
	for rows.Next() {
		var p PricePoint
		p.Symbol = symbol
		rows.Scan(&p.Time, &p.Price, &p.ChangePct)
		points = append(points, p)
	}
	return points, nil
}

type AnalysisRecord struct {
	ID           int64       `json:"id"`
	Time         int64       `json:"time"`
	ArticleCount int         `json:"article_count"`
	Models       interface{} `json:"models"` // []models.ModelAnalysis, stored as raw JSON
}

func (s *DB) SaveAnalysis(articleCount int, models interface{}) error {
	b, err := json.Marshal(models)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(
		`INSERT INTO analysis_history (ts, article_count, models_json) VALUES (?, ?, ?)`,
		time.Now().Unix(), articleCount, string(b),
	)
	return err
}

func (s *DB) GetAnalysisHistory(days int) ([]AnalysisRecord, error) {
	cutoff := time.Now().AddDate(0, 0, -days).Unix()
	rows, err := s.db.Query(
		`SELECT id, ts, article_count, models_json FROM analysis_history WHERE ts>=? ORDER BY ts DESC`,
		cutoff,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var records []AnalysisRecord
	for rows.Next() {
		var r AnalysisRecord
		var raw string
		rows.Scan(&r.ID, &r.Time, &r.ArticleCount, &raw)
		var models interface{}
		json.Unmarshal([]byte(raw), &models)
		r.Models = models
		records = append(records, r)
	}
	return records, nil
}

func (s *DB) GetFearGreedHistory(source string, days int) ([]FearGreedPoint, error) {
	cutoff := time.Now().AddDate(0, 0, -days).Unix()
	rows, err := s.db.Query(
		`SELECT ts, score, rating FROM fear_greed_history WHERE source=? AND ts>=? ORDER BY ts ASC`,
		source, cutoff,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var points []FearGreedPoint
	for rows.Next() {
		var p FearGreedPoint
		p.Source = source
		rows.Scan(&p.Time, &p.Score, &p.Rating)
		points = append(points, p)
	}
	return points, nil
}
