package lab02

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"ace-labs/internal/verifycommon"
)

const (
	LabID    = "lab-02-vpc-firewalls-nat-iap"
	LabTitle = "Custom VPC, SA Firewalls, Cloud NAT, OS Login + IAP & Live Subnet Expansion"
)

var Screenshots = []verifycommon.ScreenshotPrompt{
	{
		Filename:      "01-vpc-subnets-expanded.png",
		ConsolePath:   "VPC network -> VPC networks -> ace-lab-02-vpc-* -> Subnets",
		WhatToCapture: "frontend subnet expanded in-place to 10.20.0.0/22 with Private Google Access ON and Flow logs ON.",
	},
	{
		Filename:      "02-vpc-flow-logs-explorer.png",
		ConsolePath:   "Logging -> Logs Explorer (filter: resource.type=\"gce_subnetwork\")",
		WhatToCapture: "Sampled VPC Flow Log JSON entries showing private 10.20.x.x VM traffic.",
	},
}

func vmHasExternalIP(vm map[string]any) bool {
	for _, nic := range verifycommon.AsSlice(vm["networkInterfaces"]) {
		for _, ac := range verifycommon.AsSlice(nic["accessConfigs"]) {
			if verifycommon.StrField(ac, "natIP") != "" {
				return true
			}
		}
	}
	return false
}

func vmMetadataValue(vm map[string]any, key string) string {
	meta := verifycommon.AsMap(vm["metadata"])
	for _, item := range verifycommon.AsSlice(meta["items"]) {
		if strings.EqualFold(verifycommon.StrField(item, "key"), key) {
			return verifycommon.StrField(item, "value")
		}
	}
	return ""
}

func firewallAllowsTCPPort(fw map[string]any, port string) bool {
	for _, rule := range verifycommon.AsSlice(fw["allowed"]) {
		if !strings.EqualFold(verifycommon.StrField(rule, "IPProtocol"), "tcp") {
			continue
		}
		ports, _ := rule["ports"].([]any)
		if len(ports) == 0 {
			return true
		}
		for _, p := range ports {
			if fmt.Sprint(p) == port {
				return true
			}
		}
	}
	return false
}

func strList(v any) []string {
	raw, _ := v.([]any)
	out := make([]string, 0, len(raw))
	for _, x := range raw {
		out = append(out, fmt.Sprint(x))
	}
	return out
}

func firstVMSA(vm map[string]any) string {
	sas := verifycommon.AsSlice(vm["serviceAccounts"])
	if len(sas) > 0 {
		return verifycommon.StrField(sas[0], "email")
	}
	return ""
}

func firstVMInternalIP(vm map[string]any) string {
	nics := verifycommon.AsSlice(vm["networkInterfaces"])
	if len(nics) > 0 {
		return verifycommon.StrField(nics[0], "networkIP")
	}
	return ""
}

