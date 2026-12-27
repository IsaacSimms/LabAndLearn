---
title: High-Signal GCP Associate Cloud Engineer (ACE) Hands-On Labs Suite
status: completed
updated: 2026-12-26
project: /Users/isaacsimms/Desktop/repos/LabAndLearn/AceCert(CloudEngineerCertFromGoogle)
---

# High-Signal GCP Associate Cloud Engineer (ACE) Hands-On Labs Suite

## TL;DR

Build a self-contained suite of **8 high-signal, hands-on Google Cloud ACE labs** under `docs/labs/`, combining real Terraform infrastructure, real Python workloads/clients, `gcloud`/`kubectl` operational workflows, and automated proof-of-completion verification (`verify.py` -> timestamped `evidence/receipt.md`). Each lab is 100% project-scoped for a personal standalone Gmail GCP account, runs from macOS with minimal local bloat (Cloud Build for container images, single `docs/labs/.venv`), and tears down cleanly within a ~$30 total ephemeral budget. The executing agent builds and statically validates every lab (including `terraform validate` via a repo-local binary and mocked `verify.py` unit tests) without ever running `terraform apply` against live GCP.

---

## Problem Statement

The repository currently contains strong study material — [ACE-Exam-Guide.md](../../ACE-Exam-Guide.md), ten domain research notes under [docs/research/](../research/), two practice exams and a cheat sheet under [docs/misc/](../misc/), and [WrongAnswerLog.md](./WrongAnswerLog.md) — but **zero hands-on lab infrastructure, runnable cloud workloads, or verifiable completion artifacts**.

Current-state constraints on the local machine (macOS):
- `gcloud`, `terraform`, `docker`, `kubectl`, and `uv` are **not** currently installed in `PATH`; `/usr/bin/python3` is available.
- No `docs/labs/` directory exists yet.
- The target GCP account is a **personal standalone Gmail account** (no GCP Organization or Folders), so any lab attempting to provision Organization Policies or Folders via Terraform will fail.
- Reading notes and practice exams alone does not build muscle memory for the 60% of the ACE exam that tests deploying, networking, securing, debugging, and operating live GCP workloads.

---

## Requirements

### Functional Requirements

1. **Suite Bootstrap & Safety Tooling (`docs/labs/00-setup.md` and `docs/labs/_shared/`):**
   - `docs/labs/00-setup.md` provides exact macOS setup instructions for installing `gcloud` and `terraform` (Homebrew or repo-local), authenticating ADC (`gcloud auth login` + `gcloud auth application-default login`), configuring a `$30` GCP Billing Budget alert, initializing the single `docs/labs/.venv`, and running a preflight check.
   - `docs/labs/_shared/env.sh.example` (and `terraform.tfvars.example`) defines `PROJECT_ID`, `REGION` (default `us-central1`), `ZONE` (default `us-central1-a`), and `SECONDARY_REGION` (default `us-east1`).
   - `docs/labs/_shared/audit_orphans.py` inspects the active GCP project via `gcloud` across Compute Engine VMs/disks/snapshots/IPs, Cloud NAT/Routers, Forwarding Rules, Cloud Run services, GKE clusters, Cloud SQL instances, GCS buckets, Pub/Sub topics/subscriptions, and Artifact Registry repos, reporting any lingering resources tagged `managed-by=ace-labs` (or matching the lab prefix) after teardown.
   - `docs/labs/_shared/project_helper.sh` provides optional `create` and `delete` commands for spinning up/unlinking/deleting a disposable lab project (with explicit warnings about personal Gmail project quotas and 30-day pending deletion).
   - `docs/labs/_shared/verify_common.py` provides shared helpers for running `gcloud`/`kubectl`/HTTP probes, collecting check results, writing timestamped `evidence/receipt.md`, prompting for optional Console screenshots, and appending a `terraform destroy` + orphan-audit verification block.

2. **Eight High-Signal ACE Labs under `docs/labs/`:**
   Each lab lives in its own directory (`docs/labs/lab-01-.../` through `docs/labs/lab-08-.../`) with a consistent structure:
   - `LAB.md` — Exam blueprint mapping, architecture diagram (ASCII or Mermaid), estimated time (45–60 min) and cost (cents to a few dollars), prerequisites, deploy steps, guided operational or break/fix tasks, **progressive hints** (collapsed `<details>` blocks that nudge without giving away exact answers), verification command, optional screenshot checklist (1–2 high-value Console views), and teardown steps.
   - `SOLUTION.md` — Separate spoiler-free solution guide containing exact diagnostic commands, exact fix commands/diffs, root-cause explanation, and concise ACE exam takeaways (including CLI/exam callouts for Org-level concepts that cannot be provisioned in a standalone project).
   - `terraform/` — Self-contained Terraform root configuration (`versions.tf`, `variables.tf`, `main.tf`, `outputs.tf`) using `var.project_id`, unique `random_id` suffixes for globally/temporally unique names, `google_project_service` with `disable_on_destroy = false`, and `managed-by = "ace-labs"` / `lab = "lab-XX"` labels where supported.
   - `app/` — Real, concise Python application or client code (only where the lab involves an application/client workload; never boilerplate filler).
   - `verify.py` — Automated verification script runnable via `docs/labs/.venv/bin/python verify.py` (with `--destroy-check` mode for post-teardown confirmation) that checks live GCP state and writes `evidence/receipt.md`.
   - `evidence/.gitkeep` — Directory where timestamped `receipt.md` and user-captured screenshots are saved.

