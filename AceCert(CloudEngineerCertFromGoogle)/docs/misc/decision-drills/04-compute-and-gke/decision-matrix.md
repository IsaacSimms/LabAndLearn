# Decision Matrix — 04: Compute, GKE, Event-Driven, IaC & AI Dev Platforms

> **Study orientation:** Review these decision trees, tables, and trap contrasts until you can pick the exact GCP compute runtime, backup mechanism, GKE autoscaler/identity path, and IaC/AI tool from a single exam trigger phrase. **Close this file before opening [drill.md](./drill.md)** so the recall drill stays genuinely closed-book.

---

## 1. Visual Decision Trees

### Tree 1 — Compute Runtime Selector

```mermaid
flowchart TD
    R1{"Hosting production AI agents with managed Sessions and Memory Bank?"}
    R1 -->|"Yes"| R2["Agent Runtime on Gemini Enterprise Agent Platform"]
    R1 -->|"No"| R3{"Need full OS, kernel, custom licensing, or lift-and-shift VM?"}
    R3 -->|"Yes"| R4["Compute Engine (GCE)"]
    R3 -->|"No"| R5{"Need Kubernetes API, StatefulSets, DaemonSets, or sidecars?"}
    R5 -->|"Yes"| R6{"Need custom node pools, host OS control, or zonal dev savings?"}
    R6 -->|"Yes"| R7["GKE Standard"]
    R6 -->|"No - Default"| R8["GKE Autopilot (always regional, billed per Pod request)"]
    R5 -->|"No - Serverless"| R9{"Single-purpose event or HTTP code snippet with minimal boilerplate?"}
    R9 -->|"Yes"| R10["Cloud Run functions (2nd gen on Cloud Run)"]
    R9 -->|"No - Container"| R11{"Workload execution model?"}
    R11 -->|"HTTP or gRPC or events, scale to zero"| R12["Cloud Run Service"]
    R11 -->|"Run-to-completion batch script"| R13["Cloud Run Job"]
    R11 -->|"Continuous non-HTTP pull consumer"| R14["Cloud Run Worker Pool"]
```

### Tree 2 — Compute Engine Backup & Cloning Selector

```mermaid
flowchart TD
    B1{"Backing up or cloning a single disk or an entire VM?"}
    B1 -->|"Entire VM with all disks, labels, and metadata"| B2["Machine Image (cannot be used in MIG templates)"]
    B1 -->|"Single boot disk as golden base for VMs or MIGs"| B3["Custom Image (usable in MIG instance templates)"]
    B1 -->|"Single disk point-in-time backup"| B4{"Need automated Snapshot Schedules or DR surviving disk delete?"}
    B4 -->|"No - Fast local in-place rollback before risky patch"| B5["Instant Snapshot (deleted if source disk is deleted)"]
    B4 -->|"Yes - Survives disk delete and geo-redundant"| B6{"Need automated Snapshot Schedules or fast RTO?"}
    B6 -->|"Yes - Only schedulable snapshot type"| B7["Standard Snapshot + Snapshot Schedule"]
    B6 -->|"No - Lowest-cost multi-year cold compliance"| B8["Archive Snapshot (no schedules, slowest restore)"]
```

### Tree 3 — GKE Scaling, Identity & Troubleshooting Tree

```mermaid
flowchart TD
    G1{"Which GKE Day-2 problem are you solving?"}
    G1 -->|"kubectl auth error on K8s 1.26+"| G2["Install gke-gcloud-auth-plugin + gcloud container clusters get-credentials"]
    G1 -->|"403 or ImagePullBackOff from Artifact Registry"| G3["Grant roles/artifactregistry.reader to GKE Node IAM Service Account (not Pod KSA)"]
    G1 -->|"Pod needs to call GCP APIs without JSON keys"| G4["Workload Identity Federation (roles/iam.workloadIdentityUser + KSA annotation)"]
    G1 -->|"Autoscaling Pods or Nodes"| G5{"What needs to scale?"}
    G5 -->|"Pod replica count on CPU, memory, or custom metrics"| G6["Horizontal Pod Autoscaler (HPA) - needs Pod requests"]
    G5 -->|"Container CPU and RAM request sizing"| G7["Vertical Pod Autoscaler (VPA) - never pair w/ HPA on same CPU or RAM"]
    G5 -->|"Node count inside existing node pools"| G8["Cluster Autoscaler (CA) - scales on Pending Pod requests, not live CPU"]
    G5 -->|"Auto-create new node pools for GPU or custom shapes"| G9["Node Auto-Provisioning (NAP) or Autopilot ComputeClass"]
```

### Tree 4 — IaC, Accelerators, Eventing & AI Dev Tooling Selector

