# 06 — Mixed Interleaved Tie-Breaker Drill (Closed-Book)

- **Format:** **30 interleaved items** across all five ACE decision matrices with **zero topic headers or domain hints**:
  - **Part 1 (R1–R10):** 10 rapid blank-page recall prompts (2 per domain, shuffled) — write the exact service, role, rule, or CLI flag cold without options.
  - **Part 2 (Q1–Q20):** 20 fresh ACE-style tie-breaker MCQs (17 single-select A–D + 3 multi-select *"Choose two"* A–E; balanced across all 5 domains, shuffled, including cross-domain collision scenarios).
- **Recommended Timer:** **35–45 minutes** closed-book. Close [decision-matrix.md](./decision-matrix.md) and folders `01`–`05` before starting.
- **How to use:** Write all 30 answers on scratch paper before scrolling past the divider to **Answer Key & Explanations**, then map every miss in the **5-Matrix Diagnostic Scorecard** to see exactly which topic folder to re-drill.

---

## Part 1: Rapid Blank-Page Interleaved Prompts (R1–R10)

Write the exact GCP service, IAM role/rule, or `gcloud`/`kubectl`/`bq` mechanism for each scenario.

- **R1.** A VPC route table has `10.90.0.0/16` (priority `20`, next hop `gw-alpha`) and `10.90.12.0/24` (priority `900`, next hop `gw-beta`). Which next hop receives traffic for `10.90.12.88`, and why?
- **R2.** Your compliance lead asks why `_Required` Cloud Logging entries cannot be shortened from 400 days to 30 days, and asks how to retain `_Default` logs for 180 days without exporting them out of Cloud Logging. What two rules apply?
- **R3.** An engineering team wants to attach a single 2 TB block disk to an `n4-standard-8` VM with synchronous two-zone high availability (`RPO = 0`) and independent IOPS/throughput scaling. Which disk type must they choose, and why does `pd-ssd` fail?
- **R4.** After an employee is terminated from corporate IAM, their SSH access to private Linux VMs must stop immediately without managing a bastion host or editing VM SSH metadata. Name the two GCP features required together (plus the IAP source CIDR).
- **R5.** An external GitHub Actions workflow needs to deploy container images to Artifact Registry in project `release-prod` without storing long-lived service account JSON keys. Which project-level federation mechanism should you configure?
- **R6.** A production Compute Engine VM with 4 attached data disks needs a single crash-consistent point-in-time clone preserving all 4 disks, labels, and metadata—and you will NOT use it inside a Managed Instance Group template. Which GCE backup/cloning resource fits?
- **R7.** A Cloud Run service has a broken `v2` revision receiving 50% of live traffic. Name the exact `gcloud` subcommand concept used to shift 100% of traffic back to `v1` immediately, and note what happens to future deploys if traffic was pinned explicitly by revision name.
- **R8.** Your security team wants to prevent anyone—including Project Owners—from creating static service account keys across the `Payments` folder, and wants to delegate managing that constraint to a folder security lead. Name the Organization Policy constraint and the hierarchy level where `roles/orgpolicy.policyAdmin` must be granted.
- **R9.** A data engineering team wants to estimate the exact dollar cost of an unexecuted BigQuery on-demand query on a 40 TB table. Which `bq` flag should they run, and which metric (`bytes read` vs. `bytes returned`) determines the charge?
- **R10.** A GKE Standard cluster's newly scheduled Pods are stuck in `ImagePullBackOff` (`403 Forbidden`) when pulling private images from Artifact Registry in another project. Which identity actually performs the image pull, and what IAM role does it need?

---

## Part 2: Interleaved ACE Tie-Breaker MCQs (Q1–Q20)

### Q1
A regional medical-imaging startup deploys a 3D rendering cluster on `g2-standard-8` Compute Engine VMs (NVIDIA L4 GPUs) in `us-central1-a`. Their Terraform deployment fails during VM creation with an API error. Reviewing the configuration, you see `--machine-type=g2-standard-8`, `--accelerator=type=nvidia-l4,count=1`, and `--maintenance-policy=MIGRATE`. What must you change so the VMs provision successfully?

- **A.** Keep `--accelerator=type=nvidia-l4,count=1` and change `--maintenance-policy=TERMINATE`, because `G2` instances require explicit accelerator attachment.
- **B.** Remove `--accelerator` (GPUs are pre-attached on `G2`/`A2`/`A3`/`A4`/`G4` series; `--accelerator` is legacy `N1`-only) and change `--maintenance-policy=TERMINATE` (GPU VMs cannot live-migrate).
- **C.** Switch `--machine-type` to `e2-standard-8`, keep `--accelerator=type=nvidia-l4,count=1`, and keep `--maintenance-policy=MIGRATE`.
- **D.** Replace the GPUs with Cloud TPUs and set `--maintenance-policy=MIGRATE` so rendering survives host maintenance events.

### Q2
A global shipping company operates a private subnet `dock-ops-sub` (`10.75.4.0/24`) in `europe-west1` whose VMs have no external IP addresses. The VMs must pull security updates from `deb.debian.org` and push telemetry to a partner's public HTTPS webhook on the internet, while blocking all unsolicited inbound traffic from the internet. What should you configure?

- **A.** Enable Private Google Access on `dock-ops-sub` and create a custom route to `restricted.googleapis.com`.
- **B.** Configure a Public **Cloud NAT** gateway attached to a regional Cloud Router in `europe-west1` serving `dock-ops-sub`.
- **C.** Create a VPC firewall ingress allow rule from `35.235.240.0/20` on TCP port `443` and grant VMs `roles/iap.tunnelResourceAccessor`.
- **D.** Configure VPC Network Peering between the VPC and the public internet gateway.

