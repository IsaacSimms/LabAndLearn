package lab05

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"ace-labs/internal/verifycommon"
)

const (
	LabID    = "lab-05-gke-kubectl-workload-identity"
	LabTitle = "GKE Standard, Two-Way Workload Identity Federation Handshake, HPA & kubectl Ops"
)

var Screenshots = []verifycommon.ScreenshotPrompt{
	{
		Filename:      "01-gke-workload-identity-cluster.png",
		ConsolePath:   "Kubernetes Engine -> Clusters -> ace-lab-05-gke-* -> Security",
		WhatToCapture: "Workload Identity enabled (`<PROJECT_ID>.svc.id.goog`) and node pool GKE Metadata Server enabled.",
	},
	{
		Filename:      "02-gke-workloads-and-hpa.png",
		ConsolePath:   "Kubernetes Engine -> Workloads -> gcs-reader (namespace: lab-app)",
		WhatToCapture: "Running gcs-reader Pods (>= 2 replicas), HorizontalPodAutoscaler attached, and 200 OK GCS logs.",
	},
}

func runKubectlJSON(r verifycommon.Runner, args []string) (verifycommon.CommandResponse, any) {
	cmd := append([]string{"kubectl"}, args...)
	resp := r.RunCLI(cmd, 25*time.Second, "")
	if resp.ReturnCode != 0 {
		return resp, nil
	}
	var parsed any
	_ = json.Unmarshal([]byte(strings.TrimSpace(resp.Stdout)), &parsed)
	return resp, parsed
}

func RunLiveChecks(r verifycommon.Runner, projectID, region, zone, secondaryRegion string, tfOut map[string]string) []verifycommon.CheckResult {
	var results []verifycommon.CheckResult

	_, clParsed := verifycommon.RunGcloud(r, []string{"container", "clusters", "list"}, projectID, true, 60*time.Second)
	clPrefix := tfOut["cluster_name"]
	if clPrefix == "" {
		clPrefix = "ace-lab-05-gke-"
	}
	cluster := verifycommon.FindByPrefix(verifycommon.AsSlice(clParsed), clPrefix)
	if cluster == nil {
		return []verifycommon.CheckResult{{
			CheckID: "gke-cluster",
			Title:   "Single-zone GKE Standard cluster with Workload Identity enabled",
			Passed:  false,
			Detail:  "Cluster ace-lab-05-gke-* not found. Run `terraform apply` first.",
		}}
	}

	wp := verifycommon.StrField(verifycommon.AsMap(cluster["workloadIdentityConfig"]), "workloadPool")
	gkeMeta := false
	for _, pool := range verifycommon.AsSlice(cluster["nodePools"]) {
		mode := verifycommon.StrField(verifycommon.AsMap(verifycommon.AsMap(pool["config"])["workloadMetadataConfig"]), "mode")
		if mode == "GKE_METADATA" {
			gkeMeta = true
			break
		}
	}
	results = append(results, verifycommon.CheckResult{
		CheckID: "gke-cluster",
		Title:   "GKE Standard cluster enables workloadPool & node GKE_METADATA",
		Passed:  wp == projectID+".svc.id.goog" && gkeMeta,
		Detail:  fmt.Sprintf("workloadPool=%s, GKE_METADATA=%v", wp, gkeMeta),
	})

	appGSA := tfOut["app_gsa_email"]
	if appGSA == "" {
		_, saParsed := verifycommon.RunGcloud(r, []string{"iam", "service-accounts", "list"}, projectID, true, 60*time.Second)
		for _, sa := range verifycommon.AsSlice(saParsed) {
			if e := verifycommon.StrField(sa, "email"); strings.HasPrefix(e, "ace-lab-05-app-") {
				appGSA = e
				break
			}
		}
	}
	expectedWIF := fmt.Sprintf("serviceAccount:%s.svc.id.goog[lab-app/app-ksa]", projectID)
	iamHalfOK := false
	if appGSA != "" {
		_, gsaPol := verifycommon.RunGcloud(r, []string{"iam", "service-accounts", "get-iam-policy", appGSA}, projectID, true, 60*time.Second)
		iamHalfOK = verifycommon.PolicyHasRole(gsaPol, "roles/iam.workloadIdentityUser", expectedWIF)
	}
	results = append(results, verifycommon.CheckResult{
		CheckID: "wif-iam-binding",
		Title:   "WIF Half #1: roles/iam.workloadIdentityUser bound on app-gsa for [lab-app/app-ksa]",
		Passed:  iamHalfOK,
		Detail:  fmt.Sprintf("member=%s bound=%v", expectedWIF, iamHalfOK),
		Hint:    "Grant `roles/iam.workloadIdentityUser` ON `app-gsa` to `\"serviceAccount:${PROJECT_ID}.svc.id.goog[lab-app/app-ksa]\"`.",
	})

	ksaResp, ksaParsed := runKubectlJSON(r, []string{"get", "serviceaccount", "app-ksa", "-n", "lab-app", "-o", "json"})
	ann := verifycommon.AsMap(verifycommon.AsMap(verifycommon.AsMap(ksaParsed)["metadata"])["annotations"])
	annGSA := verifycommon.StrField(ann, "iam.gke.io/gcp-service-account")
	results = append(results, verifycommon.CheckResult{
		CheckID: "wif-ksa-annotation",
		Title:   "WIF Half #2: KSA app-ksa annotated with iam.gke.io/gcp-service-account",
		Passed:  ksaResp.ReturnCode == 0 && appGSA != "" && annGSA == appGSA,
		Detail:  fmt.Sprintf("iam.gke.io/gcp-service-account=%s", annGSA),
		Hint:    "Annotate ServiceAccount `app-ksa` in namespace `lab-app` with `iam.gke.io/gcp-service-account=${APP_GSA}` and restart the Deployment.",
	})

	secResp, secParsed := runKubectlJSON(r, []string{"get", "secrets", "-n", "lab-app", "-o", "json"})
	var opaque []string
	for _, s := range verifycommon.AsSlice(verifycommon.AsMap(secParsed)["items"]) {
		if verifycommon.StrField(s, "type") == "Opaque" {
			opaque = append(opaque, verifycommon.StrField(verifycommon.AsMap(s["metadata"]), "name"))
		}
	}
	results = append(results, verifycommon.CheckResult{
		CheckID: "zero-k8s-json-keys",
		Title:   "Zero static JSON key Secrets mounted in namespace lab-app",
		Passed:  secResp.ReturnCode == 0 && len(opaque) == 0,
		Detail:  fmt.Sprintf("opaqueSecrets=%v", opaque),
	})

	_, depParsed := runKubectlJSON(r, []string{"get", "deployment", "gcs-reader", "-n", "lab-app", "-o", "json"})
	readyReplicas, _ := strconv.Atoi(verifycommon.StrField(verifycommon.AsMap(verifycommon.AsMap(depParsed)["status"]), "readyReplicas"))
	_, hpaParsed := runKubectlJSON(r, []string{"get", "hpa", "-n", "lab-app", "-o", "json"})
	hpas := verifycommon.AsSlice(verifycommon.AsMap(hpaParsed)["items"])
	svcResp, _ := runKubectlJSON(r, []string{"get", "service", "gcs-reader-svc", "-n", "lab-app", "-o", "json"})

	results = append(results, verifycommon.CheckResult{
		CheckID: "kubectl-scaling-hpa-svc",
		Title:   "Deployment scaled (>= 2 ready replicas) with HPA and ClusterIP Service active",
		Passed:  readyReplicas >= 2 && len(hpas) >= 1 && svcResp.ReturnCode == 0,
		Detail:  fmt.Sprintf("readyReplicas=%d, HPAs=%d, serviceFound=%v", readyReplicas, len(hpas), svcResp.ReturnCode == 0),
		Hint:    "Scale `deployment/gcs-reader` to >= 2 replicas and attach an HPA (`kubectl autoscale deployment gcs-reader -n lab-app ...`).",
	})

	logsResp := r.RunCLI([]string{"kubectl", "logs", "-n", "lab-app", "-l", "app=gcs-reader", "--tail=30"}, 25*time.Second, "")
	wifOK := false
	for _, line := range strings.Split(logsResp.Stdout, "\n") {
		trimmed := strings.TrimSpace(line)
		if !strings.HasPrefix(trimmed, "{") {
			continue
		}
		var entry map[string]any
		if err := json.Unmarshal([]byte(trimmed), &entry); err == nil {
			acc, _ := entry["gcs_access"].(bool)
			if verifycommon.StrField(entry, "event") == "wif_gcs_read_ok" && acc {
				wifOK = true
				break
			}
		}
	}
	results = append(results, verifycommon.CheckResult{
		CheckID: "pod-gcs-read-200",
		Title:   "Pod logs confirm HTTP 200 GCS object read via Workload Identity Federation",
		Passed:  wifOK,
		Detail:  fmt.Sprintf("wif_gcs_read_ok=%v", wifOK),
		Hint:    "After completing both halves of WIF, run `kubectl rollout restart deployment/gcs-reader -n lab-app`.",
	})

	return results
}

