package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestEventWorkerPubSubAndCloudEvent(t *testing.T) {
	ts := httptest.NewServer(NewHandler())
	defer ts.Close()

	b64 := base64.StdEncoding.EncodeToString([]byte(`{"order_id":"ORD-77"}`))
	psResp, err := http.Post(ts.URL+"/pubsub", "application/json", bytes.NewBufferString(`{"message":{"data":"`+b64+`","messageId":"m-1"}}`))
	if err != nil {
		t.Fatal(err)
	}
	defer psResp.Body.Close()
	if psResp.StatusCode != http.StatusOK {
		t.Fatalf("pubsub got %d, want 200", psResp.StatusCode)
	}
	var psOut map[string]any
	_ = json.NewDecoder(psResp.Body).Decode(&psOut)
	if psOut["source"] != "pubsub" {
		t.Fatalf("unexpected pubsub out: %+v", psOut)
	}

	req, err := http.NewRequest(http.MethodPost, ts.URL+"/cloudevent", bytes.NewBufferString(`{"bucket":"bkt-4","name":"inv.json"}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("ce-type", "google.cloud.storage.object.v1.finalized")
	req.Header.Set("ce-subject", "objects/inv.json")

	ceResp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer ceResp.Body.Close()
	if ceResp.StatusCode != http.StatusOK {
		t.Fatalf("cloudevent got %d, want 200", ceResp.StatusCode)
	}
	var ceOut map[string]any
	_ = json.NewDecoder(ceResp.Body).Decode(&ceOut)
	if ceOut["source"] != "eventarc-gcs" {
		t.Fatalf("unexpected cloudevent out: %+v", ceOut)
	}
}
