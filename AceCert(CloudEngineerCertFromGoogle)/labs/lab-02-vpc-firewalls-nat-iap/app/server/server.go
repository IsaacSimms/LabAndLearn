package server

import (
	"encoding/json"
	"net"
	"net/http"
	"os"
)

type StatusPayload struct {
	Service  string `json:"service"`
	Status   string `json:"status"`
	Hostname string `json:"hostname"`
	LocalIP  string `json:"local_ip"`
	ClientIP string `json:"client_ip"`
	Path     string `json:"path"`
}

func resolveLocalIP(hostname string) string {
	addrs, err := net.LookupHost(hostname)
	if err == nil && len(addrs) > 0 {
		return addrs[0]
	}
	return "unknown"
}

func NewHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path != "/" && r.URL.Path != "/healthz" && r.URL.Path != "/status" {
			w.WriteHeader(http.StatusNotFound)
			_ = json.NewEncoder(w).Encode(map[string]string{
				"error": "not_found",
				"path":  r.URL.Path,
			})
			return
		}
		host, _ := os.Hostname()
		clientIP, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			clientIP = r.RemoteAddr
		}
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(StatusPayload{
			Service:  "ace-lab-02-private-api",
			Status:   "ok",
			Hostname: host,
			LocalIP:  resolveLocalIP(host),
			ClientIP: clientIP,
			Path:     r.URL.Path,
		})
	})
	return mux
}
