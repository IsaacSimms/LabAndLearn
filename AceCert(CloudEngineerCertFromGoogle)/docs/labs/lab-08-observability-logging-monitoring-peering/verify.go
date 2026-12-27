package lab08

import (
	"fmt"
	"strings"
	"time"

	"ace-labs/internal/verifycommon"
)

const (
	LabID    = "lab-08-observability-logging-monitoring-peering"
	LabTitle = "VPC Network Peering, Ops Agent, Cloud Trace, Log Router Sinks, Log Metrics & Alerting"
)

var Screenshots = []verifycommon.ScreenshotPrompt{
	{
		Filename:      "01-cloud-trace-waterfall.png",
		ConsolePath:   "Trace -> Trace Explorer",
		WhatToCapture: "Request trace waterfall showing `inventory_db_lookup` and `payment_gateway_authorize` child spans with correlated logs.",
	},
	{
		Filename:      "02-monitoring-alert-and-vpc-peering.png",
		ConsolePath:   "Monitoring -> Alerting -> ACE Lab 08 Checkout Error Spike (or VPC network -> VPC network peering)",
		WhatToCapture: "Alerting policy firing on log-based metric `ace_lab_08_checkout_errors_*` (or ACTIVE two-way VPC peering).",
	},
}

func RunLiveChecks(r verifycommon.Runner, projectID, region, zone, secondaryRegion string, tfOut map[string]string) []verifycommon.CheckResult {
	var results []verifycommon.CheckResult

	_, netParsed := verifycommon.RunGcloud(r, []string{"compute", "networks", "list"}, projectID, true, 60*time.Second)
	nets := verifycommon.AsSlice(netParsed)
	aPrefix := tfOut["vpc_alpha_name"]
	if aPrefix == "" {
		aPrefix = "ace-lab-08-alpha-"
	}
	bPrefix := tfOut["vpc_beta_name"]
	if bPrefix == "" {
		bPrefix = "ace-lab-08-beta-"
	}
	vpcAlpha := verifycommon.FindByPrefix(nets, aPrefix)
	vpcBeta := verifycommon.FindByPrefix(nets, bPrefix)
	if vpcAlpha == nil || vpcBeta == nil {
		return []verifycommon.CheckResult{{
			CheckID: "vpc-peering-active",
			Title:   "Two-way VPC Network Peering ACTIVE between vpc-alpha and vpc-beta",
			Passed:  false,
			Detail:  "vpc-alpha or vpc-beta not found. Run `terraform apply` first.",
		}}
	}

	alphaActive := false
	for _, p := range verifycommon.AsSlice(vpcAlpha["peerings"]) {
		if verifycommon.StrField(p, "state") == "ACTIVE" {
			alphaActive = true
		}
	}
	betaActive := false
	for _, p := range verifycommon.AsSlice(vpcBeta["peerings"]) {
		if verifycommon.StrField(p, "state") == "ACTIVE" {
			betaActive = true
		}
	}
	results = append(results, verifycommon.CheckResult{
		CheckID: "vpc-peering-active",
		Title:   "Two-way VPC Network Peering ACTIVE between vpc-alpha and vpc-beta",
		Passed:  alphaActive && betaActive,
		Detail:  fmt.Sprintf("alphaActive=%v, betaActive=%v", alphaActive, betaActive),
		Hint:    "Create the missing reciprocal peering leg on `vpc-beta` pointing back to `vpc-alpha`.",
	})

	_, vmParsed := verifycommon.RunGcloud(r, []string{"compute", "instances", "list"}, projectID, true, 60*time.Second)
	vms := verifycommon.AsSlice(vmParsed)
	opsPrefix := tfOut["ops_vm_name"]
	if opsPrefix == "" {
		opsPrefix = "ace-lab-08-ops-vm-"
	}
	peerPrefix := tfOut["peer_vm_name"]
	if peerPrefix == "" {
		peerPrefix = "ace-lab-08-peer-vm-"
	}
	opsVM := verifycommon.FindByPrefix(vms, opsPrefix)
	peerVM := verifycommon.FindByPrefix(vms, peerPrefix)

	peerIP := tfOut["peer_vm_internal_ip"]
	if peerIP == "" && peerVM != nil {
		nics := verifycommon.AsSlice(peerVM["networkInterfaces"])
		if len(nics) > 0 {
			peerIP = verifycommon.StrField(nics[0], "networkIP")
		}
	}
	if opsVM == nil || peerIP == "" {
		results = append(results, verifycommon.CheckResult{CheckID: "cross-vpc-ops-probe", Title: "Ops Agent + cross-VPC HTTP", Passed: false, Detail: "ops-vm or peer-vm missing."})
	} else {
		zParts := strings.Split(verifycommon.StrField(opsVM, "zone"), "/")
		opsZone := zParts[len(zParts)-1]
		if opsZone == "" {
			opsZone = zone
		}
		sshResp, _ := verifycommon.RunGcloud(
			r,
			[]string{
				"compute", "ssh", verifycommon.StrField(opsVM, "name"),
				"--zone=" + opsZone,
				"--tunnel-through-iap",
				"--ssh-flag=-o ConnectTimeout=12",
				"--ssh-flag=-o StrictHostKeyChecking=no",
				fmt.Sprintf("--command=systemctl is-active google-cloud-ops-agent && curl -fsS --max-time 8 http://%s:8080/ping", peerIP),
			},
			projectID,
			false,
			45*time.Second,
		)
		var lines []string
		for _, ln := range strings.Split(sshResp.Stdout, "\n") {
			if t := strings.TrimSpace(ln); t != "" {
				lines = append(lines, t)
			}
		}
		agentOK := len(lines) > 0 && lines[0] == "active"
		reachOK := strings.Contains(sshResp.Stdout, `"peering":"reachable"`) || strings.Contains(sshResp.Stdout, `"peering": "reachable"`)
		results = append(results, verifycommon.CheckResult{
			CheckID: "cross-vpc-ops-probe",
			Title:   "Ops Agent active on ops-vm + private HTTP across peered VPCs succeeded",
			Passed:  sshResp.ReturnCode == 0 && agentOK && reachOK,
			Detail:  fmt.Sprintf("opsAgentActive=%v, peerReachable=%v", agentOK, reachOK),
			Hint:    "Complete the reciprocal VPC peering leg and give ops-vm ~60-90s after boot to finish installing `google-cloud-ops-agent`.",
		})
	}

	_, sinkParsed := verifycommon.RunGcloud(r, []string{"logging", "sinks", "list"}, projectID, true, 60*time.Second)
	sPrefix := tfOut["log_sink_name"]
	if sPrefix == "" {
		sPrefix = "ace-lab-08-error-sink-"
	}
	sink := verifycommon.FindByPrefix(verifycommon.AsSlice(sinkParsed), sPrefix)

	_, metParsed := verifycommon.RunGcloud(r, []string{"logging", "metrics", "list"}, projectID, true, 60*time.Second)
	mPrefix := tfOut["log_metric_name"]
	if mPrefix == "" {
		mPrefix = "ace_lab_08_checkout_errors_"
	}
	metric := verifycommon.FindByPrefix(verifycommon.AsSlice(metParsed), mPrefix)

	_, polParsed := verifycommon.RunGcloud(r, []string{"alpha", "monitoring", "policies", "list"}, projectID, true, 60*time.Second)
	hasPolicy := false
	for _, p := range verifycommon.AsSlice(polParsed) {
		if strings.Contains(verifycommon.StrField(p, "displayName"), "ACE Lab 08 Checkout Error Spike") {
			hasPolicy = true
			break
		}
	}
	results = append(results, verifycommon.CheckResult{
		CheckID: "observability-plumbing",
		Title:   "Log Router Sink -> BigQuery, Log-Based Counter Metric & Alerting Policy configured",
		Passed:  sink != nil && metric != nil && hasPolicy,
		Detail:  fmt.Sprintf("sink=%v, logMetric=%v, alertPolicy=%v", sink != nil, metric != nil, hasPolicy),
	})

	_, logsParsed := verifycommon.RunGcloud(
		r,
		[]string{
			"logging", "read",
			`resource.type="cloud_run_revision" AND jsonPayload.component="ace-lab-08-traced-api"`,
			"--limit=15",
		},
		projectID,
		true,
		60*time.Second,
	)
	tracedOK := false
	errCount := 0
	for _, e := range verifycommon.AsSlice(logsParsed) {
		ev := verifycommon.StrField(verifycommon.AsMap(e["jsonPayload"]), "event")
		if ev == "checkout_succeeded" && verifycommon.StrField(e, "trace") != "" {
			tracedOK = true
		}
		if ev == "injected_checkout_failure" {
			errCount++
		}
	}
	results = append(results, verifycommon.CheckResult{
		CheckID: "traced-and-error-logs",
		Title:   "Cloud Run traced-api emitted trace-correlated INFO logs + >= 3 injected ERROR logs",
		Passed:  tracedOK && errCount >= 3,
		Detail:  fmt.Sprintf("traceCorrelatedOK=%v, injectedErrors=%d", tracedOK, errCount),
		Hint:    "Build & deploy `app/traced_api` via Cloud Build, then run `go run ./app/cmd/load-gen --url ${TRACED_URL}`.",
	})

	return results
}

