package main

import (
	"os"

	"ace-labs/internal/orphans"
	"ace-labs/internal/verifycommon"
	lab02 "ace-labs/lab-02-vpc-firewalls-nat-iap"
)

func main() {
	os.Exit(verifycommon.ExecuteLabVerification(verifycommon.LabVerifierConfig{
		LabID:            lab02.LabID,
		LabTitle:         lab02.LabTitle,
		Screenshots:      lab02.Screenshots,
		OrphanAuditor:    orphans.AuditorBridge,
		RunLiveChecks:    lab02.RunLiveChecks,
		RunDestroyChecks: lab02.RunDestroyChecks,
	}, os.Args[1:]))
}
