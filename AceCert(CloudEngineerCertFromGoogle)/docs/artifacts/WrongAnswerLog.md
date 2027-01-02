# Wrong Answer Log 
## A collection of wrong answers and corrections from practice tests
### Answers marked - hazy I did not explicitly get wrong but I did have to research the answer
### Answers marked - check I got wrong or where hazy on, and have since determined I am confident in understanding the answer.

#### 1 - Database services - hazy
A company requires a relational database service that can scale horizontally to petabytes of data while maintaining high availability. Which Google Cloud service meets this requirement?
- Spanner
- Firestore
- Bigtable
- Cloud SQL

*Largely, i need to review all the different storage methodologies and their use cases*
**Answer: Spanner**

#### 2 - Cloud Run functions
Which of these statements about Cloud Run functions are correct? (Select three)
- Can be used to extend Cloud services.
- Can only be invoked by sending HTTP requests.
- Require servers or VMs to be provisioned.
- Is integrated with Cloud Logging.
- Is a scalable functions-as-a-service platform.

*Wrong pick: "Can only be invoked by sending HTTP requests" — functions can be triggered by both HTTP requests and cloud infrastructure events (e.g., Pub/Sub, Cloud Storage, Eventarc). Missed that Cloud Run functions integrate natively with Cloud Logging.*
**Answers: Can be used to extend Cloud services; Is integrated with Cloud Logging; Is a scalable functions-as-a-service platform.**

#### 3 - Organization Policies
Your security team wants to guarantee that no user—not even a Project Owner—can attach external IP addresses to Compute Engine VMs or deploy resources outside the `us` or `europe` regions across an entire production folder. You also need to delegate management of these guardrails to a central platform security group. What should you do?
- A. Create an Organization Policy enforcing `constraints/compute.vmExternalIpAccess` and `constraints/gcp.resourceLocations` on the production folder, and grant the security group `roles/orgpolicy.policyAdmin` at the Organization level.
- B. Grant the security group `roles/orgpolicy.policyAdmin` directly on the production folder and enforce both constraints there.
- C. Remove `roles/owner` from all project teams and replace it with an IAM allow policy at the folder level that omits external IP permissions.
- D. Configure VPC firewall egress deny rules on every project in the production folder.

*Wrong pick: B — While the Organization Policy constraints are applied on the production folder, `roles/orgpolicy.policyAdmin` can only be granted at the Organization level (not directly on a Folder or Project; use IAM Conditions with Tags to scope delegation).*
**Answer: A — Enforce both constraints on the production folder and grant `roles/orgpolicy.policyAdmin` at the Organization level.**

#### 4 - VM Block Storage & Hyperdisk - hazy
You are deploying a high-throughput transactional PostgreSQL database on Compute Engine using the `n4-standard-16` machine type. The database requires synchronous two-zone high availability (RPO = 0) within `us-central1` and the ability to independently scale provisioned IOPS and throughput without resizing disk capacity. Which block storage option should you configure?
- A. Regional Persistent Disk (`pd-ssd`) replicated across `us-central1-a` and `us-central1-b`
- B. Local SSD attached in RAID-0 across two zones
- C. Google Cloud Hyperdisk Balanced High Availability (`hyperdisk-balanced-high-availability`)
- D. Google Cloud Hyperdisk Throughput (`hyperdisk-throughput`) with Asynchronous Replication

*Wrong/hazy pick: D — Asynchronous Replication cannot guarantee RPO = 0 (writes return before reaching the second site, so recent transactions can be lost), and `hyperdisk-throughput` is zonal with HDD-like latency meant for sequential analytics (Hadoop/Spark/Kafka) where only throughput is provisioned (not independent IOPS + throughput). Also note `pd-ssd` (A) scales performance with disk size and is unsupported on `N4`/`C4` machine series, and Local SSD (B) is ephemeral and zonal.*
**Answer: C — Google Cloud Hyperdisk Balanced High Availability (`hyperdisk-balanced-high-availability`).**

#### 5 - VPC firewall rules: apply rules by SA rather then by address - hazy
What is one benefit of applying firewall rules by service account rather than by address?
- When a VM is created with a matching service account, the firewall rules apply securely based on identity, irrespective of the IP address.
- Firewall rules applied by service account automatically assign static public IP addresses to instances.
- Firewall rules applied by service account prevent instances from communicating across different VPC networks.
- Firewall rules applied by service account replace the need for Identity and Access Management (IAM) roles.
*Largely, Cloud networking is a weak point and i need to review the whole networking stack*
**Answer: When a VM is created with a matching service account, the firewall rules apply securely based on identity, irrespective of the IP address.**

#### 6 - VPC Network modes in GCP
What are the two modes of VPC networks offered in Google Cloud?
close
- 10-gigabit network, and 100-gigabit network
- IPv4 unicast network and IPv6 network
- Zonal and regional.
- Auto mode network and custom mode network.
*Wrong pick: I chose the 10-gigabit network, and 100-gigabit network answer. This question is
asking about the two provisioning/management modes for VPCs, not speeds or other attributes.*
**Answer: Auto mode network and custom mode network.**

#### 7 - Cloud Deployment Manager (`--preview`)
You have an existing Deployment Manager template deployed on the Google Cloud Platform. You recently developed some significant changes on the said template and you want to implement the new changes. But first, you need to confirm that all defined resources' dependencies are met before deploying the template to the project. You want the quickest way to get feedback on the changes you made. What should you do?
- Maximize the use of the built-in, Python-based granular logging statements within the Deployment Manager template.
- Create a deployment in the same project with the new template and use the `--preview` flag. Carefully observe the state of interdependent resources and if there are errors in the summary table.
- On the Cloud Logging page of the GCP Console, visit the Logs Explorer and monitor the activity of the Deployment Manager execution by filtering the logs.
- Create a deployment on a separate project with the new template using the same configuration. Monitor the project for failures.

