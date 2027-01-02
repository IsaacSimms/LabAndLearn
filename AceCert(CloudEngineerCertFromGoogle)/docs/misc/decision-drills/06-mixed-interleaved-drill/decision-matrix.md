# 06 — Cross-Domain Master Triage Matrix (ACE Exam Integration)

> **Closed-book rule:** Study these triage maps *before* or *after* [drill.md](./drill.md). Close this file before opening the mixed drill so you practice spotting the domain and trigger word without hints.

On the real ACE exam, questions never announce *"This is a Networking question."* Worse, the hardest questions sit at the **intersection of two domains** (e.g., GKE + IAM, VPC + GKE, Monitoring + IAM, Billing + BigQuery). Use the two triage maps below to route any exam stem in under 10 seconds.

---

## 1. Visual Cross-Domain Triage Maps

### Map A — "Which Decision Matrix Am I In?" (10-Second Stem Router)

```mermaid
flowchart TD
    S["Read ACE Exam Stem"] --> Q1{"Storing, querying, moving, or streaming data?"}
    Q1 -->|Yes| D1["Folder 01: Databases & Storage"]
    Q1 -->|No| Q2{"Packets, IPs, CIDRs, routes, DNS, LBs, VPN, or firewalls?"}
    Q2 -->|Yes| D2["Folder 02: Networking & Load Balancing"]
    Q2 -->|No| Q3{"Who can access what, org guardrails, federation, or invoices/spend?"}
    Q3 -->|Yes| D3["Folder 03: IAM, Org Hierarchy & Billing"]
    Q3 -->|No| Q4{"Choosing/operating VMs, GKE, Cloud Run, GPUs/TPUs, IaC, or AI dev tools?"}
    Q4 -->|Yes| D4["Folder 04: Compute, GKE & IaC"]
    Q4 -->|No| D5["Folder 05: Observability, Diagnostics & Fleet Health"]

    D1 --> Sub1["Check: OLTP vs OLAP vs NoSQL / NFS vs SMB vs Lustre / PD vs Hyperdisk / Autoclass vs Soft Delete"]
    D2 --> Sub2["Check: L7 vs L4 Proxy vs Passthrough / NAT vs PGA vs IAP / LPM vs Priority / Shared VPC vs Peering"]
    D3 --> Sub3["Check: Allow vs Deny vs Org Policy / Org vs Project Custom Role / Workforce vs Workload / Billing scope"]
    D4 --> Sub4["Check: GCE vs GKE vs Cloud Run / 5 Backup Types / Node SA vs Pod KSA / TERMINATE flag"]
    D5 --> Sub5["Check: Ops Agent / Log Metric vs Log Alert / Trace vs Profiler vs Query Insights / DB Center vs Cloud Hub"]
```

### Map B — Cross-Domain Collision Traps (Where Two Folders Overlap)

```mermaid
flowchart TD
    C["Stem spans TWO domains"] --> T1{"Private VM access or egress failing?"}
    T1 -->|"Inbound SSH without public IP"| R1["IAP TCP 35.235.240.0/20 + roles/iap.tunnelResourceAccessor + OS Login (02 + 03 + 04)"]
    T1 -->|"Outbound to apt or GitHub"| R2["Public Cloud NAT on regional Cloud Router (02)"]
    T1 -->|"Outbound to Google APIs only"| R3["Private Google Access on subnet (02)"]

    C --> T2{"GKE Pods failing to start or call GCP?"}
    T2 -->|"ImagePullBackOff 403 from Artifact Registry"| R4["Grant roles/artifactregistry.reader to GKE NODE IAM SA (03 + 04)"]
    T2 -->|"Running Pod 403 on GCS, PubSub, or BQ"| R5["GKE Workload Identity: IAM workloadIdentityUser + KSA annotation (03 + 04)"]
    T2 -->|"New nodes after subnet expand cannot join"| R6["Update GKE Master Authorized Networks with expanded CIDR (02 + 04)"]

    C --> T3{"Missing VM metrics or cross-project alerts?"}
    T3 -->|"Guest OS RAM or disk missing on VMs"| R7["Install Ops Agent + grant VM SA metricWriter and logWriter (03 + 05)"]
    T3 -->|"Count exceeds N errors in M min across projects"| R8["Log-based counter metric + metric alert in central Metrics Scope (05)"]

    C --> T4{"Cost control or SQL reporting across projects?"}
    T4 -->|"Single invoice across 2 Organizations"| R9["Link both Orgs projects to ONE Billing Account (03)"]
    T4 -->|"Join logs or billing with BigQuery tables"| R10["Log Analytics linked BQ dataset OR Detailed Billing BQ export (01 + 03 + 05)"]
    T4 -->|"Hard stop spend on arbitrary VMs or BQ"| R11["Cloud Quotas OR Budget + PubSub + Cloud Run unlinker (03 + 04)"]
    T4 -->|"Native auto-pause on 1 project and 1 AI or Run API"| R12["Monthly Cloud Billing Spend Cap Budget (03)"]
```

