package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"cloud.google.com/go/storage"
	"google.golang.org/api/googleapi"
)

type ProbeResult struct {
	GCSAccess  bool   `json:"gcs_access"`
	StatusCode int    `json:"status_code"`
	Bucket     string `json:"bucket"`
	Object     string `json:"object"`
	Content    any    `json:"content,omitempty"`
	Error      string `json:"error,omitempty"`
}

type ObjectReader func(ctx context.Context, bucketName, objectName string) ([]byte, error)

func DefaultGCSReader(ctx context.Context, bucketName, objectName string) ([]byte, error) {
	client, err := storage.NewClient(ctx)
	if err != nil {
		return nil, err
	}
	defer client.Close()

	rc, err := client.Bucket(bucketName).Object(objectName).NewReader(ctx)
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	return io.ReadAll(rc)
}

func ProbeGCSObject(ctx context.Context, bucketName, objectName string, reader ObjectReader) ProbeResult {
	if strings.TrimSpace(bucketName) == "" {
		return ProbeResult{GCSAccess: false, StatusCode: http.StatusBadRequest, Error: "BUCKET_NAME env unset"}
	}
	if reader == nil {
		reader = DefaultGCSReader
	}
	raw, err := reader(ctx, bucketName, objectName)
	if err != nil {
		code := http.StatusInternalServerError
		var gErr *googleapi.Error
		if errors.As(err, &gErr) && gErr.Code > 0 {
			code = gErr.Code
		} else if strings.Contains(strings.ToLower(err.Error()), "403") || strings.Contains(strings.ToLower(err.Error()), "forbidden") {
			code = http.StatusForbidden
		}
		return ProbeResult{
			GCSAccess:  false,
			StatusCode: code,
			Bucket:     bucketName,
			Object:     objectName,
			Error:      err.Error(),
		}
	}
	var parsed any
	if err := json.Unmarshal(raw, &parsed); err != nil {
		parsed = map[string]string{"raw": string(raw)}
	}
	return ProbeResult{
		GCSAccess:  true,
		StatusCode: http.StatusOK,
		Bucket:     bucketName,
		Object:     objectName,
		Content:    parsed,
	}
}

func emitProbeLog(res ProbeResult) {
	sev := "ERROR"
	ev := "wif_gcs_read_denied"
	if res.GCSAccess {
		sev = "INFO"
		ev = "wif_gcs_read_ok"
	}
	raw, _ := json.Marshal(map[string]any{
		"severity":    sev,
		"component":   "ace-lab-05-gcs-reader",
		"event":       ev,
		"gcs_access":  res.GCSAccess,
		"status_code": res.StatusCode,
		"bucket":      res.Bucket,
		"object":      res.Object,
		"error":       res.Error,
	})
	fmt.Println(string(raw))
}

func NewHandler(bucketName, objectName string, reader ObjectReader) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"alive": true, "service": "ace-lab-05-gcs-reader"})
	})
	probeFn := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()

		res := ProbeGCSObject(ctx, bucketName, objectName, reader)
		emitProbeLog(res)
		if res.GCSAccess {
			w.WriteHeader(http.StatusOK)
		} else {
			w.WriteHeader(http.StatusForbidden)
		}
		_ = json.NewEncoder(w).Encode(res)
	}
	mux.HandleFunc("GET /", probeFn)
	mux.HandleFunc("GET /probe", probeFn)
	return mux
}

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func main() {
	bucket := os.Getenv("BUCKET_NAME")
	object := envOr("OBJECT_NAME", "config/cluster-welcome.json")
	pollSec, err := strconv.Atoi(envOr("POLL_INTERVAL_SEC", "15"))
	if err != nil || pollSec < 5 {
		pollSec = 15
	}

	go func() {
		for {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			res := ProbeGCSObject(ctx, bucket, object, nil)
			cancel()
			emitProbeLog(res)
			time.Sleep(time.Duration(pollSec) * time.Second)
		}
	}()

	srv := &http.Server{
		Addr:              "0.0.0.0:" + envOr("PORT", "8080"),
		Handler:           NewHandler(bucket, object, nil),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Fatal(srv.ListenAndServe())
}
