package dataops

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"cloud.google.com/go/bigquery"
	"cloud.google.com/go/firestore"
	"cloud.google.com/go/storage"
	"github.com/jackc/pgx/v5"
	"google.golang.org/api/iterator"
)

const (
	OnDemandUSDPerTiB = 6.25
	BytesPerTiB       = float64(1 << 40)
)

type StoreResult struct {
	StepID string `json:"step_id"`
	Passed bool   `json:"passed"`
	Detail string `json:"detail"`
}

func EstimateOnDemandCostUSD(bytesProcessed int64) float64 {
	if bytesProcessed <= 0 {
		return 0
	}
	return (float64(bytesProcessed) / BytesPerTiB) * OnDemandUSDPerTiB
}

func BuildNDJSONEvents(days, perDay int) (string, string) {
	if days <= 0 {
		days = 60
	}
	if perDay <= 0 {
		perDay = 25
	}
	anchor := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	regions := []string{"us-central1", "us-east1", "europe-west1"}
	tiers := []string{"enterprise", "growth", "starter"}
	padding := "audit-payload-" + strings.Repeat("x", 220)

	var b strings.Builder
	idx := 0
	for d := 0; d < days; d++ {
		evDate := anchor.AddDate(0, 0, -d).Format("2006-01-02")
		for s := 0; s < perDay; s++ {
			idx++
			rec := map[string]any{
				"event_id":      fmt.Sprintf("EVT-%05d", idx),
				"event_date":    evDate,
				"region":        regions[idx%len(regions)],
				"customer_tier": tiers[s%len(tiers)],
				"amount":        19.50 + float64(idx%17)*7.25,
				"audit_notes":   fmt.Sprintf("%s-%d", padding, idx),
			}
			raw, _ := json.Marshal(rec)
			b.Write(raw)
			b.WriteByte('\n')
		}
	}
	return b.String(), anchor.Format("2006-01-02")
}

type SQLBackend func(ctx context.Context, host string, port int, db, user, password string) (entCount int, entTotal float64, err error)

