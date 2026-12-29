package loadgen_test

import (
	"strings"
	"testing"

	"ace-labs/lab-08-observability-logging-monitoring-peering/app/loadgen"
)

func TestGenerateTrafficCountsAndTraces(t *testing.T) {
	sum := loadgen.GenerateTraffic("https://traced.example.run.app", "tok", 2, 3, 10, func(u string, h map[string]string) (int, string, error) {
		if strings.Contains(u, "inject_error=true") {
			return 500, `{"trace_id":"t-err"}`, nil
		}
		return 200, `{"trace_id":"t-ok"}`, nil
	})
	if sum.OKRequests != 2 || sum.ErrorRequests != 3 || len(sum.TraceIDs) != 5 {
		t.Fatalf("unexpected summary: %+v", sum)
	}
}