*Wrong pick: "Maximize the use of the built-in, Python-based granular logging statements within the Deployment Manager template." — Deployment Manager Python templates only run in a sandboxed expansion step to generate resource definitions and have no built-in granular logging framework to validate dependencies pre-deployment. Using `--preview` validates syntax and interdependent resource states before provisioning actual resources (similar to `terraform plan`).*
**Answer: Create a deployment in the same project with the new template and use the `--preview` flag. Carefully observe the state of interdependent resources and if there are errors in the summary table.**

#### 8 - Cloud Billing IAM Roles (Project Billing Manager vs. Billing Administrator)
You are setting up a new billing account for your team. You want to link this billing account with an existing project called `proj-dev`. What should you do?
- Confirm that you have the Billing Administrator role for the billing account. Using the Cloud Console, link the existing billing account to the `proj-dev` project.
- Confirm that you have the Project Billing Manager role for the project. Using the Cloud Console, link the existing billing account to the `proj-dev` project.
- Confirm that you have the Project Billing Manager role for the project. Create a new billing account. Update the `proj-dev` project to use the billing account that you just created.
- Confirm that you have the Billing Administrator role for the billing account. Create a new project. Link the newly created project to the existing billing account.

*Wrong pick: Assumed Billing Administrator (Option 1) was needed. Linking a project to a billing account requires permission on both sides (`Project Billing Manager`/Owner on the project + `Billing Account User`/`Billing Account Administrator` on the billing account). Creating a new billing account automatically grants you `Billing Account Administrator` on it, so the role you must confirm beforehand is `Project Billing Manager` on `proj-dev`. Also watch the wording: Options 1, 2, and 4 reference an "existing" billing account instead of creating a new one.*
**Answer: Confirm that you have the Project Billing Manager role for the project. Create a new billing account. Update the `proj-dev` project to use the billing account that you just created.**

#### 9 - BigQuery On-Demand Pricing & Dry Run
It's the end of the quarter and you are required to generate a report for data found in your BigQuery dataset. You want to execute a query in BigQuery, but you suspect it will return a large chunk of records. You need to find out how much your query would cost before running it, especially since you are using on-demand pricing. What should you do?
- Execute a `SELECT COUNT (*)` query against your BigQuery dataset to get an idea of the total number of records your query will look through. Convert the total number of records to dollars using the Pricing Calculator.
- Switch to Flat-Rate pricing and run the query. Once done, change it back to on-demand pricing to avoid any additional cost.
- Use Cloud Shell to execute a dry run query to determine the number of bytes read for the query. Utilize the Pricing Calculator to convert that bytes estimate to dollars.
- Utilize Cloud Shell to execute a dry run query to determine the number of bytes returned by your query. Utilize the Pricing Calculator to convert that bytes estimate to dollars.

*Wrong pick: Option 4 ("bytes returned") instead of Option 3 ("bytes read"). BigQuery on-demand pricing bills by bytes read/scanned—not bytes returned—and a dry run (`bq query --dry_run`) only estimates bytes read without executing the query, so it cannot determine bytes returned.*
**Answer: Use Cloud Shell to execute a dry run query to determine the number of bytes read for the query. Utilize the Pricing Calculator to convert that bytes estimate to dollars.**

#### 10 - Compute Engine SSH (OS Login & IAP) - hazy
Your organization enforces an Organization Policy that forbids external IP addresses on Compute Engine VMs. Administrators must be able to SSH into Linux VMs in `us-central1` without standing up a bastion host, using IAM-managed Linux identities that automatically revoke SSH access when a user leaves the team. Which two configurations should you implement? (Choose two)
- A. Enable OS Login (`enable-oslogin=TRUE`) and grant administrators `roles/compute.osLogin` or `roles/compute.osAdminLogin`.
- B. Create a VPC firewall ingress rule allowing TCP port `22` from `35.235.240.0/20` and grant administrators `roles/iap.tunnelResourceAccessor`.
- C. Store each administrator's SSH public key in project-wide metadata and connect via Cloud NAT.
- D. Enable Private Google Access on the subnet and create a VPC firewall ingress rule allowing TCP port `22` from `199.36.153.8/30`.
- E. Enable interactive serial console access (`serial-port-enable=TRUE`) on all production VMs as the primary SSH channel.

*Hazy note: Got A and B after reviewing SSH basics — remember the two-layer pattern for secure SSH to private VMs without a bastion host: (1) **OS Login** (`enable-oslogin=TRUE` + `roles/compute.osLogin` or `roles/compute.osAdminLogin`) ties Linux SSH identities to the **IAM layer** so revoking IAM immediately revokes SSH; (2) **IAP TCP Forwarding** (`roles/iap.tunnelResourceAccessor` + firewall ingress TCP `22` from `35.235.240.0/20`) provides the IAM-authenticated tunnel into private VMs without public IPs or a bastion host. (`Cloud NAT` and `Private Google Access` / `199.36.153.8/30` are outbound-only, and Serial Console is emergency recovery.)*
**Answers: A and B.**

#### 11 - Cloud Storage Dual-Region & Turbo Replication - hazy
Your compliance team requires an object storage bucket in the United States that keeps data strictly inside `us-central1` and `us-east1` and guarantees a 15-minute Recovery Point Objective (RPO) SLA for newly written objects across the two regions. How should you create the bucket?
- A. Create a Multi-region bucket in `US` with `--rpo=ASYNC_TURBO`.
- B. Create a configurable Dual-region bucket with `--location=us --placement=us-central1,us-east1 --rpo=ASYNC_TURBO`.
- C. Create two Regional buckets (`us-central1` and `us-east1`) and run `gcloud storage rsync` every 15 minutes from Cloud Scheduler.
- D. Create a Regional bucket in `us-central1` and enable Object Versioning and Soft Delete.

