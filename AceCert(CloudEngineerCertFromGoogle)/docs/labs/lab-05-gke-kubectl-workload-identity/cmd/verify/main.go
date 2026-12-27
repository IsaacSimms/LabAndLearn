package main

import (
	"os"

	"ace-labs/internal/orphans"
	"ace-labs/internal/verifycommon"
	lab05 "ace-labs/lab-05-gke-kubectl-workload-identity"
)

func main() {
	os.Exit(verifycommon.ExecuteLabVerification(verifycommon.LabVerifierConfig{
		LabID:            lab05.LabID,
		LabTitle:         lab05.LabTitle,
		Screenshots:      lab05.Screenshots,
		OrphanAuditor:    orphans.AuditorBridge,
		RunLiveChecks:    lab05.RunLiveChecks,
		RunDestroyChecks: lab05.RunDestroyChecks,
	}, os.Args[1:]))
}
