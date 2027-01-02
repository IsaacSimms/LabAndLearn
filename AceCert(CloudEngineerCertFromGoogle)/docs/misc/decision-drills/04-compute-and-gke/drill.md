# Closed-Book Decision Drill — 04: Compute, GKE, Event-Driven, IaC & AI Dev Platforms

> **Closed-book rules:** Target **~25 minutes**. Keep [decision-matrix.md](./decision-matrix.md) closed until you finish all three stages, and do not scroll past the `---` divider until you have committed your answers in writing. Open [decision-matrix.md](./decision-matrix.md) afterward to review any misses.

---

## Stage 1: Blank-Page Matrix Recall (14 Rows)

Fill in both blank columns from memory before checking the Answer Key.

| # | Compute / GKE / IaC Scenario | GCP Service or Mechanism | Key Flag / Constraint |
| :-: | :--- | :--- | :--- |
| 1 | Stateless containerized REST API with spiky traffic needing scale-to-zero and 90/10 canary splits across revisions | ___ | ___ |
| 2 | Containerized database schema-migration script that runs once for 15 minutes and exits (no HTTP listener) | ___ | ___ |
| 3 | Always-on containerized pull consumer polling an external message broker 24/7 with no HTTP ingress | ___ | ___ |
| 4 | Production multi-turn AI agent (ADK/LangGraph) needing built-in Sessions, Memory Bank, and Evaluation | ___ | ___ |
| 5 | Fault-tolerant batch genomics VMs accepting preemption anytime for up to 91% savings with no 24-hour runtime limit | ___ | ___ |
| 6 | Exact vCPU-to-RAM ratio (4 vCPUs, 20 GiB RAM) on a general-purpose N2 VM to avoid wasting per-core software licenses | ___ | ___ |
| 7 | Multi-zone autohealing web fleet rolling out immutable OS updates with no single-zone point of failure | ___ | ___ |
| 8 | Automated nightly single-disk disaster-recovery backups surviving source disk deletion | ___ | ___ |
| 9 | Crash-consistent clone of an entire VM together with all 4 attached disks, labels, and metadata | ___ | ___ |
| 10 | Out-of-band interactive boot/GRUB console after a bad `sshd_config` or firewall rule locks out SSH and IAP | ___ | ___ |
| 11 | Fixing `ImagePullBackOff` / `403 Forbidden` when a GKE cluster pulls private container images from Artifact Registry | ___ | ___ |
| 12 | Automatically creating a brand-new GPU node pool in GKE Standard when Pending Pods request L4 GPUs | ___ | ___ |
| 13 | Declaring both GKE Deployments and backing Cloud SQL/Pub/Sub resources as Kubernetes YAML with continuous drift reconciliation | ___ | ___ |
| 14 | Browser-accessible Code-OSS / JetBrains IDEs inside a private VPC / VPC-SC perimeter so source code never touches laptops | ___ | ___ |

---

## Stage 2: "One-Constraint Flip" Pairs (6 Pairs = 12 Prompts)

Each pair changes **one decisive constraint**. State the exact service, mechanism, or flag for **A** and **B**, and name the trigger that flipped the answer.

### Pair 1 — Cloud Run Execution Models
- **1A:** A municipal transit agency containerizes a Python fare-calculator that receives bursts of HTTPS REST requests from station kiosks during rush hour and receives zero traffic between midnight and 5 AM. They want zero VM/cluster management, scale-to-zero, and weighted canary rollouts across revisions.
- **1B:** The same transit agency packages a separate Python container that wakes up at 2 AM, aggregates the previous day's turnstile logs from Cloud Storage for 18 minutes, writes a Parquet summary file, and exits cleanly with status code `0` without serving HTTP traffic.

### Pair 2 — Compute Engine Disk Snapshots
- **2A:** Before running a risky index-rebuild script on a 2 TiB bioinformatics disk (`genome-data-01`), an administrator wants a recovery point created in seconds for immediate in-place rollback if the script corrupts data, accepting that it does not survive deletion of the source disk or a zonal outage.
- **2B:** Compliance requires retaining monthly point-in-time copies of that exact same 2 TiB disk for 5 years at the lowest possible storage cost, surviving both source disk deletion and zonal failure, with slow restore times acceptable.

