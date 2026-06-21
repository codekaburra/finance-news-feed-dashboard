package dashboard

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime"

	"newsbot/output"
	"newsbot/store"
)

const scheduleFile = "schedule.json"

type Schedule struct {
	IntervalHours int `json:"interval_hours"`
}

func loadSchedule() Schedule {
	data, err := os.ReadFile(scheduleFile)
	if err != nil {
		return Schedule{IntervalHours: 3}
	}
	var s Schedule
	if err := json.Unmarshal(data, &s); err != nil {
		return Schedule{IntervalHours: 3}
	}
	return s
}

func saveSchedule(s Schedule) error {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(scheduleFile, data, 0644)
}

func Start(port int, outputDir string, db *store.DB) {
	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, templatePath())
	})

	mux.HandleFunc("/api/latest", func(w http.ResponseWriter, r *http.Request) {
		d, err := output.LoadLatest(outputDir)
		if err != nil {
			http.Error(w, `{"error":"no digest available"}`, http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(d)
	})

	mux.HandleFunc("/api/history/price", func(w http.ResponseWriter, r *http.Request) {
		symbol := r.URL.Query().Get("symbol")
		if symbol == "" {
			http.Error(w, `{"error":"symbol required"}`, http.StatusBadRequest)
			return
		}
		points, err := db.GetPriceHistory(symbol, 30)
		if err != nil {
			http.Error(w, `{"error":"db error"}`, http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(points)
	})

	mux.HandleFunc("/api/history/feargreed", func(w http.ResponseWriter, r *http.Request) {
		source := r.URL.Query().Get("source")
		if source == "" {
			source = "stock"
		}
		points, err := db.GetFearGreedHistory(source, 30)
		if err != nil {
			http.Error(w, `{"error":"db error"}`, http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(points)
	})

	mux.HandleFunc("/api/history/analysis", func(w http.ResponseWriter, r *http.Request) {
		records, err := db.GetAnalysisHistory(30)
		if err != nil {
			http.Error(w, `{"error":"db error"}`, http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(records)
	})

	mux.HandleFunc("/api/schedule", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			s := loadSchedule()
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(s)
		case http.MethodPost:
			var s Schedule
			if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
				http.Error(w, `{"error":"invalid json"}`, http.StatusBadRequest)
				return
			}
			if s.IntervalHours < 1 || s.IntervalHours > 24 {
				http.Error(w, `{"error":"interval must be 1-24 hours"}`, http.StatusBadRequest)
				return
			}
			if err := saveSchedule(s); err != nil {
				http.Error(w, `{"error":"failed to save"}`, http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(s)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/api/digests", func(w http.ResponseWriter, r *http.Request) {
		digests, err := output.ListDigests(outputDir)
		if err != nil {
			http.Error(w, `{"error":"could not list digests"}`, http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(digests)
	})

	addr := fmt.Sprintf(":%d", port)
	log.Printf("Dashboard running at http://localhost%s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("dashboard server: %v", err)
	}
}

func templatePath() string {
	_, filename, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(filename), "templates", "index.html")
}
