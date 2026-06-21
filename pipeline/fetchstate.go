package pipeline

import (
	"encoding/json"
	"os"
	"time"
)

const fetchStateFile = "fetch_state.json"

type FetchState struct {
	LastFetchAt time.Time `json:"last_fetch_at"`
}

func LoadFetchState() FetchState {
	data, err := os.ReadFile(fetchStateFile)
	if err != nil {
		// First run — default to 24 hours ago
		return FetchState{LastFetchAt: time.Now().Add(-24 * time.Hour)}
	}
	var s FetchState
	if err := json.Unmarshal(data, &s); err != nil {
		return FetchState{LastFetchAt: time.Now().Add(-24 * time.Hour)}
	}
	return s
}

func SaveFetchState() {
	s := FetchState{LastFetchAt: time.Now()}
	data, _ := json.MarshalIndent(s, "", "  ")
	os.WriteFile(fetchStateFile, data, 0644)
}