### Pair 3 — Accelerators (GPUs vs. TPUs) & GCE Launch Flags
- **3A:** An autonomous-drone team fine-tunes a PyTorch perception model containing hand-written CUDA C++ extensions and heavy conditional branching on a Compute Engine `g2-standard-8` VM (NVIDIA L4). Which accelerator family and `gcloud compute instances create` flags are required (and which flag must be omitted)?
- **3B:** A meteorology research team trains a 40-billion-parameter weather Transformer using JAX/XLA with massive uniform batch sizes, pure dense matrix multiplications, and zero custom ops inside a 3-week training loop. Which accelerator family and host maintenance policy should they use?

### Pair 4 — GKE Identity Boundaries (Image Pulls vs. Pod API Calls)
- **4A:** A newly deployed microservice in a GKE Standard cluster (`ledger-gke`) enters `ImagePullBackOff` (`403 Forbidden`) when pulling its private container image from an Artifact Registry repository in a shared tooling project. Which identity must be granted `roles/artifactregistry.reader`?
- **4B:** Once the image pulls and the container starts running, the application code inside that same Pod gets `403 Forbidden` when calling Secret Manager to read a third-party webhook token. Which least-privilege identity mechanism should be granted `roles/secretmanager.secretAccessor`?

### Pair 5 — GKE Pod Autoscalers
- **5A:** A concert-ticketing API on GKE Standard handles predictable afternoon flash sales where request traffic spikes 8× and CPU utilization across its 4 stateless Pods exceeds 80%, while existing nodes still have abundant spare capacity. Which GKE autoscaler should handle this surge?
- **5B:** The same ticketing platform runs a single-replica legacy catalog-indexer Pod that cannot run multiple copies concurrently, yet keeps crashing with `OOMKilled` as the venue catalog grows larger each month. Which GKE autoscaler should resize its container resource allocations?

### Pair 6 — Kubernetes Packaging vs. K8s-Native Cloud IaC
- **6A:** A telecom team deploys a 12-microservice billing application onto GKE across dev, staging, and prod clusters. They want to bundle all Kubernetes Deployments, Services, and ConfigMaps into versioned, parameterized release packages stored in Artifact Registry OCI repositories with single-command upgrades and rollbacks.
- **6B:** The same telecom team wants developers using Argo CD and `kubectl` to declare backing **Google Cloud infrastructure** (Cloud SQL instances, Pub/Sub topics, IAM bindings) inside Git alongside their app manifests so any manual Console drift is automatically reverted.

---

## Stage 3: ACE-Style Tie-Breaker MCQs (10 Questions)

*Questions 1–8 are single-select (choose one). Questions 9–10 are multi-select (**Choose two**).*

### Question 1
A smart-grid energy utility is deploying three new serverless/AI workloads on Google Cloud with minimal infrastructure operations:
1. A continuously running containerized ingester with **no HTTP server** that connects outbound 24/7 to pull raw meter frames from an external AMQP/MQTT broker.
2. A conversational field-technician diagnostic AI agent built with LangChain requiring serverless scaling, persistent multi-turn **Sessions**, **Memory Bank**, and built-in evaluation metrics.
3. A lightweight single-purpose Python handler triggered automatically whenever a field engineer uploads a transformer inspection photo to a Cloud Storage bucket.

Which trio of Google Cloud services best matches workloads #1, #2, and #3?
- A. #1 **Cloud Run Job**; #2 **Cloud Run Service**; #3 **Compute Engine Spot VM**
- B. #1 **Cloud Run Worker Pool**; #2 **Agent Runtime on Gemini Enterprise Agent Platform**; #3 **Cloud Run functions**
- C. #1 **Cloud Run Service**; #2 **Gemini Enterprise Agent Platform Workbench**; #3 **Cloud Run Worker Pool**
- D. #1 **GKE Autopilot CronJob**; #2 **Cloud Run functions**; #3 **Cloud Run Job**

### Question 2
A hospitality booking platform runs its stateless web frontend on a regional Managed Instance Group (`booking-mig`) in `europe-west1` using instance template `web-tpl-v4`. The startup script in `web-tpl-v4` takes **210 seconds** to download rate tables and warm caches before port `8080` responds `200 OK`. After enabling HTTP autohealing with `--initial-delay=60`, `booking-mig` enters a loop terminating and recreating every newly booted VM before it serves traffic. Separately, an engineer tries to edit `web-tpl-v4` in place to fix an environment variable typo. What should you do?
- A. Edit `web-tpl-v4` in place using `gcloud compute instance-templates update`, and disable autohealing permanently so startup scripts can finish.
- B. Convert `booking-mig` into a **Stateful MIG** so existing VMs never restart on failed health checks, and run horizontal CPU autoscaling on the Stateful MIG.
- C. Increase the MIG autohealing **`--initial-delay`** above 210 seconds (e.g., `300`), and create a **new immutable instance template** (`web-tpl-v5`) followed by a rolling update (`rolling-action start-update`) because instance templates cannot be modified in place.
- D. Replace the regional MIG with an Unmanaged Instance Group so you can mutate template environment variables on live VMs without recreating them.

