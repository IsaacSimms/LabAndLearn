package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	"ace-labs/internal/orphans"
	"ace-labs/internal/verifycommon"
)

func main() {
	projectFlag := flag.String("project", "", "GCP Project ID (defaults to PROJECT_ID env or gcloud config)")
	regionFlag := flag.String("region", "", "Primary GCP region (default: us-central1)")
	secondaryFlag := flag.String("secondary-region", "", "Secondary GCP region (default: us-east1)")
	jsonOut := flag.Bool("json", false, "Emit JSON audit report")
	flag.Parse()

	runner := verifycommon.ExecRunner{}
	projectID, err := verifycommon.ResolveProjectID(runner, *projectFlag)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)
		os.Exit(2)
	}
	region := verifycommon.ResolveRegion(*regionFlag, "us-central1")
	secondary := verifycommon.ResolveSecondaryRegion(*secondaryFlag, "us-east1")

	report := orphans.AuditProject(runner, projectID, []string{region, secondary}, nil)
	if *jsonOut {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(report)
	} else {
		fmt.Printf("=== ACE Labs Orphan Resource Audit (Project: %s) ===\n", report.ProjectID)
		fmt.Printf("Categories checked: %d\n", report.CategoriesChecked)
		if len(report.SkippedCategories) > 0 {
			fmt.Printf("Categories skipped: %d (%s)\n", len(report.SkippedCategories), strings.Join(report.SkippedCategories, ", "))
		}
		if len(report.Orphans) == 0 {
			fmt.Println("\n[CLEAN] Zero orphaned `managed-by=ace-labs` or lab-prefixed billable resources found.")
		} else {
			fmt.Printf("\n[WARNING] Found %d lingering resource(s):\n", len(report.Orphans))
			for _, item := range report.Orphans {
				fmt.Printf("  - [%s] %s (%s) — matched via %s\n", item.Category, item.Name, item.Location, item.MatchReason)
			}
		}
		for _, note := range report.Notes {
			fmt.Printf("\n%s\n", note)
		}
	}

	if len(report.Orphans) > 0 {
		os.Exit(1)
	}
}
