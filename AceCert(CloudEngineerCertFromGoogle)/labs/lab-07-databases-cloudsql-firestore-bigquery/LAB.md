# Lab 07 — Cloud SQL PostgreSQL, Named Firestore Native DB & BigQuery Dry-Run Cost Control

> **HOURLY COST & COOLDOWN REMINDER:** Cloud SQL instances bill hourly while running and reserve their deleted instance name for up to 7 days (`random_id` in Terraform prevents naming collisions on re-runs). Always run `terraform destroy` in **Step 4** immediately after finishing!

- **ACE Exam Blueprint:** Section 2.2 (*Choosing between Cloud SQL, AlloyDB, Spanner, Firestore, Bigtable, BigQuery & loading data from Cloud Storage*), Section 3.2 (*Querying stores, Cloud SQL backup & restore, BigQuery dry-run cost estimation & job status, Database Center*)
- **Mode:** Deploy & Operate
- **Estimated Time:** 60 minutes (Cloud SQL provisioning takes ~6–10 minutes)
- **Estimated Ephemeral Cost:** `~$0.30–$0.50` (`db-f1-micro` for ~1 hour + free-tier Firestore/BigQuery/GCS — destroy promptly when finished)

---

## Architecture & Scenario

You are operating a three-tier polyglot data platform in Google Cloud:
1. **Relational OLTP — Cloud SQL for PostgreSQL (`ace-lab-07-pg-*`):** Stores normalized customer orders (`ace_orders`), accessed securely via the **Cloud SQL Auth Proxy** (encrypted IAM-authenticated tunnel on `127.0.0.1:5432`, zero `0.0.0.0/0` IP allowlists!) and protected with **on-demand backups + live restore**.
2. **Serverless Document NoSQL — Named Firestore Native DB (`ace-lab-07-fs-*`):** Stores real-time order status documents in a dedicated **named database** (`DELETE_PROTECTION_DISABLED` + `deletion_policy = "DELETE"` so `(default)` is never touched).
3. **Serverless OLAP Warehouse — BigQuery (`ace_lab_07_*`):** Ingests 60 days of NDJSON order events via **free batch load from GCS** into both an **unpartitioned** table (`orders_unpartitioned`) and a **DAY-partitioned + clustered** table (`orders_partitioned`) so you can measure exact bytes read and on-demand dollar costs using **`bq query --dry_run`**.

```text
                       `app/data_ops.py` (Python Client)
              +------------------------+------------------------+
              |                        |                        |
   Cloud SQL Auth Proxy         Firestore SDK            GCS + BigQuery SDK
   (`127.0.0.1:5432`)       (Named Native DB)         (Free Batch Load + Dry Run)
              |                        |                        |
              v                        v                        v
  +-----------------------+  +--------------------+  +---------------------------+
  | Cloud SQL PostgreSQL  |  | Firestore Native   |  | GCS Staging Bucket        |
  |  - db: ace_orders     |  |  ace-lab-07-fs-*   |  |  -> orders_events.ndjson  |
  |  - On-Demand Backup   |  |  collection:orders |  +-------------+-------------+
  |  - Live Restore Drill |  +--------------------+                | bq load (FREE)
  +-----------------------+                                        v
                                                     +---------------------------+
                                                     | BigQuery Dataset (US)     |
                                                     |  1) orders_unpartitioned  |
                                                     |  2) orders_partitioned    |
                                                     |     (DAY + Clustered)     |
                                                     +---------------------------+
```

---

## Prerequisites

Confirm `cloud-sql-proxy` is installed (from [`00-setup.md`](../00-setup.md)):

```bash
cloud-sql-proxy --version

cd "$(git rev-parse --show-toplevel)/AceCert(CloudEngineerCertFromGoogle)/labs"
source _shared/env.sh
cd "${LABS_DIR}/lab-07-databases-cloudsql-firestore-bigquery"
```

---

## Step 1 — Deploy Cloud SQL, Named Firestore, GCS & BigQuery

```bash
cd terraform
terraform init
terraform apply
```

Export outputs into shell variables:

```bash
export SQL_INST="$(terraform output -raw sql_instance_name)"
export SQL_CONN="$(terraform output -raw sql_connection_name)"
export SQL_DB="$(terraform output -raw sql_database_name)"
export SQL_USER="$(terraform output -raw sql_user)"
export SQL_PASS="$(terraform output -raw sql_password)"
export FS_DB="$(terraform output -raw firestore_database_id)"
export STAGE_BUCKET="$(terraform output -raw staging_bucket_name)"
export BQ_DATASET="$(terraform output -raw bigquery_dataset_id)"
cd ..
```

---

## Step 2 — Multi-Store Operational & Cost Drills

