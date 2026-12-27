package lab01

import (
	"context"
	"fmt"
	"strings"
	"time"

	"ace-labs/internal/verifycommon"
	"ace-labs/lab-01-iam-sa-impersonation/app/probe"
)

const (
	LabID    = "lab-01-iam-sa-impersonation"
	LabTitle = "IAM Custom Roles, Conditions & Keyless Service Account Impersonation"
)

var Screenshots = []verifycommon.ScreenshotPrompt{
	{
		Filename:      "01-sa-permissions-tab.png",
		ConsolePath:   "IAM & Admin -> Service Accounts -> ace-lab-01-reader-* -> Permissions",
		WhatToCapture: "Your user granted Service Account Token Creator directly ON the service account (zero Keys tab entries).",
	},
	{
		Filename:      "02-bucket-conditional-iam.png",
		ConsolePath:   "Cloud Storage -> Buckets -> ace-lab-01-iam-* -> Permissions",
		WhatToCapture: "reader-sa conditional Storage Object Viewer binding + writer-sa downgraded to least-privilege object creator.",
	},
}

type ProbeFunc func(ctx context.Context, projectID, bucketName, secretID, readerSA, writerSA string) []probe.Outcome

func DefaultProbeRunner(ctx context.Context, projectID, bucketName, secretID, readerSA, writerSA string) []probe.Outcome {
	return probe.RunProbes(ctx, projectID, bucketName, secretID, readerSA, writerSA, nil)
}

func discoverResources(r verifycommon.Runner, projectID string, tfOut map[string]string) map[string]string {
	info := map[string]string{
		"custom_role_id":  tfOut["custom_role_id"],
		"reader_sa_email": tfOut["reader_sa_email"],
		"writer_sa_email": tfOut["writer_sa_email"],
		"bucket_name":     tfOut["bucket_name"],
		"secret_id":       tfOut["secret_id"],
	}

	if info["reader_sa_email"] == "" || info["writer_sa_email"] == "" {
		resp, parsed := verifycommon.RunGcloud(r, []string{"iam", "service-accounts", "list"}, projectID, true, 60*time.Second)
		if resp.ReturnCode == 0 {
			for _, sa := range verifycommon.AsSlice(parsed) {
				email := verifycommon.StrField(sa, "email")
				if strings.HasPrefix(email, "ace-lab-01-reader-") {
					info["reader_sa_email"] = email
				} else if strings.HasPrefix(email, "ace-lab-01-writer-") {
					info["writer_sa_email"] = email
				}
			}
		}
	}

	if info["bucket_name"] == "" {
		resp, parsed := verifycommon.RunGcloud(r, []string{"storage", "buckets", "list"}, projectID, true, 60*time.Second)
		if resp.ReturnCode == 0 {
			for _, b := range verifycommon.AsSlice(parsed) {
				u := strings.TrimRight(verifycommon.StrField(b, "storage_url"), "/")
				if u == "" {
					u = strings.TrimRight(verifycommon.StrField(b, "name"), "/")
				}
				u = strings.TrimPrefix(u, "gs://")
				parts := strings.Split(u, "/")
				name := parts[len(parts)-1]
				if strings.HasPrefix(name, "ace-lab-01-iam-") {
					info["bucket_name"] = name
					break
				}
			}
		}
	}

	if info["secret_id"] == "" {
		resp, parsed := verifycommon.RunGcloud(r, []string{"secrets", "list"}, projectID, true, 60*time.Second)
		if resp.ReturnCode == 0 {
			for _, s := range verifycommon.AsSlice(parsed) {
				parts := strings.Split(verifycommon.StrField(s, "name"), "/")
				name := parts[len(parts)-1]
				if strings.HasPrefix(name, "ace-lab-01-secret-") {
					info["secret_id"] = name
					break
				}
			}
		}
	}

	if info["custom_role_id"] == "" {
		resp, parsed := verifycommon.RunGcloud(r, []string{"iam", "roles", "list"}, projectID, true, 60*time.Second)
		if resp.ReturnCode == 0 {
			for _, rl := range verifycommon.AsSlice(parsed) {
				if deleted, _ := rl["deleted"].(bool); deleted {
					continue
				}
				parts := strings.Split(verifycommon.StrField(rl, "name"), "/")
				rid := parts[len(parts)-1]
				if strings.HasPrefix(rid, "aceLab01StorageAuditor_") {
					info["custom_role_id"] = rid
					break
				}
			}
		}
	}

	return info
}

