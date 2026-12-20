# Google Cloud Associate Cloud Engineer (ACE) — Full 50-Question Practice Exam

## Exam Simulation Guide

- **Format:** 50 questions (44 single-select, 6 multi-select *"Choose two"*), shuffled across all four blueprint domains just like the live exam.
- **Recommended Timer:** **120 minutes (2 hours)** — ~2.4 minutes per question. Closed-book, no breaks.
- **Domain Blueprint Alignment:**
  - **Section 1 — Setting up a cloud solution environment (20%):** 10 questions
  - **Section 2 — Planning and implementing a cloud solution (30%):** 15 questions
  - **Section 3 — Ensuring the successful operation of a cloud solution (30%):** 15 questions
  - **Section 4 — Configuring access and security (20%):** 10 questions
- **Accuracy & Sourcing:** Every scenario, command flag, IAM role, limit, and distractor rationale is grounded in the reconciled primary-source study docs in [`docs/research/`](../research/) and [ACE-Exam-Guide.md](../../ACE-Exam-Guide.md) (no leaked exam dumps).
- **How to use:** Answer all 50 questions on scratch paper before scrolling down to **Part 2: Answer Key & Explanations**, then tally your domain scores using **Part 3: Domain Scoring Worksheet** at the bottom.

---

## Part 1: Practice Exam Questions (Q1–Q50)

### Question 1
Your team built a multi-step customer-support AI agent using LangGraph. You need to deploy it to production with serverless autoscaling, persistent per-user conversation sessions, long-term memory across weeks, built-in evaluation, and dedicated agent identity with minimal operational overhead. Which Google Cloud compute option should you choose?

- **A.** Compute Engine Managed Instance Group with Spot VMs and Memorystore for Valkey
- **B.** Cloud Run Jobs with Cloud Storage FUSE for session files
- **C.** Agent Runtime on Gemini Enterprise Agent Platform
- **D.** GKE Standard cluster with a StatefulSet and PersistentVolumeClaims

### Question 2
You deployed a new version of a stateless microservice to a GKE Standard cluster with 3 nodes. When you run `kubectl get pods`, four new Pods remain stuck in the `Pending` state. Running `kubectl describe pod` shows `FailedScheduling: 0/3 nodes are available: 3 Insufficient cpu`. Cluster Autoscaler is not enabled. What should you do to resolve this with minimal disruption?

- **A.** Run `kubectl scale deployment <deployment-name> --replicas=1` and wait for CPU usage to drop.
- **B.** Resize the node pool or enable Cluster Autoscaler on the node pool using `gcloud container node-pools` / `gcloud container clusters resize`.
- **C.** Run `kubectl scale nodepool default-pool --replicas=5` to add two worker nodes.
- **D.** Delete and recreate the GKE cluster with larger machine types using `gcloud container clusters create`.

### Question 3
Your security team wants to guarantee that no user—not even a Project Owner—can attach external IP addresses to Compute Engine VMs or deploy resources outside the `us` or `europe` regions across an entire production folder. You also need to delegate management of these guardrails to a central platform security group. What should you do?

- **A.** Create an Organization Policy enforcing `constraints/compute.vmExternalIpAccess` and `constraints/gcp.resourceLocations` on the production folder, and grant the security group `roles/orgpolicy.policyAdmin` at the Organization level.
- **B.** Grant the security group `roles/orgpolicy.policyAdmin` directly on the production folder and enforce both constraints there.
- **C.** Remove `roles/owner` from all project teams and replace it with an IAM allow policy at the folder level that omits external IP permissions.
- **D.** Configure VPC firewall egress deny rules on every project in the production folder.

### Question 4
A contractor group was granted `roles/storage.objectAdmin` at the `Engineering` folder level. Inside that folder sits a sensitive project `payroll-prod` where you must block that contractor group from deleting any Cloud Storage objects, while leaving their read/write permissions intact in all other projects under `Engineering`. You want to follow Google-recommended practices without moving `payroll-prod` out of the folder. What should you do?

- **A.** Run `gcloud projects remove-iam-policy-binding payroll-prod` for the contractor group's `roles/storage.objectAdmin` role.
- **B.** Create a child IAM allow policy on `payroll-prod` granting the contractor group only `roles/storage.objectViewer` to override the folder policy.
- **C.** Create an IAM deny policy attached to `payroll-prod` that denies `storage.objects.delete` for the contractor group.
- **D.** Set an Organization Policy on `payroll-prod` to disable Cloud Storage bucket deletion.

### Question 5
You are deploying a high-throughput transactional PostgreSQL database on Compute Engine using the `n4-standard-16` machine type. The database requires synchronous two-zone high availability (RPO = 0) within `us-central1` and the ability to independently scale provisioned IOPS and throughput without resizing disk capacity. Which block storage option should you configure?

- **A.** Regional Persistent Disk (`pd-ssd`) replicated across `us-central1-a` and `us-central1-b`
- **B.** Local SSD attached in RAID-0 across two zones
- **C.** Google Cloud Hyperdisk Balanced High Availability (`hyperdisk-balanced-high-availability`)
- **D.** Google Cloud Hyperdisk Throughput (`hyperdisk-throughput`) with Asynchronous Replication

### Question 6 *(Choose two)*
Your organization enforces an Organization Policy that forbids external IP addresses on Compute Engine VMs. Administrators must be able to SSH into Linux VMs in `us-central1` without standing up a bastion host, using IAM-managed Linux identities that automatically revoke SSH access when a user leaves the team. Which two configurations should you implement?

- **A.** Enable OS Login (`enable-oslogin=TRUE`) and grant administrators `roles/compute.osLogin` or `roles/compute.osAdminLogin`.
- **B.** Create a VPC firewall ingress rule allowing TCP port `22` from `35.235.240.0/20` and grant administrators `roles/iap.tunnelResourceAccessor`.
- **C.** Store each administrator's SSH public key in project-wide metadata and connect via Cloud NAT.
- **D.** Enable Private Google Access on the subnet and create a VPC firewall ingress rule allowing TCP port `22` from `199.36.153.8/30`.
- **E.** Enable interactive serial console access (`serial-port-enable=TRUE`) on all production VMs as the primary SSH channel.

### Question 7
A developer needs to test a script locally using the privileges of a deployment service account `deployer@my-proj.iam.gserviceaccount.com`. Company policy forbids downloading static service account JSON keys. You want the developer to mint short-lived OAuth 2.0 access tokens (default 1-hour lifetime) via `gcloud ... --impersonate-service-account`. Which IAM role should you grant the developer **on that service account**?

- **A.** `roles/iam.serviceAccountUser`
- **B.** `roles/iam.serviceAccountTokenCreator`
- **C.** `roles/iam.serviceAccountKeyAdmin`
- **D.** `roles/iam.workloadIdentityUser`

### Question 8
A sandbox project runs Compute Engine VMs, GKE nodes, and BigQuery workloads. Finance wants costs automatically halted if monthly spend reaches $500 across the entire project so runaway experiments cannot exceed the cap. What should you configure?

- **A.** Create a standard Cloud Billing budget for $500 on the project; Google Cloud automatically shuts down all billable services at 100%.
- **B.** Create a native Cloud Billing spend cap budget scoped to the entire project across all services.
- **C.** Create a Cloud Billing budget for $500 wired to a Pub/Sub topic that triggers a Cloud Run function (or Cloud Run service) to unlink the billing account from the project (or stop resources) when the threshold is crossed.
- **D.** Enable BigQuery Detailed Billing Export and set a `100%` threshold in Cloud Monitoring.

### Question 9
Your compliance team requires an object storage bucket in the United States that keeps data strictly inside `us-central1` and `us-east1` and guarantees a 15-minute Recovery Point Objective (RPO) SLA for newly written objects across the two regions. How should you create the bucket?

- **A.** Create a Multi-region bucket in `US` with `--rpo=ASYNC_TURBO`.
- **B.** Create a configurable Dual-region bucket with `--location=us --placement=us-central1,us-east1 --rpo=ASYNC_TURBO`.
- **C.** Create two Regional buckets (`us-central1` and `us-east1`) and run `gcloud storage rsync` every 15 minutes from Cloud Scheduler.
- **D.** Create a Regional bucket in `us-central1` and enable Object Versioning and Soft Delete.

### Question 10
Your SRE team wants to run SQL queries joining the last 60 days of `_Default` Cloud Logging entries with customer metadata tables already stored in BigQuery. They want to avoid duplicating log storage into a separate BigQuery export table while minimizing operational effort. What should you do?

- **A.** Create a Log Router sink exporting `_Default` logs to a new BigQuery dataset and set `_Default` retention to 1 day.
- **B.** Upgrade the `_Default` log bucket with Log Analytics (`--enable-analytics`), set retention to 60 days, and create a read-only linked BigQuery dataset (`gcloud logging links create`).
- **C.** Export `_Default` logs to Cloud Storage via a Log Router sink and query them using BigQuery external tables.
- **D.** Query the `_Required` log bucket directly from BigQuery using `INFORMATION_SCHEMA.JOBS`.

### Question 11
Your CI/CD pipeline runs on GitHub Actions outside Google Cloud and needs to deploy container images to Artifact Registry and update Cloud Run services. Security strictly prohibits storing any static service account JSON keys in GitHub Secrets. What should you configure?

- **A.** Configure Workforce Identity Federation at the Organization level with an OIDC provider for GitHub Actions.
- **B.** Configure a project-level Workload Identity Pool and OIDC provider for `https://token.actions.githubusercontent.com` with an `--attribute-condition` restricting your repository, and grant `roles/iam.workloadIdentityUser` on the deployer service account.
- **C.** Create a Cloud Identity user account for GitHub Actions and sync it via Google Cloud Directory Sync (GCDS).
- **D.** Download a service account JSON key, encrypt it with Cloud KMS, and decrypt it inside the GitHub runner at runtime.

### Question 12
Your company operates under a single GCP Organization with three projects: `network-host`, `app-a`, and `app-b`. The central networking team must retain exclusive control over all VPC subnets, routes, and firewall rules, while developers in `app-a` and `app-b` deploy VMs and GKE clusters into designated subnets without needing permission to modify VPC routing or firewalls. Both applications must communicate privately over RFC 1918 IPs with minimal administrative overhead. What should you configure?

- **A.** Create separate VPCs in `app-a` and `app-b`, connect both to `network-host` via VPC Network Peering, and rely on transitive peering between `app-a` and `app-b`.
- **B.** Enable Shared VPC with `network-host` as the Host project and `app-a`/`app-b` as Service projects, and grant service-project users/SAs `roles/compute.networkUser` on the appropriate subnets.
- **C.** Connect the three projects using HA VPN tunnels over the public internet.
- **D.** Create Auto-mode VPCs in all three projects and link them with VPC Network Peering.

### Question 13
You deployed revision `api-00001-abc` of a Cloud Run service, then ran a canary rollout splitting traffic `90%` to `api-00001-abc` and `10%` to `api-00002-def`. The next day, you deploy `api-00003-ghi` via `gcloud run deploy` without traffic flags, but `api-00003-ghi` receives `0%` of live traffic. Why did this happen, and how should you route `100%` of traffic to the latest revision going forward?

