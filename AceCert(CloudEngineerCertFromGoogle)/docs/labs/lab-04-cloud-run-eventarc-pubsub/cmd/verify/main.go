package main

import (
	"os"

	"ace-labs/internal/orphans"
	"ace-labs/internal/verifycommon"
	lab04 "ace-labs/lab-04-cloud-run-eventarc-pubsub"
)

func main() {
	os.Exit(verifycommon.ExecuteLabVerification(verifycommon.LabVerifierConfig{
		LabID:            lab04.LabID,
		LabTitle:         lab04.LabTitle,
		Screenshots:      lab04.Screenshots,
		OrphanAuditor:    orphans.AuditorBridge,
		RunLiveChecks:    lab04.RunLiveChecks,
		RunDestroyChecks: lab04.RunDestroyChecks,
	}, os.Args[1:]))
}