3. **Exact 8-Lab Curriculum (Mix of Deploy-and-Operate and Targeted Break/Fix):**
   - **`lab-01-iam-sa-impersonation`** *(Section 4 — Access & Security | Break/Fix + Operate)*
     - Provisions custom IAM role, predefined role bindings with an IAM Condition (prefix/resource-scoped), two service accounts (`reader-sa`, `writer-sa`), a GCS bucket, and a Secret Manager secret.
     - Ships with an intentional least-privilege / impersonation gap (missing `roles/iam.serviceAccountTokenCreator` or overly broad basic role to replace).
     - Real Python client (`app/iam_probe.py`) authenticates via ADC + short-lived Service Account impersonation (zero static JSON keys) to test allowed vs. denied operations against GCS and Secret Manager.
     - Includes an exam callout comparing project IAM vs. Organization Policies (`roles/orgpolicy.policyAdmin` org-level grant + folder enforcement) and Billing IAM roles (`Project Billing Manager` vs. `Billing Account Administrator`).
   - **`lab-02-vpc-firewalls-nat-iap`** *(Sections 2.3 & 3.3 — Core Networking | Break/Fix)*
     - Provisions a custom-mode VPC with two regional subnets, Cloud Router + Cloud NAT, Private Google Access, two zero-external-IP Linux VMs running a lightweight Python HTTP status server (`app/server.py` via startup script), and **deliberately broken firewall/SSH rules** (missing IAP ingress `35.235.240.0/20`, missing `enable-oslogin=TRUE` or SA-targeted inter-VM allow rule).
     - Learner diagnoses and fixes private SSH via OS Login + IAP TCP forwarding, wires SA-based (not IP-based) inter-VM firewall rules, proves outbound-only internet access via Cloud NAT, performs a live non-disruptive subnet CIDR expansion (`gcloud compute networks subnets expand-ip-range`), and inspects VPC Flow Logs.
   - **`lab-03-compute-mig-lb-failover`** *(Sections 2.1, 2.3 & 3.1 — Compute Engine & Load Balancing | Break/Fix + Operate)*
     - Provisions an instance template (running a Python HTTP app returning instance name, zone, and health toggle), Regional Managed Instance Group (MIG) with autoscaling/autohealing, Global External Application Load Balancer, and an auxiliary VM + data disk for snapshot/resize practice (using compatible machine-series + disk type, e.g., `e2`/`n2` with `pd-balanced` plus an explicit ACE exam note/optional toggle for `n4` + `hyperdisk-balanced-high-availability`).
     - Ships with a **deliberately broken health-check firewall rule** (missing Google health-check probe ranges `130.211.0.0/22` and `35.191.0.0/16`) causing `502`/unhealthy backends; learner fixes the firewall, verifies traffic distribution across zones, triggers a rolling update and simulated instance failure, and snapshots/resizes a disk.
   - **`lab-04-cloud-run-eventarc-pubsub`** *(Sections 2.1 & 3.1 — Serverless & Event-Driven | Deploy & Operate + 1 Targeted Bug)*
     - Provisions Artifact Registry, a GCS upload bucket, a Pub/Sub topic + dead-letter topic, and two real Python FastAPI/Flask (or stdlib HTTP) services built via **Cloud Build (`gcloud builds submit`)**: (1) an HTTP ingest API publishing events to Pub/Sub, and (2) an event worker triggered by Pub/Sub push / Eventarc GCS object-finalize events.
     - Includes one targeted break/fix (e.g., missing `roles/run.invoker` for the Eventarc/Pub/Sub trigger service account or broken concurrency/env config), then guides the learner through deploying a new revision, splitting traffic `80/20`, inspecting Cloud Logging structured JSON entries, and rolling back to revision 1.
   - **`lab-05-gke-kubectl-workload-identity`** *(Sections 2.1, 3.1 & 4.2 — GKE & Workload Identity Federation | Break/Fix + Operate)*
     - Provisions a minimal single-zone **GKE Standard** cluster (1–2 small nodes, `--workload-pool=${project_id}.svc.id.goog`, `--workload-metadata=GKE_METADATA`), Artifact Registry, a private GCS bucket with a test object, and a Google Service Account (`app-gsa`) with `roles/storage.objectViewer`.
     - Deploys a real Python GCS-reader container (built via Cloud Build) into Kubernetes namespace `lab-app` under KSA `app-ksa` — **deliberately omitting the two-way WIF handshake** (`roles/iam.workloadIdentityUser` IAM binding + `iam.gke.io/gcp-service-account` KSA annotation) so the Pod logs `403`.
     - Learner diagnoses via `kubectl logs`/`describe`, completes both halves of the WIF binding, verifies successful GCS read without static keys, and practices `kubectl` Deployment scaling, HPA configuration, and Service inspection.
   - **`lab-06-storage-gcs-kms-lifecycle`** *(Sections 2.2 & 3.2 — Object Storage & Encryption | Deploy & Operate)*
     - Provisions a Cloud KMS KeyRing + CryptoKey (CMEK, `destroy_scheduled_duration = "86400s"`, safe teardown behavior documented because KeyRings cannot be deleted), grants GCS service agent `roles/cloudkms.cryptoKeyEncrypterDecrypter`, and creates a **configurable Dual-Region GCS bucket** (`--location=US`, `custom_placement_config = ["US-CENTRAL1", "US-EAST1"]`, `rpo = "ASYNC_TURBO"`), Uniform Bucket-Level Access, Object Versioning, Soft Delete retention, and Object Lifecycle rules (Nearline -> Coldline -> Delete).
     - Real Python storage client (`app/gcs_ops.py`) uploads versioned objects, inspects CMEK key metadata & RPO settings, generates and exercises a V4 Signed URL, deletes & restores a noncurrent object version, and proves UBLA behavior.
   - **`lab-07-databases-cloudsql-firestore-bigquery`** *(Sections 2.2 & 3.2 — Databases & Analytics | Deploy & Operate)*
     - Provisions a small **Cloud SQL PostgreSQL** instance (`db-f1-micro` or `db-custom-1-3840`, `deletion_protection = false`, random suffix), a **named Firestore Native database** (`delete_protection_state = "DELETE_PROTECTION_DISABLED"` so it never touches `(default)`), a GCS staging bucket, and a **BigQuery** dataset with a date-partitioned & clustered table.
     - Real Python client (`app/data_ops.py`) seeds sample order/event records into Cloud SQL, Firestore, and GCS -> BigQuery load job, queries each store, runs an on-demand Cloud SQL backup + restore check via `gcloud sql`, and executes **`bq query --dry_run`** comparisons showing bytes scanned (partitioned vs. unpartitioned / `SELECT *` vs. column pruning) to compute on-demand query cost.
   - **`lab-08-observability-logging-monitoring-peering`** *(Sections 3.3 & 3.4 — Operations, Peering & Diagnostics | Break/Fix + Operate)*
     - Provisions two custom-mode VPCs (`vpc-alpha`, `vpc-beta`) with **deliberately incomplete VPC Network Peering** (only one side peered, or missing custom route exchange / firewall rule), a Compute Engine VM with **Ops Agent** emitting metrics/logs, a small Python Cloud Run service emitting structured JSON logs + OpenTelemetry/Cloud Trace spans (`app/traced_api.py`), a **Log Router sink** exporting `severity>=ERROR` logs to BigQuery or GCS, a **log-based metric**, and a Cloud Monitoring **Alerting Policy**.
     - Learner completes peering + verifies private cross-VPC connectivity, runs a Python load/error-injection script to trigger latency traces and error logs, verifies the Log Sink export, observes the log-based metric/alert trigger, and inspects Cloud Trace.