### Q3
A fintech platform's checkout microservice runs on Cloud Run and writes to an AlloyDB for PostgreSQL cluster. Customers report intermittent 2-second delays during checkout. Engineering needs to answer three separate questions:
1. Which network/service hop between the API gateway, checkout service, and payment adapter accounts for the 2-second latency?
2. Which Go function inside the checkout container is burning 70% of CPU cycles continuously?
3. Which missing composite index is causing sequential scans on the `orders` table in AlloyDB?

Which trio of tools should you use?

- **A.** #1 Cloud Profiler; #2 Cloud Trace; #3 Database Center
- **B.** #1 VPC Flow Logs; #2 Ops Agent; #3 Cloud Hub
- **C.** #1 **Cloud Trace**; #2 **Cloud Profiler**; #3 **Query Insights & Index Advisor**
- **D.** #1 Cloud Trace; #2 Error Reporting; #3 Managed Service for Prometheus

### Q4
A hospitality group must onboard two external identity populations into Google Cloud without creating Google Workspace accounts or exporting static JSON service account keys:
1. 3,500 seasonal hotel managers authenticating via Ping Identity (SAML 2.0) who must access Cloud Console **without syncing user objects into Cloud Identity**.
2. A self-hosted GitLab Runner cluster in an on-premises DMZ that pushes container images to Artifact Registry in project `hotel-builds`.

Which identity pair satisfies both requirements?

- **A.** #1 Google Cloud Directory Sync (GCDS); #2 Project-level Workforce Identity Federation
- **B.** #1 **Organization-level Workforce Identity Federation** (SAML 2.0 pool); #2 **Project-level Workload Identity Federation** (OIDC pool)
- **C.** #1 Project-level Workload Identity Federation; #2 Organization-level Workforce Identity Federation
- **D.** #1 Cloud Identity automated SCIM provisioning; #2 Static service account JSON key stored in GitLab CI variables

### Q5
A pharmaceutical company is troubleshooting two shared-storage migrations on Google Cloud:
1. A Linux genomics alignment tool moved from on-premises NFS onto **Cloud Storage FUSE** and now fails with POSIX file-locking errors and poor random small-file latency; it only needs standard regional NFSv3 access (no SMB, no multi-TB/s parallel HPC cluster).
2. A Windows clinical-reporting suite requires a shared **SMB 3.0** volume with instant space-efficient snapshots and cross-region replication to a secondary DR region.

Which pair of storage services fixes both migrations?

- **A.** #1 **Filestore**; #2 **Google Cloud NetApp Volumes**
- **B.** #1 Google Cloud NetApp Volumes; #2 Filestore Enterprise
- **C.** #1 Cloud Storage Archive with Autoclass; #2 Google Cloud Managed Lustre
- **D.** #1 Hyperdisk Throughput attached read-write to all Linux VMs simultaneously; #2 Cloud Storage FUSE

### Q6
An SRE team monitors 18 production projects and wants an alert to fire whenever the structured log field `error_code="CARD_DECLINED"` appears **more than 25 times within any 5-minute window across all 18 projects combined**. Meanwhile, VMs in those projects show CPU utilization in Cloud Monitoring, but **guest OS memory usage and disk utilization** are missing. What should you configure?

- **A.** Create a single **log-based alerting policy** on a central Metrics Scope for the threshold, and enable VPC Flow Logs on each VM subnet for guest OS memory.
- **B.** Create a **log-based counter metric** paired with a **metric-based alerting policy** inside a central **Metrics Scope** covering all 18 projects, and install the **Ops Agent** on the VMs (ensuring their service account has `roles/monitoring.metricWriter` and `roles/logging.logWriter`).
- **C.** Install legacy `stackdriver-agent` on the VMs, and create a separate log-based alerting policy in each of the 18 projects configured to count 25 occurrences per 5 minutes.
- **D.** Export all logs to a Cloud Storage Archive bucket and schedule a Cloud Run Job every 5 minutes to inspect VM memory and count declined-card logs.

### Q7
A digital consultancy is creating a **brand-new** Cloud Billing account for a retail client and linking an existing project (`client-storefront-prod`) to that new account. Separately, the client's FinOps analyst needs permission to create budgets and configure BigQuery billing exports on that billing account **without** being able to link or unlink projects. Which IAM setup follows least privilege?

- **A.** Confirm you hold `roles/billing.admin` before creating the billing account, and grant the analyst `roles/billing.viewer`.
- **B.** Confirm you hold **`roles/billing.projectManager`** on `client-storefront-prod` (creating the new billing account automatically grants you `roles/billing.admin` on it), and grant the analyst **`roles/billing.costsManager`** on the billing account.
- **C.** Confirm you hold `roles/billing.costsManager` on `client-storefront-prod`, and grant the analyst `roles/billing.user` on the billing account.
- **D.** Grant both yourself and the analyst `roles/owner` at the Organization level so billing linkage and budget alerts work across all projects.

### Q8
Three product teams inside the same Google Cloud Organization run workloads in separate projects (`billing-app`, `inventory-app`, `shipping-app`) for clean cost separation and IAM boundaries. The central network engineering team must retain sole control over VPC subnets, Cloud NGFW rules, and the HA VPN connection to an on-premises ERP system—and all three product projects must route to that on-premises ERP over the single central HA VPN tunnel without duplicating VPN gateways. Which VPC architecture should you select?

