#!/usr/bin/env python3
"""Multi-store data operations client across Cloud SQL (Postgres), Firestore & BigQuery."""

from __future__ import annotations

import argparse
from dataclasses import asdict, dataclass
from datetime import date, timedelta
import json
from typing import Any, Callable, Sequence

from google.cloud import bigquery, firestore, storage
import pg8000.dbapi

ON_DEMAND_USD_PER_TIB = 6.25
BYTES_PER_TIB = float(1024**4)


@dataclass
class StoreResult:
    step_id: str
    passed: bool
    detail: str


def estimate_on_demand_cost_usd(bytes_processed: int) -> float:
    return (max(bytes_processed, 0) / BYTES_PER_TIB) * ON_DEMAND_USD_PER_TIB


def build_ndjson_events(base_date: date | None = None, days: int = 60, per_day: int = 25) -> tuple[str, str]:
    anchor = base_date or date(2026, 12, 1)
    regions = ("us-central1", "us-east1", "europe-west1")
    tiers = ("enterprise", "growth", "starter")
    padding = "audit-payload-" + ("x" * 220)
    lines: list[str] = []
    idx = 0
    for day_offset in range(days):
        ev_date = (anchor - timedelta(days=day_offset)).isoformat()
        for slot in range(per_day):
            idx += 1
            lines.append(json.dumps({
                "event_id": f"EVT-{idx:05d}",
                "event_date": ev_date,
                "region": regions[idx % len(regions)],
                "customer_tier": tiers[slot % len(tiers)],
                "amount": round(19.50 + ((idx % 17) * 7.25), 2),
                "audit_notes": f"{padding}-{idx}",
            }))
    return "\n".join(lines) + "\n", anchor.isoformat()


def seed_and_query_cloudsql(*, host: str, port: int, database: str, user: str, password: str, connect_fn: Callable[..., Any] = pg8000.dbapi.connect) -> StoreResult:
    conn = connect_fn(host=host, port=port, database=database, user=user, password=password, timeout=15)
    try:
        cur = conn.cursor()
        cur.execute("CREATE TABLE IF NOT EXISTS customer_orders (order_id VARCHAR(32) PRIMARY KEY, customer_tier VARCHAR(32) NOT NULL, amount NUMERIC(10, 2) NOT NULL)")
        for oid, tier, amt in [("ORD-SQL-01", "enterprise", 250.00), ("ORD-SQL-02", "growth", 95.50), ("ORD-SQL-03", "enterprise", 410.25)]:
            cur.execute("INSERT INTO customer_orders (order_id, customer_tier, amount) VALUES (%s, %s, %s) ON CONFLICT (order_id) DO UPDATE SET amount = EXCLUDED.amount", (oid, tier, amt))
        conn.commit()
        cur.execute("SELECT COUNT(*), COALESCE(SUM(amount), 0) FROM customer_orders WHERE customer_tier = %s", ("enterprise",))
        row = cur.fetchone()
        return StoreResult("cloudsql-postgres", int(row[0]) >= 2 and float(row[1]) >= 660.0, f"enterprise={row[0]}")
    finally:
        conn.close()


def seed_and_query_firestore(*, project_id: str, database_id: str, fs_client: Any = None) -> StoreResult:
    if database_id == "(default)":
        raise ValueError("Refusing to mutate `(default)` Firestore database.")
    client = fs_client or firestore.Client(project=project_id, database=database_id)
    col = client.collection("orders")
    for doc_id, body in [
        ("ORD-FS-01", {"order_id": "ORD-FS-01", "region": "us-central1", "status": "CONFIRMED", "amount": 120.0}),
        ("ORD-FS-02", {"order_id": "ORD-FS-02", "region": "us-east1", "status": "CONFIRMED", "amount": 85.0}),
        ("ORD-FS-03", {"order_id": "ORD-FS-03", "region": "us-central1", "status": "PENDING", "amount": 42.0}),
    ]:
        col.document(doc_id).set(body)
    confirmed = list(col.where("status", "==", "CONFIRMED").stream())
    return StoreResult("firestore-named-db", len(confirmed) >= 2, f"confirmed={len(confirmed)}")


