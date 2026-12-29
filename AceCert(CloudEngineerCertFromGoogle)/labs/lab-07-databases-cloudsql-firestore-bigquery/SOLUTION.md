# Lab 07 — Solution Guide & ACE Exam Takeaways

> **Spoiler Warning:** Complete [`LAB.md`](./LAB.md) before reading below.

---

## Exact Operational & Dry-Run Commands

> **Prerequisite Shell Context:** Run from `labs/lab-07-databases-cloudsql-firestore-bigquery/` with `_shared/env.sh` sourced and `Step 1` Terraform outputs exported.

```bash
# Task A: Launch Cloud SQL Auth Proxy and seed Cloud SQL, named Firestore & BigQuery
cloud-sql-proxy "${SQL_CONN}" --port=5432 >/tmp/ace-sql-proxy.log 2>&1 &
SQL_PROXY_PID=$!
sleep 3
kill -0 "${SQL_PROXY_PID}" || { cat /tmp/ace-sql-proxy.log; false; }

../.venv/bin/python app/data_ops.py \
  --project "${PROJECT_ID}" \
  --sql-db "${SQL_DB}" \
  --sql-user "${SQL_USER}" \
  --sql-password "${SQL_PASS}" \
  --firestore-db "${FS_DB}" \
  --staging-bucket "${STAGE_BUCKET}" \
  --bq-dataset "${BQ_DATASET}"

kill "${SQL_PROXY_PID}" 2>/dev/null || true

# Task B: Create on-demand Cloud SQL backup, inspect ID, and restore
gcloud sql backups create \
  --project="${PROJECT_ID}" \
  --instance="${SQL_INST}" \
  --description="ACE Lab 07 on-demand backup"

BACKUP_ID="$(gcloud sql backups list --instance="${SQL_INST}" --project="${PROJECT_ID}" --filter='type=ON_DEMAND AND status=SUCCESSFUL' --limit=1 --format='value(id)')"
echo "Restoring backup ID: ${BACKUP_ID}"

gcloud sql backups restore "${BACKUP_ID}" \
  --project="${PROJECT_ID}" \
  --restore-instance="${SQL_INST}" \
  --quiet

# Task C: Compare BigQuery --dry_run bytes read ($0 cost, executes nothing!)
# 1. Anti-pattern: SELECT * + LIMIT 10 on unpartitioned table (scans 100% of bytes!)
bq query --dry_run --use_legacy_sql=false --project_id="${PROJECT_ID}" \
  "SELECT * FROM \`${PROJECT_ID}.${BQ_DATASET}.orders_unpartitioned\` LIMIT 10"

# 2. Partition pruning only (1 day out of 60, all columns)
bq query --dry_run --use_legacy_sql=false --project_id="${PROJECT_ID}" \
  "SELECT * FROM \`${PROJECT_ID}.${BQ_DATASET}.orders_partitioned\` WHERE event_date = '2026-12-01'"

# 3. Partition pruning + Column pruning (omits wide audit_notes column!)
bq query --dry_run --use_legacy_sql=false --project_id="${PROJECT_ID}" \
  "SELECT region, SUM(amount) AS total_sales FROM \`${PROJECT_ID}.${BQ_DATASET}.orders_partitioned\` WHERE event_date = '2026-12-01' GROUP BY region"

# 4. Execute with a hard billing guardrail (--maximum_bytes_billed) & inspect jobs
bq query --use_legacy_sql=false --maximum_bytes_billed=10485760 --project_id="${PROJECT_ID}" \
  "SELECT region, customer_tier, SUM(amount) AS sales FROM \`${PROJECT_ID}.${BQ_DATASET}.orders_partitioned\` WHERE event_date = '2026-12-01' GROUP BY region, customer_tier"

bq ls -j -n 10 --project_id="${PROJECT_ID}"

# Run automated verification
../.venv/bin/python verify.py
```

---

## High-Yield ACE Exam Takeaways

### 1. GCP Database & Analytics Decision Matrix (Section 2.2 — see [WrongAnswerLog.md](../../docs/artifacts/WrongAnswerLog.md))
| Exam Prompt Requirement | Pick This Service |
| --- | --- |
| Regional relational OLTP (MySQL, PostgreSQL, SQL Server) lift-and-shift / CRM / ERP | **Cloud SQL** *(HA = 2 zones in **1 region**; multi-region DR requires a **cross-region read replica**!)* |
| Demanding PostgreSQL OLTP + real-time analytics (**HTAP** built-in columnar engine, 99.99% SLA) | **AlloyDB for PostgreSQL** |
| **Relational SQL + ACID + horizontal write/read scale to petabytes / global multi-region (99.999% SLA)** | **Cloud Spanner** |
| Serverless document NoSQL for mobile/web/serverless apps (strong consistency; `nam5`/`eur3` multi-region) | **Firestore** *(Native mode for modern apps; Enterprise edition adds MongoDB compatibility)* |
| Petabyte **NoSQL wide-column**, single-digit-ms high-throughput streams (IoT, time-series, ad-tech, HBase) | **Cloud Bigtable** *(Admin CLI = `gcloud bigtable`; Data-plane read/write CLI = **`cbt`**!)* |
| Serverless enterprise SQL **data warehouse (OLAP)**, BI, ad-hoc analytics, built-in ML | **BigQuery** |
| Sub-millisecond in-memory caching / session store | **Memorystore for Valkey** *(or Redis/Redis Cluster; Note: **Memcached is deprecated** for new builds!)* |

### 2. BigQuery Cost Control & Operational Traps (Section 3.2 — see [WrongAnswerLog.md](../../docs/artifacts/WrongAnswerLog.md))
- **`bq query --dry_run`:** Always use `--dry_run` to estimate **bytes read/scanned** before executing an expensive on-demand query (then convert bytes read via the Pricing Calculator). **Never pick "bytes returned"** or running `SELECT COUNT(*)` / `LIMIT 10`!
- **`bq load` batch loads from GCS are FREE** (streaming inserts via Storage Write API bill per GB).
- **Restore behavior across DBs:** Cloud SQL can restore in-place over an existing instance; **AlloyDB, Spanner, Firestore, and Bigtable restores always create a NEW cluster/database/table**.
- **`INFORMATION_SCHEMA.JOBS_BY_PROJECT` is region-qualified:** Always prefix with `` `region-us.INFORMATION_SCHEMA.JOBS_BY_PROJECT` `` (or `region-us-central1`).

### 3. Messaging, Streaming & Fleet Operations (Sections 2.2 & 3.2)
- **Pub/Sub vs. Managed Service for Apache Kafka:** Pick **Pub/Sub** for serverless zero-ops GCP event fan-out ($0 at idle); pick **Managed Service for Apache Kafka** when migrating existing Kafka apps, Kafka Connect, explicit partition/offset replay, or multi-cloud Kafka protocol portability.
- **Dataflow `drain` vs. `cancel`:** Always choose **`drain`** to stop a streaming Apache Beam / Dataflow pipeline gracefully without dropping in-flight data (`cancel` terminates workers immediately and loses in-flight records).
- **Database Center:** Unified AI-assisted fleet dashboard across projects for multi-engine DB inventory, availability/backup health posture, Security Command Center & **NIST 800-53** compliance checks, and Gemini natural-language fleet queries.
