package lab05_test

import (
	"strings"
	"testing"
	"time"

	"ace-labs/internal/verifycommon"
	lab05 "ace-labs/lab-05-gke-kubectl-workload-identity"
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

func TestLab05VerifyPassFailAndDestroy(t *testing.T) {
	appGSA := "ace-lab-05-app-xyz@p.iam.gserviceaccount.com"
	missingAnn := false

	r := stubRunner{
		fn: func(cmd []string) verifycommon.CommandResponse {
			j := strings.Join(cmd, " ")
			switch {
			case strings.Contains(j, "container clusters list"):
				return verifycommon.CommandResponse{
					ReturnCode: 0,
					Stdout:     `[{"name":"ace-lab-05-gke-xyz","workloadIdentityConfig":{"workloadPool":"p.svc.id.goog"},"nodePools":[{"config":{"workloadMetadataConfig":{"mode":"GKE_METADATA"}}}]}]`,
				}
			case strings.Contains(j, "iam service-accounts get-iam-policy"):
				return verifycommon.CommandResponse{
					ReturnCode: 0,
					Stdout:     `{"bindings":[{"role":"roles/iam.workloadIdentityUser","members":["serviceAccount:p.svc.id.goog[lab-app/app-ksa]"]}]}`,
				}
			case strings.Contains(j, "kubectl get serviceaccount app-ksa"):
				if missingAnn {
					return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `{"metadata":{"annotations":{}}}`}
				}
				return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `{"metadata":{"annotations":{"iam.gke.io/gcp-service-account":"` + appGSA + `"}}}`}
			case strings.Contains(j, "kubectl get secrets"):
				return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `{"items":[]}`}
			case strings.Contains(j, "kubectl get deployment gcs-reader"):
				return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `{"status":{"readyReplicas":2}}`}
			case strings.Contains(j, "kubectl get hpa"):
				return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `{"items":[{"metadata":{"name":"gcs-reader"}}]}`}
			case strings.Contains(j, "kubectl get service gcs-reader-svc"):
				return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `{"spec":{"type":"ClusterIP"}}`}
			case strings.Contains(j, "kubectl logs"):
				return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `{"event":"wif_gcs_read_ok","gcs_access":true}` + "\n"}
			default:
				return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `[]`}
			}
		},
	}

	tfOut := map[string]string{"app_gsa_email": appGSA}
	for _, c := range lab05.RunLiveChecks(r, "p", "us-central1", "us-central1-a", "us-east1", tfOut) {
		if !c.Passed {
			t.Fatalf("check %s failed: %+v", c.CheckID, c)
		}
	}

	missingAnn = true
	failed := false
	for _, c := range lab05.RunLiveChecks(r, "p", "us-central1", "us-central1-a", "us-east1", tfOut) {
		if c.CheckID == "wif-ksa-annotation" && !c.Passed {
			failed = true
		}
	}
	if !failed {
		t.Fatalf("expected wif-ksa-annotation to fail when KSA annotation missing")
	}

	clean := stubRunner{fn: func(cmd []string) verifycommon.CommandResponse {
		return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `[]`}
	}}
	for _, c := range lab05.RunDestroyChecks(clean, "p", "us-central1", "us-central1-a", "us-east1") {
		if !c.Passed {
			t.Fatalf("destroy check %s failed", c.CheckID)
		}
	}
}