- **A.** Create three separate VPCs and connect them in a hub-and-spoke topology via **VPC Network Peering** to the VPN hub VPC, relying on transitive peering to reach on-premises.
- **B.** Create a **Shared VPC** with a central host project owning the VPC, subnets, firewalls, and HA VPN; attach `billing-app`, `inventory-app`, and `shipping-app` as service projects and grant teams **`roles/compute.networkUser`** on their assigned subnets.
- **C.** Place all three teams' VMs, databases, and IAM bindings inside one monolithic project using an auto-mode VPC.
- **D.** Enable Private Google Access on three isolated VPCs so traffic automatically transits the central HA VPN tunnel.

### Q9
A genomics lab created a high-churn Cloud Storage bucket `gs://seq-scratch-01` where nightly pipelines write 8 TB of temporary FASTQ files and delete them 2 hours later; Finance is surprised by ongoing multi-terabyte storage charges on the empty bucket. Separately, the lab enabled **Autoclass** (terminal class `ARCHIVE`) on `gs://seq-archive-01`, and a script fails when trying to add a Lifecycle rule transitioning objects to `NEARLINE` after 15 days. What accurately explains both situations?

- **A.** **Soft Delete** is enabled by default (7-day retention) on new buckets and bills standard storage for deleted objects until disabled (`--clear-soft-delete`); **Autoclass** blocks Lifecycle `SetStorageClass` / `matchesStorageClass` rules (allowing only `Delete` lifecycle rules).
- **B.** Object Versioning is enabled by default on all new buckets; Autoclass blocks all Lifecycle rules including `Delete`.
- **C.** Bucket Lock retains deleted staging objects for 7 days by default; Autoclass allows `SetStorageClass` rules only when Uniform Bucket-Level Access is disabled.
- **D.** Standard class objects incur a 30-day early-deletion fee; Autoclass requires moving objects to `COLDLINE` manually before `ARCHIVE`.

### Q10
During a holiday traffic surge, a GKE Standard cluster's Horizontal Pod Autoscaler (HPA) scales a stateless web Deployment from 4 replicas to 18 replicas, yet 10 newly created Pods remain stuck in `Pending` with `0/3 nodes are available: 3 Insufficient cpu`. When a newly hired SRE tries to inspect the Pods from their laptop after running `gcloud container clusters get-credentials`, `kubectl get pods` fails with an authentication plugin missing error. What are the two root causes?

- **A.** HPA scales Pod replica counts only and does not add worker nodes—enable **Cluster Autoscaler** on the node pool; the SRE must install **`gke-gcloud-auth-plugin`** (required for `kubectl` on GKE 1.26+).
- **B.** Vertical Pod Autoscaler (VPA) must replace HPA to provision extra worker nodes; the SRE must run `docker login` to authenticate `kubectl`.
- **C.** The cluster must be converted in place from GKE Standard to GKE Autopilot; the SRE needs `roles/owner` on the project.
- **D.** HPA cannot scale past 8 Pods without Cloud Load Balancing; the SRE must enable `--internal-ip` on `kubectl`.

### Q11
A SaaS analytics vendor hosts a private scoring API inside `vendor-vpc` (`10.10.0.0/16`) and must expose it privately to 30 external enterprise customer VPCs—several of which also use `10.10.0.0/16` internally—without traversing the public internet, without re-IPing any customer subnet, and without allowing the vendor VPC to initiate connections back into customer VPCs. Which Google Cloud networking mechanism should you configure?

- **A.** Configure VPC Network Peering between `vendor-vpc` and all 30 customer VPCs.
- **B.** Publish the API using **Private Service Connect (PSC)** (a Service Attachment behind an Internal Load Balancer in `vendor-vpc`) and have customers connect via **PSC endpoints** in their own VPCs.
- **C.** Attach all 30 external customer projects to `vendor-vpc` as Shared VPC service projects.
- **D.** Enable Private Google Access on each customer subnet so VMs can reach `vendor-vpc` over Google's backbone.

### Q12
Your security audit flags a risk in your production VPC: legacy VPC firewall rules allow port `5432` to any VM carrying the network tag `db-tier`, which means any developer with Compute Instance Admin rights could attach that plain string tag to a test VM and gain firewall access. Security wants identity-governed firewall targeting enforced from a central folder-level policy that evaluates organization guardrails first and then delegates non-matching traffic down to project VPC rules. What should you deploy?

- **A.** Keep legacy network tags and set firewall rule priority to `65535` so implied rules override developer changes.
- **B.** Deploy a **Cloud NGFW Hierarchical Firewall Policy** on the folder using **IAM-governed Secure Tags** (binding controlled by `roles/resourcemanager.tagUser`) or **Service Accounts** as rule targets, and use the **`goto_next`** action to pass unmatched traffic to lower-level VPC firewall rules.
- **C.** Replace all firewall tags with ephemeral internal IP addresses and enforce `constraints/compute.vmExternalIpAccess`.
- **D.** Enable VPC Flow Logs on the subnet so unauthorized tag edits are automatically blocked at ingress.

### Q13
A global logistics exchange is launching two customer-facing applications on Google Cloud:
1. A worldwide container-booking ledger requiring **full ANSI SQL with ACID transactions**, **strong external consistency** across continents, and seamless horizontal scaling past 40 TB.
2. A mobile driver-companion app requiring a serverless **NoSQL document store** with real-time client listeners and built-in **offline synchronization** when drivers lose cellular coverage in rural areas.

Which pair of databases matches both workloads?

- **A.** #1 Cloud SQL Enterprise Plus; #2 Cloud Bigtable
- **B.** #1 **Cloud Spanner**; #2 **Firestore (Native mode)**
- **C.** #1 BigQuery; #2 Memorystore for Valkey
- **D.** #1 AlloyDB for PostgreSQL; #2 Cloud Storage Standard