4. **Index & Navigation (`docs/labs/README.md`):**
   - Master table of all 8 labs showing domain coverage, ACE blueprint sections, estimated time, estimated cost, lab mode (Operate vs. Break/Fix), and direct links to `00-setup.md` and each `lab-XX/LAB.md`.

### Non-Functional Requirements

1. **Zero Unattended Cost Leakage:** Every lab's Terraform sets `force_destroy = true` on GCS buckets and `deletion_protection = false` on databases so `terraform destroy` succeeds cleanly in one pass without manual console intervention; every lab documents expected hourly cost and ends with `terraform destroy` + `verify.py --destroy-check` + `audit_orphans.py`.
2. **Idempotent, Re-runnable Naming:** All globally unique or cooldown-bound GCP resources (GCS buckets, Cloud SQL instances, KMS KeyRings/Keys, Artifact Registry repos) use `random_id` suffixes to avoid naming collisions across repeated runs.
3. **Minimal Mac Footprint:** No Docker Desktop installation required; container images build remotely via Cloud Build (`gcloud builds submit`). Python tooling uses a single `docs/labs/.venv` with pinned `requirements.txt` (minimal dependencies: `pytest` for unit tests + lightweight `google-cloud-*` / `requests` only as needed).
4. **Static & Unit Verification Before Handoff:** Executing agent validates 100% of Terraform files (`terraform fmt -check`, `terraform init -backend=false && terraform validate`) and 100% of Python files (`py_compile` + mocked `pytest` suite covering `_shared/` and all 8 `verify.py` scripts) before completing.

---

## Constraints