```mermaid
flowchart TD
    T1{"Which platform category?"}
    T1 -->|"IaC and K8s packaging"| T2{"Target scope?"}
    T2 -->|"Full enterprise GCP landing zone"| T3["Cloud Foundation Fabric FAST (multi-stage Terraform)"]
    T2 -->|"General GCP infra with managed state"| T4["Terraform + Infrastructure Manager (omit backend block)"]
    T2 -->|"GCP resources as K8s CRDs via GitOps"| T5["Config Connector or Config Controller"]
    T2 -->|"Package and version K8s app manifests"| T6["Helm (charts in Docker-format Artifact Registry OCI)"]
    T1 -->|"ML Accelerators"| T7{"Custom CUDA ops, branching, or rendering?"}
    T7 -->|"Yes"| T8["GPUs (A2/A3/A4/G2/G4 pre-attached; N1 uses --accelerator; TERMINATE)"]
    T7 -->|"No - Huge XLA matrix math and large batches"| T9["Cloud TPUs (GCE TPU VM or MIG; TERMINATE)"]
    T1 -->|"Event routing"| T10{"Need 90+ Cloud Audit Logs or CloudEvents?"}
    T10 -->|"Yes"| T11["Eventarc (Standard single-project; Advanced cross-project Bus)"]
    T10 -->|"No - Raw high-throughput Pull or BQ Export"| T12["Direct Pub/Sub (or GCS notifications via gcloud storage)"]
    T1 -->|"Dev and AI environments"| T13{"Primary environment?"}
    T13 -->|"Private VPC-isolated enterprise IDE"| T14["Cloud Workstations (regional VPC cluster, not GKE)"]
    T13 -->|"Dedicated GPU JupyterLab VM"| T15["Gemini Enterprise Agent Platform Workbench"]
    T13 -->|"Serverless SQL + Python bigframes on BQ"| T16["BigQuery notebooks (Colab Enterprise)"]
    T13 -->|"Visual golden templates to Terraform + App Hub"| T17["Application Design Center"]
```

---

## 2. Side-by-Side Comparison Tables

### A. Compute Runtime Selector

| Runtime | Abstraction & Billing | Ideal Workload | Key Capabilities & Exam Constraints |
| --- | --- | --- | --- |
| **Compute Engine (GCE)** | IaaS VMs; billed per VM/disk runtime | Legacy lift-and-shift, OS/kernel tuning, custom licensing, full networking control | Custom machine types, Spot VMs, MIGs, Hyperdisk/PD, GPUs/TPUs, OS Login + IAP, VM Manager |
| **GKE Autopilot** | Managed K8s; billed on **Pod resource requests** | Default production Kubernetes with minimal node ops | Always **regional** and **VPC-native**; Google manages nodes/upgrades/repairs; Pod bursting (`limits > requests`) supported on GKE 1.30.2+ |
| **GKE Standard** | Managed control plane; billed on **underlying GCE VMs** | Custom node pools, specific OS/kernel/DaemonSet privileges, zonal dev/test savings | Zonal or Regional; manual node pools + Cluster Autoscaler / NAP; optional Autopilot ComputeClasses |
| **Cloud Run Service** | Serverless containers; scale-to-zero | Stateless HTTP, gRPC, WebSockets, event-driven APIs | Immutable revisions, canary traffic splitting, concurrency up to **1,000** (default 80), scales on **CPU & concurrency only** (never memory) |
| **Cloud Run Job** | Serverless batch containers | Run-to-completion scripts, DB migrations, nightly reports | No HTTP listener; executes tasks to exit code `0` and terminates |
| **Cloud Run Worker Pool** | Serverless continuous containers | Always-on non-HTTP pull consumers (Kafka, Pub/Sub pull, external brokers) | No public HTTP ingress; connects outbound to pull queues/streams continuously |
| **Cloud Run functions** | FaaS on Cloud Run infrastructure *(fka Cloud Functions 2nd gen)* | Single-purpose HTTP or event handlers (Pub/Sub, GCS, Eventarc) | Built on Cloud Run: up to **1,000** concurrency, **60 min** HTTP / **9 min** event timeout, traffic splitting, Artifact Registry only, Cloud Logging built-in (1st gen: concurrency 1, no traffic splitting) |
| **Agent Runtime** *(Gemini Enterprise Agent Platform, fka Vertex AI Agent Engine)* | Managed serverless AI agent runtime | Production multi-turn AI agents (ADK, LangChain, LangGraph, LlamaIndex) | Built-in **Sessions**, **Memory Bank**, **Evaluation Service**, Code Execution sandboxes, IAM Agent Identity, revisions & traffic splitting (`adk deploy agent_engine`) |

### B. Compute Engine Operations, MIGs & Remote Access

