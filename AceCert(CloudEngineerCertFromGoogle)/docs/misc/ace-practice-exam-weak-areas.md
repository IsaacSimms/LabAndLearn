# Google Cloud Associate Cloud Engineer (ACE) — Targeted Practice Exam: Weak & Hazy Areas

## Exam Simulation Guide

- **Format:** 50 brand-new ACE-style questions (44 single-select, 6 multi-select *"Choose two"*), shuffled across your highest-yield gap areas with zero scenario overlap against [ace-practice-exam.md](./ace-practice-exam.md) or [ace-practice-exam-2.md](./ace-practice-exam-2.md).
- **Recommended Timer:** **120 minutes (2 hours)** — ~2.4 minutes per question. Closed-book, no hints or definitions mid-exam.
- **Targeted Focus Distribution (Derived from Exam #1 & [WrongAnswerLog.md](../artifacts/WrongAnswerLog.md)):**
  - **Cluster A — Compute Engine Storage, Accelerators, Spot/MIGs, Backups & SSH (12 questions):** Hyperdisk vs. Persistent Disk, GPU/TPU/Spot launch flags, Custom Machine Types, Stateless vs. Stateful MIGs, Snapshots vs. Images, OS Login + IAP.
  - **Cluster B — VPC Networking, CIDR, Routing, Hybrid, Load Balancing & Cloud NGFW (14 questions):** Subnet expansion & Master Authorized Networks, Auto vs. Custom VPCs, LPM vs. Priority, Cloud NAT vs. Private Google Access, Interconnect encryption, Load Balancer matrix & Network Service Tiers, Cloud NGFW & Secure Tags.
  - **Cluster C — Cloud Storage, File/HPC Storage & BigQuery Cost/Transfer (7 questions):** Autoclass & Soft Delete, Dual-region Turbo Replication (`--rpo=ASYNC_TURBO`), Filestore vs. NetApp Volumes vs. Managed Lustre vs. GCS FUSE, BigQuery bytes-read billing & dry runs, Transfer Appliance vs. Storage Transfer Service.
  - **Cluster D — IAM Edge Cases, Federation, Org Policies & Cross-Org Billing (10 questions):** `orgpolicy.policyAdmin` org-only rule & hierarchy evaluation, Custom IAM Roles scope, stages & quotas, Workforce vs. GCDS vs. Workload Identity, GKE Workload Identity two-way handshake, cross-org Billing Accounts, two-sided linking roles & `costsManager`.
  - **Cluster E — GKE Node Ops, IaC Tools & Observability/Diagnostics (7 questions):** GKE node SA Artifact Registry pulls & `gke-gcloud-auth-plugin`, Config Connector vs. Helm vs. Fabric FAST vs. Terraform/Infrastructure Manager, Ops Agent + log-based metrics + Metrics Scope, Database Center / Cloud Trace / Cloud Profiler / Query Insights & Index Advisor.
- **Accuracy & Sourcing:** Every command flag, IAM role, CIDR, limit, and distractor is grounded in the primary-source study docs in [`docs/research/`](../research/) and [ACE-Exam-Guide.md](../../ACE-Exam-Guide.md).
- **How to use:** Record all 50 answers on scratch paper before scrolling down to **Part 2: Answer Key & Explanations**, then tally your cluster scores in **Part 3: Targeted Readiness Worksheet**. Target **≥ 40 / 50 (80%+)** cold before test day.

---

## Part 1: Practice Exam Questions (Q1–Q50)

### Question 1
You are provisioning a mission-critical SAP ERP database on Compute Engine using the `c4-standard-32` machine type in `us-east1`. The database requires synchronous replication across `us-east1-b` and `us-east1-c` with zero data loss (`RPO = 0`) if a zone fails, plus the ability to raise provisioned IOPS from 25,000 to 60,000 live without increasing disk capacity. Which block storage configuration should you choose?

- **A.** Regional Persistent Disk (`pd-balanced`) replicated across `us-east1-b` and `us-east1-c`
- **B.** Google Cloud Hyperdisk Balanced High Availability (`hyperdisk-balanced-high-availability`) replicated across `us-east1-b` and `us-east1-c`
- **C.** Google Cloud Hyperdisk Extreme (`hyperdisk-extreme`) with Cross-Region Asynchronous Replication
- **D.** Two zonal Local SSDs attached in software RAID-1 across `us-east1-b` and `us-east1-c`

### Question 2
A subnet `payments-subnet` (`10.40.16.0/23`) in a custom-mode VPC is approaching IPv4 exhaustion. It hosts Compute Engine VMs and a GKE Standard cluster with Master Authorized Networks enabled (currently allowing `10.40.16.0/23`). You need to **double** the subnet's IPv4 address space with zero downtime and ensure newly provisioned nodes in the expanded range can register with the GKE control plane. What should you do?

- **A.** Run `gcloud compute networks subnets expand-ip-range payments-subnet --region=us-central1 --prefix-length=24` and restart the GKE control plane.
- **B.** Delete and recreate `payments-subnet` as a `/22` subnet during a maintenance window because in-place expansion is blocked when GKE nodes exist.
- **C.** Run `gcloud compute networks subnets expand-ip-range payments-subnet --region=us-central1 --prefix-length=22` and update the GKE cluster's Master Authorized Networks to include `10.40.16.0/22`.
- **D.** Convert the custom-mode VPC to auto mode so GCP automatically assigns a `/20` subnet in `us-central1`.

### Question 3
A team is building a Windows-based broadcast editing farm and an AI model training cluster on Google Cloud:
1. Windows render nodes need a shared **SMB 3.0** volume supporting instant space-efficient snapshots and cross-region replication for DR.
2. A 512-GPU training job needs a managed **POSIX-compliant parallel file system** capable of multi-TB/s sustained throughput to feed training checkpoints without GPU stalls.

Which pair of storage services should you deploy?

- **A.** Google Cloud NetApp Volumes for #1; Google Cloud Managed Lustre for #2
- **B.** Filestore Zonal for #1; Google Cloud NetApp Volumes for #2
- **C.** Filestore Enterprise for #1; Cloud Storage FUSE for #2
- **D.** Cloud Storage FUSE for #1; Filestore High Scale for #2

### Question 4
Your central security team wants to delegate Organization Policy administration for a new `Retail` folder to a regional security lead. They also want to create a custom IAM role that grants `compute.instances.start` and `compute.instances.stop` across all 12 projects inside the `Retail` folder. Which approach complies with Google Cloud IAM and Organization Policy rules?

- **A.** Grant `roles/orgpolicy.policyAdmin` directly on the `Retail` folder, and create the custom IAM role at the `Retail` folder level.
- **B.** Grant `roles/orgpolicy.policyAdmin` at the Organization level (scoped to the `Retail` folder using an IAM Condition with Tags), and define the custom IAM role at the Organization level (since custom roles cannot be created at the Folder level).
- **C.** Grant `roles/orgpolicy.policyAdmin` on each project inside `Retail`, and create the custom role in one project and share it via an Organization Policy.
- **D.** Grant `roles/resourcemanager.folderAdmin` on the `Retail` folder, which includes full Organization Policy editing and folder-level custom role creation.

### Question 5
A VPC network `core-vpc` has three custom static routes for traffic heading toward an on-premises network:
- Route A: `172.16.0.0/16`, priority `50`, next hop `vpn-gw-1`
- Route B: `172.16.8.0/22`, priority `500`, next hop `vpn-gw-2`
- Route C: `172.16.8.0/24`, priority `1000`, next hop `vpn-gw-3`

Where will packets destined for `172.16.8.42` be routed?

- **A.** `vpn-gw-1`, because priority `50` is the lowest integer and is evaluated before destination prefix length.
- **B.** Equal-Cost Multi-Path (ECMP) balanced across `vpn-gw-1`, `vpn-gw-2`, and `vpn-gw-3`.
- **C.** `vpn-gw-2`, because `/22` is the median prefix length matching the `172.16.8.0` block.
- **D.** `vpn-gw-3`, because Google Cloud evaluates Longest Prefix Match (LPM) (`/24` beats `/22` and `/16`) before comparing route priorities.

### Question 6 *(Choose two)*
You are launching a fleet of stateless image-processing workers in `europe-west1` that can cleanly checkpoint and resume work in Cloud Storage if interrupted. Each worker specifically requires **6 vCPUs and 18 GiB RAM** so you do not overpay for predefined memory ratios, and leadership wants the deepest possible compute discount with automated multi-zone scaling. Which two configurations should you specify in your Regional Instance Template and Regional MIG?

- **A.** Configure Spot VMs (`--provisioning-model=SPOT`) for up to ~91% cost savings with no 24-hour maximum runtime cap.
- **B.** Set `--maintenance-policy=MIGRATE` so Spot VMs live-migrate instead of preempting during host events.
- **C.** Use a Custom Machine Type on an `N2` or `E2` series (e.g., `e2-custom-6-18432`) inside a Stateless Regional MIG.
- **D.** Use a Stateful Regional MIG so horizontal autoscaling preserves worker RAM when instances are preempted.
- **E.** Place the Spot VMs in an Unmanaged Instance Group so Google Cloud automatically scales capacity across zones.

### Question 7
Your finance department enables a daily ETL pipeline in Cloud Storage using a newly created high-churn staging bucket `gs://etl-tmp-9812`. Every night, scripts upload 10 TB of temporary Parquet files, load them into BigQuery, and immediately delete every object from `gs://etl-tmp-9812`. At the end of the month, Finance sees unexpected multi-terabyte storage charges on the empty staging bucket. Meanwhile, on a separate **Autoclass** bucket (terminal class `ARCHIVE`), an engineer tries to add a Lifecycle rule transitioning objects older than 14 days to `COLDLINE`, and the API rejects it. What explains both issues?

- **A.** Object Versioning is enabled by default on all new buckets and retains deleted versions for 30 days; Autoclass rejects all Lifecycle rules including `Delete`.
- **B.** Soft Delete is enabled by default (7-day retention) on new buckets and bills standard storage rates for deleted objects until disabled (`--clear-soft-delete`); Autoclass blocks Lifecycle rules using `SetStorageClass` or `matchesStorageClass` (only `Delete` rules are allowed).
- **C.** Early deletion fees apply to Standard storage objects deleted within 7 days; Autoclass only allows `SetStorageClass` rules targeting `ARCHIVE`.
- **D.** Bucket Lock is enabled by default for 7 days on new buckets; Autoclass requires Uniform Bucket-Level Access to be disabled before adding Lifecycle rules.

### Question 8
A healthcare company has 6,000 clinicians and staff managed in Okta. Leadership wants those human users to authenticate directly to the Google Cloud Console and `gcloud` using Okta SAML 2.0 credentials **without syncing or creating Google user accounts in Cloud Identity**. Which identity mechanism should you configure?

- **A.** Google Cloud Directory Sync (GCDS) installed on an on-premises Windows server
- **B.** Project-level Workload Identity Federation with an OIDC provider for Okta
- **C.** Workforce Identity Federation using an Organization-level workforce pool with a SAML 2.0 provider for Okta
- **D.** Cloud Identity Free Edition with automated SCIM provisioning from Okta

### Question 9
Your company acquires a startup that operates its own separate Google Cloud Organization (`startup-org`) with 80 production projects. The CFO requires a **single consolidated monthly invoice** covering both your parent company's Organization and `startup-org` starting immediately, without risking downtime from migrating 80 projects overnight. What should you do?

- **A.** Attach your parent company's Cloud Billing account directly to the projects in `startup-org` (holding `roles/billing.projectManager` on those projects and `roles/billing.user` on your billing account), because Cloud Billing accounts are independent of Organizations.
- **B.** Export both Organizations' billing data into the same BigQuery dataset so Google Cloud merges them into one monthly invoice.
- **C.** Open a Google Cloud Support ticket to merge the two Organizations into a single parent Organization before billing can be combined.
- **D.** Grant `roles/billing.costsManager` to Finance on both billing accounts so Google generates a unified PDF invoice.

### Question 10
A GKE Standard cluster (`prod-gke`, project `retail-prod`) runs in a Google Cloud Organization created in 2025 with a custom least-privilege node service account (`gke-nodes@retail-prod.iam.gserviceaccount.com`). When a Deployment tries to pull a private container image from `us-central1-docker.pkg.dev/shared-artifacts/services/cart:2.4`, Pods stick in `ImagePullBackOff` with `403 Forbidden`. On the same day, a new SRE installs `kubectl` locally, runs `gcloud container clusters get-credentials`, and gets an error stating the GKE authentication plugin is missing. How do you fix both issues?

- **A.** Grant `roles/artifactregistry.reader` to the Pod's Kubernetes ServiceAccount (`default`), and run `docker login us-central1-docker.pkg.dev` on the SRE's laptop.
- **B.** Grant `roles/artifactregistry.reader` to `gke-nodes@retail-prod.iam.gserviceaccount.com` on the `shared-artifacts` repository (or project), and have the SRE install `gke-gcloud-auth-plugin` (`gcloud components install gke-gcloud-auth-plugin`).
- **C.** Enable Workload Identity Federation on the cluster so the node kubelet uses the Pod's KSA for image pulls, and add `--scopes=cloud-platform` to the existing node pool via `gcloud container node-pools update`.
- **D.** Make the `shared-artifacts` Artifact Registry repository public (`allUsers`), and grant the SRE `roles/container.admin`.

### Question 11
Your security team is replacing legacy VPC firewall rules because developers holding Compute Instance Admin (`compute.instances.setTags`) can edit VM network tags and unintentionally expose ports. You need firewall targeting that is strictly IAM-governed (`Tag Admin` / `Tag User`), applies uniformly across all regions of a VPC, and can attach different firewall controls to `nic0` and `nic1` on multi-NIC security-appliance VMs. Which architecture should you deploy?

- **A.** Classic VPC firewall rules using `--target-secure-tags` and `--src-secure-tags`.
- **B.** Classic VPC firewall rules using `--target-service-accounts` with 15 service accounts per rule and per-vNIC binding.
- **C.** A Cloud NGFW Global Network Firewall Policy associated with the VPC, using IAM-governed secure Tags (`--target-secure-tags`, `--src-secure-tags`).
- **D.** A Cloud NGFW Global Network Firewall Policy using legacy `--target-tags` (network tags) locked with an Organization Policy.

### Question 12
Your SRE team monitors 60 Compute Engine VMs across four projects and reports two operational problems:
1. Built-in Cloud Monitoring dashboards show VM CPU utilization and network bytes, but **guest OS memory utilization and free disk space** are completely blank.
2. They need an alert whenever `"PaymentGatewayTimeout"` appears in application logs **more than 20 times within 5 minutes** summed across all four projects.

What should you configure?

- **A.** Install the Ops Agent on all 60 VMs (ensuring the VM SA has `roles/monitoring.metricWriter` and `roles/logging.logWriter`); create a log-based counter metric and a metric-based alerting policy in a central Metrics Scope containing all four projects.
- **B.** Install `stackdriver-agent` and `google-fluentd` on all VMs; create a single log-based alerting policy on the central Metrics Scope with a threshold of `> 20` per 5 minutes.
- **C.** Enable VPC Flow Logs on all VM subnets for memory/disk telemetry; create an Organization-level Log Router sink to Cloud Storage and alert via Cloud Scheduler.
- **D.** Enable Cloud Profiler on all VMs for memory/disk telemetry; configure a log-based alerting policy in one project because log-based alerts automatically aggregate across a Metrics Scope.

### Question 13
You are setting up a Compute Engine VM running an AI inference service on an `a3-highgpu-2g` machine type (NVIDIA H100 GPUs), alongside a separate multi-week LLM pre-training job dominated by huge dense matrix multiplications on XLA with no custom CUDA kernels. Which accelerator choice and Compute Engine launch flags are correct?

- **A.** Use GPUs for inference (`--machine-type=a3-highgpu-2g --accelerator=type=nvidia-h100-80gb,count=2 --maintenance-policy=MIGRATE`) and GPUs for training (`--maintenance-policy=MIGRATE`).
- **B.** Use GPUs for inference (`--machine-type=a3-highgpu-2g` with `--maintenance-policy=TERMINATE`, and omit `--accelerator` because GPUs are pre-attached on A3); use Cloud TPUs for the massive XLA matrix-heavy training job (also with `--maintenance-policy=TERMINATE`).
- **C.** Use Cloud TPUs for custom CUDA inference (compiling CUDA directly to MXUs) and `n1-standard-16` GPUs with `--maintenance-policy=MIGRATE` for XLA pre-training.
- **D.** Use `a3-highgpu-2g` with `--maintenance-policy=MIGRATE` for inference and Spot VMs with `--maintenance-policy=MIGRATE` for training.

### Question 14
Your European compliance officer mandates a Cloud Storage bucket that stores customer contracts strictly inside `europe-west1` and `europe-west4`—nowhere else—and backs newly uploaded objects with a Google-guaranteed **15-minute Recovery Point Objective (RPO) SLA** between the two regions. Which command creates the compliant bucket?

- **A.** `gcloud storage buckets create gs://eu-contracts-prod --location=eu --rpo=ASYNC_TURBO`
- **B.** `gcloud storage buckets create gs://eu-contracts-prod --location=europe-west1 --rpo=ASYNC_TURBO`
- **C.** `gcloud storage buckets create gs://eu-contracts-prod --location=eu --placement=europe-west1,europe-west4 --rpo=ASYNC_TURBO`
- **D.** `gcloud storage buckets create gs://eu-contracts-prod --location=eu --placement=europe-west1,europe-west4 --rpo=DEFAULT`

### Question 15 *(Choose two)*
An organization enforces `constraints/compute.vmExternalIpAccess` so production Linux VMs have no external IP addresses. Platform engineers must SSH into those private VMs without deploying a bastion host, and SSH access must be tied directly to Google IAM so removing a departing engineer's IAM bindings immediately revokes Linux login access. Which two configurations should you implement?

- **A.** Configure Private Google Access on the subnet and add an ingress firewall rule allowing TCP `22` from `199.36.153.8/30`.
- **B.** Enable OS Login (`enable-oslogin=TRUE`) and grant engineers `roles/compute.osLogin` or `roles/compute.osAdminLogin` (plus `roles/iam.serviceAccountUser` if the VM has an attached service account).
- **C.** Upload each engineer's SSH public key to project metadata and route inbound SSH through Cloud NAT.
- **D.** Create a firewall ingress rule allowing TCP port `22` from `35.235.240.0/20` and grant engineers `roles/iap.tunnelResourceAccessor`.
- **E.** Enable `serial-port-enable=TRUE` on all VMs and use `gcloud compute connect-to-serial-port` as the standard SSH channel.

### Question 16
You operate a regional internal microservice on Compute Engine VMs with **no external IP addresses**. Those VMs must download security updates from `security.debian.org` and call a third-party Stripe billing webhook on the public internet, while blocking all unsolicited inbound connections from the internet. Separately, a second subnet of private VMs only needs to read from Cloud Storage and write to BigQuery (`*.googleapis.com`) without ever touching the public internet. Which pair of networking features fits each subnet?

- **A.** Private Google Access for the Debian/Stripe subnet; Public Cloud NAT for the Cloud Storage/BigQuery subnet.
- **B.** External ephemeral IPs with an implied deny ingress firewall rule for both subnets.
- **C.** Private Google Access for both subnets, because `private.googleapis.com` proxies third-party HTTPS domains.
- **D.** Public Cloud NAT (attached to a regional Cloud Router) for the Debian/Stripe subnet; Private Google Access (enabled on the subnet) for the Cloud Storage/BigQuery subnet.

### Question 17
Your company is establishing a 10 Gbps **Dedicated Interconnect** circuit between its Chicago data center and Google Cloud. Your Chief Security Officer points out that regulatory standards require all packets crossing the physical interconnect fiber to be **cryptographically encrypted in transit**. How should you respond and configure the link?

- **A.** Explain that Dedicated Interconnect traffic is encrypted with AES-256 IPsec by default, so no additional configuration is needed.
- **B.** Enable Private Google Access and Cloud Armor on the VPC to encrypt Interconnect packets automatically.
- **C.** Explain that Cloud Interconnect is private but unencrypted by default, and configure HA VPN over Cloud Interconnect (Layer 3 IPsec) or MACsec (Layer 2 encryption on supported Dedicated Interconnect links).
- **D.** Switch from Dedicated Interconnect to VPC Network Peering between the Chicago router and the GCP VPC.

### Question 18
You are troubleshooting three distinct performance and fleet-governance requirements across your production environment:
1. Leadership wants one AI-assisted dashboard across 20 projects showing health, backup/PITR gaps, and **NIST 800-53** compliance for Cloud SQL, AlloyDB, Spanner, and Firestore instances.
2. Customers report intermittent 1.2-second spikes on the `/checkout` API; you need to pinpoint **which downstream microservice or database RPC hop** is causing the latency.
3. A specific Cloud SQL PostgreSQL table is causing high CPU due to sequential scans; you want automated `CREATE INDEX` recommendations based on live query workload.

Which trio of Google Cloud tools should you use?

- **A.** #1 Cloud Hub; #2 VPC Flow Logs; #3 Managed Service for Prometheus
- **B.** #1 Database Center; #2 Cloud Trace; #3 Query Insights & Index Advisor
- **C.** #1 Cloud Asset Inventory; #2 Cloud Profiler; #3 Active Assist Idle VM Recommender
- **D.** #1 Personalized Service Health; #2 Cloud Profiler; #3 BigQuery Studio

### Question 19
A developer accidentally deleted a custom IAM role `customStorageAuditor` at the project level 4 days ago, and now wants to recover it before re-assigning it. Separately, security wants to temporarily **inactivate all existing bindings** of an org-level custom role `customNetworkOps` during an incident investigation without deleting the role or losing its bindings. Which statements are true?

- **A.** `customStorageAuditor` can be recovered with `gcloud iam roles undelete` within its 7-day undelete window; update `customNetworkOps` with `--stage=DISABLED` to actively inactivate all bindings without deleting the role.
- **B.** `customStorageAuditor` can be undeleted for up to 30 days; update `customNetworkOps` with `--stage=DEPRECATED` to immediately block all bindings.
- **C.** Deleted custom roles cannot be undeleted, though the Role ID can be immediately reused; move `customNetworkOps` to the Folder level to pause its bindings.
- **D.** `customStorageAuditor` can be undeleted within 7 days, and setting `--stage=DEPRECATED` actively suspends bindings while `--stage=DISABLED` is informational only.

### Question 20
Your Kubernetes platform team manages all production apps with Argo CD and Config Sync on GKE. They want developers to define both Kubernetes Deployments and backing GCP infrastructure (Cloud SQL databases, GCS buckets, Pub/Sub topics, IAM policy bindings) inside the same Git repositories as **Kubernetes YAML manifests**, with an in-cluster controller continuously reconciling any manual drift in GCP. Which Google Cloud tool should they adopt?

- **A.** Helm charts pushed to Artifact Registry
- **B.** Cloud Foundation Fabric FAST
- **C.** Config Connector (or Config Controller, bundling Config Connector + Config Sync + Policy Controller)
- **D.** Cloud Deployment Manager with `--preview`

### Question 21
An operations team needs three Compute Engine backup/recovery capabilities:
1. Daily automated single-disk DR backups kept for 30 days in a multi-region location that survive if someone deletes the source disk.
2. A sub-minute, in-place rollback checkpoint taken immediately before applying an OS kernel upgrade to a disk (accepting that it disappears if the source disk is deleted).
3. A single crash-consistent clone of a legacy ERP VM capturing its boot disk, two attached data disks, labels, and instance metadata together.

Which trio satisfies #1, #2, and #3?

- **A.** #1 Archive Snapshot + Snapshot Schedule; #2 Machine Image; #3 Custom Image
- **B.** #1 Instant Snapshot + Snapshot Schedule; #2 Standard Snapshot; #3 Regional Persistent Disk
- **C.** #1 Standard Snapshot + Snapshot Schedule (`--max-retention-days=30`); #2 Instant Snapshot; #3 Machine Image
- **D.** #1 Custom Image + Snapshot Schedule; #2 Instant Snapshot; #3 Instance Template

### Question 22
You are designing external load balancing for two customer-facing applications:
1. A single-region real-time VoIP/SIP media relay in `us-west1` using **UDP**, where backend Compute Engine VMs must inspect the exact original client IP address without proxy termination.
2. A global public **HTTPS** SaaS portal serving North America, Europe, and APAC behind a single anycast IP address with Cloud CDN caching and Cloud Armor WAF protection.

Which Load Balancers and Network Service Tiers should you choose?

- **A.** #1 Global External Proxy Network Load Balancer (Standard Tier); #2 Global External Application Load Balancer (Standard Tier).
- **B.** #1 Regional External Passthrough Network Load Balancer (Standard or Premium Tier); #2 Global External Application Load Balancer (Premium Tier required).
- **C.** #1 Regional External Application Load Balancer (Premium Tier); #2 Global External Passthrough Network Load Balancer (Premium Tier).
- **D.** #1 Internal Passthrough Network Load Balancer with Global Access; #2 Regional External Application Load Balancer (Standard Tier).

### Question 23 *(Choose two)*
An application running in a GKE Standard cluster (`orders-cluster`, project `acme-prod`) needs to publish messages to a Pub/Sub topic using an existing Google Cloud service account (`pub-gsa@acme-prod.iam.gserviceaccount.com`) with zero static JSON keys. You already enabled `--workload-pool=acme-prod.svc.id.goog` on the cluster and `--workload-metadata=GKE_METADATA` on its node pool, and granted `pub-gsa` `roles/pubsub.publisher` on the topic. Which two remaining steps complete the binding between Kubernetes ServiceAccount `pub-ksa` in namespace `checkout` and `pub-gsa`?

- **A.** Grant `roles/iam.serviceAccountKeyAdmin` on `pub-gsa` to the GKE node service account.
- **B.** Add `--scopes=pubsub` to the existing GKE node pool using `gcloud container node-pools update`.
- **C.** Grant `roles/iam.workloadIdentityUser` on `pub-gsa@acme-prod.iam.gserviceaccount.com` to `serviceAccount:acme-prod.svc.id.goog[checkout/pub-ksa]`.
- **D.** Store `pub-gsa`'s email in a Kubernetes `Secret` mounted at `/etc/gcp/sa.json`.
- **E.** Annotate Kubernetes ServiceAccount `pub-ksa` in namespace `checkout` with `iam.gke.io/gcp-service-account=pub-gsa@acme-prod.iam.gserviceaccount.com`.

### Question 24
An analyst is about to run a complex SQL query against a 20 TB BigQuery table under **on-demand pricing** and wants to know the exact cost **before** running it. She proposes adding `LIMIT 10` to the query, or running `SELECT COUNT(*)` first, or checking how many bytes the query will *return*. Which statement accurately explains BigQuery on-demand pricing and the right way to estimate cost for \$0?

- **A.** On-demand pricing bills by bytes returned; use `LIMIT 10` to cut the cost proportionally.
- **B.** Switch the project temporarily to Capacity (Editions) pricing for one query, then switch back to on-demand immediately afterward.
- **C.** `SELECT COUNT(*)` scans all columns equally, so run it first and multiply the row count by average row size.
- **D.** On-demand pricing bills by bytes read (scanned)—not bytes returned, and `LIMIT` does not reduce bytes scanned; run `bq query --dry_run` to estimate bytes read at \$0 without executing the query, then price that estimate in the Pricing Calculator.

### Question 25
A startup created two separate projects, each with an **Auto-mode VPC** (`vpc-a` and `vpc-b`), and now wants to connect them privately using **VPC Network Peering**. When the engineer runs `gcloud compute networks peerings create`, the command fails. Why did peering fail, and how should VPCs be configured for peering?

- **A.** Auto-mode VPCs only support 10-Gbps links and cannot be peered across projects; upgrade both VPCs to 100-Gbps mode.
- **B.** Auto-mode VPCs in GCP all automatically allocate the exact same `10.128.0.0/9` subnet CIDRs, causing overlapping IP ranges that block peering; use Custom-mode VPCs with non-overlapping CIDR blocks instead (conversion is one-way Auto → Custom).
- **C.** VPC Network Peering requires an active HA VPN gateway in both VPCs before peering succeeds.
- **D.** Auto-mode VPCs can only be peered inside a Shared VPC Host project, never between standalone projects.

### Question 26
You are deploying a massive scale-out Apache Spark and Kafka analytics cluster on Compute Engine `n4-standard-8` VMs. The workload performs large sequential reads and writes across 10 TiB volumes per VM, is tolerant of HDD-like random latency, does **not** need multi-zone synchronous replication, and wants to provision **throughput independently** at the lowest cost per MiB/s. Which disk type should you attach?

- **A.** `pd-standard` (Standard Persistent Disk HDD)
- **B.** `hyperdisk-balanced-high-availability`
- **C.** `hyperdisk-throughput` (Google Cloud Hyperdisk Throughput)
- **D.** `hyperdisk-extreme`

### Question 27
An engineer is setting up a **new** Cloud Billing account for a new business unit and needs to link that newly created billing account to an **existing** project `ml-sandbox`. Which IAM role must the engineer already hold **before** starting (assuming they already have permission to create the new billing account)?

- **A.** `roles/billing.projectManager` (or Owner) on `ml-sandbox`—because creating a new billing account automatically grants the creator `roles/billing.admin` on that new billing account, so the remaining required side is project-level linking permission on `ml-sandbox`.
- **B.** `roles/billing.costsManager` on the Organization—because `costsManager` links projects to billing accounts.
- **C.** `roles/billing.viewer` on `ml-sandbox`—because read-only billing viewers can relink projects to accounts they own.
- **D.** `roles/resourcemanager.projectCreator` on the Organization—because `projectCreator` lets you relink any existing project.

### Question 28
You created a Compute Engine VM with a 2 TiB `hyperdisk-balanced` volume provisioned at 80,000 IOPS and 1,200 MiB/s throughput. Over the weekend, you **stop** the VM (state: `TERMINATED`) to save money, leaving the disk attached. Additionally, when the VM is running on a small `n4-standard-2` machine type, benchmarks plateau far below 80,000 IOPS. What explains both observations?

- **A.** Stopping a VM pauses all Hyperdisk capacity and provisioned-performance billing; Hyperdisk IOPS automatically exceed VM limits via Titanium offload.
- **B.** Hyperdisk volumes are ephemeral and automatically deleted when a VM is stopped, resetting IOPS to baseline.
- **C.** Hyperdisk capacity is billed while stopped, but provisioned IOPS/throughput charges pause automatically whenever the VM is stopped; `n4-standard-2` only supports `pd-ssd`.
- **D.** Provisioned disk capacity and provisioned Hyperdisk IOPS/throughput are billed continuously until the disk is deleted (even when the VM is stopped or the disk is detached), and a Hyperdisk volume's actual performance is capped by the attached VM machine type's limits.

### Question 29
Your network team wants to apply an organization-wide security guardrail blocking SSH (`tcp:22`) from `0.0.0.0/0` across all folders and projects, while allowing individual VPC teams to manage their own allow/deny rules for all other traffic. Additionally, in one VPC that still has legacy classic VPC firewall rules alongside a new Cloud NGFW Global Network Firewall Policy, security wants the **Global Network Firewall Policy** to be evaluated **ahead of** the classic VPC firewall rules. What should you configure?

- **A.** Create a Hierarchical Firewall Policy at the Organization level with a `deny` rule for `tcp:22` from `0.0.0.0/0` and a lower-priority `goto_next` rule to delegate remaining traffic; update the VPC with `--network-firewall-policy-enforcement-order=BEFORE_CLASSIC_FIREWALL`.
- **B.** Create classic VPC firewall rules in every project with `goto_next`; Cloud NGFW policies already evaluate before classic VPC rules by default.
- **C.** Create a Hierarchical Firewall Policy with only a `deny` rule and no `goto_next` (which automatically delegates non-matching traffic), and convert the VPC to Auto mode.
- **D.** Attach an Organization Policy blocking `tcp:22` because Hierarchical Firewall Policies cannot deny specific ports.

### Question 30
A team wants to bootstrap a brand-new enterprise Google Cloud landing zone—complete with an Organization hierarchy, per-stage least-privilege service accounts, IAM, Organization Policies, Shared VPC networking, and YAML-driven project factories—using Google's official multi-stage Terraform blueprints. Separately, a second team wants to run standard Terraform modules serverlessly on GCP without self-hosting Terraform state files or CI runners, and a third team wants to store versioned **Helm** charts in Artifact Registry. Which trio of tools/configurations matches all three needs?

- **A.** #1 Config Connector; #2 Cloud Deployment Manager; #3 Artifact Registry `--repository-format=maven`
- **B.** #1 Helm; #2 Terraform with a mandatory local `backend` block in Infrastructure Manager; #3 Container Registry (`gcr.io`)
- **C.** #1 Cloud Foundation Fabric FAST; #2 Infrastructure Manager (do not declare a `backend` block; GCP manages state in GCS automatically); #3 Artifact Registry `--repository-format=docker` (Helm 3.8+ OCI artifacts)
- **D.** #1 Cloud Deployment Manager; #2 Config Controller; #3 Cloud Storage public bucket

### Question 31
You have an existing Compute Engine VM (`legacy-db`) with a boot disk and two attached data disks. You want to:
1. Create a reusable golden OS image (containing only the hardened OS and packages from a single boot disk) to use as the source image inside a **Managed Instance Group (MIG) Instance Template**.
2. Create a single backup artifact capturing `legacy-db`'s boot disk, both data disks, tags, and metadata so you can quickly clone the whole VM into another zone.

Which pair should you create, and what key constraint applies?

- **A.** #1 Machine Image (usable directly in MIG templates); #2 Custom Image (captures all attached disks).
- **B.** #1 Archive Snapshot; #2 Instance Template (captures live disk data automatically).
- **C.** #1 Instant Snapshot (used in MIG templates); #2 Standard Snapshot (captures all 3 disks in one snapshot object).
- **D.** #1 Custom Image (single boot disk golden image for MIG templates); #2 Machine Image (entire multi-disk VM + config; cannot be used as a base image for MIG templates).

### Question 32 *(Choose two)*
An organization has a single **VPC Network Peering** setup connecting `spoke-a` ↔ `hub-vpc` and `hub-vpc` ↔ `spoke-b`, where `hub-vpc` also connects to an on-premises data center via HA VPN (BGP on Cloud Router). Engineers report two issues:
1. VMs in `spoke-a` cannot reach VMs in `spoke-b` through `hub-vpc`.
2. VMs in `spoke-a` cannot reach on-premises CIDR `192.168.50.0/24` learned via BGP on `hub-vpc`.

Which two statements accurately explain the root causes and valid fixes?

- **A.** VPC Network Peering is non-transitive, so `spoke-a` cannot reach `spoke-b` through `hub-vpc`; peer `spoke-a` directly with `spoke-b` (or consolidate into a Shared VPC / Network Connectivity Center hub).
- **B.** Enable `--export-custom-routes` on `spoke-a` and `spoke-b` to automatically turn on transitive peering between `spoke-a` and `spoke-b`.
- **C.** Convert `hub-vpc`, `spoke-a`, and `spoke-b` to Auto-mode VPCs so transitive routing activates automatically.
- **D.** Enable `--export-custom-routes` on `hub-vpc`'s peering to `spoke-a` and `--import-custom-routes` on `spoke-a`'s peering to `hub-vpc` (with matching BGP route advertisement back to on-prem) so `spoke-a` can reach `192.168.50.0/24`.
- **E.** Replace HA VPN with Private Google Access on `hub-vpc` so custom routes propagate across all peers.

### Question 33
You enabled **OS Login** (`enable-oslogin=TRUE`) on a production project to centralize Linux SSH via IAM. Immediately afterward, an engineer who previously connected using a project-metadata SSH key receives `Permission denied (publickey)` when trying to SSH into `app-vm-1` (which runs with a dedicated service account `app-sa@my-proj.iam.gserviceaccount.com`). Why did SSH break, and which roles does the engineer need for sudo SSH access?

- **A.** Enabling OS Login disables metadata-based SSH keys; grant the engineer `roles/compute.osAdminLogin` AND `roles/iam.serviceAccountUser` (on `app-sa` or the project, required when logging into a VM that has a service account attached).
- **B.** OS Login only works on Windows VMs; disable OS Login and re-upload the metadata key.
- **C.** Enabling OS Login requires opening TCP `22` to `0.0.0.0/0`; grant the engineer `roles/compute.networkAdmin`.
- **D.** OS Login requires `roles/compute.osLogin` for sudo access and never interacts with the VM's attached service account.

### Question 34
A data engineering team wants to inspect a newly trained 400 GiB read-only ML model weights volume mounted simultaneously across **1,500 GPU Compute Engine VMs** for distributed inference. Separately, a database team needs ephemeral ultra-low-latency scratch space for temporary sort tables that can be safely rebuilt if the VM restarts. Which two block storage options fit these workloads?

- **A.** `hyperdisk-balanced` (supports up to 1,500 VMs) for #1; `pd-ssd` for #2.
- **B.** `hyperdisk-ml` (read-only shared attachment up to 2,500 VMs) for #1; Local SSD / Titanium SSD (ephemeral, physically attached, lost on stop/crash) for #2.
- **C.** `hyperdisk-throughput` for #1; `hyperdisk-balanced-high-availability` for #2.
- **D.** Filestore Basic HDD for #1; Instant Snapshots for #2.

### Question 35
Your security architect asks you to configure an automated nightly **Snapshot Schedule** for a CMEK-encrypted persistent disk `ledger-disk` in `us-central1-a`, storing snapshots in the `us` multi-region with 14-day retention. When you attempt to create the schedule using `gcloud compute resource-policies create snapshot-schedule` without `--max-retention-days`, the CLI rejects it. Another engineer also asks whether Snapshot Schedules work on a disk encrypted with **CSEK** (Customer-Supplied Encryption Keys). What is true?

- **A.** Snapshot schedules are global policies, do not require `--max-retention-days` in the CLI, and fully support both CMEK and CSEK disks.
- **B.** Snapshot schedules can only create Instant Snapshots and cannot retain snapshots beyond 7 days.
- **C.** Snapshot schedules must be created in the same region as the snapshot storage location (`us`), and support CSEK only when using Archive Snapshots.
- **D.** Snapshot schedules are regional resource policies created in the same region as the disk (`us-central1`), the CLI/Console always requires `--max-retention-days`, and they work with CMEK but NOT CSEK.

### Question 36
You have a Cloud Storage bucket storing 50 million small JSON telemetry files (each ~40 KiB) alongside 500,000 large video files (each ~500 MiB) with completely unpredictable access patterns. You enable **Autoclass** with terminal class `ARCHIVE`. Which statement accurately describes how Autoclass bills and manages these objects?

- **A.** All 50 million 40 KiB objects transition to Nearline after 30 days and incur the Autoclass management fee per 1,000 objects, plus retrieval fees when read back.
- **B.** Autoclass requires manual `SetStorageClass` lifecycle rules to move objects from Coldline to Archive.
- **C.** Autoclass waives storage charges on objects < 128 KiB and transitions large files directly from Standard to Archive after 30 days.
- **D.** Objects < 128 KiB stay in Standard and are excluded from the Autoclass management fee (still billed normal Standard storage); objects ≥ 128 KiB auto-tier (30d → Nearline → 90d → Coldline → 365d → Archive), promote back to Standard on read, and have retrieval and early-deletion fees waived.

### Question 37
A production GKE Standard cluster node runs Container-Optimized OS (`cos_containerd`). An on-call engineer SSHes into a node via IAP to inspect a stalled container image pull and tries running `docker ps` and `docker images`, which fails with `command not found`. Separately, another team tries to switch an existing GKE Standard cluster from **Zonal** to **Regional** in place without recreating the cluster. What are the two accurate GKE facts here?

- **A.** GKE nodes running `cos_containerd` use `crictl` (not `docker`) for node-level container debugging; cluster availability type (zonal vs. regional), cluster mode (Standard vs. Autopilot), and VPC-native networking are immutable and require creating a new cluster and migrating.
- **B.** Install Docker Engine on `cos_containerd` via `apt-get install docker.io`; run `gcloud container clusters update --region=us-central1` to convert a zonal cluster to regional in place.
- **C.** Use `kubectl node ps` on the node; convert zonal to regional by adding two zones to the default node pool.
- **D.** `cos_containerd` only supports `podman`; Autopilot clusters can be downgraded to Zonal Standard in place.

### Question 38
Your company enforces an Organization Policy `constraints/compute.trustedImageProjects` at the Organization root allowing only `projects/corp-golden-images`. Inside the `R&D` folder sits a sandbox project `ml-experiments` that must temporarily **ignore** the inherited Organization Policy and revert to Google's default behavior (allowing public Debian/Ubuntu images). Meanwhile, a second folder `Staging` wants to **merge** an extra allowed project onto the legacy list constraint inherited from the Organization. How do Organization Policy inheritance rules handle these two cases?

- **A.** Organization Policies are strictly additive like IAM Allow policies, so neither `ml-experiments` nor `Staging` can modify the parent policy.
- **B.** On `ml-experiments`, attach an IAM Deny policy overriding the Organization Policy; on `Staging`, child policies automatically merge with parent policies even when `inheritFromParent` is omitted.
- **C.** On `ml-experiments`, set `restoreDefault: true` to ignore the parent policy and restore Google's constraint default; on `Staging`, set `inheritFromParent: true` on the legacy list constraint to merge with the parent (where any deny rule overrides allow during reconciliation).
- **D.** Only a Folder Admin on `R&D` can reset an Organization Policy, and `inheritFromParent: true` only works on boolean constraints.

### Question 39
A backend engineering team complains that their **regional External Application Load Balancer** serving European customers from `europe-west1` is incurring higher-than-necessary network egress costs, even though users are concentrated in Europe and do not need global anycast routing or Cloud CDN. Separately, a second team wants to deploy a **Global External Proxy Network Load Balancer** for non-HTTP TLS termination with multi-region failover across `us-central1` and `europe-west1`, and tries to place it on **Standard Tier** to save money. What is valid?

- **A.** Both the Regional External Application LB and the Global External Proxy Network LB can run on Standard Tier.
- **B.** Place the Global External Proxy Network LB on Standard Tier and enable Global Access to compensate.
- **C.** All Application Load Balancers (regional and global) require Premium Tier; only Passthrough Network LBs support Standard Tier.
- **D.** Move the single-region `europe-west1` External Application LB to Standard Tier for lower egress cost (hot-potato ISP routing, regional LBs/IPs only); the Global External Proxy Network LB requires Premium Tier (global LBs and global external static IPs are unsupported on Standard Tier).

### Question 40 *(Choose two)*
You are auditing a project's firewall and network security configuration and run into two constraints:
1. A security engineer tries to attach **12 target service accounts** to a single VPC firewall rule so multiple microservices share one ingress rule, and the API rejects it.
2. Backend VMs behind an External Application Load Balancer are repeatedly marked **UNHEALTHY** even though the app returns HTTP `200 OK` on port `8080` internally.

Which two facts/fixes explain and resolve these issues?

- **A.** Request a Cloud Quotas increase with `roles/servicemanagement.quotaAdmin` to raise target service accounts per firewall rule from 10 to 50.
- **B.** Firewall rules have a hard, non-increasable limit of 10 target service accounts per rule (migrate to Cloud NGFW policies with IAM-governed Secure Tags or split the rule).
- **C.** Create a firewall ingress allow rule on TCP `8080` from `35.235.240.0/20` so Google Load Balancer health checks can reach the backends.
- **D.** Enable Private Google Access on the backend subnet so health-check probes bypass ingress firewall rules.
- **E.** Create a firewall ingress allow rule on TCP `8080` permitting Google Cloud Load Balancer health-check probe ranges `130.211.0.0/22` and `35.191.0.0/16`.

### Question 41
A developer notices that one of your microservices running on Cloud Run is consuming 95% CPU inside a single Go service, causing slow responses, while the request does not make any downstream RPC calls to other microservices or databases. Which diagnostic tool should the developer use to locate the exact hot Go function and line of code consuming CPU in production with minimal overhead?

- **A.** Cloud Trace
- **B.** Cloud Profiler (continuous low-overhead CPU/heap/wall-time flame graphs)
- **C.** Query Insights
- **D.** Personalized Service Health

### Question 42
Your engineering team deploys a custom **StatefulSet** database on GKE Standard and also sets up a **Compute Engine Stateful MIG** for a legacy single-node licensing server. An operator asks whether horizontal autoscaling works on the Stateful MIG and what happens to PersistentVolumeClaims (PVCs) if they scale the GKE StatefulSet down from 3 replicas to 1. What is accurate?

- **A.** Stateful MIGs support horizontal CPU autoscaling, and scaling down a GKE StatefulSet automatically deletes the unused PVCs to save cost.
- **B.** Neither Stateful MIGs nor GKE StatefulSets support rolling updates or autohealing.
- **C.** Stateful MIGs support horizontal autoscaling only when backed by Local SSDs; GKE StatefulSets require a `NodePort` Service rather than a Headless Service.
- **D.** Stateful MIGs do NOT support horizontal autoscaling (they preserve disk/IP/metadata across autohealing and rolling updates, not scale-out); scaling down or deleting a GKE StatefulSet does NOT delete its PVCs (preserving data safely).

### Question 43
You have two on-premises offices that need private connectivity to Google Cloud (no public internet transit):
1. Headquarters in Dallas needs a **200 Mbps** private link to GCP and cannot colocate physical routers at a Google Point of Presence (PoP).
2. A secondary multi-cloud workload needs a direct **10 Gbps** private high-speed link between Google Cloud and **AWS** without hairpinning traffic through Dallas or traversing the public internet.

Which pair of Cloud Interconnect products should you select?

- **A.** Dedicated Interconnect for #1; HA VPN over public internet for #2
- **B.** Partner Interconnect (50 Mbps–50 Gbps via supported carrier) for #1; Cross-Cloud Interconnect (direct private link to AWS/Azure/OCI/Alibaba) for #2
- **C.** Cross-Cloud Interconnect for #1; Partner Interconnect for #2
- **D.** VPC Network Peering for #1; Dedicated Interconnect for #2

### Question 44
Your organization has an on-premises Active Directory (AD) forest and already uses **Cloud Identity** for Google Workspace and GCP. You want to automatically synchronize AD users, groups, and organizational units (OUs) **one-way** into Cloud Identity on a schedule, while keeping user passwords and MFA exclusively inside your corporate AD FS / SAML 2.0 identity provider. Which configuration should you use?

- **A.** Workforce Identity Federation with an OIDC pool
- **B.** Workload Identity Federation with a project-level SAML pool
- **C.** Google Cloud Directory Sync (GCDS) for scheduled one-way user/group/OU sync into Cloud Identity, paired with a third-party SAML 2.0 SSO profile (GCDS never syncs passwords)
- **D.** Manual CSV upload to Cloud Identity with Password Sync enabled

### Question 45
You try to create a custom IAM role containing `resourcemanager.projects.get`, `storage.buckets.list`, and a brand-new beta API permission, and `gcloud iam roles create` fails with an error about an unsupported permission. Also, your organization has hit a limit while trying to create its 301st custom role at the Organization level. Which statement accurately explains both limits?

- **A.** Every permission has a custom-role support level (`SUPPORTED`, `TESTING`, `NOT_SUPPORTED`)—including any `NOT_SUPPORTED` permission causes creation to fail (check with `queryTestablePermissions`); custom roles have a hard limit of 300 per Organization (and 300 per Project, counted separately).
- **B.** Custom roles only accept `ADMIN` permissions and are capped at 100 across the entire Organization including all child projects.
- **C.** Custom roles automatically skip `NOT_SUPPORTED` permissions with a warning, and the 300-role limit can be raised via Cloud Quotas.
- **D.** Only Folder-level custom roles have a 300-role quota; Organization-level custom roles are unlimited.

### Question 46 *(Choose two)*
Your finance and operations teams are troubleshooting unexpected Compute Engine and Cloud Storage costs:
1. Several Compute Engine VMs were stopped last month, yet networking charges still show up on the bill for unattached static external IP addresses reserved for those VMs.
2. On a Cloud Storage **Coldline** bucket (90-day minimum storage duration), an application overwrote 5 TB of objects 10 days after uploading them and triggered a sudden spike in charges.

Which two Google Cloud billing rules explain these charges?

- **A.** Ephemeral external IPs on stopped VMs continue billing indefinitely until the VM is deleted.
- **B.** Cloud Storage Coldline only charges early deletion fees on `DELETE` operations, never on object overwrites.
- **C.** Unused / unattached static external IP addresses incur hourly charges—release reserved static external IPs when they are no longer attached to a running resource.
- **D.** Deleting, overwriting, or changing the storage class of an object in Nearline (30d), Coldline (90d), or Archive (365d) before its minimum duration triggers a prorated early deletion fee for the remaining days (80 days here).
- **E.** Enabling Soft Delete eliminates early deletion fees on Coldline buckets.

### Question 47
A security team uses **VPC Flow Logs** on a production subnet (`sampling = 1.0`) and **Firewall Rules Logging** on explicit rules. During an audit, they notice two discrepancies:
1. Blocked **egress** packets from a compromised VM *do* appear in VPC Flow Logs, whereas blocked **ingress** packets from an external scanner do *not* appear in VPC Flow Logs.
2. An ICMP `ping` flood matched an explicit firewall rule with Firewall Rules Logging enabled, yet no ICMP records appeared in the firewall logs.

What explains both behaviors?

- **A.** VPC Flow Logs sample egress *before* egress firewall evaluation (so denied egress can appear) and ingress *after* ingress firewall evaluation (so denied ingress does not appear); Firewall Rules Logging records TCP and UDP only (not ICMP).
- **B.** VPC Flow Logs sample ingress *before* firewall rules and egress *after* firewall rules; Firewall Rules Logging records ICMP only on Cloud NGFW policies.
- **C.** VPC Flow Logs never record denied packets in either direction; Firewall Rules Logging drops logs when sampling is set to `1.0`.
- **D.** Firewall Rules Logging only logs traffic on Auto-mode VPCs; VPC Flow Logs require installing the Ops Agent on VMs.

### Question 48
A team needs to migrate **450 TB** of archival video files from an on-premises data center to Cloud Storage over a 100 Mbps internet connection that is already 80% saturated during business hours, and they have a strict 3-week deadline. Separately, a second team needs to run a recurring nightly sync of 500 GB/day from an **Amazon S3** bucket into Cloud Storage with zero self-managed VMs. Which pair of data transfer tools should you select?

- **A.** `gcloud storage cp -r` from a laptop for #1; Compute Engine cron VM running `aws s3 sync` for #2.
- **B.** Cloud Storage FUSE mounted over HA VPN for #1; `gcloud storage rsync` from Cloud Shell for #2.
- **C.** Storage Transfer Service over the 100 Mbps link for #1; Transfer Appliance for #2.
- **D.** Transfer Appliance (physical offline appliance shipped to Google for multi-hundred-TB transfers over constrained links) for #1; Storage Transfer Service (cloud-to-cloud S3 → GCS managed transfer jobs) for #2.

### Question 49
You are configuring a **Cloud NAT** gateway in `us-central1` for a subnet containing both private VMs (no external IP) and two legacy VMs that still have external IPs attached. An external financial partner requires you to provide a **fixed list of egress IP addresses** they can allowlist on their firewall before accepting API calls from your private VMs. What should you configure, and what happens to the two legacy VMs with external IPs?

- **A.** Configure Cloud NAT with `--auto-allocate-nat-external-ips`; the two legacy VMs automatically route outbound traffic through Cloud NAT too.
- **B.** Enable Private Google Access with `--nat-external-ip-pool` on the subnet; both private and public VMs share the allowlisted IP pool.
- **C.** Reserve global static external IPs on Standard Tier for Cloud NAT; Cloud NAT overrides the external IPs on the two legacy VMs.
- **D.** Reserve regional static external IPs and attach them to Cloud NAT with `--nat-external-ip-pool` (instead of auto-allocated IPs); note that VMs that already have external IPs bypass Public Cloud NAT.

### Question 50
A database administrator needs to grant an engineer permission to manage **budgets**, view costs, and set up a **Detailed usage cost BigQuery export** on an existing Cloud Billing account—without allowing that engineer to link/unlink projects, change payment methods, or modify billing IAM. Which single predefined role should you grant on the billing account, and what export limitation should you note?

- **A.** Grant `roles/billing.costsManager`; note that it manages budgets and cost exports (cannot link projects or change payment methods), and cannot configure Pricing data exports (which require `roles/billing.admin`).
- **B.** Grant `roles/billing.viewer`; viewers can create budgets and Detailed usage cost exports.
- **C.** Grant `roles/billing.user`; it covers budgets, cost exports, and payment methods without project linking.
- **D.** Grant `roles/billing.projectManager` on the billing account; it grants full budget and pricing export access.

---

## Part 2: Answer Key & Explanations (Q1–Q50)

### Question 1 — **B** *(Cluster A — Compute Engine Disks & Hyperdisk)*
- **Why B is right:** **Hyperdisk Balanced High Availability** (`hyperdisk-balanced-high-availability`) delivers synchronous 2-zone replication (**RPO = 0**) AND decoupled provisioned IOPS/throughput that can be adjusted live without resizing capacity—and modern series like **`C4` and `N4` require Hyperdisk** (Persistent Disk is unsupported).
- **Why distractors fail:**
  - **A:** Persistent Disk (`pd-balanced`) couples performance to disk size and is **not supported on `C4`**.
  - **C:** `hyperdisk-extreme` is zonal only, and Asynchronous Replication does not provide `RPO = 0`.
  - **D:** Local SSD is ephemeral (wiped on stop/crash) and strictly zonal (cannot span two zones).
- **Review:** [`ace-compute-engine-vm-storage.md`](../research/ace-compute-engine-vm-storage.md)

### Question 2 — **C** *(Cluster B — CIDR Expansion & GKE Master Authorized Networks)*
- **Why C is right:** Decreasing the prefix length by 1 (`/23` → `/22`) **doubles** the available IPv4 space (`512 → 1,024` IPs) in place with zero downtime. Because the GKE cluster enables Master Authorized Networks, you must add the expanded `10.40.16.0/22` CIDR so new nodes in the expanded range can reach the control plane.
- **Why distractors fail:**
  - **A:** `/24` is *smaller* than `/23` (`256` IPs); GCP does not support shrinking subnets.
  - **B:** Primary IPv4 ranges can be expanded in place with zero downtime even while VMs/GKE nodes run.
  - **D:** VPC conversion is strictly one-way (**Auto → Custom**); you cannot convert Custom back to Auto.
- **Review:** [`ace-networking-and-ngfw.md`](../research/ace-networking-and-ngfw.md) · [`ace-gke-cloud-run-event-driven.md`](../research/ace-gke-cloud-run-event-driven.md)

### Question 3 — **A** *(Cluster C — File & HPC Storage Selection)*
- **Why A is right:** **Google Cloud NetApp Volumes** provides enterprise **SMB 3.0** (and NFS) with instant space-efficient snapshots and cross-region replication. **Google Cloud Managed Lustre** is Google's fully managed **POSIX parallel file system** built for multi-TB/s GPU/TPU AI training and HPC.
- **Why distractors fail:**
  - **B & C:** Filestore supports **NFS only** (no SMB 3.0), and Cloud Storage FUSE is neither fully POSIX-compliant nor a parallel HPC file system.
  - **D:** Cloud Storage FUSE does not provide SMB 3.0 with cross-region snapshots, and Filestore is NFS-only (not a parallel Lustre filesystem).
- **Review:** [`ace-storage-and-data-transfer.md`](../research/ace-storage-and-data-transfer.md)

### Question 4 — **B** *(Cluster D — Org Policy Admin & Custom IAM Role Scopes)*
- **Why B is right:** Both roles/resources obey strict hierarchy rules: **`roles/orgpolicy.policyAdmin` can ONLY be granted at the Organization level** (use IAM Conditions with Tags to scope delegation to `Retail`), and **Custom IAM roles can ONLY be defined at the Organization or Project level** (never at the Folder level).
- **Why distractors fail:**
  - **A:** Neither `roles/orgpolicy.policyAdmin` nor custom IAM roles can be created/bound at the Folder level.
  - **C:** `roles/orgpolicy.policyAdmin` cannot be granted on a project, and a project-level custom role cannot be shared to other projects.
  - **D:** `roles/resourcemanager.folderAdmin` manages folders, not Organization Policies or custom IAM roles.
- **Review:** [`ace-org-projects-billing.md`](../research/ace-org-projects-billing.md) · [`ace-iam-identity-service-accounts.md`](../research/ace-iam-identity-service-accounts.md)

### Question 5 — **D** *(Cluster B — Static Route Evaluation Order)*
- **Why D is right:** GCP route evaluation checks **Longest Prefix Match (LPM)** *before* comparing route `--priority`. Among routes matching `172.16.8.42`, **`172.16.8.0/24` (`vpn-gw-3`)** is the most specific prefix and wins over `/22` and `/16`, regardless of priority.
- **Why distractors fail:**
  - **A:** Priority only breaks ties between routes with the **exact same destination CIDR**.
  - **B:** ECMP only activates when both prefix length AND priority tie.
  - **C:** Routing always picks the *longest* (most specific) prefix, never the median.
- **Review:** [`ace-networking-and-ngfw.md`](../research/ace-networking-and-ngfw.md)

### Question 6 — **A, C** *(Cluster A — Spot VMs, Custom Machine Types & MIGs)*
- **Why A & C are right:** **Spot VMs** (`--provisioning-model=SPOT`) deliver up to ~91% savings with no 24-hour runtime cap for fault-tolerant checkpointed workers, and **Custom Machine Types** (`N`/`E`/`G2` series, e.g., `e2-custom-6-18432`) inside a **Stateless Regional MIG** match exact vCPU/RAM ratios with multi-zone horizontal autoscaling.
- **Why distractors fail:**
  - **B:** Spot VMs **cannot live migrate** (`--maintenance-policy=MIGRATE` is invalid).
  - **D:** **Stateful MIGs do not support horizontal autoscaling**, and VM RAM is never preserved across preemption.
  - **E:** Unmanaged Instance Groups do not support autoscaling or instance templates.
- **Review:** [`ace-compute-engine-vm-storage.md`](../research/ace-compute-engine-vm-storage.md)

### Question 7 — **B** *(Cluster C — Cloud Storage Soft Delete & Autoclass Lifecycle Rules)*
- **Why B is right:** **Soft Delete** is **enabled by default (7-day retention)** on newly created buckets and continues charging standard storage rates for deleted objects—disabling it (`--clear-soft-delete`) stops charges on ephemeral staging buckets. Meanwhile, **Autoclass** owns storage-class tiering and **blocks Lifecycle `SetStorageClass`/`matchesStorageClass` rules** (only `Delete` rules are permitted).
- **Why distractors fail:**
  - **A:** Object Versioning is *off* by default, and Autoclass *does* allow `Delete` lifecycle rules.
  - **C:** Standard storage has no minimum duration or early deletion fee; Autoclass rejects `SetStorageClass` rules even when targeting `ARCHIVE`.
  - **D:** Bucket Lock is off by default (and prevents deletion), and UBLA has no conflict with Autoclass Lifecycle rules.
- **Review:** [`ace-storage-and-data-transfer.md`](../research/ace-storage-and-data-transfer.md)

### Question 8 — **C** *(Cluster D — Workforce Identity Federation)*
- **Why C is right:** **Workforce Identity Federation** (Organization-level pool with a SAML 2.0 or OIDC provider) lets **human users** sign in to the Google Cloud Console and `gcloud` using external corporate IdP credentials **without syncing accounts into Cloud Identity**.
- **Why distractors fail:**
  - **A & D:** Both GCDS and Okta SCIM provisioning sync/create accounts **inside Cloud Identity**, violating the sync-less requirement.
  - **B:** **Workload** Identity Federation (project-level) is for **non-human workloads/apps**, not human Console logins.
- **Review:** [`ace-iam-identity-service-accounts.md`](../research/ace-iam-identity-service-accounts.md)

### Question 9 — **A** *(Cluster D — Cross-Organization Cloud Billing Accounts)*
- **Why A is right:** Cloud Billing accounts are **independent of Organizations**—a single billing account can pay for projects across multiple Organizations simultaneously to produce **one consolidated invoice**, with zero downtime or overnight project migration. Linking requires `roles/billing.projectManager` on the target projects and `roles/billing.user` on the billing account.
- **Why distractors fail:**
  - **B:** BigQuery billing exports only consolidate reporting/analytics tables; each billing account still issues its own separate invoice.
  - **C:** Organizations cannot be merged via support tickets, and overnight project migration is unnecessary.
  - **D:** `roles/billing.costsManager` cannot link projects or merge separate billing accounts into one invoice.
- **Review:** [`ace-org-projects-billing.md`](../research/ace-org-projects-billing.md)

### Question 10 — **B** *(Cluster E — GKE Node SA Artifact Registry Pulls & `kubectl` Auth)*
- **Why B is right:** On GKE, the **node kubelet** pulls images using the **node's IAM service account** (`gke-nodes`), which in post–May 2024 organizations receives no automatic `roles/editor` grant—so you must explicitly grant **`roles/artifactregistry.reader`** on the Artifact Registry repo/project. Locally, `kubectl` requires **`gke-gcloud-auth-plugin`** (mandatory since Kubernetes 1.26).
- **Why distractors fail:**
  - **A:** Image pulls do not use the Pod's Kubernetes ServiceAccount; `docker login` is for local Docker, not `kubectl` auth to GKE.
  - **C:** Workload Identity Federation governs Pod-to-GCP API calls (not node image pulls), and node access scopes cannot be modified on existing node pools.
  - **D:** Making private images public (`allUsers`) is a severe security violation, and `roles/container.admin` does not replace the missing local `gke-gcloud-auth-plugin`.
- **Review:** [`ace-gke-cloud-run-event-driven.md`](../research/ace-gke-cloud-run-event-driven.md)

### Question 11 — **C** *(Cluster B — Cloud NGFW Global Network Firewall Policies & Secure Tags)*
- **Why C is right:** A **Cloud NGFW Global Network Firewall Policy** applies across all regions of an associated VPC and supports **IAM-governed secure Tags** (`--target-secure-tags`, `--src-secure-tags`, controlled by `Tag Admin` / `Tag User`) with **per-vNIC binding** on multi-NIC VMs.
- **Why distractors fail:**
  - **A:** Classic VPC firewall rules **do not support** secure Tags.
  - **B:** Service accounts have a hard, non-increasable limit of **10 target service accounts per rule**, only 1 SA per VM, and no per-vNIC binding.
  - **D:** Cloud NGFW policies **do not support** legacy network tags (`--target-tags`).
- **Review:** [`ace-networking-and-ngfw.md`](../research/ace-networking-and-ngfw.md)

### Question 12 — **A** *(Cluster E — Ops Agent, Log-Based Metrics & Metrics Scope)*
- **Why A is right:** Default GCE hypervisor metrics omit guest OS memory and disk space—installing the **Ops Agent** (with `roles/monitoring.metricWriter` + `roles/logging.logWriter`) collects both. Because **log-based alerting policies** cannot count occurrences over a time window and are single-project only, counting `> 20` errors in 5 minutes across four projects requires a **log-based counter metric** paired with a **metric-based alerting policy** inside a central **Metrics Scope**.
- **Why distractors fail:**
  - **B:** `stackdriver-agent` and `google-fluentd` are deprecated legacy agents, and log-based alerting policies cannot evaluate counts/rates or span a Metrics Scope.
  - **C:** VPC Flow Logs capture network traffic, not VM memory/disk metrics.
  - **D:** Cloud Profiler analyzes in-process code CPU/heap, and log-based alerts do not aggregate across a Metrics Scope.
- **Review:** [`ace-observability-diagnostics-health.md`](../research/ace-observability-diagnostics-health.md)

### Question 13 — **B** *(Cluster A — GPUs vs. TPUs & GCE Accelerator Launch Rules)*
- **Why B is right:** **GPUs** handle flexible inference/custom CUDA workloads, while **Cloud TPUs** excel at massive multi-week XLA dense matrix multiplications. On accelerator-optimized series (`A2`, `A3`, `A4`, `G2`, `G4`), GPUs are **pre-attached by `--machine-type`** (do **not** pass `--accelerator`, which is legacy `N1`-only), and **both GPU and TPU VMs require `--maintenance-policy=TERMINATE`** because they cannot live migrate.
- **Why distractors fail:**
  - **A & D:** Passing `--accelerator` on `a3-*` is invalid, and `--maintenance-policy=MIGRATE` fails on GPU, TPU, and Spot VMs.
  - **C:** Custom CUDA kernels do not compile natively to TPU MXUs, and GPU VMs cannot use `MIGRATE`.
- **Review:** [`ace-compute-engine-vm-storage.md`](../research/ace-compute-engine-vm-storage.md)

### Question 14 — **C** *(Cluster C — Configurable Dual-Region & Turbo Replication)*
- **Why C is right:** **Turbo Replication** (`--rpo=ASYNC_TURBO`, guaranteeing a **15-minute RPO SLA**) is supported **only on Dual-region buckets**, and configurable dual-region placement (`--location=eu --placement=europe-west1,europe-west4`) pins data strictly to those exact two regions.
- **Why distractors fail:**
  - **A:** Multi-region `eu` does **not** support `--rpo=ASYNC_TURBO` and does not restrict data to two specific regions.
  - **B:** Single-region `europe-west1` replicates synchronously across zones within one region only and does not support `--rpo=ASYNC_TURBO`.
  - **D:** `--rpo=DEFAULT` provides standard async replication (target 99.9% in 1h, 100% in 12h) without the 15-minute RPO SLA.
- **Review:** [`ace-storage-and-data-transfer.md`](../research/ace-storage-and-data-transfer.md)

### Question 15 — **B, D** *(Cluster A — Compute Engine OS Login & IAP TCP Forwarding)*
- **Why B & D are right:** **OS Login** (`enable-oslogin=TRUE` + `roles/compute.osLogin` or `roles/compute.osAdminLogin`) ties Linux SSH identities directly to IAM so revoking IAM immediately revokes SSH. **IAP TCP Forwarding** allows SSH into private VMs without public IPs or a bastion host via an ingress firewall rule for TCP `22` from **`35.235.240.0/20`** plus **`roles/iap.tunnelResourceAccessor`**.
- **Why distractors fail:**
  - **A:** `199.36.153.8/30` is the Private Google Access VIP for outbound calls to Google APIs (TCP `443`), not inbound SSH.
  - **C:** Metadata SSH keys are harder to revoke (and disabled when OS Login is enabled), and Cloud NAT is outbound-only.
  - **E:** Serial console is an emergency out-of-band boot/lockout troubleshooting tool, not a primary SSH channel.
- **Review:** [`ace-compute-engine-vm-storage.md`](../research/ace-compute-engine-vm-storage.md)

### Question 16 — **D** *(Cluster B — Cloud NAT vs. Private Google Access)*
- **Why D is right:** Private VMs reaching **third-party public internet endpoints** (`security.debian.org`, Stripe) without inbound exposure require **Public Cloud NAT** (attached to a regional Cloud Router). Private VMs calling **Google APIs only** (`*.googleapis.com`) use **Private Google Access** enabled on the subnet.
- **Why distractors fail:**
  - **A:** Reverses the two services (PGA cannot reach Debian or Stripe).
  - **B:** Assigning external ephemeral IPs violates the no-external-IP design.
  - **C:** `private.googleapis.com` routes only to Google APIs, never third-party domains.
- **Review:** [`ace-networking-and-ngfw.md`](../research/ace-networking-and-ngfw.md)

### Question 17 — **C** *(Cluster B — Encrypting Cloud Interconnect)*
- **Why C is right:** **Cloud Interconnect** (Dedicated or Partner) provides private physical connectivity off the public internet, **but is NOT encrypted by default**. Meet cryptographic encryption requirements using **HA VPN over Cloud Interconnect** (L3 IPsec) or **MACsec** (L2 encryption on supported Dedicated Interconnect links).
- **Why distractors fail:**
  - **A:** Classic ACE trap—Interconnect is not encrypted by default.
  - **B:** Private Google Access and Cloud Armor do not encrypt on-premises Interconnect links.
  - **D:** VPC Network Peering connects two GCP VPCs, not an on-premises router.
- **Review:** [`ace-networking-and-ngfw.md`](../research/ace-networking-and-ngfw.md)

### Question 18 — **B** *(Cluster E — Database Center, Cloud Trace & Query Insights/Index Advisor)*
- **Why B is right:** (1) **Database Center** is Google's AI-assisted multi-engine database fleet dashboard covering health, backup/PITR gaps, and **NIST 800-53** compliance across projects; (2) **Cloud Trace** identifies distributed request latency across microservice/DB RPC hops; (3) **Query Insights & Index Advisor** diagnose slow SQL queries and recommend `CREATE INDEX` statements.
- **Why distractors fail:**
  - **A:** Cloud Hub is general app-centric ops (not DB compliance specifically), VPC Flow Logs sample network packets rather than RPC hops, and Managed Service for Prometheus collects time-series metrics.
  - **C & D:** Cloud Profiler inspects in-process CPU/heap flame graphs (not cross-service hops), Personalized Service Health tracks Google Cloud outages, and Asset Inventory/BigQuery Studio do not provide SQL index advice.
- **Review:** [`ace-databases-analytics-messaging.md`](../research/ace-databases-analytics-messaging.md) · [`ace-observability-diagnostics-health.md`](../research/ace-observability-diagnostics-health.md)

### Question 19 — **A** *(Cluster D — Custom IAM Role Undelete Window & Launch Stages)*
- **Why A is right:** Deleted custom IAM roles have a **7-day undelete grace period** (`gcloud iam roles undelete`), after which permanent removal takes up to 30 days and the Role ID cannot be reused until removal finishes. Updating a custom role with **`--stage=DISABLED`** actively **inactivates all existing bindings** without deleting the role.
- **Why distractors fail:**
  - **B & D:** The undelete window is **7 days** (not 30), and `--stage=DEPRECATED` is **informational only** (does not block bindings).
  - **C:** Deleted roles *can* be undeleted within 7 days, Role IDs cannot be reused immediately, and custom roles cannot exist at the Folder level.
- **Review:** [`ace-iam-identity-service-accounts.md`](../research/ace-iam-identity-service-accounts.md)

### Question 20 — **C** *(Cluster E — Config Connector / Config Controller)*
- **Why C is right:** **Config Connector** (and **Config Controller**, which bundles Config Connector + Config Sync + Policy Controller) exposes GCP resources as **Kubernetes CRDs** so GitOps teams manage both Kubernetes apps and GCP infrastructure in Kubernetes YAML with continuous drift reconciliation.
- **Why distractors fail:**
  - **A:** Helm packages templated Kubernetes app manifests into charts—it does not provision or reconcile GCP cloud infrastructure.
  - **B:** Cloud Foundation Fabric FAST is a multi-stage **Terraform** enterprise landing-zone toolkit, not a Kubernetes CRD controller.
  - **D:** Cloud Deployment Manager is legacy/deprecated and does not provide Kubernetes YAML reconciliation.
- **Review:** [`ace-iac-ai-tooling-dev-platforms.md`](../research/ace-iac-ai-tooling-dev-platforms.md)

### Question 21 — **C** *(Cluster A — Snapshots vs. Custom Images vs. Machine Images)*
- **Why C is right:** (1) Only **Standard Snapshots** support **Snapshot Schedules** (`--max-retention-days`) and survive source disk deletion; (2) **Instant Snapshots** offer sub-minute in-place rollback (deleted if the source disk is deleted); (3) **Machine Images** capture a crash-consistent clone of an **entire VM** including all attached disks, labels, and metadata.
- **Why distractors fail:**
  - **A, B, D:** Archive Snapshots, Instant Snapshots, and Custom Images do **not** support Snapshot Schedules; Custom Images capture only a single boot disk; Regional Persistent Disks and Instance Templates are not multi-disk point-in-time VM clones.
- **Review:** [`ace-compute-engine-vm-storage.md`](../research/ace-compute-engine-vm-storage.md)

### Question 22 — **B** *(Cluster B — Load Balancing & Network Service Tiers)*
- **Why B is right:** **Regional External Passthrough Network Load Balancers** handle **UDP** via Direct Server Return so backend VMs see the exact original client IP (supports Standard or Premium Tier). **Global External Application Load Balancers** deliver L7 HTTPS from a single global anycast IP with Cloud CDN/Cloud Armor and **require Premium Tier**.
- **Why distractors fail:**
  - **A:** Proxy Network LBs do not handle UDP, and Global LBs cannot run on Standard Tier.
  - **C:** Application LBs handle HTTP(S) only (no UDP), and Passthrough Network LBs are regional only.
  - **D:** Internal LBs are not internet-facing, and Regional External Application LBs do not provide a single global multi-region anycast frontend.
- **Review:** [`ace-networking-and-ngfw.md`](../research/ace-networking-and-ngfw.md)

### Question 23 — **C, E** *(Cluster D — Workload Identity Federation for GKE Handshake)*
- **Why C & E are right:** Completing the two-way handshake between a Kubernetes ServiceAccount (`pub-ksa`) and a Google Service Account (`pub-gsa`) requires: (1) on the GCP IAM side, granting **`roles/iam.workloadIdentityUser`** on `pub-gsa` to `serviceAccount:acme-prod.svc.id.goog[checkout/pub-ksa]` (**C**), and (2) on the Kubernetes side, annotating `pub-ksa` with **`iam.gke.io/gcp-service-account=pub-gsa@acme-prod.iam.gserviceaccount.com`** (**E**).
- **Why distractors fail:**
  - **A & D:** Static JSON keys (`serviceAccountKeyAdmin`) and mounted Secrets are anti-patterns eliminated by Workload Identity Federation.
  - **B:** Access scopes cannot be modified on existing node pools and apply node-wide rather than per-KSA.
- **Review:** [`ace-iam-identity-service-accounts.md`](../research/ace-iam-identity-service-accounts.md)

### Question 24 — **D** *(Cluster C — BigQuery On-Demand Pricing & `--dry_run`)*
- **Why D is right:** BigQuery on-demand pricing bills strictly by **bytes read (scanned)**—never by bytes returned—and adding `LIMIT 10` does **not** reduce bytes scanned. Running **`bq query --dry_run`** calculates exact bytes scanned at **\$0** without executing the query.
- **Why distractors fail:**
  - **A:** On-demand pricing does not bill by bytes returned, and `LIMIT 10` still scans full columns.
  - **B:** Temporarily toggling pricing models does not estimate query bytes for free.
  - **C:** `SELECT COUNT(*)` reads table metadata at zero/minimal cost and does not reflect column scan bytes of a complex query.
- **Review:** [`ace-databases-analytics-messaging.md`](../research/ace-databases-analytics-messaging.md)

### Question 25 — **B** *(Cluster B — Auto-Mode vs. Custom-Mode VPCs & Peering)*
- **Why B is right:** Every **Auto-mode VPC** automatically allocates identical subnets from **`10.128.0.0/9`**, so two Auto-mode VPCs always have **overlapping CIDRs** and cannot be peered. Use **Custom-mode VPCs** with non-overlapping CIDRs (and remember: Auto → Custom conversion is one-way).
- **Why distractors fail:**
  - **A:** VPC modes are Auto vs. Custom (management modes), not 10-Gbps vs. 100-Gbps speeds.
  - **C:** VPC Network Peering does not require HA VPN gateways.
  - **D:** Custom-mode VPCs can be peered cleanly across standalone projects (and even across Organizations).
- **Review:** [`ace-networking-and-ngfw.md`](../research/ace-networking-and-ngfw.md)

### Question 26 — **C** *(Cluster A — Hyperdisk Throughput vs. Persistent Disk on N4)*
- **Why C is right:** **`hyperdisk-throughput`** is purpose-built for scale-out sequential analytics (Hadoop, Spark, Kafka) with HDD-like latency, decoupled provisioned throughput (up to 2,400 MiB/s), and native support on modern **`N4`** machine types.
- **Why distractors fail:**
  - **A:** Persistent Disk (`pd-standard`) is **not supported on `N4`** and scales performance with capacity rather than independently.
  - **B:** `hyperdisk-balanced-high-availability` adds unnecessary SSD IOPS and synchronous 2-zone HA overhead/cost.
  - **D:** `hyperdisk-extreme` is for Tier-0 ultra-high-IOPS enterprise databases (requires ≥80–96 vCPUs) and provisions IOPS rather than low-cost sequential throughput.
- **Review:** [`ace-compute-engine-vm-storage.md`](../research/ace-compute-engine-vm-storage.md)

### Question 27 — **A** *(Cluster D — Billing IAM Separation of Duties)*
- **Why A is right:** Linking a project to a billing account requires permission on **both sides** (project + billing account). Creating a new billing account automatically grants you **`roles/billing.admin`** on that new billing account, so the permission you must confirm beforehand is **`roles/billing.projectManager`** (or Owner) on `ml-sandbox`.
- **Why distractors fail:**
  - **B:** `roles/billing.costsManager` explicitly **cannot** link projects.
  - **C:** `roles/billing.viewer` is strictly read-only.
  - **D:** `roles/resourcemanager.projectCreator` creates *new* projects and does not relink an existing project.
- **Review:** [`ace-org-projects-billing.md`](../research/ace-org-projects-billing.md)

### Question 28 — **D** *(Cluster A — Hyperdisk Billing While Stopped & VM Performance Caps)*
- **Why D is right:** Provisioned disk capacity **and** provisioned Hyperdisk IOPS/throughput are **billed continuously until the disk is deleted**, even while attached to a stopped (`TERMINATED`) VM or detached. Furthermore, a Hyperdisk volume's realized IOPS/throughput is **capped by the attached VM machine type's limits** (`n4-standard-2` cannot drive 80,000 IOPS).
- **Why distractors fail:**
  - **A & C:** Stopping a VM stops vCPU/RAM billing, *not* durable disk capacity or provisioned Hyperdisk performance charges; and `N4` requires Hyperdisk (not `pd-ssd`).
  - **B:** Hyperdisk is durable network-attached block storage (Local SSD is ephemeral).
- **Review:** [`ace-compute-engine-vm-storage.md`](../research/ace-compute-engine-vm-storage.md)

### Question 29 — **A** *(Cluster B — Hierarchical Firewall `goto_next` & NGFW Enforcement Order)*
- **Why A is right:** A **Hierarchical Firewall Policy** at the Organization level enforces mandatory guardrails (`deny tcp:22` from `0.0.0.0/0`) that project admins cannot bypass, while a lower-priority **`goto_next`** rule delegates evaluation of all remaining traffic down to VPC-level rules. By default, Global Network Firewall Policies evaluate *after* classic VPC firewall rules (`AFTER_CLASSIC_FIREWALL`); setting **`--network-firewall-policy-enforcement-order=BEFORE_CLASSIC_FIREWALL`** evaluates NGFW policies ahead of classic rules.
- **Why distractors fail:**
  - **B:** Classic VPC firewall rules do **not** support `goto_next`, and default NGFW order is `AFTER_CLASSIC_FIREWALL`.
  - **C:** Converting to Auto mode is impossible from Custom mode and unrelated to firewall enforcement order.
  - **D:** Hierarchical Firewall Policies directly block ports/protocols; Organization Policies are not packet-level port filters.
- **Review:** [`ace-networking-and-ngfw.md`](../research/ace-networking-and-ngfw.md)

### Question 30 — **C** *(Cluster E — Fabric FAST, Infrastructure Manager & Helm OCI on Artifact Registry)*
- **Why C is right:** (1) **Cloud Foundation Fabric FAST** is Google's multi-stage Terraform enterprise landing-zone toolkit; (2) **Infrastructure Manager** runs Terraform serverlessly via Cloud Build and manages state automatically in GCS (so you must **not** declare a `backend` block); (3) Artifact Registry stores **Helm 3.8+ charts** as OCI artifacts inside standard **Docker-format** (`--repository-format=docker`) repositories.
- **Why distractors fail:**
  - **A & D:** Config Connector is for Kubernetes CRDs (not Terraform landing zones), Cloud Deployment Manager is legacy, and Artifact Registry uses `docker` format (not `maven`) for Helm OCI charts.
  - **B:** Helm does not bootstrap GCP org landing zones, Infrastructure Manager rejects local `backend` blocks, and Container Registry (`gcr.io`) is deprecated.
- **Review:** [`ace-iac-ai-tooling-dev-platforms.md`](../research/ace-iac-ai-tooling-dev-platforms.md)

### Question 31 — **D** *(Cluster A — Custom Images vs. Machine Images)*
- **Why D is right:** A **Custom Image** captures a single **boot disk** (OS + packages) and is the golden base image used in **MIG Instance Templates**. A **Machine Image** captures an **entire multi-disk VM** (boot disk, all attached data disks, labels, tags, metadata) for backup/cloning—and **cannot be used as a base image for MIG templates**.
- **Why distractors fail:**
  - **A:** Reverses Custom Image and Machine Image (Machine Images cannot be used in MIG templates).
  - **B:** Archive Snapshots aren't MIG base images, and Instance Templates are blueprints rather than live disk data clones.
  - **C:** Standard Snapshots capture a **single** disk per snapshot, not all 3 disks in one artifact.
- **Review:** [`ace-compute-engine-vm-storage.md`](../research/ace-compute-engine-vm-storage.md)

### Question 32 — **A, D** *(Cluster B — VPC Peering Non-Transitivity & Custom Route Exchange)*
- **Why A & D are right:** **VPC Network Peering is strictly non-transitive** (`spoke-a ↔ hub-vpc` and `hub-vpc ↔ spoke-b` never lets `spoke-a` reach `spoke-b`), requiring direct peering, Shared VPC, or NCC (**A**). Meanwhile, dynamic BGP routes learned on `hub-vpc` only propagate to directly peered `spoke-a` when `hub-vpc` sets **`--export-custom-routes`** and `spoke-a` sets **`--import-custom-routes`** (**D**).
- **Why distractors fail:**
  - **B:** Custom route export/import never makes VPC Network Peering transitive across two peering hops.
  - **C:** Auto-mode VPCs cannot even be peered due to overlapping `10.128.0.0/9` CIDRs.
  - **E:** Private Google Access only reaches Google APIs and has nothing to do with hybrid VPN/BGP route exchange.
- **Review:** [`ace-networking-and-ngfw.md`](../research/ace-networking-and-ngfw.md)

### Question 33 — **A** *(Cluster A — OS Login Troubleshooting & Required IAM Roles)*
- **Why A is right:** Enabling **OS Login** (`enable-oslogin=TRUE`) **disables metadata-based SSH keys** on that VM. To SSH with sudo privileges into a VM that has a service account attached, the engineer needs **`roles/compute.osAdminLogin`** AND **`roles/iam.serviceAccountUser`** (`actAs` on the attached service account or project).
- **Why distractors fail:**
  - **B:** OS Login is specifically for **Linux** VMs.
  - **C:** OS Login does not require opening TCP `22` to `0.0.0.0/0` (pair it with IAP `35.235.240.0/20`).
  - **D:** `roles/compute.osLogin` grants *non-sudo* access (sudo requires `osAdminLogin`), and logging into a VM with an attached SA requires `roles/iam.serviceAccountUser`.
- **Review:** [`ace-compute-engine-vm-storage.md`](../research/ace-compute-engine-vm-storage.md)

### Question 34 — **B** *(Cluster A — Hyperdisk ML & Ephemeral Local SSD)*
- **Why B is right:** **`hyperdisk-ml`** is designed specifically for read-only shared ML training/inference weights attached simultaneously to up to **2,500 VMs**. **Local SSD / Titanium SSD** is physically attached ephemeral scratch storage with ultra-low latency (data is lost on stop/restart/crash).
- **Why distractors fail:**
  - **A:** `hyperdisk-balanced` multi-writer supports up to 8 VMs (not 1,500), and `pd-ssd` is network-attached durable storage.
  - **C:** `hyperdisk-throughput` is for sequential analytics, and `hyperdisk-balanced-high-availability` is durable 2-zone HA storage (not ephemeral scratch space).
  - **D:** Filestore Basic HDD cannot feed 1,500 GPU VMs at Hyperdisk ML throughput, and Instant Snapshots are disk rollbacks, not scratch disks.
- **Review:** [`ace-compute-engine-vm-storage.md`](../research/ace-compute-engine-vm-storage.md)

### Question 35 — **D** *(Cluster A — Snapshot Schedules Scope, Retention Flag & CMEK vs. CSEK)*
- **Why D is right:** Snapshot schedules are **regional resource policies** that must be created in the **same region as the source disk** (`us-central1`, even if snapshot storage is `us`), the CLI/Console **always requires `--max-retention-days`**, and scheduled snapshots work with **CMEK** but **not CSEK**.
- **Why distractors fail:**
  - **A:** Snapshot schedules are regional (not global), require `--max-retention-days` in CLI/Console, and do not support CSEK.
  - **B:** Snapshot schedules create **Standard Snapshots** (never Instant Snapshots) and can retain them far longer than 7 days.
  - **C:** The resource policy lives in the **disk's** region (not necessarily the snapshot storage location), and Archive Snapshots do not support Snapshot Schedules.
- **Review:** [`ace-compute-engine-vm-storage.md`](../research/ace-compute-engine-vm-storage.md)

### Question 36 — **D** *(Cluster C — Autoclass Small Objects & Fee Waivers)*
- **Why D is right:** Under **Autoclass**, objects **< 128 KiB** stay in **Standard** and are **excluded from the Autoclass management fee** (you still pay normal Standard storage charges). Larger objects (≥ 128 KiB) automatically cool down (**30d → Nearline → 90d → Coldline → 365d → Archive**), promote back to Standard on read, and have **retrieval and early-deletion fees waived**.
- **Why distractors fail:**
  - **A:** Objects < 128 KiB never transition out of Standard or incur the Autoclass management fee, and Autoclass waives retrieval fees.
  - **B:** Autoclass blocks manual `SetStorageClass` lifecycle rules.
  - **C:** Autoclass skips the *management* fee (not storage charges) for objects < 128 KiB, and follows the 30d/90d/365d progression.
- **Review:** [`ace-storage-and-data-transfer.md`](../research/ace-storage-and-data-transfer.md)

### Question 37 — **A** *(Cluster E — GKE `cos_containerd` Debugging & Immutable Cluster Settings)*
- **Why A is right:** GKE Linux nodes run `cos_containerd`, so node-level container inspection uses **`crictl`** (not `docker`). Additionally, GKE cluster availability type (**zonal vs. regional**), cluster mode (**Standard vs. Autopilot**), and **VPC-native vs. routes-based** networking are **immutable after creation**—changing them requires creating a new cluster and migrating.
- **Why distractors fail:**
  - **B & C:** `cos_containerd` is an immutable Container-Optimized OS without `apt-get`, `kubectl node ps` doesn't exist, and you cannot convert a zonal GKE cluster to regional in place.
  - **D:** GKE uses `containerd`/`crictl` (not `podman`), and Autopilot clusters cannot be converted to Zonal Standard in place.
- **Review:** [`ace-gke-cloud-run-event-driven.md`](../research/ace-gke-cloud-run-event-driven.md)

### Question 38 — **C** *(Cluster D — Organization Policy Hierarchy Evaluation)*
- **Why C is right:** Unlike strictly additive IAM Allow policies, Organization Policies can be overridden or merged by authorized `roles/orgpolicy.policyAdmin` holders: setting **`restoreDefault: true`** ignores the parent policy and reverts to Google's default, while setting **`inheritFromParent: true`** on a legacy list constraint merges with the parent (with deny overriding allow during reconciliation).
- **Why distractors fail:**
  - **A:** Organization Policies *can* be overridden/merged at child nodes (unlike IAM Allow policies).
  - **B:** IAM Deny policies cannot override Organization Policies, and child org policies **replace** (rather than merge) parent policies by default unless `inheritFromParent: true` is set.
  - **D:** `roles/orgpolicy.policyAdmin` (Org-level) manages org policies (not Folder Admin), and `inheritFromParent: true` applies to legacy list constraints (not boolean constraints).
- **Review:** [`ace-org-projects-billing.md`](../research/ace-org-projects-billing.md)

### Question 39 — **D** *(Cluster B — Network Service Tiers & Global vs. Regional Load Balancers)*
- **Why D is right:** **Standard Tier** uses ISP "hot-potato" routing for lower egress cost and supports **regional external LBs and regional static IPs only** (a great fit for `europe-west1`). **Global External Load Balancers** (Application LB and Global Proxy Network LB) and global static external IPs **require Premium Tier**.
- **Why distractors fail:**
  - **A & B:** Global External Proxy Network LBs cannot run on Standard Tier, and Global Access is a feature of regional *Internal* LBs, not external Standard Tier LBs.
  - **C:** Regional External Application LBs fully support Standard Tier.
- **Review:** [`ace-networking-and-ngfw.md`](../research/ace-networking-and-ngfw.md)

### Question 40 — **B, E** *(Cluster B — Firewall SA Limits & Load Balancer Health-Check CIDRs)*
- **Why B & E are right:** VPC firewall rules have a hard, non-increasable limit of **10 target service accounts per rule** (use Cloud NGFW policies with **IAM-governed Secure Tags** or split rules) (**B**). Google Cloud Load Balancer health-check probes originate from **`130.211.0.0/22`** and **`35.191.0.0/16`**, so you must allow ingress on TCP `8080` from those exact CIDRs (**E**).
- **Why distractors fail:**
  - **A:** The 10-target-SA-per-rule limit is a fixed system limit and cannot be raised via Cloud Quotas.
  - **C:** `35.235.240.0/20` is the **IAP TCP Forwarding** range, not the Load Balancer health-check probe range.
  - **D:** Private Google Access does not allow inbound Load Balancer health checks past ingress firewalls.
- **Review:** [`ace-networking-and-ngfw.md`](../research/ace-networking-and-ngfw.md)

### Question 41 — **B** *(Cluster E — Cloud Profiler vs. Cloud Trace)*
- **Why B is right:** **Cloud Profiler** provides continuous, low-overhead production **CPU, heap/memory, allocation, and wall-time flame graphs** pinpointing the exact hot function and line of code inside a service.
- **Why distractors fail:**
  - **A:** **Cloud Trace** measures distributed request *latency* across microservice and RPC hops, not line-level CPU hotspots inside a single service with no downstream calls.
  - **C:** Query Insights diagnoses database SQL queries (Cloud SQL/AlloyDB/Spanner).
  - **D:** Personalized Service Health reports Google Cloud infrastructure outages/maintenance.
- **Review:** [`ace-observability-diagnostics-health.md`](../research/ace-observability-diagnostics-health.md)

### Question 42 — **D** *(Cluster A — Stateful MIGs vs. GKE StatefulSets)*
- **Why D is right:** **Stateful MIGs** preserve persistent disks, IPs, and metadata across autohealing and rolling updates, but **do NOT support horizontal autoscaling**. In Kubernetes/GKE, scaling down or deleting a **StatefulSet does NOT delete its PersistentVolumeClaims (PVCs)** to prevent accidental data loss.
- **Why distractors fail:**
  - **A & C:** Stateful MIGs never support horizontal autoscaling (even with Local SSDs), StatefulSets preserve PVCs on scale-down, and StatefulSets require a **Headless Service** (`clusterIP: None`), not `NodePort`.
  - **B:** Both Stateful MIGs and GKE StatefulSets support rolling updates and autohealing/recreation.
- **Review:** [`ace-compute-engine-vm-storage.md`](../research/ace-compute-engine-vm-storage.md) · [`ace-gke-cloud-run-event-driven.md`](../research/ace-gke-cloud-run-event-driven.md)

### Question 43 — **B** *(Cluster B — Partner Interconnect vs. Cross-Cloud Interconnect)*
- **Why B is right:** **Partner Interconnect** delivers **50 Mbps – 50 Gbps** private connectivity via a supported telecom carrier when you need < 10 Gbps or cannot meet Google at a colocation PoP. **Cross-Cloud Interconnect** provides direct **10/100 Gbps** private links between Google Cloud and **AWS, Azure, OCI, or Alibaba Cloud** without traversing the public internet or hairpinning through on-premises.
- **Why distractors fail:**
  - **A:** Dedicated Interconnect starts at 10 Gbps and requires meeting Google at a colocation PoP; HA VPN traverses the public internet.
  - **C:** Reverses the two products.
  - **D:** VPC Network Peering only connects GCP VPCs.
- **Review:** [`ace-networking-and-ngfw.md`](../research/ace-networking-and-ngfw.md)

### Question 44 — **C** *(Cluster D — Cloud Identity + GCDS + SAML 2.0 SSO)*
- **Why C is right:** **Google Cloud Directory Sync (GCDS)** runs scheduled, **one-way** synchronization of users, groups, and OUs from on-premises Active Directory/LDAP into **Cloud Identity** without ever syncing passwords—paired with a third-party **SAML 2.0 SSO** profile so authentication and MFA remain with AD FS.
- **Why distractors fail:**
  - **A:** Workforce Identity Federation avoids syncing accounts into Cloud Identity (the prompt explicitly wants scheduled AD sync into existing Cloud Identity).
  - **B:** Workload Identity Federation is for non-human workloads, not human AD users.
  - **D:** Manual CSV uploads are not automated scheduled sync, and keeping passwords exclusively in AD FS rules out syncing passwords.
- **Review:** [`ace-iam-identity-service-accounts.md`](../research/ace-iam-identity-service-accounts.md)

### Question 45 — **A** *(Cluster D — Custom IAM Role Permission Support & 300-Role Quotas)*
- **Why A is right:** Every GCP permission has a custom-role support level (`SUPPORTED`, `TESTING`, `NOT_SUPPORTED`, checked via `queryTestablePermissions`)—including any **`NOT_SUPPORTED`** permission causes role creation to fail. Custom IAM roles are capped at a hard limit of **300 per Organization** and **300 per Project** (counted separately).
- **Why distractors fail:**
  - **B & D:** Custom roles accept any `SUPPORTED` permission (not only `ADMIN`), cannot be created at the Folder level, and have separate 300-role caps per Org and per Project.
  - **C:** `NOT_SUPPORTED` permissions cause creation to fail outright (not warn/skip), and the 300-role cap is a fixed limit.
- **Review:** [`ace-iam-identity-service-accounts.md`](../research/ace-iam-identity-service-accounts.md)

### Question 46 — **C, D** *(Cluster C — Unused Static External IPs & Cloud Storage Early Deletion Fees)*
- **Why C & D are right:** **Unused/unattached static external IP addresses incur hourly charges** until released (**C**). In Cloud Storage, **deleting, overwriting, or changing the storage class** of an object in Nearline (30d), **Coldline (90d)**, or Archive (365d) before its minimum storage duration expires triggers a prorated **early deletion fee** for the remaining days (**D**).
- **Why distractors fail:**
  - **A:** Ephemeral external IPs are released when a VM stops and do not bill while stopped (unlike reserved static external IPs).
  - **B:** Object **overwrites** count as replacing/deleting the prior live object and *do* trigger early deletion fees.
  - **E:** Soft Delete preserves deleted objects (and bills storage for them); it does not waive early deletion fees.
- **Review:** [`ace-networking-and-ngfw.md`](../research/ace-networking-and-ngfw.md) · [`ace-storage-and-data-transfer.md`](../research/ace-storage-and-data-transfer.md)

### Question 47 — **A** *(Cluster B — VPC Flow Logs Timing vs. Firewall Rules Logging Protocols)*
- **Why A is right:** **VPC Flow Logs** sample **egress packets *before* egress firewall evaluation** (so denied egress can still appear) and **ingress packets *after* ingress firewall evaluation** (so denied ingress never appears). **Firewall Rules Logging** is connection-based and records **TCP and UDP only** (ignoring ICMP).
- **Why distractors fail:**
  - **B:** Reverses ingress vs. egress timing, and Cloud NGFW firewall logging also records TCP/UDP only.
  - **C:** VPC Flow Logs *do* record denied egress packets, and `sampling = 1.0` captures 100% of sampled flows rather than dropping logs.
  - **D:** Firewall Rules Logging works on Custom VPCs, and VPC Flow Logs are VPC-native (requiring no Ops Agent).
- **Review:** [`ace-observability-diagnostics-health.md`](../research/ace-observability-diagnostics-health.md)

### Question 48 — **D** *(Cluster C — Transfer Appliance vs. Storage Transfer Service)*
- **Why D is right:** **450 TB** over an 80%-saturated 100 Mbps link (~20 Mbps free) would take years online—**Transfer Appliance** (physical offline shipment to Google) meets the 3-week deadline cleanly. For recurring cloud-to-cloud transfers from **Amazon S3** to Cloud Storage with zero self-managed VMs, use **Storage Transfer Service**.
- **Why distractors fail:**
  - **A & C:** Online `gcloud storage cp` or Storage Transfer Service cannot push 450 TB through ~20 Mbps in 3 weeks, and Transfer Appliance is for offline physical transfers (not nightly 500 GB S3 syncs).
  - **B:** Cloud Storage FUSE over VPN is still bottlenecked by the 100 Mbps link, and Cloud Shell is ephemeral and unsuitable for production nightly cron syncs.
- **Review:** [`ace-storage-and-data-transfer.md`](../research/ace-storage-and-data-transfer.md)

### Question 49 — **D** *(Cluster B — Cloud NAT Static Egress Pool & External IP Bypass)*
- **Why D is right:** To provide a fixed allowlist of egress IPs for private VMs, reserve **regional static external IPs** and assign them to Cloud NAT with **`--nat-external-ip-pool`**. Crucially, **VMs that already have external IPs bypass Public Cloud NAT** and continue egressing directly via their own external IPs.
- **Why distractors fail:**
  - **A:** `--auto-allocate-nat-external-ips` assigns dynamic IPs that can change (breaking partner allowlists), and VMs with external IPs bypass Public Cloud NAT.
  - **B:** Private Google Access does not use `--nat-external-ip-pool` or route to third-party internet partners.
  - **C:** Cloud NAT requires **regional** static external IPs (global IPs are for Global LBs and cannot use Standard Tier), and it never overrides an instance's existing external IP.
- **Review:** [`ace-networking-and-ngfw.md`](../research/ace-networking-and-ngfw.md)

### Question 50 — **A** *(Cluster D — `roles/billing.costsManager` Scope & Limitations)*
- **Why A is right:** **`roles/billing.costsManager`** grants least-privilege permission to manage budgets, view costs, and configure **cost** BigQuery exports (Standard/Detailed)—while explicitly preventing project linking, payment-method edits, billing IAM changes, and **Pricing data exports** (which require `roles/billing.admin`).
- **Why distractors fail:**
  - **B:** `roles/billing.viewer` is strictly read-only and cannot create budgets or BigQuery exports.
  - **C:** `roles/billing.user` allows linking projects to a billing account (the opposite of what was requested) and does not manage budgets or exports.
  - **D:** `roles/billing.projectManager` is granted on projects/folders/orgs to link/unlink projects, not on a billing account to manage budgets and exports.
- **Review:** [`ace-org-projects-billing.md`](../research/ace-org-projects-billing.md)

---

## Part 3: Targeted Readiness Worksheet (Weak & Hazy Areas)

Grade your 50 answers cold (no hints!) and track which weak cluster still needs another pass before taking [ace-practice-exam-2.md](./ace-practice-exam-2.md):

| Targeted Cluster | Question Numbers | Your Score | Readiness Target |
| :--- | :--- | :---: | :---: |
| **A. Compute Engine Disks, Accelerators, Spot/MIGs, Backups & SSH** | Q1, Q6, Q13, Q15, Q21, Q26, Q28, Q31, Q33, Q34, Q35, Q42 | ___ / 12 | ≥ 10 / 12 |
| **B. VPC Networking, CIDR, Routing, Hybrid, LBs & Cloud NGFW** | Q2, Q5, Q11, Q16, Q17, Q22, Q25, Q29, Q32, Q39, Q40, Q43, Q47, Q49 | ___ / 14 | ≥ 11 / 14 |
| **C. Cloud Storage, File/HPC Storage & BigQuery Cost/Transfer** | Q3, Q7, Q14, Q24, Q36, Q46, Q48 | ___ / 7 | ≥ 6 / 7 |
| **D. IAM Edge Cases, Federation, Org Policies & Cross-Org Billing** | Q4, Q8, Q9, Q19, Q23, Q27, Q38, Q44, Q45, Q50 | ___ / 10 | ≥ 8 / 10 |
| **E. GKE Node Ops, IaC Tools & Observability/Diagnostics** | Q10, Q12, Q18, Q20, Q30, Q37, Q41 | ___ / 7 | ≥ 6 / 7 |
| **Total** | **Q1–Q50** *(Multi-select: Q6, Q15, Q23, Q32, Q40, Q46)* | **___ / 50** | **≥ 40 / 50 (80%+)** |
