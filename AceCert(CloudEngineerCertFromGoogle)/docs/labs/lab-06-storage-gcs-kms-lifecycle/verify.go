package lab06

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"ace-labs/internal/verifycommon"
)

const (
	LabID    = "lab-06-storage-gcs-kms-lifecycle"
	LabTitle = "Configurable Dual-Region GCS (Turbo Replication), Cloud KMS CMEK, Lifecycle & V4 Signed URLs"
)

var Screenshots = []verifycommon.ScreenshotPrompt{
	{
		Filename:      "01-gcs-dual-region-turbo-cmek.png",
		ConsolePath:   "Cloud Storage -> Buckets -> ace-lab-06-vault-* -> Configuration",
		WhatToCapture: "Location type Dual-region (US-CENTRAL1, US-EAST1), Replication Turbo (15-min RPO), Encryption Customer-managed key (CMEK), and UBLA Uniform.",
	},
	{
		Filename:      "02-gcs-lifecycle-and-versions.png",
		ConsolePath:   "Cloud Storage -> Buckets -> ace-lab-06-vault-* -> Lifecycle (or Objects -> Show deleted/noncurrent)",
		WhatToCapture: "Standard -> Nearline -> Coldline -> Noncurrent Delete lifecycle rules and noncurrent object generations.",
	},
}

func extractBucketMeta(r verifycommon.Runner, projectID, expectedName string) map[string]any {
	_, parsed := verifycommon.RunGcloud(r, []string{"storage", "buckets", "list"}, projectID, true, 60*time.Second)
	for _, item := range verifycommon.AsSlice(parsed) {
		u := strings.TrimRight(verifycommon.StrField(item, "storage_url"), "/")
		if u == "" {
			u = strings.TrimRight(verifycommon.StrField(item, "name"), "/")
		}
		u = strings.TrimPrefix(u, "gs://")
		parts := strings.Split(u, "/")
		name := parts[len(parts)-1]
		if (expectedName != "" && name == expectedName) || strings.HasPrefix(name, "ace-lab-06-vault-") {
			descResp, descParsed := verifycommon.RunGcloud(r, []string{"storage", "buckets", "describe", "gs://" + name}, projectID, true, 60*time.Second)
			if descResp.ReturnCode == 0 {
				if m := verifycommon.AsMap(descParsed); len(m) > 0 {
					return m
				}
			}
			return item
		}
	}
	return nil
}