func BuildLiveChecks(probeFn ProbeFunc) func(r verifycommon.Runner, projectID, region, zone, secondary string, tfOut map[string]string) []verifycommon.CheckResult {
	if probeFn == nil {
		probeFn = DefaultProbeRunner
	}
	return func(r verifycommon.Runner, projectID, region, zone, secondary string, tfOut map[string]string) []verifycommon.CheckResult {
		res := discoverResources(r, projectID, tfOut)
		var results []verifycommon.CheckResult

		roleID := res["custom_role_id"]
		if roleID == "" {
			results = append(results, verifycommon.CheckResult{
				CheckID: "custom-role",
				Title:   "Project custom IAM role provisioned",
				Passed:  false,
				Detail:  "Custom role aceLab01StorageAuditor_* not found. Run `terraform apply` first.",
			})
		} else {
			rDesc, parsed := verifycommon.RunGcloud(r, []string{"iam", "roles", "describe", roleID}, projectID, true, 60*time.Second)
			permsRaw, _ := verifycommon.AsMap(parsed)["includedPermissions"].([]any)
			var perms []string
			hasList := false
			for _, p := range permsRaw {
				ps := fmt.Sprint(p)
				perms = append(perms, ps)
				if ps == "storage.objects.list" {
					hasList = true
				}
			}
			ok := rDesc.ReturnCode == 0 && hasList
			detail := strings.TrimSpace(rDesc.Stderr)
			if ok {
				detail = fmt.Sprintf("Role %s includes permissions: %s", roleID, strings.Join(perms, ", "))
			}
			results = append(results, verifycommon.CheckResult{
				CheckID: "custom-role",
				Title:   "Project custom IAM role provisioned",
				Passed:  ok,
				Detail:  detail,
			})
		}

		acctResp := r.RunCLI([]string{"gcloud", "config", "get-value", "account"}, 15*time.Second, "")
		activeUser := strings.TrimSpace(acctResp.Stdout)
		memberSub := "user:"
		if activeUser != "" {
			memberSub = activeUser
		}

		for _, pair := range []struct{ label, email string }{
			{"reader-sa", res["reader_sa_email"]},
			{"writer-sa", res["writer_sa_email"]},
		} {
			if pair.email == "" {
				results = append(results, verifycommon.CheckResult{
					CheckID: "impersonate-" + pair.label,
					Title:   "Keyless Token Creator granted on " + pair.label,
					Passed:  false,
					Detail:  fmt.Sprintf("Service account %s not found.", pair.label),
				})
				continue
			}
			_, pol := verifycommon.RunGcloud(r, []string{"iam", "service-accounts", "get-iam-policy", pair.email}, projectID, true, 60*time.Second)
			hasTC := verifycommon.PolicyHasRole(pol, "roles/iam.serviceAccountTokenCreator", memberSub)

			keysResp, keysParsed := verifycommon.RunGcloud(
				r,
				[]string{"iam", "service-accounts", "keys", "list", "--iam-account=" + pair.email, "--managed-by=user"},
				projectID,
				true,
				60*time.Second,
			)
			zeroKeys := keysResp.ReturnCode == 0 && len(verifycommon.AsSlice(keysParsed)) == 0

			passed := hasTC && zeroKeys
			detail := fmt.Sprintf("Keyless Token Creator verified on %s (0 user-managed keys).", pair.email)
			if !hasTC {
				detail = fmt.Sprintf("Missing roles/iam.serviceAccountTokenCreator for '%s' ON %s.", memberSub, pair.email)
			} else if !zeroKeys {
				detail = fmt.Sprintf("Found static user-managed JSON key(s) on %s — delete them and use keyless impersonation!", pair.email)
			}
			results = append(results, verifycommon.CheckResult{
				CheckID: "impersonate-" + pair.label,
				Title:   "Keyless Token Creator granted on " + pair.label,
				Passed:  passed,
				Detail:  detail,
				Hint:    "Service accounts are also resources: grant the token-minting role ON the service account itself, never download JSON keys.",
			})
		}

		secretID := res["secret_id"]
		readerSA := res["reader_sa_email"]
		if secretID == "" || readerSA == "" {
			results = append(results, verifycommon.CheckResult{
				CheckID: "secret-iam",
				Title:   "Resource-scoped Secret Accessor granted to reader-sa",
				Passed:  false,
				Detail:  "Secret or reader-sa missing.",
			})
		} else {
			_, secPol := verifycommon.RunGcloud(r, []string{"secrets", "get-iam-policy", secretID}, projectID, true, 60*time.Second)
			hasSec := verifycommon.PolicyHasRole(secPol, "roles/secretmanager.secretAccessor", "serviceAccount:"+readerSA)
			detail := fmt.Sprintf("reader-sa lacks roles/secretmanager.secretAccessor on secret %s", secretID)
			if hasSec {
				detail = fmt.Sprintf("reader-sa holds roles/secretmanager.secretAccessor on %s", secretID)
			}
			results = append(results, verifycommon.CheckResult{
				CheckID: "secret-iam",
				Title:   "Resource-scoped Secret Accessor granted to reader-sa",
				Passed:  hasSec,
				Detail:  detail,
				Hint:    "Grant least-privilege secret payload read access directly on the Secret Manager secret resource.",
			})
		}

		bucketName := res["bucket_name"]
		writerSA := res["writer_sa_email"]
		if bucketName == "" || writerSA == "" {
			results = append(results, verifycommon.CheckResult{
				CheckID: "bucket-least-priv",
				Title:   "writer-sa downgraded from Storage Admin to Object Creator",
				Passed:  false,
				Detail:  "Bucket or writer-sa missing.",
			})
		} else {
			_, bPol := verifycommon.RunGcloud(r, []string{"storage", "buckets", "get-iam-policy", "gs://" + bucketName}, projectID, true, 60*time.Second)
			stillAdmin := verifycommon.PolicyHasRole(bPol, "roles/storage.admin", "serviceAccount:"+writerSA)
			hasCreator := verifycommon.PolicyHasRole(bPol, "roles/storage.objectCreator", "serviceAccount:"+writerSA)
			ok := !stillAdmin && hasCreator
			detail := fmt.Sprintf("writer-sa restricted to roles/storage.objectCreator on gs://%s (roles/storage.admin removed).", bucketName)
			if stillAdmin {
				detail = fmt.Sprintf("writer-sa still holds overly broad roles/storage.admin on gs://%s.", bucketName)
			} else if !hasCreator {
				detail = fmt.Sprintf("writer-sa lacks roles/storage.objectCreator on gs://%s.", bucketName)
			}
			results = append(results, verifycommon.CheckResult{
				CheckID: "bucket-least-priv",
				Title:   "writer-sa downgraded from Storage Admin to Object Creator",
				Passed:  ok,
				Detail:  detail,
				Hint:    "Remove the over-privileged bucket admin binding from writer-sa and bind the predefined role that only creates new objects.",
			})
		}

		if bucketName != "" && secretID != "" && readerSA != "" && writerSA != "" {
			probes := probeFn(context.Background(), projectID, bucketName, secretID, readerSA, writerSA)
			var failed []string
			for _, p := range probes {
				if !p.Passed {
					failed = append(failed, fmt.Sprintf("%s (HTTP %d)", p.ProbeID, p.ActualStatus))
				}
			}
			detail := "All 5 live impersonation & boundary probes passed."
			if len(failed) > 0 {
				detail = "Failed probes: " + strings.Join(failed, "; ")
			}
			results = append(results, verifycommon.CheckResult{
				CheckID: "live-iam-probe",
				Title:   "End-to-end ADC impersonation probe (5 scenarios)",
				Passed:  len(failed) == 0,
				Detail:  detail,
				Hint:    "Run `go run ./app/cmd/iam-probe ...` directly to inspect per-probe HTTP status codes.",
			})
		}

		return results
	}
}

