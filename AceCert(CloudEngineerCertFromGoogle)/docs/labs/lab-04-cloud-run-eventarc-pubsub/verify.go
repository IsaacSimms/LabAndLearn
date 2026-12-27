package lab04

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"ace-labs/internal/verifycommon"
)

const (
	LabID    = "lab-04-cloud-run-eventarc-pubsub"
	LabTitle = "Cloud Run Revisions, 80/20 Traffic Splitting, Pub/Sub Push DLQ & Eventarc GCS Triggers"
)

var Screenshots = []verifycommon.ScreenshotPrompt{
	{
		Filename:      "01-cloud-run-revisions-traffic.png",
		ConsolePath:   "Cloud Run -> ace-lab-04-ingest-* -> Revisions",
		WhatToCapture: "Multiple revisions built from Artifact Registry showing 80/20 canary traffic split or explicit revision rollback.",
	},
	{
		Filename:      "02-event-worker-structured-logs.png",
		ConsolePath:   "Logging -> Logs Explorer (jsonPayload.component=\"ace-lab-04-event-worker\")",
		WhatToCapture: "Structured JSON log entries showing both `pubsub` and `eventarc-gcs` events processed.",
	},
}

func serviceShortName(item map[string]any) string {
	raw := verifycommon.StrField(verifycommon.AsMap(item["metadata"]), "name")
	if raw == "" {
		raw = verifycommon.StrField(item, "name")
	}
	parts := strings.Split(strings.TrimRight(raw, "/"), "/")
	return parts[len(parts)-1]
}

func serviceImage(svc any) string {
	m := verifycommon.AsMap(svc)
	spec := verifycommon.AsMap(verifycommon.AsMap(verifycommon.AsMap(m["spec"])["template"])["spec"])
	containers := verifycommon.AsSlice(spec["containers"])
	if len(containers) == 0 {
		containers = verifycommon.AsSlice(verifycommon.AsMap(m["template"])["containers"])
	}
	if len(containers) > 0 {
		return verifycommon.StrField(containers[0], "image")
	}
	return ""
}

func RunLiveChecks(r verifycommon.Runner, projectID, region, zone, secondaryRegion string, tfOut map[string]string) []verifycommon.CheckResult {
	var results []verifycommon.CheckResult

	_, svcsParsed := verifycommon.RunGcloud(r, []string{"run", "services", "list", "--region=" + region, "--platform=managed"}, projectID, true, 60*time.Second)
	svcs := verifycommon.AsSlice(svcsParsed)
	inPrefix := tfOut["ingest_service_name"]
	if inPrefix == "" {
		inPrefix = "ace-lab-04-ingest-"
	}
	wkPrefix := tfOut["worker_service_name"]
	if wkPrefix == "" {
		wkPrefix = "ace-lab-04-worker-"
	}
	ingestItem := verifycommon.FindByPrefix(svcs, inPrefix)
	workerItem := verifycommon.FindByPrefix(svcs, wkPrefix)
	if ingestItem == nil || workerItem == nil {
		return []verifycommon.CheckResult{{
			CheckID: "cloud-run-services",
			Title:   "Cloud Run ingest-api and event-worker deployed",
			Passed:  false,
			Detail:  "Could not find ace-lab-04-ingest-* and ace-lab-04-worker-*. Run `terraform apply` first.",
		}}
	}

	ingestName := serviceShortName(ingestItem)
	workerName := serviceShortName(workerItem)

	_, ingestDesc := verifycommon.RunGcloud(r, []string{"run", "services", "describe", ingestName, "--region=" + region}, projectID, true, 60*time.Second)
	_, workerDesc := verifycommon.RunGcloud(r, []string{"run", "services", "describe", workerName, "--region=" + region}, projectID, true, 60*time.Second)
	inImg := serviceImage(ingestDesc)
	wkImg := serviceImage(workerDesc)
	arBuilt := strings.Contains(inImg, "docker.pkg.dev") && !strings.Contains(inImg, "cloudrun/container/hello") &&
		strings.Contains(wkImg, "docker.pkg.dev") && !strings.Contains(wkImg, "cloudrun/container/hello")

	results = append(results, verifycommon.CheckResult{
		CheckID: "cloud-build-images",
		Title:   "Both Cloud Run services running Go Artifact Registry images built via Cloud Build",
		Passed:  arBuilt,
		Detail:  fmt.Sprintf("ingest=%s, worker=%s", inImg, wkImg),
		Hint:    "Build both Go services remotely with `gcloud builds submit --tag ...` and deploy them with `gcloud run deploy`.",
	})

	triggerSA := tfOut["trigger_sa_email"]
	_, iamPol := verifycommon.RunGcloud(r, []string{"run", "services", "get-iam-policy", workerName, "--region=" + region}, projectID, true, 60*time.Second)
	matchSub := "ace-lab-04-trig-"
	if triggerSA != "" {
		matchSub = "serviceAccount:" + triggerSA
	}
	hasInvoker := verifycommon.PolicyHasRole(iamPol, "roles/run.invoker", matchSub)
	results = append(results, verifycommon.CheckResult{
		CheckID: "worker-run-invoker",
		Title:   "Trigger SA granted roles/run.invoker on event-worker",
		Passed:  hasInvoker,
		Detail:  fmt.Sprintf("roles/run.invoker bound=%v on %s", hasInvoker, workerName),
		Hint:    "Grant `roles/run.invoker` on `event-worker` strictly to the trigger service account (never `allUsers`).",
	})

	_, trigParsed := verifycommon.RunGcloud(r, []string{"eventarc", "triggers", "list", "--location=" + region}, projectID, true, 60*time.Second)
	trig := verifycommon.FindByPrefix(verifycommon.AsSlice(trigParsed), "ace-lab-04-gcs-trig-")
	results = append(results, verifycommon.CheckResult{
		CheckID: "eventarc-trigger",
		Title:   "Eventarc GCS object.v1.finalized trigger active",
		Passed:  trig != nil,
		Detail:  fmt.Sprintf("found=%v", trig != nil),
	})

	_, revsParsed := verifycommon.RunGcloud(r, []string{"run", "revisions", "list", "--service=" + ingestName, "--region=" + region}, projectID, true, 60*time.Second)
	revs := verifycommon.AsSlice(revsParsed)
	svcMap := verifycommon.AsMap(ingestDesc)
	traffic := verifycommon.AsSlice(verifycommon.AsMap(svcMap["status"])["traffic"])
	if len(traffic) == 0 {
		traffic = verifycommon.AsSlice(verifycommon.AsMap(svcMap["spec"])["traffic"])
	}
	if len(traffic) == 0 {
		traffic = verifycommon.AsSlice(svcMap["traffic"])
	}

	var percents []int
	pinnedNonLatest := false
	hasCanaryTag := false
	for _, t := range traffic {
		p, _ := strconv.Atoi(verifycommon.StrField(t, "percent"))
		if p > 0 {
			percents = append(percents, p)
		}
		latest, _ := t["latestRevision"].(bool)
		if (verifycommon.StrField(t, "revisionName") != "" || verifycommon.StrField(t, "revision") != "") && !latest {
			pinnedNonLatest = true
		}
		if verifycommon.StrField(t, "tag") == "canary" {
			hasCanaryTag = true
		}
	}
	sort.Ints(percents)
	is8020 := len(percents) == 2 && percents[0] == 20 && percents[1] == 80
	trafficManaged := len(revs) >= 2 && (is8020 || pinnedNonLatest || hasCanaryTag)
	results = append(results, verifycommon.CheckResult{
		CheckID: "revisions-and-traffic",
		Title:   "Multiple revisions deployed with 80/20 split or pinned revision rollback",
		Passed:  trafficManaged,
		Detail:  fmt.Sprintf("revisions=%d, percents=%v, pinned=%v, canaryTag=%v", len(revs), percents, pinnedNonLatest, hasCanaryTag),
		Hint:    "Deploy a second revision (`--tag=canary --no-traffic`), split traffic 80/20 with `gcloud run services update-traffic`, and practice revision rollback.",
	})

	_, logsParsed := verifycommon.RunGcloud(
		r,
		[]string{
			"logging", "read",
			`resource.type="cloud_run_revision" AND jsonPayload.component="ace-lab-04-event-worker" AND jsonPayload.event="event_processed"`,
			"--limit=10",
		},
		projectID,
		true,
		60*time.Second,
	)
	sources := map[string]bool{}
	for _, entry := range verifycommon.AsSlice(logsParsed) {
		if src := verifycommon.StrField(verifycommon.AsMap(entry["jsonPayload"]), "source"); src != "" {
			sources[src] = true
		}
	}
	results = append(results, verifycommon.CheckResult{
		CheckID: "structured-event-logs",
		Title:   "Cloud Logging records structured JSON events from BOTH Pub/Sub & Eventarc GCS",
		Passed:  sources["pubsub"] && sources["eventarc-gcs"],
		Detail:  fmt.Sprintf("pubsub=%v, eventarc-gcs=%v", sources["pubsub"], sources["eventarc-gcs"]),
		Hint:    "Invoke `POST /ingest` on ingest-api AND upload a test object to `gs://<UPLOAD_BUCKET>/` after granting `roles/run.invoker`.",
	})

	return results
}