- **Output location:** All lab files, shared helpers, and lab guides MUST live under `/Users/isaacsimms/Desktop/repos/LabAndLearn/AceCert(CloudEngineerCertFromGoogle)/docs/labs/`.
- **No live GCP mutations by the executing agent:** Carbon MUST NOT run `terraform apply`, `gcloud` resource-creation commands, or mutate any live GCP account during build/validation.
- **Personal standalone GCP account only:** No Terraform module may require a GCP Organization ID, Folder ID, Organization Policy API (`google_org_policy_policy`), or Shared VPC Host Project attachment. Cover Org Policies and cross-org Billing via concise ACE exam callout boxes instead.
- **No Docker on macOS:** Labs 04, 05, and 08 MUST build container images via GCP Cloud Build (`gcloud builds submit`) directly into Artifact Registry rather than requiring local `docker build`.
- **No hand-authoring boilerplate for the learner:** Terraform and Python code must be complete and ready to run (with only clean, intentional, well-scoped break/fix defects where specified).
- **Spoiler isolation:** Exact break/fix solutions MUST live in each lab's `SOLUTION.md`, never exposed uncollapsed in `LAB.md`.
- **Repo-scoped tooling:** If `terraform` is not already in `PATH` on this Mac, the executing agent may download a pinned macOS `terraform` binary into gitignored `docs/labs/.bin/terraform` solely to run `terraform fmt`/`validate`; do not install global system packages unasked.
- **Gitignore hygiene:** `docs/labs/.gitignore` MUST ignore `.bin/`, `.venv/`, `**/.terraform/`, `**/*.tfstate*`, `**/terraform.tfvars`, `env.sh`, and `**/__pycache__/`, while preserving `**/evidence/` so receipts and screenshots can be retained.

---

## Key Decisions

> **Decision:** Place the entire lab suite under `/Users/isaacsimms/Desktop/repos/LabAndLearn/AceCert(CloudEngineerCertFromGoogle)/docs/labs/` with each lab in its own folder and Markdown file (`lab-XX-.../LAB.md`).
> **Rationale:** Keeps all ACE prep material, Terraform, Python workloads, and completion evidence cleanly grouped inside the existing study repo without cluttering other directories.
> **Alternatives considered:** Creating a separate top-level repository; flat markdown-only lab guides without runnable code.

> **Decision:** Target a personal standalone Gmail GCP account (no Organization/Folders) with 100% project-scoped Terraform and an ephemeral spend budget up to ~$30 total across all labs, destroyed after each lab.
> **Rationale:** Real GCP APIs build genuine ACE muscle memory while immediate `terraform destroy` keeps spend minimal; project-scoping prevents guaranteed `apply` failures on Org Policies and Folders, which are instead reinforced via targeted CLI/exam callouts.
> **Alternatives considered:** Strict $0 Always-Free only (excludes Cloud SQL, Cloud NAT, Load Balancers, GKE, Dual-Region GCS); local-only emulators (cannot teach real IAM/VPC/Cloud Run); live Org Policy labs (requires Google Workspace / Cloud Identity Organization).

> **Decision:** Make all labs project-agnostic (`var.project_id`), defaulting to 1 reused sandbox GCP project with `terraform destroy` + post-destroy orphan-resource audit, plus optional `create`/`delete` project helper scripts for heavy labs.
> **Rationale:** Personal Gmail GCP accounts enforce low project-creation quotas (often 5–12, with 30-day pending deletion) and require 3–5 minutes of API enablement per brand-new project; defaulting to one sandbox project avoids quota lockouts while still letting the learner spin up a disposable project whenever desired.
> **Alternatives considered:** Mandatory fresh GCP project per lab; strictly disallowing per-lab projects.

> **Decision:** Run all labs from this Mac using `gcloud`, `terraform`, GCP Cloud Build (`gcloud builds submit` -> Artifact Registry, zero Docker on Mac), and a single repo-scoped `docs/labs/.venv`.
> **Rationale:** Preserves a clean local git/IDE workflow while minimizing Mac bloat (no Docker Desktop, no scattered global Python packages).
> **Alternatives considered:** GCP Cloud Shell only; running from the repurposed Linux laptop over SSH; installing Docker Desktop locally; separate `.venv` per lab.

> **Decision:** Use a mix of deploy-and-operate and targeted break/fix labs with real runnable Python apps/clients (no hand-writing Python or Terraform from scratch), progressive hints in `LAB.md`, and exact fixes/exam takeaways in a separate `SOLUTION.md`.
> **Rationale:** Maximizes ACE exam preparation value per hour without bogging down in boilerplate authoring or accidentally spoiling break/fix exercises.
> **Alternatives considered:** Guided build-from-scratch labs; 100% break/fix labs; single Markdown file with inline final answers.