---

## 2. Master Cross-Domain Collision Table

| Collision Pair | Symptom / Requirement | Exact Fix | Common Wrong Distractor | Folders |
| :--- | :--- | :--- | :--- | :--- |
| **Networking + IAM + Compute** | SSH into private Linux VMs without bastion host and revoke access when employee leaves | Enable **OS Login** (`enable-oslogin=TRUE` + `osLogin`/`osAdminLogin`) AND **IAP TCP Forwarding** (`35.235.240.0/20` TCP `22` + `roles/iap.tunnelResourceAccessor`) | Cloud NAT or Private Google Access (outbound-only); project SSH metadata keys | [02](../02-networking-and-lb/decision-matrix.md) · [03](../03-iam-org-and-billing/decision-matrix.md) · [04](../04-compute-and-gke/decision-matrix.md) |
| **GKE + IAM** | Pod gets `ImagePullBackOff` / `403` pulling from cross-project Artifact Registry | Grant `roles/artifactregistry.reader` to the **GKE node's IAM service account** | Granting `artifactregistry.reader` to the Pod's Kubernetes ServiceAccount | [03](../03-iam-org-and-billing/decision-matrix.md) · [04](../04-compute-and-gke/decision-matrix.md) |
| **GKE + Networking** | Expanded node subnet from `/24` to `/22`, now new nodes/admins hit control-plane block | Run `expand-ip-range --prefix-length=22` AND add the `/22` CIDR to **GKE Master Authorized Networks** | `--prefix-length=26` (shrinks/invalid); recreating the subnet | [02](../02-networking-and-lb/decision-matrix.md) · [04](../04-compute-and-gke/decision-matrix.md) |
| **Compute + Storage** | `n4` or `c4` VM needs synchronous 2-zone HA (`RPO=0`) + independent IOPS/throughput | **Hyperdisk Balanced High Availability** (`hyperdisk-balanced-high-availability`) | Regional `pd-ssd` (unsupported on `N4`/`C4`, performance tied to disk size) | [01](../01-databases-and-storage/decision-matrix.md) · [04](../04-compute-and-gke/decision-matrix.md) |
| **Observability + IAM** | Ops Agent installed on VMs with custom SA, but memory/disk metrics still absent | Grant custom VM SA **`roles/monitoring.metricWriter`** and **`roles/logging.logWriter`** | Installing legacy `stackdriver-agent`; enabling VPC Flow Logs | [03](../03-iam-org-and-billing/decision-matrix.md) · [05](../05-observability-and-diagnostics/decision-matrix.md) |
| **Observability + IAM (Sinks)** | Folder-level Log Router sink created, but destination bucket/BigQuery receives zero logs | Grant the sink's **`writerIdentity`** service account write role on the destination (e.g., `storage.objectCreator` / `bigquery.dataEditor`) | Granting write permission to the human admin who created the sink | [03](../03-iam-org-and-billing/decision-matrix.md) · [05](../05-observability-and-diagnostics/decision-matrix.md) |
| **Billing + Data** | Consolidate invoices across two Organizations vs. query resource-level spend via SQL | Single invoice = attach **one Billing Account** to all projects; SQL breakdown = **BigQuery Detailed Usage Cost export** | Assuming BigQuery billing export merges two billing accounts into one invoice | [01](../01-databases-and-storage/decision-matrix.md) · [03](../03-iam-org-and-billing/decision-matrix.md) |
| **Observability + Data** | Run SQL joins combining `_Default` Cloud Logging entries with BigQuery business tables | Upgrade log bucket to **Log Analytics** (`--enable-analytics`) and create a **linked BigQuery dataset** (`gcloud logging links create`) | Copying `_Required` logs via cron; querying raw GCS coldline exports | [01](../01-databases-and-storage/decision-matrix.md) · [05](../05-observability-and-diagnostics/decision-matrix.md) |
| **Compute + Networking** | External UDP game servers need exact client IP vs. global HTTPS web app needs Cloud CDN/Armor | UDP + client IP = **Regional External Passthrough Network LB**; Global HTTPS + CDN/Armor = **Global External Application LB (Premium Tier)** | Internal Passthrough LB (private only); Standard Tier for Global LB | [02](../02-networking-and-lb/decision-matrix.md) · [04](../04-compute-and-gke/decision-matrix.md) |
| **IAM + Storage** | External partner without Google account needs 30-minute download of one GCS object | Generate a **V4 Signed URL** (keyless IAM signBlob up to 12h via `roles/iam.serviceAccountTokenCreator`) | Making the bucket `allUsers`; creating a permanent JSON key | [01](../01-databases-and-storage/decision-matrix.md) · [03](../03-iam-org-and-billing/decision-matrix.md) |