| Capability | Options / Anatomy | Critical Rules & Exam Flags |
| --- | --- | --- |
| **Machine Types** | `<series>-<profile>-<vCPUs>` (e.g., `e2-standard-4`, `n2-highmem-8`) | Custom machine types supported **only** on `N`/`E` series (`N4`, `N4D`, `N4A`, `N2`, `N2D`, `E2`, `N1`) and `G2`; shorthand `n2-custom-4-16384`; add `-ext` for extended memory (`n2-custom-2-20480-ext`) |
| **Spot VMs** | Excess capacity up to **91% cheaper** | `--provisioning-model=SPOT`, `--maintenance-policy=TERMINATE`, `--instance-termination-action=STOP\|DELETE`; **no 24-hour max runtime cap** (unlike legacy preemptible); no live migration, no auto-restart, no SLA |
| **Instance Templates & MIGs** | Regional (recommended) vs. Zonal; **Stateless** vs. **Stateful** MIG | Instance templates are **immutable** (create a new template + rolling update). **Stateless MIG** supports horizontal autoscaling + autohealing; **Stateful MIG** preserves name, persistent disks, IPs, and metadata, supports autohealing/rolling updates, but **NO horizontal autoscaling**. Set autohealing `--initial-delay` longer than boot/startup scripts. Autoscaler requires `roles/compute.serviceAgent` on the Compute Engine Service Agent. |
| **OS Login + IAP** | IAM-governed Linux SSH to **private VMs** (no public IP, no bastion) | `enable-oslogin=TRUE` (disables metadata SSH keys); grant `roles/compute.osLogin` (non-sudo) or `roles/compute.osAdminLogin` (sudo) + `roles/iam.serviceAccountUser` if VM has an SA. IAP tunnel needs ingress TCP `22`/`3389` from **`35.235.240.0/20`** + `roles/iap.tunnelResourceAccessor`. |
| **Serial Console** | Emergency out-of-band text console (4 ports; port 1 = console) | For boot, GRUB, kernel, or broken `sshd`/firewall lockouts. Enable with metadata `serial-port-enable=TRUE`; connect via `gcloud compute connect-to-serial-port`. |
| **VM Manager** | Fleet OS management for Linux & Windows via OS Config agent | Three pillars via `gcloud compute os-config`: **Patch** (scheduled/on-demand patching), **OS Inventory** (installed packages/kernel/CVEs), **OS Policies** (declarative package/repo enforcement). |

### C. Compute Engine 5-Way Backup & Cloning Matrix

| Mechanism | Scope | Incremental? | Survives Source Disk Delete? | Supports Schedules? | Usable in MIG Template? | Best Fit |
| --- | --- | --- | --- | --- | --- | --- |
| **Standard Snapshot** | Single disk (geo-redundant) | Yes | **Yes** | **Yes (ONLY type)** | No (disks only) | Scheduled nightly DR backups; cross-zone/region disk cloning. Schedule is a regional resource policy in the disk's region; CLI requires `--max-retention-days`; works with **CMEK** (not CSEK). |
| **Instant Snapshot** | Single disk (local zone/region) | Yes | **No** (deleted w/ disk) | **No** | No | Fastest (seconds) in-place rollback before risky patches/upgrades. Not supported on Hyperdisk ML or Hyperdisk Throughput. |
| **Archive Snapshot** | Single disk (geo-redundant cold) | Yes (separate chain) | **Yes** | **No** | No | Lowest-cost multi-year audit/compliance retention; slowest restore. |
| **Custom Image** | Single **boot disk** | No | **Yes** | No | **Yes** | Golden hardened OS image for stamping out identical VMs and MIG templates. |
| **Machine Image** | **Entire VM** (all disks + labels/metadata/config) | Yes (differential) | **Yes** | No | **No** | Full multi-disk VM backup or exact single-VM cloning (crash-consistent). |

### D. Accelerators: GPUs vs. Cloud TPUs

| Dimension | GPUs (NVIDIA L4, T4, A100, H100, B200) | Cloud TPUs (v5e, v5p, v6e / Trillium) |
| --- | --- | --- |
| **Workload Fit** | Custom CUDA/PyTorch/JAX ops, frequent control-flow branching, graphics/virtual workstations (RTX vWS), video transcoding, flexible inference/fine-tuning | Massive **XLA** dense matrix multiplications (MXUs), very large batch sizes, multi-week Transformer training/inference, huge embedding tables; **no custom ops** in main loop |
| **How to Provision** | **Modern `A2`/`A3`/`A4`/`A4X`/`A5X`/`G2`/`G4`:** GPU is **pre-attached** via `--machine-type` (do **NOT** pass `--accelerator`). **Legacy `N1` only:** attach via `--accelerator=type=...,count=...`. | Modern **Compute Engine API** (`gcloud compute instances create --machine-type=ct6e-standard-4t` for single-host; MIG + workload policy for multi-host). Legacy `gcloud compute tpus tpu-vm` is **deprecated** (recognize for older items). |
| **Host Maintenance Policy** | **Must set `--maintenance-policy=TERMINATE`** (cannot live migrate) | **Must set `--maintenance-policy=TERMINATE`** (cannot live migrate) |
| **Prerequisites** | Zone-specific availability + GPU quota request (often starts at 0) | Zone-specific availability + TPU quota request |

### E. GKE Modes, Autoscalers, Workloads & Services

#### GKE 4-Way Autoscaler Split

