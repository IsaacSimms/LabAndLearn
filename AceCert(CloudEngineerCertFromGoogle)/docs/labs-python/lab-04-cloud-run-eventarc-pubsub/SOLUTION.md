# Lab 04 — Solution Guide & ACE Exam Takeaways

> **Spoiler Warning:** Try [`LAB.md`](./LAB.md) using the progressive hints first!

---

## Exact Fix & Operational Commands

> **Prerequisite Shell Context:** Run from `docs/labs/lab-04-cloud-run-eventarc-pubsub/` after completing `LAB.md` Steps 1 and 2 (`_shared/env.sh` sourced, Terraform outputs exported, and `v1` images built via Cloud Build).

```bash
# Task B: Grant least-privilege Cloud Run Invoker strictly to trigger-sa on event-worker
gcloud run services add-iam-policy-binding "${WORKER_SVC}" \
  --project="${PROJECT_ID}" \
  --region="${REGION}" \
  --member="serviceAccount:${TRIGGER_SA}" \
  --role="roles/run.invoker"

# Exercise BOTH event pipelines (HTTP -> Pub/Sub Push AND GCS -> Eventarc CloudEvent)
ID_TOKEN="$(gcloud auth print-identity-token)"

curl -sS -X POST "${INGEST_URL}/ingest" \
  -H "Authorization: Bearer ${ID_TOKEN}" \
  -H "Content-Type: application/json" \
  -d '{"order_id":"ORD-1002","amount":129.00}'

echo '{"invoice":"INV-1002","total":129.00}' | \
  gcloud storage cp - "gs://${UPLOAD_BUCKET}/invoice-1002.json"

# Wait ~15s, then inspect structured JSON entries in Cloud Logging
gcloud logging read \
  'resource.type="cloud_run_revision" AND jsonPayload.component="ace-lab-04-event-worker" AND jsonPayload.event="event_processed"' \
  --project="${PROJECT_ID}" \
  --limit=10 \
  --format=json

# Task C: Deploy canary revision v2 with 0% initial traffic
gcloud run deploy "${INGEST_SVC}" \
  --project="${PROJECT_ID}" \
  --region="${REGION}" \
  --image="${AR_PREFIX}/ingest-api:v1" \
  --update-env-vars="RELEASE_CHANNEL=canary-v2" \
  --no-traffic \
  --tag=canary

# Fetch the two revision names (oldest = v1, newest = v2)
REV_V1="$(gcloud run revisions list --service="${INGEST_SVC}" --region="${REGION}" --project="${PROJECT_ID}" --sort-by=metadata.creationTimestamp --format='value(metadata.name)' | tail -n 2 | head -n 1)"
REV_V2="$(gcloud run revisions list --service="${INGEST_SVC}" --region="${REGION}" --project="${PROJECT_ID}" --sort-by=metadata.creationTimestamp --format='value(metadata.name)' | tail -n 1)"

# Split live traffic 80% v1 / 20% v2
gcloud run services update-traffic "${INGEST_SVC}" \
  --project="${PROJECT_ID}" \
  --region="${REGION}" \
  --to-revisions="${REV_V1}=80,${REV_V2}=20"

for i in {1..8}; do
  curl -sS -H "Authorization: Bearer ${ID_TOKEN}" "${INGEST_URL}/healthz"
  echo ""
done

# Optional instant rollback to 100% REV_V1 (keep or leave at 80/20 before running verify.py)
gcloud run services update-traffic "${INGEST_SVC}" \
  --project="${PROJECT_ID}" \
  --region="${REGION}" \
  --to-revisions="${REV_V1}=100"

# Run automated verification
../.venv/bin/python verify.py
```

---

## High-Yield ACE Exam Takeaways

### 1. Cloud Run & Cloud Run Functions Convergence (Sections 2.1 & 3.1)
- **Cloud Run functions (formerly Cloud Functions 2nd gen)** run directly as **Cloud Run services**:
  - Support concurrency up to **1,000 requests/instance** (1st gen was fixed at `1`), HTTP timeouts up to **60 min**, **immutable revisions**, **percentage traffic splitting**, and **Eventarc** triggers—and require **Artifact Registry** (legacy `gcr.io` Container Registry is deprecated).
  - **ACE Exam Trap ([WrongAnswerLog.md](../../artifacts/WrongAnswerLog.md)):** Cloud Run functions are **NOT** HTTP-only—they trigger from **HTTP, Pub/Sub, Cloud Storage, and 90+ GCP services via Eventarc**, and integrate **natively with Cloud Logging**! Writing a single-line JSON object to `stdout` with a `"severity"` key automatically populates structured `jsonPayload` fields in Cloud Logging.

### 2. Cloud Run Autoscaling, Revisions & Sticky Traffic Traps (Section 3.1)
- **Autoscaling drivers:** Cloud Run scales horizontally on **CPU utilization** and **request concurrency** (default concurrency = `80`). **Cloud Run does NOT autoscale horizontally on memory utilization**!
- **`--min-instances` vs. `--max-instances`:** Default `--min-instances=0` (scales to zero, $0 idle compute). Set `--min-instances >= 1` to eliminate cold starts; set `--max-instances` to cap spend or protect downstream Cloud SQL connection pools.
- **Sticky traffic split trap:** Once you split or pin traffic to specific revision names (`--to-revisions=...`), **subsequent `gcloud run deploy` revisions will NOT receive 100% traffic automatically** until you run `gcloud run services update-traffic --to-latest`!

### 3. Pub/Sub Pull vs. Push vs. Export & Eventarc (Section 2.1)
| Pattern | When to Pick on ACE |
| --- | --- |
| **Pub/Sub Pull** | High throughput (GB/s), long processing times, or **private GKE / GCE consumers** with no public HTTPS endpoint. |
| **Pub/Sub Push** | Serverless HTTPS webhooks (**Cloud Run / Cloud Run functions**) using OIDC SA auth + **`roles/run.invoker`**. |
| **Pub/Sub Export Subscription** | Landing raw messages directly into **BigQuery** or **Cloud Storage** without paying for a Dataflow job when no stream transformation is needed. |
| **Eventarc Standard** | Standardized **CloudEvents** routing from direct sources (GCS, Pub/Sub) or **Cloud Audit Logs** (90+ services) to Cloud Run/GKE/Workflows within a **single project**. *(Cross-project routing requires Eventarc Advanced or GCS → Pub/Sub.)* |
| **GCS Pub/Sub Notifications** | Lightweight raw GCS event publishing (`gcloud storage buckets notifications create` — **CLI/API only; cannot be configured in Cloud Console!**). |