func DefaultPGXBackend(ctx context.Context, host string, port int, db, user, password string) (int, float64, error) {
	u := &url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(user, password),
		Host:     fmt.Sprintf("%s:%d", host, port),
		Path:     "/" + db,
		RawQuery: "sslmode=disable",
	}
	conn, err := pgx.Connect(ctx, u.String())
	if err != nil {
		return 0, 0, err
	}
	defer conn.Close(ctx)

	if _, err := conn.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS customer_orders (
			order_id VARCHAR(32) PRIMARY KEY,
			customer_tier VARCHAR(32) NOT NULL,
			amount DOUBLE PRECISION NOT NULL
		)`); err != nil {
		return 0, 0, err
	}

	rows := []struct {
		id   string
		tier string
		amt  float64
	}{
		{"ORD-SQL-01", "enterprise", 250.00},
		{"ORD-SQL-02", "growth", 95.50},
		{"ORD-SQL-03", "enterprise", 410.25},
	}
	for _, r := range rows {
		if _, err := conn.Exec(ctx, `
			INSERT INTO customer_orders (order_id, customer_tier, amount)
			VALUES ($1, $2, $3)
			ON CONFLICT (order_id) DO UPDATE SET amount = EXCLUDED.amount`,
			r.id, r.tier, r.amt,
		); err != nil {
			return 0, 0, err
		}
	}

	var count int
	var sum float64
	if err := conn.QueryRow(ctx, `SELECT COUNT(*), COALESCE(SUM(amount), 0) FROM customer_orders WHERE customer_tier = $1`, "enterprise").Scan(&count, &sum); err != nil {
		return 0, 0, err
	}
	return count, sum, nil
}

func SeedAndQueryCloudSQL(ctx context.Context, host string, port int, db, user, password string, backend SQLBackend) (StoreResult, error) {
	if backend == nil {
		backend = DefaultPGXBackend
	}
	count, sum, err := backend(ctx, host, port, db, user, password)
	if err != nil {
		return StoreResult{}, err
	}
	return StoreResult{
		StepID: "cloudsql-postgres",
		Passed: count >= 2 && sum >= 660.0,
		Detail: fmt.Sprintf("Seeded PostgreSQL table customer_orders; enterprise orders=%d, sum=$%.2f", count, sum),
	}, nil
}

type FirestoreBackend func(ctx context.Context, projectID, databaseID string) (int, error)

func DefaultFirestoreBackend(ctx context.Context, projectID, databaseID string) (int, error) {
	client, err := firestore.NewClientWithDatabase(ctx, projectID, databaseID)
	if err != nil {
		return 0, err
	}
	defer client.Close()

	col := client.Collection("orders")
	docs := []struct {
		id   string
		body map[string]any
	}{
		{"ORD-FS-01", map[string]any{"order_id": "ORD-FS-01", "region": "us-central1", "status": "CONFIRMED", "amount": 120.0}},
		{"ORD-FS-02", map[string]any{"order_id": "ORD-FS-02", "region": "us-east1", "status": "CONFIRMED", "amount": 85.0}},
		{"ORD-FS-03", map[string]any{"order_id": "ORD-FS-03", "region": "us-central1", "status": "PENDING", "amount": 42.0}},
	}
	for _, d := range docs {
		if _, err := col.Doc(d.id).Set(ctx, d.body); err != nil {
			return 0, err
		}
	}
	it := col.Where("status", "==", "CONFIRMED").Documents(ctx)
	defer it.Stop()
	confirmed := 0
	for {
		_, err := it.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return 0, err
		}
		confirmed++
	}
	return confirmed, nil
}

func SeedAndQueryFirestore(ctx context.Context, projectID, databaseID string, backend FirestoreBackend) (StoreResult, error) {
	if strings.TrimSpace(databaseID) == "(default)" {
		return StoreResult{}, errors.New("refusing to mutate `(default)` Firestore database; pass the named lab database ID")
	}
	if backend == nil {
		backend = DefaultFirestoreBackend
	}
	confirmed, err := backend(ctx, projectID, databaseID)
	if err != nil {
		return StoreResult{}, err
	}
	return StoreResult{
		StepID: "firestore-named-db",
		Passed: confirmed >= 2,
		Detail: fmt.Sprintf("Seeded named Firestore DB '%s' -> queried %d CONFIRMED order document(s)", databaseID, confirmed),
	}, nil
}

type WarehouseBackend interface {
	StageNDJSON(ctx context.Context, bucketName, objectName, payload string) error
	BatchLoadFromGCS(ctx context.Context, datasetID, tableID, gcsURI string) error
	DryRunBytes(ctx context.Context, sql string) (int64, error)
	RunAggregateRowCount(ctx context.Context, sql string) (int, error)
}

type GCPWarehouseBackend struct {
	ProjectID string
}

func (g GCPWarehouseBackend) StageNDJSON(ctx context.Context, bucketName, objectName, payload string) error {
	sClient, err := storage.NewClient(ctx)
	if err != nil {
		return err
	}
	defer sClient.Close()

	w := sClient.Bucket(bucketName).Object(objectName).NewWriter(ctx)
	w.ContentType = "application/x-ndjson"
	if _, err := w.Write([]byte(payload)); err != nil {
		_ = w.Close()
		return err
	}
	return w.Close()
}

func (g GCPWarehouseBackend) BatchLoadFromGCS(ctx context.Context, datasetID, tableID, gcsURI string) error {
	bClient, err := bigquery.NewClient(ctx, g.ProjectID)
	if err != nil {
		return err
	}
	defer bClient.Close()

	gcsRef := bigquery.NewGCSReference(gcsURI)
	gcsRef.SourceFormat = bigquery.JSON
	loader := bClient.Dataset(datasetID).Table(tableID).LoaderFrom(gcsRef)
	loader.WriteDisposition = bigquery.WriteTruncate
	job, err := loader.Run(ctx)
	if err != nil {
		return err
	}
	status, err := job.Wait(ctx)
	if err != nil {
		return err
	}
	return status.Err()
}

func (g GCPWarehouseBackend) DryRunBytes(ctx context.Context, sql string) (int64, error) {
	bClient, err := bigquery.NewClient(ctx, g.ProjectID)
	if err != nil {
		return 0, err
	}
	defer bClient.Close()

	q := bClient.Query(sql)
	q.DryRun = true
	q.DisableQueryCache = true
	job, err := q.Run(ctx)
	if err != nil {
		return 0, err
	}
	return job.LastStatus().Statistics.TotalBytesProcessed, nil
}

func (g GCPWarehouseBackend) RunAggregateRowCount(ctx context.Context, sql string) (int, error) {
	bClient, err := bigquery.NewClient(ctx, g.ProjectID)
	if err != nil {
		return 0, err
	}
	defer bClient.Close()

	it, err := bClient.Query(sql).Read(ctx)
	if err != nil {
		return 0, err
	}
	rows := 0
	for {
		var row []bigquery.Value
		err := it.Next(&row)
		if err == iterator.Done {
			break
		}
		if err != nil {
			return 0, err
		}
		rows++
	}
	return rows, nil
}

func StageLoadAndDryRunBigQuery(ctx context.Context, projectID, stagingBucket, datasetID string, backend WarehouseBackend) ([]StoreResult, error) {
	if backend == nil {
		backend = GCPWarehouseBackend{ProjectID: projectID}
	}

	payload, targetDay := BuildNDJSONEvents(60, 25)
	objPath := "staging/orders_events.ndjson"
	gcsURI := fmt.Sprintf("gs://%s/%s", stagingBucket, objPath)
	if err := backend.StageNDJSON(ctx, stagingBucket, objPath, payload); err != nil {
		return nil, err
	}
	for _, tbl := range []string{"orders_partitioned", "orders_unpartitioned"} {
		if err := backend.BatchLoadFromGCS(ctx, datasetID, tbl, gcsURI); err != nil {
			return nil, err
		}
	}

	qUnpart := fmt.Sprintf("SELECT * FROM `%s.%s.orders_unpartitioned` WHERE event_date = '%s'", projectID, datasetID, targetDay)
	qPartStar := fmt.Sprintf("SELECT * FROM `%s.%s.orders_partitioned` WHERE event_date = '%s'", projectID, datasetID, targetDay)
	qPartCols := fmt.Sprintf("SELECT region, SUM(amount) AS total_sales FROM `%s.%s.orders_partitioned` WHERE event_date = '%s' GROUP BY region", projectID, datasetID, targetDay)

	bUnpart, err := backend.DryRunBytes(ctx, qUnpart)
	if err != nil {
		return nil, err
	}
	bPartStar, err := backend.DryRunBytes(ctx, qPartStar)
	if err != nil {
		return nil, err
	}
	bPartCols, err := backend.DryRunBytes(ctx, qPartCols)
	if err != nil {
		return nil, err
	}

	liveGroups, err := backend.RunAggregateRowCount(ctx, qPartCols)
	if err != nil {
		return nil, err
	}

	pruningOK := bUnpart > bPartStar && bPartStar > bPartCols && bPartCols > 0
	return []StoreResult{
		{
			StepID: "gcs-to-bigquery-batch-load",
			Passed: true,
			Detail: fmt.Sprintf("Staged %s and completed free batch load into orders_partitioned & orders_unpartitioned", gcsURI),
		},
		{
			StepID: "bigquery-dry-run-cost-comparison",
			Passed: pruningOK,
			Detail: fmt.Sprintf(
				"Dry-run bytes scanned: unpartitioned SELECT *=%d B ($%.8f) -> partitioned SELECT *=%d B -> partitioned + column-pruned=%d B ($%.8f)",
				bUnpart, EstimateOnDemandCostUSD(bUnpart), bPartStar, bPartCols, EstimateOnDemandCostUSD(bPartCols),
			),
		},
		{
			StepID: "bigquery-live-aggregate",
			Passed: liveGroups >= 1,
			Detail: fmt.Sprintf("Executed pruned BigQuery aggregate across %d region group(s) on %s", liveGroups, targetDay),
		},
	}, nil
}