> **Decision:** Build an 8-lab high-signal ACE curriculum covering all 4 official exam domains (not restricted to `WrongAnswerLog.md`), using minimal single-zone GKE Standard for Lab 05.
> **Rationale:** Eight 45–60 minute labs hit every high-weight ACE service and operational skill across IAM, Networking, Compute/LB, Serverless/Events, GKE/WIF, Storage/CMEK, Databases/BigQuery, and Observability/Peering; GKE Standard explicitly exposes node pools and `--workload-pool`/`--workload-metadata=GKE_METADATA` flags tested on ACE.
> **Alternatives considered:** 4-lab narrow `WrongAnswerLog.md`-only suite; 6-lab merged suite; 10-lab expanded suite; GKE Autopilot for Lab 05.

> **Decision:** Capture proof of completion via an automated `verify.py` per lab querying live GCP state -> timestamped `evidence/receipt.md`, prompts for 1–2 optional Console screenshots saved under `evidence/`, and logged clean `terraform destroy` verification.
> **Rationale:** Produces concrete, revisitable proof that each lab worked end-to-end and enforces cost-safe teardown.
> **Alternatives considered:** Manual Markdown checklist only; automated CLI receipt without screenshot prompts.

> **Decision:** Carbon validates all deliverables offline without running `terraform apply` against live GCP, using a repo-local `terraform` binary in gitignored `docs/labs/.bin/` (or PATH `terraform`) for `terraform fmt -check` + `terraform init -backend=false && terraform validate`, plus `python3 -m py_compile` and mocked `pytest` unit tests for every `verify.py` and Python app.
> **Rationale:** Guarantees zero HCL syntax/schema errors and verified Python logic before handoff without touching live GCP billing or installing global packages onto the Mac.
> **Alternatives considered:** Carbon installing Homebrew packages globally; skipping `terraform validate` altogether.

---

## Deferred

- Live Organization Policy (`constraints/compute.vmExternalIpAccess`, `constraints/gcp.resourceLocations`), Folder hierarchy, and Shared VPC Host/Service Project Terraform labs (requires a Google Workspace / Cloud Identity GCP Organization).
- High-cost managed database clusters (Cloud Spanner, Cloud Bigtable, AlloyDB, Managed Service for Apache Kafka) — covered conceptually via [docs/research/ace-databases-analytics-messaging.md](../research/ace-databases-analytics-messaging.md) rather than live $50–$500/mo nodes.
- Hybrid Linux laptop (`k3s` / RTX 3050 batch runner) integration and WireGuard VPN into GCP — deferred until after ACE exam / MCS Semester 1 kickoff.
- Local Docker build workflows on macOS.

---

## Reference Files

Read these before authoring lab guides, flags, and exam callouts so every command and exam takeaway matches the verified 4-section ACE blueprint:
- [ACE-Exam-Guide.md](../../ACE-Exam-Guide.md)
- [docs/research/ace-exam-shape-and-study-guide.md](../research/ace-exam-shape-and-study-guide.md)
- [docs/research/ace-iam-identity-service-accounts.md](../research/ace-iam-identity-service-accounts.md)
- [docs/research/ace-networking-and-ngfw.md](../research/ace-networking-and-ngfw.md)
- [docs/research/ace-compute-engine-vm-storage.md](../research/ace-compute-engine-vm-storage.md)
- [docs/research/ace-gke-cloud-run-event-driven.md](../research/ace-gke-cloud-run-event-driven.md)
- [docs/research/ace-storage-and-data-transfer.md](../research/ace-storage-and-data-transfer.md)
- [docs/research/ace-databases-analytics-messaging.md](../research/ace-databases-analytics-messaging.md)
- [docs/research/ace-observability-diagnostics-health.md](../research/ace-observability-diagnostics-health.md)
- [docs/research/ace-org-projects-billing.md](../research/ace-org-projects-billing.md)
- [docs/artifacts/WrongAnswerLog.md](./WrongAnswerLog.md)

---

## Implementation Phases

### Phase 1: Suite Scaffold, Shared Tooling & Bootstrap Docs
**Objective:** Establish the `docs/labs/` directory layout, gitignore hygiene, Mac setup guide, shared Python verification framework, orphan-resource auditor, and validation harness.

**Tasks:**
1. Create `docs/labs/.gitignore`, `docs/labs/README.md` (master index), `docs/labs/00-setup.md` (Mac Homebrew install for `gcloud`/`terraform`, `docs/labs/.venv` setup, ADC auth, `$30` GCP Billing Budget creation steps, and preflight checks), and `docs/labs/requirements.txt`.
2. Create `docs/labs/_shared/env.sh.example`, `docs/labs/_shared/terraform.tfvars.example`, `docs/labs/_shared/project_helper.sh` (optional disposable project create/delete with billing unlink & quota warnings), `docs/labs/_shared/audit_orphans.py`, and `docs/labs/_shared/verify_common.py` (check runner, timestamped `evidence/receipt.md` writer, screenshot prompt formatter, `--destroy-check` helper).
3. Create `docs/labs/_shared/validate_all.sh` that locates `terraform` (PATH or `docs/labs/.bin/terraform`), runs `terraform fmt -check -recursive` and `terraform init -backend=false && terraform validate` across every `lab-*/terraform`, compiles all Python files (`py_compile`), and runs `pytest` on `docs/labs/tests/`.
4. Provision a repo-local macOS `terraform` binary in gitignored `docs/labs/.bin/terraform` (if `terraform` is absent from PATH) and initialize `docs/labs/.venv` with `docs/labs/requirements.txt` so all later phases validate cleanly.