### Q14
A newly provisioned domain-backed Google Cloud Organization (`acme-robotics.com`) discovers that engineers across the company have been creating unauthorized GCP projects and self-serve Cloud Billing accounts without approval. Separately, an operations engineer ran `gcloud projects set-iam-policy prod-api partial-policy.json` containing only a new `roles/logging.viewer` binding, accidentally locking out all CI/CD pipelines and admins. What explains both incidents and their fixes?

- **A.** Domain users receive `roles/resourcemanager.organizationAdmin` by default (downgrade them in Google Admin Console); `set-iam-policy` creates an IAM Deny policy when bindings are omitted.
- **B.** A new domain-backed Organization grants `domain:acme-robotics.com` **`roles/resourcemanager.projectCreator`** and **`roles/billing.creator`** at the Org level by default (remove both bindings and grant them only to a provisioning group/SA); **`set-iam-policy` replaces the entire allow policy** (use **`gcloud projects add-iam-policy-binding`** for single additions, or preserve existing bindings + `etag` from `get-iam-policy`).
- **C.** Standalone Organizations link every domain user to `roles/owner`; JSON files reset policies in `set-iam-policy` unless converted to YAML.
- **D.** GCDS automatically creates one project per employee; `roles/logging.viewer` conflicts with `roles/editor` and removes it automatically.

### Q15
An enterprise SRE team operates 60 Cloud SQL, AlloyDB, Spanner, and Firestore databases across 15 projects, plus customer-facing applications registered in App Hub. Leadership wants:
1. One AI-assisted dashboard to audit database fleet health, backup gaps, and **NIST 800-53** compliance across all 15 projects.
2. One app-centric operational home to view active deployments, incidents, and health across App Hub applications.
3. Programmatic visibility into Google Cloud infrastructure incidents specifically impacting their own projects and regions.

Which trio of Google Cloud tools matches #1, #2, and #3?

- **A.** #1 Cloud Hub; #2 Database Center; #3 VPC Flow Logs
- **B.** #1 **Database Center**; #2 **Cloud Hub**; #3 **Personalized Service Health**
- **C.** #1 Active Assist; #2 Cloud Profiler; #3 Cloud Asset Inventory
- **D.** #1 Query Insights; #2 Personalized Service Health; #3 Managed Service for Prometheus

### Q16
A stateless web tier running in a Regional Managed Instance Group (MIG) with an HTTP autohealing health check keeps terminating and recreating healthy VMs every 60 seconds because their startup script takes 4 minutes to warm up caches. Once stabilized, the team must roll out a patched custom boot image across all VMs in the MIG with zero downtime. What should you do?

- **A.** Disable the autohealing health check permanently, and edit the existing Instance Template in place to point to the new image.
- **B.** Increase **`--initial-delay`** on the MIG autohealing policy above `240` seconds, create a **new Instance Template** referencing the patched custom image (Instance Templates are immutable), and trigger a **rolling update** (`rolling-action start-update`) on the MIG.
- **C.** Convert the Regional MIG into an Unmanaged Instance Group and capture a Machine Image to assign directly to the group template.
- **D.** Lower the MIG CPU autoscaling target to `0.30` and enable Instant Snapshots to prevent health-check terminations.

### Q17
A security team needs a custom IAM role `netInspector` used across eight projects inside the `Core-Infra` folder, and wants the ability to **temporarily suspend all active bindings** of `netInspector` during an external compliance review without deleting the role. Which implementation complies with Google Cloud IAM rules?

- **A.** Create `netInspector` at the `Core-Infra` folder level and set `--stage=DEPRECATED` during the review.
- **B.** Create `netInspector` at the **Organization** level (custom roles can only live at Organization or Project, never Folder) and set **`--stage=DISABLED`** during the review to suspend all bindings without deleting the role.
- **C.** Create `netInspector` inside one project, share it across the other seven projects via a folder allow policy, and delete it during the review (restoring within 30 days).
- **D.** Create `netInspector` at the `Core-Infra` folder level and attach an IAM Deny policy blocking `roles/viewer`.

### Q18 *(Choose two)*
A compliance mandate requires a U.S. Cloud Storage bucket whose objects stay strictly inside `us-central1` and `us-east1` with a **guaranteed 15-minute RPO SLA** for newly written objects, AND a **7-year immutable WORM retention policy** that cannot be shortened or removed even by a Project Owner. Which two configurations must you apply?

- **A.** Create a **configurable Dual-region** bucket (`--location=us --placement=us-central1,us-east1`) with Turbo Replication (**`--rpo=ASYNC_TURBO`**).
- **B.** Create a Multi-region bucket in `US` with `--rpo=ASYNC_TURBO` for faster replication across all U.S. regions.
- **C.** Configure a 7-year bucket **Retention Policy** and permanently **lock** it (**Bucket Lock**), or use locked Object Retention in Compliance mode.
- **D.** Enable 7-day Soft Delete and Object Versioning so Project Owners cannot purge objects for 7 years.
- **E.** Enable Autoclass with terminal class `ARCHIVE` to lock objects immutably for 7 years.

### Q19 *(Choose two)*
Your organization enforces `constraints/iam.disableServiceAccountKeyCreation`. A release engineer needs to run a few local `gcloud` commands temporarily using the privileges of `release-deployer@prod-ops.iam.gserviceaccount.com`—**not** attach that service account to a VM, and **without** downloading any static JSON key. Which two actions enable secure short-lived impersonation following least privilege?