| Autoscaler | Layer & Tool | Scaling Trigger | Key Rule / Trap |
| --- | --- | --- | --- |
| **HPA** (Horizontal Pod Autoscaler) | Pod count (`kubectl`) | Live CPU/memory utilization (% of `requests`), custom metrics, external metrics (e.g., Pub/Sub queue) | Requires Pod `requests`; targets `Deployment` (not ReplicaSet); **cannot scale DaemonSets**; never scales down if metric is missing |
| **VPA** (Vertical Pod Autoscaler) | Pod CPU/RAM sizing (`kubectl`) | Historical Pod CPU/RAM usage | Modes: `Auto`/`Recreate` (evicts Pods), `Initial`, `Off` (recommend only). **Do NOT combine with HPA on CPU/memory** (use HPA custom metrics or Multidimensional Pod Autoscaling). |
| **Cluster Autoscaler (CA)** | Node count in **existing** pools (`gcloud`) | **Unschedulable `Pending` Pods** (based on `requests`), **NOT** live CPU/RAM usage | In a 3-zone regional cluster, `--min-nodes`/`--max-nodes` are **per-zone** (`×3` total); use `--total-min-nodes`/`--total-max-nodes` for cluster-wide bounds. **Never** enable GCE MIG autoscaling on GKE node pools. |
| **Node Auto-Provisioning (NAP)** | Creates/deletes **new node pools** (`gcloud` / `ComputeClass`) | Pending Pods requesting machine shapes, GPUs, or TPUs no existing pool satisfies | Extends CA in Standard clusters; GKE 1.33.3+ also allows per-workload `ComputeClass` (`nodePoolAutoCreation.enabled: true`) |

#### Kubernetes Workloads & Services Quick Reference

| Workload / Service | Behavior & Exam Anchor |
| --- | --- |
| **Deployment** | Stateless interchangeable replicas, rolling updates & `kubectl rollout undo`. |
| **StatefulSet** | Sticky DNS (`db-0`, `db-1`), ordered deploy/scale, per-Pod `volumeClaimTemplates`, requires **Headless Service (`clusterIP: None`)**. Deleting or scaling down **does NOT delete PVCs**. |
| **DaemonSet** | Runs **1 Pod per eligible node** (node log shippers, monitoring agents, CNI). Cannot be scaled by HPA. |
| **Job / CronJob** | Run-to-completion batch Pod(s) once (`Job`) or on a cron schedule (`CronJob`). |
| **`ClusterIP` / `NodePort` / `LoadBalancer`** | `ClusterIP` = cluster-internal IP (default); `NodePort` = static port on every node IP; `LoadBalancer` = provisions L4 GCP Passthrough Network LB. |
| **Ingress vs. Gateway API + Zonal NEG** | **Container-native LB** uses **zonal NEGs** (requires VPC-native cluster) to route directly from GCP LB to Pod IPs (skipping kube-proxy hop). **Gateway API (`HTTPRoute`)** is the modern L7 standard with native weighted canary splits (`backendRefs[].weight`); does **not** infer health checks from Pod readiness probes (attach a **`HealthCheckPolicy`** CRD, not Ingress `BackendConfig`). |

### F. Event-Driven, IaC & AI Dev Platforms

#### Event Routing

| Option | Delivery & Scope | Pick When... | Key Caveat |
| --- | --- | --- | --- |
| **Eventarc Standard** | CloudEvents over HTTP (Pub/Sub transport); **single-project** | Routing 90+ **Cloud Audit Logs** or direct GCS/Pub/Sub events to Cloud Run, GKE, or Workflows inside one project | **No cross-project delivery** for Google sources; no FIFO ordering (design idempotent consumers); grant `roles/run.invoker` for private Cloud Run targets |
| **Eventarc Advanced** | Central **Bus** + enrollments; **cross-project**, CEL transforms, 1 MB events | Many-to-many or cross-project CloudEvents routing | Managed event bus model |
| **Pub/Sub (Pull / Push / Export)** | Direct messaging; supports cross-project | **Pull:** high throughput / private GKE consumers; **Push:** HTTPS/Cloud Run webhooks; **Export:** direct write to BigQuery or GCS without Dataflow | Push requires public non-self-signed HTTPS endpoint |
| **GCS Pub/Sub Notifications** | Bucket object events (`OBJECT_FINALIZE`, etc.) -> Pub/Sub topic (any project) | Raw Pub/Sub messages, Pull/Export consumers, or cross-project fan-out without Eventarc Advanced | **Cannot be created in Cloud Console**—must use `gcloud storage buckets notifications create` or API (max 100 configs/bucket) |

#### IaC & Packaging (4-Way Split)

