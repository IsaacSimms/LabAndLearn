package lab06_test

import (
	"strings"
	"testing"
	"time"

	"ace-labs/internal/verifycommon"
	lab06 "ace-labs/lab-06-storage-gcs-kms-lifecycle"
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

func TestLab06VerifyPassFailAndDestroy(t *testing.T) {
	missingMarker := false
	r := stubRunner{
		fn: func(cmd []string) verifycommon.CommandResponse {
			j := strings.Join(cmd, " ")
			switch {
			case strings.Contains(j, "storage buckets list"):
				return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `[{"storage_url":"gs://ace-lab-06-vault-abc/"}]`}
			case strings.Contains(j, "storage buckets describe"):
				return verifycommon.CommandResponse{
					ReturnCode: 0,
					Stdout:     `{"name":"ace-lab-06-vault-abc","rpo":"ASYNC_TURBO","custom_placement_config":{"data_locations":["US-CENTRAL1","US-EAST1"]},"default_kms_key":"projects/p/locations/us/keyRings/r/cryptoKeys/ace-lab-06-key-abc","uniform_bucket_level_access":true,"versioning_enabled":true,"soft_delete_policy":{"retentionDurationSeconds":604800},"lifecycle_config":{"rule":[{},{},{}]}}`,
				}
			case strings.Contains(j, "iam service-accounts get-iam-policy"):
				return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `{"bindings":[{"role":"roles/iam.serviceAccountTokenCreator","members":["user:a@b.com"]}]}`}
			case strings.Contains(j, "storage cat"):
				if missingMarker {
					return verifycommon.CommandResponse{ReturnCode: 1, Stderr: "not found"}
				}
				return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `{"restored_from_generation":1001,"steps":[{},{},{},{},{}]}`}
			default:
				return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `[]`}
			}
		},
	}

	tfOut := map[string]string{"signer_sa_email": "ace-lab-06-signer-abc@p.iam.gserviceaccount.com"}
	for _, c := range lab06.RunLiveChecks(r, "p", "us-central1", "us-central1-a", "us-east1", tfOut) {
		if !c.Passed {
			t.Fatalf("check %s failed: %+v", c.CheckID, c)
		}
	}

	missingMarker = true
	failed := false
	for _, c := range lab06.RunLiveChecks(r, "p", "us-central1", "us-central1-a", "us-east1", tfOut) {
		if c.CheckID == "gcs-ops-drill-executed" && !c.Passed {
			failed = true
		}
	}
	if !failed {
		t.Fatalf("expected gcs-ops-drill-executed to fail when marker absent")
	}

	clean := stubRunner{fn: func(cmd []string) verifycommon.CommandResponse {
		return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `[]`}
	}}
	for _, c := range lab06.RunDestroyChecks(clean, "p", "us-central1", "us-central1-a", "us-east1") {
		if !c.Passed {
			t.Fatalf("destroy check %s failed", c.CheckID)
		}
	}
}
