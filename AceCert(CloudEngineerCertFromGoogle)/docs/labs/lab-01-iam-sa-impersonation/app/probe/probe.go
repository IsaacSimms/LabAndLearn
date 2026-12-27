package probe

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"golang.org/x/oauth2"
	"google.golang.org/api/impersonate"
)

const CloudPlatformScope = "https://www.googleapis.com/auth/cloud-platform"

type Outcome struct {
	ProbeID      string `json:"probe_id"`
	Description  string `json:"description"`
	Expected     string `json:"expected"`
	ActualStatus int    `json:"actual_status"`
	Passed       bool   `json:"passed"`
	Detail       string `json:"detail"`
}

type ClientFactory func(ctx context.Context, targetSA string) (*http.Client, error)

func DefaultImpersonatedClientFactory(ctx context.Context, targetSA string) (*http.Client, error) {
	ts, err := impersonate.CredentialsTokenSource(ctx, impersonate.CredentialsConfig{
		TargetPrincipal: targetSA,
		Scopes:          []string{CloudPlatformScope},
		Lifetime:        time.Hour,
	})
	if err != nil {
		return nil, fmt.Errorf("TokenMintError: %w", err)
	}
	// Force immediate token exchange so impersonation denials are separated from resource 403s.
	if _, err := ts.Token(); err != nil {
		return nil, fmt.Errorf("TokenMintError: %w", err)
	}
	client := oauth2.NewClient(ctx, ts)
	client.Timeout = 20 * time.Second
	return client, nil
}

func doImpersonatedRequest(ctx context.Context, factory ClientFactory, targetSA, method, reqURL string, body []byte, contentType string) (int, string, bool) {
	client, err := factory(ctx, targetSA)
	if err != nil {
		return 403, err.Error(), true
	}
	var reader io.Reader
	if len(body) > 0 {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, reqURL, reader)
	if err != nil {
		return 0, err.Error(), false
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, err.Error(), false
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(raw), false
}

func truncate(s string, max int) string {
	s = strings.TrimSpace(s)
	if len(s) <= max {
		return s
	}
	return s[:max]
}

func RunProbes(ctx context.Context, projectID, bucketName, secretID, readerSA, writerSA string, factory ClientFactory) []Outcome {
	if factory == nil {
		factory = DefaultImpersonatedClientFactory
	}
	var outcomes []Outcome

	pubObj := url.PathEscape("public-reports/q4-summary.txt")
	pubURL := fmt.Sprintf("https://storage.googleapis.com/storage/v1/b/%s/o/%s?alt=media", bucketName, pubObj)
	code1, body1, _ := doImpersonatedRequest(ctx, factory, readerSA, http.MethodGet, pubURL, nil, "")
	detail1 := truncate(body1, 160)
	if code1 == http.StatusOK {
		detail1 = "Read succeeded via short-lived impersonated token"
	}
	outcomes = append(outcomes, Outcome{
		ProbeID:      "reader-allowed-prefix",
		Description:  fmt.Sprintf("reader-sa reads gs://%s/public-reports/q4-summary.txt", bucketName),
		Expected:     "HTTP 200 (allowed by IAM Condition)",
		ActualStatus: code1,
		Passed:       code1 == http.StatusOK,
		Detail:       detail1,
	})

	confObj := url.PathEscape("confidential/payroll.txt")
	confURL := fmt.Sprintf("https://storage.googleapis.com/storage/v1/b/%s/o/%s?alt=media", bucketName, confObj)
	code2, body2, mintFailed2 := doImpersonatedRequest(ctx, factory, readerSA, http.MethodGet, confURL, nil, "")
	condBlocked := code2 == http.StatusForbidden && !mintFailed2
	detail2 := fmt.Sprintf("Status %d: %s", code2, truncate(body2, 140))
	if condBlocked {
		detail2 = "Properly denied 403 by prefix IAM Condition"
	}
	outcomes = append(outcomes, Outcome{
		ProbeID:      "reader-denied-confidential",
		Description:  fmt.Sprintf("reader-sa blocked from gs://%s/confidential/payroll.txt", bucketName),
		Expected:     "HTTP 403 (denied by IAM Condition after valid impersonation)",
		ActualStatus: code2,
		Passed:       condBlocked,
		Detail:       detail2,
	})

	secURL := fmt.Sprintf("https://secretmanager.googleapis.com/v1/projects/%s/secrets/%s/versions/latest:access", projectID, secretID)
	code3, body3, _ := doImpersonatedRequest(ctx, factory, readerSA, http.MethodGet, secURL, nil, "")
	secOK := false
	detail3 := truncate(body3, 160)
	if code3 == http.StatusOK {
		var parsed struct {
			Payload struct {
				Data string `json:"data"`
			} `json:"payload"`
		}
		if err := json.Unmarshal([]byte(body3), &parsed); err == nil {
			if decoded, err := base64.StdEncoding.DecodeString(parsed.Payload.Data); err == nil && len(decoded) > 0 {
				secOK = true
				detail3 = fmt.Sprintf("Secret version accessed (%d bytes)", len(decoded))
			}
		}
	}
	outcomes = append(outcomes, Outcome{
		ProbeID:      "reader-secret-access",
		Description:  fmt.Sprintf("reader-sa accesses Secret Manager secret '%s'", secretID),
		Expected:     "HTTP 200 (roles/secretmanager.secretAccessor)",
		ActualStatus: code3,
		Passed:       secOK,
		Detail:       detail3,
	})

	uploadURL := fmt.Sprintf("https://storage.googleapis.com/upload/storage/v1/b/%s/o?uploadType=media&name=public-reports%%2Fprobe-upload.txt", bucketName)
	code4, body4, _ := doImpersonatedRequest(
		ctx,
		factory,
		writerSA,
		http.MethodPost,
		uploadURL,
		[]byte("Uploaded via short-lived impersonated writer-sa token (Go).\n"),
		"text/plain",
	)
	detail4 := truncate(body4, 160)
	if code4 == http.StatusOK {
		detail4 = "Object upload succeeded"
	}
	outcomes = append(outcomes, Outcome{
		ProbeID:      "writer-object-create",
		Description:  fmt.Sprintf("writer-sa uploads new object to gs://%s/public-reports/probe-upload.txt", bucketName),
		Expected:     "HTTP 200 (roles/storage.objectCreator)",
		ActualStatus: code4,
		Passed:       code4 == http.StatusOK,
		Detail:       detail4,
	})

	iamURL := fmt.Sprintf("https://storage.googleapis.com/storage/v1/b/%s/iam", bucketName)
	code5, body5, mintFailed5 := doImpersonatedRequest(ctx, factory, writerSA, http.MethodGet, iamURL, nil, "")
	leastPriv := code5 == http.StatusForbidden && !mintFailed5
	detail5 := truncate(body5, 140)
	if leastPriv {
		detail5 = "Properly denied 403 on storage.buckets.getIamPolicy"
	} else if code5 == http.StatusOK {
		detail5 = "OVER-PRIVILEGED: writer-sa still has bucket admin permissions (HTTP 200)!"
	}
	outcomes = append(outcomes, Outcome{
		ProbeID:      "writer-least-privilege",
		Description:  fmt.Sprintf("writer-sa CANNOT read bucket IAM policy on gs://%s", bucketName),
		Expected:     "HTTP 403 (overly broad roles/storage.admin removed)",
		ActualStatus: code5,
		Passed:       leastPriv,
		Detail:       detail5,
	})

	return outcomes
}