| Tool | Scope | Pick When... | Watchout |
| --- | --- | --- | --- |
| **Terraform + Infrastructure Manager** | Declarative HCL for any GCP/multi-cloud resource; managed execution via `config.googleapis.com` | General GCP IaC; serverless state/revisions/previews without self-hosting CI | **Omit `backend` block** in Terraform deployed via Infrastructure Manager (GCS state is managed automatically) |
| **Cloud Foundation Fabric FAST** | Opinionated multi-stage Terraform **landing zone** (`0-org-setup` / `0-bootstrap` -> `1-resman` -> `2-networking`) | Bootstrapping an entire enterprise GCP org (hierarchy, IAM, org policies, Shared VPC, YAML project factories) | Uses forward-only stage contracts and per-stage least-privilege SAs |
| **Config Connector / Config Controller** | Kubernetes CRDs for GCP APIs with **continuous drift reconciliation** | Teams standardized on K8s + GitOps (`kubectl`, Argo CD, Config Sync) managing app + GCP infra together | GKE Standard add-on (`--update-addons=ConfigConnector=ENABLED`, needs Workload Identity); **Config Controller** is the hosted control plane bundling Config Connector + Config Sync + Policy Controller |
| **Helm** | Kubernetes **app package manager** (versioned charts) | Templating, installing, upgrading, and rolling back **K8s workloads** on GKE | Does **not** provision general GCP infra; Artifact Registry stores Helm 3.8+ OCI charts inside **`--repository-format=docker`** repos |
| *Cloud Deployment Manager (Legacy)* | Deprecated GCP YAML/Python IaC | Only recognize on older exam items (`--preview` checks dependencies pre-deploy) | Replaced by Terraform + Infrastructure Manager |

#### AI Tooling & Managed Developer Platforms

| Platform / Tool | Where It Runs | Primary Purpose | Exam Distinction |
| --- | --- | --- | --- |
| **Cloud Workstations** | Containerized IDEs (Code-OSS, JetBrains) on VPC-native GCE VMs | Enterprise cloud IDEs inside a private VPC / VPC-SC perimeter so code never touches laptops | **Workstation Clusters are regional VPC attachments—NOT GKE clusters**; configure `--disable-public-ip-addresses` in Workstation Configs |
| **Gemini Enterprise Agent Platform Workbench** *(fka Vertex AI Workbench)* | Managed Compute Engine JupyterLab VMs (`gcloud workbench instances`) | Dedicated ML/data-science notebooks needing GPUs, custom containers, persistent disks, and full OS control | Stop idle VMs to save cost; supports scheduled notebook runs |
| **BigQuery notebooks** | Colab Enterprise inside BigQuery Studio | Collaborative SQL + Python + serverless Spark directly on BigQuery tables | Uses **`bigframes`** (server-side pandas) so computation runs in BigQuery without VM RAM limits |
| **Gemini CLI** | Terminal (local or Cloud Shell) | Open-source terminal AI agent (`@google/gemini-cli`) with **MCP Extensions** (`gcloud`, Cloud Run `/deploy`, Data Cloud) | Terminal-first; configured via `gemini-extension.json` / `GEMINI.md` |
| **Gemini Cloud Assist** | Google Cloud Console & Observability | Resource analysis via **Cloud Asset Inventory** (Sec 1.1) + automated root-cause **Investigations** across Logging & Monitoring (Sec 3.4) | Requires `roles/geminicloudassist.investigationCreator` or `investigationOwner` for Investigations |
| **Google Antigravity** | Agentic IDE / Agent Manager / `agy` CLI | Parallel autonomous coding, testing, browser QA, and deployment agents | Google Cloud Developer Plugin adds live docs via MCP + cost/IAM guardrails |
| **Application Design Center** | Google Cloud Console (App Hub ecosystem) | Visual + AI canvas for governed "golden pattern" app templates | Compiles to native **Terraform**, deploys via **Infrastructure Manager**, auto-registers in **App Hub** |

---

## 3. Exam Trigger Word -> Instant Answer

