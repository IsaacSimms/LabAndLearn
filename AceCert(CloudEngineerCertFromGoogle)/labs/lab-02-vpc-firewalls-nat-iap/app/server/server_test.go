package server_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"ace-labs/lab-02-vpc-firewalls-nat-iap/app/server"
)

func TestLab02StatusServerEndpoints(t *testing.T) {
	ts := httptest.NewServer(server.NewHandler())
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("got status %d, want 200", resp.StatusCode)
	}
	var payload server.StatusPayload
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatal(err)
	}
	if payload.Status != "ok" || payload.Service != "ace-lab-02-private-api" {
		t.Fatalf("unexpected payload: %+v", payload)
	}

	resp404, err := http.Get(ts.URL + "/missing")
	if err != nil {
		t.Fatal(err)
	}
	defer resp404.Body.Close()
	if resp404.StatusCode != http.StatusNotFound {
		t.Fatalf("got status %d, want 404", resp404.StatusCode)
	}
}
