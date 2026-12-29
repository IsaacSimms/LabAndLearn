# Lab 08 — Observability & Diagnostics: VPC Peering, Ops Agent, Cloud Trace, Log Sinks & Alerting

- **ACE Exam Blueprint:** Section 2.3 & 3.3 (*VPC Network Peering & custom route exchange*), Section 3.4 (*Ops Agent, Log Router sinks & exports, log-based metrics, metric-based alerting policies, Cloud Trace, Audit Logs, Cloud Hub & Active Assist*)
- **Mode:** Break/Fix + Operate
- **Estimated Time:** 55 minutes
- **Estimated Ephemeral Cost:** `~$0.20` (2 `e2-micro` VMs + 1 Cloud NAT + scale-to-zero Cloud Run + free-tier Logging/Monitoring/Trace — destroy promptly when finished)

---

## Architecture & Scenario

This capstone lab connects multi-VPC networking diagnostics with the full **Google Cloud Observability** loop:
1. **Broken VPC Network Peering (`vpc-alpha` ↔ `vpc-beta`):** `ops-vm` (`10.80.1.x` in `vpc-alpha`, running **Google Cloud Ops Agent** for guest OS memory/disk metrics) must probe `peer-vm` (`10.80.2.x` in `vpc-beta`) over private IP—**but Terraform only created one side of the peering (`vpc-alpha → vpc-beta`)**, leaving peering stuck in **`INACTIVE`**!
2. **Distributed Tracing, Log Routing & Alerting (`traced-api` on Cloud Run):** You build [`app/traced_api`](./app/traced_api/main.go) remotely via **Cloud Build** and run [`app/loadgen/load.go`](./app/loadgen/load.go) (`go run ./app/cmd/load-gen`) to emit:
   - **Cloud Trace v2 waterfall spans** (`inventory_db_lookup` + `payment_gateway_authorize`) correlated with structured JSON logs (`logging.googleapis.com/trace`),
   - Injected **`severity="ERROR"`** checkout logs routed by a **Log Router Sink** (using its dedicated `writerIdentity` with `roles/bigquery.dataEditor`) into a partitioned **BigQuery** dataset, and
   - A **Log-Based Counter Metric** (`ace_lab_08_checkout_errors_*`) evaluated by a **Cloud Monitoring Alerting Policy** (`> 2 errors / 60s`).

```text
  [vpc-alpha: 10.80.1.0/24]                    [vpc-beta: 10.80.2.0/24]
  +--------------------------+                 +--------------------------+
  | ops-vm (Ops Agent: mem%) | === Peering ==> | peer-vm (:8080/ping)     |
  +--------------------------+  [BUG: 1-sided  +--------------------------+
                                 INACTIVE!]

  app/cmd/load-gen -> Cloud Run: traced-api (/checkout?delay_ms=200 & ?inject_error=true)
                            |                     |
                            | Cloud Trace v2      | Structured JSON Logs
                            v                     v
                     [Trace Explorer]      [Cloud Logging / Log Router]
                                            |                       |
                              Log Sink (`writerIdentity`)    Log-Based Metric
                                            v                       v
                                   [BigQuery Dataset]     [Monitoring Alert Policy]
```

---

## Prerequisites

```bash
cd "$(git rev-parse --show-toplevel)/AceCert(CloudEngineerCertFromGoogle)/labs"
source _shared/env.sh
cd "${LABS_DIR}/lab-08-observability-logging-monitoring-peering"
```

---

## Step 1 — Cross-Compile Static Responder & Provision Baseline Networks

```bash
# 1. Cross-compile the static Linux amd64 peer-ping HTTP responder (staged via private GCS
#    and fetched on peer-vm boot over Private Google Access)
mkdir -p bin
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o bin/peer-ping-linux-amd64 ./app/cmd/peer-ping

# 2. Deploy vpc-alpha, vpc-beta, Ops Agent VM, peer-vm, Log Sink, Metric & Alert Policy
cd terraform
terraform init
terraform apply
```

Export outputs into shell variables:

```bash
export VPC_ALPHA="$(terraform output -raw vpc_alpha_name)"
export VPC_BETA="$(terraform output -raw vpc_beta_name)"
export OPS_VM="$(terraform output -raw ops_vm_name)"
export PEER_IP="$(terraform output -raw peer_vm_internal_ip)"
export AR_PREFIX="$(terraform output -raw artifact_registry_prefix)"
export TRACED_SVC="$(terraform output -raw traced_service_name)"
export TRACED_URL="$(terraform output -raw traced_service_url)"
export BQ_ERRORS_DS="$(terraform output -raw error_bigquery_dataset)"
export LOG_METRIC="$(terraform output -raw log_metric_name)"
cd ..
```

---

## Step 2 — Break/Fix & Observability Tasks

