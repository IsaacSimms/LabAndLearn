package lab07

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"ace-labs/internal/verifycommon"
)

const (
	LabID    = "lab-07-databases-cloudsql-firestore-bigquery"
	LabTitle = "Cloud SQL PostgreSQL Backup/Restore, Named Firestore Native DB & BigQuery Dry-Run Cost Control"
)

var Screenshots = []verifycommon.ScreenshotPrompt{
	{
		Filename:      "01-cloudsql-on-demand-backup.png",
		ConsolePath:   "SQL -> ace-lab-07-pg-* -> Backups",
		WhatToCapture: "Completed on-demand (`ON_DEMAND`) Cloud SQL PostgreSQL backup.",
	},
	{
		Filename:      "02-bigquery-partitioned-dryrun.png",
		ConsolePath:   "BigQuery -> SQL workspace -> orders_partitioned (validator green checkmark)",
		WhatToCapture: "Query validator bytes-processed indicator comparing partitioned + column-pruned query vs unpartitioned table.",
	},
}

func RunLiveChecks(r verifycommon.Runner, projectID, region, zone, secondaryRegion string, tfOut map[string]string) []verifycommon.CheckResult {
	var results []verifycommon.CheckResult

	_, sqlParsed := verifycommon.RunGcloud(r, []string{"sql", "instances", "list"}, projectID, true, 60*time.Second)
	sqlPrefix := tfOut["sql_instance_name"]
	if sqlPrefix == "" {
		sqlPrefix = "ace-lab-07-pg-"
	}
	sqlInst := verifycommon.FindByPrefix(verifycommon.AsSlice(sqlParsed), sqlPrefix)
	if sqlInst == nil {
		return []verifycommon.CheckResult{{
			CheckID: "cloudsql-instance",
			Title:   "Cloud SQL PostgreSQL instance RUNNABLE",
			Passed:  false,
			Detail:  "Instance ace-lab-07-pg-* not found. Run `terraform apply` first.",
		}}
	}

	sqlName := verifycommon.StrField(sqlInst, "name")
	results = append(results, verifycommon.CheckResult{
		CheckID: "cloudsql-instance",
		Title:   "Cloud SQL PostgreSQL instance RUNNABLE (deletion_protection=false)",
		Passed:  verifycommon.StrField(sqlInst, "state") == "RUNNABLE",
		Detail:  fmt.Sprintf("instance=%s, state=%s, version=%s", sqlName, verifycommon.StrField(sqlInst, "state"), verifycommon.StrField(sqlInst, "databaseVersion")),
	})

	_, bkpParsed := verifycommon.RunGcloud(r, []string{"sql", "backups", "list", "--instance=" + sqlName}, projectID, true, 60*time.Second)
	bkps := verifycommon.AsSlice(bkpParsed)
	onDemandOK := false
	for _, b := range bkps {
		if verifycommon.StrField(b, "status") == "SUCCESSFUL" && verifycommon.StrField(b, "type") == "ON_DEMAND" {
			onDemandOK = true
			break
		}
	}
	results = append(results, verifycommon.CheckResult{
		CheckID: "cloudsql-on-demand-backup",
		Title:   "On-demand Cloud SQL backup created and SUCCESSFUL",
		Passed:  onDemandOK,
		Detail:  fmt.Sprintf("totalBackups=%d, ON_DEMAND_SUCCESSFUL=%v", len(bkps), onDemandOK),
		Hint:    fmt.Sprintf("Create an on-demand backup on %s and test `gcloud sql backups restore`.", sqlName),
	})

	_, fsParsed := verifycommon.RunGcloud(r, []string{"firestore", "databases", "list"}, projectID, true, 60*time.Second)
	fsPrefix := tfOut["firestore_database_id"]
	if fsPrefix == "" {
		fsPrefix = "ace-lab-07-fs-"
	}
	fsDB := verifycommon.FindByPrefix(verifycommon.AsSlice(fsParsed), fsPrefix)
	parts := strings.Split(verifycommon.StrField(fsDB, "name"), "/")
	fsShort := parts[len(parts)-1]
	fsOK := fsDB != nil && fsShort != "(default)" && verifycommon.StrField(fsDB, "type") == "FIRESTORE_NATIVE"
	results = append(results, verifycommon.CheckResult{
		CheckID: "firestore-named-native",
		Title:   "Named Firestore Native database active (never `(default)`)",
		Passed:  fsOK,
		Detail:  fmt.Sprintf("database=%s, type=%s", fsShort, verifycommon.StrField(fsDB, "type")),
	})

	dsID := tfOut["bigquery_dataset_id"]
	if dsID == "" {
		dsResp := r.RunCLI([]string{"bq", "ls", "--format=prettyjson", "--project_id=" + projectID}, 30*time.Second, "")
		var dsArr []any
		if json.Unmarshal([]byte(strings.TrimSpace(dsResp.Stdout)), &dsArr) == nil {
			for _, ds := range verifycommon.AsSlice(dsArr) {
				cand := verifycommon.StrField(verifycommon.AsMap(ds["datasetReference"]), "datasetId")
				if strings.HasPrefix(cand, "ace_lab_07_") {
					dsID = cand
					break
				}
			}
		}
	}
	if dsID == "" {
		results = append(results, verifycommon.CheckResult{
			CheckID: "bigquery-partitioned-loaded",
			Title:   "BigQuery date-partitioned & clustered table loaded + `bq query --dry_run` operational",
			Passed:  false,
			Detail:  "Dataset ace_lab_07_* not found.",
		})
	} else {
		showResp := r.RunCLI([]string{"bq", "show", "--format=prettyjson", fmt.Sprintf("%s:%s.orders_partitioned", projectID, dsID)}, 30*time.Second, "")
		var tblMeta map[string]any
		_ = json.Unmarshal([]byte(strings.TrimSpace(showResp.Stdout)), &tblMeta)
		numRows, _ := strconv.Atoi(verifycommon.StrField(tblMeta, "numRows"))
		partField := verifycommon.StrField(verifycommon.AsMap(tblMeta["timePartitioning"]), "field")
		clusters, _ := verifycommon.AsMap(tblMeta["clustering"])["fields"].([]any)

		dryResp := r.RunCLI([]string{
			"bq", "query", "--dry_run", "--use_legacy_sql=false", "--format=prettyjson",
			"--project_id=" + projectID,
			fmt.Sprintf("SELECT region, SUM(amount) FROM `%s.%s.orders_partitioned` WHERE event_date >= '2026-11-01' GROUP BY region", projectID, dsID),
		}, 30*time.Second, "")

		results = append(results, verifycommon.CheckResult{
			CheckID: "bigquery-partitioned-loaded",
			Title:   "BigQuery date-partitioned & clustered table loaded + `bq query --dry_run` operational",
			Passed:  numRows > 0 && partField == "event_date" && len(clusters) >= 2 && dryResp.ReturnCode == 0,
			Detail:  fmt.Sprintf("dataset=%s, numRows=%d, partitionField=%s, clusterCount=%d", dsID, numRows, partField, len(clusters)),
			Hint:    "Run `go run ./app/cmd/data-ops ...` to stage NDJSON into GCS and batch-load `orders_partitioned` & `orders_unpartitioned`.",
		})
	}

	return results
}

