# Lab 08 — Solution Guide & ACE Exam Takeaways

> **Spoiler Warning:** Complete [`LAB.md`](./LAB.md) before reading below.

---

## Exact Fix & Operational Commands

> **Prerequisite Shell Context:** Run from `docs/labs/lab-08-observability-logging-monitoring-peering/` with `_shared/env.sh` sourced and `Step 1` Terraform outputs exported.

```bash
# Task A: Complete the reciprocal VPC Network Peering leg on vpc-beta -> vpc-alpha
gcloud compute networks peerings create ace-lab-08-beta-to-alpha \
  --project="${PROJECT_ID}" \
  --network="${VPC_BETA}" \
  --peer-network="${VPC_ALPHA}" \
  --export-custom-routes \
  --import-custom-routes

# Confirm ACTIVE peering + Ops Agent status + cross-VPC private HTTP from ops-vm -> peer-vm
gcloud compute networks peerings list --network="${VPC_ALPHA}" --project="${PROJECT_ID}"
gcloud compute ssh "${OPS_VM}" \
  --project="${PROJECT_ID}" \
  --zone="${ZONE}" \
  --tunnel-through-iap \
  --command="systemctl is-active google-cloud-ops-agent && curl -sS http://${PEER_IP}:8080/ping"

# Task B: Build & deploy traced-api remotely via Cloud Build (zero local Docker)
gcloud builds submit ./app/traced_api \
  --project="${PROJECT_ID}" \
  --tag="${AR_PREFIX}/traced-api:v1"

gcloud run deploy "${TRACED_SVC}" \
  --project="${PROJECT_ID}" \
  --region="${REGION}" \
  --image="${AR_PREFIX}/traced-api:v1" \
  --set-env-vars="PROJECT_ID=${PROJECT_ID}" \
  --no-allow-unauthenticated

# Task C: Generate traced latency requests & error spike
../.venv/bin/python app/load_gen.py --url "${TRACED_URL}" --normal-count 4 --error-count 5

# Inspect correlated logs & BigQuery Log Sink export
gcloud logging read \
  'resource.type="cloud_run_revision" AND jsonPayload.component="ace-lab-08-traced-api"' \
  --project="${PROJECT_ID}" \
  --limit=10 \
  --format=json

bq ls "${PROJECT_ID}:${BQ_ERRORS_DS}"

# Run automated verification
../.venv/bin/python verify.py
```

---

## High-Yield ACE Exam Takeaways

### 1. Shared VPC vs. VPC Network Peering (Section 2.3)
- **VPC Network Peering:** Decentralized (works across projects or **across different Organizations**), requires **both sides** to configure peering to become `ACTIVE`, **non-transitive** (`A↔B` and `B↔C` never lets `A` reach `C`!), and **rejects overlapping CIDRs** (including two `default`/auto-mode VPCs).
- **Shared VPC:** Centralized inside **one GCP Organization** (`Host Project` owns subnets/firewalls via `roles/compute.xpnAdmin`; `Service Projects` consume subnets via `roles/compute.networkUser`).

### 2. Ops Agent, Log Buckets, Sinks & Cloud Audit Logs (Section 3.4)
- **Missing VM Memory or Disk Space Metrics?** Compute Engine hypervisor metrics do **NOT** report guest OS memory or filesystem utilization—install the unified **Ops Agent** (replaces deprecated legacy `stackdriver-agent` / `google-fluentd`).
- **Sink not delivering logs?** Check IAM on the destination for the sink's **`writerIdentity`** (`roles/bigquery.dataEditor`, `roles/storage.objectCreator`, or `roles/pubsub.publisher`). For streaming logs to external SIEMs like **Splunk**, use **`Log Router Sink → Pub/Sub → Dataflow → Splunk`**.
- **Query logs with SQL without paying twice for storage:** Upgrade the log bucket for **Log Analytics (`--enable-analytics`)** and create a **linked BigQuery dataset** instead of exporting duplicate copies via a BigQuery sink!
- **4 Cloud Audit Log Types (Memorize This Table!):**

| Audit Log Type | Default State | Stored In | Retention | Viewing Role Note |
| --- | --- | --- | --- | --- |
| **Admin Activity** | **Always ON** (cannot disable) | `_Required` (Free) | **400 days** | `roles/logging.viewer` |
| **System Event** | **Always ON** (cannot disable) | `_Required` (Free) | **400 days** | `roles/logging.viewer` |
| **Policy Denied** | **ON by default** (exclude via filter) | `_Default` (Billed) | **30 days** (configurable) | `roles/logging.viewer` |
| **Data Access** | **OFF by default — EXCEPT BigQuery (Always ON!)** | `_Default` (Billed) | **30 days** (configurable) | Requires **`roles/logging.privateLogViewer`**! |

### 3. Log-Based Alert vs. Log-Based Metric & Diagnostics Matrix (Section 3.4)
- **Log-based Alert** = fire immediately when *one specific log entry* appears (includes log fields in alert, single project only).
- **Log-based Metric + Metric Alert** = fire when an error occurs *> N times in M minutes* or across *multiple projects in a Metrics Scope* (supports up to 375 monitored projects per scoping project).
- **Diagnostics Selection:**
  - Slow **distributed request latency** across microservices → **Cloud Trace**
  - High **CPU or heap/memory** inside a service's functions → **Cloud Profiler**
  - Slow **SQL queries / wait events** (Cloud SQL, AlloyDB, Spanner) → **Query Insights** + **Index Advisor**
- **Health & Optimization:**
  - Is *Google Cloud itself* having an outage impacting my projects? → **Personalized Service Health**
  - Unified *application-centric* ops console (App Hub + alerts + Service Health + Active Assist) → **Cloud Hub**
  - Idle VMs, VM rightsizing, and 90-day least-privilege IAM role pruning → **Active Assist Recommenders** (`google.iam.policy.Recommender`)
  - AI-correlated root-cause investigations across metrics, logs, and traces → **Gemini Cloud Assist**
