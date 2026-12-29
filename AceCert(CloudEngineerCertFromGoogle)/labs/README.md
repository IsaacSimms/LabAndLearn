# Google Cloud Associate Cloud Engineer (ACE) — Hands-On Labs Suite

A self-contained, 8-lab hands-on operational curriculum aligned to the **4-section Google Cloud ACE Exam Blueprint**. Every lab combines real **Terraform** infrastructure, real **Python** (Labs 01, 04, 06, 07) or **Go** (Labs 02, 03, 05, 08) workloads/clients, **`gcloud` / `kubectl` / `bq`** operational and break/fix drills, and automated proof-of-completion receipts (`../.venv/bin/python verify.py` or `go run ./cmd/verify` → `evidence/receipt.md`).

- **100% Standalone Personal Gmail Compatible:** Project-scoped Terraform only (zero GCP Organization, Folder, or Shared VPC Host requirements; Org-level topics are covered via explicit ACE exam callouts).
- **Minimal macOS Footprint:** Zero local Docker required (container images build remotely via **Cloud Build** into **Artifact Registry**); single root Go module ([`labs/go.mod`](./go.mod)) and single repo-scoped Python virtualenv (`labs/.venv`).
- **Cost-Safe Ephemeral Design:** Built to run well under a **~$30 total ephemeral budget** across all 8 labs when destroyed promptly after each lab, verified via `--destroy-check` and `audit-orphans`.

---

## Start Here

1. Complete **[`00-setup.md`](./00-setup.md)** once to install `gcloud` + `terraform` + `go`, initialize `labs/.venv`, configure Application Default Credentials (ADC), set a **$30 Cloud Billing Budget**, and create `labs/_shared/env.sh`.
2. Work through Labs 01–08 in order (or jump directly to any domain you want to drill).

---

## 8-Lab Curriculum Matrix

| Lab | Lang | Guide & Solution | Core Services & Skills | ACE Blueprint | Mode | Est. Time | Est. Ephemeral Cost |
| --- | --- | --- | --- | --- | --- | --- | --- |
| **01** | Python | [`lab-01-iam-sa-impersonation`](./lab-01-iam-sa-impersonation/LAB.md)<br>([Solution](./lab-01-iam-sa-impersonation/SOLUTION.md)) | Custom IAM roles, prefix-scoped IAM Conditions, least-privilege SAs, keyless ADC impersonation, GCS & Secret Manager | **4.1, 4.2** *(+ 1.1, 1.2)* | Break/Fix + Operate | 45 min | < $0.05 |
| **02** | Go | [`lab-02-vpc-firewalls-nat-iap`](./lab-02-vpc-firewalls-nat-iap/LAB.md)<br>([Solution](./lab-02-vpc-firewalls-nat-iap/SOLUTION.md)) | Custom VPC, private VMs, OS Login + IAP SSH, SA-targeted firewall rules, Cloud NAT, Private Google Access, live subnet expansion, VPC Flow Logs | **2.3, 3.3** *(+ 2.1, 3.4)* | Break/Fix | 50 min | ~$0.15 |
| **03** | Go | [`lab-03-compute-mig-lb-failover`](./lab-03-compute-mig-lb-failover/LAB.md)<br>([Solution](./lab-03-compute-mig-lb-failover/SOLUTION.md)) | Regional Instance Templates, Regional MIG (autoscaling + autohealing), Global External Application LB, health-check firewall troubleshooting, rolling update, disk snapshot & resize | **2.1, 2.3, 3.1** | Break/Fix + Operate | 60 min | ~$0.35 |
| **04** | Python | [`lab-04-cloud-run-eventarc-pubsub`](./lab-04-cloud-run-eventarc-pubsub/LAB.md)<br>([Solution](./lab-04-cloud-run-eventarc-pubsub/SOLUTION.md)) | Cloud Build → Artifact Registry, Cloud Run ingest API + event worker, Pub/Sub push + DLQ, Eventarc GCS trigger, authenticated invoker fix, 80/20 traffic split & rollback | **2.1, 3.1, 4.2** | Deploy & Operate + 1 Bug | 55 min | ~$0.15 |
| **05** | Go | [`lab-05-gke-kubectl-workload-identity`](./lab-05-gke-kubectl-workload-identity/LAB.md)<br>([Solution](./lab-05-gke-kubectl-workload-identity/SOLUTION.md)) | Single-zone GKE Standard, Cloud Build → Artifact Registry, Workload Identity Federation `403` troubleshooting, `kubectl` scaling, HPA & Services | **2.1, 3.1, 4.2** | Break/Fix + Operate | 60 min | ~$0.25–$0.40 |
| **06** | Python | [`lab-06-storage-gcs-kms-lifecycle`](./lab-06-storage-gcs-kms-lifecycle/LAB.md)<br>([Solution](./lab-06-storage-gcs-kms-lifecycle/SOLUTION.md)) | Cloud KMS CMEK, GCS service agent binding, Configurable Dual-Region bucket (Turbo Replication), UBLA, Versioning, Soft Delete, Lifecycle rules, keyless V4 Signed URLs | **2.2, 3.2, 4.2** | Deploy & Operate | 45 min | ~$0.15 |
| **07** | Python | [`lab-07-databases-cloudsql-firestore-bigquery`](./lab-07-databases-cloudsql-firestore-bigquery/LAB.md)<br>([Solution](./lab-07-databases-cloudsql-firestore-bigquery/SOLUTION.md)) | Cloud SQL PostgreSQL (Auth Proxy, backup & restore), named Firestore Native DB, GCS → BigQuery batch load into partitioned + clustered table, `bq query --dry_run` cost drills | **2.2, 3.2** | Deploy & Operate | 60 min | ~$0.30–$0.50 |
| **08** | Go | [`lab-08-observability-logging-monitoring-peering`](./lab-08-observability-logging-monitoring-peering/LAB.md)<br>([Solution](./lab-08-observability-logging-monitoring-peering/SOLUTION.md)) | Two-VPC Network Peering troubleshooting, GCE VM with Ops Agent, Cloud Run structured JSON logs + Cloud Trace spans, Log Router sink, log-based metric & Alerting Policy | **2.3, 3.3, 3.4** | Break/Fix + Operate | 55 min | ~$0.20 |

