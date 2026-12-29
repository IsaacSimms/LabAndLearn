# Lab 04 — Serverless Event-Driven Pipeline: Cloud Build, Cloud Run, Pub/Sub & Eventarc

- **ACE Exam Blueprint:** Section 2.1 (*Cloud Run, Cloud Run functions, Pub/Sub, Cloud Storage notifications, Eventarc*), Section 3.1 (*Deploy revisions, autoscaling/concurrency, traffic splitting & rollback*), Section 3.4 (*Structured JSON logs*), Section 4.2 (*Least-privilege authenticated invocation*)
- **Mode:** Deploy & Operate + 1 Targeted Break/Fix Bug
- **Estimated Time:** 55 minutes
- **Estimated Ephemeral Cost:** `~$0.15` (Cloud Build free-tier minutes + scale-to-zero Cloud Run + Artifact Registry + Pub/Sub — destroy immediately when finished)

---

## Architecture & Scenario

You are deploying a two-service serverless order & file-ingestion pipeline **without installing Docker locally**—all images build remotely via **Cloud Build (`gcloud builds submit`)** into **Artifact Registry**:

```text
  (Path 1: HTTP API)                                 (Path 2: Object Upload)
  Authenticated POST /ingest                         gcloud storage cp order.json
           |                                                      |
           v                                                      v
  +------------------------+                         +-------------------------+
  | Cloud Run: ingest-api  |                         | GCS Bucket: uploads     |
  |  - Rev 1 (stable-v1)   |                         +------------+------------+
  |  - Rev 2 (canary-v2)   |                                      |
  |  - 80/20 Split -> Undo |                                      | Eventarc Standard
  +-----------+------------+                                      | (object.v1.finalized)
              |                                                   | OIDC: trigger-sa
              v                                                   |
  +------------------------+                                      |
  | Pub/Sub: events topic  |                                      |
  +-----------+------------+                                      |
              | Push Subscription (OIDC: trigger-sa)              |
              | [Max 5 attempts -> Dead-Letter Topic!]            |
              +------------------------+--------------------------+
                                       |
                        [BUG: HTTP 403 Forbidden!]
                                       v
                         +---------------------------+
                         | Cloud Run: event-worker   |
                         |  - POST /pubsub           |
                         |  - POST /cloudevent       |
                         |  - Emits Structured JSON  |
                         +---------------------------+
```

---

## Prerequisites

```bash
cd "$(git rev-parse --show-toplevel)/AceCert(CloudEngineerCertFromGoogle)/labs"
source _shared/env.sh
cd "${LABS_DIR}/lab-04-cloud-run-eventarc-pubsub"
```

---

## Step 1 — Provision Baseline Serverless Plumbing

```bash
cd terraform
terraform init
terraform apply
```

Export the outputs for Cloud Build and `gcloud run`:

```bash
export AR_PREFIX="$(terraform output -raw artifact_registry_prefix)"
export UPLOAD_BUCKET="$(terraform output -raw upload_bucket_name)"
export PUBSUB_TOPIC="$(terraform output -raw pubsub_topic_name)"
export DLQ_SUB="$(terraform output -raw dlq_subscription_name)"
export INGEST_SVC="$(terraform output -raw ingest_service_name)"
export INGEST_URL="$(terraform output -raw ingest_service_url)"
export WORKER_SVC="$(terraform output -raw worker_service_name)"
export TRIGGER_SA="$(terraform output -raw trigger_sa_email)"
cd ..
```

---

## Step 2 — Build & Deploy Both Python Containers Remotely via Cloud Build

Terraform bootstrapped both Cloud Run services using `cloudrun/container/hello` so the Pub/Sub push subscription and Eventarc trigger could wire cleanly. Now build [`app/ingest_api`](./app/ingest_api/main.py) and [`app/event_worker`](./app/event_worker/main.py) remotely via **Cloud Build** (zero local Docker!) and deploy them:

```bash
# 1. Build both container images in GCP Cloud Build -> Artifact Registry
gcloud builds submit ./app/ingest_api \
  --project="${PROJECT_ID}" \
  --tag="${AR_PREFIX}/ingest-api:v1"

gcloud builds submit ./app/event_worker \
  --project="${PROJECT_ID}" \
  --tag="${AR_PREFIX}/event-worker:v1"

# 2. Deploy Revision v1 to both existing Cloud Run services (keep private/authenticated!)
gcloud run deploy "${INGEST_SVC}" \
  --project="${PROJECT_ID}" \
  --region="${REGION}" \
  --image="${AR_PREFIX}/ingest-api:v1" \
  --set-env-vars="PROJECT_ID=${PROJECT_ID},PUBSUB_TOPIC=${PUBSUB_TOPIC},RELEASE_CHANNEL=stable-v1" \
  --no-allow-unauthenticated

gcloud run deploy "${WORKER_SVC}" \
  --project="${PROJECT_ID}" \
  --region="${REGION}" \
  --image="${AR_PREFIX}/event-worker:v1" \
  --set-env-vars="PROJECT_ID=${PROJECT_ID}" \
  --no-allow-unauthenticated
```

---

## Step 3 — Diagnose & Fix the Event Delivery `403`, Then Manage Revisions

### Task A: Trigger an Event & Diagnose Why `event-worker` Never Processes It
1. Send an authenticated `POST /ingest` request to `${INGEST_URL}/ingest` using an identity token (`gcloud auth print-identity-token`):
   ```bash
   curl -sS -X POST "${INGEST_URL}/ingest" \
     -H "Authorization: Bearer $(gcloud auth print-identity-token)" \
     -H "Content-Type: application/json" \
     -d '{"order_id":"ORD-1001","amount":49.95}'
   ```