func RunLiveChecks(r verifycommon.Runner, projectID, region, zone, secondaryRegion string, tfOut map[string]string) []verifycommon.CheckResult {
	var results []verifycommon.CheckResult

	meta := extractBucketMeta(r, projectID, tfOut["bucket_name"])
	if meta == nil {
		return []verifycommon.CheckResult{{
			CheckID: "dual-region-bucket",
			Title:   "Configurable Dual-Region GCS bucket deployed",
			Passed:  false,
			Detail:  "Bucket ace-lab-06-vault-* not found. Run `terraform apply` first.",
		}}
	}

	rawRes := verifycommon.AsMap(meta["resource"])
	if len(rawRes) == 0 {
		rawRes = meta
	}
	bName := strings.TrimRight(strings.TrimPrefix(verifycommon.StrField(meta, "name"), "gs://"), "/")
	if bName == "" {
		bName = strings.TrimRight(strings.TrimPrefix(verifycommon.StrField(rawRes, "name"), "gs://"), "/")
	}

	rpo := verifycommon.StrField(meta, "rpo")
	if rpo == "" {
		rpo = verifycommon.StrField(rawRes, "rpo")
	}
	cpc := verifycommon.AsMap(meta["custom_placement_config"])
	if len(cpc) == 0 {
		cpc = verifycommon.AsMap(rawRes["customPlacementConfig"])
	}
	locsRaw, _ := cpc["data_locations"].([]any)
	if len(locsRaw) == 0 {
		locsRaw, _ = cpc["dataLocations"].([]any)
	}
	var placements []string
	for _, x := range locsRaw {
		placements = append(placements, strings.ToUpper(fmt.Sprint(x)))
	}
	sort.Strings(placements)
	expectedPair := []string{strings.ToUpper(region), strings.ToUpper(secondaryRegion)}
	sort.Strings(expectedPair)

	drOK := rpo == "ASYNC_TURBO" && len(placements) == 2 && placements[0] == expectedPair[0] && placements[1] == expectedPair[1]
	results = append(results, verifycommon.CheckResult{
		CheckID: "dual-region-turbo",
		Title:   "Configurable Dual-Region placement + ASYNC_TURBO (15-min RPO)",
		Passed:  drOK,
		Detail:  fmt.Sprintf("bucket=%s, placement=%v, rpo=%s", bName, placements, rpo),
	})

	kmsKey := verifycommon.StrField(meta, "default_kms_key")
	if kmsKey == "" {
		kmsKey = verifycommon.StrField(verifycommon.AsMap(rawRes["encryption"]), "defaultKmsKeyName")
	}
	ubla, _ := meta["uniform_bucket_level_access"].(bool)
	if !ubla {
		ubla, _ = verifycommon.AsMap(verifycommon.AsMap(rawRes["iamConfiguration"])["uniformBucketLevelAccess"])["enabled"].(bool)
	}
	verOn, _ := meta["versioning_enabled"].(bool)
	if !verOn {
		verOn, _ = verifycommon.AsMap(rawRes["versioning"])["enabled"].(bool)
	}
	sdp := verifycommon.AsMap(meta["soft_delete_policy"])
	if len(sdp) == 0 {
		sdp = verifycommon.AsMap(rawRes["softDeletePolicy"])
	}
	softStr := verifycommon.StrField(sdp, "retentionDurationSeconds")
	if softStr == "" {
		softStr = verifycommon.StrField(sdp, "retention_duration_seconds")
	}
	softSec, _ := strconv.Atoi(softStr)

	lc := verifycommon.AsMap(meta["lifecycle_config"])
	if len(lc) == 0 {
		lc = verifycommon.AsMap(rawRes["lifecycle"])
	}
	rules := verifycommon.AsSlice(lc["rule"])
	if len(rules) == 0 {
		rules = verifycommon.AsSlice(meta["lifecycle_rules"])
	}

	secOK := strings.Contains(kmsKey, "ace-lab-06-key-") && ubla && verOn && softSec >= 604800 && len(rules) >= 3
	results = append(results, verifycommon.CheckResult{
		CheckID: "cmek-ubla-lifecycle",
		Title:   "Default Cloud KMS CMEK, UBLA, Versioning, Soft Delete (7d) & >=3 Lifecycle rules",
		Passed:  secOK,
		Detail:  fmt.Sprintf("cmek=%v, ubla=%v, versioning=%v, softDeleteSec=%d, lifecycleRules=%d", strings.Contains(kmsKey, "ace-lab-06-key-"), ubla, verOn, softSec, len(rules)),
	})

	signerSA := tfOut["signer_sa_email"]
	if signerSA == "" {
		_, saParsed := verifycommon.RunGcloud(r, []string{"iam", "service-accounts", "list"}, projectID, true, 60*time.Second)
		for _, sa := range verifycommon.AsSlice(saParsed) {
			if e := verifycommon.StrField(sa, "email"); strings.HasPrefix(e, "ace-lab-06-signer-") {
				signerSA = e
				break
			}
		}
	}
	hasTC := false
	if signerSA != "" {
		_, saPol := verifycommon.RunGcloud(r, []string{"iam", "service-accounts", "get-iam-policy", signerSA}, projectID, true, 60*time.Second)
		hasTC = verifycommon.PolicyHasRole(saPol, "roles/iam.serviceAccountTokenCreator", "")
	}
	results = append(results, verifycommon.CheckResult{
		CheckID: "signer-impersonation-iam",
		Title:   "Service Account Token Creator granted on signer-sa for keyless V4 Signed URLs",
		Passed:  hasTC,
		Detail:  fmt.Sprintf("signerSA=%s, tokenCreatorBound=%v", signerSA, hasTC),
		Hint:    "Grant your active user `roles/iam.serviceAccountTokenCreator` ON `signer-sa` so `gcs-ops` can sign V4 URLs without a JSON key file.",
	})

	markerResp, markerParsed := verifycommon.RunGcloud(r, []string{"storage", "cat", fmt.Sprintf("gs://%s/reports/drill-complete.json", bName)}, projectID, true, 60*time.Second)
	steps := verifycommon.AsSlice(verifycommon.AsMap(markerParsed)["steps"])
	drillDone := markerResp.ReturnCode == 0 && len(steps) == 5
	results = append(results, verifycommon.CheckResult{
		CheckID: "gcs-ops-drill-executed",
		Title:   "Go gcs-ops client completed CMEK upload, V4 Signed URL GET, version restore & UBLA check",
		Passed:  drillDone,
		Detail:  fmt.Sprintf("drillMarkerFound=%v, completedSteps=%d", markerResp.ReturnCode == 0, len(steps)),
		Hint:    "Run `go run ./app/cmd/gcs-ops --project ${PROJECT_ID} --bucket ${BUCKET_NAME} --signer-sa ${SIGNER_SA}`.",
	})

	return results
}

func RunDestroyChecks(r verifycommon.Runner, projectID, region, zone, secondaryRegion string) []verifycommon.CheckResult {
	_, bParsed := verifycommon.RunGcloud(r, []string{"storage", "buckets", "list"}, projectID, true, 60*time.Second)
	var buckets []string
	for _, b := range verifycommon.AsSlice(bParsed) {
		u := verifycommon.StrField(b, "storage_url") + verifycommon.StrField(b, "name")
		if strings.Contains(u, "ace-lab-06-vault-") {
			buckets = append(buckets, u)
		}
	}

	_, saParsed := verifycommon.RunGcloud(r, []string{"iam", "service-accounts", "list"}, projectID, true, 60*time.Second)
	var sas []string
	for _, s := range verifycommon.AsSlice(saParsed) {
		if e := verifycommon.StrField(s, "email"); strings.HasPrefix(e, "ace-lab-06-") {
			sas = append(sas, e)
		}
	}

	return []verifycommon.CheckResult{
		{CheckID: "destroy-bucket", Title: "Lab 06 Dual-Region GCS bucket deleted", Passed: len(buckets) == 0, Detail: fmt.Sprintf("remaining=%v", buckets)},
		{
			CheckID: "destroy-signer-sa",
			Title:   "Lab 06 signer service account deleted (empty KMS KeyRings remain at $0 cost by GCP design)",
			Passed:  len(sas) == 0,
			Detail:  fmt.Sprintf("remaining=%v", sas),
		},
	}
}