- **A.** Cloud Run defaults to `--no-traffic` on all deployments; redeploy with `--traffic=100`.
- **B.** Traffic splits are sticky once pinned to specific revisions; run `gcloud run services update-traffic api --region=REGION --to-latest`.
- **C.** Cloud Run only routes traffic to a new revision after memory utilization crosses 60%; lower the memory limit.
- **D.** Cloud Run functions (2nd gen) do not support traffic updates after a split; delete and recreate the service.

### Question 14
Finance needs to attribute monthly Google Cloud costs down to individual Compute Engine VMs, Persistent Disks, and GKE namespaces in BigQuery. They also want as much retroactive billing history backfilled as Google Cloud natively supports when enabling the export today. What should you configure?

- **A.** Enable **Standard usage cost** export to a **regional** BigQuery dataset in `us-central1`.
- **B.** Enable **Detailed usage cost** export to a **multi-region (`US` or `EU`)** BigQuery dataset (and enable GKE cost allocation on GKE clusters).
- **C.** Enable **Pricing data** export to a multi-region BigQuery dataset so previous months of usage are backfilled automatically.
- **D.** Grant Finance `roles/billing.viewer` on the billing account and export invoices manually as CSVs.

### Question 15 *(Choose two)*
An application running inside a GKE Standard cluster (`my-cluster`, project `my-proj`) needs to read objects from a Cloud Storage bucket using a dedicated Google Cloud service account (`app-gsa@my-proj.iam.gserviceaccount.com`) without mounting static JSON keys as Kubernetes Secrets. You have already enabled `--workload-pool=my-proj.svc.id.goog` on the cluster and `--workload-metadata=GKE_METADATA` on its node pool, and granted `app-gsa` `roles/storage.objectViewer` on the bucket. Which two remaining steps are required to bind Kubernetes ServiceAccount `app-ksa` in namespace `prod` to `app-gsa`?

- **A.** Grant `roles/iam.workloadIdentityUser` on `app-gsa@my-proj.iam.gserviceaccount.com` to `serviceAccount:my-proj.svc.id.goog[prod/app-ksa]`.
- **B.** Annotate the Kubernetes ServiceAccount `app-ksa` in namespace `prod` with `iam.gke.io/gcp-service-account=app-gsa@my-proj.iam.gserviceaccount.com`.
- **C.** Grant `roles/iam.serviceAccountKeyAdmin` on `app-gsa` to the GKE node service account.
- **D.** Add `--scopes=storage-ro` to the existing node pool using `gcloud container node-pools update`.
- **E.** Create a Kubernetes `Secret` of type `Opaque` containing `app-gsa`'s email address and mount it at `/var/run/secrets/gcp`.

### Question 16
You are architecting a global financial ledger that requires full SQL with ACID transactions, strong external consistency across continents, horizontal write and read scaling to hundreds of terabytes, and up to a 99.999% availability SLA. Which database service should you choose?

- **A.** Cloud SQL Enterprise Plus with cross-region read replicas
- **B.** AlloyDB for PostgreSQL with cross-region secondary clusters
- **C.** Cloud Spanner with a multi-region instance configuration
- **D.** BigQuery with a multi-region `US` dataset

### Question 17
A production subnet `prod-us-central` (`10.20.0.0/24`) in a custom-mode VPC is running out of IPv4 addresses. It hosts VMs and a GKE cluster with Master Authorized Networks enabled. You need to quadruple the available IPv4 space with zero downtime. What should you do?

- **A.** Run `gcloud compute networks subnets expand-ip-range prod-us-central --region=us-central1 --prefix-length=22` and add the expanded CIDR to the GKE cluster's master authorized networks.
- **B.** Run `gcloud compute networks subnets expand-ip-range prod-us-central --region=us-central1 --prefix-length=26`.
- **C.** Create a new `/22` subnet, migrate all VMs and GKE nodes to it, and delete `prod-us-central`, because GCP subnets cannot be resized in place.
- **D.** Convert the custom-mode VPC back to auto mode so GCP automatically assigns a larger `/20` range.

### Question 18
You need to create a custom IAM role that will be assigned to teams working across three different projects located inside the `Finance` folder. You also want to temporarily suspend all bindings of this custom role during an audit without deleting it. Which approach aligns with GCP IAM rules?

- **A.** Create the custom role directly at the `Finance` folder level and delete it during the audit, then undelete it within 30 days.
- **B.** Create the custom role at the **Organization** level (since custom roles cannot be defined at the Folder level), and set `--stage=DISABLED` during the audit to inactivate all bindings without deleting the role.
- **C.** Create the custom role at the `Finance` folder level and set `--stage=DEPRECATED` to immediately block all bindings during the audit.
- **D.** Create a custom role in one project and share it with the other two projects via a folder IAM allow policy.

### Question 19 *(Choose two)*
An engineer needs to link an existing project `analytics-dev` to an existing Cloud Billing account `01A2B3-C4D5E6-F7G8H9`. Following the principle of least privilege (without granting `roles/billing.admin` or `roles/owner`), which two roles must the engineer hold?

- **A.** `roles/billing.projectManager` on project `analytics-dev` (or its ancestor Folder/Org)
- **B.** `roles/billing.user` on billing account `01A2B3-C4D5E6-F7G8H9` (or the Organization)
- **C.** `roles/billing.creator` on the Organization
- **D.** `roles/billing.costsManager` on billing account `01A2B3-C4D5E6-F7G8H9`
- **E.** `roles/resourcemanager.projectCreator` on project `analytics-dev`

### Question 20
Your security team is migrating away from legacy VPC firewall rules because developers with Compute Instance Admin can modify VM network tags to bypass firewall controls. You want firewall targeting governed strictly by IAM permissions (`Tag Admin` / `Tag User`), applied across all regions of a VPC, while supporting per-vNIC binding on multi-NIC VMs. What should you deploy?

- **A.** Classic VPC firewall rules using `--target-secure-tags` and `--src-secure-tags`.
- **B.** A Cloud NGFW **Global Network Firewall Policy** associated with the VPC, using IAM-governed **secure Tags** (`--target-secure-tags`, `--src-secure-tags`).
- **C.** Classic VPC firewall rules using `--target-service-accounts` with 25 target service accounts in a single rule.
- **D.** A Cloud NGFW Global Network Firewall Policy using legacy `--target-tags` (network tags).

### Question 21
A team enabled **Autoclass** (terminal class `ARCHIVE`) on a Cloud Storage bucket to automate tiering for unpredictable access patterns. Now they want to add an Object Lifecycle Management rule that transitions objects older than 15 days to Nearline and deletes objects older than 7 years. They also complain that a high-churn staging bucket has unexpected storage bills even though nightly scripts delete all files immediately after processing. Which statement accurately addresses both issues?

- **A.** Autoclass blocks Lifecycle `SetStorageClass` / `matchesStorageClass` rules (only `Delete` rules are allowed); on the staging bucket, **Soft Delete** is enabled by default for 7 days and bills for deleted objects, so disable Soft Delete (`--clear-soft-delete`) on the staging bucket.
- **B.** Autoclass allows `SetStorageClass` rules to run alongside it; on the staging bucket, Archive retrieval fees are causing the charges.
- **C.** Autoclass waives storage charges on objects under 128 KiB; on the staging bucket, disable Uniform Bucket-Level Access to stop delete charges.
- **D.** Autoclass cannot be combined with any Lifecycle rules including `Delete`; on the staging bucket, enable Bucket Lock to purge deleted objects faster.

### Question 22
A media and AI engineering team needs two distinct shared file storage solutions on GCP:
1. A shared **SMB 3.0** file share with instant space-efficient snapshots and cross-region replication for Windows application servers.
2. A **POSIX-compliant parallel file system** delivering multi-TB/s throughput directly to a large GPU training cluster without starving accelerators.

Which pair of services should you select?

- **A.** Filestore Enterprise for #1; Cloud Storage FUSE for #2
- **B.** Google Cloud NetApp Volumes for #1; Google Cloud Managed Lustre for #2
- **C.** Cloud Storage FUSE for #1; Filestore Regional for #2
- **D.** Google Cloud Managed Lustre for #1; Google Cloud NetApp Volumes for #2

### Question 23
You are creating a new Compute Engine VM in a recently created GCP Organization (created after May 2024) that needs read-only access to a single BigQuery dataset. Which service account and access-scope configuration follows Google Cloud best practices?

- **A.** Attach the Compute Engine default service account and rely on its automatic `roles/editor` project grant.
- **B.** Create a dedicated user-managed service account, grant it `roles/bigquery.dataViewer` on the dataset, and attach it to the VM with `--scopes=cloud-platform`.
- **C.** Attach a dedicated user-managed service account with `roles/owner` and restrict access using legacy `--scopes=bigquery-readonly` only.
- **D.** Do not attach any service account to the VM; embed a downloaded JSON key inside the VM startup script.

### Question 24
A startup founder signs up for a new Google Cloud Free Trial using a personal Gmail address and does not own a verified DNS domain or Cloud Identity / Google Workspace tenant, yet wants to organize projects into folders and test Organization Policies. What is true about their organization setup?

- **A.** They cannot use Folders or Organization Policies until they purchase Google Workspace and verify a custom domain.
- **B.** Google Cloud automatically provisions a domainless **Standalone Organization** for eligible new Free Trial accounts, enabling Folders, org-level IAM, and Organization Policies without Cloud Identity or a DNS domain.
- **C.** They can create Folders directly under a Billing Account without an Organization resource.
- **D.** They must create a Workforce Identity Pool first to unlock Organization creation.

### Question 25
A platform engineering team is already standardized on Kubernetes and GitOps (Argo CD / Config Sync) on GKE. They want developers to declare both Kubernetes Deployments and their backing GCP resources (Cloud SQL instances, Pub/Sub topics, IAM bindings) as Kubernetes YAML manifests with continuous drift reconciliation. Which tool best fits this requirement?

- **A.** Helm
- **B.** Cloud Foundation Fabric FAST
- **C.** Config Connector (or Config Controller)
- **D.** Cloud Deployment Manager

### Question 26
You need to stop a production **streaming** Apache Beam pipeline running on Dataflow to deploy an updated pipeline binary. You must ensure that all in-flight records currently buffered in windows are processed and written to BigQuery before the job terminates, with zero data loss. Which command should you run?

- **A.** `gcloud dataflow jobs cancel JOB_ID --region=us-central1`
- **B.** `gcloud dataflow jobs drain JOB_ID --region=us-central1`
- **C.** `gcloud dataflow jobs stop JOB_ID --region=us-central1 --graceful`
- **D.** `gcloud compute instance-groups managed delete` on the Dataflow worker MIG

### Question 27
An external partner who does **not** have a Google account needs temporary read-only access to download a single sensitive report (`gs://reports-prod/q4.pdf`) for 6 hours. Your organization enforces `constraints/iam.disableServiceAccountKeyCreation`, so you cannot use a private JSON key file. What should you do?

- **A.** Grant `allUsers` `roles/storage.objectViewer` on `gs://reports-prod` for 6 hours using an IAM Condition.
- **B.** Generate a V4 Signed URL valid for 6 hours using `gcloud storage sign-url gs://reports-prod/q4.pdf --duration=6h --http-verb=GET --impersonate-service-account=SA_EMAIL` (up to 12 hours max with keyless impersonation).
- **C.** Generate a V4 Signed URL valid for 7 days using `--impersonate-service-account=SA_EMAIL`, since keyless impersonation supports up to 7 days.
- **D.** Disable Uniform Bucket-Level Access and add an object ACL granting `READER` to the partner's IP address.