### Task A: Seed & Query All Three Data Stores via `app/data_ops.py`
1. Start the **Cloud SQL Auth Proxy** in the background binding `127.0.0.1:5432` to `${SQL_CONN}`, and verify it stays alive:
   ```bash
   cloud-sql-proxy "${SQL_CONN}" --port=5432 >/tmp/ace-sql-proxy.log 2>&1 &
   SQL_PROXY_PID=$!
   sleep 3
   kill -0 "${SQL_PROXY_PID}" || { cat /tmp/ace-sql-proxy.log; false; }
   ```
   *(Note: If you choose not to install `cloud-sql-proxy`, pass `--skip-sql` to `data_ops.py` and connect interactively via `gcloud sql connect "${SQL_INST}" --user="${SQL_USER}" --database="${SQL_DB}"` instead!)*
2. Run [`app/data_ops.py`](./app/data_ops.py) to seed Cloud SQL, seed the named Firestore Native database, batch-load 1,500 NDJSON events from GCS into BigQuery, and run programmatic BigQuery dry-run cost comparisons:
   ```bash
   ../.venv/bin/python app/data_ops.py \
     --project "${PROJECT_ID}" \
     --sql-db "${SQL_DB}" \
     --sql-user "${SQL_USER}" \
     --sql-password "${SQL_PASS}" \
     --firestore-db "${FS_DB}" \
     --staging-bucket "${STAGE_BUCKET}" \
     --bq-dataset "${BQ_DATASET}"

   kill "${SQL_PROXY_PID}" 2>/dev/null || true
   ```

### Task B: Create an On-Demand Cloud SQL Backup & Perform a Restore Check
1. Trigger an **on-demand backup** of `${SQL_INST}`.
2. List backups on `${SQL_INST}` to capture the new `ON_DEMAND` backup `ID`.
3. Execute an in-place restore check restoring that backup `ID` onto `${SQL_INST}` to build muscle memory for Cloud SQL recovery.

### Task C: Execute `bq query --dry_run` Cost Estimation Drills
Run **`bq query --dry_run --use_legacy_sql=false`** from your terminal against **three** SQL variations and compare the reported bytes processed (`$6.25 per TiB` on-demand):
1. **Anti-pattern (`SELECT *` + `LIMIT 10` on `orders_unpartitioned`):** Observe that `LIMIT 10` still scans **100% of the table**!
2. **Partition pruning (`WHERE event_date = '2026-12-01'` on `orders_partitioned` with `SELECT *`):** Observe ~60× reduction in bytes read.
3. **Partition pruning + Column pruning (`SELECT region, SUM(amount)` on `orders_partitioned` where `event_date = '2026-12-01'`):** Observe omitting `audit_notes` slashes scanned bytes by another ~85%!
4. Also inspect your recent BigQuery load and query job statuses using `bq ls -j -n 10`.

> **macOS `zsh` Backtick Tip:** Because `PROJECT_ID` contains hyphens, BigQuery Standard SQL requires backticks around `` `project.dataset.table` ``. Inside double-quoted `bq query "..."` strings, always escape backticks as `` \` `` so `zsh` does not treat `` `...` `` as shell command substitution!

---

## Progressive Hints (No Spoilers)

<details>
<summary>Hint 1 — Task B: Cloud SQL on-demand backup & restore subcommands</summary>

Check `gcloud sql backups --help` (`create`, `list`, and `restore`, noting `--restore-instance`). Also remember the ACE CLI trap: `gcloud sql connect` does **NOT** accept `--region`!
</details>

<details>
<summary>Hint 2 — Task C: Estimating BigQuery on-demand cost before running a query</summary>

Pass `--dry_run --use_legacy_sql=false` to `bq query`. Remember the classic ACE exam trap: BigQuery on-demand pricing charges strictly by **bytes read/scanned** (never "bytes returned" or `SELECT COUNT(*)` row count!), and `--dry_run` executes nothing ($0 cost) to report exact bytes read for the Google Cloud Pricing Calculator.
</details>

---

## Step 3 — Automated Verification & Evidence Receipt

```bash
../.venv/bin/python verify.py
```

### Optional Console Screenshot Checklist
1. `evidence/01-cloudsql-on-demand-backup.png` — **SQL → `ace-lab-07-pg-*` → Backups** showing your `On-demand` backup (`Successful`).
2. `evidence/02-bigquery-partitioned-dryrun.png` — **BigQuery → SQL workspace** showing the green dry-run validator bytes estimate on `orders_partitioned`.

---

## Step 4 — Cost-Safe Teardown & Orphan Audit

```bash
cd terraform
terraform destroy
cd ..

../.venv/bin/python verify.py --destroy-check
../.venv/bin/python ../_shared/audit_orphans.py
```

Review **[`SOLUTION.md`](./SOLUTION.md)** for exact commands and **ACE Exam Takeaways** covering the full GCP Database Selection Matrix (`Cloud SQL` vs. `AlloyDB` vs. `Spanner` vs. `Firestore` vs. `Bigtable` vs. `BigQuery` vs. `Memorystore Valkey`), `Pub/Sub` vs. `Managed Service for Apache Kafka`, Dataflow `drain` vs. `cancel`, and **Database Center**.
