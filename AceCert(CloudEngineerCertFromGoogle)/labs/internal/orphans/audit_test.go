package orphans_test

import (
	"strings"
	"testing"
	"time"

	"ace-labs/internal/orphans"
	"ace-labs/internal/verifycommon"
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

func TestAuditProjectCleanAndDisabledAPI(t *testing.T) {
	r := stubRunner{
		fn: func(cmd []string) verifycommon.CommandResponse {
			joined := strings.Join(cmd, " ")
			switch {
			case strings.Contains(joined, "compute instances list"):
				return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `[{"name":"personal-vm","zone":"us-central1-a","labels":{"env":"home"}}]`}
			case strings.Contains(joined, "container clusters list"):
				return verifycommon.CommandResponse{ReturnCode: 1, Stderr: "Kubernetes Engine API has not been used in project p before or it is disabled."}
			default:
				return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `[]`}
			}
		},
	}

	rep := orphans.AuditProject(r, "clean-proj", []string{"us-central1"}, nil)
	if len(rep.Orphans) != 0 {
		t.Fatalf("got %d orphans, want 0", len(rep.Orphans))
	}
	if len(rep.SkippedCategories) == 0 {
		t.Fatalf("expected skipped category for disabled GKE API")
	}
}

func TestAuditProjectDetectsOrphanedVMAndBucketAndCluster(t *testing.T) {
	r := stubRunner{
		fn: func(cmd []string) verifycommon.CommandResponse {
			joined := strings.Join(cmd, " ")
			switch {
			case strings.Contains(joined, "compute instances list"):
				return verifycommon.CommandResponse{
					ReturnCode: 0,
					Stdout:     `[{"name":"vm-1","zone":"projects/p/zones/us-central1-a","labels":{"managed-by":"ace-labs","lab":"lab-02"}}]`,
				}
			case strings.Contains(joined, "storage buckets list"):
				return verifycommon.CommandResponse{
					ReturnCode: 0,
					Stdout:     `[{"storage_url":"gs://ace-lab-06-vault-abc/","location":"US","resource":{"labels":{"managed-by":"ace-labs"}}}]`,
				}
			case strings.Contains(joined, "container clusters list"):
				return verifycommon.CommandResponse{
					ReturnCode: 0,
					Stdout:     `[{"name":"lab-05-gke-std","location":"us-central1-a"}]`,
				}
			default:
				return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `[]`}
			}
		},
	}

	rep := orphans.AuditProject(r, "dirty-proj", []string{"us-central1"}, nil)
	if len(rep.Orphans) != 3 {
		t.Fatalf("got %d orphans, want 3: %+v", len(rep.Orphans), rep.Orphans)
	}
}
