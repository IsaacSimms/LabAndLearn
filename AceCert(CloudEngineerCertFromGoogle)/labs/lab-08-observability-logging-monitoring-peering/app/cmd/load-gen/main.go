package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"ace-labs/lab-08-observability-logging-monitoring-peering/app/loadgen"
)

func mintIdentityToken() (string, error) {
	out, err := exec.Command("gcloud", "auth", "print-identity-token").Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func main() {
	urlFlag := flag.String("url", "", "Cloud Run HTTPS base URL of traced-api")
	normalCount := flag.Int("normal-count", 4, "Traced 200 requests to send")
	errorCount := flag.Int("error-count", 5, "Injected 500 error requests to send")
	delayMS := flag.Int("delay-ms", 200, "Simulated downstream span latency in ms")
	idToken := flag.String("id-token", "", "Optional bearer ID token")
	jsonOut := flag.Bool("json", false, "Emit JSON summary")
	flag.Parse()

	if *urlFlag == "" {
		fmt.Fprintln(os.Stderr, "Usage: go run ./app/cmd/load-gen --url <TRACED_API_URL>")
		os.Exit(2)
	}

	tok := strings.TrimSpace(*idToken)
	if tok == "" {
		var err error
		tok, err = mintIdentityToken()
		if err != nil {
			fmt.Fprintf(os.Stderr, "ERROR minting identity token: %v\n", err)
			os.Exit(1)
		}
	}

	sum := loadgen.GenerateTraffic(*urlFlag, tok, *normalCount, *errorCount, *delayMS, nil)
	if *jsonOut {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(sum)
	} else {
		fmt.Println("=== ACE Lab 08 — Trace & Error-Injection Traffic Summary (Go) ===")
		fmt.Printf("  200 OK traced requests:    %d/%d\n", sum.OKRequests, *normalCount)
		fmt.Printf("  500 ERROR injected logs:   %d/%d\n", sum.ErrorRequests, *errorCount)
		limit := 3
		if len(sum.TraceIDs) < limit {
			limit = len(sum.TraceIDs)
		}
		fmt.Printf("  Sample Cloud Trace IDs:    %s\n", strings.Join(sum.TraceIDs[:limit], ", "))
	}

	if sum.OKRequests != *normalCount || sum.ErrorRequests != *errorCount {
		os.Exit(1)
	}
}