**Acceptance Criteria:**
- [x] `docs/labs/00-setup.md`, `docs/labs/README.md`, `docs/labs/.gitignore`, and all `_shared/` files exist and are executable where appropriate.
- [x] `docs/labs/_shared/validate_all.sh` runs cleanly (exit code 0) with mocked unit tests covering `verify_common.py` and `audit_orphans.py`.
- [x] `docs/labs/.bin/` and `docs/labs/.venv/` are listed in `docs/labs/.gitignore`.

### Phase 2: Identity & Core Networking Labs (Labs 01–02)
**Objective:** Build Labs 01 and 02 covering IAM least privilege/impersonation and the core GCP networking stack (Custom VPC, SA firewalls, Cloud NAT, OS Login + IAP, subnet resize).

**Tasks:**
1. Build `docs/labs/lab-01-iam-sa-impersonation/` (`LAB.md`, `SOLUTION.md`, `terraform/`, `app/iam_probe.py`, `verify.py`, `evidence/.gitkeep`). Ensure the intentional IAM/impersonation gap is cleanly fixable via `gcloud`, `app/iam_probe.py` uses short-lived impersonated credentials (zero JSON keys), and `SOLUTION.md` includes Org Policy & Billing IAM exam callouts.
2. Build `docs/labs/lab-02-vpc-firewalls-nat-iap/` (`LAB.md`, `SOLUTION.md`, `terraform/`, `app/server.py`, `verify.py`, `evidence/.gitkeep`). Ensure VMs have zero external IPs, startup script serves `app/server.py`, intentional firewall/OS Login/IAP defects are cleanly fixable via `gcloud`, and `LAB.md` walks through subnet CIDR expansion and VPC Flow Logs.
3. Add mocked unit tests in `docs/labs/tests/` for Lab 01 and Lab 02 `verify.py` (both pass and fail paths, plus `--destroy-check`) and Python app modules.

**Acceptance Criteria:**
- [x] Both `lab-01` and `lab-02` pass `terraform fmt -check` and `terraform init -backend=false && terraform validate`.
- [x] Both `verify.py` scripts and Python apps compile cleanly (`py_compile`) and pass mocked `pytest` tests.
- [x] Neither `LAB.md` contains uncollapsed exact fix commands (solutions live exclusively in `SOLUTION.md`).

### Phase 3: Compute, Load Balancing & Serverless Event-Driven Labs (Labs 03–04)
**Objective:** Build Labs 03 and 04 covering Compute Engine MIGs + Global HTTP(S) Load Balancing (health-check break/fix) and Python Cloud Run + Pub/Sub + Eventarc via Cloud Build.

**Tasks:**
1. Build `docs/labs/lab-03-compute-mig-lb-failover/` (`LAB.md`, `SOLUTION.md`, `terraform/`, `app/status_server.py`, `verify.py`, `evidence/.gitkeep`). Ensure Global External Application Load Balancer -> Regional MIG has a deliberately missing health-check firewall rule (`130.211.0.0/22`, `35.191.0.0/16`), includes a VM disk snapshot/resize drill using a compatible machine-type/disk pairing (plus Hyperdisk HA ACE exam callout), and tests rolling update + failover recovery.
2. Build `docs/labs/lab-04-cloud-run-eventarc-pubsub/` (`LAB.md`, `SOLUTION.md`, `terraform/`, `app/ingest_api/`, `app/event_worker/`, `verify.py`, `evidence/.gitkeep`). Include `Dockerfile` + `requirements.txt` for both Python services built via `gcloud builds submit` into Artifact Registry (zero local Docker), wire Pub/Sub + Eventarc GCS trigger with one intentional IAM/invoker break/fix, and guide revision deploy + 80/20 traffic splitting + rollback.
3. Add mocked unit tests for Lab 03 and Lab 04 `verify.py` and Python apps (including HTTP handler tests for `status_server.py`, `ingest_api`, and `event_worker`).

**Acceptance Criteria:**
- [x] Both `lab-03` and `lab-04` pass `terraform fmt -check` and `terraform validate`.
- [x] Both Cloud Run services have valid `Dockerfile`s and `gcloud builds submit` commands targeting Artifact Registry (no local `docker` commands required).
- [x] All Python apps and `verify.py` scripts pass `py_compile` and mocked `pytest` tests.

