package pipeline

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"

	"newsbot/models"
)

const seenFile = "seen.json"
const seenTTL = 48 * time.Hour

type seenEntry struct {
	SeenAt time.Time `json:"seen_at"`
}

type Deduper struct {
	mu   sync.Mutex
	seen map[string]seenEntry
}

func NewDeduper() *Deduper {
	d := &Deduper{seen: make(map[string]seenEntry)}
	d.load()
	d.evict()
	return d
}

func (d *Deduper) load() {
	data, err := os.ReadFile(seenFile)
	if err != nil {
		return
	}
	// Support old format ([]string) and new format (map)
	var m map[string]seenEntry
	if err := json.Unmarshal(data, &m); err != nil {
		// Try legacy []string format
		var ids []string
		if err2 := json.Unmarshal(data, &ids); err2 == nil {
			for _, id := range ids {
				d.seen[id] = seenEntry{SeenAt: time.Now()}
			}
		}
		return
	}
	d.seen = m
}

func (d *Deduper) evict() {
	cutoff := time.Now().Add(-seenTTL)
	for id, e := range d.seen {
		if e.SeenAt.Before(cutoff) {
			delete(d.seen, id)
		}
	}
}

func (d *Deduper) Save() {
	d.mu.Lock()
	defer d.mu.Unlock()
	data, _ := json.MarshalIndent(d.seen, "", "  ")
	os.WriteFile(seenFile, data, 0644)
}

func articleID(a models.Article) string {
	h := sha256.Sum256([]byte(a.URL + "|" + a.Title))
	return fmt.Sprintf("%x", h)
}

func (d *Deduper) Filter(articles []models.Article) []models.Article {
	d.mu.Lock()
	defer d.mu.Unlock()
	var out []models.Article
	for _, a := range articles {
		id := articleID(a)
		if _, exists := d.seen[id]; !exists {
			a.ID = id
			d.seen[id] = seenEntry{SeenAt: time.Now()}
			out = append(out, a)
		}
	}
	return out
}