### Question 28
You are deploying two external-facing workloads on Google Cloud:
1. A single-region **UDP** gaming server in `us-central1` where backend VMs must see the exact original client IP address without proxy termination.
2. A global public **HTTPS** web storefront serving users across North America, Europe, and Asia from a single anycast IP address with Cloud CDN and Cloud Armor.

Which Load Balancers and Network Service Tiers should you select?

- **A.** Workload #1: Regional External **Passthrough Network Load Balancer** (Standard or Premium tier). Workload #2: Global External **Application Load Balancer** (**Premium Tier** required).
- **B.** Workload #1: Global External **Proxy Network Load Balancer** (Standard Tier). Workload #2: Global External **Application Load Balancer** (Standard Tier).
- **C.** Workload #1: Regional External **Application Load Balancer**. Workload #2: Global External **Passthrough Network Load Balancer**.
- **D.** Workload #1: Internal **Passthrough Network Load Balancer** with Global Access. Workload #2: Regional External **Application Load Balancer** (Premium Tier).

### Question 29
Your security auditor asks two questions:
1. *"Which Compute Engine instances and IAM bindings existed in our organization 20 days ago?"*
2. *"Can we maintain a 2-year historical archive of all resource configurations and receive real-time alerts whenever a new Cloud Storage bucket is created?"*

Which GCP service and configuration satisfies both requirements?

- **A.** Query **Cloud Asset Inventory** (which retains 35 days of history natively) for #1; configure Cloud Asset Inventory **exports to BigQuery/Cloud Storage** (for 2-year retention) and **Pub/Sub feeds** (for real-time change notifications) for #2.
- **B.** Query Cloud Monitoring Metrics Scope for #1 and enable VPC Flow Logs for #2.
- **C.** Query Cloud Asset Inventory for the full 2-year history natively without exports, and poll `gcloud compute instances list` every minute for #2.
- **D.** Query `_Default` Cloud Logging bucket for #1 (400-day default retention) and Cloud Trace for #2.

### Question 30
Your ops team manages 40 Linux Compute Engine VMs across three projects. They notice two gaps:
1. Cloud Monitoring shows VM CPU utilization, but **guest OS memory usage and disk space** metrics are missing.
2. They want an alert to fire if a specific application error string occurs **more than 15 times in 5 minutes** across all three projects.

What should you configure?

- **A.** Install the legacy `stackdriver-agent` on all VMs for #1, and create a **log-based alerting policy** in each project for #2.
- **B.** Install the **Ops Agent** on all VMs for #1; create a **log-based counter metric** plus a **metric-based alerting policy** inside a central **Metrics Scope** covering all three projects for #2.
- **C.** Enable VPC Flow Logs on the subnet for #1; create a single **log-based alerting policy** on the central Metrics Scope for #2.
- **D.** Enable Cloud Profiler on the VMs for #1; query `_Required` logs every 5 minutes via Cloud Scheduler for #2.

### Question 31
Your enterprise is migrating an existing on-premises event-streaming platform built on **Apache Kafka** to Google Cloud. Downstream microservices rely heavily on standard Kafka client libraries, Kafka Connect connectors, and explicit consumer-group offset replay across partitioned commit logs. You want Google to patch and operate the brokers while minimizing application code rewrites. Which service should you choose?

- **A.** Cloud Pub/Sub with Pull subscriptions
- **B.** Eventarc Standard
- **C.** Google Cloud Managed Service for Apache Kafka
- **D.** Cloud Tasks

### Question 32
You created a new GKE Standard cluster in an organization created in 2025 with a dedicated custom node service account (`gke-node-sa@app-proj.iam.gserviceaccount.com`). When you deploy a Pod referencing an image in Artifact Registry (`us-central1-docker.pkg.dev/shared-reg/apps/web:v1`), the Pod fails with `ImagePullBackOff` / `403 Forbidden`. Additionally, a new engineer gets an authentication plugin error when running `kubectl get pods` locally. What are the two root causes?

- **A.** The GKE Pod's Kubernetes ServiceAccount is missing `roles/artifactregistry.reader`, and the engineer needs `docker login`.
- **B.** The node service account `gke-node-sa` is missing `roles/artifactregistry.reader` on the Artifact Registry repository (or project), and the engineer needs `gke-gcloud-auth-plugin` installed alongside `kubectl` + `gcloud container clusters get-credentials`.
- **C.** The GKE cluster must be recreated as Autopilot to pull from another project, and the engineer needs `roles/owner`.
- **D.** Artifact Registry requires public `allUsers` access for cross-project GKE pulls, and the engineer needs `--internal-ip`.

### Question 33
A developer has `roles/compute.instanceAdmin.v1` on a project and tries to create a new Compute Engine VM attached to an existing service account `batch-sa@my-proj.iam.gserviceaccount.com`. The command fails with a permission denied error on `iam.serviceAccounts.actAs`. Which least-privilege role should you grant the developer, and where?

- **A.** Grant `roles/iam.serviceAccountTokenCreator` on the project.
- **B.** Grant `roles/iam.serviceAccountUser` directly **on** `batch-sa@my-proj.iam.gserviceaccount.com`.
- **C.** Grant `roles/iam.serviceAccountAdmin` on the project.
- **D.** Grant `roles/editor` on `batch-sa@my-proj.iam.gserviceaccount.com`.

### Question 34
While launching a large GKE cluster in `us-central1`, deployment fails because your project hit its regional `CPUS` quota limit. Simultaneously, an architect asks to increase the maximum nesting depth of Resource Manager folders from 10 levels to 15 levels. Which statement is true?

- **A.** Both can be raised by a user with `roles/servicemanagement.quotaAdmin` via Cloud Quotas.
- **B.** The regional `CPUS` limit is a **quota** that can be requested for increase (via Cloud Quotas with `roles/servicemanagement.quotaAdmin`), whereas the 10-level folder nesting cap is a fixed **system limit** that cannot be increased.
- **C.** Neither can be increased; you must create a second billing account to double regional CPU quotas.
- **D.** `roles/servicemanagement.quotaViewer` is sufficient to request both quota increases.

### Question 35
Your ML team is planning two compute workloads:
1. Fine-tuning a custom PyTorch model containing custom CUDA kernels and frequent control-flow branching on an `a3-highgpu-1g` Compute Engine VM.
2. Training a massive Transformer model dominated by large XLA matrix multiplications with huge batch sizes over several weeks using no custom ops in the main training loop.

Which accelerator choices and GCE launch configuration are correct?

- **A.** Use **GPUs** for #1 (`--machine-type=a3-highgpu-1g` with `--maintenance-policy=TERMINATE`, and **do not** pass `--accelerator` because GPUs are pre-attached on A3); use **Cloud TPUs** for #2 (also with `--maintenance-policy=TERMINATE`).
- **B.** Use **GPUs** for #1 (`--machine-type=a3-highgpu-1g --accelerator=type=nvidia-h100-80gb,count=1 --maintenance-policy=MIGRATE`); use **Cloud TPUs** for #2.
- **C.** Use **Cloud TPUs** for #1 (because custom CUDA ops compile natively to MXUs) and **GPUs** for #2.
- **D.** Use **GPUs** for both with `--maintenance-policy=MIGRATE` so neither training job interrupts during host maintenance.

### Question 36
An operations engineer needs three Compute Engine backup/cloning mechanisms:
1. Automated nightly single-disk disaster-recovery backups retained for 14 days that survive source disk deletion.
2. A fast, in-place rollback point taken right before a risky schema patch on a disk (accepting that it does not protect against disk deletion or zonal outages).
3. A crash-consistent point-in-time clone of an existing VM along with all 3 of its attached disks, labels, and metadata.

Which trio matches requirements #1, #2, and #3?

- **A.** #1 Archive Snapshot + Snapshot Schedule; #2 Standard Snapshot; #3 Custom Image
- **B.** #1 **Standard Snapshot + Snapshot Schedule** (`--max-retention-days=14`); #2 **Instant Snapshot**; #3 **Machine Image**
- **C.** #1 Instant Snapshot + Snapshot Schedule; #2 Archive Snapshot; #3 Instance Template
- **D.** #1 Custom Image + Snapshot Schedule; #2 Machine Image; #3 Regional Persistent Disk

### Question 37
A VPC has two custom static routes:
- Route 1: destination `10.50.0.0/16`, priority `100`, next hop `gw-a`
- Route 2: destination `10.50.4.0/24`, priority `1000`, next hop `gw-b`

In the same VPC, private VMs (no external IPs) need to download OS patches from third-party public Ubuntu repositories on the internet, while still blocking unsolicited inbound internet connections. Where will traffic destined for `10.50.4.25` be routed, and what enables outbound OS patching?

- **A.** Routed to `gw-a` (lower priority wins first); enable **Private Google Access** for Ubuntu repos.
- **B.** Routed to `gw-b` (**Longest Prefix Match** `/24` beats `/16` before priority is compared); configure **Cloud NAT** (Public NAT on a regional Cloud Router) for third-party internet egress.
- **C.** Routed via ECMP across `gw-a` and `gw-b`; assign ephemeral external IPs to the VMs.
- **D.** Routed to `gw-b`; enable **Private Google Access** on the subnet for third-party Ubuntu repos.

### Question 38
Your enterprise is connecting its on-premises data center to Google Cloud via a 10 Gbps **Dedicated Interconnect** link. Security compliance requires all traffic traversing the physical interconnect circuit to be **encrypted in transit**. What should you do?

- **A.** Do nothing; Dedicated Interconnect encrypts all traffic with IPsec by default.
- **B.** Layer **HA VPN over Cloud Interconnect** (L3 IPsec) or enable **MACsec** (L2 encryption on supported Dedicated Interconnect links).
- **C.** Enable Private Google Access on the VPC subnet to encrypt Interconnect traffic.
- **D.** Replace Dedicated Interconnect with VPC Network Peering to the on-premises router.

### Question 39
Your company uses Microsoft Entra ID for 10,000 employees and contractors. Leadership wants those human users to sign in to the Google Cloud Console and `gcloud` using their existing Entra ID credentials **without syncing user accounts into Cloud Identity** and without purchasing Google Workspace licenses. Which service should you configure?

- **A.** Workload Identity Federation (project-level pool)
- **B.** Google Cloud Directory Sync (GCDS)
- **C.** **Workforce Identity Federation** (organization-level pool with an OIDC or SAML 2.0 provider)
- **D.** Cloud Identity manual CSV import with SAML SSO

### Question 40
A data analyst needs to check how many bytes an ad-hoc BigQuery SQL query will scan before running it, at **$0 query cost**. Separately, you need to load 500 GB of nightly Parquet files from Cloud Storage into BigQuery as cheaply as possible, and audit all BigQuery jobs executed in the `US` multi-region over the last 7 days via SQL. Which combination is correct?