*Hazy note: Got B after reviewing `--rpo=ASYNC_TURBO` — **RPO** (Recovery Point Objective) is the max data loss tolerated in time, and replication is the mechanism that achieves it. The `--rpo=ASYNC_TURBO` flag enables **Turbo Replication** (guaranteed 15-minute RPO SLA for newly written objects), which is supported **only on Dual-region buckets** (never Multi-region or single-Region). Use a configurable dual-region (`--location=us --placement=us-central1,us-east1`) to pin data strictly to two specific regions.*
**Answer: B — Create a configurable Dual-region bucket with `--location=us --placement=us-central1,us-east1 --rpo=ASYNC_TURBO`.**

#### 12 - Workload Identity Federation for GKE
An application running inside a GKE Standard cluster (`my-cluster`, project `my-proj`) needs to read objects from a Cloud Storage bucket using a dedicated Google Cloud service account (`app-gsa@my-proj.iam.gserviceaccount.com`) without mounting static JSON keys as Kubernetes Secrets. You have already enabled `--workload-pool=my-proj.svc.id.goog` on the cluster and `--workload-metadata=GKE_METADATA` on its node pool, and granted `app-gsa` `roles/storage.objectViewer` on the bucket. Which two remaining steps are required to bind Kubernetes ServiceAccount `app-ksa` in namespace `prod` to `app-gsa`? (Choose two)
- A. Grant `roles/iam.workloadIdentityUser` on `app-gsa@my-proj.iam.gserviceaccount.com` to `serviceAccount:my-proj.svc.id.goog[prod/app-ksa]`.
- B. Annotate the Kubernetes ServiceAccount `app-ksa` in namespace `prod` with `iam.gke.io/gcp-service-account=app-gsa@my-proj.iam.gserviceaccount.com`.
- C. Grant `roles/iam.serviceAccountKeyAdmin` on `app-gsa` to the GKE node service account.
- D. Add `--scopes=storage-ro` to the existing node pool using `gcloud container node-pools update`.
- E. Create a Kubernetes `Secret` of type `Opaque` containing `app-gsa`'s email address and mount it at `/var/run/secrets/gcp`.