| Exam Trigger Phrase | Instant Answer |
| --- | --- |
| "AI agent with managed Sessions, Memory Bank, Evaluation" | **Agent Runtime on Gemini Enterprise Agent Platform** *(fka Vertex AI Agent Engine)* |
| "Serverless container, scale-to-zero, percentage canary split" | **Cloud Run Service** (`update-traffic --to-revisions=...`, unpin with `--to-latest`) |
| "Serverless container runs 20-min script and exits, no HTTP" | **Cloud Run Job** |
| "Always-on serverless container pulling from Kafka/Pub/Sub, no HTTP" | **Cloud Run Worker Pool** |
| "Up to 91% discount, fault-tolerant batch, runs >24 hours" | **Spot VMs** (`--provisioning-model=SPOT --maintenance-policy=TERMINATE`) |
| "Exact vCPU/RAM ratio (e.g., 2 vCPU / 20 GiB RAM) to save license cost" | **Custom Machine Type** (`n2-custom-2-20480-ext`; N/E series & G2 only) |
| "Preserve disks, IPs, metadata on VM recreate (no horizontal autoscale)" | **Stateful MIG** |
| "MIG recreates healthy VMs during long startup script" | Increase autohealing **`--initial-delay`** |
| "SSH to private Linux VMs, no bastion, IAM-revoked identities" | **OS Login** (`enable-oslogin=TRUE`) + **IAP TCP Forwarding** (`35.235.240.0/20`, `roles/iap.tunnelResourceAccessor`) |
| "Locked out of SSH & IAP after bad `sshd_config` or kernel panic" | **Serial Console** (`serial-port-enable=TRUE`, port `1`) |
| "Automated OS patching & package vulnerability inventory across fleet" | **VM Manager** (`gcloud compute os-config`) |
| "Scheduled nightly single-disk DR backups surviving disk delete" | **Standard Snapshot + Snapshot Schedule** (only schedulable snapshot) |
| "Instant local rollback before patch (OK if deleted with disk)" | **Instant Snapshot** |
| "Cheapest 5-year cold compliance disk snapshot (no schedule)" | **Archive Snapshot** |
| "Golden boot disk image for stamping out MIG instances" | **Custom Image** |
| "Backup or clone entire VM + all 3 attached disks + labels/metadata" | **Machine Image** *(not usable in MIG templates)* |
| "Custom CUDA kernels, frequent branching, RTX rendering on A3/G2" | **GPUs** (`--machine-type=a3-...` / `g2-...`, **NO `--accelerator`**, `--maintenance-policy=TERMINATE`) |
| "Multi-week Transformer training, pure XLA matrix math, huge batches" | **Cloud TPUs** (`--maintenance-policy=TERMINATE`) |
| "`kubectl` auth error against GKE K8s 1.26+" | Install **`gke-gcloud-auth-plugin`** + `gcloud container clusters get-credentials` |
| "GKE `ImagePullBackOff` / `403` pulling from Artifact Registry" | Grant **`roles/artifactregistry.reader`** to **GKE Node IAM Service Account** (not Pod KSA) |
| "GKE Pod calls GCS/Pub/Sub/Secret Manager without static JSON keys" | **Workload Identity Federation for GKE** (`roles/iam.workloadIdentityUser` + KSA annotation) |
| "Cluster Autoscaler doesn't scale up at 90% CPU with 0 Pending Pods" | Add **HPA** (CA only reacts to unschedulable **`Pending`** Pods based on requests) |
| "Auto-create new GPU node pool when Pending Pods request L4s" | **Node Auto-Provisioning (NAP)** or **`ComputeClass`** |
| "1 Pod on every node (log collector / security agent)" | **DaemonSet** *(not scalable by HPA)* |
| "Sticky Pod DNS `db-0`, per-Pod disks preserved after delete" | **StatefulSet** + Headless Service (`clusterIP: None`) |
| "GKE native weighted L7 canary split + direct LB-to-Pod routing" | **GKE Gateway API (`HTTPRoute`)** + **zonal NEGs** + **`HealthCheckPolicy`** |
| "Trigger Cloud Run from Cloud Audit Logs (90+ GCP services)" | **Eventarc** (+ `roles/run.invoker` for private Cloud Run) |
| "Cross-project GCS upload -> private Cloud Run" | **Eventarc Advanced** (Bus) OR **GCS -> Pub/Sub -> Push/Pull** *(not Eventarc Standard)* |
| "Enterprise GCP landing zone (org, folders, Shared VPC, project factories)" | **Cloud Foundation Fabric FAST** |
| "Declare GCP resources as K8s YAML with GitOps drift reconciliation" | **Config Connector** (or **Config Controller**) |
| "Versioned K8s app manifests in Artifact Registry OCI" | **Helm** (`--repository-format=docker`) |
| "Visual + AI golden templates -> Terraform -> Infra Manager -> App Hub" | **Application Design Center** |
| "Browser/JetBrains IDEs inside private VPC / VPC-SC, zero local code" | **Cloud Workstations** |
| "Serverless SQL + Python pandas (`bigframes`) on warehouse data" | **BigQuery notebooks** *(vs. Workbench for GPU JupyterLab VMs)* |

---

## 4. Don't Confuse These (High-Yield Trap Contrasts)