2. Wait ~20 seconds and inspect Cloud Run request logs on `${WORKER_SVC}` plus the Dead-Letter Subscription (`${DLQ_SUB}`):
   ```bash
   gcloud logging read \
     "resource.type=\"cloud_run_revision\" AND resource.labels.service_name=\"${WORKER_SVC}\"" \
     --project="${PROJECT_ID}" --limit=10 --format="table(timestamp,httpRequest.status,httpRequest.requestUrl)"

   gcloud pubsub subscriptions pull "${DLQ_SUB}" --project="${PROJECT_ID}" --limit=5 --auto-ack
   ```
   You will see **`HTTP 403`** responses on `/pubsub`, and rejected messages landing in the Dead-Letter Topic!

### Task B: Fix the Authenticated Invoker Bug & Prove End-to-End Event Processing
1. Do **NOT** make `${WORKER_SVC}` public (`allUsers`)! Instead, grant `${TRIGGER_SA}` the least-privilege Cloud Run invocation role strictly on `${WORKER_SVC}`.
2. Trigger **both** event sources and confirm structured JSON logs (`jsonPayload.event="event_processed"`) appear in Cloud Logging for both `source="pubsub"` and `source="eventarc-gcs"` *(note: application `stdout` JSON populates `jsonPayload`, so query with `--format=json` rather than Task A's `httpRequest` table format)*:
   - Send another `POST /ingest` (`ORD-1002`) to `${INGEST_URL}/ingest`.
   - Upload a test file to `gs://${UPLOAD_BUCKET}/invoice-1002.json`:
     ```bash
     echo '{"invoice":"INV-1002"}' | gcloud storage cp - "gs://${UPLOAD_BUCKET}/invoice-1002.json"
     ```

### Task C: Deploy Canary Revision `v2`, Split Traffic `80/20`, and Practice Rollback
1. Deploy a new revision of `${INGEST_SVC}` using the same image (`ingest-api:v1`) with `RELEASE_CHANNEL=canary-v2`, **`--no-traffic`**, and **`--tag=canary`** (remember: in Cloud Run, changing env vars or `--concurrency` creates a new immutable revision!).
2. List revisions of `${INGEST_SVC}` (`gcloud run revisions list`).
   > **Watch Out for 3 Revisions:** You will see **3** revisions (sorted newest-first by default): the **newest** revision is your `canary-v2` (`REV_V2`), the **middle** revision is `stable-v1` from Step 2 (`REV_V1`), and the **oldest** revision is Terraform's initial `hello` bootstrap container—do not route traffic back to the oldest `hello` placeholder!
3. Split live traffic **`80%` to `${REV_V1}` and `20%` to `${REV_V2}`** (`gcloud run services update-traffic`), then hit `${INGEST_URL}/healthz` 8–10 times with an identity token to observe ~80/20 responses!
4. Practice an instant **rollback** pinning `100%` of traffic back to `${REV_V1}` (`--to-revisions=${REV_V1}=100`). *(Note: `verify.py` passes whether you leave the service at the `80/20` canary split or pinned at `100%` on `${REV_V1}` with the `canary` tag present!)*

---

## Progressive Hints (No Spoilers)

<details>
<summary>Hint 1 — Task B: Why are Pub/Sub push and Eventarc receiving HTTP 403?</summary>

Inspect `gcloud run services get-iam-policy "${WORKER_SVC}" --region="${REGION}"`. Both the Pub/Sub OIDC push config and the Eventarc trigger authenticate as `${TRIGGER_SA}`. Check `gcloud run services add-iam-policy-binding --help` and bind the predefined Cloud Run role whose sole permission allows invoking a private Cloud Run service.
</details>

<details>
<summary>Hint 2 — Task C: Deploying a zero-traffic canary revision</summary>

Check `gcloud run deploy --help` for the flags that update an environment variable (`RELEASE_CHANNEL=canary-v2`), prevent the new revision from serving immediate live traffic (`0%`), and attach a named revision URL tag (`canary`) for pre-cutover testing.
</details>

<details>
<summary>Hint 3 — Task C: Splitting traffic 80/20 and rolling back</summary>

Check `gcloud run services update-traffic --help` for `--to-revisions`. Watch out for the ACE exam trap: once traffic is pinned to named revisions, future deployments won't automatically receive 100% until you run `update-traffic --to-latest`!
</details>

---

## Step 4 — Automated Verification & Evidence Receipt

```bash
../.venv/bin/python verify.py
```

### Optional Console Screenshot Checklist
1. `evidence/01-cloud-run-revisions-traffic.png` — **Cloud Run → `ace-lab-04-ingest-*` → Revisions** showing both revisions and traffic percentages / `canary` tag.
2. `evidence/02-event-worker-structured-logs.png` — **Logging → Logs Explorer** filtering `jsonPayload.component="ace-lab-04-event-worker"` showing structured JSON `event_processed` payloads for both `pubsub` and `eventarc-gcs`.

---

## Step 5 — Cost-Safe Teardown & Orphan Audit

```bash
cd terraform
terraform destroy
cd ..

../.venv/bin/python verify.py --destroy-check
../.venv/bin/python ../_shared/audit_orphans.py
```

Review **[`SOLUTION.md`](./SOLUTION.md)** for exact commands and **ACE Exam Takeaways** on Cloud Run functions (2nd gen convergence), Concurrency vs. Memory scaling, and Pub/Sub Pull vs. Push vs. Export subscriptions.