func RunLiveChecks(r verifycommon.Runner, projectID, region, zone, secondaryRegion string, tfOut map[string]string) []verifycommon.CheckResult {
	var results []verifycommon.CheckResult

	_, vmsParsed := verifycommon.RunGcloud(r, []string{"compute", "instances", "list"}, projectID, true, 60*time.Second)
	vms := verifycommon.AsSlice(vmsParsed)
	clientPrefix := tfOut["client_vm_name"]
	if clientPrefix == "" {
		clientPrefix = "ace-lab-02-client-"
	}
	apiPrefix := tfOut["api_vm_name"]
	if apiPrefix == "" {
		apiPrefix = "ace-lab-02-api-"
	}
	clientVM := verifycommon.FindByPrefix(vms, clientPrefix)
	apiVM := verifycommon.FindByPrefix(vms, apiPrefix)

	if clientVM == nil || apiVM == nil {
		return []verifycommon.CheckResult{{
			CheckID: "private-vms",
			Title:   "Two zero-external-IP VMs running",
			Passed:  false,
			Detail:  "Could not find ace-lab-02-client-* and ace-lab-02-api-* VMs. Run `terraform apply` first.",
		}}
	}

	noExt := !vmHasExternalIP(clientVM) && !vmHasExternalIP(apiVM)
	bothRunning := verifycommon.StrField(clientVM, "status") == "RUNNING" && verifycommon.StrField(apiVM, "status") == "RUNNING"
	vmDetail := "One or both VMs either not RUNNING or unexpectedly attached an external IP."
	if noExt && bothRunning {
		vmDetail = fmt.Sprintf("%s & %s RUNNING with 0 external IPs.", verifycommon.StrField(clientVM, "name"), verifycommon.StrField(apiVM, "name"))
	}
	results = append(results, verifycommon.CheckResult{
		CheckID: "private-vms",
		Title:   "Two zero-external-IP VMs running across regions",
		Passed:  noExt && bothRunning,
		Detail:  vmDetail,
	})

	osLogin := vmMetadataValue(clientVM, "enable-oslogin")
	results = append(results, verifycommon.CheckResult{
		CheckID: "oslogin-enabled",
		Title:   "OS Login enabled on client-vm",
		Passed:  strings.EqualFold(strings.TrimSpace(osLogin), "TRUE"),
		Detail:  fmt.Sprintf("client-vm metadata enable-oslogin=%s", osLogin),
		Hint:    "Update instance metadata on client-vm so enable-oslogin is set to TRUE.",
	})

	_, fwsParsed := verifycommon.RunGcloud(r, []string{"compute", "firewall-rules", "list"}, projectID, true, 60*time.Second)
	fws := verifycommon.AsSlice(fwsParsed)
	iapPrefix := tfOut["iap_firewall_name"]
	if iapPrefix == "" {
		iapPrefix = "ace-lab-02-allow-iap-ssh-"
	}
	apiFWPrefix := tfOut["api_firewall_name"]
	if apiFWPrefix == "" {
		apiFWPrefix = "ace-lab-02-allow-api-"
	}
	iapFW := verifycommon.FindByPrefix(fws, iapPrefix)
	apiFW := verifycommon.FindByPrefix(fws, apiFWPrefix)

	if iapFW == nil {
		results = append(results, verifycommon.CheckResult{CheckID: "iap-ssh-firewall", Title: "IAP TCP forwarding SSH firewall rule", Passed: false, Detail: "IAP firewall rule missing."})
	} else {
		srcRanges := strList(iapFW["sourceRanges"])
		disabled, _ := iapFW["disabled"].(bool)
		ok := !disabled && firewallAllowsTCPPort(iapFW, "22") && len(srcRanges) == 1 && srcRanges[0] == "35.235.240.0/20"
		results = append(results, verifycommon.CheckResult{
			CheckID: "iap-ssh-firewall",
			Title:   "IAP TCP forwarding SSH firewall rule (35.235.240.0/20 -> tcp:22)",
			Passed:  ok,
			Detail:  fmt.Sprintf("Rule %s sourceRanges=%v, disabled=%v", verifycommon.StrField(iapFW, "name"), srcRanges, disabled),
			Hint:    "Update the IAP SSH rule in place to allow TCP 22 strictly from Google's IAP TCP forwarding IPv4 CIDR.",
		})
	}

	clientSA := tfOut["client_sa_email"]
	if clientSA == "" {
		clientSA = firstVMSA(clientVM)
	}
	apiSA := tfOut["api_sa_email"]
	if apiSA == "" {
		apiSA = firstVMSA(apiVM)
	}

	if apiFW == nil {
		results = append(results, verifycommon.CheckResult{CheckID: "sa-api-firewall", Title: "SA-targeted inter-VM firewall rule", Passed: false, Detail: "API firewall rule missing."})
	} else {
		srcSAs := strList(apiFW["sourceServiceAccounts"])
		tgtSAs := strList(apiFW["targetServiceAccounts"])
		disabled, _ := apiFW["disabled"].(bool)
		noIPOrTags := len(strList(apiFW["sourceRanges"])) == 0 && len(strList(apiFW["targetTags"])) == 0
		ok := !disabled && firewallAllowsTCPPort(apiFW, "8080") && len(srcSAs) == 1 && srcSAs[0] == clientSA && len(tgtSAs) == 1 && tgtSAs[0] == apiSA && noIPOrTags
		results = append(results, verifycommon.CheckResult{
			CheckID: "sa-api-firewall",
			Title:   "SA-targeted inter-VM firewall rule (client-sa -> api-sa on tcp:8080)",
			Passed:  ok,
			Detail:  fmt.Sprintf("disabled=%v, srcSAs=%v, targetSAs=%v", disabled, srcSAs, tgtSAs),
			Hint:    "Enable the API firewall rule, set TCP port 8080, and target strictly by client-sa (source) and api-sa (target).",
		})
	}

	_, rtrsParsed := verifycommon.RunGcloud(r, []string{"compute", "routers", "list"}, projectID, true, 60*time.Second)
	rtr := verifycommon.FindByPrefix(verifycommon.AsSlice(rtrsParsed), "ace-lab-02-router-")
	nats := verifycommon.AsSlice(rtr["nats"])
	natOK := rtr != nil && len(nats) > 0
	natDetail := "Cloud Router/NAT missing"
	if natOK {
		natDetail = fmt.Sprintf("Router %s hosting %d Cloud NAT gateway(s)", verifycommon.StrField(rtr, "name"), len(nats))
	}
	results = append(results, verifycommon.CheckResult{
		CheckID: "cloud-nat",
		Title:   "Regional Cloud Router + Public Cloud NAT active",
		Passed:  natOK,
		Detail:  natDetail,
	})

	_, subsParsed := verifycommon.RunGcloud(r, []string{"compute", "networks", "subnets", "list", "--regions=" + region}, projectID, true, 60*time.Second)
	subPrefix := tfOut["frontend_subnet_name"]
	if subPrefix == "" {
		subPrefix = "ace-lab-02-frontend-"
	}
	feSub := verifycommon.FindByPrefix(verifycommon.AsSlice(subsParsed), subPrefix)
	if feSub == nil {
		results = append(results, verifycommon.CheckResult{CheckID: "subnet-expanded", Title: "Frontend subnet expanded to /22", Passed: false, Detail: "Frontend subnet not found."})
	} else {
		cidr := verifycommon.StrField(feSub, "ipCidrRange")
		prefixLen := 32
		if parts := strings.Split(cidr, "/"); len(parts) == 2 {
			if n, err := strconv.Atoi(parts[1]); err == nil {
				prefixLen = n
			}
		}
		flowOn, _ := feSub["enableFlowLogs"].(bool)
		if !flowOn {
			flowOn, _ = verifycommon.AsMap(feSub["logConfig"])["enable"].(bool)
		}
		pgaOn, _ := feSub["privateIpGoogleAccess"].(bool)
		results = append(results, verifycommon.CheckResult{
			CheckID: "subnet-expanded",
			Title:   "Frontend subnet expanded live to <= /22 with PGA & VPC Flow Logs",
			Passed:  prefixLen <= 22 && flowOn && pgaOn,
			Detail:  fmt.Sprintf("ipCidrRange=%s, privateIpGoogleAccess=%v, flowLogs=%v", cidr, pgaOn, flowOn),
			Hint:    "Expand the frontend subnet primary IPv4 range in place from /24 to /22.",
		})
	}

	apiIP := tfOut["api_vm_internal_ip"]
	if apiIP == "" {
		apiIP = firstVMInternalIP(apiVM)
	}
	zParts := strings.Split(verifycommon.StrField(clientVM, "zone"), "/")
	clientZone := zParts[len(zParts)-1]
	if clientZone == "" {
		clientZone = zone
	}

	sshResp, _ := verifycommon.RunGcloud(
		r,
		[]string{
			"compute", "ssh", verifycommon.StrField(clientVM, "name"),
			"--zone=" + clientZone,
			"--tunnel-through-iap",
			"--ssh-flag=-o ConnectTimeout=12",
			"--ssh-flag=-o StrictHostKeyChecking=no",
			fmt.Sprintf("--command=curl -fsS --max-time 8 http://%s:8080/healthz", apiIP),
		},
		projectID,
		false,
		45*time.Second,
	)
	e2eOK := false
	e2eDetail := strings.TrimSpace(sshResp.Stderr)
	if e2eDetail == "" {
		e2eDetail = strings.TrimSpace(sshResp.Stdout)
	}
	if sshResp.ReturnCode == 0 {
		var payload map[string]any
		if err := json.Unmarshal([]byte(strings.TrimSpace(sshResp.Stdout)), &payload); err == nil && verifycommon.StrField(payload, "status") == "ok" {
			e2eOK = true
			e2eDetail = fmt.Sprintf("IAP SSH -> client-vm -> api-vm (%s:8080) returned status=ok from %s", apiIP, verifycommon.StrField(payload, "hostname"))
		}
	}
	results = append(results, verifycommon.CheckResult{
		CheckID: "iap-e2e-probe",
		Title:   "Live IAP SSH tunnel + cross-region private HTTP probe",
		Passed:  e2eOK,
		Detail:  e2eDetail,
		Hint:    "Confirm OS Login is TRUE on client-vm and both firewall rules are updated.",
	})

	return results
}