- **A.** Grant **`roles/iam.serviceAccountTokenCreator`** **on** `release-deployer@prod-ops.iam.gserviceaccount.com` to the release engineer.
- **B.** Have the engineer invoke `gcloud` with **`--impersonate-service-account=release-deployer@prod-ops.iam.gserviceaccount.com`** (issuing a short-lived 1-hour OAuth token by default).
- **C.** Grant `roles/iam.serviceAccountKeyAdmin` on `release-deployer` so the engineer can mint a temporary JSON key.
- **D.** Grant `roles/iam.serviceAccountUser` on the project and pass `--scopes=cloud-platform` to `gcloud`.
- **E.** Grant the engineer `roles/owner` on `prod-ops` so `gcloud` automatically switches to `release-deployer`.

### Q20 *(Choose two)*
A security analytics team wants to run standard SQL joins combining the past 90 days of `_Default` Cloud Logging entries with a `customer_tiers` table in BigQuery, AND simultaneously route a real-time copy of all Folder-level audit logs into an external Splunk SIEM via Pub/Sub. Which two steps are required for this architecture to work?

- **A.** Upgrade the `_Default` log bucket to **Log Analytics** (`--enable-analytics`, `90`-day retention) and create a **linked BigQuery dataset** (`gcloud logging links create`) so BigQuery can query and join logs in place.
- **B.** Create a Folder-level aggregated Log Router sink (`--folder=... --include-children`) targeting the Pub/Sub topic and grant the sink's **`writerIdentity`** service account **`roles/pubsub.publisher`** on that topic.
- **C.** Grant the human engineer who created the Folder sink `roles/pubsub.publisher`, because Log Router sinks execute under the creator's user identity.
- **D.** Query the `_Required` log bucket directly via Cloud Trace, since Log Analytics cannot join with BigQuery tables.
- **E.** Configure a Cloud Billing export into `_Default` so Splunk receives real-time audit logs without Pub/Sub.

---
---

## Answer Key & Explanations

### Part 1: Rapid Blank-Page Answers (R1–R10)

| # | Answer | Why / Key Rule | Folder |
| :--- | :--- | :--- | :--- |
| **R1** | **`gw-beta`** (`10.90.12.0/24`) | **Longest Prefix Match (LPM)** always beats route `--priority` (`/24` beats `/16` despite priority `900` vs `20`). Priority only breaks identical-CIDR ties. | [02](../02-networking-and-lb/decision-matrix.md) |
| **R2** | `_Required` is **fixed at 400 days** (free, cannot be shortened/deleted); update **`_Default` bucket retention** to `180d` (`gcloud logging buckets update _Default --retention-days=180`) | `_Default` (and custom buckets) support `1` to `3,650` days of retention in Cloud Logging without exporting. | [05](../05-observability-and-diagnostics/decision-matrix.md) |
| **R3** | **Hyperdisk Balanced High Availability** (`hyperdisk-balanced-high-availability`) | Synchronous 2-zone HA (`RPO=0`) + independent IOPS/throughput scaling; `pd-ssd` ties performance to disk size and is **unsupported on `N4`/`C4`** machine series. | [01](../01-databases-and-storage/decision-matrix.md) |
| **R4** | **OS Login** (`enable-oslogin=TRUE` + `roles/compute.osLogin`/`osAdminLogin`) + **IAP TCP Forwarding** (`roles/iap.tunnelResourceAccessor` + firewall ingress TCP `22` from **`35.235.240.0/20`**) | OS Login binds Linux identities to IAM (instant revocation); IAP tunnels SSH to private VMs with no public IP or bastion host. | [02](../02-networking-and-lb/decision-matrix.md) · [04](../04-compute-and-gke/decision-matrix.md) |
| **R5** | **Workload Identity Federation** (project-level Workload Identity Pool + GitHub OIDC provider) | Exchanges short-lived external OIDC tokens for temporary GCP credentials with zero static JSON keys. (Workforce = humans at Org level.) | [03](../03-iam-org-and-billing/decision-matrix.md) |
| **R6** | **Machine Image** | Captures an entire VM + all attached disks, labels, and metadata in one crash-consistent resource (not usable in MIG templates; Custom Image is single boot disk only). | [04](../04-compute-and-gke/decision-matrix.md) |
| **R7** | **`gcloud run services update-traffic <svc> --to-revisions=v1=100`**; explicit revision pinning stops future deployments from auto-receiving traffic until you pass `--to-latest` | Cloud Run traffic splits are sticky once pinned to named revisions. | [04](../04-compute-and-gke/decision-matrix.md) |
| **R8** | **`constraints/iam.disableServiceAccountKeyCreation`** enforced on the `Payments` folder; **`roles/orgpolicy.policyAdmin`** granted at the **Organization level** (scoped with IAM Condition + Tags) | `roles/orgpolicy.policyAdmin` cannot be granted directly on a Folder or Project. | [03](../03-iam-org-and-billing/decision-matrix.md) |
| **R9** | **`bq query --dry_run`**; billed by **bytes read (scanned)** | BigQuery on-demand charges per TiB **scanned** (`LIMIT` does not reduce bytes scanned; dry run estimates bytes read without running the query). | [01](../01-databases-and-storage/decision-matrix.md) |
| **R10** | The **GKE node's IAM service account** (used by `kubelet`), needing **`roles/artifactregistry.reader`** on the Artifact Registry repo or project | Container image pulls happen on the node before the Pod starts—granting the role to the Pod's Kubernetes ServiceAccount does not fix `ImagePullBackOff`. | [03](../03-iam-org-and-billing/decision-matrix.md) · [04](../04-compute-and-gke/decision-matrix.md) |

---

### Part 2: Interleaved MCQ Answers (Q1–Q20)