### Phase 4: GKE Workload Identity & Object Storage/CMEK Labs (Labs 05–06)
**Objective:** Build Labs 05 and 06 covering GKE Standard + Workload Identity Federation break/fix and GCS Dual-Region Turbo Replication + Lifecycle + Signed URLs + Cloud KMS CMEK.

**Tasks:**
1. Build `docs/labs/lab-05-gke-kubectl-workload-identity/` (`LAB.md`, `SOLUTION.md`, `terraform/`, `k8s/`, `app/gcs_reader/`, `verify.py`, `evidence/.gitkeep`). Configure minimal single-zone GKE Standard with `--workload-pool` and `GKE_METADATA`, Artifact Registry, Cloud Build image build, and a Kubernetes manifest deploying `gcs_reader` under KSA `app-ksa` in namespace `lab-app` **without** the two-way WIF binding so the learner diagnoses `403` and wires both `roles/iam.workloadIdentityUser` and the KSA annotation, followed by `kubectl` HPA/scaling/log ops.
2. Build `docs/labs/lab-06-storage-gcs-kms-lifecycle/` (`LAB.md`, `SOLUTION.md`, `terraform/`, `app/gcs_ops.py`, `verify.py`, `evidence/.gitkeep`). Provision KMS KeyRing/CryptoKey (`destroy_scheduled_duration = "86400s"`, unique random suffix, teardown note), GCS service agent KMS IAM binding, and a configurable Dual-Region (`US`, `US-CENTRAL1` + `US-EAST1`, `rpo = "ASYNC_TURBO"`) bucket with UBLA, Versioning, Soft Delete, and Lifecycle rules. Ensure `app/gcs_ops.py` exercises uploads, CMEK inspection, V4 Signed URLs, and version restore.
3. Add mocked unit tests for Lab 05 and Lab 06 `verify.py` and Python apps.

**Acceptance Criteria:**
- [x] Both `lab-05` and `lab-06` pass `terraform fmt -check` and `terraform validate`.
- [x] Lab 05 Terraform explicitly enables GKE Workload Identity (`workload_identity_config` + `workload_metadata_config { mode = "GKE_METADATA" }`) and omits the GSA/KSA binding for the break/fix exercise.
- [x] Lab 06 Terraform sets `force_destroy = true`, `rpo = "ASYNC_TURBO"`, `custom_placement_config`, `uniform_bucket_level_access = true`, and safe KMS destroy duration (`86400s`).
- [x] All Python apps and `verify.py` scripts pass `py_compile` and mocked `pytest` tests.

### Phase 5: Databases/BigQuery & Observability/Peering Labs (Labs 07–08)
**Objective:** Build Labs 07 and 08 covering Cloud SQL + Firestore + BigQuery dry-run cost control and VPC Peering + Ops Agent + Log Sinks + Alerts + Cloud Trace.

**Tasks:**
1. Build `docs/labs/lab-07-databases-cloudsql-firestore-bigquery/` (`LAB.md`, `SOLUTION.md`, `terraform/`, `app/data_ops.py`, `verify.py`, `evidence/.gitkeep`). Provision small Cloud SQL Postgres (`deletion_protection = false`, random suffix), named Firestore Native DB (`DELETE_PROTECTION_DISABLED`), GCS staging bucket, and BigQuery dataset with partitioned/clustered table. Ensure `app/data_ops.py` loads/queries across all three stores and `LAB.md` runs Cloud SQL backup/restore and `bq query --dry_run` bytes-scanned cost drills.
2. Build `docs/labs/lab-08-observability-logging-monitoring-peering/` (`LAB.md`, `SOLUTION.md`, `terraform/`, `app/traced_api/`, `app/load_gen.py`, `verify.py`, `evidence/.gitkeep`). Provision two custom VPCs with one-sided broken VPC Network Peering, VM with Ops Agent, Cloud Run Python app built via Cloud Build emitting structured JSON logs + Cloud Trace spans, Log Router sink (`severity>=ERROR`), log-based metric, and Cloud Monitoring Alerting Policy.
3. Add mocked unit tests for Lab 07 and Lab 08 `verify.py` and Python apps.

**Acceptance Criteria:**
- [x] Both `lab-07` and `lab-08` pass `terraform fmt -check` and `terraform validate`.
- [x] Lab 07 Terraform uses a named Firestore database (never `(default)`), `deletion_protection = false` on Cloud SQL, and random suffixes for clean re-runs.
- [x] Lab 08 Terraform deliberately omits the reciprocal VPC peering leg for the break/fix exercise and wires Log Sink + log-based metric + Alerting Policy.
- [x] All Python apps and `verify.py` scripts pass `py_compile` and mocked `pytest` tests.

### Phase 6: End-to-End Suite Validation & Documentation Audit
**Objective:** Verify the entire suite as a coherent, self-consistent deliverable ready for the learner's first session.

