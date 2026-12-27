package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"ace-labs/lab-01-iam-sa-impersonation/app/probe"
)

func main() {
	project := flag.String("project", "", "GCP Project ID")
	bucket := flag.String("bucket", "", "Lab 01 GCS bucket name")
	secret := flag.String("secret", "", "Lab 01 Secret Manager secret ID")
	readerSA := flag.String("reader-sa", "", "Email of reader-sa")
	writerSA := flag.String("writer-sa", "", "Email of writer-sa")
	jsonOut := flag.Bool("json", false, "Emit JSON probe results")
	flag.Parse()

	if *project == "" || *bucket == "" || *secret == "" || *readerSA == "" || *writerSA == "" {
		fmt.Fprintln(os.Stderr, "Usage: go run ./app/cmd/iam-probe --project <ID> --bucket <BUCKET> --secret <SECRET> --reader-sa <SA> --writer-sa <SA>")
		os.Exit(2)
	}

	outcomes := probe.RunProbes(context.Background(), *project, *bucket, *secret, *readerSA, *writerSA, nil)
	if *jsonOut {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(outcomes)
	} else {
		fmt.Println("=== ACE Lab 01 — Keyless Impersonation & Least-Privilege Probe (Go) ===")
		for _, item := range outcomes {
			badge := "FAIL"
			if item.Passed {
				badge = "PASS"
			}
			fmt.Printf("[%s] %s: %s\n", badge, item.ProbeID, item.Description)
			fmt.Printf("       Expected: %s | Actual HTTP: %d\n", item.Expected, item.ActualStatus)
			fmt.Printf("       Detail:   %s\n", item.Detail)
		}
	}

	for _, o := range outcomes {
		if !o.Passed {
			os.Exit(1)
		}
	}
}
