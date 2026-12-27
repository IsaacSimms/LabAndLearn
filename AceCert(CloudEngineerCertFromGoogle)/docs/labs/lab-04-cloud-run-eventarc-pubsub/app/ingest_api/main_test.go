package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

type fakePublisher struct {
	published [][]byte
}

func (f *fakePublisher) Publish(ctx context.Context, projectID, topicName string, payload []byte) (string, error) {
	f.published = append(f.published, payload)
	return "msg-9001", nil
}

func TestIngestAPIHandlers(t *testing.T) {
	t.Setenv("PROJECT_ID", "proj-4")
	t.Setenv("PUBSUB_TOPIC", "events-4")
	t.Setenv("RELEASE_CHANNEL", "canary-v2")

	pub := &fakePublisher{}
	ts := httptest.NewServer(NewHandler(pub))
	defer ts.Close()

	badResp, err := http.Post(ts.URL+"/ingest", "application/json", bytes.NewBufferString(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	defer badResp.Body.Close()
	if badResp.StatusCode != http.StatusBadRequest {
		t.Fatalf("got %d, want 400", badResp.StatusCode)
	}

	okResp, err := http.Post(ts.URL+"/ingest", "application/json", bytes.NewBufferString(`{"order_id":"ORD-77","amount":25.5}`))
	if err != nil {
		t.Fatal(err)
	}
	defer okResp.Body.Close()
	if okResp.StatusCode != http.StatusAccepted {
		t.Fatalf("got %d, want 202", okResp.StatusCode)
	}
	var out map[string]any
	if err := json.NewDecoder(okResp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if out["message_id"] != "msg-9001" || out["release_channel"] != "canary-v2" {
		t.Fatalf("unexpected response: %+v", out)
	}
	if len(pub.published) != 1 {
		t.Fatalf("got %d published messages, want 1", len(pub.published))
	}
}
