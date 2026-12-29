package statusserver_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"ace-labs/lab-03-compute-mig-lb-failover/app/statusserver"
)

func TestStatusServerHealthToggle(t *testing.T) {
	state := statusserver.NewState(true, "v2")
	ts := httptest.NewServer(statusserver.NewHandler(state))
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("got %d, want 200", resp.StatusCode)
	}
	var snap statusserver.Snapshot
	if err := json.NewDecoder(resp.Body).Decode(&snap); err != nil {
		t.Fatal(err)
	}
	if snap.Version != "v2" || !snap.Healthy {
		t.Fatalf("unexpected initial snapshot: %+v", snap)
	}

	postResp, err := http.Post(ts.URL+"/toggle-health", "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer postResp.Body.Close()
	if postResp.StatusCode != http.StatusOK {
		t.Fatalf("toggle got %d, want 200", postResp.StatusCode)
	}

	unhealthyResp, err := http.Get(ts.URL + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	defer unhealthyResp.Body.Close()
	if unhealthyResp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("after toggle got %d, want 500", unhealthyResp.StatusCode)
	}
}
