package lab03_test

import (
	"strings"
	"testing"
	"time"

	"ace-labs/internal/verifycommon"
	lab03 "ace-labs/lab-03-compute-mig-lb-failover"
)

type stubRunner struct {
	cliFn  func(cmd []string) verifycommon.CommandResponse
	httpFn func(method, url string) (int, string)
}

func (s stubRunner) RunCLI(cmd []string, timeout time.Duration, dir string) verifycommon.CommandResponse {
	return s.cliFn(cmd)
}

func (s stubRunner) HTTPProbe(method, url string, headers map[string]string, body []byte, timeout time.Duration) (int, string, map[string]string) {
	c, b := s.httpFn(method, url)
	return c, b, map[string]string{}
}

func TestLab03VerifyPassFailAndDestroy(t *testing.T) {
	brokenHC := false
	r := stubRunner{
		cliFn: func(cmd []string) verifycommon.CommandResponse {
			j := strings.Join(cmd, " ")
			switch {
			case strings.Contains(j, "compute firewall-rules list"):
				ranges := `"130.211.0.0/22","35.191.0.0/16"`
				if brokenHC {
					ranges = `"10.30.0.0/24"`
				}
				return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `[{"name":"ace-lab-03-allow-hc-abc","disabled":false,"sourceRanges":[` + ranges + `]}]`}
			case strings.Contains(j, "compute backend-services list"):
				return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `[{"name":"ace-lab-03-backend-abc"}]`}
			case strings.Contains(j, "compute backend-services get-health"):
				return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `[{"status":{"healthStatus":[{"healthState":"HEALTHY"},{"healthState":"HEALTHY"}]}}]`}
			case strings.Contains(j, "compute instance-groups managed list"):
				return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `[{"name":"ace-lab-03-mig-abc","versions":[{"instanceTemplate":".../ace-lab-03-tpl-v2-1"}],"status":{"isStable":true}}]`}
			case strings.Contains(j, "compute disks list"):
				return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `[{"name":"ace-lab-03-data-abc","sizeGb":"20"}]`}
			case strings.Contains(j, "compute snapshots list"):
				return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `[{"name":"ace-lab-03-snap-1","status":"READY","sourceDisk":".../ace-lab-03-data-abc"}]`}
			default:
				return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `[]`}
			}
		},
		httpFn: func(method, url string) (int, string) {
			return 200, `{"version":"v2","zone":"us-central1-a"}`
		},
	}

	tfOut := map[string]string{"lb_ip_address": "203.0.113.10"}
	for _, c := range lab03.RunLiveChecks(r, "p", "us-central1", "us-central1-a", "us-east1", tfOut) {
		if !c.Passed {
			t.Fatalf("check %s failed: %+v", c.CheckID, c)
		}
	}

	brokenHC = true
	failed := false
	for _, c := range lab03.RunLiveChecks(r, "p", "us-central1", "us-central1-a", "us-east1", tfOut) {
		if c.CheckID == "hc-firewall" && !c.Passed {
			failed = true
		}
	}
	if !failed {
		t.Fatalf("expected hc-firewall to fail when probe CIDRs missing")
	}

	dirtyDestroy := lab03.RunDestroyChecks(r, "p", "us-central1", "us-central1-a", "us-east1")
	snapFailed := false
	for _, c := range dirtyDestroy {
		if c.CheckID == "destroy-snapshots" && !c.Passed {
			snapFailed = true
		}
	}
	if !snapFailed {
		t.Fatalf("expected destroy-snapshots to detect lingering manual snapshot")
	}

	clean := stubRunner{
		cliFn: func(cmd []string) verifycommon.CommandResponse {
			return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `[]`}
		},
		httpFn: r.httpFn,
	}
	for _, c := range lab03.RunDestroyChecks(clean, "p", "us-central1", "us-central1-a", "us-east1") {
		if !c.Passed {
			t.Fatalf("clean destroy check %s failed", c.CheckID)
		}
	}
}