- **A.** Add `LIMIT 10` to estimate bytes for free; stream rows via the Storage Write API for free; query `INFORMATION_SCHEMA.JOBS_BY_PROJECT` without a region qualifier.
- **B.** Run `bq query --dry_run` to estimate scanned bytes at $0; use `bq load --source_format=PARQUET` (batch loads from GCS are free); query `` `region-us.INFORMATION_SCHEMA.JOBS_BY_PROJECT` ``.
- **C.** Run `bq query --maximum_bytes_billed=0` to estimate bytes; use Dataflow streaming to avoid load fees; query `region-global.INFORMATION_SCHEMA.JOBS`.
- **D.** Run `bq show -j` before executing the query; convert Parquet to CSV before loading; query `_Required` audit logs.

### Question 41
You need to build an event-driven workflow where object uploads in a Cloud Storage bucket in **Project A** trigger a private Cloud Run service in **Project B**. Which two options are valid (and why does **Eventarc Standard** alone not work)?

- **A.** Eventarc Standard does not support cross-project delivery for Google sources; use **Eventarc Advanced** (Bus + enrollments) OR **Cloud Storage Pub/Sub notifications → Pub/Sub topic → authenticated Push subscription** (granting `roles/run.invoker` to the push SA).
- **B.** Eventarc Standard natively supports cross-project triggers with zero extra setup; simply pass `--destination-run-project=project-b`.
- **C.** Configure Cloud Storage notifications directly in the Google Cloud Console UI to invoke Project B's Cloud Run service over HTTP without Pub/Sub.
- **D.** Deploy a cron job in Project B that polls `gcloud storage ls` every second.

### Question 42
After six months of rapid prototyping, an audit reveals that developers hold `roles/editor` across several projects and have accumulated unused permissions. You want to identify unused permissions based on the last ~90 days of actual activity and migrate teams to Google-managed least-privilege roles without manually maintaining custom permission lists. What should you do?

- **A.** Review **Active Assist IAM Recommender** (`google.iam.policy.Recommender`) insights and replace `roles/editor` with the recommended **Predefined roles** assigned to Google Groups.
- **B.** Replace `roles/editor` with `roles/owner` on specific resources so permissions narrow automatically.
- **C.** Create one Custom IAM role per individual developer so Google automatically updates each role when new GCP APIs launch.
- **D.** Run `gcloud asset search-all-resources` to automatically strip unused permissions from `roles/editor`.

### Question 43 *(Choose two)*
Security asks you to investigate two audit/network logging issues in a production project:
1. An auditor with `roles/logging.viewer` can see Admin Activity and Policy Denied audit logs, but **cannot see Data Access audit logs** even after Data Access logging was enabled on Cloud Storage.
2. You enabled **Firewall Rules Logging** on existing VPC firewall rules, yet dropped inbound traffic hitting Google's default implied deny ingress rule does not appear in Cloud Logging (and neither does it appear in VPC Flow Logs).

Which two fixes resolve these issues?

- **A.** Grant the auditor **`roles/logging.privateLogViewer`** so they can read Data Access audit logs.
- **B.** Create an **explicit low-priority deny ingress rule** (e.g., priority `65534`) with Firewall Rules Logging enabled, because Firewall Rules Logging cannot log implied rules and VPC Flow Logs sample ingress *after* firewall evaluation.
- **C.** Move Data Access audit logs into the `_Required` log bucket, since `roles/logging.viewer` reads `_Required`.
- **D.** Enable `DATA_READ` logging on BigQuery, because BigQuery Data Access audit logs are disabled by default.
- **E.** Increase the VPC Flow Logs sampling rate to `1.0` so denied ingress packets are captured before firewall evaluation.

### Question 44
A developer accidentally deleted a production project (`fin-core-prod-99`) 4 days ago, and also asks if they can immediately create a brand-new project reusing the exact same Project ID `fin-core-prod-99`. You also want to prevent accidental deletion of critical projects in the future. What should you do?

- **A.** Create a new project with Project ID `fin-core-prod-99`, since deleted Project IDs become reusable after 24 hours.
- **B.** Run `gcloud projects undelete fin-core-prod-99` (projects remain recoverable during the **30-day soft-delete** window, and Project IDs are never reusable even after permanent deletion), and apply a **project lien** (`resourcemanager.projects.delete`) to protect critical projects.
- **C.** Contact Google Support to change the Project Number of another project to match `fin-core-prod-99`.
- **D.** Rename another project's Display Name to `fin-core-prod-99`, which also updates its Project ID.

### Question 45
Your platform engineering team wants to give application developers a visual, AI-assisted canvas inside the Google Cloud Console to assemble standardized, governance-approved "golden pattern" application templates that automatically compile to **Terraform**, deploy through **Infrastructure Manager**, and register components into **App Hub** for unified operations. Which service should you use?

- **A.** Google Antigravity
- **B.** Gemini CLI
- **C.** **Application Design Center**
- **D.** Cloud Workstations

### Question 46
Your SRE team operates dozens of Cloud SQL, AlloyDB, Spanner, and Firestore databases across 12 projects, plus microservices on Cloud Run. They want:
1. A single AI-assisted dashboard to check database fleet health, backup gaps, and NIST 800-53 compliance across all 12 projects.
2. A tool to find which microservice hop is adding 800 ms of latency to checkout requests.
3. A tool to identify missing indexes on a slow Cloud SQL PostgreSQL database.

Which trio of tools matches requirements #1, #2, and #3?

- **A.** #1 **Database Center**; #2 **Cloud Trace**; #3 **Query Insights & Index Advisor**
- **B.** #1 Cloud Profiler; #2 Personalized Service Health; #3 Cloud Asset Inventory
- **C.** #1 BigQuery Studio; #2 Cloud Profiler; #3 Active Assist Idle VM Recommender
- **D.** #1 Cloud Hub; #2 VPC Flow Logs; #3 Managed Service for Prometheus

### Question 47 *(Choose two)*
An enterprise has multiple legacy workloads running on **AWS** and **on-premises** that currently authenticate to Google Cloud APIs using static service account JSON keys. The CISO mandates eliminating all static keys and blocking anyone from creating new service account keys across the entire GCP Organization. Which two actions should you take?

- **A.** Enforce the Organization Policy **`constraints/iam.disableServiceAccountKeyCreation`** at the Organization level.
- **B.** Migrate the AWS and on-premises workloads to **Workload Identity Federation** (AWS / OIDC / SAML workload identity pools) to exchange external credentials for short-lived Google Cloud tokens.
- **C.** Migrate the AWS and on-premises workloads to **Workforce Identity Federation** at the Organization level.
- **D.** Enforce `constraints/iam.automaticIamGrantsForDefaultServiceAccounts`, which automatically deletes all existing static JSON keys.
- **E.** Rotate the static JSON keys every 30 days using a cron script stored on a Compute Engine VM.

### Question 48
You try to disable the Compute Engine API (`compute.googleapis.com`) in a retired project using `gcloud services disable compute.googleapis.com`, but the command fails because Kubernetes Engine (`container.googleapis.com`) depends on it. Which IAM role is required to enable/disable APIs, and how do you disable both services cleanly in one CLI command?

- **A.** `roles/serviceusage.serviceUsageAdmin`; run `gcloud services disable compute.googleapis.com --force`.
- **B.** `roles/servicemanagement.quotaAdmin`; run `gcloud services disable compute.googleapis.com --cascade`.
- **C.** `roles/resourcemanager.projectIamAdmin`; run `gcloud projects unlink-api compute.googleapis.com`.
- **D.** `roles/viewer`; run `gcloud services disable compute.googleapis.com --async`.

### Question 49 *(Choose two)*
You are deploying a stateless, fault-tolerant nightly video-transcoding fleet on Compute Engine that can safely resume interrupted jobs from a Cloud Storage checkpoint. Each worker needs an unusual ratio of **4 vCPUs and 20 GiB RAM** to avoid paying for unused memory, must scale automatically across multiple zones in `us-central1`, and should minimize compute cost as aggressively as possible. Which two configurations should you include in your Regional Instance Template and Regional MIG?

- **A.** Use a **Custom Machine Type** on an `N2` or `E2` series (e.g., `n2-custom-4-20480`) to match the exact vCPU/RAM ratio.
- **B.** Configure **Spot VMs** (`--provisioning-model=SPOT`) for up to ~91% discount with no 24-hour runtime cap.
- **C.** Convert the MIG into a **Stateful MIG** so horizontal autoscaling preserves instance RAM across preemptions.
- **D.** Set `--maintenance-policy=MIGRATE` on the Spot VMs so Google live-migrates them during preemption.
- **E.** Create an Unmanaged Instance Group so GCP automatically autoscales Spot capacity.

### Question 50
You configure a **regional** GKE Standard cluster spanning 3 zones in `us-central1` with a single node pool using `--enable-autoscaling --min-nodes=1 --max-nodes=5`. Inside the cluster, an engineer asks to run both **Horizontal Pod Autoscaler (HPA)** and **Vertical Pod Autoscaler (VPA)** in `Auto` mode targeting CPU on the same Deployment simultaneously. What is the maximum total number of nodes that pool can scale to, and what is wrong with the engineer's HPA + VPA plan?

- **A.** Maximum **5** total nodes; HPA and VPA work seamlessly together on CPU in `Auto` mode.
- **B.** Maximum **15** total nodes (`--max-nodes` is **per zone**; use `--total-max-nodes` for cluster-wide bounds); standard HPA and VPA **must not both target CPU/memory simultaneously** because they conflict (use VPA `Off`, pair VPA with HPA on custom/external metrics, or use Multidimensional Pod Autoscaling).
- **C.** Maximum **15** total nodes; VPA is not supported on GKE Standard clusters.
- **D.** Maximum **5** total nodes; you should enable Compute Engine MIG autoscaling on the node pool instead of Cluster Autoscaler.

---

## Part 2: Answer Key & Explanations (Q1–Q50)

### Question 1 — **C** *(Section 2.1 — Compute Selection)*
- **Why C is right:** **Agent Runtime on Gemini Enterprise Agent Platform** *(formerly Vertex AI Agent Engine)* is Google Cloud's serverless managed runtime specifically designed for deploying and scaling production AI agents (ADK, LangGraph, LangChain, LlamaIndex) with built-in **Sessions**, **Memory Bank**, **Evaluation Service**, and **IAM Agent Identity**.
- **Why distractors fail:**
  - **A & D:** Heavy operational overhead (VMs or Kubernetes clusters) and you would have to build session/memory/evaluation plumbing yourself.
  - **B:** Cloud Run Jobs are run-to-completion batch tasks, and Cloud Storage FUSE is non-POSIX and ill-suited as a concurrent session store.
- **Review:** [`ace-compute-engine-vm-storage.md`](../research/ace-compute-engine-vm-storage.md) · [`ace-iac-ai-tooling-dev-platforms.md`](../research/ace-iac-ai-tooling-dev-platforms.md)

### Question 2 — **B** *(Section 3.1 — GKE Operations & `gcloud` vs. `kubectl`)*
- **Why B is right:** `Insufficient cpu` means existing nodes cannot schedule the Pods' CPU requests. Resizing a GKE node pool or enabling Cluster Autoscaler is a **GCP infrastructure** operation performed with **`gcloud container`**—not `kubectl`.
- **Why distractors fail:**
  - **A:** Scaling the Deployment *down* to 1 replica avoids scheduling the needed workload instead of solving the capacity shortage.
  - **C:** `kubectl scale nodepool` does not exist; `kubectl` only manages in-cluster Kubernetes objects, never GKE node pools.
  - **D:** Deleting and recreating the entire cluster is destructive and unnecessary.
