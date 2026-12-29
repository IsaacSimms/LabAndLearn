package orphans

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"ace-labs/internal/verifycommon"
)

var DefaultPrefixes = []string{
	"ace-lab",
	"lab-01",
	"lab-02",
	"lab-03",
	"lab-04",
	"lab-05",
	"lab-06",
	"lab-07",
	"lab-08",
}

type OrphanResource struct {
	Category    string `json:"category"`
	Name        string `json:"name"`
	Location    string `json:"location"`
	MatchReason string `json:"match_reason"`
}

type AuditReport struct {
	ProjectID         string           `json:"project_id"`
	CategoriesChecked int              `json:"categories_checked"`
	Orphans           []OrphanResource `json:"orphans"`
	SkippedCategories []string         `json:"skipped_categories"`
	Notes             []string         `json:"notes"`
}

func extractLabels(item map[string]any) map[string]string {
	out := map[string]string{}
	for _, key := range []string{"labels", "userLabels", "resourceLabels"} {
		if m, ok := item[key].(map[string]any); ok {
			for k, v := range m {
				out[k] = fmt.Sprint(v)
			}
			return out
		}
	}
	for _, parent := range []string{"metadata", "resource"} {
		if pm, ok := item[parent].(map[string]any); ok {
			if lm, ok := pm["labels"].(map[string]any); ok {
				for k, v := range lm {
					out[k] = fmt.Sprint(v)
				}
				return out
			}
		}
	}
	return out
}

func extractName(item map[string]any) string {
	for _, key := range []string{"name", "id", "storage_url"} {
		if v := verifycommon.StrField(item, key); v != "" {
			cleaned := strings.TrimRight(v, "/")
			if strings.HasPrefix(cleaned, "gs://") {
				return strings.TrimPrefix(cleaned, "gs://")
			}
			parts := strings.Split(cleaned, "/")
			return parts[len(parts)-1]
		}
	}
	if meta, ok := item["metadata"].(map[string]any); ok {
		return verifycommon.StrField(meta, "name")
	}
	return ""
}

func extractLocation(item map[string]any, fallback string) string {
	for _, key := range []string{"zone", "region", "location", "locationId"} {
		if v := verifycommon.StrField(item, key); v != "" {
			parts := strings.Split(strings.TrimRight(v, "/"), "/")
			return parts[len(parts)-1]
		}
	}
	if meta, ok := item["metadata"].(map[string]any); ok {
		if labels, ok := meta["labels"].(map[string]any); ok {
			if loc := verifycommon.StrField(labels, "cloud.googleapis.com/location"); loc != "" {
				return loc
			}
		}
	}
	return fallback
}

func matchesLab(item map[string]any, prefixes []string) (bool, string) {
	labels := extractLabels(item)
	if labels["managed-by"] == "ace-labs" || labels["managed_by"] == "ace-labs" {
		labTag := labels["lab"]
		if labTag == "" {
			labTag = "ace-labs"
		}
		return true, fmt.Sprintf("label managed-by=ace-labs (lab=%s)", labTag)
	}
	lowerName := strings.ToLower(extractName(item))
	for _, p := range prefixes {
		if strings.HasPrefix(lowerName, strings.ToLower(p)) {
			return true, fmt.Sprintf("name prefix '%s'", p)
		}
	}
	return false, ""
}

func isAPIDisabled(stderr string) bool {
	lower := strings.ToLower(stderr)
	for _, marker := range []string{
		"has not been used in project",
		"is disabled",
		"api has not been enabled",
		"accessnotconfigured",
		"not_found",
		"404",
	} {
		if strings.Contains(lower, marker) {
			return true
		}
	}
	return false
}

func scanGcloudList(r verifycommon.Runner, report *AuditReport, category string, args []string, projectID string, prefixes []string, fallbackLoc string) {
	resp, parsed := verifycommon.RunGcloud(r, args, projectID, true, 60*time.Second)
	if resp.ReturnCode != 0 {
		if isAPIDisabled(resp.Stderr) {
			report.SkippedCategories = append(report.SkippedCategories, category+" (API not enabled)")
		} else {
			msg := strings.TrimSpace(resp.Stderr)
			if len(msg) > 120 {
				msg = msg[:120]
			}
			report.SkippedCategories = append(report.SkippedCategories, fmt.Sprintf("%s (query error: %s)", category, msg))
		}
		return
	}
	report.CategoriesChecked++
	for _, item := range verifycommon.AsSlice(parsed) {
		if ok, reason := matchesLab(item, prefixes); ok {
			report.Orphans = append(report.Orphans, OrphanResource{
				Category:    category,
				Name:        extractName(item),
				Location:    extractLocation(item, fallbackLoc),
				MatchReason: reason,
			})
		}
	}
}

