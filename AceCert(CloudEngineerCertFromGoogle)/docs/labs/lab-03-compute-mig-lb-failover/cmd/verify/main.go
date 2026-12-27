package main

import (
	"os"

	"ace-labs/internal/orphans"
	"ace-labs/internal/verifycommon"
	lab03 "ace-labs/lab-03-compute-mig-lb-failover"
)

func main() {
	os.Exit(verifycommon.ExecuteLabVerification(verifycommon.LabVerifierConfig{
		LabID:            lab03.LabID,
		LabTitle:         lab03.LabTitle,
		Screenshots:      lab03.Screenshots,
		OrphanAuditor:    orphans.AuditorBridge,
		RunLiveChecks:    lab03.RunLiveChecks,
		RunDestroyChecks: lab03.RunDestroyChecks,
	}, os.Args[1:]))
}
