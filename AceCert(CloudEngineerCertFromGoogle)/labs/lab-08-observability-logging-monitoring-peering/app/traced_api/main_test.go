package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTracedAPICheckoutAndErrorInjection(t *testing.T) {
	t.Setenv("PROJECT_ID", "proj-8")
	var exported [][]map[string]any

	ts := httptest.NewServer(NewHandler(func(ctx context.Context, projectID string, spans []map[string]any) bool {
		exported = append(exported, spans)
		return true
	}))
	defer ts.Close()

	reqOK, _ := http.NewRequest(http.MethodGet, ts.URL+"/checkout?delay_ms=5", nil)
	reqOK.Header.Set("X-Cloud-Trace-Context", "0123456789abcdef0123456789abcdef/42;o=1")
	respOK, err := http.DefaultClient.Do(reqOK)
	if err != nil {
		t.Fatal(err)
	}
	defer respOK.Body.Close()
	if respOK.StatusCode != http.StatusOK {
		t.Fatalf("got %d, want 200", respOK.StatusCode)
	}
	var bodyOK map[string]any
	_ = json.NewDecoder(respOK.Body).Decode(&bodyOK)
	if bodyOK["trace_id"] != "0123456789abcdef0123456789abcdef" || len(exported) != 1 || len(exported[0]) != 2 {
		t.Fatalf("unexpected trace export: body=%+v, batches=%d", bodyOK, len(exported))
	}

	respErr, err := http.Get(ts.URL + "/checkout?delay_ms=1&inject_error=true")
	if err != nil {
		t.Fatal(err)
	}
	defer respErr.Body.Close()
	if respErr.StatusCode != http.StatusInternalServerError {
		t.Fatalf("got %d, want 500", respErr.StatusCode)
	}
}