*Wrong pick: A and C — Got A right, but picked C (`roles/iam.serviceAccountKeyAdmin` is for managing static JSON keys, which Workload Identity Federation eliminates, and shouldn't be granted to the shared GKE node SA). Remember the two-way handshake for GKE Workload Identity Federation: (1) GCP IAM side (A) grants `roles/iam.workloadIdentityUser` on the GSA to `serviceAccount:PROJECT_ID.svc.id.goog[NAMESPACE/KSA_NAME]`; (2) Kubernetes side (B) annotates the KSA with `iam.gke.io/gcp-service-account=<GSA_EMAIL>`.*
**Answers: A and B.**

#### 13 - Cloud Billing Accounts Across Organizations (Single Invoice)
Your company is in the process of merging with another company that also uses GCP as its cloud infrastructure. Both companies manage hundreds of GCP projects and have their own billing accounts. Your company's finance officer asked you to consolidate the costs for both GCP Organizations into a single invoice and submit it by tomorrow. What should you do?
- Create a BigQuery dataset and configure both Organizations to export their billing data into the same dataset.
- Configure a third GCP Organization linked to a new billing account. Migrate the projects of both Organizations into the newly created Organization by creating a support case to Google. Configure the projects to use the newly created billing account.
- Attach your Organization's billing account to the projects of the other Organization.
- Open a support case to Google to migrate the projects of the other company into your Organization. Link your billing account to your Organization.

*Wrong pick: Option 1 (BigQuery billing export) — Exporting billing data to BigQuery only consolidates reporting/analytics data; each Cloud Billing account still generates its own separate invoice. Cloud Billing accounts are independent of Organizations, so attaching your billing account to the other Organization's projects immediately produces a single invoice without migrating hundreds of projects overnight. (Note: Options 2 and 4 are also dated—org-to-org project migration is now self-service via Resource Manager/Console/`gcloud`, no Google support case required.)*
**Answer: Attach your Organization's billing account to the projects of the other Organization.**

#### 14 - Subnet Expansion (CIDR Prefix Length) & GKE Master Authorized Networks
A production subnet `prod-us-central` (`10.20.0.0/24`) in a custom-mode VPC is running out of IPv4 addresses. It hosts VMs and a GKE cluster with Master Authorized Networks enabled. You need to quadruple the available IPv4 space with zero downtime. What should you do?
- A. Run `gcloud compute networks subnets expand-ip-range prod-us-central --region=us-central1 --prefix-length=22` and add the expanded CIDR to the GKE cluster's master authorized networks.
- B. Run `gcloud compute networks subnets expand-ip-range prod-us-central --region=us-central1 --prefix-length=26`.
- C. Create a new `/22` subnet, migrate all VMs and GKE nodes to it, and delete `prod-us-central`, because GCP subnets cannot be resized in place.
- D. Convert the custom-mode VPC back to auto mode so GCP automatically assigns a larger `/20` range.

*Wrong pick: B — Smaller CIDR prefix length = BIGGER subnet (free host bits = `32 - N`, total IPs = `2^(32 - N)`). Going `/24` (256 IPs) → `/22` (1,024 IPs) quadruples IP space in place with zero downtime; `/26` (64 IPs) tries to shrink the subnet, which GCP does not support. Also remember: when GKE **Master Authorized Networks** (the CIDR IP allowlist protecting the GKE control plane API) is enabled, you must add the expanded `/22` CIDR to the allowlist. (Bonus: VPC conversion is one-way Auto → Custom only.)*
**Answer: A — Expand in place with `--prefix-length=22` and add the expanded CIDR to GKE Master Authorized Networks.**

#### 15 - Custom IAM Roles (Org/Project Only & `--stage=DISABLED`)
You need to create a custom IAM role that will be assigned to teams working across three different projects located inside the `Finance` folder. You also want to temporarily suspend all bindings of this custom role during an audit without deleting it. Which approach aligns with GCP IAM rules?
- A. Create the custom role directly at the `Finance` folder level and delete it during the audit, then undelete it within 30 days.
- B. Create the custom role at the **Organization** level (since custom roles cannot be defined at the Folder level), and set `--stage=DISABLED` during the audit to inactivate all bindings without deleting the role.
- C. Create the custom role at the `Finance` folder level and set `--stage=DEPRECATED` to immediately block all bindings during the audit.
- D. Create a custom role in one project and share it with the other two projects via a folder IAM allow policy.

*Wrong pick: C — Two GCP Custom IAM Role rules: (1) Custom roles can **only** be created at the **Organization** or **Project** level—never at the **Folder** level (and project-level custom roles cannot be shared across other projects). (2) `--stage=DISABLED` actively suspends all bindings without deleting the role, whereas `--stage=DEPRECATED` is informational only and does not block permissions. (Bonus: deleted custom roles only have a **7-day** undelete window, not 30 days.)*
**Answer: B — Create the custom role at the Organization level and set `--stage=DISABLED` during the audit.**

#### 16 - Cloud Storage Autoclass, Lifecycle Rules & Soft Delete
A team enabled **Autoclass** (terminal class `ARCHIVE`) on a Cloud Storage bucket to automate tiering for unpredictable access patterns. Now they want to add an Object Lifecycle Management rule that transitions objects older than 15 days to Nearline and deletes objects older than 7 years. They also complain that a high-churn staging bucket has unexpected storage bills even though nightly scripts delete all files immediately after processing. Which statement accurately addresses both issues?
- A. Autoclass blocks Lifecycle `SetStorageClass` / `matchesStorageClass` rules (only `Delete` rules are allowed); on the staging bucket, **Soft Delete** is enabled by default for 7 days and bills for deleted objects, so disable Soft Delete (`--clear-soft-delete`) on the staging bucket.
- B. Autoclass allows `SetStorageClass` rules to run alongside it; on the staging bucket, Archive retrieval fees are causing the charges.
- C. Autoclass waives storage charges on objects under 128 KiB; on the staging bucket, disable Uniform Bucket-Level Access to stop delete charges.
- D. Autoclass cannot be combined with any Lifecycle rules including `Delete`; on the staging bucket, enable Bucket Lock to purge deleted objects faster.

*Wrong pick: D — Both halves of D are backwards: (1) **Autoclass** automatically tiers unaccessed objects (30d → Nearline, 90d → Coldline, 365d → Archive) and waives retrieval/early-deletion fees; it blocks Lifecycle `SetStorageClass` / `matchesStorageClass` rules, **but `Delete` lifecycle rules ARE allowed**. (2) **Soft Delete** is enabled by default (7 days) on new buckets and continues billing storage for deleted objects—disable it (`--clear-soft-delete`) on high-churn staging buckets. **Bucket Lock** prevents deletion rather than purging faster.*
**Answer: A — Autoclass allows `Delete` lifecycle rules only (blocks `SetStorageClass`), and Soft Delete (7d default) causes storage charges on deleted staging objects until disabled with `--clear-soft-delete`.**

#### 17 - File & HPC Storage Selection (NetApp Volumes vs. Managed Lustre vs. Filestore)
A media and AI engineering team needs two distinct shared file storage solutions on GCP:
1. A shared **SMB 3.0** file share with instant space-efficient snapshots and cross-region replication for Windows application servers.
2. A **POSIX-compliant parallel file system** delivering multi-TB/s throughput directly to a large GPU training cluster without starving accelerators.
Which pair of services should you select?
- A. Filestore Enterprise for #1; Cloud Storage FUSE for #2
- B. Google Cloud NetApp Volumes for #1; Google Cloud Managed Lustre for #2
- C. Cloud Storage FUSE for #1; Filestore Regional for #2
- D. Google Cloud Managed Lustre for #1; Google Cloud NetApp Volumes for #2

*Wrong pick: A — Know the GCP file storage trigger words: **Filestore** is **NFS-only** (no SMB 3.0); **Google Cloud NetApp Volumes** provides **SMB 3.0 + NFS** with instant snapshots and cross-region replication (#1); **Google Cloud Managed Lustre** is a managed **POSIX parallel file system** delivering multi-TB/s throughput for GPU/TPU AI training & HPC (#2); **Cloud Storage FUSE** mounts GCS buckets as a folder but is not fully POSIX-compliant or a parallel HPC file system.*
**Answer: B — Google Cloud NetApp Volumes for #1; Google Cloud Managed Lustre for #2.**

#### 18 - IaC & Kubernetes Tool Selection (Config Connector / Config Controller) - hazy
A platform engineering team is already standardized on Kubernetes and GitOps (Argo CD / Config Sync) on GKE. They want developers to declare both Kubernetes Deployments and their backing GCP resources (Cloud SQL instances, Pub/Sub topics, IAM bindings) as Kubernetes YAML manifests with continuous drift reconciliation. Which tool best fits this requirement?
- A. Helm
- B. Cloud Foundation Fabric FAST
- C. Config Connector (or Config Controller)
- D. Cloud Deployment Manager

*Wrong/hazy pick: D — Know how GCP's IaC/packaging tools divide up: **Config Connector** (or **Config Controller**, which bundles Config Connector + Config Sync + Policy Controller) is the Kubernetes add-on that exposes GCP resources as **Kubernetes CRDs** with continuous drift reconciliation; **Helm** is a Kubernetes app package manager (charts for K8s apps only, not GCP infra); **Cloud Foundation Fabric FAST** is a multi-stage **Terraform** enterprise landing-zone toolkit; **Cloud Deployment Manager** is legacy/deprecated (superseded by Terraform/Infrastructure Manager and Config Connector).*
**Answer: C — Config Connector (or Config Controller).**

#### 19 - Load Balancing & Network Service Tiers (Passthrough vs. Proxy vs. Application LB)
You are deploying two external-facing workloads on Google Cloud:
1. A single-region **UDP** gaming server in `us-central1` where backend VMs must see the exact original client IP address without proxy termination.
2. A global public **HTTPS** web storefront serving users across North America, Europe, and Asia from a single anycast IP address with Cloud CDN and Cloud Armor.
Which Load Balancers and Network Service Tiers should you select?
- A. Workload #1: Regional External **Passthrough Network Load Balancer** (Standard or Premium tier). Workload #2: Global External **Application Load Balancer** (**Premium Tier** required).
- B. Workload #1: Global External **Proxy Network Load Balancer** (Standard Tier). Workload #2: Global External **Application Load Balancer** (Standard Tier).
- C. Workload #1: Regional External **Application Load Balancer**. Workload #2: Global External **Passthrough Network Load Balancer**.
- D. Workload #1: Internal **Passthrough Network Load Balancer** with Global Access. Workload #2: Regional External **Application Load Balancer** (Premium Tier).

*Wrong pick: D — Both halves of D miss the exposure/scope requirements: (1) Workload #1 is **external-facing**, so an **Internal** Passthrough Network LB (private RFC 1918 VPC IP only) won't serve internet players—you need a **Regional External Passthrough Network LB** (handles raw **UDP** via Direct Server Return so VMs see the exact original client IP; always regional). (2) Workload #2 needs a **global** multi-region HTTPS storefront behind a **single anycast IP** with Cloud CDN and Cloud Armor—requiring a **Global External Application LB** on **Premium Tier** (Standard Tier only supports regional external LBs; Application LBs are HTTP(S) only; Proxy Network LBs are TCP/SSL only, no UDP).*
**Answer: A — Regional External Passthrough Network LB (Standard or Premium tier) for #1; Global External Application LB (Premium Tier required) for #2.**

#### 20 - Ops Agent, Metrics Scope & Log-Based Counter Metrics - hazy
Your ops team manages 40 Linux Compute Engine VMs across three projects. They notice two gaps:
1. Cloud Monitoring shows VM CPU utilization, but **guest OS memory usage and disk space** metrics are missing.
2. They want an alert to fire if a specific application error string occurs **more than 15 times in 5 minutes** across all three projects.
What should you configure?
- A. Install the legacy `stackdriver-agent` on all VMs for #1, and create a **log-based alerting policy** in each project for #2.
- B. Install the **Ops Agent** on all VMs for #1; create a **log-based counter metric** plus a **metric-based alerting policy** inside a central **Metrics Scope** covering all three projects for #2.
- C. Enable VPC Flow Logs on the subnet for #1; create a single **log-based alerting policy** on the central Metrics Scope for #2.
- D. Enable Cloud Profiler on the VMs for #1; query `_Required` logs every 5 minutes via Cloud Scheduler for #2.

*Hazy note: Picked B after checking what **Ops Agent** does — out of the box, Cloud Monitoring only captures hypervisor-level VM metrics (CPU, disk I/O, network), so collecting **guest OS memory usage, disk space, and VM log files** requires installing the **Ops Agent** (unified metrics + logs agent replacing deprecated `stackdriver-agent` and `google-fluentd`; VM SA needs `roles/monitoring.metricWriter` + `roles/logging.logWriter`). Also remember the alerting distinction: **log-based alerting policies** fire on individual log entries and are single-project only—they cannot compute counts/rates over a window across projects. For **">15 times in 5 minutes across 3 projects"**, create a **log-based counter metric** paired with a **metric-based alerting policy** in a central **Metrics Scope**.*
**Answer: B — Install the Ops Agent on all VMs; create a log-based counter metric + metric-based alerting policy inside a central Metrics Scope covering all three projects.**

#### 21 - GKE Artifact Registry Image Pulls & `kubectl` Auth Plugin
You created a new GKE Standard cluster in an organization created in 2025 with a dedicated custom node service account (`gke-node-sa@app-proj.iam.gserviceaccount.com`). When you deploy a Pod referencing an image in Artifact Registry (`us-central1-docker.pkg.dev/shared-reg/apps/web:v1`), the Pod fails with `ImagePullBackOff` / `403 Forbidden`. Additionally, a new engineer gets an authentication plugin error when running `kubectl get pods` locally. What are the two root causes?
- A. The GKE Pod's Kubernetes ServiceAccount is missing `roles/artifactregistry.reader`, and the engineer needs `docker login`.
- B. The node service account `gke-node-sa` is missing `roles/artifactregistry.reader` on the Artifact Registry repository (or project), and the engineer needs `gke-gcloud-auth-plugin` installed alongside `kubectl` + `gcloud container clusters get-credentials`.
- C. The GKE cluster must be recreated as Autopilot to pull from another project, and the engineer needs `roles/owner`.
- D. Artifact Registry requires public `allUsers` access for cross-project GKE pulls, and the engineer needs `--internal-ip`.

*Wrong pick: A — Two GKE mechanics to keep straight: (1) Container image pulls are performed by the **node's kubelet** using the **GKE node's IAM service account** (`gke-node-sa`), **not** the Pod's Kubernetes ServiceAccount (the Pod isn't running yet). Grant `roles/artifactregistry.reader` to `gke-node-sa` on the Artifact Registry repo or project (especially with custom node SAs and post–May 2024 orgs that don't auto-grant broad default roles). (2) Local `kubectl` authentication to GKE (Kubernetes 1.26+) requires **`gke-gcloud-auth-plugin`** installed alongside `kubectl` + `gcloud container clusters get-credentials`—not `docker login` (which is only for local Docker registry auth).*
**Answer: B — Grant `roles/artifactregistry.reader` to the node service account `gke-node-sa`, and install `gke-gcloud-auth-plugin` alongside `kubectl` + `gcloud container clusters get-credentials`.**

#### 22 - GPUs vs. TPUs & GCE Accelerator Launch Flags
Your ML team is planning two compute workloads:
1. Fine-tuning a custom PyTorch model containing custom CUDA kernels and frequent control-flow branching on an `a3-highgpu-1g` Compute Engine VM.
2. Training a massive Transformer model dominated by large XLA matrix multiplications with huge batch sizes over several weeks using no custom ops in the main training loop.
Which accelerator choices and GCE launch configuration are correct?
- A. Use **GPUs** for #1 (`--machine-type=a3-highgpu-1g` with `--maintenance-policy=TERMINATE`, and **do not** pass `--accelerator` because GPUs are pre-attached on A3); use **Cloud TPUs** for #2 (also with `--maintenance-policy=TERMINATE`).
- B. Use **GPUs** for #1 (`--machine-type=a3-highgpu-1g --accelerator=type=nvidia-h100-80gb,count=1 --maintenance-policy=MIGRATE`); use **Cloud TPUs** for #2.
- C. Use **Cloud TPUs** for #1 (because custom CUDA ops compile natively to MXUs) and **GPUs** for #2.
- D. Use **GPUs** for both with `--maintenance-policy=MIGRATE` so neither training job interrupts during host maintenance.

*Wrong pick: B — Got the GPU (#1: custom CUDA kernels & frequent branching) vs. Cloud TPU (#2: massive XLA matrix multiplications, large batch sizes, no custom ops) split right, but missed two Compute Engine accelerator rules: (1) GPU and TPU VMs (and Spot VMs) **cannot live migrate**, so GCP requires `--maintenance-policy=TERMINATE` (`MIGRATE` fails); (2) on modern accelerator-optimized machine series (`A2`, `A3`, `A4`, `G2`, `G4`), GPUs are pre-attached by `--machine-type`—do **not** pass `--accelerator` (which is legacy `N1`-only).*
**Answer: A — GPUs for #1 (`--machine-type=a3-highgpu-1g`, `--maintenance-policy=TERMINATE`, no `--accelerator`) and Cloud TPUs for #2 (`--maintenance-policy=TERMINATE`).**

#### 23 - Compute Engine Backups & Cloning (Snapshots, Custom Images & Machine Images)
An operations engineer needs three Compute Engine backup/cloning mechanisms:
1. Automated nightly single-disk disaster-recovery backups retained for 14 days that survive source disk deletion.
2. A fast, in-place rollback point taken right before a risky schema patch on a disk (accepting that it does not protect against disk deletion or zonal outages).
3. A crash-consistent point-in-time clone of an existing VM along with all 3 of its attached disks, labels, and metadata.
Which trio matches requirements #1, #2, and #3?
- A. #1 Archive Snapshot + Snapshot Schedule; #2 Standard Snapshot; #3 Custom Image
- B. #1 **Standard Snapshot + Snapshot Schedule** (`--max-retention-days=14`); #2 **Instant Snapshot**; #3 **Machine Image**
- C. #1 Instant Snapshot + Snapshot Schedule; #2 Archive Snapshot; #3 Instance Template
- D. #1 Custom Image + Snapshot Schedule; #2 Machine Image; #3 Regional Persistent Disk

*Wrong pick: D — Know the 5 GCE backup/cloning options: (1) **Standard Snapshot** is the **only** snapshot type that supports **Snapshot Schedules** and survives source disk deletion for DR; (2) **Instant Snapshot** is local to the disk/zone for second-scale in-place rollback (deleted if the source disk is deleted); (3) **Archive Snapshot** is cold multi-year compliance retention (no schedules); (4) **Custom Image** captures a single **boot disk** (golden image for VMs/MIG templates); (5) **Machine Image** captures an **entire VM** including all attached disks, labels, and metadata (not usable in MIG templates).*
**Answer: B — #1 Standard Snapshot + Snapshot Schedule; #2 Instant Snapshot; #3 Machine Image.**

#### 24 - Static Route Ordering (LPM vs. Priority) & Cloud NAT vs. Private Google Access
A VPC has two custom static routes:
- Route 1: destination `10.50.0.0/16`, priority `100`, next hop `gw-a`
- Route 2: destination `10.50.4.0/24`, priority `1000`, next hop `gw-b`

In the same VPC, private VMs (no external IPs) need to download OS patches from third-party public Ubuntu repositories on the internet, while still blocking unsolicited inbound internet connections. Where will traffic destined for `10.50.4.25` be routed, and what enables outbound OS patching?
- A. Routed to `gw-a` (lower priority wins first); enable **Private Google Access** for Ubuntu repos.
- B. Routed to `gw-b` (**Longest Prefix Match** `/24` beats `/16` before priority is compared); configure **Cloud NAT** (Public NAT on a regional Cloud Router) for third-party internet egress.
- C. Routed via ECMP across `gw-a` and `gw-b`; assign ephemeral external IPs to the VMs.
- D. Routed to `gw-b`; enable **Private Google Access** on the subnet for third-party Ubuntu repos.

*Wrong pick: A — Two core GCP networking rules: (1) **Longest Prefix Match (LPM)** ALWAYS beats route `--priority` (`/24` beats `/16` even with priority `1000` vs `100`); priority only breaks ties between identical destination CIDRs. (2) **Private Google Access (PGA)** only reaches Google APIs (`*.googleapis.com`)—for private VMs reaching **third-party public internet endpoints** (Ubuntu repos, `apt`, GitHub) without inbound exposure, use **Public Cloud NAT** on a regional Cloud Router.*
**Answer: B — Routed to `gw-b` (LPM `/24` beats `/16`) and configure Public Cloud NAT for third-party internet egress.**

#### 25 - Encrypting Cloud Interconnect (HA VPN over Interconnect / MACsec) - hazy
Your enterprise is connecting its on-premises data center to Google Cloud via a 10 Gbps **Dedicated Interconnect** link. Security compliance requires all traffic traversing the physical interconnect circuit to be **encrypted in transit**. What should you do?
- A. Do nothing; Dedicated Interconnect encrypts all traffic with IPsec by default.
- B. Layer **HA VPN over Cloud Interconnect** (L3 IPsec) or enable **MACsec** (L2 encryption on supported Dedicated Interconnect links).
- C. Enable Private Google Access on the VPC subnet to encrypt Interconnect traffic.
- D. Replace Dedicated Interconnect with VPC Network Peering to the on-premises router.

*Wrong/hazy pick: C — Private ≠ Encrypted: **Cloud Interconnect** (Dedicated or Partner) provides a private physical link off the public internet, **but is NOT encrypted by default**. Encrypt it with **HA VPN over Cloud Interconnect** (L3 IPsec) or **MACsec** (L2 encryption on supported Dedicated Interconnect links). **Private Google Access (C)** only lets private GCP VMs call Google APIs (`*.googleapis.com`), and **VPC Peering (D)** only connects two GCP VPCs.*
**Answer: B — Layer HA VPN over Cloud Interconnect (L3 IPsec) or enable MACsec (L2 encryption).**

#### 26 - Workforce Identity Federation vs. GCDS vs. Workload Identity Federation
Your company uses Microsoft Entra ID for 10,000 employees and contractors. Leadership wants those human users to sign in to the Google Cloud Console and `gcloud` using their existing Entra ID credentials **without syncing user accounts into Cloud Identity** and without purchasing Google Workspace licenses. Which service should you configure?
- A. Workload Identity Federation (project-level pool)
- B. Google Cloud Directory Sync (GCDS)
- C. **Workforce Identity Federation** (organization-level pool with an OIDC or SAML 2.0 provider)
- D. Cloud Identity manual CSV import with SAML SSO

*Wrong pick: B — **GCDS** (*Google Cloud Directory Sync*) syncs on-prem AD/LDAP accounts **into Cloud Identity**, violating the sync-less requirement. Keep the 3-way split straight: **Workforce Identity Federation** (Org-level pool) = **human users** signing in from an external IdP (Entra ID, Okta) **without** syncing into Cloud Identity; **Workload Identity Federation** (Project-level pool) = **non-human workloads** (GitHub Actions, CI/CD, AWS/Azure apps); **GCDS** = syncs on-prem AD/LDAP users **into** Cloud Identity.*
**Answer: C — Workforce Identity Federation (organization-level pool with an OIDC or SAML 2.0 provider).**

#### 27 - Database Fleet Health & Diagnostics (Database Center, Cloud Trace & Query Insights)
Your SRE team operates dozens of Cloud SQL, AlloyDB, Spanner, and Firestore databases across 12 projects, plus microservices on Cloud Run. They want:
1. A single AI-assisted dashboard to check database fleet health, backup gaps, and NIST 800-53 compliance across all 12 projects.
2. A tool to find which microservice hop is adding 800 ms of latency to checkout requests.
3. A tool to identify missing indexes on a slow Cloud SQL PostgreSQL database.
Which trio of tools matches requirements #1, #2, and #3?
- A. #1 **Database Center**; #2 **Cloud Trace**; #3 **Query Insights & Index Advisor**
- B. #1 Cloud Profiler; #2 Personalized Service Health; #3 Cloud Asset Inventory
- C. #1 BigQuery Studio; #2 Cloud Profiler; #3 Active Assist Idle VM Recommender
- D. #1 Cloud Hub; #2 VPC Flow Logs; #3 Managed Service for Prometheus

*Wrong pick: D — Know the diagnostic/observability trigger words: (1) **Database Center** = AI-assisted multi-engine DB fleet dashboard across projects for health, backup gaps, and **NIST 800-53** compliance (not Cloud Hub, which is general app-centric ops); (2) **Cloud Trace** = distributed request latency across microservice hops (not VPC Flow Logs, which only sample network packets, and not Cloud Profiler, which inspects in-process CPU/heap flame graphs); (3) **Query Insights & Index Advisor** = slow SQL query diagnostics & missing index recommendations on Cloud SQL/AlloyDB/Spanner (not Managed Service for Prometheus, which collects time-series metrics).*
**Answer: A — #1 Database Center; #2 Cloud Trace; #3 Query Insights & Index Advisor.**

#### 28 - Organization Bootstrap Defaults (`projectCreator` & `billing.creator`)
Your company uses Google Workspace (`example.com`) and just provisioned its Google Cloud Organization resource. Within days, you discover that individual developers across the company have created unauthorized projects and personal self-serve Cloud Billing accounts inside the corporate Organization. Why did this happen, and how should you enforce centralized provisioning?
- A. When a traditional domain-backed Organization is created, all domain users (`domain:example.com`) are granted `roles/resourcemanager.projectCreator` and `roles/billing.creator` at the Organization level by default; remove those domain-wide bindings and grant them only to a designated provisioning group or automation service account.
- B. Google Workspace automatically grants every domain user `roles/resourcemanager.organizationAdmin`; downgrade domain users to `roles/viewer` in the Google Admin console.
- C. Standalone Organizations are automatically linked to every employee's corporate email; enforce `constraints/compute.vmExternalIpAccess` to stop project creation.
- D. Cloud Identity automatically creates one project per user via GCDS; disable the Cloud Resource Manager API at the Organization root.

*Wrong pick: B — Domain users do **not** receive `roles/resourcemanager.organizationAdmin` by default (only the Google Workspace/Cloud Identity Super Admin can delegate Organization Admin explicitly), and GCP IAM roles are managed in Cloud IAM rather than via Google Admin console. Instead, when a traditional domain-backed GCP Organization is created, Google automatically grants `roles/resourcemanager.projectCreator` and `roles/billing.creator` to the entire domain (`domain:example.com`) at the Org level so existing workflows keep working; remove both domain-wide bindings and restrict them to a designated provisioning group or automation service account.*
**Answer: A — Remove the default domain-wide `roles/resourcemanager.projectCreator` and `roles/billing.creator` bindings at the Organization level and grant them only to a designated provisioning group or automation service account.**

#### 29 - Database & Cache Selection (AlloyDB, Bigtable & Memorystore for Valkey)
You are selecting managed data stores for three workloads in an e-commerce platform:
1. A core PostgreSQL operational database that requires 4× higher transactional throughput than standard PostgreSQL **plus** a built-in columnar engine to run real-time analytical queries (HTAP) on live tables without ETL lag.
2. An IoT telemetry pipeline ingesting 2 million single-key sensor events per second at single-digit millisecond latency, scaling horizontally to petabytes.
3. A new sub-millisecond shopping-cart cache needing open-source Redis-protocol compatibility and Private Service Connect, avoiding deprecated caching engines.
Which trio of Google Cloud services should you select?
- A. #1 **AlloyDB for PostgreSQL**; #2 **Cloud Bigtable**; #3 **Memorystore for Valkey**
- B. #1 Cloud SQL Enterprise; #2 Firestore in Datastore mode; #3 Memorystore for Memcached
- C. #1 BigQuery; #2 Cloud Spanner; #3 Cloud Storage FUSE
- D. #1 Cloud Spanner; #2 AlloyDB for PostgreSQL; #3 Memorystore for Memcached

*Wrong pick: C — All three choices in C mismatch the workload model: (1) **BigQuery** is an analytical data warehouse (OLAP-only), not a transactional PostgreSQL database—use **AlloyDB for PostgreSQL** for 4× Postgres OLTP throughput plus a built-in columnar engine (HTAP) without ETL lag (Cloud SQL Enterprise lacks the columnar HTAP engine); (2) **Cloud Spanner** is a globally consistent relational ACID SQL DB—for 2M single-key IoT writes/sec at single-digit-ms latency and petabyte scale, use **Cloud Bigtable** (wide-column NoSQL); (3) **Cloud Storage FUSE** mounts GCS buckets as a filesystem, not a sub-ms in-memory cache—use **Memorystore for Valkey** for open-source Redis-protocol compatibility + Private Service Connect (**Memorystore for Memcached** is deprecated for new builds).*
**Answer: A — #1 AlloyDB for PostgreSQL; #2 Cloud Bigtable; #3 Memorystore for Valkey.**

#### 30 - Native Cloud Billing Spend Cap Budgets
An AI prototyping team runs **only** the `Gemini API` inside a dedicated sandbox project `gemini-lab` (no Compute Engine, GKE, or BigQuery resources exist in the project). Finance wants Google Cloud to **natively pause** `Gemini API` usage automatically if monthly gross estimated list-price spend reaches $250, **without** writing custom Cloud Run functions or unlinking the billing account. Is this supported, and how should you configure it?
- A. No—budgets in Google Cloud can never pause usage natively under any circumstance; you must build a Pub/Sub + Cloud Run function billing unlinker.
- B. Yes—create an Organization-scoped spend cap budget across all folders and all GCP services for $250/quarter.
- C. Yes—create a native Cloud Billing **spend cap budget** scoped to the **single project** `gemini-lab` and the **single eligible API service** (`Gemini API`) on a **monthly** schedule.
- D. Yes—set a Cloud Monitoring metric alert on `billing/monthly_spend` with `--action=PAUSE_PROJECT`.

*Wrong pick: A — Standard (alerts-only) budgets still never stop spend (so general workloads like Compute Engine, GKE, BigQuery, multi-project, or folder/org scopes still require Budget → Pub/Sub → Cloud Run / Cloud Run function → disable billing / stop resources). However, Google Cloud now has a narrow exception: native **spend cap budgets** automatically pause usage at 100% gross estimated list-price spend **only** when scoped to a **single project** + **single eligible API service** (`Gemini API`, `Gemini Enterprise Agent Platform / Vertex AI`, `Cloud Run`, or `Cloud Run functions`) on a **monthly** schedule. Watch out for absolute distractors like "never pause usage natively under any circumstance."*
**Answer: C — Create a native Cloud Billing spend cap budget scoped to the single project `gemini-lab` and the single eligible API service (`Gemini API`) on a monthly schedule.**

#### 31 - VPC Peering Custom Routes, HA VPN / BGP & Internal LB Global Access - hazy
Your central `hub-vpc` in `us-central1` connects to an on-premises data center via HA VPN with dynamic BGP routes managed by Cloud Router. `hub-vpc` also hosts a regional Internal Application Load Balancer in `us-central1`. You establish VPC Network Peering between `hub-vpc` and `spoke-vpc` (which has workloads in `us-east1`). Two connectivity failures occur:
1. VMs in `spoke-vpc` can reach `hub-vpc` subnets, but **cannot** reach on-premises subnets learned over `hub-vpc`'s BGP session.
2. VMs in `us-east1` (and on-premises clients) **cannot** reach `hub-vpc`'s Internal Application Load Balancer in `us-central1`.
Which two actions resolve both issues? (Choose two)
- A. Enable `--export-custom-routes` on `hub-vpc`'s peering configuration and `--import-custom-routes` on `spoke-vpc`'s peering configuration (plus ensure on-prem return routes exist).
- B. Convert both `hub-vpc` and `spoke-vpc` to Auto-mode VPCs so BGP routes propagate transitively.
- C. Replace the Internal Application Load Balancer with a Regional External Passthrough Network Load Balancer on Standard Tier.
- D. Enable Global Access on the regional Internal Application Load Balancer in `us-central1`.
- E. Peer `spoke-vpc` to a third VPC so transitive VPC peering activates custom route exchange automatically.

*Hazy note: Needed to review **HA VPN** (managed IPsec VPN over the public internet with 2 redundant interfaces / 2+ tunnels for 99.99% SLA; requires dynamic **BGP** routing via **Cloud Router**, unlike legacy Classic VPN) and **BGP** (Border Gateway Protocol — dynamic route exchange between on-prem routers and Cloud Router; BGP routes count as **custom routes** in GCP). Remember the two fixes: (1) VPC Network Peering exchanges subnet routes automatically, **not** custom routes (static or BGP), so both sides must opt in (`--export-custom-routes` on `hub-vpc` + `--import-custom-routes` on `spoke-vpc`, plus return routes on-prem); (2) Regional Internal Load Balancers only accept same-region clients by default—enable **Global Access** to allow other regions (`us-east1`) and on-prem clients to reach them. Also note VPC Peering is strictly **non-transitive**, and Auto → Custom VPC conversion is one-way.*
**Answers: A and D.**