func RunDestroyChecks(r verifycommon.Runner, projectID, region, zone, secondaryRegion string) []verifycommon.CheckResult {
	_, clParsed := verifycommon.RunGcloud(r, []string{"container", "clusters", "list"}, projectID, true, 60*time.Second)
	var clusters []string
	for _, c := range verifycommon.AsSlice(clParsed) {
		if n := verifycommon.StrField(c, "name"); strings.HasPrefix(n, "ace-lab-05-") {
			clusters = append(clusters, n)
		}
	}

	_, arParsed := verifycommon.RunGcloud(r, []string{"artifacts", "repositories", "list", "--location=" + region}, projectID, true, 60*time.Second)
	var repos []string
	for _, rp := range verifycommon.AsSlice(arParsed) {
		parts := strings.Split(verifycommon.StrField(rp, "name"), "/")
		if n := parts[len(parts)-1]; strings.HasPrefix(n, "ace-lab-05-") {
			repos = append(repos, n)
		}
	}

	_, bParsed := verifycommon.RunGcloud(r, []string{"storage", "buckets", "list"}, projectID, true, 60*time.Second)
	var buckets []string
	for _, b := range verifycommon.AsSlice(bParsed) {
		u := verifycommon.StrField(b, "storage_url") + verifycommon.StrField(b, "name")
		if strings.Contains(u, "ace-lab-05-") {
			buckets = append(buckets, u)
		}
	}

	return []verifycommon.CheckResult{
		{CheckID: "destroy-gke", Title: "Lab 05 GKE Standard cluster deleted", Passed: len(clusters) == 0, Detail: fmt.Sprintf("remaining=%v", clusters)},
		{CheckID: "destroy-ar", Title: "Lab 05 Artifact Registry deleted", Passed: len(repos) == 0, Detail: fmt.Sprintf("remaining=%v", repos)},
		{CheckID: "destroy-gcs", Title: "Lab 05 GCS bucket deleted", Passed: len(buckets) == 0, Detail: fmt.Sprintf("remaining=%v", buckets)},
	}
}
