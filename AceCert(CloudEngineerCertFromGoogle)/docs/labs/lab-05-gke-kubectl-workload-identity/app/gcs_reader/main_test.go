package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"google.golang.org/api/googleapi"
)

func TestGCSReader200And403(t *testing.T) {
	okReader := func(ctx context.Context, bucket, obj string) ([]byte, error) {
		return []byte(`{"verified":true}`), nil
	}
	tsOK := httptest.NewServer(NewHandler("bkt-5", "config/cluster-welcome.json", okReader))
	defer tsOK.Close()

	resp, err := http.Get(tsOK.URL + "/probe")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("got %d, want 200", resp.StatusCode)
	}
	var out ProbeResult
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if !out.GCSAccess {
		t.Fatalf("expected GCSAccess=true")
	}

	deniedReader := func(ctx context.Context, bucket, obj string) ([]byte, error) {
		return nil, &googleapi.Error{Code: 403, Message: "storage.objects.get denied"}
	}
	res403 := ProbeGCSObject(context.Background(), "bkt-5", "config/cluster-welcome.json", deniedReader)
	if res403.GCSAccess || res403.StatusCode != 403 {
		t.Fatalf("unexpected 403 result: %+v", res403)
	}
}
