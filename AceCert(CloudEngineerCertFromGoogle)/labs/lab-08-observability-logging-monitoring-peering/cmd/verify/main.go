package main

import (
	"os"

	"ace-labs/internal/orphans"
	"ace-labs/internal/verifycommon"
	lab08 "ace-labs/lab-08-observability-logging-monitoring-peering"
)

func main() {
	os.Exit(verifycommon.ExecuteLabVerification(verifycommon.LabVerifierConfig{
		LabID:            lab08.LabID,
		LabTitle:         lab08.LabTitle,
		Screenshots:      lab08.Screenshots,
		OrphanAuditor:    orphans.AuditorBridge,
		RunLiveChecks:    lab08.RunLiveChecks,
		RunDestroyChecks: lab08.RunDestroyChecks,
	}, os.Args[1:]))
}