1. **GKE Node IAM SA vs. Pod KSA (Workload Identity)** — Container image pulls happen on the node via kubelet **before** the Pod runs, so **Artifact Registry (`roles/artifactregistry.reader`) belongs on the GKE node IAM SA** (mandatory to grant explicitly in post–May 2024 orgs where default SA auto-grants are off). Once running, **Pod calls to GCP APIs** use **Workload Identity Federation** (two-way handshake: grant `roles/iam.workloadIdentityUser` on the GSA to `PROJECT_ID.svc.id.goog[NS/KSA]`, AND annotate the KSA with `iam.gke.io/gcp-service-account=<GSA>`). Never confuse image-pull auth with Pod API auth, and never confuse `gke-gcloud-auth-plugin` with `docker login` (or `crictl` with `docker` on `cos_containerd` nodes).
2. **Modern GPU `--machine-type` vs. Legacy N1 `--accelerator` + `TERMINATE`** — On modern `A2`/`A3`/`A4`/`G2`/`G4` series, GPUs are **pre-attached** by `--machine-type`; passing `--accelerator` is **legacy N1-only** and invalid on modern series. Both GPUs and TPUs (and Spot VMs) **cannot live migrate**—omitting `--maintenance-policy=TERMINATE` causes creation to fail.
3. **5-Way GCE Backups: Standard vs. Instant vs. Archive vs. Custom Image vs. Machine Image** — **Only Standard Snapshots** support Snapshot Schedules (and survive source disk deletion). Deleting a source disk **destroys all its Instant Snapshots**. **Archive Snapshots** cannot be scheduled. **Custom Images** capture a single boot disk for VMs/MIG templates; **Machine Images** capture an entire multi-disk VM + metadata/labels and **cannot** be used in MIG templates.
4. **OS Login + IAP vs. Serial Console vs. Cloud NAT / PGA** — **OS Login** (`enable-oslogin=TRUE`) disables metadata SSH keys and links Linux UIDs to IAM (`roles/compute.osLogin` / `osAdminLogin`). **IAP TCP Forwarding** (`35.235.240.0/20`, `roles/iap.tunnelResourceAccessor`) tunnels SSH/RDP into private VMs without a bastion or public IP. **Cloud NAT** and **Private Google Access** (`199.36.153.8/30`) are **outbound-only** (never inbound SSH). **Serial Console** (`serial-port-enable=TRUE`) is emergency out-of-band recovery, not daily SSH.
5. **Cloud Run Sticky Traffic Splits & Autoscaling Metrics** — Once you split or pin Cloud Run traffic, **new deployments get 0% traffic** until you explicitly run `gcloud run services update-traffic ... --to-latest`. Cloud Run autoscales on **CPU and request concurrency only—never memory**. And **Cloud Run functions** accept **both HTTP and event triggers** (Pub/Sub, GCS, Eventarc) with built-in Cloud Logging.
6. **GKE Autoscaling Traps (Per-Zone Multiplier, CA vs. HPA, HPA vs. VPA, MIG Autoscaler)** — In a 3-zone regional GKE cluster, `--min-nodes=1 --max-nodes=5` means **3 to 15 total nodes** (use `--total-min-nodes`/`--total-max-nodes` for cluster-wide limits). **Cluster Autoscaler** scales on unschedulable `Pending` Pod `requests` (not live CPU%). **Never** pair standard HPA and VPA on the same CPU/memory metric, and **never** enable GCE MIG autoscaling on GKE node pools.
7. **Config Connector vs. Helm vs. Fabric FAST vs. Deployment Manager** — **Config Connector / Config Controller** reconciles **GCP resources** as Kubernetes CRDs. **Helm** only packages **Kubernetes apps** (not GCP infra). **Fabric FAST** builds enterprise **Terraform** landing zones. **Infrastructure Manager** runs managed Terraform (omit the `backend` block). **Cloud Deployment Manager** is legacy/deprecated (know `--preview` only for older questions).
8. **Eventarc Standard vs. Eventarc Advanced vs. GCS Notifications** — **Eventarc Standard** is **single-project only** for Google sources; cross-project GCS -> Cloud Run requires **Eventarc Advanced** or **GCS -> Pub/Sub**. Creating **GCS Pub/Sub notifications** is CLI/API-only (`gcloud storage buckets notifications create`)—not supported in the Cloud Console UI.
9. **Workbench vs. BigQuery Notebooks vs. Cloud Workstations vs. Agent Runtime** — **Workbench** = managed GPU JupyterLab **VMs**; **BigQuery notebooks** = serverless Colab Enterprise + `bigframes` inside BigQuery Studio; **Cloud Workstations** = VPC-isolated enterprise IDEs (regional VPC clusters, **not GKE**); **Agent Runtime** = serverless production runtime for **AI agents** (not general stateless containers like Cloud Run).

---

## 5. High-Signal `gcloud` & `kubectl` CLI Patterns

### Compute Engine: Spot, Custom Machine Types, Accelerators, Access & MIGs

```bash
# Spot VM (no 24h cap; TERMINATE mandatory) & Custom Machine Type with extended memory
gcloud compute instances create batch-spot-1 --zone=us-central1-a \
  --machine-type=e2-standard-8 --provisioning-model=SPOT \
  --instance-termination-action=STOP --maintenance-policy=TERMINATE
gcloud compute instances create mem-vm --zone=us-central1-a \
  --machine-type=n2-custom-2-20480-ext

# Accelerators: modern A3/G2 (NO --accelerator) vs legacy N1 (--accelerator) vs GCE TPU VM
gcloud compute instances create gpu-a3 --zone=us-central1-a \
  --machine-type=a3-highgpu-1g --maintenance-policy=TERMINATE
gcloud compute instances create gpu-n1 --zone=us-east1-d \
  --machine-type=n1-standard-4 --accelerator=type=nvidia-tesla-t4,count=1 \
  --maintenance-policy=TERMINATE
gcloud compute instances create tpu-v6e --zone=europe-west4-a \
  --machine-type=ct6e-standard-4t --maintenance-policy=TERMINATE

# Access: OS Login + IAP SSH vs Emergency Serial Console
gcloud compute ssh private-vm --zone=us-central1-a --tunnel-through-iap
gcloud compute instances add-metadata broken-vm --zone=us-central1-a \
  --metadata=serial-port-enable=TRUE
gcloud compute connect-to-serial-port broken-vm --zone=us-central1-a --port=1

# Regional Instance Template + Regional MIG + Autoscaling + Autohealing + Rolling Update
gcloud compute instance-templates create web-tpl-v1 \
  --instance-template-region=us-central1 --machine-type=e2-standard-4
gcloud compute instance-groups managed create web-mig --region=us-central1 \
  --size=3 --template=projects/PROJ/regions/us-central1/instanceTemplates/web-tpl-v1
gcloud compute instance-groups managed set-autoscaling web-mig --region=us-central1 \
  --min-num-replicas=2 --max-num-replicas=20 --target-cpu-utilization=0.60
gcloud compute instance-groups managed update web-mig --region=us-central1 \
  --health-check=web-hc --initial-delay=180
gcloud compute instance-groups managed rolling-action start-update web-mig \
  --region=us-central1 --version=template=projects/PROJ/regions/us-central1/instanceTemplates/web-tpl-v2
```