#### Q1 — **B** `[Folder 04]`
- **Deciding trigger:** `g2-standard-8` (modern accelerator series) + GPU host maintenance behavior.
- **Why B works:** Modern `A2`/`A3`/`A4`/`G2`/`G4` machine types pre-attach GPUs via `--machine-type` (passing `--accelerator` fails because it is legacy `N1`-only), and GPU VMs require `--maintenance-policy=TERMINATE`.
- **Why others fail:**
  - **A:** Fails because `--accelerator` is rejected on `G2` machine types.
  - **C:** `E2` does not support GPU attachment, and GPU VMs cannot use `MIGRATE`.
  - **D:** Cloud TPUs also require `--maintenance-policy=TERMINATE` and do not run CUDA/3D GPU rendering workloads.

#### Q2 — **B** `[Folder 02]`
- **Deciding trigger:** Private VMs reaching **third-party public internet** (`deb.debian.org`, external webhook) with no unsolicited inbound connections.
- **Why B works:** Public Cloud NAT on a regional Cloud Router provides outbound-only internet egress for private VMs without public IPs.
- **Why others fail:**
  - **A:** Private Google Access only reaches Google APIs (`*.googleapis.com`), never Debian repos or external partner webhooks.
  - **C:** `35.235.240.0/20` is IAP TCP Forwarding for *inbound* admin SSH/RDP, not outbound internet egress.
  - **D:** VPC Network Peering only connects two GCP VPC networks, not the public internet.

#### Q3 — **C** `[Folder 05]`
- **Deciding trigger:** Microservice hop latency (**Cloud Trace**) + continuous Go CPU profile (**Cloud Profiler**) + missing AlloyDB SQL index (**Query Insights & Index Advisor**).
- **Why others fail:**
  - **A:** Swaps Trace and Profiler, and Database Center is fleet health/compliance rather than SQL index recommendations.
  - **B:** VPC Flow Logs sample network packets, Ops Agent collects OS metrics/logs, and Cloud Hub is an app-ops dashboard—none profile Go code or recommend SQL indexes.
  - **D:** Error Reporting aggregates exceptions/crashes (not CPU hotspots), and Managed Service for Prometheus scrapes time-series metrics (not SQL index advice).

#### Q4 — **B** `[Folder 03]`
- **Deciding trigger:** **Human users without syncing** into Cloud Identity (**Workforce Identity Federation**, Org-level) + **non-human CI runner without static keys** (**Workload Identity Federation**, Project-level).
- **Why others fail:**
  - **A:** GCDS syncs accounts *into* Cloud Identity, and Workforce Identity is Org-level for humans (not project-level for CI runners).
  - **C:** Reverses Workforce (humans, Org-level) and Workload (non-human workloads, Project-level).
  - **D:** SCIM provisions/syncs user objects into Cloud Identity, and storing static JSON keys violates keyless security.

#### Q5 — **A** `[Folder 01]`
- **Deciding trigger:** Standard regional **NFSv3 with POSIX locking** (replacing GCS FUSE -> **Filestore**) + **SMB 3.0 with instant snapshots & cross-region replication** (**NetApp Volumes**).
- **Why others fail:**
  - **B:** Filestore is **NFS-only** and cannot serve SMB 3.0 to Windows clients.
  - **C:** Cloud Storage Archive is cold object storage (not POSIX NFS), and Managed Lustre is a parallel POSIX HPC file system (no SMB 3.0).
  - **D:** Hyperdisk Throughput is block storage (cannot be mounted read-write concurrently by a general Linux cluster without a cluster filesystem), and GCS FUSE is not SMB 3.0.

#### Q6 — **B** `[Folder 05]` *(cross-domain: Folder 03)*
- **Deciding trigger:** Rate/count threshold (**`> 25 times in 5 minutes`**) **across 18 projects** + **guest OS memory/disk metrics**.
- **Why B works:** Log-based counter metrics convert log matches into time-series counts that a metric-based alerting policy in a central Metrics Scope can aggregate across projects; Ops Agent collects guest OS memory/disk metrics (requiring `metricWriter` + `logWriter` on the VM SA).
- **Why others fail:**
  - **A:** Log-based alerting policies are single-project and fire on individual log entries (no windowed counts across projects); VPC Flow Logs capture network flows, not VM RAM.
  - **C:** `stackdriver-agent` is deprecated, and log-based alerting policies cannot compute windowed occurrence counts (`> 25 in 5 min`).
  - **D:** Archive storage + 5-minute batch jobs incurs Archive early-deletion fees and doesn't collect guest OS memory metrics.

#### Q7 — **B** `[Folder 03]`
- **Deciding trigger:** **Two-sided billing linkage** when creating a new billing account + **budgets/exports without project-linking power**.
- **Why B works:** Creating a new billing account automatically grants `roles/billing.admin` on it, so the missing side you must confirm is `roles/billing.projectManager` on `client-storefront-prod`; `roles/billing.costsManager` grants budget/export management without linking rights.
- **Why others fail:**
  - **A:** You don't hold `billing.admin` before a new billing account exists, and `roles/billing.viewer` is read-only (cannot create budgets or BigQuery exports).
  - **C:** `costsManager` cannot link projects, and `roles/billing.user` *does* allow linking projects (violating least privilege for the analyst).
  - **D:** Org-level `roles/owner` grossly violates least privilege.

#### Q8 — **B** `[Folder 02]` *(cross-domain: Folder 03)*
- **Deciding trigger:** **Centralized network/firewall/VPN ownership** + **separate team projects** + **single shared HA VPN to on-premises**.
- **Why B works:** Shared VPC lets one host project centrally own VPCs, subnets, Cloud NGFW policies, and HA VPN while service projects deploy workloads on delegated subnets via `roles/compute.networkUser`.
- **Why others fail:**
  - **A:** VPC Network Peering is **non-transitive**, so peered spoke VPCs cannot transit a hub VPC's HA VPN to on-premises.
  - **C:** One monolithic project breaks cost separation and IAM isolation, and auto-mode VPCs are discouraged for production hybrid networks.
  - **D:** Private Google Access only reaches `*.googleapis.com` and does not route traffic across isolated VPCs or HA VPNs.

