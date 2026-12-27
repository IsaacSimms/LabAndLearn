package main

import (
	"os"

	"ace-labs/internal/orphans"
	"ace-labs/internal/verifycommon"
	lab01 "ace-labs/lab-01-iam-sa-impersonation"
)

func main() {
	os.Exit(verifycommon.ExecuteLabVerification(verifycommon.LabVerifierConfig{
		LabID:            lab01.LabID,
		LabTitle:         lab01.LabTitle,
		Screenshots:      lab01.Screenshots,
		OrphanAuditor:    orphans.AuditorBridge,
		RunLiveChecks:    lab01.BuildLiveChecks(nil),
		RunDestroyChecks: lab01.RunDestroyChecks,
	}, os.Args[1:]))
}
