package dataops_test

import (
	"context"
	"strings"
	"testing"

	"ace-labs/lab-07-databases-cloudsql-firestore-bigquery/app/dataops"
)

type fakeWarehouse struct{}

func (fakeWarehouse) StageNDJSON(ctx context.Context, bucket, obj, payload string) error {
	lines := strings.Split(strings.TrimSpace(payload), "\n")
	if len(lines) != 60*25 {
		panic("unexpected NDJSON line count")
	}
	return nil
}

func (fakeWarehouse) BatchLoadFromGCS(ctx context.Context, ds, tbl, uri string) error {
	return nil
}

func (fakeWarehouse) DryRunBytes(ctx context.Context, sql string) (int64, error) {
	switch {
	case strings.Contains(sql, "orders_unpartitioned"):
		return 600_000, nil
	case strings.Contains(sql, "SELECT *"):
		return 10_000, nil
	default:
		return 1_500, nil
	}
}

func (fakeWarehouse) RunAggregateRowCount(ctx context.Context, sql string) (int, error) {
	return 3, nil
}

func TestCloudSQLFirestoreAndBigQueryDryRun(t *testing.T) {
	ctx := context.Background()

	sqlRes, err := dataops.SeedAndQueryCloudSQL(ctx, "127.0.0.1", 5432, "ace_orders", "ace_app", "pw", func(ctx context.Context, h string, p int, d, u, pw string) (int, float64, error) {
		return 2, 660.25, nil
	})
	if err != nil || !sqlRes.Passed {
		t.Fatalf("sqlRes failed: %+v, err=%v", sqlRes, err)
	}

	if _, err := dataops.SeedAndQueryFirestore(ctx, "p", "(default)", nil); err == nil {
		t.Fatalf("expected (default) Firestore DB guard error")
	}

	fsRes, err := dataops.SeedAndQueryFirestore(ctx, "p", "ace-lab-07-fs-123", func(ctx context.Context, p, db string) (int, error) {
		return 2, nil
	})
	if err != nil || !fsRes.Passed {
		t.Fatalf("fsRes failed: %+v, err=%v", fsRes, err)
	}

	bqResults, err := dataops.StageLoadAndDryRunBigQuery(ctx, "p", "ace-lab-07-stage-123", "ace_lab_07_123", fakeWarehouse{})
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range bqResults {
		if !r.Passed {
			t.Fatalf("bq step %s failed: %+v", r.StepID, r)
		}
	}
}
