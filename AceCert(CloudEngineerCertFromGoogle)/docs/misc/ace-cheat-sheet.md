# GCP ACE Quick-Decode Cheat Sheet

Fast lookup for naming conventions, networking rules, and service pickers on the Associate Cloud Engineer exam.

---

## 1. IAM Roles & Permissions

### Role Pattern: `roles/<service>.<resource><level>`
Read right-to-left: `roles/iam.serviceAccountKeyAdmin` = **Admin** of **serviceAccountKey** in **iam**.

*(No `<resource>` = entire service, e.g. `roles/storage.admin` — usually too broad for least privilege.)*

| Suffix | Grants | Exam Examples |
| :--- | :--- | :--- |
| `Viewer` / `Reader` | Read-only (`get`, `list`) | `storage.objectViewer`, `artifactregistry.reader`, `bigquery.dataViewer` |
| `User` | Use an existing resource; no create/delete/IAM edits | `iam.serviceAccountUser` (`actAs`), `bigquery.jobUser`, `billing.user`, `compute.networkUser` |
| `Creator` | Create new resources only (often no read/delete) | `storage.objectCreator`, `resourcemanager.projectCreator` |
| `Writer` / `Publisher` | Write/push data or artifacts; no IAM/admin | `artifactregistry.writer`, `logging.logWriter`, `monitoring.metricWriter`, `pubsub.publisher` |
| `Editor` | Full CRUD on resource/data; usually no IAM edits | `bigquery.dataEditor` |
| `Admin` / `Owner` | Full control **including `setIamPolicy`** & delete | `iam.serviceAccountAdmin`, `storage.objectAdmin`, `compute.instanceAdmin.v1` |

### Permission Pattern: `<service>.<resource>.<verb>`
- `iam.serviceAccounts.actAs` → attach/impersonate an existing service account (SA) — comes from `serviceAccountUser`.
- `*.setIamPolicy` → change who has access (usually `Admin`/`Owner` only).

### Frequent Noun Splits
- **Service accounts (`iam.*`):**
  - Lifecycle/use: `serviceAccountAdmin` (create/delete SA) · `serviceAccountUser` (attach/act as SA).
  - Credentials: `serviceAccountKeyAdmin` (static keys) · `serviceAccountTokenCreator` (short-lived tokens, no keys).
- **BigQuery (`bigquery.*`):** `dataViewer`/`dataEditor`/`dataOwner` (tables) vs. `jobUser` (run queries) vs. `user` (run queries + create own datasets).
- **Cloud Storage (`storage.*`):** `objectViewer`/`objectCreator`/`objectUser`/`objectAdmin` (objects only) vs. `admin` (buckets + objects + IAM).
- **Billing:** Linking a project needs both: `billing.projectManager` (on project) + `billing.user` (on billing account). Billing accounts are **independent of Organizations** (can span multiple Orgs for one invoice).

---

## 2. Resource Hierarchy & Policy Inheritance

`Organization → Folders → Projects → Resources`

- **IAM Allow:** Additive downward. A child cannot revoke an Allow inherited from a parent.
- **IAM Deny:** Always overrides Allow, regardless of hierarchy level.
- **Org Policies (`constraints/<service>.<rule>`):** Inherit downward and *can* be overridden at child nodes. Role `roles/orgpolicy.policyAdmin` can **only** be granted at the Organization level (narrow scope with IAM Conditions + Tags).

---

## 3. `gcloud` CLI Grammar & Tool Boundaries

Pattern: `gcloud [beta] <service> <resource> <verb> --flags`

- **Standard verbs:** `list` (many) · `describe` (one) · `create` / `delete` · `update` (modify) · `add-iam-policy-binding`.
- **Tool boundaries:**
  - `gcloud container` → GKE clusters/node pools.
  - `kubectl` → pods/deployments inside a cluster.
  - `gcloud storage` → Cloud Storage (modern replacement for `gsutil`).
  - `bq` → BigQuery datasets/tables/queries (`bq query --dry_run` estimates **bytes read** for on-demand cost).
- **Context flags:** `--project`, `--zone`, `--region` (per command); change defaults with `gcloud config set` or `gcloud config configurations activate`.

---

## 4. Compute Engine Machine-Type Naming

Pattern: `<series>-<profile>-<vCPUs>` (e.g., `n2d-highmem-8`, `c4-highcpu-16`)

| Part | Values |
| :--- | :--- |
| **Series (purpose)** | `e2` cost-optimized · `n2`/`n4` general purpose · `c3`/`c4` compute-optimized · `m3` memory-optimized · `a3`/`g2` GPU · `t2a`/`t2d` scale-out |
| **CPU suffix** (on series) | *(none)* = Intel · `d` = AMD · `a` = Arm |
| **Profile (RAM/vCPU)** | `highcpu` (low RAM) < `standard` (balanced) < `highmem` (high RAM) |

---

## 5. Networking