def stage_load_and_dryrun_bigquery(*, project_id: str, staging_bucket: str, dataset_id: str, storage_client: Any = None, bq_client: Any = None) -> list[StoreResult]:
    s_client = storage_client or storage.Client(project=project_id)
    b_client = bq_client or bigquery.Client(project=project_id)
    ndjson_payload, target_day = build_ndjson_events()
    gcs_uri = f"gs://{staging_bucket}/staging/orders_events.ndjson"
    s_client.bucket(staging_bucket).blob("staging/orders_events.ndjson").upload_from_string(ndjson_payload, content_type="application/x-ndjson")

    load_cfg = bigquery.LoadJobConfig(source_format=bigquery.SourceFormat.NEWLINE_DELIMITED_JSON, write_disposition=bigquery.WriteDisposition.WRITE_TRUNCATE)
    for tbl in ("orders_partitioned", "orders_unpartitioned"):
        b_client.load_table_from_uri(gcs_uri, f"{project_id}.{dataset_id}.{tbl}", job_config=load_cfg).result(timeout=120)

    def _dry_run(sql: str) -> int:
        return int(b_client.query(sql, job_config=bigquery.QueryJobConfig(dry_run=True, use_query_cache=False)).total_bytes_processed or 0)

    q1 = f"SELECT * FROM `{project_id}.{dataset_id}.orders_unpartitioned` WHERE event_date = '{target_day}'"
    q2 = f"SELECT * FROM `{project_id}.{dataset_id}.orders_partitioned` WHERE event_date = '{target_day}'"
    q3 = f"SELECT region, SUM(amount) AS total_sales FROM `{project_id}.{dataset_id}.orders_partitioned` WHERE event_date = '{target_day}' GROUP BY region"
    b1, b2, b3 = _dry_run(q1), _dry_run(q2), _dry_run(q3)
    live_rows = list(b_client.query(q3).result(timeout=60))
    return [
        StoreResult("gcs-to-bigquery-batch-load", True, gcs_uri),
        StoreResult("bigquery-dry-run-cost-comparison", b1 > b2 > b3 > 0, f"{b1} -> {b2} -> {b3}"),
        StoreResult("bigquery-live-aggregate", len(live_rows) >= 1, f"groups={len(live_rows)}"),
    ]


def main(argv: Sequence[str] | None = None) -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--project", required=True)
    parser.add_argument("--sql-host", default="127.0.0.1")
    parser.add_argument("--sql-port", type=int, default=5432)
    parser.add_argument("--sql-db", default="ace_orders")
    parser.add_argument("--sql-user", default="ace_app")
    parser.add_argument("--sql-password", required=True)
    parser.add_argument("--firestore-db", required=True)
    parser.add_argument("--staging-bucket", required=True)
    parser.add_argument("--bq-dataset", required=True)
    parser.add_argument("--skip-sql", action="store_true")
    parser.add_argument("--json", action="store_true")
    args = parser.parse_args(argv)

    outcomes: list[StoreResult] = []
    if not args.skip_sql:
        outcomes.append(seed_and_query_cloudsql(host=args.sql_host, port=args.sql_port, database=args.sql_db, user=args.sql_user, password=args.sql_password))
    outcomes.append(seed_and_query_firestore(project_id=args.project, database_id=args.firestore_db))
    outcomes.extend(stage_load_and_dryrun_bigquery(project_id=args.project, staging_bucket=args.staging_bucket, dataset_id=args.bq_dataset))
    if args.json:
        print(json.dumps([asdict(o) for o in outcomes], indent=2))
    else:
        for item in outcomes:
            print(f"[{'PASS' if item.passed else 'FAIL'}] {item.step_id}: {item.detail}")
    return 0 if all(o.passed for o in outcomes) else 1


if __name__ == "__main__":
    raise SystemExit(main())
