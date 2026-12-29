package lab02_test

import (
	"strings"
	"testing"
	"time"

	"ace-labs/internal/verifycommon"
	lab02 "ace-labs/lab-02-vpc-firewalls-nat-iap"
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

func TestLab02VerifyPassFailAndDestroy(t *testing.T) {
	clientSA := "ace-lab-02-client-111@p.iam.gserviceaccount.com"
	apiSA := "ace-lab-02-api-111@p.iam.gserviceaccount.com"
	brokenIAP := false

	r := stubRunner{
		fn: func(cmd []string) verifycommon.CommandResponse {
			j := strings.Join(cmd, " ")
			switch {
			case strings.Contains(j, "compute instances list"):
				return verifycommon.CommandResponse{
					ReturnCode: 0,
					Stdout: `[{"name":"ace-lab-02-client-111","status":"RUNNING","zone":"us-central1-a","networkInterfaces":[{"networkIP":"10.20.0.2"}],"metadata":{"items":[{"key":"enable-oslogin","value":"TRUE"}]},"serviceAccounts":[{"email":"` + clientSA + `"}]},` +
						`{"name":"ace-lab-02-api-111","status":"RUNNING","zone":"us-east1-b","networkInterfaces":[{"networkIP":"10.20.4.2"}],"metadata":{"items":[{"key":"enable-oslogin","value":"TRUE"}]},"serviceAccounts":[{"email":"` + apiSA + `"}]}]`,
				}
			case strings.Contains(j, "compute firewall-rules list"):
				cidr := "35.235.240.0/20"
				if brokenIAP {
					cidr = "10.255.255.0/24"
				}
				return verifycommon.CommandResponse{
					ReturnCode: 0,
					Stdout: `[{"name":"ace-lab-02-allow-iap-ssh-111","disabled":false,"sourceRanges":["` + cidr + `"],"allowed":[{"IPProtocol":"tcp","ports":["22"]}]},` +
						`{"name":"ace-lab-02-allow-api-111","disabled":false,"sourceServiceAccounts":["` + clientSA + `"],"targetServiceAccounts":["` + apiSA + `"],"allowed":[{"IPProtocol":"tcp","ports":["8080"]}]}]`,
				}
			case strings.Contains(j, "compute routers list"):
				return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `[{"name":"ace-lab-02-router-111","nats":[{"name":"nat-1"}]}]`}
			case strings.Contains(j, "compute networks subnets list"):
				return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `[{"name":"ace-lab-02-frontend-111","ipCidrRange":"10.20.0.0/22","privateIpGoogleAccess":true,"enableFlowLogs":true}]`}
			case strings.Contains(j, "compute ssh"):
				return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `{"status":"ok","hostname":"ace-lab-02-api-111"}`}
			default:
				return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `[]`}
			}
		},
	}

	for _, c := range lab02.RunLiveChecks(r, "p", "us-central1", "us-central1-a", "us-east1", map[string]string{}) {
		if !c.Passed {
			t.Fatalf("check %s failed: %+v", c.CheckID, c)
		}
	}

	brokenIAP = true
	failed := false
	for _, c := range lab02.RunLiveChecks(r, "p", "us-central1", "us-central1-a", "us-east1", map[string]string{}) {
		if c.CheckID == "iap-ssh-firewall" && !c.Passed {
			failed = true
		}
	}
	if !failed {
		t.Fatalf("expected iap-ssh-firewall to fail on bogus CIDR")
	}

	clean := stubRunner{fn: func(cmd []string) verifycommon.CommandResponse {
		return verifycommon.CommandResponse{ReturnCode: 0, Stdout: `[]`}
	}}
	for _, c := range lab02.RunDestroyChecks(clean, "p", "us-central1", "us-central1-a", "us-east1") {
		if !c.Passed {
			t.Fatalf("destroy check %s failed: %+v", c.CheckID, c)
		}
	}
}
