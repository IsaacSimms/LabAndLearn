package lab01_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"ace-labs/internal/verifycommon"
	lab01 "ace-labs/lab-01-iam-sa-impersonation"
	"ace-labs/lab-01-iam-sa-impersonation/app/probe"
)

type mockRunner struct {
	fn func(cmd []string) verifycommon.CommandResponse
}

func (m mockRunner) RunCLI(cmd []string, timeout time.Duration, dir string) verifycommon.CommandResponse {
	return m.fn(cmd)
}

func (m mockRunner) HTTPProbe(method, url string, headers map[string]string, body []byte, timeout time.Duration) (int, string, map[string]string) {
	return 200, "{}", map[string]string{}
}

func TestLab01VerifyPassFailAndDestroy(t *testing.T) {
	tfOut := map[string]string{
		"custom_role_id":  "aceLab01StorageAuditor_abc",
		"reader_sa_email": "ace-lab-01-reader-abc@p.iam.gserviceaccount.com",
		"writer_sa_email": "ace-lab-01-writer-abc@p.iam.gserviceaccount.com",
		"bucket_name":     "ace-lab-01-iam-abc",
		"secret_id":       "ace-lab-01-secret-abc",
	}

	overPriv := false
	r := mockRunner{
		fn: func(cmd []string) verifycommon.CommandResponse {
			j := strings.Join(cmd, " ")
			switch {
			case strings.Contains(j, "config get-value account"):
				return verifycommon.CommandResponse{ReturnCode: 0, Stdout: "student@gmail.com\n"}
			case strings.Contains(j, "iam roles describe"):
				return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `{"includedPermissions":["storage.buckets.get","storage.objects.list"]}`}
			case strings.Contains(j, "iam service-accounts get-iam-policy"):
				return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `{"bindings":[{"role":"roles/iam.serviceAccountTokenCreator","members":["user:student@gmail.com"]}]}`}
			case strings.Contains(j, "iam service-accounts keys list"):
				return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `[]`}
			case strings.Contains(j, "secrets get-iam-policy"):
				return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `{"bindings":[{"role":"roles/secretmanager.secretAccessor","members":["serviceAccount:` + tfOut["reader_sa_email"] + `"]}]}`}
			case strings.Contains(j, "storage buckets get-iam-policy"):
				role := "roles/storage.objectCreator"
				if overPriv {
					role = "roles/storage.admin"
				}
				return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `{"bindings":[{"role":"` + role + `","members":["serviceAccount:` + tfOut["writer_sa_email"] + `"]}]}`}
			default:
				return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `[]`}
			}
		},
	}

	liveFn := lab01.BuildLiveChecks(func(ctx context.Context, projectID, bucketName, secretID, readerSA, writerSA string) []probe.Outcome {
		return []probe.Outcome{{ProbeID: "p1", Passed: true, ActualStatus: 200}}
	})

	checks := liveFn(r, "p", "us-central1", "us-central1-a", "us-east1", tfOut)
	for _, c := range checks {
		if !c.Passed {
			t.Fatalf("expected check %s to pass, got: %+v", c.CheckID, c)
		}
	}

	overPriv = true
	failChecks := liveFn(r, "p", "us-central1", "us-central1-a", "us-east1", tfOut)
	foundFail := false
	for _, c := range failChecks {
		if c.CheckID == "bucket-least-priv" && !c.Passed {
			foundFail = true
		}
	}
	if !foundFail {
		t.Fatalf("expected bucket-least-priv to fail when roles/storage.admin still bound")
	}

	cleanRunner := mockRunner{fn: func(cmd []string) verifycommon.CommandResponse {
		return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `[]`}
	}}
	for _, c := range lab01.RunDestroyChecks(cleanRunner, "p", "us-central1", "us-central1-a", "us-east1") {
		if !c.Passed {
			t.Fatalf("destroy check %s failed: %+v", c.CheckID, c)
		}
	}
}
