package statusserver

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

const metadataBase = "http://metadata.google.internal/computeMetadata/v1/instance"

type Snapshot struct {
	Service  string `json:"service"`
	Version  string `json:"version"`
	Instance string `json:"instance"`
	Zone     string `json:"zone"`
	Healthy  bool   `json:"healthy"`
}

type State struct {
	mu       sync.Mutex
	healthy  bool
	version  string
	instance string
	zone     string
}

func fetchMetadataAttr(client *http.Client, attr string) string {
	req, err := http.NewRequest(http.MethodGet, metadataBase+"/"+attr, nil)
	if err != nil {
		return ""
	}
	req.Header.Set("Metadata-Flavor", "Google")
	resp, err := client.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		if resp != nil {
			resp.Body.Close()
		}
		return ""
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return strings.TrimSpace(string(raw))
}

func NewState(initialHealthy bool, version string) *State {
	if version == "" {
		version = os.Getenv("APP_VERSION")
		if version == "" {
			version = "v1"
		}
	}
	inst, _ := os.Hostname()
	zone := os.Getenv("FALLBACK_ZONE")
	if zone == "" {
		zone = "local-zone"
	}

	client := &http.Client{Timeout: 500 * time.Millisecond}
	if metaName := fetchMetadataAttr(client, "name"); metaName != "" {
		inst = metaName
	}
	if metaZone := fetchMetadataAttr(client, "zone"); metaZone != "" {
		parts := strings.Split(metaZone, "/")
		zone = parts[len(parts)-1]
	}

	return &State{
		healthy:  initialHealthy,
		version:  version,
		instance: inst,
		zone:     zone,
	}
}

func (s *State) Current() Snapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	return Snapshot{
		Service:  "ace-lab-03-mig",
		Version:  s.version,
		Instance: s.instance,
		Zone:     s.zone,
		Healthy:  s.healthy,
	}
}

func (s *State) Toggle() Snapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.healthy = !s.healthy
	return Snapshot{
		Service:  "ace-lab-03-mig",
		Version:  s.version,
		Instance: s.instance,
		Zone:     s.zone,
		Healthy:  s.healthy,
	}
}

func NewHandler(state *State) http.Handler {
	if state == nil {
		state = NewState(true, "")
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/healthz":
			snap := state.Current()
			if snap.Healthy {
				w.WriteHeader(http.StatusOK)
			} else {
				w.WriteHeader(http.StatusInternalServerError)
			}
			_ = json.NewEncoder(w).Encode(snap)
		case r.Method == http.MethodGet && (r.URL.Path == "/" || r.URL.Path == "/status"):
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(state.Current())
		case r.Method == http.MethodPost && r.URL.Path == "/toggle-health":
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(state.Toggle())
		default:
			w.WriteHeader(http.StatusNotFound)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": "not_found", "path": r.URL.Path})
		}
	})
	return mux
}