func AuditProject(r verifycommon.Runner, projectID string, regions []string, prefixes []string) AuditReport {
	if r == nil {
		r = verifycommon.ExecRunner{}
	}
	if len(prefixes) == 0 {
		prefixes = DefaultPrefixes
	}
	report := AuditReport{
		ProjectID: projectID,
		Orphans:   []OrphanResource{},
	}

	scans := []struct {
		category string
		args     []string
		loc      string
	}{
		{"Compute Engine VM", []string{"compute", "instances", "list"}, "zonal"},
		{"Compute Engine Disk", []string{"compute", "disks", "list"}, "zonal"},
		{"Compute Engine Snapshot", []string{"compute", "snapshots", "list"}, "global"},
		{"Compute Engine Static IP", []string{"compute", "addresses", "list"}, "global"},
		{"Compute Forwarding Rule", []string{"compute", "forwarding-rules", "list"}, "global"},
		{"Cloud Run Service", []string{"run", "services", "list", "--platform=managed"}, "regional"},
		{"GKE Cluster", []string{"container", "clusters", "list"}, "regional"},
		{"Cloud SQL Instance", []string{"sql", "instances", "list"}, "regional"},
		{"Cloud Storage Bucket", []string{"storage", "buckets", "list"}, "multi/dual/regional"},
		{"Pub/Sub Topic", []string{"pubsub", "topics", "list"}, "global"},
		{"Pub/Sub Subscription", []string{"pubsub", "subscriptions", "list"}, "global"},
		{"Firestore Database", []string{"firestore", "databases", "list"}, "regional"},
	}
	for _, s := range scans {
		scanGcloudList(r, &report, s.category, s.args, projectID, prefixes, s.loc)
	}

	rtrResp, rtrParsed := verifycommon.RunGcloud(r, []string{"compute", "routers", "list"}, projectID, true, 60*time.Second)
	if rtrResp.ReturnCode == 0 {
		report.CategoriesChecked++
		for _, router := range verifycommon.AsSlice(rtrParsed) {
			nats := verifycommon.AsSlice(router["nats"])
			rName := extractName(router)
			rLoc := extractLocation(router, "regional")
			if ok, reason := matchesLab(router, prefixes); ok {
				cat := "Cloud Router"
				if len(nats) > 0 {
					cat = fmt.Sprintf("Cloud Router (+ %d Cloud NAT)", len(nats))
				}
				report.Orphans = append(report.Orphans, OrphanResource{
					Category:    cat,
					Name:        rName,
					Location:    rLoc,
					MatchReason: reason,
				})
			} else {
				for _, nat := range nats {
					nName := verifycommon.StrField(nat, "name")
					for _, p := range prefixes {
						if strings.HasPrefix(strings.ToLower(nName), strings.ToLower(p)) {
							report.Orphans = append(report.Orphans, OrphanResource{
								Category:    "Cloud NAT",
								Name:        rName + "/" + nName,
								Location:    rLoc,
								MatchReason: "NAT name prefix match",
							})
							break
						}
					}
				}
			}
		}
	} else if isAPIDisabled(rtrResp.Stderr) {
		report.SkippedCategories = append(report.SkippedCategories, "Cloud Routers & NAT (API not enabled)")
	}

	seenRegions := map[string]bool{}
	for _, reg := range regions {
		if reg == "" || seenRegions[reg] {
			continue
		}
		seenRegions[reg] = true
		scanGcloudList(
			r,
			&report,
			fmt.Sprintf("Artifact Registry Repo (%s)", reg),
			[]string{"artifacts", "repositories", "list", "--location=" + reg},
			projectID,
			prefixes,
			reg,
		)
	}

	bqResp := r.RunCLI([]string{"bq", "ls", "--format=prettyjson", "--project_id=" + projectID}, 30*time.Second, "")
	if bqResp.ReturnCode == 0 {
		report.CategoriesChecked++
		var datasets []any
		if err := json.Unmarshal([]byte(strings.TrimSpace(bqResp.Stdout)), &datasets); err == nil {
			for _, ds := range verifycommon.AsSlice(datasets) {
				ref := verifycommon.AsMap(ds["datasetReference"])
				dsID := verifycommon.StrField(ref, "datasetId")
				labels := extractLabels(ds)
				loc := verifycommon.StrField(ds, "location")
				if loc == "" {
					loc = "US"
				}
				if labels["managed-by"] == "ace-labs" || labels["managed_by"] == "ace-labs" {
					report.Orphans = append(report.Orphans, OrphanResource{
						Category:    "BigQuery Dataset",
						Name:        dsID,
						Location:    loc,
						MatchReason: "label managed-by=ace-labs",
					})
					continue
				}
				lowerID := strings.ToLower(dsID)
				for _, p := range prefixes {
					lp := strings.ToLower(p)
					if strings.HasPrefix(lowerID, lp) || strings.HasPrefix(lowerID, strings.ReplaceAll(lp, "-", "_")) {
						report.Orphans = append(report.Orphans, OrphanResource{
							Category:    "BigQuery Dataset",
							Name:        dsID,
							Location:    loc,
							MatchReason: "dataset name prefix match",
						})
						break
					}
				}
			}
		}
	} else {
		report.SkippedCategories = append(report.SkippedCategories, "BigQuery Datasets (bq absent or API disabled)")
	}

	report.Notes = append(report.Notes,
		"Note: Empty Cloud KMS KeyRings (Lab 06) cannot be deleted in GCP by design and incur $0 cost once key versions are scheduled for destruction.",
	)
	return report
}

func AuditorBridge(r verifycommon.Runner, projectID string, regions []string) (int, int) {
	rep := AuditProject(r, projectID, regions, DefaultPrefixes)
	return len(rep.Orphans), rep.CategoriesChecked
}