func RunDestroyChecks(r verifycommon.Runner, projectID, region, zone, secondaryRegion string) []verifycommon.CheckResult {
	_, sqlParsed := verifycommon.RunGcloud(r, []string{"sql", "instances", "list"}, projectID, true, 60*time.Second)
	var sqls []string
	for _, s := range verifycommon.AsSlice(sqlParsed) {
		if n := verifycommon.StrField(s, "name"); strings.HasPrefix(n, "ace-lab-07-") {
			sqls = append(sqls, n)
		}
	}

	_, fsParsed := verifycommon.RunGcloud(r, []string{"firestore", "databases", "list"}, projectID, true, 60*time.Second)
	var fss []string
	for _, f := range verifycommon.AsSlice(fsParsed) {
		parts := strings.Split(verifycommon.StrField(f, "name"), "/")
		if n := parts[len(parts)-1]; strings.HasPrefix(n, "ace-lab-07-") {
			fss = append(fss, n)
		}
	}

	_, bParsed := verifycommon.RunGcloud(r, []string{"storage", "buckets", "list"}, projectID, true, 60*time.Second)
	var buckets []string
	for _, b := range verifycommon.AsSlice(bParsed) {
		u := verifycommon.StrField(b, "storage_url") + verifycommon.StrField(b, "name")
		if strings.Contains(u, "ace-lab-07-") {
			buckets = append(buckets, u)
		}
	}

	return []verifycommon.CheckResult{
		{CheckID: "destroy-cloudsql", Title: "Lab 07 Cloud SQL instance deleted", Passed: len(sqls) == 0, Detail: fmt.Sprintf("remaining=%v", sqls)},
		{CheckID: "destroy-firestore", Title: "Lab 07 named Firestore database deleted", Passed: len(fss) == 0, Detail: fmt.Sprintf("remaining=%v", fss)},
		{CheckID: "destroy-staging-bucket", Title: "Lab 07 GCS staging bucket deleted", Passed: len(buckets) == 0, Detail: fmt.Sprintf("remaining=%v", buckets)},
	}
}