---

## Standard Per-Lab Workflow

Run every lab from your terminal with `_shared/env.sh` sourced:

```bash
cd "$(git rev-parse --show-toplevel)/AceCert(CloudEngineerCertFromGoogle)/labs"
source _shared/env.sh

# 1. Enter a lab and deploy baseline infrastructure
cd "${LABS_DIR}/lab-01-iam-sa-impersonation/terraform"
terraform init
terraform apply

# 2. Follow LAB.md tasks (use progressive <details> hints before opening SOLUTION.md!)
cd ..

# 3. Verify live GCP state & generate timestamped evidence/receipt.md
#    Python labs (01, 04, 06, 07):
../.venv/bin/python verify.py
#    Go labs (02, 03, 05, 08):
go run ./cmd/verify

# 4. Capture 1-2 optional Console screenshots into evidence/ (prompted by the verifier)

# 5. Tear down immediately & verify zero orphaned billable resources remain
cd terraform && terraform destroy
cd .. && ../.venv/bin/python verify.py --destroy-check   # or: go run ./cmd/verify --destroy-check
go run ../cmd/audit-orphans                              # or: ../.venv/bin/python ../_shared/audit_orphans.py
```

*(Note: Labs 02, 03, and 08 include a one-line `GOOS=linux GOARCH=amd64 go build` step before `terraform apply` to cross-compile a static Linux HTTP binary staged into private GCE VMs over Private Google Access.)*

---

## Shared Tooling & Guardrails

- **[`00-setup.md`](./00-setup.md):** macOS CLI setup, ADC auth, $30 billing budget setup, and preflight checks.
- **[`_shared/env.sh.example`](./_shared/env.sh.example) & [`_shared/terraform.tfvars.example`](./_shared/terraform.tfvars.example):** Project/region variable templates (`PROJECT_ID`, `REGION`, `ZONE`, `SECONDARY_REGION`).
- **[`internal/verifycommon/verify.go`](./internal/verifycommon/verify.go) & [`_shared/verify_common.py`](./_shared/verify_common.py):** Shared Go and Python verification runners powering every lab's `evidence/receipt.md` writer, Console screenshot checklist, and `--destroy-check` teardown verification.
- **[`cmd/audit-orphans/main.go`](./cmd/audit-orphans/main.go) & [`_shared/audit_orphans.py`](./_shared/audit_orphans.py):** Project-wide orphan-resource auditors scanning VMs, disks, snapshots, static IPs, forwarding rules, Cloud Routers/NAT, Cloud Run, GKE, Cloud SQL, GCS, Pub/Sub, Firestore, Artifact Registry, and BigQuery for lingering `managed-by=ace-labs` or lab-prefixed resources.
- **[`_shared/project_helper.sh`](./_shared/project_helper.sh):** Optional helper to inspect, create, or delete disposable lab projects with explicit personal Gmail project-quota warnings.
- **[`_shared/validate_all.sh`](./_shared/validate_all.sh):** Offline validation harness running `terraform fmt -check`, `terraform validate`, `gofmt -l`, Linux `amd64` static VM binary cross-compilation, `go vet`, mocked `go test`, Python `py_compile`, and mocked `pytest` across all 8 labs.

### Important Cost & Lifecycle Notes
1. **API Enablement (`disable_on_destroy = false`):** Every `google_project_service` resource keeps APIs enabled upon `terraform destroy` so tearing down one lab never disrupts APIs used by subsequent labs in your shared sandbox project.
2. **GKE Standard (Lab 05) & Cloud SQL (Lab 07):** Both accrue hourly compute charges while running. Always run `terraform destroy` immediately after completing the lab. Cloud SQL instance names also carry up to a 7-day reuse cooldown after deletion, which Lab 07 avoids automatically via `random_id` suffixes.
3. **Cloud KMS KeyRings (Lab 06):** GCP does not permit deleting KMS KeyRings. Empty KeyRings cost **$0.00/month**, and Lab 06 configures `destroy_scheduled_duration = "86400s"` (24h minimum) with random suffixes so CryptoKey versions stop billing once destroyed and re-runs never collide.
