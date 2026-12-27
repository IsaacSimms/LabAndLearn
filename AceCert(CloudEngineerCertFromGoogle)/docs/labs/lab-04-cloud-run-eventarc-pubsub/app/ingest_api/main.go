package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"cloud.google.com/go/pubsub"
)

type Publisher interface {
	Publish(ctx context.Context, projectID, topicName string, payload []byte) (string, error)
}

type GCPPubSubPublisher struct{}

func (GCPPubSubPublisher) Publish(ctx context.Context, projectID, topicName string, payload []byte) (string, error) {
	client, err := pubsub.NewClient(ctx, projectID)
	if err != nil {
		return "", err
	}
	defer client.Close()

	res := client.Topic(topicName).Publish(ctx, &pubsub.Message{
		Data:       payload,
		Attributes: map[string]string{"source": "ingest-api"},
	})
	return res.Get(ctx)
}

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func emitStructuredLog(severity, event string, extra map[string]any) {
	rec := map[string]any{
		"severity":        severity,
		"component":       "ace-lab-04-ingest-api",
		"event":           event,
		"revision":        envOr("K_REVISION", "local"),
		"release_channel": envOr("RELEASE_CHANNEL", "stable-v1"),
	}
	for k, v := range extra {
		rec[k] = v
	}
	raw, _ := json.Marshal(rec)
	fmt.Println(string(raw))
}

func NewHandler(pub Publisher) http.Handler {
	if pub == nil {
		pub = GCPPubSubPublisher{}
	}
	mux := http.NewServeMux()

	healthFn := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"service":         "ace-lab-04-ingest-api",
			"status":          "ok",
			"release_channel": envOr("RELEASE_CHANNEL", "stable-v1"),
			"revision":        envOr("K_REVISION", "local"),
		})
	}
	mux.HandleFunc("GET /", healthFn)
	mux.HandleFunc("GET /healthz", healthFn)

	mux.HandleFunc("POST /ingest", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		var reqBody struct {
			OrderID string  `json:"order_id"`
			Amount  float64 `json:"amount"`
		}
		if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil || strings.TrimSpace(reqBody.OrderID) == "" {
			emitStructuredLog("WARNING", "invalid_ingest_payload", map[string]any{"reason": "missing order_id"})
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": "order_id is required"})
			return
		}

		projectID := envOr("PROJECT_ID", "local-project")
		topicName := envOr("PUBSUB_TOPIC", "local-topic")
		release := envOr("RELEASE_CHANNEL", "stable-v1")

		msgBytes, _ := json.Marshal(map[string]any{
			"order_id":   strings.TrimSpace(reqBody.OrderID),
			"amount":     reqBody.Amount,
			"emitted_by": release,
		})

		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()

		msgID, err := pub.Publish(ctx, projectID, topicName, msgBytes)
		if err != nil {
			emitStructuredLog("ERROR", "pubsub_publish_failed", map[string]any{"error": err.Error()})
			w.WriteHeader(http.StatusInternalServerError)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
			return
		}

		emitStructuredLog("INFO", "message_published", map[string]any{
			"order_id":   reqBody.OrderID,
			"message_id": msgID,
			"topic":      topicName,
		})
		w.WriteHeader(http.StatusAccepted)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"published":       true,
			"order_id":        reqBody.OrderID,
			"message_id":      msgID,
			"release_channel": release,
			"revision":        envOr("K_REVISION", "local"),
		})
	})

	return mux
}

func main() {
	port := envOr("PORT", "8080")
	srv := &http.Server{
		Addr:              "0.0.0.0:" + port,
		Handler:           NewHandler(nil),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Fatal(srv.ListenAndServe())
}