func RunDestroyChecks(r verifycommon.Runner, projectID, region, zone, secondaryRegion string) []verifycommon.CheckResult {
	_, vmsParsed := verifycommon.RunGcloud(r, []string{"compute", "instances", "list"}, projectID, true, 60*time.Second)
	var vms []string
	for _, v := range verifycommon.AsSlice(vmsParsed) {
		if n := verifycommon.StrField(v, "name"); strings.HasPrefix(n, "ace-lab-02-") {
			vms = append(vms, n)
		}
	}

	_, netsParsed := verifycommon.RunGcloud(r, []string{"compute", "networks", "list"}, projectID, true, 60*time.Second)
	var nets []string
	for _, n := range verifycommon.AsSlice(netsParsed) {
		if nm := verifycommon.StrField(n, "name"); strings.HasPrefix(nm, "ace-lab-02-") {
			nets = append(nets, nm)
		}
	}

	return []verifycommon.CheckResult{
		{
			CheckID: "destroy-vms",
			Title:   "Lab 02 Compute Engine VMs deleted",
			Passed:  len(vms) == 0,
			Detail:  fmt.Sprintf("remaining=%v", vms),
		},
		{
			CheckID: "destroy-vpc",
			Title:   "Lab 02 custom VPC network deleted",
			Passed:  len(nets) == 0,
			Detail:  fmt.Sprintf("remaining=%v", nets),
		},
	}
}
