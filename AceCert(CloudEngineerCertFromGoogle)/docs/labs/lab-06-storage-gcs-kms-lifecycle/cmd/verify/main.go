package main

import (
	"os"

	"ace-labs/internal/orphans"
	"ace-labs/internal/verifycommon"
	lab06 "ace-labs/lab-06-storage-gcs-kms-lifecycle"
)

func main() {
	os.Exit(verifycommon.ExecuteLabVerification(verifycommon.LabVerifierConfig{
		LabID:            lab06.LabID,
		LabTitle:         lab06.LabTitle,
		Screenshots:      lab06.Screenshots,
		OrphanAuditor:    orphans.AuditorBridge,
		RunLiveChecks:    lab06.RunLiveChecks,
		RunDestroyChecks: lab06.RunDestroyChecks,
	}, os.Args[1:]))
}
