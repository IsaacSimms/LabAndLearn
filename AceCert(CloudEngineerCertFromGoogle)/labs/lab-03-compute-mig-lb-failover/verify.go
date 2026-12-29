package lab03

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"ace-labs/internal/verifycommon"
)

const (
	LabID    = "lab-03-compute-mig-lb-failover"
	LabTitle = "Regional MIG, Global Application Load Balancer, Rolling Update & Disk Snapshot/Resize"
)

var Screenshots = []verifycommon.ScreenshotPrompt{
	{
		Filename:      "01-lb-healthy-backends.png",
		ConsolePath:   "Network services -> Load balancing -> ace-lab-03-url-map-*",
		WhatToCapture: "Global External Application LB showing 2/2 Healthy Regional MIG backends across two zones.",
	},
	{
		Filename:      "02-disk-snapshot-and-resize.png",
		ConsolePath:   "Compute Engine -> Storage -> Snapshots (or Disks)",
		WhatToCapture: "Standard snapshot created from ace-lab-03-data-* and disk resized to >= 20 GB.",
	},
}

func RunLiveChecks(r verifycommon.Runner, projectID, region, zone, secondaryRegion string, tfOut map[string]string) []verifycommon.CheckResult {
	var results []verifycommon.CheckResult

	_, fwsParsed := verifycommon.RunGcloud(r, []string{"compute", "firewall-rules", "list"}, projectID, true, 60*time.Second)
	hcPrefix := tfOut["health_check_firewall_name"]
	if hcPrefix == "" {
		hcPrefix = "ace-lab-03-allow-hc-"
	}
	hcFW := verifycommon.FindByPrefix(verifycommon.AsSlice(fwsParsed), hcPrefix)
	if hcFW == nil {
		results = append(results, verifycommon.CheckResult{CheckID: "hc-firewall", Title: "Health-check firewall rule exists", Passed: false, Detail: "Rule ace-lab-03-allow-hc-* not found."})
	} else {
		srcSet := map[string]bool{}
		var srcSlice []string
		if raw, ok := hcFW["sourceRanges"].([]any); ok {
			for _, x := range raw {
				s := fmt.Sprint(x)
				srcSet[s] = true
				srcSlice = append(srcSlice, s)
			}
		}
		sort.Strings(srcSlice)
		disabled, _ := hcFW["disabled"].(bool)
		hasProbes := srcSet["130.211.0.0/22"] && srcSet["35.191.0.0/16"]
		results = append(results, verifycommon.CheckResult{
			CheckID: "hc-firewall",
			Title:   "Health-check firewall allows Google probe CIDRs (130.211.0.0/22 & 35.191.0.0/16)",
			Passed:  hasProbes && !disabled,
			Detail:  fmt.Sprintf("Rule %s sourceRanges=%v", verifycommon.StrField(hcFW, "name"), srcSlice),
			Hint:    "Update the health-check firewall rule in place so both Google health-check/GFE source ranges can reach TCP 8080.",
		})
	}

	_, bsParsed := verifycommon.RunGcloud(r, []string{"compute", "backend-services", "list", "--global"}, projectID, true, 60*time.Second)
	bsPrefix := tfOut["backend_service_name"]
	if bsPrefix == "" {
		bsPrefix = "ace-lab-03-backend-"
	}
	backend := verifycommon.FindByPrefix(verifycommon.AsSlice(bsParsed), bsPrefix)
	if backend == nil {
		results = append(results, verifycommon.CheckResult{CheckID: "backend-health", Title: "Global Backend Service backends healthy", Passed: false, Detail: "Backend service not found."})
	} else {
		_, bhParsed := verifycommon.RunGcloud(r, []string{"compute", "backend-services", "get-health", verifycommon.StrField(backend, "name"), "--global"}, projectID, true, 60*time.Second)
		total := 0
		healthy := 0
		for _, entry := range verifycommon.AsSlice(bhParsed) {
			statusMap := verifycommon.AsMap(entry["status"])
			for _, hs := range verifycommon.AsSlice(statusMap["healthStatus"]) {
				total++
				if verifycommon.StrField(hs, "healthState") == "HEALTHY" {
					healthy++
				}
			}
		}
		results = append(results, verifycommon.CheckResult{
			CheckID: "backend-health",
			Title:   "Regional MIG backends reporting HEALTHY behind Global LB",
			Passed:  healthy >= 2,
			Detail:  fmt.Sprintf("%d/%d backend instances HEALTHY", healthy, total),
			Hint:    "After fixing the health-check firewall rule, allow 30-60 seconds for GFE health probes to mark instances HEALTHY.",
		})
	}

	_, migsParsed := verifycommon.RunGcloud(r, []string{"compute", "instance-groups", "managed", "list", "--regions=" + region}, projectID, true, 60*time.Second)
	migPrefix := tfOut["mig_name"]
	if migPrefix == "" {
		migPrefix = "ace-lab-03-mig-"
	}
	mig := verifycommon.FindByPrefix(verifycommon.AsSlice(migsParsed), migPrefix)
	if mig == nil {
		results = append(results, verifycommon.CheckResult{CheckID: "mig-rolling-v2", Title: "Regional MIG rolled forward to v2 template", Passed: false, Detail: "Regional MIG not found."})
	} else {
		onV2 := false
		var tpls []string
		for _, v := range verifycommon.AsSlice(mig["versions"]) {
			link := verifycommon.StrField(v, "instanceTemplate")
			parts := strings.Split(link, "/")
			tpls = append(tpls, parts[len(parts)-1])
			if strings.Contains(link, "ace-lab-03-tpl-v2-") {
				onV2 = true
			}
		}
		isStable := true
		if st, ok := verifycommon.AsMap(mig["status"])["isStable"].(bool); ok {
			isStable = st
		}
		results = append(results, verifycommon.CheckResult{
			CheckID: "mig-rolling-v2",
			Title:   "Regional MIG rolled forward to instance template v2",
			Passed:  onV2 && isStable,
			Detail:  fmt.Sprintf("templates=%v, isStable=%v", tpls, isStable),
			Hint:    "Run a rolling update targeting the v2 regional instance template and wait until `wait-until --stable` finishes.",
		})
	}

	lbIP := tfOut["lb_ip_address"]
	if lbIP == "" {
		_, addrParsed := verifycommon.RunGcloud(r, []string{"compute", "addresses", "list", "--global"}, projectID, true, 60*time.Second)
		if addr := verifycommon.FindByPrefix(verifycommon.AsSlice(addrParsed), "ace-lab-03-lb-ip-"); addr != nil {
			lbIP = verifycommon.StrField(addr, "address")
		}
	}
	if lbIP == "" {
		results = append(results, verifycommon.CheckResult{CheckID: "lb-http-probe", Title: "Global External Application LB serves HTTP 200 (version=v2)", Passed: false, Detail: "LB IP not found."})
	} else {
		seenVersions := map[string]bool{}
		seenZones := map[string]bool{}
		lastCode := 0
		for i := 0; i < 6; i++ {
			code, body, _ := r.HTTPProbe(http.MethodGet, "http://"+lbIP+"/", nil, nil, 10*time.Second)
			lastCode = code
			if code == http.StatusOK {
				var data map[string]any
				if err := json.Unmarshal([]byte(body), &data); err == nil {
					if v := verifycommon.StrField(data, "version"); v != "" {
						seenVersions[v] = true
					}
					if z := verifycommon.StrField(data, "zone"); z != "" {
						seenZones[z] = true
					}
				}
			}
		}
		results = append(results, verifycommon.CheckResult{
			CheckID: "lb-http-probe",
			Title:   "Global External Application LB serves HTTP 200 (version=v2)",
			Passed:  lastCode == http.StatusOK && seenVersions["v2"],
			Detail:  fmt.Sprintf("LB http://%s/ returned HTTP %d, v2Seen=%v, zonesCount=%d", lbIP, lastCode, seenVersions["v2"], len(seenZones)),
			Hint:    "Verify the health-check firewall fix and wait for the v2 rolling update to finish.",
		})
	}

	_, disksParsed := verifycommon.RunGcloud(r, []string{"compute", "disks", "list", "--zones=" + zone}, projectID, true, 60*time.Second)
	diskPrefix := tfOut["data_disk_name"]
	if diskPrefix == "" {
		diskPrefix = "ace-lab-03-data-"
	}
	dataDisk := verifycommon.FindByPrefix(verifycommon.AsSlice(disksParsed), diskPrefix)
	sizeGB, _ := strconv.Atoi(verifycommon.StrField(dataDisk, "sizeGb"))
	diskDetail := "Data disk not found."
	if dataDisk != nil {
		diskDetail = fmt.Sprintf("Disk %s sizeGb=%d", verifycommon.StrField(dataDisk, "name"), sizeGB)
	}
	results = append(results, verifycommon.CheckResult{
		CheckID: "disk-resized",
		Title:   "Auxiliary persistent disk resized live to >= 20 GB",
		Passed:  sizeGB >= 20,
		Detail:  diskDetail,
		Hint:    "Grow the attached data disk online from 10GB to 20GB via `gcloud compute disks resize`.",
	})

	_, snapsParsed := verifycommon.RunGcloud(r, []string{"compute", "snapshots", "list"}, projectID, true, 60*time.Second)
	snapFound := ""
	for _, s := range verifycommon.AsSlice(snapsParsed) {
		name := verifycommon.StrField(s, "name")
		src := verifycommon.StrField(s, "sourceDisk")
		if (strings.HasPrefix(name, "ace-lab-03-") || strings.Contains(src, "ace-lab-03-data-")) && verifycommon.StrField(s, "status") == "READY" {
			snapFound = name
			break
		}
	}
	snapDetail := "No READY snapshot found for ace-lab-03-data-*."
	if snapFound != "" {
		snapDetail = "Found READY snapshot: " + snapFound
	}
	results = append(results, verifycommon.CheckResult{
		CheckID: "disk-snapshot",
		Title:   "Standard disk snapshot created from auxiliary data disk",
		Passed:  snapFound != "",
		Detail:  snapDetail,
		Hint:    "Create a Standard snapshot (`--snapshot-type=STANDARD`) named `ace-lab-03-snap-1`.",
	})

	return results
}