- **Review:** [`ace-gke-cloud-run-event-driven.md`](../research/ace-gke-cloud-run-event-driven.md)

### Question 3 — **A** *(Section 1.1 — Organization Policies)*
- **Why A is right:** **Organization Policies** enforce configuration guardrails (like blocking external IPs or restricting regions) regardless of a user's IAM permissions—even Project Owners cannot bypass them. Crucially, **`roles/orgpolicy.policyAdmin` can only be granted at the Organization level** (use IAM Conditions with Tags if scoping delegation).
- **Why distractors fail:**
  - **B:** `roles/orgpolicy.policyAdmin` cannot be granted directly on a Folder or Project.
  - **C:** IAM controls *who* can act, not resource configuration constraints like allowed deployment locations.
  - **D:** Firewall rules cannot prevent users from attaching external IPs or deploying in forbidden regions.
- **Review:** [`ace-org-projects-billing.md`](../research/ace-org-projects-billing.md)

### Question 4 — **C** *(Section 4.1 — IAM Allow vs. Deny Inheritance)*
- **Why C is right:** **IAM allow policies** inherit additively downward and **cannot be revoked** by a child allow policy. **IAM deny policies** are evaluated *before* allow policies and override inherited allows—so attaching a deny policy for `storage.objects.delete` on `payroll-prod` blocks deletion there without disturbing other projects in `Engineering`.
- **Why distractors fail:**
  - **A:** The binding lives on the `Engineering` folder, not on `payroll-prod`, so removing a project-level binding does nothing.
  - **B:** Child allow policies only add permissions; they can never narrow a parent allow grant.
  - **D:** Organization Policies are identity-agnostic resource configuration guardrails, not per-principal permission blocks on `storage.objects.delete`.
- **Review:** [`ace-iam-identity-service-accounts.md`](../research/ace-iam-identity-service-accounts.md)

### Question 5 — **C** *(Section 2.1 — VM Block Storage & Hyperdisk)*
- **Why C is right:** **Hyperdisk Balanced High Availability** (`hyperdisk-balanced-high-availability`) provides synchronous 2-zone replication (RPO = 0) AND decoupled provisioned IOPS/throughput without resizing disk capacity—and modern series like **N4/C4 require Hyperdisk** (Persistent Disk is unsupported on N4/C4).
- **Why distractors fail:**
  - **A:** Persistent Disk (`pd-ssd`) scales performance with disk size (not decoupled) and is **not supported on `N4`** machine types.
  - **B:** Local SSD is ephemeral (lost on stop/crash) and zonal only.
  - **D:** `hyperdisk-throughput` is zonal (HDD-like latency for analytics) and asynchronous replication does not provide RPO = 0.
- **Review:** [`ace-compute-engine-vm-storage.md`](../research/ace-compute-engine-vm-storage.md)

### Question 6 — **A, B** *(Section 3.1 — GCE Remote Access)*
- **Why A & B are right:** **OS Login** (`enable-oslogin=TRUE` + `roles/compute.osLogin` / `roles/compute.osAdminLogin`) binds Linux SSH identities directly to IAM so revoking IAM immediately revokes SSH. **IAP TCP Forwarding** lets admins SSH to private VMs with no external IP or bastion host once TCP `22` is allowed from **`35.235.240.0/20`** and users hold **`roles/iap.tunnelResourceAccessor`**.
- **Why distractors fail:**
  - **C:** Metadata SSH keys are harder to revoke at scale (and disabled once OS Login is on), and Cloud NAT is for *outbound* internet egress, not inbound SSH.
  - **D:** `199.36.153.8/30` is the Private Google Access VIP range (TCP `443` for Google APIs), not IAP SSH tunneling.
  - **E:** Serial console is an out-of-band boot/lockout troubleshooting tool, not a primary SSH channel.
- **Review:** [`ace-compute-engine-vm-storage.md`](../research/ace-compute-engine-vm-storage.md)

### Question 7 — **B** *(Section 4.2 — Service Account Impersonation)*
- **Why B is right:** **`roles/iam.serviceAccountTokenCreator`** (`iam.serviceAccounts.getAccessToken`) allows a principal to **impersonate** a service account via the IAM Credentials API and mint short-lived OAuth 2.0 tokens (1-hour default; up to 12 hours only with `constraints/iam.allowServiceAccountCredentialLifetimeExtension`).
- **Why distractors fail:**
  - **A:** `roles/iam.serviceAccountUser` (`actAs`) is for *attaching* a service account to a GCP resource (like a VM), not directly minting tokens locally.
  - **C:** `roles/iam.serviceAccountKeyAdmin` manages static JSON keys, which violate company policy.
  - **D:** `roles/iam.workloadIdentityUser` is for federated external or GKE workloads impersonating a GSA, not interactive `gcloud` user impersonation.
- **Review:** [`ace-iam-identity-service-accounts.md`](../research/ace-iam-identity-service-accounts.md)

### Question 8 — **C** *(Section 1.2 — Billing Budgets & Spend Capping)*
- **Why C is right:** Standard **alerts-only budgets do NOT stop spending** when spend reaches 100%. To cap costs automatically across all services in a project, attach a **Pub/Sub topic** to the budget and trigger a **Cloud Run function / Cloud Run service** to unlink billing (or shut down resources).
- **Why distractors fail:**
  - **A:** Classic ACE trap—standard budgets only send notifications and never stop services on their own.
  - **B:** Native **spend cap budgets** apply *only* to a **single project + single eligible API service** (Gemini API, Gemini Enterprise Agent Platform/Vertex AI, Cloud Run, Cloud Run functions)—not all services including GCE/GKE/BigQuery.
  - **D:** BigQuery billing exports provide retrospective cost analysis, not automatic spend shutoff.
- **Review:** [`ace-org-projects-billing.md`](../research/ace-org-projects-billing.md)

### Question 9 — **B** *(Section 2.2 — Cloud Storage Locations & Turbo Replication)*
- **Why B is right:** **Turbo Replication** (`--rpo=ASYNC_TURBO`, guaranteed **15-minute RPO SLA**) is supported **only on Dual-region buckets**, and configurable dual-regions (`--location=us --placement=us-central1,us-east1`) pin data to the exact two regions required.
- **Why distractors fail:**
  - **A:** Multi-region buckets do **not** support Turbo Replication and do not restrict data to two specific regions.
  - **C:** Manual `rsync` cron jobs add operational fragility and do not provide a Google-managed RPO SLA.
  - **D:** A Regional bucket replicates across zones within a single region only, not across two regions.
- **Review:** [`ace-storage-and-data-transfer.md`](../research/ace-storage-and-data-transfer.md)

### Question 10 — **B** *(Section 3.4 — Cloud Logging & Log Analytics)*
- **Why B is right:** Upgrading `_Default` with **Log Analytics** (`--enable-analytics`), updating its retention to 60 days (configurable 1–3,650 days), and creating a **read-only linked BigQuery dataset** (`gcloud logging links create`) lets you join logs with BigQuery tables using standard SQL **without duplicating storage**.
- **Why distractors fail:**
  - **A & C:** Log Router sinks export and duplicate data into BigQuery or Cloud Storage, violating the no-duplication / minimal-effort goal.
  - **D:** `_Required` only holds Admin Activity, System Event, and Access Transparency logs (not `_Default` app logs), and `INFORMATION_SCHEMA.JOBS` queries BigQuery job metadata.
- **Review:** [`ace-observability-diagnostics-health.md`](../research/ace-observability-diagnostics-health.md)

### Question 11 — **B** *(Section 4.2 — Workload Identity Federation)*
- **Why B is right:** **Workload Identity Federation** (project-level pool + OIDC provider for GitHub Actions + `--attribute-condition` restricting the repository + `roles/iam.workloadIdentityUser`) lets external **non-human** workloads exchange OIDC tokens for short-lived GCP credentials with zero static JSON keys.
- **Why distractors fail:**
  - **A:** **Workforce** Identity Federation is for **human users**, not CI/CD workloads.
  - **C:** Cloud Identity + GCDS is for human users from on-prem AD/LDAP.
  - **D:** Still relies on a downloaded static JSON key, violating the security mandate.
- **Review:** [`ace-iam-identity-service-accounts.md`](../research/ace-iam-identity-service-accounts.md)

### Question 12 — **B** *(Section 2.3 — Shared VPC vs. VPC Peering)*
- **Why B is right:** **Shared VPC** is purpose-built for centralized network governance inside a single GCP Organization: `network-host` owns all subnets, routes, and firewalls, while `app-a` and `app-b` attach as Service projects and consume subnets via `roles/compute.networkUser`.
- **Why distractors fail:**
  - **A:** VPC Network Peering is **non-transitive** (`app-a ↔ host` and `host ↔ app-b` does NOT let `app-a` reach `app-b`), and peering decentralizes firewall/route control.
  - **C:** HA VPN over the internet adds unnecessary cost, latency, and complexity between projects in the same Org.
  - **D:** Auto-mode VPCs all use identical `10.128.0.0/9` CIDRs, so they **cannot be peered** due to CIDR overlap.
- **Review:** [`ace-networking-and-ngfw.md`](../research/ace-networking-and-ngfw.md)

### Question 13 — **B** *(Section 3.1 — Cloud Run Traffic Splitting)*
- **Why B is right:** Once you pin or split traffic across specific revisions in Cloud Run, the split is **sticky**—future deployments create new revisions at `0%` traffic until you explicitly route traffic back with **`gcloud run services update-traffic ... --to-latest`**.
- **Why distractors fail:**
  - **A:** `gcloud run deploy` routes 100% to the new revision by default *unless* traffic was previously pinned or `--no-traffic` is passed.
  - **C:** Cloud Run scales on CPU and request concurrency (default 60% target)—it **does not autoscale on memory** and does not gate traffic on memory.
  - **D:** Cloud Run and Cloud Run functions (2nd gen) fully support revision traffic updates.
- **Review:** [`ace-gke-cloud-run-event-driven.md`](../research/ace-gke-cloud-run-event-driven.md)

### Question 14 — **B** *(Section 1.2 — Cloud Billing BigQuery Exports)*
- **Why B is right:** **Detailed usage cost** export includes resource-level IDs (specific VMs, disks, and GKE namespaces when GKE cost allocation is enabled). Using a **multi-region (`US` or `EU`)** BigQuery dataset natively backfills the **current + previous month** (whereas regional datasets are strictly forward-only).
- **Why distractors fail:**
  - **A:** Standard export lacks VM/disk resource-level IDs, and regional datasets never backfill retroactive data.
  - **C:** Pricing data export contains SKU rate cards (not usage) and is **never retroactive**.
  - **D:** Manual CSV exports do not provide automated resource-level BigQuery attribution.
- **Review:** [`ace-org-projects-billing.md`](../research/ace-org-projects-billing.md)

