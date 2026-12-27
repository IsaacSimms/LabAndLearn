package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"ace-labs/lab-06-storage-gcs-kms-lifecycle/app/gcsops"
)

func main() {
	project := flag.String("project", "", "GCP Project ID")
	bucket := flag.String("bucket", "", "Lab 06 GCS bucket name")
	signerSA := flag.String("signer-sa", "", "Email of signer-sa for keyless V4 Signed URL")
	jsonOut := flag.Bool("json", false, "Emit JSON output")
	flag.Parse()

	if *project == "" || *bucket == "" || *signerSA == "" {
		fmt.Fprintln(os.Stderr, "Usage: go run ./app/cmd/gcs-ops --project <ID> --bucket <BUCKET> --signer-sa <SA_EMAIL>")
		os.Exit(2)
	}

	outcomes, err := gcsops.RunStorageDrill(context.Background(), *project, *bucket, *signerSA, nil, nil)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)
		os.Exit(1)
	}

	if *jsonOut {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(outcomes)
	} else {
		fmt.Println("=== ACE Lab 06 — Dual-Region CMEK, V4 Signed URL & Version Restore Drill (Go) ===")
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