---

## 3. Top 25 Lethal ACE One-Word Triggers

| # | Trigger Phrase in Exam Stem | Instant Answer | Matrix |
| :--- | :--- | :--- | :--- |
| 1 | Global horizontal relational ACID SQL to petabytes | **Cloud Spanner** | [01](../01-databases-and-storage/decision-matrix.md) |
| 2 | 4x PostgreSQL OLTP + real-time columnar HTAP without ETL lag | **AlloyDB for PostgreSQL** | [01](../01-databases-and-storage/decision-matrix.md) |
| 3 | Millions of single-key IoT writes/sec, sub-10ms, petabyte wide-column | **Cloud Bigtable** | [01](../01-databases-and-storage/decision-matrix.md) |
| 4 | Shared **SMB 3.0** + instant snapshots + cross-region replication | **Google Cloud NetApp Volumes** (Filestore = NFS only) | [01](../01-databases-and-storage/decision-matrix.md) |
| 5 | Multi-TB/s **POSIX parallel file system** for GPU/TPU training | **Google Cloud Managed Lustre** | [01](../01-databases-and-storage/decision-matrix.md) |
| 6 | Estimate BigQuery on-demand query cost before execution | `bq query --dry_run` -> **bytes read** (never bytes returned) | [01](../01-databases-and-storage/decision-matrix.md) |
| 7 | 15-min RPO SLA pinned strictly to 2 specific regions | **Configurable Dual-region** + `--rpo=ASYNC_TURBO` | [01](../01-databases-and-storage/decision-matrix.md) |
| 8 | Unexpected bills on empty high-churn GCS staging bucket | **Soft Delete** (7d default) -> disable with `--clear-soft-delete` | [01](../01-databases-and-storage/decision-matrix.md) |
| 9 | Autoclass bucket rejects Lifecycle rule | Autoclass blocks `SetStorageClass`/`matchesStorageClass`; **`Delete` only** | [01](../01-databases-and-storage/decision-matrix.md) |
| 10 | Route `/24` priority `1000` vs. `/16` priority `100` | **`/24` wins** — Longest Prefix Match (LPM) always beats priority | [02](../02-networking-and-lb/decision-matrix.md) |
| 11 | Quadruple `/24` subnet IPs in place with zero downtime | `expand-ip-range --prefix-length=22` (smaller prefix = bigger subnet) | [02](../02-networking-and-lb/decision-matrix.md) |
| 12 | Encrypt Dedicated Interconnect traffic in transit | **HA VPN over Cloud Interconnect** (L3 IPsec) or **MACsec** (L2) | [02](../02-networking-and-lb/decision-matrix.md) |
| 13 | Central host project owns VPC/subnets; teams deploy in separate projects | **Shared VPC** (`roles/compute.networkUser`), not VPC Peering | [02](../02-networking-and-lb/decision-matrix.md) |
| 14 | Human users sign in from Entra ID/Okta **without syncing** to Cloud Identity | **Workforce Identity Federation** (Org pool; GCDS syncs) | [03](../03-iam-org-and-billing/decision-matrix.md) |
| 15 | Delegate `roles/orgpolicy.policyAdmin` for one folder | Grant at **Organization level** + IAM Condition with **Tags** | [03](../03-iam-org-and-billing/decision-matrix.md) |
| 16 | Share a Custom IAM Role across projects in a folder & pause during audit | Create at **Organization level** (never Folder); `--stage=DISABLED` | [03](../03-iam-org-and-billing/decision-matrix.md) |
| 17 | Safely add one IAM binding via CLI without wiping existing policy | `gcloud projects add-iam-policy-binding` (never raw partial `set-iam-policy`) | [03](../03-iam-org-and-billing/decision-matrix.md) |
| 18 | Domain users creating unauthorized projects/billing accounts after Org setup | Remove default `domain:...` **`projectCreator`** & **`billing.creator`** bindings | [03](../03-iam-org-and-billing/decision-matrix.md) |
| 19 | Launch `a3-highgpu-1g` / `g2-standard-4` / Spot VM or Cloud TPU | `--maintenance-policy=TERMINATE`; no `--accelerator` on A2/A3/G2 (N1-only) | [04](../04-compute-and-gke/decision-matrix.md) |
| 20 | Scheduled DR backup vs. instant rollback vs. whole-VM multi-disk clone | **Standard Snapshot** vs. **Instant Snapshot** vs. **Machine Image** | [04](../04-compute-and-gke/decision-matrix.md) |
| 21 | Continuous 24/7 non-HTTP Kafka/Pub/Sub pull container on Cloud Run | **Cloud Run Worker pool** (batch exit-0 = Jobs; HTTP = Services) | [04](../04-compute-and-gke/decision-matrix.md) |
| 22 | Declare GCP resources as Kubernetes YAML with continuous drift reconciliation | **Config Connector** / **Config Controller** (not Helm or Fabric FAST) | [04](../04-compute-and-gke/decision-matrix.md) |
| 23 | Alert if error string occurs `> 15 times in 5 min` across 4 projects | **Log-based counter metric** + metric alert in central **Metrics Scope** | [05](../05-observability-and-diagnostics/decision-matrix.md) |
| 24 | Which microservice hop adds latency vs. CPU flame graph vs. slow SQL index | **Cloud Trace** vs. **Cloud Profiler** vs. **Query Insights & Index Advisor** | [05](../05-observability-and-diagnostics/decision-matrix.md) |
| 25 | Multi-engine DB fleet health/NIST 800-53 vs. app ops home vs. GCP outage | **Database Center** vs. **Cloud Hub** vs. **Personalized Service Health** | [05](../05-observability-and-diagnostics/decision-matrix.md) |

---

## 4. The 90-Second ACE Elimination Protocol

1. **Extract the hard constraint first** (*"least privilege"*, *"zero downtime"*, *"no static keys"*, *"without syncing"*, *"RPO = 0"*, *"SMB 3.0"*, *"lowest cost"*).
2. **Check the scope & direction** (Org vs. Folder vs. Project; Global vs. Regional; Inbound vs. Outbound; Node SA vs. Pod KSA; Allow vs. Deny).
3. **Kill legacy/impossible distractors immediately** (Deployment Manager, `stackdriver-agent`, Memcached, Folder-level custom role, shrinking subnets, `--maintenance-policy=MIGRATE` on GPU/Spot, `ASYNC_TURBO` on Multi-region, BigQuery export merging invoices).
4. **Pick the Google-native managed default** over cron scripts, bastion hosts, self-managed VMs, or static JSON keys.

Ready? Close this tab and open [drill.md](./drill.md).