### Question 15 — **A, B** *(Section 4.2 — Workload Identity Federation for GKE)*
- **Why A & B are right:** For the classic GSA-impersonation flow on GKE Workload Identity Federation, you must complete the two-way handshake: (1) grant **`roles/iam.workloadIdentityUser`** on the GSA to `serviceAccount:PROJECT_ID.svc.id.goog[NAMESPACE/KSA_NAME]`, and (2) annotate the KSA with **`iam.gke.io/gcp-service-account=<GSA_EMAIL>`**. *(Note: where supported, Google also offers direct KSA IAM bindings without a GSA, but this scenario explicitly uses `app-gsa`.)*
- **Why distractors fail:**
  - **C & E:** Keys and Secrets are anti-patterns that Workload Identity Federation eliminates.
  - **D:** Legacy node access scopes apply to all Pods on the node, cannot be modified on existing node pools, and do not bind per-Pod KSAs to `app-gsa`.
- **Review:** [`ace-iam-identity-service-accounts.md`](../research/ace-iam-identity-service-accounts.md)

### Question 16 — **C** *(Section 2.2 — Database Selection)*
- **Why C is right:** **Cloud Spanner** is the only GCP database providing full SQL + ACID transactions, **unlimited horizontal write + read scaling**, **strong external consistency**, and up to **99.999%** multi-region availability SLA.
- **Why distractors fail:**
  - **A:** Cloud SQL scales writes vertically on a single regional primary (HA is regional; cross-region replicas are async read replicas).
  - **B:** AlloyDB is PostgreSQL-compatible OLTP/HTAP with async cross-region secondary clusters and a 99.99% SLA—not globally distributed strong write consistency.
  - **D:** BigQuery is an OLAP data warehouse, not a transactional OLTP ledger.
- **Review:** [`ace-databases-analytics-messaging.md`](../research/ace-databases-analytics-messaging.md)

### Question 17 — **A** *(Section 3.3 — Subnet Resizing & GKE Authorized Networks)*
- **Why A is right:** Subnet primary IPv4 ranges can be **expanded in place with zero downtime** by using a *smaller* prefix length (`/24` → `/22` quadruples the address space). When a GKE cluster uses Master Authorized Networks, you must also add the expanded CIDR to authorized networks or new nodes fail to register.
- **Why distractors fail:**
  - **B:** `/26` is *smaller* than `/24` (shrinking is unsupported and fails).
  - **C:** Recreation and migration cause unnecessary downtime and effort.
  - **D:** VPC conversion is strictly one-way (Auto → Custom); you cannot convert Custom → Auto.
- **Review:** [`ace-networking-and-ngfw.md`](../research/ace-networking-and-ngfw.md) · [`ace-gke-cloud-run-event-driven.md`](../research/ace-gke-cloud-run-event-driven.md)

### Question 18 — **B** *(Section 4.1 — Custom IAM Roles)*
- **Why B is right:** Custom IAM roles can only be created at the **Organization** or **Project** level (**never at the Folder level**)—so a role shared across multiple projects in a folder must be defined at the Organization level. Setting `--stage=DISABLED` actively inactivates all bindings without deleting the role.
- **Why distractors fail:**
  - **A & C:** Folder-level custom roles do not exist; additionally, the custom role undelete window is **7 days** (not 30), and `DEPRECATED` is informational only (does not block bindings).
  - **D:** A project-level custom role cannot be bound on other projects or folders.
- **Review:** [`ace-iam-identity-service-accounts.md`](../research/ace-iam-identity-service-accounts.md)

### Question 19 — **A, B** *(Section 1.2 — Billing IAM Separation of Duties)*
- **Why A & B are right:** Linking an existing project to an existing billing account requires **two** least-privilege permissions: **`roles/billing.projectManager`** on the project (or its ancestor) AND **`roles/billing.user`** on the target billing account (or Organization).
- **Why distractors fail:**
  - **C:** `roles/billing.creator` creates new billing accounts; it does not link projects to existing ones.
  - **D:** `roles/billing.costsManager` manages budgets and cost exports, and explicitly **cannot link projects**.
  - **E:** `roles/resourcemanager.projectCreator` is for creating *new* projects, not relinking an existing one.
- **Review:** [`ace-org-projects-billing.md`](../research/ace-org-projects-billing.md)

### Question 20 — **B** *(Section 2.3 — Cloud NGFW & Secure Tags)*
- **Why B is right:** **Cloud NGFW Global Network Firewall Policies** apply across all regions of an associated VPC and support **IAM-governed secure Tags** (`--target-secure-tags`, `--src-secure-tags`) with per-vNIC binding—separating VM administration from firewall targeting.
- **Why distractors fail:**
  - **A:** Classic VPC firewall rules **do not support** secure Tags.
  - **C:** Service accounts have a hard, non-increasable limit of **10 target service accounts per rule** (and 1 SA per VM).
  - **D:** Cloud NGFW policies **do not support** legacy network tags (`--target-tags`).
- **Review:** [`ace-networking-and-ngfw.md`](../research/ace-networking-and-ngfw.md)

### Question 21 — **A** *(Section 3.2 — Cloud Storage Autoclass, Lifecycle & Soft Delete)*
- **Why A is right:** An Autoclass bucket **rejects Lifecycle rules using `SetStorageClass` or `matchesStorageClass`** (only `Delete` rules are permitted). Meanwhile, **Soft Delete** is **enabled by default (7 days)** on new buckets and charges normal storage rates for deleted objects—disabling it (`--clear-soft-delete`) stops charges on ephemeral staging buckets.
- **Why distractors fail:**
  - **B:** Autoclass forbids `SetStorageClass` lifecycle rules and waives retrieval fees.
  - **C:** Objects <128 KiB stay in Standard and skip the Autoclass *management* fee, not storage fees; UBLA has nothing to do with delete billing.
  - **D:** `Delete` lifecycle rules *are* allowed with Autoclass, and Bucket Lock *prevents* deletion rather than purging faster.
- **Review:** [`ace-storage-and-data-transfer.md`](../research/ace-storage-and-data-transfer.md)

### Question 22 — **B** *(Section 2.2 — File & HPC Storage Selection)*
- **Why B is right:** **Google Cloud NetApp Volumes** provides enterprise **SMB 3.0** (and NFS) with instant space-efficient snapshots and cross-region replication. **Google Cloud Managed Lustre** is Google's fully managed **POSIX parallel file system** built for multi-TB/s AI/ML GPU/TPU training and HPC.
- **Why distractors fail:**
  - **A:** Filestore supports **NFS only** (no SMB), and Cloud Storage FUSE is not POSIX-compliant and not a parallel HPC file system.
  - **C & D:** Swap or mismatch SMB and POSIX parallel file system capabilities.
- **Review:** [`ace-storage-and-data-transfer.md`](../research/ace-storage-and-data-transfer.md)

### Question 23 — **B** *(Section 4.2 — Service Account Best Practices on GCE)*
- **Why B is right:** Google's best practice is to create a **dedicated user-managed service account**, grant it **least-privilege IAM roles** (`roles/bigquery.dataViewer` scoped to the dataset), and attach it to the VM with `--scopes=cloud-platform` so access is governed cleanly by IAM rather than legacy OAuth scopes.
- **Why distractors fail:**
  - **A:** Organizations created after May 3, 2024 enforce `iam.automaticIamGrantsForDefaultServiceAccounts`, so the default SA no longer gets `roles/editor`—and relying on `roles/editor` violates least privilege anyway.
  - **C:** Granting `roles/owner` and filtering with legacy OAuth scopes is an anti-pattern.
  - **D:** Embedding static JSON keys in startup scripts is a severe security vulnerability.
- **Review:** [`ace-iam-identity-service-accounts.md`](../research/ace-iam-identity-service-accounts.md)

### Question 24 — **B** *(Section 1.1 — Standalone Organizations)*
- **Why B is right:** Eligible new Google Cloud Free Trial accounts automatically receive a domainless **Standalone Organization** (`<username>-org`), providing Folders, org-level IAM, and Organization Policies without requiring Cloud Identity, Google Workspace, or a verified DNS domain.
- **Why distractors fail:**
  - **A:** Outdated GCP myth—Standalone Organizations remove the Cloud Identity/domain prerequisite for new Free Trial accounts.
  - **C:** Folders require an Organization resource and never live under a Billing Account.
  - **D:** Workforce Identity Pools require an Organization to exist first, not vice versa.
- **Review:** [`ace-org-projects-billing.md`](../research/ace-org-projects-billing.md)

### Question 25 — **C** *(Section 2.4 — IaC & Kubernetes Tool Selection)*
- **Why C is right:** **Config Connector** (and **Config Controller**, which bundles Config Connector + Config Sync + Policy Controller) exposes GCP resources as **Kubernetes CRDs** so Kubernetes/GitOps teams manage both apps and GCP infrastructure in YAML with continuous drift reconciliation.
- **Why distractors fail:**
  - **A:** Helm packages and templates Kubernetes app manifests, not GCP infrastructure provisioning/reconciliation.
  - **B:** Fabric FAST is a multi-stage Terraform toolkit for enterprise org landing zones, not a Kubernetes CRD reconciler.
  - **D:** Cloud Deployment Manager is legacy/superseded and absent from the current ACE exam guide.
- **Review:** [`ace-iac-ai-tooling-dev-platforms.md`](../research/ace-iac-ai-tooling-dev-platforms.md)

### Question 26 — **B** *(Section 3.2 — Dataflow Job Operations)*
- **Why B is right:** **`gcloud dataflow jobs drain`** stops ingesting new input, advances the watermark to infinity, and **finishes processing all in-flight windowed records** before shutting down cleanly (zero data loss).
- **Why distractors fail:**
  - **A:** `cancel` terminates workers immediately and can drop in-flight records.
  - **C:** `gcloud dataflow jobs stop` is not a valid subcommand.
  - **D:** Manually deleting underlying worker MIGs corrupts/aborts the pipeline and breaks Dataflow management.
- **Review:** [`ace-databases-analytics-messaging.md`](../research/ace-databases-analytics-messaging.md)

### Question 27 — **B** *(Section 4.2 — Keyless Signed URLs & Short-Lived Credentials)*
- **Why B is right:** **V4 Signed URLs** grant temporary time-limited access to a specific object for callers without a Google account. Using **`--impersonate-service-account`** signs the URL via the IAM Credentials API without creating a static JSON key (valid up to **12 hours** max, which covers the 6-hour requirement).
- **Why distractors fail:**
  - **A:** `allUsers` makes the entire bucket public to the internet and fails under Public Access Prevention.
  - **C:** Keyless impersonation caps Signed URLs at **12 hours** (7 days requires a static private key file, which is blocked by org policy).
  - **D:** Object ACLs cannot grant access by IP address, and disabling UBLA is an anti-pattern (and impossible after 90 days).
- **Review:** [`ace-storage-and-data-transfer.md`](../research/ace-storage-and-data-transfer.md) · [`ace-iam-identity-service-accounts.md`](../research/ace-iam-identity-service-accounts.md)

### Question 28 — **A** *(Section 2.3 — Load Balancing & Network Service Tiers)*
- **Why A is right:** **Passthrough Network Load Balancers** handle **UDP** (and non-TCP L4 protocols) via Direct Server Return so backends see the raw client IP (regional scope; Standard or Premium tier). **Global External Application Load Balancers** deliver L7 HTTPS across regions behind a single anycast IP with Cloud CDN/Cloud Armor and **require Premium Tier**.
- **Why distractors fail:**
  - **B:** Proxy Network LBs do not handle UDP, and Global LBs cannot use Standard Tier.
  - **C:** Application LBs only handle HTTP(S) (no UDP), and Passthrough Network LBs are regional only.
  - **D:** Internal LBs are not internet-facing, and Regional External Application LBs do not provide a single global multi-region anycast frontend.