func RunDestroyChecks(r verifycommon.Runner, projectID, region, zone, secondary string) []verifycommon.CheckResult {
	res := discoverResources(r, projectID, map[string]string{})
	noSAs := res["reader_sa_email"] == "" && res["writer_sa_email"] == ""
	saDetail := "Zero ace-lab-01-* service accounts remain."
	if !noSAs {
		saDetail = strings.TrimSpace("Remaining SA(s): " + res["reader_sa_email"] + " " + res["writer_sa_email"])
	}

	noBucket := res["bucket_name"] == ""
	bDetail := "Zero ace-lab-01-iam-* buckets remain."
	if !noBucket {
		bDetail = "Bucket still exists: " + res["bucket_name"]
	}

	noSecret := res["secret_id"] == ""
	sDetail := "Zero ace-lab-01-secret-* secrets remain."
	if !noSecret {
		sDetail = "Secret still exists: " + res["secret_id"]
	}

	return []verifycommon.CheckResult{
		{CheckID: "destroy-sas", Title: "Lab 01 service accounts deleted", Passed: noSAs, Detail: saDetail},
		{CheckID: "destroy-bucket", Title: "Lab 01 GCS bucket deleted", Passed: noBucket, Detail: bDetail},
		{CheckID: "destroy-secret", Title: "Lab 01 Secret Manager secret deleted", Passed: noSecret, Detail: sDetail},
	}
}