func RunDestroyChecks(r verifycommon.Runner, projectID, region, zone, secondaryRegion string) []verifycommon.CheckResult {
	_, vmParsed := verifycommon.RunGcloud(r, []string{"compute", "instances", "list"}, projectID, true, 60*time.Second)
	var vms []string
	for _, v := range verifycommon.AsSlice(vmParsed) {
		if n := verifycommon.StrField(v, "name"); strings.HasPrefix(n, "ace-lab-08-") {
			vms = append(vms, n)
		}
	}

	_, netParsed := verifycommon.RunGcloud(r, []string{"compute", "networks", "list"}, projectID, true, 60*time.Second)
	var nets []string
	for _, n := range verifycommon.AsSlice(netParsed) {
		if nm := verifycommon.StrField(n, "name"); strings.HasPrefix(nm, "ace-lab-08-") {
			nets = append(nets, nm)
		}
	}

	_, svcParsed := verifycommon.RunGcloud(r, []string{"run", "services", "list", "--region=" + region, "--platform=managed"}, projectID, true, 60*time.Second)
	var svcs []string
	for _, s := range verifycommon.AsSlice(svcParsed) {
		raw := verifycommon.StrField(verifycommon.AsMap(s["metadata"]), "name")
		if raw == "" {
			raw = verifycommon.StrField(s, "name")
		}
		parts := strings.Split(raw, "/")
		if nm := parts[len(parts)-1]; strings.HasPrefix(nm, "ace-lab-08-") {
			svcs = append(svcs, nm)
		}
	}

	return []verifycommon.CheckResult{
		{CheckID: "destroy-vms", Title: "Lab 08 Compute Engine VMs deleted", Passed: len(vms) == 0, Detail: fmt.Sprintf("remaining=%v", vms)},
		{CheckID: "destroy-vpcs", Title: "Lab 08 peered VPCs deleted", Passed: len(nets) == 0, Detail: fmt.Sprintf("remaining=%v", nets)},
		{CheckID: "destroy-run", Title: "Lab 08 Cloud Run traced-api deleted", Passed: len(svcs) == 0, Detail: fmt.Sprintf("remaining=%v", svcs)},
	}
}