#### Q9 — **A** `[Folder 01]`
- **Deciding trigger:** Unexpected bills on deleted staging files (**Soft Delete** 7-day default) + **Autoclass** rejecting `SetStorageClass` Lifecycle rule.
- **Why A works:** Soft Delete retains deleted objects for 7 days by default at active storage rates (`--clear-soft-delete` disables it); Autoclass blocks `SetStorageClass`/`matchesStorageClass` lifecycle rules and permits `Delete` rules only.
- **Why others fail:**
  - **B:** Object Versioning is *off* by default, and Autoclass *does* allow `Delete` lifecycle rules.
  - **C:** Bucket Lock is opt-in and prevents deletion rather than billing deleted staging files; UBLA does not enable `SetStorageClass` under Autoclass.
  - **D:** Standard storage has *no* minimum storage duration or early-deletion fee, and Autoclass transitions classes automatically (30d/90d/365d).

#### Q10 — **A** `[Folder 04]`
- **Deciding trigger:** HPA added Pods that stay `Pending` (`Insufficient cpu` -> need **Cluster Autoscaler**) + local `kubectl` auth plugin failure (**`gke-gcloud-auth-plugin`**).
- **Why others fail:**
  - **B:** VPA adjusts Pod CPU/RAM requests rather than adding nodes, and `docker login` is for container registries—not GKE `kubectl` auth.
  - **C:** GKE Standard cannot be converted in place to Autopilot, and `roles/owner` does not fix a missing local `gke-gcloud-auth-plugin` binary.
  - **D:** HPA has no 8-Pod limit, and `--internal-ip` does not supply the missing auth plugin.

#### Q11 — **B** `[Folder 02]`
- **Deciding trigger:** Private service exposure across **30 external Organizations** with **overlapping `10.10.0.0/16` CIDRs** and **unidirectional consumer-to-producer** connectivity (**Private Service Connect**).
- **Why B works:** PSC uses NAT at the Service Attachment boundary so overlapping RFC 1918 CIDRs work seamlessly across Organizations, keeps traffic off the public internet, scales cleanly without peering limits, and only allows consumer-initiated connections.
- **Why others fail:**
  - **A:** VPC Network Peering fails immediately on overlapping CIDR ranges (`10.10.0.0/16`), hits peering group limits, and creates bidirectional routing.
  - **C:** Shared VPC only works within a **single** Google Cloud Organization—not across 30 external customer Organizations.
  - **D:** Private Google Access only reaches Google-managed APIs (`*.googleapis.com`), not a third-party SaaS vendor's private VPC service.

#### Q12 — **B** `[Folder 02]` *(cross-domain: Folder 03)*
- **Deciding trigger:** **IAM-governed firewall targets** (preventing developer self-tagging) + **folder-level evaluation falling through to VPC rules**.
- **Why B works:** Cloud NGFW Hierarchical Firewall Policies apply at the Org/Folder level, target **IAM-governed Secure Tags** (`roles/resourcemanager.tagUser`) or **Service Accounts**, and use `goto_next` to delegate unmatched traffic to VPC firewall rules.
- **Why others fail:**
  - **A:** Legacy network tags remain modifiable by anyone with Compute Instance Admin, and `65535` is reserved for implied rules.
  - **C:** Ephemeral internal IPs are not stable identities, and `vmExternalIpAccess` only blocks external IPs.
  - **D:** VPC Flow Logs are passive packet-sampling telemetry and never block traffic or tag edits.

#### Q13 — **B** `[Folder 01]`
- **Deciding trigger:** Global **ANSI SQL + ACID + strong external consistency + 40 TB horizontal scale** (**Cloud Spanner**) + mobile **NoSQL document store with offline sync & real-time listeners** (**Firestore Native mode**).
- **Why others fail:**
  - **A:** Cloud SQL is regional/vertical-scaling (not global active-active horizontal SQL), and Bigtable has no mobile offline-sync SDK.
  - **C:** BigQuery is an analytical warehouse (OLAP), and Memorystore for Valkey is an in-memory cache (not an offline-sync mobile document DB).
  - **D:** AlloyDB is regional PostgreSQL (not global multi-region active-active), and Cloud Storage is object storage (not a document DB with real-time listeners).

#### Q14 — **B** `[Folder 03]`
- **Deciding trigger:** Domain-backed Org bootstrap defaults (**`projectCreator`** + **`billing.creator`**) and **`set-iam-policy`** full-overwrite hazard.
- **Why others fail:**
  - **A:** Domain users never receive `organizationAdmin` by default (only Super Admin can delegate it), and `set-iam-policy` replaces the Allow policy rather than creating a Deny policy.
  - **C:** Standalone Orgs do not grant `roles/owner` to all domain users, and `set-iam-policy` overwrites identically in JSON or YAML.
  - **D:** GCDS does not auto-create GCP projects, and `roles/logging.viewer` is additive and never removes `roles/editor`.

#### Q15 — **B** `[Folder 05]`
- **Deciding trigger:** Multi-engine DB fleet + **NIST 800-53** (**Database Center**) + App Hub app-centric ops (**Cloud Hub**) + project-scoped GCP outages (**Personalized Service Health**).
- **Why others fail:**
  - **A:** Swaps Database Center and Cloud Hub, and VPC Flow Logs show packet flows, not Google Cloud platform incidents.
  - **C:** Active Assist is optimization recommendations, Cloud Profiler is CPU/heap profiling, and Cloud Asset Inventory is resource/IAM metadata.
  - **D:** Query Insights is per-DB slow SQL diagnostics (not multi-engine NIST compliance), and Managed Service for Prometheus is time-series metric collection.

