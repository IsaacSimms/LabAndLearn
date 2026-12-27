package probe_test

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"ace-labs/lab-01-iam-sa-impersonation/app/probe"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func resp(code int, body string) *http.Response {
	return &http.Response{
		StatusCode: code,
		Body:       io.NopCloser(strings.NewReader(body)),
		Header:     make(http.Header),
	}
}

func TestRunProbesAllFivePass(t *testing.T) {
	b64 := base64.StdEncoding.EncodeToString([]byte("secret-payload"))
	factory := func(ctx context.Context, targetSA string) (*http.Client, error) {
		return &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				u := req.URL.String()
				switch {
				case strings.Contains(u, "public-reports%2Fq4-summary.txt") && strings.HasPrefix(targetSA, "reader"):
					return resp(200, "Q4 report"), nil
				case strings.Contains(u, "confidential%2Fpayroll.txt") && strings.HasPrefix(targetSA, "reader"):
					return resp(403, "Condition denied"), nil
				case strings.Contains(u, ":access") && strings.HasPrefix(targetSA, "reader"):
					return resp(200, fmt.Sprintf(`{"payload":{"data":%q}}`, b64)), nil
				case req.Method == http.MethodPost && strings.Contains(u, "upload/storage") && strings.HasPrefix(targetSA, "writer"):
					return resp(200, `{"name":"public-reports/probe-upload.txt"}`), nil
				case strings.HasSuffix(u, "/iam") && strings.HasPrefix(targetSA, "writer"):
					return resp(403, "getIamPolicy denied"), nil
				default:
					return resp(500, "unexpected "+u), nil
				}
			}),
		}, nil
	}

	outcomes := probe.RunProbes(context.Background(), "proj-1", "bkt-1", "sec-1", "reader@p.iam", "writer@p.iam", factory)
	if len(outcomes) != 5 {
		t.Fatalf("got %d outcomes, want 5", len(outcomes))
	}
	for _, o := range outcomes {
		if !o.Passed {
			t.Fatalf("probe %s failed unexpectedly: %+v", o.ProbeID, o)
		}
	}
}

func TestRunProbesDistinguishesTokenMintFailureFromResource403(t *testing.T) {
	factory := func(ctx context.Context, targetSA string) (*http.Client, error) {
		return nil, errors.New("TokenMintError: Permission iam.serviceAccounts.getAccessToken denied")
	}
	outcomes := probe.RunProbes(context.Background(), "proj-1", "bkt-1", "sec-1", "reader@p.iam", "writer@p.iam", factory)
	for _, o := range outcomes {
		if o.Passed {
			t.Fatalf("probe %s should not pass when token minting fails", o.ProbeID)
		}
	}
}