func RunDestroyChecks(r verifycommon.Runner, projectID, region, zone, secondaryRegion string) []verifycommon.CheckResult {
	_, migsParsed := verifycommon.RunGcloud(r, []string{"compute", "instance-groups", "managed", "list", "--regions=" + region}, projectID, true, 60*time.Second)
	var migs []string
	for _, m := range verifycommon.AsSlice(migsParsed) {
		if n := verifycommon.StrField(m, "name"); strings.HasPrefix(n, "ace-lab-03-") {
			migs = append(migs, n)
		}
	}

	_, fwdParsed := verifycommon.RunGcloud(r, []string{"compute", "forwarding-rules", "list"}, projectID, true, 60*time.Second)
	var fwds []string
	for _, f := range verifycommon.AsSlice(fwdParsed) {
		if n := verifycommon.StrField(f, "name"); strings.HasPrefix(n, "ace-lab-03-") {
			fwds = append(fwds, n)
		}
	}

	_, snapsParsed := verifycommon.RunGcloud(r, []string{"compute", "snapshots", "list"}, projectID, true, 60*time.Second)
	var snaps []string
	for _, s := range verifycommon.AsSlice(snapsParsed) {
		name := verifycommon.StrField(s, "name")
		src := verifycommon.StrField(s, "sourceDisk")
		if strings.HasPrefix(name, "ace-lab-03-") || strings.Contains(src, "ace-lab-03-data-") {
			snaps = append(snaps, name)
		}
	}

	return []verifycommon.CheckResult{
		{CheckID: "destroy-mig", Title: "Lab 03 Regional MIG deleted", Passed: len(migs) == 0, Detail: fmt.Sprintf("remaining=%v", migs)},
		{CheckID: "destroy-lb", Title: "Lab 03 Global Forwarding Rule deleted", Passed: len(fwds) == 0, Detail: fmt.Sprintf("remaining=%v", fwds)},
		{
			CheckID: "destroy-snapshots",
			Title:   "Manual Lab 03 disk snapshots deleted",
			Passed:  len(snaps) == 0,
			Detail:  fmt.Sprintf("remaining=%v", snaps),
			Hint:    "Run `gcloud compute snapshots delete ace-lab-03-snap-1 --quiet` to remove manual snapshots.",
		},
	}
}