**Tasks:**
1. Update `docs/labs/README.md` with accurate paths, domain matrix, estimated durations/costs, and quickstart commands.
2. Run `docs/labs/_shared/validate_all.sh` across all 8 labs and `_shared/` modules; fix any formatting, schema, lint, or test failure until exit code is 0.
3. Audit every `LAB.md` and `SOLUTION.md` for: (a) accurate relative links, (b) zero live Org-level Terraform dependencies, (c) zero local Docker commands, (d) clear `terraform destroy` + `verify.py --destroy-check` + `audit_orphans.py` teardown blocks, and (e) clean spoiler separation.

**Acceptance Criteria:**
- [x] `docs/labs/_shared/validate_all.sh` exits 0 with all 8 `terraform validate` checks and the full `pytest` suite passing.
- [x] Zero broken internal links across `docs/labs/README.md`, `00-setup.md`, and all 8 `LAB.md` / `SOLUTION.md` files.
- [x] No live GCP commands were executed and no `.tfstate` or credentials files exist anywhere in the repo.

---

## Testing Strategy

All validation runs **offline without touching live GCP**:
- **Terraform:** `terraform fmt -check -recursive docs/labs/` and `terraform init -backend=false && terraform validate` inside each `lab-01`..`lab-08` `terraform/` directory using `terraform` in PATH or gitignored `docs/labs/.bin/terraform`.
- **Python syntax:** `python3 -m py_compile` over every `.py` file in `docs/labs/_shared/`, `docs/labs/lab-*/app/`, and `docs/labs/lab-*/verify.py`.
- **Unit tests (`pytest` under `docs/labs/.venv`):**
  - Mock `subprocess.run` (`gcloud`/`kubectl`/`bq`) and HTTP calls for every `verify.py` to test: (1) all-pass receipt generation (`evidence/receipt.md` structure + timestamps), (2) partial-fail exit code and actionable diagnostic output, and (3) `--destroy-check` mode.
  - Unit-test core Python handlers (`app/status_server.py`, `app/ingest_api`, `app/event_worker`, `app/gcs_reader`, `app/traced_api`) with mocked GCP clients so runtime crashes are caught before deployment.
  - Unit-test `_shared/audit_orphans.py` against sample `gcloud` JSON fixtures (clean project vs. orphaned VM/bucket/cluster).

---

## Rollback / Risk Notes

- **Cloud KMS non-deletable KeyRings (Lab 06):** GCP does not allow deleting KMS KeyRings; empty KeyRings cost $0, and key versions scheduled for destruction (`86400s` minimum) stop billing once destroyed. Lab 06 Terraform must use a random suffix and document this clearly so `terraform destroy` never surprises the learner.
- **Cloud SQL name cooldown & cost (Lab 07):** Cloud SQL instance names cannot be reused for up to 7 days after deletion and bill hourly while running. Always use random suffixes, set `deletion_protection = false`, and run `terraform destroy` immediately after completing the lab.
- **GKE Standard control plane & node hourly cost (Lab 05):** Even a minimal 1-node single-zone cluster incurs hourly node cost (plus cluster management fee beyond 1 free zonal cluster). `LAB.md` must place a prominent teardown reminder at the top and bottom.
- **API enablement in shared sandbox project:** Always set `disable_on_destroy = false` on every `google_project_service` resource so tearing down one lab never breaks active APIs needed by subsequent labs.

---

## Progress

- [x] Phase 1: Suite scaffold, `00-setup.md`, `_shared/` tooling (`verify_common.py`, `audit_orphans.py`, `project_helper.sh`, `validate_all.sh`), gitignore, and local validation setup
- [x] Phase 2: Lab 01 (`lab-01-iam-sa-impersonation`) and Lab 02 (`lab-02-vpc-firewalls-nat-iap`) + mocked unit tests
- [x] Phase 3: Lab 03 (`lab-03-compute-mig-lb-failover`) and Lab 04 (`lab-04-cloud-run-eventarc-pubsub`) + mocked unit tests
- [x] Phase 4: Lab 05 (`lab-05-gke-kubectl-workload-identity`) and Lab 06 (`lab-06-storage-gcs-kms-lifecycle`) + mocked unit tests
- [x] Phase 5: Lab 07 (`lab-07-databases-cloudsql-firestore-bigquery`) and Lab 08 (`lab-08-observability-logging-monitoring-peering`) + mocked unit tests
- [x] Phase 6: Final `README.md`, full `validate_all.sh` green run, and spoiler/link/safety audit

---

## Cold-start

> Read `docs/artifacts/ace-gcp-labs-suite.md` and execute the plan to build the 8-lab GCP ACE suite under `docs/labs/`. Honor all **Constraints** and **Key Decisions** — do not re-litigate settled choices or run `terraform apply` against live GCP. Reference the verified study notes listed under **Reference Files** so flags and exam callouts match the current 4-section ACE blueprint. Start at the first unchecked item in **Progress**, update **Progress** and frontmatter `status`/`updated` as you complete each phase, and run `docs/labs/_shared/validate_all.sh` before finishing. Only stop to ask if an unexpected blocker contradicts a stated constraint.
