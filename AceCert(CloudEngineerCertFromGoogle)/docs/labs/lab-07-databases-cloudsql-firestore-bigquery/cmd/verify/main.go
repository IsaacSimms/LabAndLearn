package main

import (
	"os"

	"ace-labs/internal/orphans"
	"ace-labs/internal/verifycommon"
	lab07 "ace-labs/lab-07-databases-cloudsql-firestore-bigquery"
)

func main() {
	os.Exit(verifycommon.ExecuteLabVerification(verifycommon.LabVerifierConfig{
		LabID:            lab07.LabID,
		LabTitle:         lab07.LabTitle,
		Screenshots:      lab07.Screenshots,
		OrphanAuditor:    orphans.AuditorBridge,
		RunLiveChecks:    lab07.RunLiveChecks,
		RunDestroyChecks: lab07.RunDestroyChecks,
	}, os.Args[1:]))
}
