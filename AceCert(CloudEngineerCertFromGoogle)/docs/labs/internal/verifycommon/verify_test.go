package verifycommon_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"ace-labs/internal/verifycommon"
)

type fakeRunner struct {
	cliFn  func(cmd []string) verifycommon.CommandResponse
	httpFn func(method, url string) (int, string)
}

func (f fakeRunner) RunCLI(cmd []string, timeout time.Duration, dir string) verifycommon.CommandResponse {
	if f.cliFn != nil {
		return f.cliFn(cmd)
	}
	return verifycommon.CommandResponse{ReturnCode: 0, Stdout: "[]"}
}

func (f fakeRunner) HTTPProbe(method, url string, headers map[string]string, body []byte, timeout time.Duration) (int, string, map[string]string) {
	if f.httpFn != nil {
		code, resp := f.httpFn(method, url)
		return code, resp, map[string]string{}
	}
	return 200, "{}", map[string]string{}
}

func TestResolveProjectIDPlaceholderFallsBackToGcloud(t *testing.T) {
	t.Setenv("PROJECT_ID", "your-ace-sandbox-project-id")
	t.Setenv("GOOGLE_CLOUD_PROJECT", "")
	t.Setenv("CLOUDSDK_CORE_PROJECT", "")
	t.Setenv("TF_VAR_project_id", "")

	r := fakeRunner{
		cliFn: func(cmd []string) verifycommon.CommandResponse {
			return verifycommon.CommandResponse{ReturnCode: 0, Stdout: "fallback-gcloud-proj\n"}
		},
	}
	proj, err := verifycommon.ResolveProjectID(r, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if proj != "fallback-gcloud-proj" {
		t.Fatalf("got %q, want fallback-gcloud-proj", proj)
	}
}

func TestExecuteLabVerificationPassFailAndDestroyAppend(t *testing.T) {
	tmp := t.TempDir()
	evDir := filepath.Join(tmp, "evidence")
	if err := os.MkdirAll(evDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(evDir, "iam.png"), []byte("png"), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg := verifycommon.LabVerifierConfig{
		LabDir:   tmp,
		LabID:    "lab-unit",
		LabTitle: "Go Unit Verification Lab",
		Runner:   fakeRunner{},
		Screenshots: []verifycommon.ScreenshotPrompt{
			{Filename: "iam.png", ConsolePath: "IAM -> Roles", WhatToCapture: "Custom role"},
			{Filename: "missing.png", ConsolePath: "Storage", WhatToCapture: "Bucket"},
		},
		OrphanAuditor: func(r verifycommon.Runner, projectID string, regions []string) (int, int) {
			return 0, 14
		},
		RunLiveChecks: func(r verifycommon.Runner, projectID, region, zone, secondary string, tfOut map[string]string) []verifycommon.CheckResult {
			return []verifycommon.CheckResult{
				{CheckID: "c1", Title: "Role ready", Passed: true, Detail: "found"},
				{CheckID: "c2", Title: "Bucket ready", Passed: true, Detail: "found"},
			}
		},
		RunDestroyChecks: func(r verifycommon.Runner, projectID, region, zone, secondary string) []verifycommon.CheckResult {
			return []verifycommon.CheckResult{
				{CheckID: "d1", Title: "Bucket removed", Passed: true, Detail: "404"},
			}
		},
	}

	if rc := verifycommon.ExecuteLabVerification(cfg, []string{"--project", "proj-1"}); rc != 0 {
		t.Fatalf("live verify rc=%d, want 0", rc)
	}

	receiptBytes, err := os.ReadFile(filepath.Join(evDir, "receipt.md"))
	if err != nil {
		t.Fatal(err)
	}
	receipt := string(receiptBytes)
	if !strings.Contains(receipt, "**PASSED** (2/2 checks passed)") {
		t.Fatalf("missing PASSED status in receipt:\n%s", receipt)
	}
	if !strings.Contains(receipt, "- [x] `evidence/iam.png`") || !strings.Contains(receipt, "- [ ] `evidence/missing.png`") {
		t.Fatalf("unexpected screenshot marks in receipt:\n%s", receipt)
	}

	if rc := verifycommon.ExecuteLabVerification(cfg, []string{"--project", "proj-1", "--destroy-check"}); rc != 0 {
		t.Fatalf("destroy verify rc=%d, want 0", rc)
	}
	updatedBytes, err := os.ReadFile(filepath.Join(evDir, "receipt.md"))
	if err != nil {
		t.Fatal(err)
	}
	updated := string(updatedBytes)
	if !strings.Contains(updated, "## Teardown & Orphan Audit Verification") || !strings.Contains(updated, "**CLEAN TEARDOWN VERIFIED**") {
		t.Fatalf("missing teardown block in receipt:\n%s", updated)
	}

	cfg.RunLiveChecks = func(r verifycommon.Runner, projectID, region, zone, secondary string, tfOut map[string]string) []verifycommon.CheckResult {
		return []verifycommon.CheckResult{
			{CheckID: "c1", Title: "Broken rule", Passed: false, Detail: "wrong CIDR", Hint: "Check IAP range"},
		}
	}
	if rc := verifycommon.ExecuteLabVerification(cfg, []string{"--project", "proj-1"}); rc != 1 {
		t.Fatalf("failing verify rc=%d, want 1", rc)
	}
}
