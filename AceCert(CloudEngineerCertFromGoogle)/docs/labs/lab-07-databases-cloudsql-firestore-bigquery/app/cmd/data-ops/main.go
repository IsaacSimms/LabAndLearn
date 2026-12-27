package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"ace-labs/lab-07-databases-cloudsql-firestore-bigquery/app/dataops"
)

func main() {
	project := flag.String("project", "", "GCP Project ID")
	sqlHost := flag.String("sql-host", "127.0.0.1", "Cloud SQL Auth Proxy host")
	sqlPort := flag.Int("sql-port", 5432, "Cloud SQL Auth Proxy port")
	sqlDB := flag.String("sql-db", "ace_orders", "PostgreSQL database name")
	sqlUser := flag.String("sql-user", "ace_app", "PostgreSQL user")
	sqlPass := flag.String("sql-password", "", "PostgreSQL password")
	fsDB := flag.String("firestore-db", "", "Named Firestore database ID")
	stageBucket := flag.String("staging-bucket", "", "GCS staging bucket name")
	bqDataset := flag.String("bq-dataset", "", "BigQuery dataset ID")
	skipSQL := flag.Bool("skip-sql", false, "Skip PostgreSQL step if Auth Proxy is not running")
	jsonOut := flag.Bool("json", false, "Emit JSON output")
	flag.Parse()

	if *project == "" || *fsDB == "" || *stageBucket == "" || *bqDataset == "" || (!*skipSQL && *sqlPass == "") {
		fmt.Fprintln(os.Stderr, "Usage: go run ./app/cmd/data-ops --project <ID> --sql-password <PW> --firestore-db <DB> --staging-bucket <BKT> --bq-dataset <DS>")
		os.Exit(2)
	}

	ctx := context.Background()
	var outcomes []dataops.StoreResult

	if !*skipSQL {
		res, err := dataops.SeedAndQueryCloudSQL(ctx, *sqlHost, *sqlPort, *sqlDB, *sqlUser, *sqlPass, nil)
		if err != nil {
			fmt.Fprintf(os.Stderr, "ERROR (Cloud SQL): %v\n", err)
			os.Exit(1)
		}
		outcomes = append(outcomes, res)
	}

	fsRes, err := dataops.SeedAndQueryFirestore(ctx, *project, *fsDB, nil)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR (Firestore): %v\n", err)
		os.Exit(1)
	}
	outcomes = append(outcomes, fsRes)

	bqRes, err := dataops.StageLoadAndDryRunBigQuery(ctx, *project, *stageBucket, *bqDataset, nil)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR (BigQuery): %v\n", err)
		os.Exit(1)
	}
	outcomes = append(outcomes, bqRes...)

	if *jsonOut {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(outcomes)
	} else {
		fmt.Println("=== ACE Lab 07 — Cloud SQL, Named Firestore & BigQuery Cost Drill (Go) ===")
		for _, o := range outcomes {
			badge := "FAIL"
			if o.Passed {
				badge = "PASS"
			}
			fmt.Printf("[%s] %s: %s\n", badge, o.StepID, o.Detail)
		}
	}

	for _, o := range outcomes {
		if !o.Passed {
			os.Exit(1)
		}
	}
}