### Task A: Diagnose & Complete Reciprocal VPC Network Peering (`vpc-beta` → `vpc-alpha`)
1. Inspect the peering status on `${VPC_ALPHA}` and `${VPC_BETA}` and confirm cross-VPC HTTP from `${OPS_VM}` to `${PEER_IP}:8080` currently times out:
   ```bash
   gcloud compute networks peerings list --network="${VPC_ALPHA}" --project="${PROJECT_ID}"
   gcloud compute networks peerings list --network="${VPC_BETA}" --project="${PROJECT_ID}"

   gcloud compute ssh "${OPS_VM}" --zone="${ZONE}" --tunnel-through-iap \
     --command="curl -sS --max-time 4 http://${PEER_IP}:8080/ping"
   ```
   Observe `state: INACTIVE` (`Waiting for peer network to connect`) and a connection timeout!
2. Create the missing reciprocal peering leg named **`ace-lab-08-beta-to-alpha`** on `${VPC_BETA}` pointing back to `${VPC_ALPHA}` (matching `alpha-to-beta`'s custom-route import/export settings).
3. Confirm both peering legs now report `state: ACTIVE`, and run a non-interactive IAP SSH probe from your Mac (so `${PEER_IP}` expands locally) verifying both **Ops Agent** health and private cross-VPC HTTP connectivity:
   ```bash
   gcloud compute ssh "${OPS_VM}" --zone="${ZONE}" --tunnel-through-iap \
     --command="systemctl is-active google-cloud-ops-agent && curl -sS --max-time 5 http://${PEER_IP}:8080/ping"
   ```

### Task B: Build & Deploy `traced-api` via Cloud Build (Zero Local Docker)
```bash
gcloud builds submit ./app/traced_api \
  --project="${PROJECT_ID}" \
  --tag="${AR_PREFIX}/traced-api:v1"

gcloud run deploy "${TRACED_SVC}" \
  --project="${PROJECT_ID}" \
  --region="${REGION}" \
  --image="${AR_PREFIX}/traced-api:v1" \
  --set-env-vars="PROJECT_ID=${PROJECT_ID}" \
  --no-allow-unauthenticated
```

### Task C: Inject Latency Traces & Errors via `load-gen`
Run [`app/loadgen/load.go`](./app/loadgen/load.go) (`go run ./app/cmd/load-gen`) to fire 4 normal traced requests (`200ms` latency spans) and 5 injected `500` error requests:

```bash
go run ./app/cmd/load-gen --url "${TRACED_URL}" --normal-count 4 --error-count 5
```

Wait ~60–90 seconds, then verify all four observability outputs:
1. **Correlated Logs:** Query Cloud Logging for `jsonPayload.component="ace-lab-08-traced-api"` and observe the `trace` field linking each JSON log directly to Cloud Trace.
2. **Log Router Sink Export to BigQuery:** Check `bq ls "${PROJECT_ID}:${BQ_ERRORS_DS}"` to see the partitioned Cloud Run error log table auto-created by the sink's `writerIdentity`.
3. **Cloud Trace Waterfall:** Open **Trace → Trace Explorer** in Cloud Console to view the `inventory_db_lookup` and `payment_gateway_authorize` child spans.
4. **Log-Based Metric & Alerting Policy:** Open **Monitoring → Alerting** to see **`ACE Lab 08 Checkout Error Spike`** tracking `logging.googleapis.com/user/${LOG_METRIC}`.

---

## Progressive Hints (No Spoilers)

<details>
<summary>Hint 1 — Task A: Creating the reciprocal VPC Network Peering leg</summary>

Check `gcloud compute networks peerings create --help`: pass `--network="${VPC_BETA}"`, `--peer-network="${VPC_ALPHA}"`, and the custom-route import/export flags matching `ace-lab-08-alpha-to-beta`. Remember: subnet routes always exchange automatically once peering transitions to `ACTIVE`, whereas custom static and BGP routes only exchange when explicitly exported and imported!
</details>

---

## Step 3 — Automated Verification & Evidence Receipt

```bash
go run ./cmd/verify
```

### Optional Console Screenshot Checklist
1. `evidence/01-cloud-trace-waterfall.png` — **Trace → Trace Explorer** showing a `/checkout` request waterfall with `inventory_db_lookup` and `payment_gateway_authorize` child spans.
2. `evidence/02-monitoring-alert-and-vpc-peering.png` — **Monitoring → Alerting → `ACE Lab 08 Checkout Error Spike`** (or **VPC network → VPC network peering** showing `ACTIVE` on both legs).

---

## Step 4 — Cost-Safe Teardown & Orphan Audit

```bash
# Optional explicit cleanup of manual peering leg (Terraform also cleans this automatically on destroy):
gcloud compute networks peerings delete ace-lab-08-beta-to-alpha \
  --network="${VPC_BETA}" --project="${PROJECT_ID}" --quiet 2>/dev/null || true

cd terraform
terraform destroy
cd ..

go run ./cmd/verify --destroy-check
go run ../cmd/audit-orphans
```

Review **[`SOLUTION.md`](./SOLUTION.md)** for exact commands and **ACE Exam Takeaways** covering Shared VPC vs. VPC Peering, Ops Agent, the 4 Cloud Audit Log types, Log-Based Alerts vs. Log-Based Metrics, Log Analytics Linked Datasets, Trace vs. Profiler vs. Query Insights, and **Cloud Hub / Personalized Service Health / Active Assist**.