- **Review:** [`ace-networking-and-ngfw.md`](../research/ace-networking-and-ngfw.md)

### Question 29 — **A** *(Section 1.1 — Cloud Asset Inventory)*
- **Why A is right:** **Cloud Asset Inventory** natively retains a **35-day rolling history** of resources and IAM policies (answering 20 days ago directly), exports snapshots to **BigQuery or Cloud Storage** for long-term multi-year archives, and publishes **Pub/Sub feeds** for real-time asset change alerts.
- **Why distractors fail:**
  - **B:** Metrics Scope tracks time-series metrics (not IAM/resource snapshots), and VPC Flow Logs sample network packets.
  - **C:** Native Cloud Asset Inventory history stops at 35 days (exports are required for 2 years), and polling CLI commands is brittle and misses bucket creates.
  - **D:** `_Default` retains logs for 30 days by default (400 days is `_Required`), and Cloud Trace tracks microservice latency.
- **Review:** [`ace-org-projects-billing.md`](../research/ace-org-projects-billing.md)

### Question 30 — **B** *(Section 3.4 — Ops Agent, Metrics Scope & Log-Based Metrics)*
- **Why B is right:** GCE hypervisor metrics omit guest OS memory and disk space—installing the **Ops Agent** collects both. Because **log-based alerting policies** cannot compute counts/rates over a window and are scoped to a single project, counting ">15 errors in 5 minutes across 3 projects" requires a **log-based counter metric** paired with a **metric-based alerting policy** in a central **Metrics Scope**.
- **Why distractors fail:**
  - **A:** `stackdriver-agent` is deprecated/superseded by Ops Agent, and log-based alerts fire on single log entries (no count/rate thresholds or cross-project Metrics Scope).
  - **C:** VPC Flow Logs do not report VM memory/disk, and log-based alerts do not support Metrics Scopes or counts.
  - **D:** Cloud Profiler profiles application CPU/heap code paths (not VM disk alerts), and `_Required` only holds system/admin audit logs.
- **Review:** [`ace-observability-diagnostics-health.md`](../research/ace-observability-diagnostics-health.md)

### Question 31 — **C** *(Section 2.2 — Pub/Sub vs. Managed Service for Apache Kafka)*
- **Why C is right:** **Google Cloud Managed Service for Apache Kafka** operates Google-managed brokers with standard **Apache Kafka protocol compatibility**, supporting existing Kafka clients, **Kafka Connect**, and explicit consumer-group **offset replay** across partitioned commit logs with minimal rewrites.
- **Why distractors fail:**
  - **A:** Pub/Sub uses its own GCP-native API (not the Kafka protocol or Kafka Connect), requiring client rewrites.
  - **B:** Eventarc routes CloudEvents over HTTP—not a partitioned Kafka broker.
  - **D:** Cloud Tasks is an asynchronous task queue, not a Kafka-compatible streaming log.
- **Review:** [`ace-databases-analytics-messaging.md`](../research/ace-databases-analytics-messaging.md)

### Question 32 — **B** *(Section 3.1 — GKE Artifact Registry Access & `kubectl` Auth)*
- **Why B is right:** GKE **nodes** pull container images using the **node's IAM service account**—and since post–May 3, 2024 orgs do not auto-grant broad roles, a custom node SA explicitly requires **`roles/artifactregistry.reader`** on the Artifact Registry repo/project. Locally, `kubectl` requires **`gke-gcloud-auth-plugin`** (mandatory since Kubernetes 1.26) alongside `gcloud container clusters get-credentials`.
- **Why distractors fail:**
  - **A:** Image pulls are executed by the node kubelet (node SA), not the Pod's Kubernetes ServiceAccount; `docker login` is not how GKE `kubectl` authenticates.
  - **C & D:** Standard GKE clusters cleanly pull cross-project from private Artifact Registry repos using IAM—no Autopilot recreation or `allUsers` exposure needed.
- **Review:** [`ace-gke-cloud-run-event-driven.md`](../research/ace-gke-cloud-run-event-driven.md)

### Question 33 — **B** *(Section 4.2 — Permissions *on* a Service Account)*
- **Why B is right:** Attaching a service account to a GCP resource (like a VM) checks `iam.serviceAccounts.actAs` on that specific service account. Granting **`roles/iam.serviceAccountUser`** directly **on** `batch-sa` follows least privilege (narrower than granting it project-wide, which would let the developer attach *any* service account in the project).
- **Why distractors fail:**
  - **A:** `roles/iam.serviceAccountTokenCreator` is for direct impersonation/token minting, not `actAs` resource attachment, and project scope is overly broad.
  - **C:** `roles/iam.serviceAccountAdmin` allows creating/deleting service accounts rather than attaching them (and is overly broad).
  - **D:** `roles/editor` is a coarse basic role and cannot be granted to confer scoped `actAs` least privilege on an SA.
- **Review:** [`ace-iam-identity-service-accounts.md`](../research/ace-iam-identity-service-accounts.md)

### Question 34 — **B** *(Section 1.1 — Quotas vs. System Limits)*
- **Why B is right:** Regional `CPUS` is an adjustable **allocation quota** (requested via Cloud Quotas by someone holding **`roles/servicemanagement.quotaAdmin`**), whereas the 10-level folder nesting cap is a fixed architectural **system limit** that can **never** be increased.
- **Why distractors fail:**
  - **A:** System limits cannot be raised via Cloud Quotas.
  - **C:** Billing accounts do not multiply project CPU quotas; quotas are adjusted per project/org via Cloud Quotas.
  - **D:** `roles/servicemanagement.quotaViewer` is read-only and cannot submit quota increase requests.
- **Review:** [`ace-org-projects-billing.md`](../research/ace-org-projects-billing.md)

### Question 35 — **A** *(Section 2.1 — GPUs vs. TPUs & GCE Accelerator Flags)*
- **Why A is right:** Custom CUDA kernels and frequent branching fit **GPUs** (TPUs penalize frequent branching and unsupported custom ops), while multi-week XLA matrix-heavy training fits **Cloud TPUs**. On accelerator-optimized series (`A2`, `A3`, `A4`, `G2`, `G4`), GPUs are **pre-attached by `--machine-type`** (do **not** pass `--accelerator`, which is N1-only), and **both GPU and TPU VMs require `--maintenance-policy=TERMINATE`** because they cannot live migrate.
- **Why distractors fail:**
  - **B:** Passing `--accelerator` on `a3-*` is invalid/unnecessary, and `--maintenance-policy=MIGRATE` fails on GPU VMs.
  - **C:** Reverses GPU vs. TPU strengths (custom CUDA kernels do not compile to TPU MXUs).
  - **D:** Accelerator VMs cannot live migrate (`MIGRATE` is rejected).
- **Review:** [`ace-compute-engine-vm-storage.md`](../research/ace-compute-engine-vm-storage.md)

### Question 36 — **B** *(Section 3.1 — Snapshots vs. Custom Images vs. Machine Images)*
- **Why B is right:** (1) Only **Standard Snapshots** support **Snapshot Schedules** (and survive source disk deletion for DR); (2) **Instant Snapshots** provide second-scale in-place rollback (deleted if the source disk is deleted); (3) **Machine Images** capture a crash-consistent point-in-time backup/clone of an entire VM including **all attached disks**, labels, and metadata.
- **Why distractors fail:**
  - **A & C:** Neither Archive Snapshots nor Instant Snapshots support Snapshot Schedules; Custom Images capture a single boot disk only, and Instance Templates are blueprints rather than point-in-time disk/data clones.
  - **D:** Custom Images don't use snapshot schedules, and Regional PD is a live replicated disk rather than a multi-disk VM clone.
- **Review:** [`ace-compute-engine-vm-storage.md`](../research/ace-compute-engine-vm-storage.md)

### Question 37 — **B** *(Section 3.3 — Static Route Ordering & Cloud NAT vs. PGA)*
- **Why B is right:** GCP route evaluation checks **Longest Prefix Match (LPM) before priority**—so `/24` (`gw-b`, priority `1000`) **always beats** `/16` (`gw-a`, priority `100`); priority only breaks ties for identical CIDRs. For private VMs reaching **third-party public internet endpoints** (Ubuntu repos) without inbound exposure, use **Public Cloud NAT** on a regional Cloud Router.
- **Why distractors fail:**
  - **A & D:** **Private Google Access (PGA)** only reaches Google APIs (`*.googleapis.com`), never third-party internet repositories; A also misorders priority ahead of LPM.
  - **C:** ECMP only applies when prefix length AND priority tie; assigning external IPs exposes VMs to the internet.
- **Review:** [`ace-networking-and-ngfw.md`](../research/ace-networking-and-ngfw.md)

### Question 38 — **B** *(Section 2.3 — Encrypting Cloud Interconnect)*
- **Why B is right:** Cloud Interconnect traffic is private (off the public internet) but **unencrypted by default**. To encrypt traffic in transit over Dedicated Interconnect, pair it with **HA VPN over Cloud Interconnect** (L3 IPsec) or **MACsec** (L2 encryption on supported links).
- **Why distractors fail:**
  - **A:** Classic ACE exam trap—Interconnect is *not* encrypted by default.
  - **C:** Private Google Access routes private VMs to Google APIs; it does not encrypt on-prem Interconnect circuits.
  - **D:** VPC Network Peering connects two GCP VPCs, not on-premises routers.
- **Review:** [`ace-networking-and-ngfw.md`](../research/ace-networking-and-ngfw.md)

### Question 39 — **C** *(Section 1.1 — Workforce Identity Federation)*
- **Why C is right:** **Workforce Identity Federation** (organization-level pool with SAML 2.0 or OIDC) lets **human users** authenticate to the Google Cloud Console, `gcloud`, and APIs using an external IdP (like Entra ID) **without syncing users into Cloud Identity** or buying Workspace licenses.
- **Why distractors fail:**
  - **A:** **Workload** Identity Federation (project-level) is for **non-human** workloads/apps, not human Console logins.
  - **B & D:** Both GCDS and manual CSV import sync/create users *inside* Cloud Identity, violating the sync-less requirement.
- **Review:** [`ace-iam-identity-service-accounts.md`](../research/ace-iam-identity-service-accounts.md)

### Question 40 — **B** *(Section 3.2 — BigQuery Cost Estimation, Loading & Job Auditing)*
- **Why B is right:** `bq query --dry_run` calculates exact bytes scanned at **$0** without executing the query; **`bq load --source_format=PARQUET`** batch-loads from Cloud Storage for **free** (auto-inferring schema); and **`INFORMATION_SCHEMA.JOBS_BY_PROJECT`** is strictly **region-scoped** (must qualify `` `region-us` ``).
- **Why distractors fail:**
  - **A:** `LIMIT 10` does **not** reduce bytes scanned (BigQuery still scans the full columns!), streaming is billed per GB, and omitting `region-us` fails.
  - **C:** `--maximum_bytes_billed` is an execution cap (not a free dry-run estimator), Dataflow streaming costs compute + streaming ingest, and `region-global` is invalid.
  - **D:** `bq show -j` inspects an *already submitted* job, Parquet beats CSV (columnar + auto-schema), and `_Required` logs do not replace BigQuery job cost tables.