### Question 3
A university climate lab operates 180 mixed Linux and Windows Compute Engine VMs in `us-west1` and also plans a fault-tolerant **36-hour** Monte Carlo weather simulation on `e2-standard-8` **Spot VMs** that checkpoints progress to Cloud Storage every 10 minutes. The lab needs centralized monthly OS patching plus installed-package/vulnerability reporting across the 180 VMs, and wants to verify whether Spot VMs can run a 36-hour simulation. Which approach is accurate?
- A. Use **VM Manager** (`gcloud compute os-config` Patch and OS Inventory) for fleet patching and package reporting; launch the simulation with `--provisioning-model=SPOT` and `--maintenance-policy=TERMINATE`—Spot VMs have **no 24-hour maximum runtime cap** and can finish a 36-hour run unless capacity is reclaimed.
- B. Use **OS Login** for automated Windows/Linux OS patching; split the simulation into two 18-hour phases because Spot VMs automatically terminate at a hard 24-hour limit.
- C. Use **Ops Agent** to apply monthly Windows and Linux patches; launch the Spot VMs with `--maintenance-policy=MIGRATE` so host maintenance never interrupts the 36-hour simulation.
- D. Use **VM Manager** for Linux patching only (Windows is unsupported); upgrade from `e2-standard-8` (8 GiB RAM) to `e2-standard-32` because Spot pricing is unavailable on `E2` machine types.

### Question 4
An architectural 3D-rendering firm is launching two specialized Compute Engine workloads:
1. Interactive NVIDIA RTX virtual workstation VMs on **`g2-standard-16`** (NVIDIA L4 GPUs) for real-time lighting and shading previews.
2. An in-memory CAD geometry solver that strictly needs **2 vCPUs** and **20 GiB of RAM** on the `N2` machine series (exceeding standard N2 memory-to-vCPU ratios) to minimize per-vCPU commercial license fees.

Which pair of `gcloud compute instances create` configurations is valid?
- A. #1 `--machine-type=g2-standard-16 --accelerator=type=nvidia-l4,count=1 --maintenance-policy=MIGRATE`; #2 `--machine-type=n2-standard-2 --memory=20GB`
- B. #1 `--machine-type=g2-standard-16 --maintenance-policy=TERMINATE` *(omitting `--accelerator`, because GPUs are pre-attached on G2)*; #2 `--machine-type=n2-custom-2-20480-ext`
- C. #1 `--machine-type=g2-standard-16 --maintenance-policy=MIGRATE`; #2 `--machine-type=c4-custom-2-20480-ext`
- D. #1 `--machine-type=n1-standard-16 --maintenance-policy=TERMINATE` *(no `--accelerator` needed on N1)*; #2 `--machine-type=n2-custom-2-20480` *(without `-ext`)*

### Question 5
A maritime logistics company is designing a new GKE cluster and workload topology. The platform requires:
- A single-zone dev cluster to reduce control-plane and cross-zone costs while testing custom Linux kernel parameters and a privileged host-level security agent.
- A Kubernetes workload controller guaranteed to run **exactly one Pod copy** of that security agent on every eligible node in the cluster (including newly added nodes).

Which cluster mode and Kubernetes workload object should you select?
- A. **GKE Autopilot** with a **Deployment** scaled via HPA
- B. **GKE Standard** (zonal) with a **StatefulSet**
- C. **GKE Standard** (zonal) with a **DaemonSet**
- D. **GKE Autopilot** with a **DaemonSet** scaled via HPA

### Question 6
A retail inventory team runs a VPC-native GKE Autopilot cluster and migrates its public checkout API from legacy Ingress to the **GKE Gateway API** so an `HTTPRoute` can split traffic `85%` to `checkout-v1` and `15%` to `checkout-v2`. The application exposes its health check on `/healthz` (returning `404` on `GET /`), and every Pod's Kubernetes `readinessProbe` already passes on `/healthz`. Immediately after creating the Gateway and `HTTPRoute`, the external Load Balancer reports all backends **UNHEALTHY**. What caused this, and how does Gateway route traffic to Pods?
- A. Gateway API does **not** infer load-balancer health checks from Kubernetes Pod readiness probes—attach a **`HealthCheckPolicy`** CRD targeting `/healthz` (while Gateway routes directly to Pod IPs via **zonal Network Endpoint Groups [NEGs]**).
- B. Attach a legacy **`BackendConfig`** resource pointing to `/healthz` to the `HTTPRoute`, and change the `Service` type to `NodePort` so `kube-proxy` handles health probes.
- C. Gateway API only supports `50/50` traffic splits unless you disable VPC-native mode and switch to a routes-based cluster.
- D. GKE Autopilot disables `HttpLoadBalancing` by default; recreate the cluster as GKE Standard and deploy a classic Ingress instead.

