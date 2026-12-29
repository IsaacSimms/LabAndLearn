package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"golang.org/x/oauth2/google"
)

const traceScope = "https://www.googleapis.com/auth/trace.append"

type TraceWriter func(ctx context.Context, projectID string, spans []map[string]any) bool

func randomHex(byteLen int) string {
	b := make([]byte, byteLen)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func ParseTraceHeader(hdr string) (string, string) {
	raw := strings.TrimSpace(hdr)
	if idx := strings.IndexByte(raw, '/'); idx > 0 {
		tracePart := raw[:idx]
		rest := raw[idx+1:]
		spanDec := strings.TrimSpace(strings.SplitN(rest, ";", 2)[0])
		if len(tracePart) == 32 {
			if n, err := strconv.ParseUint(spanDec, 10, 64); err == nil {
				return tracePart, fmt.Sprintf("%016x", n)
			}
			return tracePart, randomHex(8)
		}
	}
	return randomHex(16), randomHex(8)
}

func DefaultTraceWriter(ctx context.Context, projectID string, spans []map[string]any) bool {
	client, err := google.DefaultClient(ctx, traceScope)
	if err != nil {
		return false
	}
	client.Timeout = 5 * time.Second
	body, _ := json.Marshal(map[string]any{"spans": spans})
	u := fmt.Sprintf("https://cloudtrace.googleapis.com/v2/projects/%s/traces:batchWrite", projectID)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, bytes.NewReader(body))
	if err != nil {
		return false
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func buildChildSpan(projectID, traceID, parentSpanID, displayName string, start, end time.Time) map[string]any {
	spanID := randomHex(8)
	return map[string]any{
		"name":         fmt.Sprintf("projects/%s/traces/%s/spans/%s", projectID, traceID, spanID),
		"spanId":       spanID,
		"parentSpanId": parentSpanID,
		"displayName":  map[string]any{"value": displayName, "truncatedByteCount": 0},
		"startTime":    start.UTC().Format(time.RFC3339Nano),
		"endTime":      end.UTC().Format(time.RFC3339Nano),
	}
}

func emitCorrelatedLog(projectID, traceID, spanID, severity, event string, extra map[string]any) {
	rec := map[string]any{
		"severity":                      severity,
		"component":                     "ace-lab-08-traced-api",
		"event":                         event,
		"logging.googleapis.com/trace":  fmt.Sprintf("projects/%s/traces/%s", projectID, traceID),
		"logging.googleapis.com/spanId": spanID,
	}
	for k, v := range extra {
		rec[k] = v
	}
	raw, _ := json.Marshal(rec)
	fmt.Println(string(raw))
}

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func NewHandler(writer TraceWriter) http.Handler {
	if writer == nil {
		writer = DefaultTraceWriter
	}
	mux := http.NewServeMux()
	healthFn := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{
			"service": "ace-lab-08-traced-api",
			"status":  "ok",
		})
	}
	mux.HandleFunc("GET /", healthFn)
	mux.HandleFunc("GET /healthz", healthFn)

	checkoutFn := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		projectID := envOr("PROJECT_ID", "local-project")
		traceID, parentSpan := ParseTraceHeader(r.Header.Get("X-Cloud-Trace-Context"))

		delayMS, err := strconv.Atoi(r.URL.Query().Get("delay_ms"))
		if err != nil {
			delayMS = 60
		}
		if delayMS < 0 {
			delayMS = 0
		} else if delayMS > 2000 {
			delayMS = 2000
		}
		inj := strings.ToLower(r.URL.Query().Get("inject_error"))
		injectErr := inj == "1" || inj == "true" || inj == "yes"

		t0 := time.Now().UTC()
		if delayMS > 0 {
			time.Sleep(time.Duration(delayMS) * time.Millisecond)
		}
		t1 := time.Now().UTC()
		half := delayMS / 2
		if half < 1 {
			half = 1
		}
		tMid := t0.Add(time.Duration(half) * time.Millisecond)

		spans := []map[string]any{
			buildChildSpan(projectID, traceID, parentSpan, "inventory_db_lookup", t0, tMid),
			buildChildSpan(projectID, traceID, parentSpan, "payment_gateway_authorize", tMid, t1),
		}
		exported := writer(r.Context(), projectID, spans)

		if injectErr {
			emitCorrelatedLog(projectID, traceID, parentSpan, "ERROR", "injected_checkout_failure", map[string]any{
				"delay_ms":       delayMS,
				"error_code":     "PAYMENT_UPSTREAM_500",
				"trace_exported": exported,
			})
			w.WriteHeader(http.StatusInternalServerError)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"status":         "error",
				"event":          "injected_checkout_failure",
				"trace_id":       traceID,
				"trace_exported": exported,
			})
			return
		}

		emitCorrelatedLog(projectID, traceID, parentSpan, "INFO", "checkout_succeeded", map[string]any{
			"delay_ms":       delayMS,
			"trace_exported": exported,
		})
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"status":         "ok",
			"event":          "checkout_succeeded",
			"delay_ms":       delayMS,
			"trace_id":       traceID,
			"trace_exported": exported,
		})
	}
	mux.HandleFunc("GET /checkout", checkoutFn)
	mux.HandleFunc("POST /checkout", checkoutFn)

	return mux
}

func main() {
	srv := &http.Server{
		Addr:              "0.0.0.0:" + envOr("PORT", "8080"),
		Handler:           NewHandler(nil),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Fatal(srv.ListenAndServe())
}