- **Review:** [`ace-databases-analytics-messaging.md`](../research/ace-databases-analytics-messaging.md)

### Question 41 — **A** *(Section 2.1 — Event-Driven Cross-Project Routing)*
- **Why A is right:** **Eventarc Standard does not support cross-project delivery** for Google sources. Valid cross-project patterns are **Eventarc Advanced** (central Bus + enrollments) OR **Cloud Storage Pub/Sub notifications → Pub/Sub topic → authenticated Push subscription** (granting **`roles/run.invoker`** on Project B's private Cloud Run service to the push service account).
- **Why distractors fail:**
  - **B:** Eventarc Standard is single-project for Google sources.
  - **C:** Cloud Storage Pub/Sub notifications cannot even be configured in the Console UI (must use `gcloud storage` / API) and only publish to Pub/Sub topics, not direct HTTP endpoints.
  - **D:** Polling every second wastes operations/cost and is not event-driven.
- **Review:** [`ace-gke-cloud-run-event-driven.md`](../research/ace-gke-cloud-run-event-driven.md)

### Question 42 — **A** *(Section 4.1 — Least Privilege & IAM Recommender)*
- **Why A is right:** **Active Assist IAM Recommender** (`google.iam.policy.Recommender`) analyzes ~90 days of actual permission usage and recommends narrower **Predefined roles** (Google-managed and auto-updated) assigned to Google Groups rather than individuals or coarse `roles/editor`.
- **Why distractors fail:**
  - **B:** `roles/owner` is *broader* than `roles/editor`.
  - **C:** Custom roles are **not auto-updated by Google**, and assigning per-individual custom roles creates massive maintenance sprawl and hits the 300 custom-role limit.
  - **D:** `gcloud asset search-all-resources` searches metadata; it does not modify IAM policies or analyze unused permissions.
- **Review:** [`ace-iam-identity-service-accounts.md`](../research/ace-iam-identity-service-accounts.md) · [`ace-observability-diagnostics-health.md`](../research/ace-observability-diagnostics-health.md)

### Question 43 — **A, B** *(Section 3.4 — Audit Logs & Firewall Rules Logging)*
- **Why A & B are right:** (1) Reading **Data Access audit logs** explicitly requires **`roles/logging.privateLogViewer`** (`roles/logging.viewer` is insufficient even though it reads Admin Activity, System Event, and Policy Denied logs). (2) **Firewall Rules Logging cannot log Google's implied deny ingress rule** (priority `65535`), and VPC Flow Logs sample ingress *after* firewall evaluation—so logging dropped inbound traffic requires an **explicit low-priority deny rule** (e.g., priority `65534`) with logging enabled.
- **Why distractors fail:**
  - **C:** You cannot reroute Data Access logs into `_Required` (which is fixed to Admin Activity, System Event, and Access Transparency).
  - **D:** BigQuery Data Access audit logs are **always ON by default** (the one exception to opt-in Data Access logging).
  - **E:** Even at `1.0` sampling, VPC Flow Logs capture ingress *after* ingress firewall rules, so dropped ingress packets never appear there.
- **Review:** [`ace-observability-diagnostics-health.md`](../research/ace-observability-diagnostics-health.md)

### Question 44 — **B** *(Section 1.1 — Project Lifecycle, IDs & Liens)*
- **Why B is right:** Deleted projects enter a **30-day soft-delete** window and can be recovered with **`gcloud projects undelete`**. Project IDs are **globally unique, immutable, and never reusable** even after permanent deletion. Applying a **project lien** (`resourcemanager.projects.delete`) blocks accidental deletion until removed by an authorized admin.
- **Why distractors fail:**
  - **A:** Deleted Project IDs can never be reused.
  - **C & D:** Project Numbers and Project IDs are immutable; renaming the mutable Display Name does not change the Project ID.
- **Review:** [`ace-org-projects-billing.md`](../research/ace-org-projects-billing.md)

### Question 45 — **C** *(Section 2.4 — Application Design Center)*
- **Why C is right:** **Application Design Center** provides a visual + Gemini Cloud Assist canvas inside Cloud Console where platform teams publish governed application templates that compile to native **Terraform**, deploy via **Infrastructure Manager**, and auto-register in **App Hub**.
- **Why distractors fail:**
  - **A:** Google Antigravity is an agentic development IDE/platform (editor/terminal/browser agents), not the Console App Hub visual template canvas.
  - **B:** Gemini CLI is an open-source terminal AI agent.
  - **D:** Cloud Workstations provides VPC-native containerized developer IDEs.
- **Review:** [`ace-iac-ai-tooling-dev-platforms.md`](../research/ace-iac-ai-tooling-dev-platforms.md)

### Question 46 — **A** *(Section 3.2 & 3.4 — Database Center & Diagnostics)*
- **Why A is right:** (1) **Database Center** is GCP's AI-assisted multi-engine database fleet dashboard covering health, backup/data protection gaps, and industry compliance (including **NIST 800-53**) across Cloud SQL, AlloyDB, Spanner, Firestore, Bigtable, and Memorystore; (2) **Cloud Trace** pinpoints distributed request latency across microservice hops; (3) **Query Insights & Index Advisor** diagnose slow SQL queries and recommend missing indexes on Cloud SQL/AlloyDB/Spanner.
- **Why distractors fail:**
  - **B:** Cloud Profiler analyzes in-process CPU/heap flame graphs (not DB fleet compliance), Personalized Service Health tracks Google Cloud outages, and Asset Inventory lists metadata.
  - **C:** BigQuery Studio is for analytics/notebooks, Cloud Profiler is code CPU/memory, and Idle VM Recommender targets GCE VMs.
  - **D:** Cloud Hub is app-centric ops (not DB fleet compliance specifically), VPC Flow Logs don't trace RPC hops, and Managed Service for Prometheus doesn't recommend SQL indexes.
- **Review:** [`ace-databases-analytics-messaging.md`](../research/ace-databases-analytics-messaging.md) · [`ace-observability-diagnostics-health.md`](../research/ace-observability-diagnostics-health.md)

### Question 47 — **A, B** *(Section 4.2 — Eliminating Static SA Keys Org-Wide)*
- **Why A & B are right:** Enforcing **`constraints/iam.disableServiceAccountKeyCreation`** at the Organization level prevents any new static JSON keys from being created, while migrating AWS and on-premises workloads to **Workload Identity Federation** replaces static keys with short-lived federated tokens.
- **Why distractors fail:**
  - **C:** **Workforce** Identity Federation is for **human** users, not AWS/on-prem workloads.
  - **D:** `iam.automaticIamGrantsForDefaultServiceAccounts` stops auto-granting `roles/editor` to default SAs; it does not delete or block static JSON keys.
  - **E:** Rotating static keys still violates the mandate to eliminate all static JSON keys.
- **Review:** [`ace-iam-identity-service-accounts.md`](../research/ace-iam-identity-service-accounts.md)

### Question 48 — **A** *(Section 1.1 — Service Usage APIs)*
- **Why A is right:** Enabling and disabling APIs requires **`roles/serviceusage.serviceUsageAdmin`**. When another enabled service depends on the target API, **`gcloud services disable <api> --force`** disables the target API and all dependent services cleanly.
- **Why distractors fail:**
  - **B:** `roles/servicemanagement.quotaAdmin` manages quotas, and `--cascade` is not a valid flag.
  - **C & D:** `unlink-api` is fabricated, and `roles/viewer` cannot disable APIs.
- **Review:** [`ace-org-projects-billing.md`](../research/ace-org-projects-billing.md)

### Question 49 — **A, B** *(Section 2.1 — Custom Machine Types & Spot VMs in Regional MIGs)*
- **Why A & B are right:** **Custom Machine Types** (supported on `N`/`E` series such as `N2`/`E2` and `G2`) let you specify exact vCPU/RAM ratios (`n2-custom-4-20480`) without overpaying for memory. **Spot VMs** (`--provisioning-model=SPOT`) deliver up to ~91% savings with no 24-hour runtime cap—ideal for stateless, checkpointed batch workers in a Regional Stateless MIG.
- **Why distractors fail:**
  - **C:** **Stateful MIGs do not support horizontal autoscaling** (and RAM is never preserved across preemption).
  - **D:** Spot VMs **cannot live migrate** (`--maintenance-policy=MIGRATE` is invalid).
  - **E:** Unmanaged Instance Groups do **not** support autoscaling, autohealing, or instance templates.
- **Review:** [`ace-compute-engine-vm-storage.md`](../research/ace-compute-engine-vm-storage.md)

### Question 50 — **B** *(Section 3.1 — GKE Regional Autoscaling Bounds & HPA vs. VPA)*
- **Why B is right:** In a 3-zone regional GKE cluster, `--min-nodes=1 --max-nodes=5` are **per-zone** bounds—scaling up to **15 total nodes** (use `--total-min-nodes` / `--total-max-nodes` for cluster-wide pool caps). Standard **HPA and VPA must not both target CPU/memory simultaneously** on the same workload because they fight each other (instead use VPA `Off` mode, pair VPA with HPA on custom/external metrics, or use **Multidimensional Pod Autoscaling**).
- **Why distractors fail:**
  - **A:** Misses the 3-zone multiplier (`5 × 3 = 15`) and misses the HPA/VPA CPU conflict.
  - **C:** VPA is fully supported on GKE Standard (and enabled by default on Autopilot).
  - **D:** Never enable Compute Engine MIG autoscaling directly on GKE node pools—it conflicts with GKE Cluster Autoscaler.
- **Review:** [`ace-gke-cloud-run-event-driven.md`](../research/ace-gke-cloud-run-event-driven.md)

---

## Part 3: Domain Scoring Worksheet

Use this breakdown to pinpoint weak domains after grading your 50 answers:

| Exam Section | Weight | Question Numbers | Your Score | Target |
| :--- | :---: | :--- | :---: | :---: |
| **1. Setting up a cloud solution environment** | 20% | Q3, Q8, Q14, Q19, Q24, Q29, Q34, Q39, Q44, Q48 | ___ / 10 | ≥ 8 / 10 |
| **2. Planning and implementing a cloud solution** | 30% | Q1, Q5, Q9, Q12, Q16, Q20, Q22, Q25, Q28, Q31, Q35, Q38, Q41, Q45, Q49 | ___ / 15 | ≥ 12 / 15 |
| **3. Ensuring the successful operation of a cloud solution** | 30% | Q2, Q6, Q10, Q13, Q17, Q21, Q26, Q30, Q32, Q36, Q37, Q40, Q43, Q46, Q50 | ___ / 15 | ≥ 12 / 15 |
| **4. Configuring access and security** | 20% | Q4, Q7, Q11, Q15, Q18, Q23, Q27, Q33, Q42, Q47 | ___ / 10 | ≥ 8 / 10 |
| **Total** | **100%** | **Q1–Q50** *(Multi-select: Q6, Q15, Q19, Q43, Q47, Q49)* | **___ / 50** | **≥ 40 / 50 (80%+)** |