### Question 7
A security engineering team wants two lightweight event-driven automations inside a single project `sec-ops-prod`:
1. Automatically invoke a private Cloud Run service (`audit-responder`, `--no-allow-unauthenticated`) whenever any principal creates a BigQuery dataset or alters a project IAM policy, using **Cloud Audit Logs** as the event source.
2. Attach a direct **Cloud Storage Pub/Sub notification** (`OBJECT_FINALIZE`) on bucket `gs://sec-evidence-raw` to topic `evidence-ingest` so an existing private GKE Pull subscriber can batch-process files.

Which implementation is technically accurate?
- A. Create an **Eventarc Standard** trigger filtering on Cloud Audit Logs targeting `audit-responder` (granting **`roles/run.invoker`** to the trigger's service account) for #1; create the GCS notification using **`gcloud storage buckets notifications create`** (or client libraries/API) for #2, because GCS Pub/Sub notifications **cannot** be configured in the Cloud Console UI.
- B. Configure Cloud Storage notifications directly in the Cloud Console UI for #2, and point a Pub/Sub Push subscription straight at Cloud Audit Logs for #1 without Eventarc.
- C. Create an **Eventarc Standard** trigger for #1 with `--allow-unauthenticated` (since Eventarc cannot authenticate to private Cloud Run), and attach a Pub/Sub **Export** subscription to the GKE cluster for #2.
- D. Deploy **Eventarc Advanced** for #1 because Eventarc Standard does not support Cloud Audit Logs, and use `gcloud compute` to enable bucket notifications for #2.

### Question 8
An insurance carrier is adopting Google Cloud's modern IaC and AI-assisted platform tools across four teams:
1. **Cloud Foundation team:** Wants an opinionated, multi-stage **Terraform** enterprise landing zone (organization bootstrap, folder hierarchy, IAM, Shared VPC networking, and YAML project factories).
2. **Platform Architects:** Want a visual + AI canvas inside the Google Cloud Console to publish governed "golden pattern" application templates that compile to native **Terraform**, deploy via Infrastructure Manager, and auto-register in **App Hub**.
3. **SRE On-Call team:** Wants in-console automated root-cause **Investigations** correlating Cloud Logging, Cloud Monitoring alerts, and Cloud Asset Inventory during production incidents.
4. **Application Developers:** Want Google's agentic development platform (desktop IDE + Agent Manager + `agy` CLI) to orchestrate parallel autonomous coding, testing, and browser QA agents grounded in live Google Cloud docs via MCP.

Which quartet matches teams #1, #2, #3, and #4?
- A. #1 **Helm**; #2 **Cloud Workstations**; #3 **BigQuery notebooks**; #4 **Gemini Cloud Assist**
- B. #1 **Cloud Foundation Fabric FAST**; #2 **Application Design Center**; #3 **Gemini Cloud Assist**; #4 **Google Antigravity**
- C. #1 **Config Connector**; #2 **Gemini CLI**; #3 **Google Antigravity**; #4 **Gemini Enterprise Agent Platform Workbench**
- D. #1 **Cloud Deployment Manager**; #2 **Application Design Center**; #3 **Gemini CLI**; #4 **Cloud Workstations**

### Question 9 *(Choose two)*
An aviation crew-scheduling team operates a GKE Standard cluster (`crew-gke`, Kubernetes 1.31, `cos_containerd` Linux nodes) running a stateless API `Deployment` and a database `StatefulSet` (with `volumeClaimTemplates`). Cluster Autoscaler is enabled on `app-pool`. During peak operations, two issues arise:
1. A newly onboarded SRE ran `gcloud container clusters get-credentials crew-gke --location=us-central1` on their laptop, yet every `kubectl` command fails with an authentication plugin error.
2. API CPU utilization hits 92% across existing Pods (with **zero** Pods in `Pending`), so Cluster Autoscaler adds no nodes; a junior engineer proposes enabling Compute Engine MIG autoscaling on `app-pool`'s underlying MIG.

Which **two** statements or actions are correct? *(Choose two)*
- A. Install **`gke-gcloud-auth-plugin`** on the SRE's workstation alongside `kubectl` (required for `kubectl` authentication against GKE Kubernetes 1.26+).
- B. Configure an **HPA** on the stateless API `Deployment` so CPU pressure creates unschedulable `Pending` Pods that trigger Cluster Autoscaler, and **do not** enable Compute Engine MIG autoscaling on the GKE node pool.
- C. Run `docker login` on the SRE's laptop to fix `kubectl` authentication, and SSH into a node to run `docker ps` to inspect running containers.
- D. Enable Compute Engine MIG CPU autoscaling on `app-pool`'s underlying MIG alongside Cluster Autoscaler so nodes scale on raw VM CPU.
- E. Enable both standard HPA and VPA (`Auto` mode) targeting CPU simultaneously on the API `Deployment`, and delete the `StatefulSet` whenever you want GKE to automatically delete its PersistentVolumeClaims.

### Question 10 *(Choose two)*
An e-learning company deploys a public `quiz-api` service on **Cloud Run** and manages its Terraform blueprints through **Infrastructure Manager**. They hit two roadblocks:
1. After a canary test splitting traffic `90%` to `quiz-api-00001-aa` and `10%` to `quiz-api-00002-bb`, they deploy `quiz-api-00003-cc` via `gcloud run deploy`, expecting it to serve `100%` of live traffic—yet `quiz-api-00003-cc` receives `0%` traffic.
2. Their Infrastructure Manager preview fails because their Terraform configuration declares an explicit remote `backend "gcs"` block.

Which **two** actions resolve these issues? *(Choose two)*
- A. Run **`gcloud run services update-traffic quiz-api --region=us-central1 --to-latest`** to clear the sticky revision split and restore automatic `100%` routing to newly deployed revisions.
- B. Remove the **`backend` block** from the Terraform configuration deployed through Infrastructure Manager, because Infrastructure Manager automatically manages Terraform state in Cloud Storage.
- C. Configure Cloud Run autoscaling to trigger on `70%` memory utilization so `quiz-api-00003-cc` automatically scales up and takes over live traffic.
- D. Migrate `quiz-api` to Cloud Run functions (1st gen), where traffic splits automatically reset to `100%` on every deployment.
- E. Replace Infrastructure Manager with Cloud Deployment Manager `--preview`, which is Google Cloud's current recommended IaC replacement for Terraform.

---

## Answer Key & Explanations

### Stage 1 — Completed Matrix Recall

| # | Compute / GKE / IaC Scenario | GCP Service or Mechanism | Key Flag / Constraint |
| :-: | :--- | :--- | :--- |
| 1 | Stateless containerized REST API with spiky traffic, scale-to-zero, 90/10 canary splits | **Cloud Run Service** | `gcloud run services update-traffic --to-revisions=...` (unpin sticky split with `--to-latest`); scales on CPU & concurrency only |
| 2 | Containerized DB schema-migration script running once for 15 min and exiting | **Cloud Run Job** | Run-to-completion container; no HTTP listener; exits cleanly when done |
| 3 | Always-on containerized pull consumer polling an external broker with no HTTP ingress | **Cloud Run Worker Pool** | Continuous non-HTTP pull worker; outbound connections only |
| 4 | Production multi-turn AI agent (ADK/LangGraph) with Sessions, Memory Bank, Evaluation | **Agent Runtime on Gemini Enterprise Agent Platform** *(fka Vertex AI Agent Engine)* | `adk deploy agent_engine`; managed Sessions, Memory Bank, Evaluation, revisions/traffic splitting |
| 5 | Fault-tolerant batch genomics VMs up to 91% cheaper, no 24-hour runtime cap | **Compute Engine Spot VMs** | `--provisioning-model=SPOT --maintenance-policy=TERMINATE` (no live migration, no auto-restart, no SLA) |
| 6 | Exact 4 vCPU / 20 GiB RAM ratio on N2 to save license cost | **Compute Engine Custom Machine Type** | `--machine-type=n2-custom-4-20480` (supported on `N`/`E` series & `G2`; `-ext` suffix for extended memory) |
| 7 | Multi-zone autohealing web fleet rolling out immutable OS updates | **Regional Stateless MIG + Regional Instance Template** | `--region`, `--health-check`, `--initial-delay`; templates are immutable (create new template + `rolling-action start-update`) |
| 8 | Automated nightly single-disk DR backups surviving source disk deletion | **Standard Snapshot + Snapshot Schedule** | **Only** snapshot type supporting schedules; regional resource policy requires `--max-retention-days` (CLI); CMEK ok (no CSEK) |
| 9 | Crash-consistent clone of entire VM + all 4 attached disks, labels, metadata | **Machine Image** | `gcloud compute machine-images create`; differential across all disks; **cannot** be used in MIG instance templates |
| 10 | Out-of-band interactive boot/GRUB console after SSH/IAP lockout | **Compute Engine Serial Console** | Metadata `serial-port-enable=TRUE`; `gcloud compute connect-to-serial-port --port=1` |
| 11 | Fixing `ImagePullBackOff` / `403` pulling private Artifact Registry images in GKE | **GKE Node IAM Service Account** | Grant `roles/artifactregistry.reader` to the **node SA** (NOT Pod KSA); explicit grant required in post–May 2024 orgs |
| 12 | Auto-creating a new GPU node pool in GKE Standard for Pending L4 Pods | **Node Auto-Provisioning (NAP)** *(or `ComputeClass`)* | Creates/deletes entire node pools (unlike CA, which only resizes existing pools) |
| 13 | Declaring GKE Deployments + backing Cloud SQL/Pub/Sub as K8s YAML w/ drift reconciliation | **Config Connector** *(or **Config Controller**)* | K8s CRDs for GCP resources; `--update-addons=ConfigConnector=ENABLED` (Standard + Workload Identity) |
| 14 | Browser/JetBrains IDEs inside a private VPC / VPC-SC perimeter, zero local code | **Cloud Workstations** | Regional VPC Workstation Cluster (**not** GKE) + Config with `--disable-public-ip-addresses` |

---

### Stage 2 — One-Constraint Flip Answers

- **Pair 1** — **What flipped:** Inbound HTTP request/response serving vs. run-to-completion batch execution with no HTTP server.
  - **1A:** **Cloud Run Service** — stateless HTTP container with scale-to-zero and built-in revision traffic splitting.
  - **1B:** **Cloud Run Job** — run-to-completion batch container that executes its task and terminates without an HTTP listener.
- **Pair 2** — **What flipped:** Second-scale local in-place rollback (accepting loss on disk delete) vs. lowest-cost multi-year geo-redundant compliance surviving disk deletion.
  - **2A:** **Instant Snapshot** (`gcloud compute instant-snapshots create`) — fastest local rollback, cannot be scheduled, deleted if the source disk is deleted.
  - **2B:** **Archive Snapshot** (`gcloud compute snapshots create --snapshot-type=archive`) — geo-redundant cold tier, survives source disk deletion, slowest restore, cannot be scheduled.
- **Pair 3** — **What flipped:** Custom CUDA ops + frequent branching on modern accelerator-optimized `G2` vs. pure dense XLA matrix math + huge batches over weeks.
  - **3A:** **GPUs** — launch with `--machine-type=g2-standard-8` and `--maintenance-policy=TERMINATE`, and **omit `--accelerator`** (GPUs are pre-attached on `G2`/`G4`/`A2`/`A3`/`A4`; `--accelerator` is legacy `N1`-only).
  - **3B:** **Cloud TPUs** (modern GCE TPU VM e.g. `ct6e-*` or multi-host MIG) — requires **`--maintenance-policy=TERMINATE`** because neither GPUs nor TPUs can live migrate.
- **Pair 4** — **What flipped:** Node-level container image pull (kubelet before Pod start) vs. in-Pod application call to a GCP API.
  - **4A:** **GKE node's IAM service account** — grant `roles/artifactregistry.reader` on the Artifact Registry repo/project to the node pool's IAM SA (not the Pod's KSA).
  - **4B:** **Workload Identity Federation for GKE** — bind the Pod's Kubernetes ServiceAccount to a dedicated Google IAM SA holding `roles/secretmanager.secretAccessor` (`roles/iam.workloadIdentityUser` on the GSA + `iam.gke.io/gcp-service-account` annotation on the KSA).
- **Pair 5** — **What flipped:** Stateless horizontal replica fan-out on CPU surge vs. vertical CPU/RAM right-sizing of a single-replica OOM-prone Pod.
  - **5A:** **Horizontal Pod Autoscaler (HPA)** — scales Pod replica count based on CPU/memory/custom metrics (requires Pod resource `requests`).
  - **5B:** **Vertical Pod Autoscaler (VPA)** — adjusts container CPU/RAM `requests` and `limits` from historical usage (`Auto`/`Recreate` evicts & recreates Pods; never pair with HPA on the same CPU/memory metric).
- **Pair 6** — **What flipped:** Packaging Kubernetes application manifests vs. declaring & reconciling Google Cloud infrastructure as Kubernetes CRDs.
  - **6A:** **Helm** — Kubernetes package manager storing versioned OCI charts in Docker-format Artifact Registry repos; manages Kubernetes app resources only.
  - **6B:** **Config Connector** (or **Config Controller**) — Kubernetes add-on exposing GCP resources as CRDs with continuous GitOps drift reconciliation.

---

### Stage 3 — MCQ Answers & Explanations

1. **B**
   - **Deciding trigger:** Non-HTTP continuous outbound pull consumer -> **Cloud Run Worker Pool**; AI agent with Sessions/Memory Bank/Evaluation -> **Agent Runtime**; single-purpose GCS event code -> **Cloud Run functions**.
   - **Why others fail:**
     - *A:* Cloud Run Jobs exit after batch completion (not 24/7 pull workers), Cloud Run Services lack managed AI Sessions/Memory Bank, and Spot VMs are IaaS VMs with preemption risk.
     - *C:* Cloud Run Services expect HTTP ingress, Workbench is a JupyterLab dev VM (not a production serverless agent runtime), and Worker Pools aren't event-triggered FaaS snippets.
     - *D:* CronJobs are scheduled batch (not continuous stream pullers), Cloud Run functions aren't managed AI agent runtimes with Memory Bank, and Jobs aren't GCS upload event handlers.

2. **C**
   - **Deciding trigger:** Autohealing recreate loop during a 210s startup script (`--initial-delay=60` is too short) + **immutable** instance templates.
   - **Why others fail:**
     - *A:* Instance templates are immutable—`gcloud compute instance-templates update` does not exist for mutating templates in place, and disabling autohealing sacrifices health recovery.
     - *B:* Stateful MIGs do **not** support horizontal autoscaling and still autoheal unhealthy VMs.
     - *D:* Unmanaged Instance Groups provide no autoscaling, autohealing, or rolling template updates.

3. **A**
   - **Deciding trigger:** Mixed Linux/Windows fleet patching + inventory -> **VM Manager** (`os-config`); Spot VMs have **no 24-hour cap** and require **`--maintenance-policy=TERMINATE`**.
   - **Why others fail:**
     - *B:* OS Login manages Linux SSH identities (not OS patching), and the 24-hour hard limit belonged to legacy preemptible VMs—Spot VMs have no max runtime cap.
     - *C:* Ops Agent collects telemetry (metrics/logs) rather than patching OS packages, and Spot VMs cannot live migrate (`MIGRATE` fails).
     - *D:* VM Manager supports both Windows and Linux, `e2-standard-8` means **8 vCPUs** (32 GiB RAM), and Spot pricing works on `E2`.

4. **B**
   - **Deciding trigger:** Modern `G2` pre-attaches NVIDIA L4 GPUs (**omit `--accelerator`**, require `TERMINATE`); `N2` custom machine type exceeding standard RAM ratio needs the **`-ext`** suffix (`n2-custom-2-20480-ext`).
   - **Why others fail:**
     - *A:* Passing `--accelerator` on `G2` is invalid (N1-only), GPU VMs cannot use `MIGRATE`, and `--memory` is not a valid flag on predefined `n2-standard-2`.
     - *C:* GPU VMs cannot live migrate (`MIGRATE`), and `C4` does not support custom machine types (custom types are `N`/`E` series and `G2` only).
     - *D:* `N1` *does* require `--accelerator` to attach GPUs (they are not pre-attached), and 20 GiB on 2 vCPUs exceeds standard N2 ratios so `-ext` is required.

5. **C**
   - **Deciding trigger:** Zonal cluster + custom kernel/host control -> **GKE Standard**; guaranteed 1 Pod per node -> **DaemonSet**.
   - **Why others fail:**
     - *A:* GKE Autopilot is always regional, manages node OS/kernel (blocking custom host kernel tuning), and a Deployment does not guarantee one Pod per node.
     - *B:* StatefulSets manage stateful replicas with sticky identities/PVCs, not one-Pod-per-node host agents.
     - *D:* Autopilot is always regional and locks down host OS tuning, and HPA **cannot** scale DaemonSets.

6. **A**
   - **Deciding trigger:** GKE Gateway API uses **zonal NEGs** (container-native LB directly to Pod IPs) and does **not** inherit Pod `readinessProbe` paths—requiring a **`HealthCheckPolicy`** CRD.
   - **Why others fail:**
     - *B:* `BackendConfig` is valid only for legacy Ingress (not Gateway API, which uses Policy CRDs), and `NodePort` bypasses container-native NEG routing.
     - *C:* Gateway `HTTPRoute` supports arbitrary proportional weights (`85`/`15`) and **requires** a VPC-native cluster.
     - *D:* `HttpLoadBalancing` is always enabled on GKE Autopilot; Autopilot supports Gateway API natively.

7. **A**
   - **Deciding trigger:** Single-project Cloud Audit Logs -> private Cloud Run requires **Eventarc Standard** + `roles/run.invoker`; GCS Pub/Sub notifications are **CLI/API-only** (`gcloud storage`, never Cloud Console).
   - **Why others fail:**
     - *B:* Cloud Console cannot create GCS Pub/Sub notifications, and Cloud Audit Logs route to Cloud Run via Eventarc (not direct Pub/Sub Push).
     - *C:* Eventarc authenticates cleanly to private Cloud Run using a service account holding `roles/run.invoker` (never use `--allow-unauthenticated` needlessly), and Pub/Sub Export targets BigQuery/GCS (not GKE).
     - *D:* Eventarc Standard natively supports 90+ Cloud Audit Logs sources within one project, and GCS notifications use `gcloud storage`, not `gcloud compute`.

8. **B**
   - **Deciding trigger:** Multi-stage Terraform landing zone -> **Fabric FAST**; visual golden templates -> Terraform + App Hub -> **Application Design Center**; Console root-cause Investigations -> **Gemini Cloud Assist**; agentic IDE / Agent Manager / `agy` CLI -> **Google Antigravity**.
   - **Why others fail:**
     - *A:* Helm packages K8s apps (not landing zones), Cloud Workstations is a VPC IDE (not a template canvas), BigQuery notebooks run SQL/Python analytics (not ops investigations), and Gemini Cloud Assist is Console ops (not an agentic IDE).
     - *C:* Config Connector manages K8s CRDs (not Terraform landing zones), Gemini CLI is a terminal agent (not a visual canvas), Antigravity is an agentic IDE (not Console Investigations), and Workbench is JupyterLab VMs.
     - *D:* Deployment Manager is legacy/deprecated, Gemini CLI is terminal-based (not Console Investigations), and Cloud Workstations is a cloud IDE (not Google's multi-agent Antigravity platform).

9. **A, B**
   - **Deciding trigger:** `kubectl` on GKE K8s 1.26+ requires **`gke-gcloud-auth-plugin`**; **Cluster Autoscaler** reacts only to unschedulable **`Pending`** Pods (so pair with **HPA**), and **never** enable GCE MIG autoscaling on GKE node pools.
   - **Why others fail:**
     - *C:* `docker login` does not authenticate `kubectl` to GKE, and `cos_containerd` nodes use **`crictl`**, not `docker`.
     - *D:* Enabling Compute Engine MIG autoscaling on a GKE node pool directly conflicts with GKE Cluster Autoscaler.
     - *E:* Standard HPA and VPA fight each other when both target CPU, and deleting a `StatefulSet` **never** auto-deletes its PVCs (preserved for data safety).

10. **A, B**
    - **Deciding trigger:** Cloud Run traffic splits are **sticky** until cleared with **`--to-latest`**; **Infrastructure Manager** manages Terraform GCS state automatically so you must **omit `backend` blocks**.
    - **Why others fail:**
      - *C:* Cloud Run does **not** autoscale on memory utilization (only CPU and request concurrency), and autoscaling never alters traffic routing percentages.
      - *D:* Cloud Run functions (1st gen) do not support traffic splitting at all.
      - *E:* Cloud Deployment Manager is legacy/deprecated—Terraform + Infrastructure Manager is Google Cloud's recommended IaC path.

---

### Self-Check Mastery Bar

| Score | Readiness Verdict | Next Action |
| :---: | :--- | :--- |
| **33–36 / 36** *(14 + 12 + 10)* | **Exam-Ready** | Spot-check any single miss in [decision-matrix.md](./decision-matrix.md) and move to the next drill folder. |
| **26–32 / 36** | **Solid — Close Remaining Traps** | Re-read Section 4 ("Don't Confuse These") in [decision-matrix.md](./decision-matrix.md) and redo missed pairs/MCQs cold tomorrow. |
| **< 26 / 36** | **Needs Another Pass** | Walk all 4 Mermaid trees in [decision-matrix.md](./decision-matrix.md) aloud, then retake Stage 1 and Stage 2 closed-book. |