func RunDestroyChecks(r verifycommon.Runner, projectID, region, zone, secondaryRegion string) []verifycommon.CheckResult {
	_, svcsParsed := verifycommon.RunGcloud(r, []string{"run", "services", "list", "--region=" + region, "--platform=managed"}, projectID, true, 60*time.Second)
	var svcs []string
	for _, s := range verifycommon.AsSlice(svcsParsed) {
		if n := serviceShortName(s); strings.HasPrefix(n, "ace-lab-04-") {
			svcs = append(svcs, n)
		}
	}

	_, arParsed := verifycommon.RunGcloud(r, []string{"artifacts", "repositories", "list", "--location=" + region}, projectID, true, 60*time.Second)
	var repos []string
	for _, rp := range verifycommon.AsSlice(arParsed) {
		parts := strings.Split(verifycommon.StrField(rp, "name"), "/")
		if n := parts[len(parts)-1]; strings.HasPrefix(n, "ace-lab-04-") {
			repos = append(repos, n)
		}
	}

	_, bParsed := verifycommon.RunGcloud(r, []string{"storage", "buckets", "list"}, projectID, true, 60*time.Second)
	var buckets []string
	for _, b := range verifycommon.AsSlice(bParsed) {
		u := verifycommon.StrField(b, "storage_url") + verifycommon.StrField(b, "name")
		if strings.Contains(u, "ace-lab-04-") {
			buckets = append(buckets, u)
		}
	}

	return []verifycommon.CheckResult{
		{CheckID: "destroy-run", Title: "Lab 04 Cloud Run services deleted", Passed: len(svcs) == 0, Detail: fmt.Sprintf("remaining=%v", svcs)},
		{CheckID: "destroy-ar", Title: "Lab 04 Artifact Registry repo deleted", Passed: len(repos) == 0, Detail: fmt.Sprintf("remaining=%v", repos)},
		{CheckID: "destroy-gcs", Title: "Lab 04 GCS upload bucket deleted", Passed: len(buckets) == 0, Detail: fmt.Sprintf("remaining=%v", buckets)},
	}
}
