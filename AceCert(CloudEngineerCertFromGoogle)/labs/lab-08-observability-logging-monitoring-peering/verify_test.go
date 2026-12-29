package lab08_test

import (
	"strings"
	"testing"
	"time"

	"ace-labs/internal/verifycommon"
	lab08 "ace-labs/lab-08-observability-logging-monitoring-peering"
)

type stubRunner struct {
	fn func(cmd []string) verifycommon.CommandResponse
}

func (s stubRunner) RunCLI(cmd []string, timeout time.Duration, dir string) verifycommon.CommandResponse {
	return s.fn(cmd)
}

func (s stubRunner) HTTPProbe(method, url string, headers map[string]string, body []byte, timeout time.Duration) (int, string, map[string]string) {
	return 200, "{}", map[string]string{}
}

func TestLab08VerifyPassFailAndDestroy(t *testing.T) {
	inactivePeer := false
	r := stubRunner{
		fn: func(cmd []string) verifycommon.CommandResponse {
			j := strings.Join(cmd, " ")
			switch {
			case strings.Contains(j, "compute networks list"):
				if inactivePeer {
					return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `[{"name":"ace-lab-08-alpha-xyz","peerings":[{"state":"INACTIVE"}]},{"name":"ace-lab-08-beta-xyz","peerings":[]}]`}
				}
				return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `[{"name":"ace-lab-08-alpha-xyz","peerings":[{"state":"ACTIVE"}]},{"name":"ace-lab-08-beta-xyz","peerings":[{"state":"ACTIVE"}]}]`}
			case strings.Contains(j, "compute instances list"):
				return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `[{"name":"ace-lab-08-ops-vm-xyz","zone":"us-central1-a"},{"name":"ace-lab-08-peer-vm-xyz","networkInterfaces":[{"networkIP":"10.80.2.5"}]}]`}
			case strings.Contains(j, "compute ssh"):
				return verifycommon.CommandResponse{ReturnCode: 0, Stdout: "active\n" + `{"vpc":"vpc-beta","peering":"reachable"}` + "\n"}
			case strings.Contains(j, "logging sinks list"):
				return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `[{"name":"ace-lab-08-error-sink-xyz"}]`}
			case strings.Contains(j, "logging metrics list"):
				return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `[{"name":"ace_lab_08_checkout_errors_xyz"}]`}
			case strings.Contains(j, "alpha monitoring policies list"):
				return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `[{"displayName":"ACE Lab 08 Checkout Error Spike (xyz)"}]`}
			case strings.Contains(j, "logging read"):
				return verifycommon.CommandResponse{
					ReturnCode: 0,
					Stdout:     `[{"trace":"projects/p/traces/1","jsonPayload":{"event":"checkout_succeeded"}},{"jsonPayload":{"event":"injected_checkout_failure"}},{"jsonPayload":{"event":"injected_checkout_failure"}},{"jsonPayload":{"event":"injected_checkout_failure"}}]`,
				}
			default:
				return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `[]`}
			}
		},
	}

	for _, c := range lab08.RunLiveChecks(r, "p", "us-central1", "us-central1-a", "us-east1", map[string]string{}) {
		if !c.Passed {
			t.Fatalf("check %s failed: %+v", c.CheckID, c)
		}
	}

	inactivePeer = true
	failed := false
	for _, c := range lab08.RunLiveChecks(r, "p", "us-central1", "us-central1-a", "us-east1", map[string]string{}) {
		if c.CheckID == "vpc-peering-active" && !c.Passed {
			failed = true
		}
	}
	if !failed {
		t.Fatalf("expected vpc-peering-active to fail when one-sided INACTIVE")
	}

	clean := stubRunner{fn: func(cmd []string) verifycommon.CommandResponse {
		return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `[]`}
	}}
	for _, c := range lab08.RunDestroyChecks(clean, "p", "us-central1", "us-central1-a", "us-east1") {
		if !c.Passed {
			t.Fatalf("destroy check %s failed", c.CheckID)
		}
	}
}
