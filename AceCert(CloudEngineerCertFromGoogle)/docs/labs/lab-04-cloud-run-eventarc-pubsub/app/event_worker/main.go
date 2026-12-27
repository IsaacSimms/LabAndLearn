package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func emitStructuredLog(severity, event string, extra map[string]any) {
	rec := map[string]any{
		"severity":  severity,
		"component": "ace-lab-04-event-worker",
		"event":     event,
		"revision":  envOr("K_REVISION", "local"),
	}
	for k, v := range extra {
		rec[k] = v
	}
	raw, _ := json.Marshal(rec)
	fmt.Println(string(raw))
}

func NewHandler() http.Handler {
	mux := http.NewServeMux()

	healthFn := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{
			"service": "ace-lab-04-event-worker",
			"status":  "ok",
		})
	}
	mux.HandleFunc("GET /", healthFn)
	mux.HandleFunc("GET /healthz", healthFn)

	mux.HandleFunc("POST /pubsub", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		var envelope struct {
			Message *struct {
				Data      string `json:"data"`
				MessageID string `json:"messageId"`
			} `json:"message"`
		}
		if err := json.NewDecoder(r.Body).Decode(&envelope); err != nil || envelope.Message == nil {
			emitStructuredLog("ERROR", "invalid_pubsub_envelope", nil)
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": "invalid Pub/Sub envelope"})
			return
		}

		decoded := []byte("{}")
		if envelope.Message.Data != "" {
			if b, err := base64.StdEncoding.DecodeString(envelope.Message.Data); err == nil {
				decoded = b
			}
		}
		var payload any
		if err := json.Unmarshal(decoded, &payload); err != nil {
			payload = map[string]string{"raw": string(decoded)}
		}
		msgID := envelope.Message.MessageID
		if msgID == "" {
			msgID = "unknown"
		}

		emitStructuredLog("INFO", "event_processed", map[string]any{
			"source":     "pubsub",
			"message_id": msgID,
			"payload":    payload,
		})
		_ = json.NewEncoder(w).Encode(map[string]any{
			"processed":  true,
			"source":     "pubsub",
			"message_id": msgID,
		})
	})

	mux.HandleFunc("POST /cloudevent", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		ceType := r.Header.Get("ce-type")
		ceSubject := r.Header.Get("ce-subject")
		var body struct {
			Bucket string `json:"bucket"`
			Name   string `json:"name"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)

		if ceType == "" && body.Bucket == "" {
			emitStructuredLog("ERROR", "invalid_cloudevent", nil)
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": "missing CloudEvent headers/body"})
			return
		}

		emitStructuredLog("INFO", "event_processed", map[string]any{
			"source":      "eventarc-gcs",
			"ce_type":     ceType,
			"ce_subject":  ceSubject,
			"bucket":      body.Bucket,
			"object_name": body.Name,
		})
		_ = json.NewEncoder(w).Encode(map[string]any{
			"processed": true,
			"source":    "eventarc-gcs",
			"bucket":    body.Bucket,
			"object":    body.Name,
		})
	})

	return mux
}

func main() {
	port := envOr("PORT", "8080")
	srv := &http.Server{
		Addr:              "0.0.0.0:" + port,
		Handler:           NewHandler(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Fatal(srv.ListenAndServe())
}