### VPC & Firewall Basics
- **Scope:** VPC network = **global** · Subnets = **regional** (span all zones in a region).
- **Modes:** **Auto mode** (1 subnet/region automatically, fixed `10.128.0.0/9` range) vs. **Custom mode** (manual CIDRs — always pick for production/peering/hybrid to avoid IP overlap).
- **Firewall rules:** Stateful; lower priority number wins (`0` beats `1000`). Implied rules at `65535`: **deny all ingress**, **allow all egress**.
- **Firewall targets (most secure → least):** **Service Account** (identity-based, IAM-controlled) > **Network Tag** (anyone with VM edit rights can change) > **IP range**.

### Private VM Traffic Paths (No External IP)

| Need | Service / Pattern | Direction |
| :--- | :--- | :--- |
| Reach the public internet (updates, external APIs) | **Cloud NAT** (regional, uses Cloud Router) | Outbound only |
| Reach Google Cloud APIs (Storage, BigQuery, etc.) | **Private Google Access** (enabled per subnet) | Outbound only |
| SSH / RDP into private VMs without a bastion | **IAP TCP Forwarding** (Identity-Aware Proxy) + `roles/iap.tunnelResourceAccessor` | Inbound tunnel |
| IAM-managed Linux SSH accounts (auto-revoke on offboard) | **OS Login** (`enable-oslogin=TRUE` + `roles/compute.osLogin`) | Auth layer |

### Magic GCP CIDR Ranges

| CIDR | Purpose |
| :--- | :--- |
| `35.235.240.0/20` | IAP TCP forwarding (allow ingress TCP `22`/`3389` from this range) |
| `130.211.0.0/22` & `35.191.0.0/16` | Cloud Load Balancer health-check probes |
| `199.36.153.8/30` | Private Google Access VIP (`private.googleapis.com`) |
| `199.36.153.4/30` | Restricted Google Access VIP (`restricted.googleapis.com`, VPC Service Controls / VPC-SC) |

### Connecting Networks

| Scenario | Pick | Key Constraint |
| :--- | :--- | :--- |
| Central network team manages VPC/firewalls; app projects attach VMs | **Shared VPC** | Same Organization only (Host + Service projects) |
| Connect two independent VPCs privately (same or different Org) | **VPC Network Peering** | Non-transitive (`A↔B` and `B↔C` does **not** connect `A↔C`); no overlapping CIDRs |
| Encrypted on-prem tunnel over public internet | **HA VPN** (Cloud VPN) | 99.99% SLA, BGP via Cloud Router, up to 3 Gbps/tunnel |
| High-bandwidth, low-latency private link to on-prem (no public internet) | **Cloud Interconnect** | **Dedicated** (10/100 Gbps direct) vs. **Partner** (50 Mbps–50 Gbps via carrier) |

### Load Balancer Picker

| Traffic | Global vs. Regional | Pick |
| :--- | :--- | :--- |
| HTTP / HTTPS (Layer 7, URL routing, Cloud CDN, Cloud Armor) | Global or Regional | **Application Load Balancer** (External or Internal) |
| TCP / SSL with termination, multi-region failover | Global or Regional | **Proxy Network Load Balancer** |
| TCP / UDP / ESP / ICMP, preserve client IP, ultra-low latency | Regional only | **Passthrough Network Load Balancer** |

---

## 6. Other High-Yield Pickers

### Compute Runtime
- **Compute Engine:** Full OS control, lift-and-shift, custom kernels, stateful VMs.
- **GKE:** Multi-container orchestration, Kubernetes portability; Autopilot (managed nodes) vs. Standard (node control). Use **Workload Identity Federation** (Kubernetes SA / KSA annotation + `roles/iam.workloadIdentityUser`) instead of JSON keys.
- **Cloud Run:** Stateless containers, scale-to-zero, HTTP/events, zero cluster ops.
- **Cloud Run functions:** Lightweight single-purpose event-driven code (HTTP or Eventarc/Pub/Sub/Cloud Storage triggers).
- **App Engine:** Managed PaaS (Standard = fast scale-to-zero sandbox; Flexible = custom Docker on VMs).

### Storage & Databases

| Need | Pick |
| :--- | :--- |
| Unstructured files/objects | **Cloud Storage** (`Standard` frequent · `Nearline` 30d · `Coldline` 90d · `Archive` 365d; `--rpo=ASYNC_TURBO` = 15-min RPO on **Dual-region only**) |
| VM block storage (persistent) | **Hyperdisk** (independent IOPS/throughput, required on `N4`/`C4`; `hyperdisk-balanced-high-availability` for sync 2-zone RPO=0) · **Persistent Disk** (general/legacy) |
| VM scratch storage (ephemeral) | **Local SSD** |
| Relational, regional, lift-and-shift MySQL/Postgres/SQL Server | **Cloud SQL** (or **AlloyDB** for high-perf PostgreSQL) |
| Relational, horizontal scale, global strong consistency | **Cloud Spanner** |
| NoSQL document store (mobile/web, real-time sync) | **Firestore** |
| NoSQL wide-column, sub-10ms, petabyte IoT/time-series | **Cloud Bigtable** |
| Analytics data warehouse (PB-scale SQL, serverless) | **BigQuery** |
| Sub-ms in-memory cache (Redis/Memcached) | **Memorystore** |