### Compute Engine: 5-Way Backups & Cloning

```bash
# Standard / Archive snapshot vs Instant snapshot
gcloud compute snapshots create db-std-1 --source-disk=db-data \
  --source-disk-zone=us-central1-a --snapshot-type=standard --storage-location=us
gcloud compute instant-snapshots create db-inst-1 --source-disk=db-data --zone=us-central1-a

# Snapshot schedule (Standard snapshots only; regional policy in disk's region)
gcloud compute resource-policies create snapshot-schedule nightly-14d \
  --region=us-central1 --daily-schedule --start-time=02:00 \
  --max-retention-days=14 --on-source-disk-delete=keep-auto-snapshots
gcloud compute disks add-resource-policies db-data \
  --resource-policies=nightly-14d --zone=us-central1-a

# Custom Image (boot disk for MIGs) vs Machine Image (entire multi-disk VM)
gcloud compute images create golden-v1 --source-disk=boot-disk --source-disk-zone=us-central1-a
gcloud compute machine-images create full-vm-clone \
  --source-instance=legacy-vm --source-instance-zone=us-central1-a
```

### GKE: Auth, Artifact Registry, Node Pools, Autoscaling & Workload Identity

```bash
# Install kubectl + required GKE auth plugin (K8s 1.26+) & fetch kubeconfig
gcloud components install kubectl gke-gcloud-auth-plugin
gcloud container clusters get-credentials my-cluster --location=us-central1

# Grant Artifact Registry read access to the GKE NODE IAM service account
gcloud artifacts repositories add-iam-policy-binding my-repo --location=us-central1 \
  --member="serviceAccount:gke-node-sa@PROJ.iam.gserviceaccount.com" \
  --role="roles/artifactregistry.reader"

# Standard node pool with cluster-wide (total) autoscaling bounds
gcloud container node-pools update app-pool --cluster=my-std --location=us-central1 \
  --enable-autoscaling --total-min-nodes=3 --total-max-nodes=15

# In-cluster kubectl operations (HPA, Workload Identity KSA annotation, rollout undo)
kubectl autoscale deployment web --cpu-percent=70 --min=2 --max=10
kubectl annotate serviceaccount app-ksa --namespace=prod \
  iam.gke.io/gcp-service-account=app-gsa@PROJ.iam.gserviceaccount.com
kubectl rollout undo deployment/web
```

### Cloud Run, Event-Driven, IaC & AI Platforms

```bash
# Cloud Run deploy, canary split & unpin back to latest
gcloud run deploy my-api --image=us-docker.pkg.dev/PROJ/repo/api:v2 \
  --region=us-central1 --min-instances=1 --max-instances=20 --no-traffic
gcloud run services update-traffic my-api --region=us-central1 \
  --to-revisions=my-api-00001-a=90,my-api-00002-b=10
gcloud run services update-traffic my-api --region=us-central1 --to-latest

# Eventing: GCS Pub/Sub notification (CLI/API only) & Eventarc trigger
gcloud storage buckets notifications create gs://my-bucket --topic=my-topic \
  --event-types=OBJECT_FINALIZE
gcloud eventarc triggers create gcs-to-run --location=us-central1 \
  --destination-run-service=handler --destination-run-region=us-central1 \
  --event-filters="type=google.cloud.storage.object.v1.finalized" \
  --event-filters="bucket=my-bucket" --service-account=trigger-sa@PROJ.iam.gserviceaccount.com

# IaC, Helm OCI, Agent Runtime, Workbench & Cloud Workstations
gcloud infra-manager previews create p1 --location=us-central1 \
  --service-account=projects/PROJ/serviceAccounts/tf-sa@PROJ.iam.gserviceaccount.com \
  --deployment=projects/PROJ/locations/us-central1/deployments/d1 --gcs-source=gs://BUCKET/tf/
gcloud container clusters update my-std --zone=us-central1-a --update-addons=ConfigConnector=ENABLED
gcloud artifacts repositories create helm-repo --repository-format=docker --location=us-central1
adk deploy agent_engine --project=PROJ --region=us-central1 ./my_agent
gcloud workbench instances stop my-nb --location=us-central1-a
gcloud workstations configs create ws-cfg --cluster=ws-cluster --region=us-central1 \
  --machine-type=e2-standard-4 --disable-public-ip-addresses \
  --container-custom-image=us-central1-docker.pkg.dev/cloud-workstations-images/predefined/code-oss:latest
```
