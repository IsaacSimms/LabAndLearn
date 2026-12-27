package lab04_test

import (
	"strings"
	"testing"
	"time"

	"ace-labs/internal/verifycommon"
	lab04 "ace-labs/lab-04-cloud-run-eventarc-pubsub"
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

func TestLab04VerifyPassFailAndDestroy(t *testing.T) {
	missingInvoker := false
	r := stubRunner{
		fn: func(cmd []string) verifycommon.CommandResponse {
			j := strings.Join(cmd, " ")
			switch {
			case strings.Contains(j, "run services list"):
				return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `[{"metadata":{"name":"ace-lab-04-ingest-xyz"}},{"metadata":{"name":"ace-lab-04-worker-xyz"}}]`}
			case strings.Contains(j, "run services describe"):
				return verifycommon.CommandResponse{
					ReturnCode: 0,
					Stdout:     `{"spec":{"template":{"spec":{"containers":[{"image":"us-central1-docker.pkg.dev/p/repo/svc:v1"}]}}},"status":{"traffic":[{"revisionName":"rev-1","percent":80},{"revisionName":"rev-2","percent":20,"tag":"canary"}]}}`,
				}
			case strings.Contains(j, "run services get-iam-policy"):
				if missingInvoker {
					return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `{"bindings":[]}`}
				}
				return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `{"bindings":[{"role":"roles/run.invoker","members":["serviceAccount:ace-lab-04-trig-xyz@p.iam.gserviceaccount.com"]}]}`}
			case strings.Contains(j, "eventarc triggers list"):
				return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `[{"name":"projects/p/locations/us-central1/triggers/ace-lab-04-gcs-trig-xyz"}]`}
			case strings.Contains(j, "run revisions list"):
				return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `[{"name":"rev-1"},{"name":"rev-2"}]`}
			case strings.Contains(j, "logging read"):
				return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `[{"jsonPayload":{"source":"pubsub"}},{"jsonPayload":{"source":"eventarc-gcs"}}]`}
			default:
				return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `[]`}
			}
		},
	}

	for _, c := range lab04.RunLiveChecks(r, "p", "us-central1", "us-central1-a", "us-east1", map[string]string{}) {
		if !c.Passed {
			t.Fatalf("check %s failed: %+v", c.CheckID, c)
		}
	}

	missingInvoker = true
	failed := false
	for _, c := range lab04.RunLiveChecks(r, "p", "us-central1", "us-central1-a", "us-east1", map[string]string{}) {
		if c.CheckID == "worker-run-invoker" && !c.Passed {
			failed = true
		}
	}
	if !failed {
		t.Fatalf("expected worker-run-invoker to fail when binding missing")
	}

	clean := stubRunner{fn: func(cmd []string) verifycommon.CommandResponse {
		return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `[]`}
	}}
	for _, c := range lab04.RunDestroyChecks(clean, "p", "us-central1", "us-central1-a", "us-east1") {
		if !c.Passed {
			t.Fatalf("destroy check %s failed", c.CheckID)
		}
	}
}
