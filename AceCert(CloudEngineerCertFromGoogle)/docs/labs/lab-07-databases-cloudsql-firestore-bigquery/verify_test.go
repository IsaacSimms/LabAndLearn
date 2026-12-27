package lab07_test

import (
	"strings"
	"testing"
	"time"

	"ace-labs/internal/verifycommon"
	lab07 "ace-labs/lab-07-databases-cloudsql-firestore-bigquery"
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

func TestLab07VerifyPassFailAndDestroy(t *testing.T) {
	noBackup := false
	r := stubRunner{
		fn: func(cmd []string) verifycommon.CommandResponse {
			j := strings.Join(cmd, " ")
			switch {
			case strings.Contains(j, "sql instances list"):
				return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `[{"name":"ace-lab-07-pg-111","state":"RUNNABLE","databaseVersion":"POSTGRES_15"}]`}
			case strings.Contains(j, "sql backups list"):
				if noBackup {
					return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `[]`}
				}
				return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `[{"id":"99","status":"SUCCESSFUL","type":"ON_DEMAND"}]`}
			case strings.Contains(j, "firestore databases list"):
				return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `[{"name":"projects/p/databases/ace-lab-07-fs-111","type":"FIRESTORE_NATIVE"}]`}
			case strings.HasPrefix(j, "bq show"):
				return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `{"numRows":"1500","timePartitioning":{"field":"event_date"},"clustering":{"fields":["region","customer_tier"]}}`}
			case strings.HasPrefix(j, "bq query"):
				return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `{"totalBytesProcessed":"1500"}`}
			default:
				return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `[]`}
			}
		},
	}

	tfOut := map[string]string{"bigquery_dataset_id": "ace_lab_07_111"}
	for _, c := range lab07.RunLiveChecks(r, "p", "us-central1", "us-central1-a", "us-east1", tfOut) {
		if !c.Passed {
			t.Fatalf("check %s failed: %+v", c.CheckID, c)
		}
	}

	noBackup = true
	failed := false
	for _, c := range lab07.RunLiveChecks(r, "p", "us-central1", "us-central1-a", "us-east1", tfOut) {
		if c.CheckID == "cloudsql-on-demand-backup" && !c.Passed {
			failed = true
		}
	}
	if !failed {
		t.Fatalf("expected cloudsql-on-demand-backup to fail when missing")
	}

	clean := stubRunner{fn: func(cmd []string) verifycommon.CommandResponse {
		return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `[]`}
	}}
	for _, c := range lab07.RunDestroyChecks(clean, "p", "us-central1", "us-central1-a", "us-east1") {
		if !c.Passed {
			t.Fatalf("destroy check %s failed", c.CheckID)
		}
	}
}