#### Q16 — **B** `[Folder 04]`
- **Deciding trigger:** Premature MIG autohealing during 4-minute warmup (**`--initial-delay` > 240s**) + **immutable Instance Templates** + zero-downtime **rolling update**.
- **Why others fail:**
  - **A:** Disabling autohealing removes self-recovery, and Instance Templates are **immutable** (cannot be edited in place).
  - **C:** Unmanaged Instance Groups do not auto-scale or do rolling updates, and **Machine Images cannot be used in MIG templates**.
  - **D:** Lowering CPU autoscaling targets and Instant Snapshots do not prevent autohealing from killing slow-starting VMs.

#### Q17 — **B** `[Folder 03]`
- **Deciding trigger:** Custom IAM role shared across projects in a folder (**Organization level only — never Folder**) + suspend active bindings without deleting (**`--stage=DISABLED`**).
- **Why others fail:**
  - **A:** Custom IAM roles cannot be created at the Folder level, and `--stage=DEPRECATED` is informational only (does not suspend permissions).
  - **C:** Project-level custom roles cannot be shared across other projects, and deleted custom roles only have a **7-day** undelete window (not 30 days).
  - **D:** Folder-level custom roles do not exist, and denying `roles/viewer` does not suspend a custom role.

#### Q18 — **A and C** `[Folder 01]`
- **Deciding trigger:** 15-min RPO pinned to 2 specific regions (**Configurable Dual-region + `--rpo=ASYNC_TURBO`**) + 7-year immutable WORM (**Retention Policy + Bucket Lock**).
- **Why others fail:**
  - **B:** `--rpo=ASYNC_TURBO` is supported **only on Dual-region buckets**, never Multi-region, and Multi-region `US` does not pin data strictly to `us-central1` and `us-east1`.
  - **D:** Soft Delete is short-term accidental-delete recovery (not 7-year WORM), and Project Owners can still delete object versions without a locked retention policy.
  - **E:** Autoclass automates storage-class tiering, not immutable WORM compliance locks.

#### Q19 — **A and B** `[Folder 03]`
- **Deciding trigger:** Keyless **short-lived service account impersonation** via `gcloud` (**`roles/iam.serviceAccountTokenCreator`** on the target SA + **`--impersonate-service-account`**).
- **Why others fail:**
  - **C:** `serviceAccountKeyAdmin` manages static JSON keys, which are blocked by `constraints/iam.disableServiceAccountKeyCreation`.
  - **D:** `serviceAccountUser` (`actAs`) is for attaching an SA to a GCP resource (like a VM), not minting local short-lived impersonation tokens; `--scopes` is a VM-creation flag.
  - **E:** `roles/owner` violates least privilege and does not automatically impersonate a service account in `gcloud`.

#### Q20 — **A and B** `[Folder 05]` *(cross-domain: Folder 01 & Folder 03)*
- **Deciding trigger:** SQL joins between `_Default` logs and BigQuery (**Log Analytics `--enable-analytics` + linked BigQuery dataset**) + Folder-level sink delivery (**sink `writerIdentity` needs `roles/pubsub.publisher`**).
- **Why others fail:**
  - **C:** Log Router sinks always write using their auto-generated **`writerIdentity`** service account, never the human creator's identity.
  - **D:** Cloud Trace inspects distributed request latency (not SQL log joins), and Log Analytics linked datasets *specifically* enable SQL joins with BigQuery tables.
  - **E:** Cloud Billing exports contain cost line items, not Folder-level audit logs.

---

## 5-Matrix Diagnostic Scorecard

Tally every miss below and go straight back to that folder's `decision-matrix.md` and `drill.md`.

| Decision Matrix | Items in This Drill | Your Score | Re-Drill Link |
| :--- | :--- | :---: | :--- |
| **01 — Databases & Storage** | `R3`, `R9`, `Q5`, `Q9`, `Q13`, `Q18` | `___ / 6` | [01 Matrix](../01-databases-and-storage/decision-matrix.md) · [01 Drill](../01-databases-and-storage/drill.md) |
| **02 — Networking & Load Balancing** | `R1`, `R4`, `Q2`, `Q8`, `Q11`, `Q12` | `___ / 6` | [02 Matrix](../02-networking-and-lb/decision-matrix.md) · [02 Drill](../02-networking-and-lb/drill.md) |
| **03 — IAM, Org & Billing** | `R5`, `R8`, `Q4`, `Q7`, `Q14`, `Q17`, `Q19` | `___ / 7` | [03 Matrix](../03-iam-org-and-billing/decision-matrix.md) · [03 Drill](../03-iam-org-and-billing/drill.md) |
| **04 — Compute, GKE & IaC** | `R6`, `R7`, `R10`, `Q1`, `Q10`, `Q16` | `___ / 6` | [04 Matrix](../04-compute-and-gke/decision-matrix.md) · [04 Drill](../04-compute-and-gke/drill.md) |
| **05 — Observability & Diagnostics** | `R2`, `Q3`, `Q6`, `Q15`, `Q20` | `___ / 5` | [05 Matrix](../05-observability-and-diagnostics/decision-matrix.md) · [05 Drill](../05-observability-and-diagnostics/drill.md) |
| **Total Interleaved Score** | **30 items** | **`___ / 30`** | **Exam-ready target: `>= 26 / 30` (87%+) cold** |
