package loadgen

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type Summary struct {
	OKRequests    int      `json:"ok_requests"`
	ErrorRequests int      `json:"error_requests"`
	TraceIDs      []string `json:"trace_ids"`
}

type Sender func(url string, headers map[string]string) (int, string, error)

func DefaultSender(url string, headers map[string]string) (int, string, error) {
	client := &http.Client{Timeout: 15 * time.Second}
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return 0, "", err
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(raw), nil
}

func randomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func extractTraceID(body, fallback string) string {
	var parsed map[string]any
	if json.Unmarshal([]byte(body), &parsed) == nil {
		if tid, ok := parsed["trace_id"].(string); ok && tid != "" {
			return tid
		}
	}
	return fallback
}

func GenerateTraffic(baseURL, idToken string, normalCount, errorCount, delayMS int, send Sender) Summary {
	if send == nil {
		send = DefaultSender
	}
	cleanBase := strings.TrimRight(baseURL, "/")
	var sum Summary

	for i := 0; i < normalCount; i++ {
		tid := randomHex(16)
		hdrs := map[string]string{
			"Authorization":         "Bearer " + idToken,
			"X-Cloud-Trace-Context": fmt.Sprintf("%s/%d;o=1", tid, i+1),
		}
		code, body, err := send(fmt.Sprintf("%s/checkout?delay_ms=%d", cleanBase, delayMS), hdrs)
		if err == nil && code == http.StatusOK {
			sum.OKRequests++
		}
		sum.TraceIDs = append(sum.TraceIDs, extractTraceID(body, tid))
	}

	for j := 0; j < errorCount; j++ {
		tid := randomHex(16)
		hdrs := map[string]string{
			"Authorization":         "Bearer " + idToken,
			"X-Cloud-Trace-Context": fmt.Sprintf("%s/%d;o=1", tid, 100+j),
		}
		code, body, err := send(fmt.Sprintf("%s/checkout?delay_ms=80&inject_error=true", cleanBase), hdrs)
		if err == nil && code == http.StatusInternalServerError {
			sum.ErrorRequests++
		}
		sum.TraceIDs = append(sum.TraceIDs, extractTraceID(body, tid))
	}

	return sum
}
