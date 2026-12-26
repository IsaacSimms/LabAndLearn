# Google Cloud Associate Cloud Engineer (ACE) — Full 50-Question Practice Exam #2

## Exam Simulation Guide

- **Format:** 50 brand-new questions (44 single-select, 6 multi-select *"Choose two"*), shuffled across all four official blueprint domains with zero scenario overlap against [ace-practice-exam.md](./ace-practice-exam.md).
- **Recommended Timer:** **120 minutes (2 hours)** — ~2.4 minutes per question. Closed-book, no breaks.
- **Domain Blueprint Alignment:**
  - **Section 1 — Setting up a cloud solution environment (20%):** 10 questions
  - **Section 2 — Planning and implementing a cloud solution (30%):** 15 questions
  - **Section 3 — Ensuring the successful operation of a cloud solution (30%):** 15 questions
  - **Section 4 — Configuring access and security (20%):** 10 questions
- **Focus of Exam #2:** Probes complementary angles, day-2 operational traps, CLI edge cases, and newer blueprint capabilities grounded in [`docs/research/`](../research/) and [ACE-Exam-Guide.md](../../ACE-Exam-Guide.md).
- **How to use:** Record all 50 answers before checking **Part 2: Answer Key & Explanations**, then grade yourself by domain using **Part 3: Domain Scoring Worksheet**.

---

## Part 1: Practice Exam Questions (Q1–Q50)

### Question 1
You are containerizing two internal backend workloads and want serverless container management with minimal operational overhead:
1. A continuous stream worker that connects outbound to a Managed Service for Apache Kafka cluster (or Pub/Sub pull subscription) to consume records 24/7 and **does not listen on any HTTP port**.
2. A nightly financial reconciliation script that processes batch records for 25 minutes and then exits with status code `0`.

Which pair of Cloud Run resource types should you deploy?

- **A.** Cloud Run Services for #1; Cloud Run Instances for #2
- **B.** Cloud Run Jobs for #1; Cloud Run Services with `--no-allow-unauthenticated` for #2
- **C.** Cloud Run functions (1st gen) for #1; Cloud Run Worker pools for #2
- **D.** Cloud Run **Worker pools** for #1; Cloud Run **Jobs** for #2

### Question 2
Your company uses Google Workspace (`example.com`) and just provisioned its Google Cloud Organization resource. Within days, you discover that individual developers across the company have created unauthorized projects and personal self-serve Cloud Billing accounts inside the corporate Organization. Why did this happen, and how should you enforce centralized provisioning?

- **A.** When a traditional domain-backed Organization is created, all domain users (`domain:example.com`) are granted `roles/resourcemanager.projectCreator` and `roles/billing.creator` at the Organization level by default; remove those domain-wide bindings and grant them only to a designated provisioning group or automation service account.
- **B.** Google Workspace automatically grants every domain user `roles/resourcemanager.organizationAdmin`; downgrade domain users to `roles/viewer` in the Google Admin console.
- **C.** Standalone Organizations are automatically linked to every employee's corporate email; enforce `constraints/compute.vmExternalIpAccess` to stop project creation.
- **D.** Cloud Identity automatically creates one project per user via GCDS; disable the Cloud Resource Manager API at the Organization root.

### Question 3
Your operations team encounters three Compute Engine management issues in production:
1. A bad `/etc/ssh/sshd_config` edit locked administrators out of a Linux VM over SSH and IAP, and an engineer needs out-of-band interactive console access to fix the configuration.
2. A new Managed Instance Group (MIG) with an HTTP autohealing health check keeps terminating and recreating VMs every 45 seconds while their 3-minute startup script is still installing packages.
3. Security wants automated scheduled OS patch jobs, installed-package vulnerability inventory, and declarative package enforcement across 200 Windows and Linux VMs.

Which combination resolves all three issues?

- **A.** #1 Enable Private Google Access; #2 Lower the CPU autoscaler target to `0.40`; #3 Deploy Config Connector on a GKE cluster.
- **B.** #1 Attach an external IP address to bypass `sshd`; #2 Convert the MIG to an Unmanaged Instance Group; #3 Run nightly `ssh` loops from Cloud Scheduler.
- **C.** #1 Set metadata `serial-port-enable=TRUE` and run `gcloud compute connect-to-serial-port <vm> --port=1`; #2 Increase `--initial-delay` on the MIG autohealing configuration beyond 180 seconds; #3 Enable **VM Manager** (`os-config` Patch, OS Inventory, and OS Policies).
- **D.** #1 Create an Instant Snapshot; #2 Disable the MIG health check permanently; #3 Install Cloud Profiler on all 200 VMs.

### Question 4
An engineer wanted to grant `roles/logging.viewer` to a new `group:auditors@example.com` on project `prod-core`. They wrote a 10-line `policy.json` containing **only** that single binding and ran `gcloud projects set-iam-policy prod-core policy.json`. Immediately afterward, CI pipelines and application admins lost access to `prod-core`. Why did this happen, and how should IAM allow policies be updated safely?

- **A.** `set-iam-policy` creates an IAM Deny policy whenever unspecified principals are omitted; run `gcloud iam policies delete` to undo it.
- **B.** `set-iam-policy` **replaces the entire allow policy** on the project, wiping out any existing bindings omitted from `policy.json`; use **`gcloud projects add-iam-policy-binding`** to append a single binding (or run `get-iam-policy`, preserve existing bindings plus the `etag` concurrency field, and then run `set-iam-policy`).
- **C.** JSON files are rejected by `set-iam-policy` and reset the project policy to empty; only YAML files preserve existing bindings.
- **D.** Granting `roles/logging.viewer` automatically revokes `roles/editor` and `roles/owner` on the same project.

### Question 5
You are selecting managed data stores for three workloads in an e-commerce platform:
1. A core PostgreSQL operational database that requires 4× higher transactional throughput than standard PostgreSQL **plus** a built-in columnar engine to run real-time analytical queries (HTAP) on live tables without ETL lag.
2. An IoT telemetry pipeline ingesting 2 million single-key sensor events per second at single-digit millisecond latency, scaling horizontally to petabytes.
3. A new sub-millisecond shopping-cart cache needing open-source Redis-protocol compatibility and Private Service Connect, avoiding deprecated caching engines.

Which trio of Google Cloud services should you select?

- **A.** #1 **AlloyDB for PostgreSQL**; #2 **Cloud Bigtable**; #3 **Memorystore for Valkey**
- **B.** #1 Cloud SQL Enterprise; #2 Firestore in Datastore mode; #3 Memorystore for Memcached
- **C.** #1 BigQuery; #2 Cloud Spanner; #3 Cloud Storage FUSE
- **D.** #1 Cloud Spanner; #2 AlloyDB for PostgreSQL; #3 Memorystore for Memcached

### Question 6
Workloads in your custom VPC `app-vpc` need two internal DNS resolution paths:
1. Queries for `*.corp.onprem.` must be sent over your HA VPN tunnel to on-premises Active Directory DNS resolvers `192.168.10.11` and `192.168.10.12`.
2. Queries for `*.mesh.internal.` must resolve against an existing Cloud DNS private zone hosted inside a shared-services VPC (`hub-vpc`) without duplicating DNS record sets.

What should you configure in Cloud DNS for `app-vpc`?

- **A.** Create two Public managed zones in `app-vpc` with `--dns-name="corp.onprem"` and `--dns-name="mesh.internal"` (no trailing dots).
- **B.** Create a **Peering zone** pointing to `192.168.10.11` for #1, and a **Forwarding zone** pointing to `hub-vpc` for #2.
- **C.** Edit `/etc/hosts` via startup scripts on all VMs because Cloud DNS cannot forward queries over HA VPN.
- **D.** Create a private **Forwarding zone** (`--dns-name="corp.onprem." --visibility=private --forwarding-targets=192.168.10.11,192.168.10.12`) for #1, and a private **Peering zone** (`--dns-name="mesh.internal." --visibility=private --target-network=hub-vpc`) for #2.

### Question 7
An AI prototyping team runs **only** the `Gemini API` inside a dedicated sandbox project `gemini-lab` (no Compute Engine, GKE, or BigQuery resources exist in the project). Finance wants Google Cloud to **natively pause** `Gemini API` usage automatically if monthly gross estimated list-price spend reaches $250, **without** writing custom Cloud Run functions or unlinking the billing account. Is this supported, and how should you configure it?

- **A.** No—budgets in Google Cloud can never pause usage natively under any circumstance; you must build a Pub/Sub + Cloud Run function billing unlinker.
- **B.** Yes—create an Organization-scoped spend cap budget across all folders and all GCP services for $250/quarter.
- **C.** Yes—create a native Cloud Billing **spend cap budget** scoped to the **single project** `gemini-lab` and the **single eligible API service** (`Gemini API`) on a **monthly** schedule.
- **D.** Yes—set a Cloud Monitoring metric alert on `billing/monthly_spend` with `--action=PAUSE_PROJECT`.

### Question 8 *(Choose two)*
Your central `hub-vpc` in `us-central1` connects to an on-premises data center via HA VPN with dynamic BGP routes managed by Cloud Router. `hub-vpc` also hosts a regional **Internal Application Load Balancer** in `us-central1`. You establish VPC Network Peering between `hub-vpc` and `spoke-vpc` (which has workloads in `us-east1`). Two connectivity failures occur:
1. VMs in `spoke-vpc` can reach `hub-vpc` subnets, but **cannot** reach on-premises subnets learned over `hub-vpc`'s BGP session.
2. VMs in `us-east1` (and on-premises clients) **cannot** reach `hub-vpc`'s Internal Application Load Balancer in `us-central1`.

Which two actions resolve both issues?

- **A.** Enable **`--export-custom-routes`** on `hub-vpc`'s peering configuration and **`--import-custom-routes`** on `spoke-vpc`'s peering configuration (plus ensure on-prem return routes exist).
- **B.** Convert both `hub-vpc` and `spoke-vpc` to Auto-mode VPCs so BGP routes propagate transitively.
- **C.** Replace the Internal Application Load Balancer with a Regional External Passthrough Network Load Balancer on Standard Tier.
- **D.** Enable **Global Access** on the regional Internal Application Load Balancer in `us-central1`.
- **E.** Peer `spoke-vpc` to a third VPC so transitive VPC peering activates custom route exchange automatically.

### Question 9
You are deploying a new microservice to a **GKE Autopilot** cluster (`prod-autopilot`, project `shop-prod`, project number `123456789012`). Pods run as Kubernetes ServiceAccount `checkout-ksa` in namespace `orders` and need read-only access to a Cloud Storage bucket `gs://shop-catalog` (which fully supports federated principals). Your security team wants to follow Google's current simplest Workload Identity Federation pattern **without** creating static JSON keys and **without** creating or managing an intermediate Google Cloud service account (GSA). What should you do?

- **A.** Enable `--workload-pool` manually on a new Autopilot node pool, create a GSA, and mount its key in a Kubernetes `Secret`.
- **B.** Annotate `checkout-ksa` with `iam.gke.io/gcp-service-account=123456789012-compute@developer.gserviceaccount.com`.
- **C.** Leverage Autopilot's built-in Workload Identity Federation and grant `roles/storage.objectViewer` directly on `gs://shop-catalog` to `principal://iam.googleapis.com/projects/123456789012/locations/global/workloadIdentityPools/shop-prod.svc.id.goog/subject/ns/orders/sa/checkout-ksa`.
- **D.** SSH into the Autopilot worker nodes and run `gcloud auth application-default login`.

### Question 10
Your compliance officer mandates that regulatory trade records written to `gs://brokerage-worm-archive` must be protected under SEC-style WORM (write-once-read-many) rules for **7 years** so that **no one**—not even a Project Owner, Organization Admin, or Google Support—can shorten retention or delete objects early. However, if a trade falls under an active legal subpoena, compliance must place a hold on that specific object that prevents deletion even past 7 years and **resets** the 7-year retention clock once the subpoena hold is released. Separately, an app team asks to disable Uniform Bucket-Level Access (UBLA) on a bucket where UBLA has been active for 120 days. Which statement is accurate?

- **A.** Enable Soft Delete for 7 years (soft-delete maximum is 10 years), use Temporary Holds to reset retention, and run `gcloud storage buckets update --no-uniform-bucket-level-access` after 120 days.
- **B.** Configure a 7-year retention policy and **lock** it (`--lock-retention-period`, which is irreversible and can only be increased), apply **event-based holds** to subpoenaed objects (resetting retention when released), and inform the app team that **UBLA becomes permanent after 90 consecutive days** and cannot be disabled.
- **C.** Enable Autoclass with terminal class `ARCHIVE` to enforce WORM immutability, and disable UBLA via an Organization Policy override.
- **D.** Encrypt objects with CMEK to block object deletion by Project Owners, and toggle UBLA off in the Google Cloud Console.

### Question 11
You are migrating a 3-node self-managed distributed consensus cluster onto Compute Engine in `us-central1`. Each node requires a stable internal IP address and a dedicated persistent data disk that must remain attached to that exact node identity if autohealing recreates a failed VM or when you roll out OS security updates. You also want fault isolation so creating or updating templates in `us-central1` has no global control-plane dependency, and a junior engineer asks to enable horizontal CPU autoscaling (`--min-num-replicas=3 --max-num-replicas=9`) on the group. Which architecture and constraint apply?

- **A.** Use an Unmanaged Instance Group with a global instance template, which supports autohealing and horizontal CPU autoscaling.
- **B.** Use a Regional **Stateful MIG** backed by a **regional instance template** (`--instance-template-region=us-central1`) with per-instance stateful disk and IP configs; reject horizontal autoscaling because **Stateful MIGs do not support horizontal autoscaling**.
- **C.** Use a Regional Stateless MIG with Spot VMs so persistent disks and internal IPs automatically reattach during horizontal scale-in/out.
- **D.** Use a Machine Image directly as the MIG's instance template and enable horizontal CPU autoscaling.

### Question 12
At the Organization root, an existing legacy list Organization Policy on `constraints/gcp.resourceLocations` allows `in:us-locations` and `in:eu-locations`, while explicitly **denying** `us-west1`. A folder admin configures a child policy on the `Media` folder that sets `inheritFromParent: true` and adds `us-west1` to `allowedValues`. Meanwhile, security wants to test a brand-new custom Organization Policy constraint across `Production` for two weeks to observe potential violations in Cloud Audit Logs **without blocking** any live deployments. What happens in both scenarios?

- **A.** Workloads in `Media` can now deploy to `us-west1` because child allows override parent denies when `inheritFromParent: true`; custom constraints must be tested in a separate Standalone Organization because dry-run mode does not exist.
- **B.** `inheritFromParent: true` resets the policy to Google's default; security should use IAM Recommender to simulate Organization Policies.
- **C.** Workloads in `Media` can deploy anywhere globally; security should apply the constraint with `--stage=DEPRECATED`.
- **D.** Deployments to `us-west1` in `Media` are **still denied** because merging policies via `inheritFromParent: true` always reconciles **deny over allow**; security should deploy the new Organization Policy in **dry-run mode** to audit violations before active enforcement.

### Question 13
You run a 3-replica `StatefulSet` (`db-0`, `db-1`, `db-2`) on a GKE Standard cluster (using `cos_containerd` Linux nodes) with per-Pod disks provisioned via `volumeClaimTemplates`. You need to answer three operational questions for a runbook:
1. Which Kubernetes `Service` configuration is required to give `db-0`, `db-1`, and `db-2` stable individual DNS records?
2. What happens to the underlying `PersistentVolumeClaims` (PVCs) if an operator scales the `StatefulSet` down from 3 replicas to 1 replica?
3. If an engineer SSHes onto a `cos_containerd` worker node to inspect low-level running containers directly on the node runtime, which CLI tool should they run?

- **A.** #1 A **Headless Service** (`clusterIP: None`); #2 The PVCs for `db-1` and `db-2` are **retained** (not automatically deleted, preventing accidental data loss); #3 **`crictl`** (not `docker`).
- **B.** #1 A `NodePort` Service; #2 Kubernetes immediately deletes the PVCs and wipes the Persistent Disks on scale-down; #3 `docker ps`.
- **C.** #1 An external `LoadBalancer` Service; #2 PVCs are converted into Instant Snapshots automatically; #3 `gcloud container pods list`.
- **D.** #1 A `ClusterIP` Service with sticky sessions; #2 Scaling down a `StatefulSet` is blocked until PVCs are deleted manually first; #3 `kubectl docker`.

### Question 14
Following a near-miss outage, your CISO requires a guardrail across the entire GCP Organization ensuring that **nobody**—not even users holding `roles/owner` or `roles/cloudsql.admin` on individual projects—can call `cloudsql.instances.delete`, **except** members of a dedicated emergency group `group:breakglass-dba@example.com`. What is the cleanest Google Cloud mechanism to enforce this?

- **A.** Remove `roles/owner` and `roles/cloudsql.admin` from all users in every project and replace them with `roles/viewer`.
- **B.** Create a child IAM allow policy on every project that revokes `cloudsql.instances.delete` for everyone except `group:breakglass-dba@example.com`.
- **C.** Enforce `constraints/compute.vmExternalIpAccess` at the Organization level with an exception tag.
- **D.** Attach an **IAM Deny policy** at the Organization level denying `cloudsql.instances.delete` for `principalSet://goog/public:all` while specifying `group:breakglass-dba@example.com` in **`exceptionPrincipals`**.

### Question 15
Your platform team is standardizing three Infrastructure-as-Code (IaC) and Kubernetes packaging workflows on Google Cloud:
1. Bootstrapping a complete enterprise GCP landing zone (organization setup, folder hierarchy, billing, Shared VPC networking, project factories, and per-stage least-privilege service accounts) from Google's opinionated multi-stage Terraform reference toolkit.
2. Executing Terraform blueprints as a managed GCP service via Cloud Build with automatic GCS state management (no external `backend` block) and pre-apply previews.
3. Packaging versioned, parameterized Kubernetes manifests into charts and pushing them as OCI artifacts into an Artifact Registry `--repository-format=docker` repository.

Which three tools correspond to #1, #2, and #3?

- **A.** #1 Cloud Deployment Manager; #2 Config Connector; #3 Kustomize
- **B.** #1 Application Design Center; #2 Cloud Workstations; #3 Terraform CLI
- **C.** #1 **Cloud Foundation Fabric FAST**; #2 **Infrastructure Manager** (`gcloud infra-manager`); #3 **Helm**
- **D.** #1 Config Controller; #2 Cloud Foundation Fabric FAST; #3 Docker Compose

### Question 16 *(Choose two)*
You are reviewing a disaster-recovery architecture diagram and need to verify which Google Cloud resources are **global**, **regional**, or **zonal** in scope. Which two statements classify every listed resource in their group accurately?

- **A.** **Regional resources:** VPC networks, classic VPC firewall rules, and Compute Engine VM instances.
- **B.** **Global resources:** VPC networks, classic VPC firewall rules, Standard disk snapshots, and Custom Images.
- **C.** **Zonal resources:** Subnets, Cloud NAT gateways, and Snapshot Schedules.
- **D.** **Global resources:** Subnets, Regional Managed Instance Groups, and Local SSDs.
- **E.** **Regional resources:** Subnets, Regional Managed Instance Groups, Snapshot Schedules (`resource-policies`), and Regional Persistent Disks / Hyperdisk Balanced HA.

### Question 17
Your observability team has three distinct monitoring and diagnostics requirements:
1. Cloud Trace already isolated latency to `recommendation-service` itself (no slow downstream RPCs or DB calls), and developers need continuous, low-overhead production flame graphs showing exactly which functions in the binary consume excessive CPU and heap memory.
2. Platform engineers migrating GKE apps want fully managed **PromQL**-compatible metric querying and Grafana support with **24-month metric retention** without running or sizing Prometheus storage servers.
3. Security wants an immediate notification—including an extracted JSON field from the log entry—the **very first time** a single `"EMERGENCY_TOKEN_USED"` event appears in a project's logs.

Which trio satisfies #1, #2, and #3?

- **A.** #1 **Cloud Profiler**; #2 **Google Cloud Managed Service for Prometheus (GMP)**; #3 A **log-based alerting policy**
- **B.** #1 Query Insights; #2 VPC Flow Logs; #3 A log-based counter metric with a 15-minute rolling rate alert
- **C.** #1 Cloud Trace; #2 Ops Agent standalone local disk storage; #3 Active Assist IAM Recommender
- **D.** #1 Index Advisor; #2 Cloud Asset Inventory; #3 Personalized Service Health

### Question 18
An engineering team is migrating a mobile and web backend currently written against **MongoDB drivers and MQL**. Several documents are **6–10 MiB** in size, and developers run ad-hoc aggregation and join queries without wanting to pre-build covered composite indexes for every query combination. They want a fully serverless Google Cloud NoSQL document database with minimal code changes. Which option should you choose?

- **A.** Firestore Standard edition in Datastore mode
- **B.** Firestore Standard edition in Native mode
- **C.** Cloud Bigtable with the `cbt` CLI
- **D.** **Firestore Enterprise edition** (with MongoDB compatibility)

### Question 19
During a weekend IAM audit on project `media-prod` (project number `987654321098`), an administrator removed several unfamiliar `@compute-system.iam.gserviceaccount.com` and `@gcp-sa-*.iam.gserviceaccount.com` bindings from the project's IAM policy and Cloud KMS keys. No human users or user-managed `@media-prod.iam.gserviceaccount.com` accounts were changed. On Monday morning, Managed Instance Group autoscaling fails to create new VMs and CMEK-encrypted Cloud Run deployments fail to start. What is the root cause?

- **A.** The administrator removed permissions from **Google-managed Service Agents** (such as `service-987654321098@compute-system.iam.gserviceaccount.com`), which Google Cloud control planes rely on to manage and encrypt project resources on your behalf.
- **B.** Removing any IAM binding invalidates all active VPC subnet routes in the project for 24 hours.
- **C.** Compute Engine autoscaling requires human Project Owners to stay logged into Cloud Shell continuously.
- **D.** Google-managed Service Agents require static JSON keys rotated weekly in Secret Manager, which expired over the weekend.

### Question 20
Your team runs microservices on GKE (version 1.31+) and asks you to verify two operational behaviors:
1. They want native Kubernetes L7 weighted canary traffic splitting (`90%` to `orders-v1` Service, `10%` to `orders-v2` Service) without installing Istio/Service Mesh, where the backend containers expose health status on `GET /healthz` instead of `GET /`.
2. On a **GKE Autopilot** cluster, they deploy a Pod specifying `requests: { cpu: "500m", memory: "1Gi" }` and `limits: { cpu: "2000m", memory: "2Gi" }`.

Which statement accurately describes both behaviors?

- **A.** Use a standard Kubernetes `Ingress` resource (which natively supports `weight: 90/10` across backends); GKE Autopilot rejects any Pod where `limits` exceed `requests`.
- **B.** Use `gcloud container clusters update-traffic --to-revisions` for GKE Services; GKE Autopilot bills for the `2000m` CPU `limit` continuously even at idle.
- **C.** Use the **GKE Gateway API** (`HTTPRoute` with `backendRefs[].weight` of `90` and `10`) paired with a **`HealthCheckPolicy`** targeting `/healthz` (Gateway does not infer health checks from Pod readiness probes); on GKE 1.30.2+, Autopilot supports **Pod bursting** (`limits > requests`, `Burstable` QoS) while still **billing on Pod resource `requests`**.
- **D.** Use a Headless Service (`clusterIP: None`) for 90/10 HTTP canary splitting; GKE Autopilot bills per underlying Compute Engine VM node rather than per Pod.

### Question 21
A financial enterprise manages 4,000 employees in on-premises Active Directory (LDAP). They are adopting **Google Workspace** alongside Google Cloud and require native **Google Groups** in **Cloud Identity** so IAM policies can reference `group:*@fin-corp.com`. User and group additions/suspensions in Active Directory must propagate automatically one-way to Cloud Identity, while passwords stay strictly on-premises and logins authenticate with MFA through their existing corporate SAML 2.0 Identity Provider. What should you configure?

- **A.** Workload Identity Federation at the project level with an AWS provider.
- **B.** **Google Cloud Directory Sync (GCDS)** for scheduled one-way user/group/OU synchronization from Active Directory into Cloud Identity (never syncing passwords), paired with a third-party **SAML 2.0 SSO** profile in the Google Admin console.
- **C.** Workforce Identity Federation alone (which creates Google Workspace mailboxes and native Cloud Identity groups automatically).
- **D.** Manual weekly CSV uploads of employee cleartext passwords into Cloud Identity.

### Question 22
You are designing private network connectivity for two enterprise scenarios:
1. A 10 Gbps high-throughput, low-latency private link directly connecting production databases in **AWS** with analytics workloads in **Google Cloud**, without routing traffic through an on-premises data center or over the public internet.
2. A regional manufacturing facility that needs a **500 Mbps** private link to Google Cloud, located in a city that cannot reach a Google colocation Point of Presence (PoP) directly.

Which connectivity products should you select?

- **A.** #1 **Cross-Cloud Interconnect**; #2 **Partner Interconnect**
- **B.** #1 VPC Network Peering directly to the AWS VPC; #2 Dedicated Interconnect (100 Gbps circuit)
- **C.** #1 Classic VPN with static routing; #2 Private Google Access
- **D.** #1 Shared VPC across AWS and GCP; #2 Cloud NAT (`--type=PRIVATE`)

### Question 23 *(Choose two)*
Your security team mandates **Customer-Managed Encryption Keys (CMEK)** via Cloud KMS across three new deployments:
- A `us-central1` **Cloud SQL for PostgreSQL** primary instance with a cross-region read replica in `us-east1`
- A multi-region `nam5` **Firestore** database
- A `us-central1` **Cloud Storage** bucket

Which two statements accurately reflect Google Cloud's CMEK rules across these services?

- **A.** KMS key locations **must match** resource locations (`us-central1` key for the primary Cloud SQL instance and bucket, a `us-east1` key in the replica's region for the cross-region replica, and a `us` multi-region key for `nam5` Firestore), and each product's **Google-managed service agent** must be granted `roles/cloudkms.cryptoKeyEncrypterDecrypter` beforehand.
- **B.** A single `global` Cloud KMS key can encrypt regional Cloud Storage buckets, regional Cloud SQL instances, and `nam5` Firestore databases simultaneously.
- **C.** Cloud SQL (and Bigtable) CMEK **must be configured at instance creation time** (it cannot be enabled in-place on an existing unencrypted instance), and disabling/destroying a Cloud Storage CMEK blocks reading object *data* while listing, deleting, and reading most object metadata still succeed.
- **D.** Granting end users `roles/cloudkms.admin` eliminates the need to grant `roles/cloudkms.cryptoKeyEncrypterDecrypter` to service agents.
- **E.** Destroying a CMEK key version immediately purges all encrypted Cloud Storage buckets and Cloud SQL instances from Cloud Asset Inventory.

### Question 24
An IAM administrator runs into two errors while managing **custom IAM roles** in project `ops-core`:
1. Creating a custom role via `gcloud iam roles create` fails immediately because one of the listed permissions is rejected by the IAM API.
2. To stay below the project custom-role limit, the admin deletes an old custom role `legacyDeployer` and tries 15 minutes later to create a brand-new custom role reusing the exact same Role ID `legacyDeployer`, which also fails.

What explains both errors?

- **A.** Custom roles cannot be created at the Project level (only at the Folder level), and deleted Role IDs are reusable after 5 minutes.
- **B.** The rejected permission has support level `SUPPORTED` (which blocks custom roles), and projects are limited to 10 custom roles total.
- **C.** Permissions with support level **`NOT_SUPPORTED`** in `queryTestablePermissions` cannot be included in custom roles; deleting a custom role enters a **7-day undelete grace period** (still counting toward the **300 custom roles** per-project quota) followed by up to 30 days of purge, during which the Role ID cannot be reused (up to ~44 days total).
- **D.** Custom roles only accept basic roles (`roles/editor`) as inputs, and `gcloud iam roles undelete` works for up to 365 days.

### Question 25
Your security architect wants a new production GKE cluster that minimizes node operational overhead, bills strictly for Pod resource requests, keeps worker nodes off the public internet (`--enable-private-nodes`), allocates Pod and Service IPs from VPC subnet **secondary IP ranges**, and lets authorized CI/CD runners outside the VPC reach the Kubernetes control plane via IAM and VPC Service Controls **without** maintaining static IP allowlists or SSH bastion hosts. What should you deploy?

- **A.** A routes-based Zonal GKE Standard cluster with public node IPs and legacy basic authentication.
- **B.** A **GKE Autopilot** cluster (which is always regional and VPC-native, using the subnet primary range for nodes and two secondary ranges for Pods and Services) with `--enable-private-nodes` and the **DNS-based control-plane endpoint** governed by IAM and VPC Service Controls.
- **C.** A Compute Engine Unmanaged Instance Group running self-hosted `kubeadm` behind Cloud NAT.
- **D.** A GKE Standard cluster with `--no-enable-ip-alias` and Master Authorized Networks set to `0.0.0.0/0`.

### Question 26
Your enterprise must stream all Cloud Audit Logs across every project and subfolder in the GCP Organization in real time to an on-premises **Splunk** SIEM. At the same time, dev teams notice high Cloud Logging storage charges in `_Default` caused by millions of noisy **Policy Denied** audit logs from a misconfigured test harness, and ask how to stop paying to store those Policy Denied logs while keeping Admin Activity logs intact. What should you configure?

- **A.** Disable both Admin Activity and Policy Denied audit logs in the IAM Audit Logs console page, and run hourly `gcloud logging read` cron scripts to email logs to Splunk.
- **B.** Delete the `_Required` log bucket in dev projects to stop Policy Denied billing, and use VPC Peering to connect `_Default` directly to Splunk.
- **C.** Export `_Required` via BigQuery external tables to Splunk, because Policy Denied logs are stored for free in `_Required` for 400 days.
- **D.** Create an Organization-level **aggregated Log Router sink (`--include-children`)** routing audit logs to a **Pub/Sub topic → Dataflow → Splunk** (granting the sink's `writerIdentity` `roles/pubsub.publisher`); add a **Log Router exclusion filter** on `_Default` in the noisy dev projects to drop unwanted Policy Denied entries (since Policy Denied logs live in billed `_Default` and cannot be disabled directly, whereas Admin Activity lives for free in `_Required` for 400 days).

### Question 27
You are assigning least-privilege Cloud Billing IAM roles on an enterprise billing account to two personas:
1. A **FinOps Analyst** who must view costs, create/edit monthly budgets, and configure **Standard and Detailed usage cost** exports to BigQuery—**without** having permission to link/unlink projects or modify payment methods.
2. Later, that FinOps Analyst tries to enable the **Pricing data** BigQuery export on the same billing account and gets `Permission Denied`.

Which role should Persona #1 receive, and why did enabling the **Pricing data** export fail?

- **A.** Grant **`roles/billing.costsManager`** on the billing account (allows budgets and usage cost exports without project linking or payment admin); enabling the **Pricing data** export specifically requires **`roles/billing.admin`** (and note that Pricing data export is strictly forward-only, never retroactive).
- **B.** Grant `roles/billing.viewer` for #1 (which allows creating budgets and BigQuery exports); Pricing export failed because it requires `roles/owner` on the BigQuery project only.
- **C.** Grant `roles/billing.user` for #1; Pricing export failed because Pricing data is automatically included inside Standard usage cost export.
- **D.** Grant `roles/billing.creator` on the billing account for #1; Pricing export failed because regional BigQuery datasets backfill 12 months of SKU pricing by default.

### Question 28
You are planning two bulk data migrations into Cloud Storage:
1. **240 TB** of seismic archive data stored at a remote field station whose total internet uplink is **45 Mbps** and cannot be upgraded within your 30-day migration deadline.
2. **50 TB** of active Linux NFS datasets in a regional data center with a **10 Gbps** WAN link, where incremental transfers must run continuously but **throttle bandwidth between 08:00 and 18:00** so production WAN traffic is never congested.

Which migration tools should you select for #1 and #2?

- **A.** #1 `gsutil cp` over the 45 Mbps link; #2 Manual USB drives mailed weekly
- **B.** #1 Storage Transfer Service Cloud-to-Cloud; #2 BigQuery Data Transfer Service
- **C.** #1 **Transfer Appliance** (`TA300 V2` physical encrypted appliance); #2 **Storage Transfer Service for on-premises data** using containerized transfer **agent pools** with scheduled bandwidth throttling
- **D.** #1 Cloud Storage FUSE mounted over VPN; #2 Transfer Appliance (`TA40`) shipped every night for incremental syncs

### Question 29
An automation engineer hits two issues with **service account impersonation** in `gcloud`:
1. A long-running air-gapped verification job runs `gcloud auth print-access-token --impersonate-service-account=verifier@prod.iam.gserviceaccount.com --lifetime=21600s` (6 hours), and the IAM Credentials API rejects the request because `--lifetime` exceeds `3600s` (1 hour), even though the caller holds `roles/iam.serviceAccountTokenCreator`.
2. Yesterday, a teammate debugged an issue by running `gcloud config set auth/impersonate_service_account restricted-sa@dev.iam.gserviceaccount.com` on their workstation, and today every `gcloud` command they run fails with `403` errors against `prod`.

How do you fix both issues?

- **A.** #1 Grant `roles/owner` to `verifier@prod` so tokens last 7 days; #2 Reinstall the Google Cloud SDK from scratch.
- **B.** #1 Permit `verifier@prod.iam.gserviceaccount.com` under the **`constraints/iam.allowServiceAccountCredentialLifetimeExtension`** Organization Policy (allowing short-lived tokens up to **12 hours / `43200s`**); #2 Run **`gcloud config unset auth/impersonate_service_account`**.
- **C.** #1 Download a static JSON key instead, since OAuth tokens can never exceed 60 minutes; #2 Run `gcloud auth revoke --all`.
- **D.** #1 Grant `roles/iam.serviceAccountUser` instead of `TokenCreator`; #2 Delete `~/.kube/config`.

### Question 30 *(Choose two)*
Your organization needs two managed interactive development/analytics environments:
1. External software contractors need browser-accessible **Code-OSS and JetBrains IDEs** running inside your private VPC with **no public IP addresses** and VPC Service Controls protection so source code never resides on contractor laptops, while keeping a persistent `/home` directory across ephemeral VM restarts.
2. Data analysts working inside **BigQuery Studio** want collaborative **SQL + Python** notebooks that run **pandas-compatible** transformations over a **5 TB** BigQuery table **without exhausting notebook VM memory**, scheduled to execute nightly.

Which two Google Cloud solutions should you configure?

- **A.** Deploy self-managed desktop VMs with public RDP IPs for #1.
- **B.** Export the 5 TB BigQuery table to CSV on a small `e2-medium` VM running local open-source pandas in RAM for #2.
- **C.** Configure **Cloud Workstations** (Workstation Cluster attached to your regional VPC + Workstation Configuration with `--disable-public-ip-addresses` + per-developer Workstations) for #1.
- **D.** Use **BigQuery notebooks** (Colab Enterprise in BigQuery Studio) with **BigQuery DataFrames (`bigframes.pandas`)** pushing execution server-side into BigQuery, plus scheduled notebook runs for #2.
- **E.** Deploy GKE Autopilot Pods as contractor laptops because Cloud Workstations clusters are GKE clusters under the hood.

### Question 31
Your enterprise networking team uses a **Hierarchical Firewall Policy** on the `Production` folder to enforce mandatory company-wide blocks (e.g., denying Telnet/SMB) and allow central security scanners, while **delegating** all other traffic decisions down to project-level teams. Inside project `payments-prod`, the team just created and associated a new Cloud NGFW **Global Network Firewall Policy** (`payments-ngfw`) using secure Tags, and needs `payments-ngfw` rules to be evaluated **before** legacy Classic VPC firewall rules on `payments-vpc` during migration. What should be configured at the folder and VPC levels?

- **A.** Use action `allow` on `0.0.0.0/0` at the bottom of the Hierarchical Firewall Policy, because `allow` continues evaluating lower-level policies; Global Network Firewall Policies already evaluate before Classic VPC rules by default.
- **B.** Use action `deny` at the bottom of the Hierarchical Firewall Policy to delegate traffic downward, and delete all Classic VPC firewall rules immediately because both cannot coexist on one VPC.
- **C.** Attach legacy `--target-tags` inside `payments-ngfw` so Classic VPC firewall rules automatically merge into it.
- **D.** Use action **`goto_next`** in the Hierarchical Firewall Policy to delegate traffic evaluation to lower-level policies, and run `gcloud compute networks update payments-vpc --network-firewall-policy-enforcement-order=BEFORE_CLASSIC_FIREWALL` (changing from the default `AFTER_CLASSIC_FIREWALL`).

### Question 32
Your ML infrastructure team plans to deploy `nvidia-l4` GPU instances in `europe-west1`, and encounters two setup questions:
1. Which `gcloud` command checks which specific **zones** inside `europe-west1` actually offer the `nvidia-l4` accelerator?
2. During testing, a deployment script hits two errors: `Quota 'GPUS_ALL_REGIONS' / 'NVIDIA_L4_GPUS' exceeded` (currently `0`) and `Rate Limit Exceeded (Queries per minute)` from polling `compute.instances.list` 500 times per second. How do those two quotas differ?

- **A.** Run `gcloud services list --available`; both errors are fixed system limits that can never be increased or mitigated.
- **B.** Run **`gcloud compute accelerator-types list --filter="zone~europe-west1 AND name:nvidia-l4"`**; the GPU cap is an **allocation quota** (request a project/regional increase via Cloud Quotas with `roles/servicemanagement.quotaAdmin`), whereas `Queries per minute` is a **rate quota** that refills automatically over the time window (mitigate bursts with client-side exponential backoff/caching or request a rate quota increase).
- **C.** Run `kubectl get accelerators -A`; move workloads to another project sharing the same billing account because allocation quotas are shared across all projects on a billing account.
- **D.** Run `gcloud quotas reset`; unlinking and relinking billing automatically resets `0` GPU allocation quotas to `64`.

### Question 33
A backup script uploads a single **30 GiB** tarball to a Cloud Storage **`ARCHIVE`** bucket using `gcloud storage cp` with **parallel composite uploads** enabled. Ten days later, a bug causes the script to overwrite that 30 GiB object, list every object in the `ARCHIVE` bucket every 5 minutes, and crash when verifying the uploaded object's **`md5Hash`** metadata field (while a junior engineer also warns that reading the file back from `ARCHIVE` will take 12 hours like tape). Which statement accurately explains what is happening?

- **A.** `ARCHIVE` still delivers **millisecond first-byte read latency** (not 12 hours), **overwriting after 10 days incurs a 355-day prorated early deletion fee**, frequent `LIST`/`PUT` Class A operations cost dramatically more in `ARCHIVE` than `STANDARD`, and **parallel composite uploads generate only a `CRC32C` checksum (`md5Hash` is omitted)**.
- **B.** Reading from `ARCHIVE` requires a 12-hour thaw job first, overwriting objects in `ARCHIVE` is free of early deletion charges, and `gcloud storage` disables CRC32C in favor of SHA-1.
- **C.** `ARCHIVE` waives all Class A and Class B operation fees, and parallel composite uploads fail on any file larger than 5 GiB.
- **D.** Overwriting an `ARCHIVE` object triggers a 30-day Nearline early deletion fee only, and `md5Hash` is hidden unless Uniform Bucket-Level Access is disabled.

### Question 34
An external penetration-testing firm (`group:pentest-ext@vendor.com`) needs `roles/compute.instanceAdmin.v1` inside project `customer-portal`, **strictly** on Compute Engine instances whose names begin with `pentest-` and **strictly** until `2027-02-01T00:00:00Z`, after which their access must stop working automatically with zero manual intervention or scheduled scripts. What should you do?

- **A.** Create an IAM allow policy binding for `group:pentest-ext@vendor.com` with `roles/compute.instanceAdmin.v1` and attach an **IAM Condition** using CEL (`request.time < timestamp("2027-02-01T00:00:00Z")` combined with a `resource.name` prefix expression for `pentest-` instances).
- **B.** Grant `roles/editor` on the project with no condition and rely on Active Assist IAM Recommender to revoke the binding automatically at `2027-02-01T00:00:00Z`.
- **C.** Attach an IAM Deny policy for `group:pentest-ext@vendor.com` that expires on `2027-02-01T00:00:00Z`.
- **D.** Create a custom Organization Policy constraint that grants `roles/compute.instanceAdmin.v1` until `2027-02-01T00:00:00Z`.

### Question 35
An AI serving cluster in `us-central1-a` launches **600 GPU VMs** simultaneously during peak traffic. Every VM needs fast **read-only** access to the exact same **10 TiB** foundation-model weights volume at massive aggregate throughput without duplicating 10 TiB across 600 boot disks or hitting Cloud Storage download bottlenecks. In addition, each VM needs ultra-low-latency local scratch disk space for ephemeral token caches that can safely be discarded whenever a VM stops. Which block storage pair should you attach?

- **A.** A single Zonal `pd-standard` HDD attached read-write to all 600 VMs + an Archive Snapshot for scratch space
- **B.** `hyperdisk-balanced-high-availability` in multi-writer mode across all 600 VMs (supports up to 1,000 writers) + Filestore Basic HDD for scratch
- **C.** **Google Cloud Hyperdisk ML (`hyperdisk-ml`)** attached read-only to all 600 VMs (supports up to **2,500 VMs** with high provisioned throughput) + **Local SSD / Titanium SSD** for ephemeral scratch space
- **D.** `hyperdisk-extreme` attached to `e2-micro` VMs + Regional Persistent Disk as ephemeral scratch

### Question 36
In region `us-east1`, subnet `workers-sub` runs 15 VMs: 14 VMs have internal IPs only, and 1 legacy VM (`worker-15`) still has an **ephemeral external IPv4 address**. You configure a regional **Public Cloud NAT** gateway with `--nat-external-ip-pool` using two static external IPs (`203.0.113.10`, `203.0.113.11`) allowlisted by a partner API, yet requests from `worker-15` are rejected by the partner API with an unrecognized source IP. Separately, in a `staging` project, you **stopped** 8 `n4-standard-8` VMs (each with a 2 TiB `hyperdisk-balanced` disk) and unassigned 4 reserved static external IPs without deleting them, yet monthly bills still show disk and IP charges. What explains both issues?

- **A.** Cloud NAT only supports `--auto-allocate-nat-external-ips` (static NAT pools are unsupported), and stopped VMs automatically suspend all Hyperdisk and static IP billing after 24 hours.
- **B.** **VMs with an external IP bypass Public Cloud NAT** (remove the ephemeral external IP from `worker-15` so its egress routes through the Cloud NAT static IP pool); **stopped VMs continue billing for provisioned disk capacity and Hyperdisk IOPS/throughput until disks are deleted**, and **unattached reserved static external IPs incur idle IP charges until released**.
- **C.** Private Google Access is blocking `worker-15` from using Cloud NAT; stopping a VM continues billing 100% of vCPU and RAM charges.
- **D.** Cloud NAT is a global resource that must be recreated per VM; only Local SSDs bill while a VM is stopped.

### Question 37
Your cloud governance team wants two capabilities across the GCP Organization:
1. Allow platform engineers in the Google Cloud Console to ask **natural-language questions** about resource inventory, exposed configurations, and cross-resource relationships, plus run pre-migration dependency checks (`analyze-move`) before moving a project to a restricted folder.
2. Meanwhile, an application developer proposes calling **Cloud Asset Inventory** synchronously inside a customer-facing checkout microservice on every HTTP request to verify live IAM/resource state before processing payments.

Which recommendation is sound?

- **A.** Use Cloud Trace for #1, and approve Cloud Asset Inventory for #2 because it guarantees strongly consistent sub-millisecond reads for live request-path gating.
- **B.** Use BigQuery Pricing Export for #1, and use VPC Flow Logs for #2.
- **C.** Neither is possible—Cloud Asset Inventory only works inside a single project and cannot inspect folders or organizations.
- **D.** Use **Cloud Asset Inventory paired with Gemini Cloud Assist** (and Asset Inventory `analyze-move`) for #1, and **reject** #2 because Cloud Asset Inventory is an **eventually consistent** metadata inventory not meant for real-time production control/data-plane enforcement—call the underlying live service/IAM API directly instead.

### Question 38
Your team runs a mission-critical **Cloud SQL for PostgreSQL** database in `us-central1` on Enterprise edition with **High Availability (HA)** enabled. Leadership asks for confirmation that if the entire `us-central1` **region** suffers a region-wide outage, the database can fail over to `us-east1` and also perform planned cross-region switchovers with **zero data loss**. What should you tell them and configure?

- **A.** Cloud SQL HA already replicates synchronously across two regions (`us-central1` and `us-east1`) out of the box, so no changes are needed.
- **B.** Cloud SQL HA only provides synchronous **multi-zone** redundancy **within a single region**; for managed cross-region disaster-recovery failover and zero-data-loss planned switchover, upgrade to **Cloud SQL Enterprise Plus** with **Point-in-Time Recovery (PITR)** enabled and provision a **cross-region DR read replica** in `us-east1`.
- **C.** Disable Cloud SQL HA and schedule weekly `gcloud sql export sql` dumps to a Regional bucket in `us-central1` to achieve zero-data-loss regional failover.
- **D.** Enable CMEK on the existing `us-central1` instance in place, which automatically creates a synchronous `us-east1` standby.

### Question 39 *(Choose two)*
Your organization enforces Domain Restricted Sharing (`constraints/iam.allowedPolicyMemberDomains`), which blocks granting `roles/run.invoker` to `allUsers` (`--allow-unauthenticated`). An engineer (`alice@example.com`) is deploying a **private** Cloud Run service `invoice-processor` and creating a same-project **Eventarc Standard** trigger (`gcloud eventarc triggers create ... --service-account=trigger-sa@proj.iam.gserviceaccount.com`) that routes `google.cloud.storage.object.v1.finalized` events from `gs://invoices-in` to `invoice-processor`. Following least privilege, which two IAM bindings are required for creation and invocation to succeed?

- **A.** Grant `allAuthenticatedUsers` `roles/run.invoker` on `invoice-processor` to bypass Domain Restricted Sharing.
- **B.** Grant **`roles/run.invoker`** on the `invoice-processor` Cloud Run service to `serviceAccount:trigger-sa@proj.iam.gserviceaccount.com`.
- **C.** Ensure `alice@example.com` holds **`roles/iam.serviceAccountUser`** (`iam.serviceAccounts.actAs`) on `trigger-sa@proj.iam.gserviceaccount.com` so she can attach `trigger-sa` to the Eventarc trigger (alongside Eventarc's required storage/event receiver permissions).
- **D.** Grant `alice@example.com` `roles/iam.serviceAccountKeyAdmin` so Eventarc can download a static JSON key for `trigger-sa`.
- **E.** Disable `constraints/iam.allowedPolicyMemberDomains` across the entire Organization, because Eventarc cannot invoke authenticated Cloud Run services.

### Question 40
A public HTTP API on **Cloud Run** (`checkout-api`) connects to a small Cloud SQL instance capped at **60 maximum database connections**. You observe three problems:
1. The first user request after 20 minutes of quiet traffic experiences a 4-second cold-start delay.
2. During flash-sale traffic bursts, Cloud Run scales out to 100 instances and overwhelms Cloud SQL with `too many connections` errors.
3. A developer notices a gradual memory leak in one endpoint and assumes Cloud Run will automatically scale out additional instances once container RAM crosses `80%`.

What should you configure, and what must you clarify to the developer?

- **A.** Set `--min-instances=0` and `--concurrency=1` to protect Cloud SQL; confirm that Cloud Run autoscales horizontally at 60% memory utilization by default.
- **B.** Convert `checkout-api` to a Cloud Run Job so it stays warm 24/7 and scales on RAM.
- **C.** Set `--max-instances=1000` and `--no-cpu-throttling` so Cloud SQL automatically raises its connection cap; confirm memory autoscaling triggers at 80%.
- **D.** Set **`--min-instances=1`** (or higher) to eliminate cold starts, set **`--max-instances`** (e.g., `20`–`50`, paired with connection pooling and tuned `--concurrency`) to protect Cloud SQL from connection exhaustion, and inform the developer that **Cloud Run autoscales only on CPU utilization and request concurrency—never on memory utilization** (exceeding memory limits crashes the container with OOM).

### Question 41
An IoT ingestion service publishes validated JSON telemetry messages to a single Cloud Pub/Sub topic `projects/iot-prod/topics/telemetry`. You have two downstream consumers:
1. Analytics wants the raw messages landed directly into an existing BigQuery table **as-is with zero stream transformation** at the lowest cost and operational overhead.
2. An anomaly-detection worker running inside a **private GKE cluster** (with no public ingress or external HTTPS endpoint) must consume the exact same stream at **multi-GB/s throughput** while controlling its own batching and ack deadlines.

How should you wire `projects/iot-prod/topics/telemetry`?

- **A.** Attach two subscriptions to the `telemetry` topic: a **Pub/Sub BigQuery Export subscription** writing directly to BigQuery (no Dataflow job needed), and a **Pub/Sub Pull subscription** consumed outbound by the private GKE worker Pods.
- **B.** Deploy two separate Dataflow streaming clusters—one to copy unchanged JSON into BigQuery and one to SSH-push messages into private GKE Pods.
- **C.** Create a single Pub/Sub Push subscription pointing to the private GKE Pod IP `10.24.1.15` over plain HTTP, because a Pub/Sub topic supports at most one subscription.
- **D.** Replace Pub/Sub with Cloud Tasks so both BigQuery and private GKE pull from the same task queue simultaneously.

### Question 42
You are provisioning initial **Google Cloud Observability** for a newly created `Production` folder containing **60 application projects**:
1. The central SRE team operating out of project `sre-monitoring` needs unified Cloud Monitoring dashboards and metric-based alerting policies across all 60 projects **without duplicating metric time-series storage**.
2. The security compliance team operating out of project `sec-audit-vault` needs all Cloud Audit Logs and VPC Flow Logs from all 60 existing projects—**plus any future projects created inside `Production`**—routed automatically into a locked custom log bucket in `sec-audit-vault`.

What should you configure?

- **A.** Create 60 separate Log Router sinks exporting metrics into Cloud Storage for #1; manually copy logs daily with `gcloud logging read` for #2.
- **B.** Add all 60 projects to a single Shared VPC (which automatically merges Cloud Monitoring metrics and Cloud Logging buckets across projects).
- **C.** Configure `sre-monitoring` as the **scoping project** of a Cloud Monitoring **Metrics Scope** monitoring the 60 projects (officially supports up to **375 projects** per Metrics Scope), and create an **aggregated Log Router sink** on the `Production` folder with **`--include-children`** targeting the `sec-audit-vault` log bucket (granting the sink's `writerIdentity` `roles/logging.bucketWriter`).
- **D.** Configure a log-based alerting policy in `sre-monitoring` across all 60 projects (since log-based alerts respect Metrics Scopes), and enable Log Analytics on `_Required` in each project.

### Question 43
Your database operations team is writing standard operating procedures across **Cloud SQL**, **Cloud Bigtable**, **Cloud Spanner**, **AlloyDB**, and **Firestore**. Which statement accurately describes GCP's CLI/connectivity tools and backup-restore behaviors across these databases?

- **A.** `gcloud bigtable` reads and writes individual table rows, whereas `cbt` only creates Bigtable instances and clusters; all five databases restore backups by overwriting the source table/cluster in place.
- **B.** `gcloud sql connect --region=us-central1` is the recommended production proxy for microservices, and `gcloud sql import sql` uses the caller's personal laptop IAM credentials rather than the Cloud SQL instance's service account.
- **C.** Use **Cloud SQL Auth Proxy** (or AlloyDB Auth Proxy) for IAM/TLS-secured application connections without static IP allowlists (and grant the **Cloud SQL instance's service account** GCS permissions for `gcloud sql import`/`export`); use **`cbt`** for Bigtable data-plane row reads/writes (`gcloud bigtable` for control-plane admin); and note that backup restores in **AlloyDB, Spanner, Firestore, and Bigtable create a NEW cluster/database/table** (whereas Cloud SQL supports restoring over an existing instance).
- **D.** Firestore supports direct ad-hoc SQL queries via `gcloud firestore execute-sql`, and Spanner Point-in-Time Recovery requires shutting down the Spanner instance first.

### Question 44
In a new GCP Organization created in 2026, a developer hits two unexpected failures:
1. They launch a Compute Engine VM using the default Compute Engine service account (`PROJECT_NUMBER-compute@developer.gserviceaccount.com`) with `--scopes=cloud-platform`, assuming it can read and write BigQuery and Cloud Storage automatically like in their legacy 2022 project—yet every API call fails with `403 Permission Denied`.
2. On an existing GKE Standard cluster, an older node pool was created with restrictive legacy OAuth `--scopes`, and the developer runs `gcloud container node-pools update` to broaden `--scopes` in place, which also fails.

What explains both behaviors?

- **A.** `--scopes=cloud-platform` blocks all Google APIs by default; GKE node pool OAuth scopes must be edited via `kubectl edit node`.
- **B.** Compute Engine VMs can no longer call BigQuery without static JSON keys; GKE Standard only allows changing OAuth scopes when Cluster Autoscaler is disabled.
- **C.** Organizations created after May 2024 delete the Compute Engine default service account entirely; GKE Autopilot is required to use OAuth access scopes.
- **D.** Organizations created after May 3, 2024 enforce **`constraints/iam.automaticIamGrantsForDefaultServiceAccounts`** by default so the default service account receives **no automatic `roles/editor` grant**; furthermore, effective VM/node permissions are the **intersection** of OAuth access scopes and IAM roles, and **access scopes cannot be modified in place on an existing GKE node pool** (create a new node pool with a custom least-privilege SA + `cloud-platform` scope, or use Workload Identity Federation for Pods).

### Question 45
You are deploying two external-facing production endpoints:
1. A cost-optimized **HTTPS** REST API strictly serving users inside `us-central1` (single region), where minimizing outbound internet egress charges is prioritized over routing user traffic onto Google's global fiber backbone at distant edge PoPs.
2. A global **non-HTTP TCP/TLS** telemetry gateway that requires SSL/TLS offload at Google's edge behind a **single global anycast IPv4 address** with automatic multi-region failover across `us-central1`, `europe-west1`, and `asia-east1`.

Which Load Balancers and Network Service Tiers should you configure?

- **A.** #1 Global External Application Load Balancer on Standard Tier; #2 Regional External Passthrough Network Load Balancer on Premium Tier
- **B.** #1 **Regional External Application Load Balancer** on **Standard Network Service Tier**; #2 **Global External Proxy Network Load Balancer** on **Premium Network Service Tier**
- **C.** #1 Internal Application Load Balancer on Standard Tier; #2 Global External Application Load Balancer on Standard Tier
- **D.** #1 Regional External Passthrough Network Load Balancer on Premium Tier (terminating HTTPS); #2 Global External Passthrough Network Load Balancer on Standard Tier

### Question 46
A security analyst enables **VPC Flow Logs** on subnet `app-sub` (sampling rate `1.0`) and enables **Firewall Rules Logging** on explicit VPC egress and ingress deny rules, then runs three tests from/to a VM in `app-sub`:
1. The VM attempts an **outbound TCP `4444`** connection that is **blocked** by an explicit egress deny firewall rule.
2. An external host sends **inbound TCP `23`** packets that are **blocked** by an explicit ingress deny firewall rule.
3. An external host sends **ICMP Echo Request (`ping`)** packets matching an explicit ingress allow rule with Firewall Rules Logging enabled.

Where will each test appear?

- **A.** All three tests appear in both VPC Flow Logs and Firewall Rules Logging.
- **B.** Test #1 can appear in **both** VPC Flow Logs (egress is sampled *before* egress firewall rules) and Firewall Rules Logging; Test #2 appears **only in Firewall Rules Logging** (ingress is sampled by VPC Flow Logs *after* ingress firewall rules drop it); Test #3 can appear in **VPC Flow Logs** but **not in Firewall Rules Logging** (Firewall Rules Logging records **TCP and UDP connections only**, never ICMP).
- **C.** Test #1 appears in neither log; Test #2 appears only in VPC Flow Logs; Test #3 appears only in Firewall Rules Logging because Firewall Rules Logging is ICMP-only.
- **D.** VPC Flow Logs capture only DNS queries, while Firewall Rules Logging captures sampled packet payloads for all IP protocols.

### Question 47
Your parent company (`org-alpha`) acquires a smaller firm that already operates its own separate Google Cloud Organization (`org-beta`). Finance asks two questions:
1. Can our single existing invoiced **Cloud Billing account** pay for projects in **both** `org-alpha` and `org-beta` without migrating every project into `org-alpha` first?
2. What happens immediately if an admin runs `gcloud billing projects unlink old-staging-proj` on a project currently running Compute Engine VMs and Cloud SQL instances?

Which answer is accurate?

- **A.** No—a Cloud Billing account is strictly locked 1:1 to a single GCP Organization; unlinking billing merely switches the project back to the $300 Always Free tier with zero downtime.
- **B.** Yes—a single project can link to two Cloud Billing accounts simultaneously (`50%/50%` split), and unlinking one account shifts 100% of charges to the second account.
- **C.** Yes—**one Cloud Billing account can link to projects across multiple GCP Organizations** (as long as the operator holds `roles/billing.user` on the billing account and `roles/billing.projectManager` on the target projects, while each project links to at most one billing account); **unlinking billing from an active project immediately shuts down paid billable services/resources** and risks service disruption.
- **D.** No—you must use Workforce Identity Federation to merge Billing Accounts first; unlinking billing deletes the project permanently without a 30-day recovery window.

### Question 48
Your engineering organization is adopting Google's AI-assisted developer tooling across two distinct workflows on the ACE exam blueprint:
1. Cloud engineers working exclusively inside **Cloud Shell** (terminal-only) want an open-source conversational terminal AI agent that installs **Model Context Protocol (MCP) extensions** (`gemini-extension.json`) and custom `.toml` slash commands to query BigQuery/Cloud SQL, run `gcloud` diagnostics, and deploy to Cloud Run.
2. Application teams want an **agent-first IDE and desktop Agent Manager** (`agy` CLI, editor, and built-in browser QA) to orchestrate parallel autonomous coding/testing agents grounded in live GCP docs and cost/IAM safety guardrails via the Google Cloud Developer Plugin.

Which pair of tools matches #1 and #2?

- **A.** #1 **Gemini CLI** (`@google/gemini-cli`); #2 **Google Antigravity**
- **B.** #1 Application Design Center; #2 Database Center
- **C.** #1 Config Connector; #2 Personalized Service Health
- **D.** #1 Google Antigravity; #2 Cloud Deployment Manager

### Question 49 *(Choose two)*
Your multi-cloud platform team is configuring a project-level **Workload Identity Pool** (`multicloud-pool` in project number `555666777888`) so microservices running in **AWS account `111122223333`** and CI jobs in **GitLab group `acme-corp/payments`** can read objects from `gs://acme-shared-artifacts`. Security imposes two strict requirements:
1. Prevent any *other* customer's GitLab repository or AWS account on those shared public identity providers from exchanging tokens in `multicloud-pool`.
2. Grant `roles/storage.objectViewer` with minimal credential sprawl—**no static JSON keys** and **no intermediate Google Cloud service accounts** (since Cloud Storage natively supports federated principals).

Which two configurations should you implement?

- **A.** Define a CEL **`--attribute-condition`** on each Workload Identity Pool provider restricting token exchange strictly to AWS account `111122223333` / GitLab path `acme-corp/payments`.
- **B.** Create an Organization-level **Workforce** Identity Pool instead, because project-level Workload Identity Pools only support human browser logins.
- **C.** Set `--attribute-mapping="google.subject=assertion.aud"` with no `--attribute-condition` so all public OIDC tokens from `gitlab.com` map to a single shared admin identity.
- **D.** Download a service account JSON key, store it in AWS Secrets Manager, and pass it to `gcloud auth activate-service-account`.
- **E.** Grant `roles/storage.objectViewer` directly on `gs://acme-shared-artifacts` to the federated **`principalSet://iam.googleapis.com/projects/555666777888/locations/global/workloadIdentityPools/multicloud-pool/...`** attribute binding.

### Question 50
Your SRE team groups a multi-project e-commerce platform (Cloud Run, GKE, Cloud SQL, Global Load Balancer) into a logical application inside **App Hub**. During an incident—and in weekly follow-up reviews—they want three capabilities:
1. A single **application-centric operations console** combining active **Personalized Service Health** Google Cloud outages affecting their projects, Cloud Monitoring alerts, deployments, quota/capacity pressure, and security posture.
2. An AI-guided **automated root-cause investigation** correlating Cloud Logging, Cloud Monitoring metrics, alerts, and Cloud Asset Inventory changes into hypotheses with context-complete handoff to Google Cloud Support (granting on-call engineers the least-privilege IAM role required to launch investigations).
3. Automated identification of underutilized or **idle Compute Engine VMs** across projects to cut waste.

Which trio matches #1, #2, and #3?

- **A.** #1 Database Center; #2 Cloud Profiler (`roles/cloudprofiler.agent`); #3 Cloud Quotas Adjuster
- **B.** #1 Cloud Trace; #2 Gemini CLI (`roles/owner`); #3 VPC Flow Logs
- **C.** #1 Application Design Center; #2 Config Sync; #3 Bucket Lock
- **D.** #1 **Cloud Hub** (integrating **Personalized Service Health** & **App Hub**); #2 **Gemini Cloud Assist Investigations** (`roles/geminicloudassist.investigationCreator` or `investigationOwner`); #3 **Active Assist** (`IdleResourceRecommender` / VM Machine Type Rightsizing)

---

## Part 2: Answer Key & Explanations (Q1–Q50)

### Question 1 — **D** *(Section 2.1 — Cloud Run Resource Types)*
- **Why D is right:** Cloud Run offers four distinct resource types: **Services** (HTTP/gRPC/events), **Jobs** (run-to-completion batch scripts that exit cleanly on `0`), **Worker pools** (always-on background pull consumers for Kafka or Pub/Sub with **no HTTP listener/port**), and **Instances** (long-lived singletons).
- **Why distractors fail:**
  - **A & B:** Cloud Run Services expect an HTTP/TCP port listener for request/event delivery rather than portless continuous pull workers; Instances are not run-to-completion batch scripts.
  - **C:** Cloud Run functions (1st gen) are event/HTTP-invoked with a 9-minute timeout, and Worker pools are for continuous pull workers rather than finite batch scripts.
- **Review:** [`ace-compute-engine-vm-storage.md`](../research/ace-compute-engine-vm-storage.md) · [`ace-gke-cloud-run-event-driven.md`](../research/ace-gke-cloud-run-event-driven.md)

### Question 2 — **A** *(Section 1.1 — Organization Bootstrap Defaults)*
- **Why A is right:** When a traditional domain-backed GCP Organization is provisioned from Google Workspace or Cloud Identity, Google automatically grants **`roles/resourcemanager.projectCreator`** and **`roles/billing.creator`** to the entire domain (`domain:example.com`) so existing work isn't disrupted. Cloud admins must remove those domain-wide bindings and restrict them to a dedicated provisioning group or service account.
- **Why distractors fail:**
  - **B:** Domain users do not receive `organizationAdmin` automatically (the Super Admin delegates it explicitly).
  - **C:** Domain-backed Workspace orgs are not Standalone Organizations, and `vmExternalIpAccess` has nothing to do with project creation.
  - **D:** GCDS syncs users/groups, not GCP projects, and disabling Cloud Resource Manager breaks legitimate operations.
- **Review:** [`ace-org-projects-billing.md`](../research/ace-org-projects-billing.md)

### Question 3 — **C** *(Section 3.1 — GCE Serial Console, MIG Autohealing & VM Manager)*
- **Why C is right:** (1) Interactive **Serial Console** (`serial-port-enable=TRUE` + `gcloud compute connect-to-serial-port --port=1`) provides out-of-band console recovery when `sshd`/network config locks out SSH/IAP; (2) MIG **autohealing** entering a recreate loop during startup indicates **`--initial-delay`** is shorter than boot/install time; (3) **VM Manager** (`os-config`) delivers scheduled OS **Patch** jobs, **OS Inventory**, and declarative **OS Policies** across Windows and Linux fleets.
- **Why distractors fail:**
  - **A, B & D:** External IPs cannot bypass a broken `sshd_config`, Unmanaged Instance Groups strip autoscaling/autohealing, and Cloud Profiler/Config Connector do not patch guest OS packages.
- **Review:** [`ace-compute-engine-vm-storage.md`](../research/ace-compute-engine-vm-storage.md)

### Question 4 — **B** *(Section 4.1 — `set-iam-policy` vs. `add-iam-policy-binding`)*
- **Why B is right:** **`gcloud projects set-iam-policy` overwrites the entire IAM allow policy** on the target project—any existing bindings omitted from the input file are immediately removed. Use **`gcloud projects add-iam-policy-binding`** for single incremental grants, or run `get-iam-policy`, preserve existing bindings and the **`etag`** optimistic-concurrency token, and then apply `set-iam-policy`.
- **Why distractors fail:**
  - **A:** `set-iam-policy` modifies allow policies, never IAM Deny policies.
  - **C:** Both JSON and YAML work identically with `set-iam-policy` and both overwrite omitted bindings.
  - **D:** Allow bindings do not silently revoke `roles/editor` or `roles/owner` unless you overwrite the policy.
- **Review:** [`ace-iam-identity-service-accounts.md`](../research/ace-iam-identity-service-accounts.md)

### Question 5 — **A** *(Section 2.2 — Database & Cache Selection)*
- **Why A is right:** (1) **AlloyDB for PostgreSQL** delivers high-throughput PostgreSQL OLTP plus a built-in columnar engine for real-time **HTAP**; (2) **Cloud Bigtable** handles millions of single-key wide-column IoT writes/sec at single-digit-ms latency and petabyte scale; (3) **Memorystore for Valkey** is Google's recommended open-source Redis-compatible in-memory cache with Private Service Connect (whereas **Memorystore for Memcached is deprecated**).
- **Why distractors fail:**
  - **B & D:** Memorystore for Memcached is deprecated for new builds; Cloud SQL lacks AlloyDB's columnar HTAP engine; Spanner is relational ACID rather than a wide-column single-key IoT time-series store.
  - **C:** BigQuery is OLAP-only (not operational Postgres OLTP), and Cloud Storage FUSE is not a sub-ms cache.
- **Review:** [`ace-databases-analytics-messaging.md`](../research/ace-databases-analytics-messaging.md)

### Question 6 — **D** *(Section 3.3 — Cloud DNS Forwarding vs. Peering Zones)*
- **Why D is right:** A Cloud DNS **Forwarding zone** (`--visibility=private --forwarding-targets=...`) forwards queries for a domain over VPN/Interconnect to target IP resolvers (like on-prem AD DNS). A Cloud DNS **Peering zone** (`--visibility=private --target-network=hub-vpc`) lets `app-vpc` resolve records using `hub-vpc`'s DNS namespace without duplicating records. Note that `--dns-name` in `gcloud dns managed-zones create` requires a **trailing dot**.
- **Why distractors fail:**
  - **A:** Public zones expose DNS structure to the internet, cannot forward privately, and omit the required trailing dot.
  - **B:** Reverses Forwarding (IP targets) and Peering (target VPC network).
  - **C:** `/etc/hosts` startup hacks don't scale and ignore native Cloud DNS hybrid forwarding.
- **Review:** [`ace-networking-and-ngfw.md`](../research/ace-networking-and-ngfw.md)

### Question 7 — **C** *(Section 1.2 — Native Cloud Billing Spend Cap Budgets)*
- **Why C is right:** While standard alerts-only budgets never stop spending, Google Cloud offers native **spend cap budgets** that automatically pause usage at 100% gross estimated list-price spend—**strictly limited** to a **single project + single eligible API service** (`Gemini API`, `Gemini Enterprise Agent Platform / Vertex AI`, `Cloud Run`, or `Cloud Run functions`) on a **monthly** schedule.
- **Why distractors fail:**
  - **A:** Overgeneralizes the alerts-only rule—`Gemini API` in a single monthly project *is* one of the four services eligible for native spend cap budgets.
  - **B:** Spend cap budgets do **not** support Organizations, Folders, multi-project scopes, quarterly windows, or arbitrary services like GCE/BigQuery.
  - **D:** Cloud Monitoring has no `--action=PAUSE_PROJECT` flag.
- **Review:** [`ace-org-projects-billing.md`](../research/ace-org-projects-billing.md)

### Question 8 — **A, D** *(Section 2.3 — VPC Peering Custom Routes & Internal LB Global Access)*
- **Why A & D are right:** (1) VPC Network Peering exchanges subnet routes automatically, **not** custom routes (static routes or Cloud Router BGP routes)—`hub-vpc` must enable **`--export-custom-routes`** and `spoke-vpc` must enable **`--import-custom-routes`**; (2) Regional Internal Load Balancers serve same-region clients only by default—enabling **Global Access** allows clients in any region (and on-premises via VPN/Interconnect) to reach the `us-central1` internal LB.
- **Why distractors fail:**
  - **B:** Auto-mode VPCs have overlapping `10.128.0.0/9` CIDRs (cannot peer) and VPC conversion is one-way (Auto → Custom only).
  - **C:** Exposing internal traffic on an External LB violates private routing.
  - **E:** VPC Network Peering is strictly **non-transitive**.
- **Review:** [`ace-networking-and-ngfw.md`](../research/ace-networking-and-ngfw.md)

### Question 9 — **C** *(Section 4.2 — GKE Autopilot Direct Workload Identity Federation)*
- **Why C is right:** **GKE Autopilot enables Workload Identity Federation (`PROJECT_ID.svc.id.goog`) by default**. For GCP services that support federated principals (like Cloud Storage), Google's recommended **Direct IAM** pattern grants the role directly to **`principal://iam.googleapis.com/projects/PROJECT_NUMBER/locations/global/workloadIdentityPools/PROJECT_ID.svc.id.goog/subject/ns/NAMESPACE/sa/KSA_NAME`**—eliminating both static JSON keys and intermediate GSAs.
- **Why distractors fail:**
  - **A:** Autopilot manages nodes automatically (no manual node pools) and JSON keys in Secrets are an anti-pattern.
  - **B:** Uses the Compute Engine default SA (violates least privilege, lacks `workloadIdentityUser` handshake, and skips the GSA-less goal).
  - **D:** You don't manage or run interactive `gcloud auth` logins on Autopilot nodes for Pod identities.
- **Review:** [`ace-iam-identity-service-accounts.md`](../research/ace-iam-identity-service-accounts.md)

### Question 10 — **B** *(Section 3.2 — Bucket Lock, Event-Based Holds & UBLA 90-Day Rule)*
- **Why B is right:** **Bucket Lock** (`--retention-period` + irreversible **`--lock-retention-period`**) enforces immutable WORM retention that **cannot be shortened or removed by anyone** (only lengthened). Placing an **event-based hold** pauses deletion and **resets** the object's retention clock once released (unlike a temporary hold, which does not reset the clock). Finally, **Uniform Bucket-Level Access (UBLA) becomes permanent after 90 consecutive days**.
- **Why distractors fail:**
  - **A:** Soft Delete maxes out at **90 days** (not 7–10 years), temporary holds don't reset retention clocks, and UBLA cannot be disabled at day 120.
  - **C & D:** Neither Autoclass nor CMEK prevents authorized admins from deleting objects, and UBLA cannot be toggled off after 90 days.
- **Review:** [`ace-storage-and-data-transfer.md`](../research/ace-storage-and-data-transfer.md)

### Question 11 — **B** *(Section 2.1 — Stateful MIGs & Regional Instance Templates)*
- **Why B is right:** **Stateful MIGs** preserve each instance's name, **persistent disks**, **internal/external IP addresses**, and metadata across autohealing recreations and rolling updates—while **regional instance templates** (`--instance-template-region`) eliminate global control-plane dependencies. Crucially, **Stateful MIGs do not support horizontal autoscaling** because stateful clusters require application-level shard/quorum rebalancing.
- **Why distractors fail:**
  - **A:** Unmanaged Instance Groups support neither autohealing, instance templates, nor autoscaling.
  - **C:** Stateless MIGs recreate disks/IPs fresh on replacement and Spot VMs are inappropriate for stateful consensus quorums.
  - **D:** Machine Images **cannot** be used as base templates for MIGs.
- **Review:** [`ace-compute-engine-vm-storage.md`](../research/ace-compute-engine-vm-storage.md)

### Question 12 — **D** *(Section 1.1 — Org Policy Hierarchy Evaluation & Dry-Run Mode)*
- **Why D is right:** In legacy list Organization Policies, setting **`inheritFromParent: true`** merges the child policy with the parent policy, and **deny always overrides allow** during reconciliation—so `us-west1` remains blocked. To audit a new policy safely before enforcing it, apply the Organization Policy in **dry-run mode**, which logs would-be violations to Cloud Audit Logs without blocking operations.
- **Why distractors fail:**
  - **A & C:** Child allows only supersede a parent policy when `inheritFromParent` is *not* set (replacement) by an authorized `orgpolicy.policyAdmin`; when merging, deny wins. Dry-run mode is a native Org Policy feature.
  - **B:** Restoring Google's default uses `restoreDefault: true`, not `inheritFromParent: true`, and IAM Recommender evaluates IAM roles, not Org Policies.
- **Review:** [`ace-org-projects-billing.md`](../research/ace-org-projects-billing.md)

### Question 13 — **A** *(Section 3.1 — GKE StatefulSets & `cos_containerd`)*
- **Why A is right:** (1) Kubernetes **`StatefulSet`s require a Headless Service (`clusterIP: None`)** to maintain stable per-Pod DNS network identities (`db-0.<svc>`, `db-1.<svc>`); (2) Scaling down or deleting a `StatefulSet` **never automatically deletes its `PersistentVolumeClaims` (PVCs)** to safeguard stateful data; (3) GKE Linux nodes run `cos_containerd`, so node-level container inspection uses **`crictl`**, not `docker`.
- **Why distractors fail:**
  - **B, C & D:** Misstate Headless Service requirements, falsely claim PVCs auto-delete or block scaling, and reference `docker` or invalid `gcloud`/`kubectl` subcommands.
- **Review:** [`ace-gke-cloud-run-event-driven.md`](../research/ace-gke-cloud-run-event-driven.md)

### Question 14 — **D** *(Section 4.1 — IAM Deny Policies with `exceptionPrincipals`)*
- **Why D is right:** **IAM Deny policies** are evaluated **before** all IAM allow policies (overriding even `roles/owner` and `roles/cloudsql.admin`), inherit downward from the Organization, block specific permissions (`cloudsql.instances.delete`), and natively support **`exceptionPrincipals`** for break-glass groups (`group:breakglass-dba@example.com`).
- **Why distractors fail:**
  - **A:** Stripping operational admin roles breaks normal day-to-day engineering.
  - **B:** IAM allow policies are strictly additive and **cannot revoke** permissions.
  - **C:** `vmExternalIpAccess` is an identity-agnostic Compute Engine external IP constraint, unrelated to Cloud SQL deletion by principal.
- **Review:** [`ace-iam-identity-service-accounts.md`](../research/ace-iam-identity-service-accounts.md)

### Question 15 — **C** *(Section 2.4 — Fabric FAST, Infrastructure Manager & Helm)*
- **Why C is right:** (1) **Cloud Foundation Fabric FAST** is Google's multi-stage Terraform landing-zone toolkit (`0-org-setup` / bootstrap, hierarchy, networking, YAML factories); (2) **Infrastructure Manager** (`config.googleapis.com` / `gcloud infra-manager`) runs Terraform serverlessly via Cloud Build with automatic GCS state and previews; (3) **Helm** packages templated Kubernetes manifests into versioned charts stored as OCI artifacts inside Artifact Registry Docker-format repos.
- **Why distractors fail:**
  - **A:** Cloud Deployment Manager is legacy/superseded; Config Connector reconciles K8s CRDs rather than running managed HCL blueprints.
  - **B & D:** Mismatch visual canvases, developer IDEs, and GitOps controllers against the three workflows.
- **Review:** [`ace-iac-ai-tooling-dev-platforms.md`](../research/ace-iac-ai-tooling-dev-platforms.md)

### Question 16 — **B, E** *(Section 1.1 — Global, Regional & Zonal Resource Scopes)*
- **Why B & E are right:** **Global** resources include **VPC networks**, **classic VPC firewall rules**, **Standard (and Archive) snapshots**, and **Custom Images**. **Regional** resources include **Subnets**, **Regional MIGs**, **Snapshot Schedules** (`resource-policies`), and **Regional Persistent Disks / Hyperdisk Balanced HA**.
- **Why distractors fail:**
  - **A:** VPCs and classic VPC firewall rules are global, while Compute Engine VM instances are **zonal**.
  - **C:** Subnets, Cloud NAT gateways, and Snapshot Schedules are **regional**, not zonal.
  - **D:** Subnets and Regional MIGs are regional, while Local SSDs are **zonal**.
- **Review:** [`ace-org-projects-billing.md`](../research/ace-org-projects-billing.md) · [`ace-compute-engine-vm-storage.md`](../research/ace-compute-engine-vm-storage.md)

### Question 17 — **A** *(Section 3.4 — Profiler, Managed Prometheus & Log-Based Alerts)*
- **Why A is right:** (1) **Cloud Profiler** produces continuous, low-overhead CPU and heap/memory flame graphs inside a service's code; (2) **Google Cloud Managed Service for Prometheus (GMP)** provides fully managed PromQL + Grafana querying on Google's Monarch backend with **24-month retention**; (3) A **log-based alerting policy** fires immediately on a **single matching log entry** and can extract JSON payload labels into the notification.
- **Why distractors fail:**
  - **B:** Query Insights targets SQL databases (not app binary CPU/heap), VPC Flow Logs track 5-tuple network flows, and rate alerts wait on aggregated counts rather than firing with payload fields on a single event.
  - **C & D:** Cloud Trace measures cross-service RPC latency (already completed), and Index Advisor/Asset Inventory/Service Health do not provide PromQL or log alerts.
- **Review:** [`ace-observability-diagnostics-health.md`](../research/ace-observability-diagnostics-health.md)

### Question 18 — **D** *(Section 2.2 — Firestore Enterprise Edition & MongoDB Compatibility)*
- **Why D is right:** **Firestore Enterprise edition** provides serverless NoSQL document scaling with native **MongoDB compatibility** (MongoDB drivers & MQL), **up to 16 MiB documents**, and an advanced query engine (aggregations/joins) with **optional indexes** (supporting direct collection scans without mandatory pre-built composite indexes).
- **Why distractors fail:**
  - **A & B:** Firestore Standard edition enforces a **1 MiB** max document size, requires covered indexes for all queries, and lacks MongoDB wire/MQL compatibility (Datastore mode targets legacy App Engine/Datastore apps).
  - **C:** Bigtable is a single-key wide-column store, not a MongoDB-compatible document database with joins/aggregations.
- **Review:** [`ace-databases-analytics-messaging.md`](../research/ace-databases-analytics-messaging.md)

### Question 19 — **A** *(Section 4.2 — Google-Managed Service Agents)*
- **Why A is right:** **Google-managed Service Agents** (`service-PROJECT_NUMBER@compute-system.iam.gserviceaccount.com`, `service-PROJECT_NUMBER@gcp-sa-*.iam.gserviceaccount.com`) are Google-operated identities that allow GCP services (like MIG autoscalers and Cloud Run CMEK decrypters) to act on resources inside your project. Stripping their `serviceAgent` or `cryptoKeyEncrypterDecrypter` bindings breaks managed control-plane automation even when human Owner roles remain intact.
- **Why distractors fail:**
  - **B & C:** Fabricated platform behaviors.
  - **D:** You cannot create or manage static JSON keys for Google-managed Service Agents.
- **Review:** [`ace-iam-identity-service-accounts.md`](../research/ace-iam-identity-service-accounts.md) · [`ace-compute-engine-vm-storage.md`](../research/ace-compute-engine-vm-storage.md)

### Question 20 — **C** *(Section 3.1 — GKE Gateway API Traffic Splitting & Autopilot Bursting)*
- **Why C is right:** (1) On GKE, native L7 weighted traffic splitting uses the **Kubernetes Gateway API** (`HTTPRoute` with `spec.rules[].backendRefs[].weight`), and because GKE Gateway does **not** infer load-balancer health checks from Pod readiness probes, non-`/` health paths require a **`HealthCheckPolicy`** CRD; (2) Since **GKE 1.30.2+**, Autopilot supports **Pod bursting** (`limits > requests`, `Burstable` QoS) so Pods can burst into unused node capacity while **billing remains strictly based on Pod resource `requests`**.
- **Why distractors fail:**
  - **A:** Standard Kubernetes `Ingress` lacks native weighted splitting, and the "Autopilot never allows `limits > requests`" rule is outdated on GKE 1.30.2+.
  - **B:** `--to-revisions` is a `gcloud run` flag (not GKE), and Autopilot bills on `requests`, not `limits`.
  - **D:** Headless Services are for StatefulSet DNS, and Autopilot bills per Pod request, not per VM node.
- **Review:** [`ace-gke-cloud-run-event-driven.md`](../research/ace-gke-cloud-run-event-driven.md)

### Question 21 — **B** *(Section 1.1 — Cloud Identity + GCDS + SAML 2.0 SSO)*
- **Why B is right:** Because the company needs **Google Workspace** and native **Cloud Identity Google Groups** synced from on-premises Active Directory/LDAP, deploy **Google Cloud Directory Sync (GCDS)** for automated **one-way** sync of users, groups, and OUs (passwords are never synced) and configure a third-party **SAML 2.0 SSO** profile so authentication and MFA stay with the corporate IdP.
- **Why distractors fail:**
  - **A:** Workload Identity Federation is for non-human external workloads.
  - **C:** Sync-less Workforce Identity Federation avoids Cloud Identity user provisioning, so it does **not** provision Google Workspace accounts or native Cloud Identity Google Groups.
  - **D:** Uploading cleartext passwords violates security requirements and manual CSVs fail automated lifecycle removal.
- **Review:** [`ace-iam-identity-service-accounts.md`](../research/ace-iam-identity-service-accounts.md)

### Question 22 — **A** *(Section 2.3 — Cross-Cloud Interconnect vs. Partner Interconnect)*
- **Why A is right:** **Cross-Cloud Interconnect** provides direct 10 Gbps or 100 Gbps private connectivity between Google Cloud and another cloud provider (**AWS, Azure, OCI, or Alibaba Cloud**) without hairpinning through on-premises routers or traversing the public internet. **Partner Interconnect** delivers **50 Mbps – 50 Gbps** private connectivity via a telecom carrier when an on-premises facility cannot meet Google directly in a colocation PoP or needs sub-10G bandwidth.
- **Why distractors fail:**
  - **B:** VPC Network Peering works only between GCP VPCs (not AWS VPCs), and Dedicated Interconnect requires meeting Google at a colocation PoP at 10G/100G minimums.
  - **C & D:** Classic VPN uses the public internet (1–3 Gbps/tunnel), Shared VPC is single-GCP-Org only, and PGA/Private NAT are not physical hybrid circuits.
- **Review:** [`ace-networking-and-ngfw.md`](../research/ace-networking-and-ngfw.md)

### Question 23 — **A, C** *(Section 3.2 — CMEK Across Cloud SQL, Firestore & Cloud Storage)*
- **Why A & C are right:** (1) Cloud KMS keys **must match the exact region or multi-region** of the encrypted data (`us-central1` key for primary SQL & bucket, `us-east1` key for the `us-east1` cross-region replica, `us` multi-region key for `nam5` Firestore), and each service's **Google-managed service agent** requires **`roles/cloudkms.cryptoKeyEncrypterDecrypter`**; (2) Cloud SQL and Bigtable CMEK **must be set at creation time** (cannot be enabled in-place later), and destroying a GCS CMEK blocks reading object *data* while listing, deleting, and reading most metadata still work.
- **Why distractors fail:**
  - **B:** `global` KMS keys cannot be used for CMEK on regional/multi-regional storage and database services.
  - **D:** User KMS admin roles never substitute for the product **service agent's** `cryptoKeyEncrypterDecrypter` permission.
  - **E:** Destroying a key renders encrypted payload data unreadable; it does not delete bucket/instance resources from GCP.
- **Review:** [`ace-storage-and-data-transfer.md`](../research/ace-storage-and-data-transfer.md) · [`ace-databases-analytics-messaging.md`](../research/ace-databases-analytics-messaging.md)

### Question 24 — **C** *(Section 4.1 — Custom IAM Role Permissions, Quotas & Deletion Lifecycle)*
- **Why C is right:** (1) Permissions marked **`NOT_SUPPORTED`** in `queryTestablePermissions` cannot be included in custom roles (`gcloud iam roles create` fails immediately); (2) Custom roles have a hard cap of **300 per project** (and **300 per organization**), and deleting a custom role starts a **7-day undelete window** (during which it **still counts against the 300-role quota**) followed by up to **30 days** of purge—preventing Role ID reuse for up to ~44 days total.
- **Why distractors fail:**
  - **A:** Custom roles exist at Project and Organization levels (**never** Folder level), and deleted Role IDs lock out until permanent purge.
  - **B:** `SUPPORTED` permissions *are* production-ready for custom roles, and the quota is 300, not 10.
  - **D:** Custom roles bundle granular `service.resource.verb` permissions, and `undelete` is strictly 7 days (not 365).
- **Review:** [`ace-iam-identity-service-accounts.md`](../research/ace-iam-identity-service-accounts.md)

### Question 25 — **B** *(Section 2.1 — GKE Autopilot, VPC-Native Ranges & DNS Control Plane)*
- **Why B is right:** **GKE Autopilot** eliminates node management, bills on Pod resource requests, is **always regional** and **VPC-native** (node IPs from subnet primary range; Pod and Service IPs from two subnet secondary ranges), supports `--enable-private-nodes`, and offers the **DNS-based control-plane endpoint** governed by IAM and VPC Service Controls without static CIDR lists or bastion hosts.
- **Why distractors fail:**
  - **A & D:** Routes-based (`--no-enable-ip-alias`), zonal, public-node, or `0.0.0.0/0` control-plane configs violate every security and operational requirement.
  - **C:** Self-managed `kubeadm` VMs maximize operational burden.
- **Review:** [`ace-gke-cloud-run-event-driven.md`](../research/ace-gke-cloud-run-event-driven.md)

### Question 26 — **D** *(Section 3.4 — SIEM Log Streaming & Policy Denied Exclusion Filters)*
- **Why D is right:** Google's reference architecture for real-time org-wide SIEM streaming (Splunk) is an **Organization-level aggregated Log Router sink (`--include-children`) → Pub/Sub → Dataflow → Splunk** (granting the sink's `writerIdentity` `roles/pubsub.publisher`). Meanwhile, **Admin Activity** audit logs live in `_Required` (free, fixed 400 days, non-deletable), whereas **Policy Denied** audit logs live in **`_Default`** (billed, 30-day default) and **cannot be disabled in audit config**—you stop storing/paying for noisy Policy Denied entries by adding a **Log Router exclusion filter** on `_Default`.
- **Why distractors fail:**
  - **A:** Neither Admin Activity nor Policy Denied audit logs can be disabled via audit config, and cron emails aren't real-time SIEM streaming.
  - **B & C:** `_Required` cannot be deleted and does **not** hold Policy Denied logs.
- **Review:** [`ace-observability-diagnostics-health.md`](../research/ace-observability-diagnostics-health.md)

### Question 27 — **A** *(Section 1.2 — `roles/billing.costsManager` vs. `roles/billing.admin`)*
- **Why A is right:** **`roles/billing.costsManager`** grants least-privilege cost governance: viewing costs, managing budgets, and configuring **usage cost** BigQuery exports—while explicitly preventing project linking/unlinking and payment-method changes. Enabling the **Pricing data** BigQuery export requires **`roles/billing.admin`** (and Pricing data export is strictly forward-only, never retroactive).
- **Why distractors fail:**
  - **B:** `roles/billing.viewer` is read-only (cannot create budgets or BigQuery exports).
  - **C:** `roles/billing.user` links projects to billing accounts (which the analyst must *not* have), and Pricing SKU tables are separate from Standard usage export.
  - **D:** `roles/billing.creator` is an Org-level role for creating *new* billing accounts, and neither regional datasets nor Pricing exports ever backfill.
- **Review:** [`ace-org-projects-billing.md`](../research/ace-org-projects-billing.md)

### Question 28 — **C** *(Section 2.2 — Transfer Appliance vs. Storage Transfer Service Agent Pools)*
- **Why C is right:** (1) Transferring 240 TB over a 45 Mbps link would take over 1.3 years online—order a physical encrypted **Transfer Appliance (`TA300 V2`, 300 TB capacity)** to meet the 30-day deadline; (2) For 50 TB over a 10 Gbps link requiring continuous sync and daytime WAN protection, deploy **Storage Transfer Service for on-premises data** using containerized transfer **agent pools** with scheduled **bandwidth throttling**.
- **Why distractors fail:**
  - **A & D:** 45 Mbps online transfers miss the 30-day deadline by more than a year, and physical appliances are wrong for continuous incremental syncing.
  - **B:** Cloud-to-Cloud STS pulls from S3/Azure/HTTP/GCS (not local NFS without transfer agents), and BigQuery DTS loads SaaS/warehouse feeds into BigQuery.
- **Review:** [`ace-storage-and-data-transfer.md`](../research/ace-storage-and-data-transfer.md)

### Question 29 — **B** *(Section 4.2 — Extending Short-Lived Token Lifetimes & Unsetting CLI Impersonation)*
- **Why B is right:** (1) Impersonated OAuth 2.0 access tokens default to a **1-hour (`3600s`)** maximum lifetime; extending `--lifetime` up to **12 hours (`43200s`)** is only allowed when the target service account is permitted by the **`constraints/iam.allowServiceAccountCredentialLifetimeExtension`** Organization Policy; (2) Persistent `gcloud` impersonation set via `gcloud config set auth/impersonate_service_account` stays active on every CLI call until cleared with **`gcloud config unset auth/impersonate_service_account`**.
- **Why distractors fail:**
  - **A & D:** Neither `roles/owner` nor `serviceAccountUser` extends OAuth token lifetimes beyond `3600s`, and SDK reinstalls/`~/.kube/config` edits don't fix `gcloud` config properties.
  - **C:** Static JSON keys are an anti-pattern when 6–12 hour short-lived tokens are natively supported via the lifetime extension Org Policy.
- **Review:** [`ace-iam-identity-service-accounts.md`](../research/ace-iam-identity-service-accounts.md)

### Question 30 — **C, D** *(Section 3.1 — Cloud Workstations & BigQuery Notebooks / `bigframes`)*
- **Why C & D are right:** (1) **Cloud Workstations** provisions browser/SSH-accessible containerized IDEs (Code-OSS, JetBrains, custom images) inside your VPC via a regional **Workstation Cluster** (a regional VPC attachment, *not* a GKE cluster) and **Workstation Configuration** (`--disable-public-ip-addresses`), pairing ephemeral VMs with persistent home disks inside VPC-SC perimeters; (2) **BigQuery notebooks** (Colab Enterprise in BigQuery Studio) pair SQL + Python with **BigQuery DataFrames (`bigframes.pandas`)**, pushing 5 TB dataframe execution server-side into BigQuery's engine (avoiding notebook RAM OOMs) with native scheduled runs.
- **Why distractors fail:**
  - **A & B:** Public RDP VMs expose code/network surfaces, and loading 5 TB into local pandas RAM on an `e2-medium` (4 GB RAM) crashes immediately.
  - **E:** Cloud Workstations clusters are **not** GKE clusters.
- **Review:** [`ace-iac-ai-tooling-dev-platforms.md`](../research/ace-iac-ai-tooling-dev-platforms.md)

### Question 31 — **D** *(Section 2.3 — Hierarchical Firewall `goto_next` & NGFW Enforcement Order)*
- **Why D is right:** In Cloud NGFW **Hierarchical Firewall Policies**, `allow` or `deny` terminates evaluation immediately—you must use **`goto_next`** to delegate matching traffic down to lower-level folder/VPC policies. At the VPC level, the default evaluation order (`AFTER_CLASSIC_FIREWALL`) evaluates Classic VPC firewall rules *before* Global/Regional Network Firewall Policies; running `gcloud compute networks update <vpc> --network-firewall-policy-enforcement-order=BEFORE_CLASSIC_FIREWALL` moves Global and Regional NGFW policies *ahead* of Classic VPC rules.
- **Why distractors fail:**
  - **A & B:** `allow` and `deny` stop evaluation immediately (never delegating downward), and `AFTER_CLASSIC_FIREWALL` is the default, not `BEFORE_CLASSIC_FIREWALL`.
  - **C:** Cloud NGFW policies **do not support** legacy `--target-tags` (they use IAM-governed secure Tags).
- **Review:** [`ace-networking-and-ngfw.md`](../research/ace-networking-and-ngfw.md)

### Question 32 — **B** *(Section 1.1 — Checking Zonal Accelerator Availability & Quota Types)*
- **Why B is right:** Accelerators and machine types vary by zone; check exact zonal GPU availability with **`gcloud compute accelerator-types list --filter="zone~europe-west1 AND name:nvidia-l4"`**. GPU counts are project/regional **allocation quotas** (request an increase via Cloud Quotas using `roles/servicemanagement.quotaAdmin`), whereas `Queries per minute` is a **rate quota** that refills automatically per window (address bursty polling with exponential backoff/caching, or request a higher rate quota).
- **Why distractors fail:**
  - **A:** `gcloud services list` lists APIs (not zonal GPU availability), and quotas are adjustable (unlike system limits).
  - **C:** Quotas are scoped per **project** (not shared across a billing account), and `kubectl` cannot inspect GCP zonal hardware catalogs.
  - **D:** `gcloud quotas reset` does not exist and relinking billing never increases GPU quotas.
- **Review:** [`ace-org-projects-billing.md`](../research/ace-org-projects-billing.md) · [`ace-compute-engine-vm-storage.md`](../research/ace-compute-engine-vm-storage.md)

### Question 33 — **A** *(Section 3.2 — Cloud Storage Archive Costs & Parallel Composite Upload Hashing)*
- **Why A is right:** Four classic ACE storage traps in one scenario: (1) All four GCS classes—including **`ARCHIVE`**—provide **millisecond access latency** (never multi-hour tape thaw); (2) Overwriting or deleting an `ARCHIVE` object after 10 days incurs a **355-day prorated early deletion fee** (365-day minimum duration); (3) Class A (`PUT`, `LIST`) and Class B (`GET`) operations are **10×–125× more expensive** in `ARCHIVE` than `STANDARD`; and (4) **Parallel composite uploads produce only a `CRC32C` checksum (no `MD5` hash)**.
- **Why distractors fail:**
  - **B, C & D:** Repeat the false tape-thaw myth, misstate Archive's 365-day minimum duration and higher per-op fees, and misattribute missing `md5Hash` to UBLA.
- **Review:** [`ace-storage-and-data-transfer.md`](../research/ace-storage-and-data-transfer.md)

### Question 34 — **A** *(Section 4.1 — Time-Bound & Resource-Scoped IAM Conditions)*
- **Why A is right:** **IAM Conditions** use Common Expression Language (CEL) attributes—such as `request.time < timestamp("2027-02-01T00:00:00Z")` and `resource.name` prefix matching—directly on an IAM role binding (`roles/compute.instanceAdmin.v1`) so access is restricted to `pentest-*` VMs and stops evaluating to `true` at the exact expiration timestamp with zero cleanup scripts.
- **Why distractors fail:**
  - **B:** Violates least privilege across the entire project, and IAM Recommender surfaces 90-day insights rather than auto-expiring scheduled grants.
  - **C:** An IAM Deny policy *blocks* permissions (it never grants `instanceAdmin.v1`), and expiring a Deny policy would *unblock* access after Feb 1.
  - **D:** Organization Policies enforce identity-agnostic resource guardrails, not per-group IAM role grants.
- **Review:** [`ace-iam-identity-service-accounts.md`](../research/ace-iam-identity-service-accounts.md)

### Question 35 — **C** *(Section 2.1 — Hyperdisk ML & Ephemeral Local SSD)*
- **Why C is right:** **Google Cloud Hyperdisk ML (`hyperdisk-ml`)** is purpose-built for shared **read-only** ML model weights/datasets attached concurrently to up to **2,500 VMs** in a zone with massive provisioned aggregate throughput. **Local SSD / Titanium SSD** provides the lowest-latency physically attached ephemeral scratch space (discarded on VM stop, as permitted here).
- **Why distractors fail:**
  - **A:** `pd-standard` cannot be mounted read-write across 600 VMs and bottlenecks on HDD throughput; Archive Snapshots are cold backups, not mounted scratch disks.
  - **B:** `hyperdisk-balanced-high-availability` multi-writer caps at **8 VMs** (not 600 or 1,000).
  - **D:** `hyperdisk-extreme` is single-VM Tier-0 DB block storage requiring high-vCPU VMs (e.g., `c3` ≥88 / `c4` ≥96 / `n2` ≥80 vCPUs, never `e2-micro`).
- **Review:** [`ace-compute-engine-vm-storage.md`](../research/ace-compute-engine-vm-storage.md)

### Question 36 — **B** *(Section 3.3 — Cloud NAT External IP Bypass & Stopped VM / Idle IP Billing)*
- **Why B is right:** (1) **VMs that have an external IP address always bypass Public Cloud NAT** and send internet egress using their own external IP—remove the ephemeral external IP from `worker-15` so its traffic exits via the allowlisted `--nat-external-ip-pool` addresses; (2) Stopping a VM halts vCPU/RAM compute charges, **not** block storage charges—**provisioned disk capacity and Hyperdisk IOPS/throughput continue billing until disks are deleted**, and **unattached reserved static external IPs accrue idle IP fees until released**.
- **Why distractors fail:**
  - **A:** Cloud NAT explicitly supports static external IP pools (`--nat-external-ip-pool`), and stopped VM disks/idle static IPs never stop billing automatically.
  - **C:** Private Google Access has no effect on VMs with external IPs and doesn't block Cloud NAT; stopped VMs don't pay vCPU/RAM.
  - **D:** Cloud NAT is a **regional** resource attached to a Cloud Router (not per-VM global), and durable disks—not stopped Local SSDs—persist and bill while stopped.
- **Review:** [`ace-networking-and-ngfw.md`](../research/ace-networking-and-ngfw.md) · [`ace-compute-engine-vm-storage.md`](../research/ace-compute-engine-vm-storage.md)

### Question 37 — **D** *(Section 1.1 — Cloud Asset Inventory + Gemini Cloud Assist & Consistency Boundaries)*
- **Why D is right:** **Cloud Asset Inventory** integrates directly with **Gemini Cloud Assist** in Cloud Console for natural-language asset/posture analysis and supports `analyze-move` for pre-migration hierarchy checks across orgs, folders, and projects. However, Cloud Asset Inventory is **eventually consistent**—Google explicitly warns **against** querying it for real-time production control/data-plane decisions where stale state breaks availability or security (call live service/IAM APIs directly instead).
- **Why distractors fail:**
  - **A:** Cloud Trace measures distributed request latency, and Cloud Asset Inventory is not strongly consistent for live request-path gating.
  - **B & C:** Pricing exports and Flow Logs don't answer asset inventory/move analysis, and Cloud Asset Inventory operates across full orgs and folders.
- **Review:** [`ace-org-projects-billing.md`](../research/ace-org-projects-billing.md) · [`ace-iac-ai-tooling-dev-platforms.md`](../research/ace-iac-ai-tooling-dev-platforms.md)

### Question 38 — **B** *(Section 2.2 — Cloud SQL HA vs. Enterprise Plus Cross-Region DR)*
- **Why B is right:** Classic ACE trap: **Cloud SQL High Availability (HA) is strictly regional** (synchronous primary + standby across two zones *in the same region*) and **does not survive a full regional outage**. Achieving managed cross-region disaster-recovery failover and **zero-data-loss planned switchover** to `us-east1` requires **Cloud SQL Enterprise Plus** with **Point-in-Time Recovery (PITR)** enabled and a **cross-region DR read replica**.
- **Why distractors fail:**
  - **A:** Confuses multi-zone regional HA with multi-region replication.
  - **C:** Weekly SQL dumps stored in the *same* `us-central1` region neither survive a `us-central1` outage nor achieve RPO = 0.
  - **D:** CMEK cannot be toggled in-place on an existing Cloud SQL instance and has nothing to do with cross-region replication.
- **Review:** [`ace-databases-analytics-messaging.md`](../research/ace-databases-analytics-messaging.md)

### Question 39 — **B, C** *(Section 4.2 — Authenticated Eventarc → Private Cloud Run IAM)*
- **Why B & C are right:** Under Domain Restricted Sharing, Cloud Run services remain **private** (authenticated). For Eventarc Standard to invoke `invoice-processor` using `trigger-sa`: (1) `trigger-sa` must hold **`roles/run.invoker`** on the `invoice-processor` Cloud Run service (**B**), and (2) the engineer creating the trigger with `--service-account=trigger-sa` must hold **`roles/iam.serviceAccountUser`** (`iam.serviceAccounts.actAs`) **on** `trigger-sa` (**C**).
- **Why distractors fail:**
  - **A & E:** `allAuthenticatedUsers` is also blocked by Domain Restricted Sharing (and exposes the endpoint to any Google account worldwide), and disabling org-wide guardrails is unnecessary because Eventarc natively sends authenticated OIDC requests as `trigger-sa`.
  - **D:** Eventarc uses Google-managed short-lived OIDC tokens for `trigger-sa`, never static JSON keys.
- **Review:** [`ace-gke-cloud-run-event-driven.md`](../research/ace-gke-cloud-run-event-driven.md) · [`ace-iam-identity-service-accounts.md`](../research/ace-iam-identity-service-accounts.md)

### Question 40 — **D** *(Section 3.1 — Cloud Run Scaling Controls & Memory Non-Autoscaling)*
- **Why D is right:** Setting **`--min-instances=1`** (or higher) keeps warm instances ready to eliminate cold starts (incurring idle charges); setting **`--max-instances`** caps scale-out so flash traffic cannot exhaust Cloud SQL's 60-connection ceiling (paired with connection pooling and tuned `--concurrency`). Crucially, **Cloud Run autoscales horizontally only on CPU utilization and request concurrency (60% default target)—it NEVER autoscales on memory utilization**; a memory leak simply hits the container memory limit and crashes the instance (`OOM`).
- **Why distractors fail:**
  - **A:** `--min-instances=0` keeps cold starts, `--concurrency=1` *multiplies* instance count and connection pressure, and Cloud Run never autoscales on memory.
  - **B:** Cloud Run Jobs do not serve HTTP requests.
  - **C:** `--max-instances=1000` worsens Cloud SQL connection exhaustion and falsely claims memory autoscaling exists.
- **Review:** [`ace-gke-cloud-run-event-driven.md`](../research/ace-gke-cloud-run-event-driven.md)

### Question 41 — **A** *(Section 2.1 — Pub/Sub Export Subscriptions vs. Pull Subscriptions)*
- **Why A is right:** Pub/Sub supports multiple independent subscriptions fanning out from one topic: (1) a **Pub/Sub BigQuery Export subscription** writes raw messages directly into BigQuery with zero Dataflow compute cost/ops when no stream transformation is needed; and (2) a **Pub/Sub Pull subscription** lets private GKE worker Pods initiate outbound connections to pull batches at multi-GB/s throughput without exposing any public HTTPS webhook.
- **Why distractors fail:**
  - **B:** Running Dataflow purely to pass unchanged messages wastes compute/ops, and Dataflow doesn't "SSH-push" into Pods.
  - **C:** Pub/Sub Push requires a **publicly routable HTTPS endpoint** with a valid TLS certificate (cannot push directly to private RFC 1918 Pod IPs over plain HTTP), and topics support many subscriptions.
  - **D:** Cloud Tasks is single-consumer task dispatch (not multi-subscriber pub-sub fan-out).
- **Review:** [`ace-gke-cloud-run-event-driven.md`](../research/ace-gke-cloud-run-event-driven.md) · [`ace-databases-analytics-messaging.md`](../research/ace-databases-analytics-messaging.md)

### Question 42 — **C** *(Section 1.1 — Multi-Project Metrics Scope & Aggregated Log Sinks)*
- **Why C is right:** (1) Adding the 60 application projects as monitored projects inside `sre-monitoring`'s **Cloud Monitoring Metrics Scope** (officially supporting up to **375 projects** per Metrics Scope) lets SREs chart and run metric-based alerts across all 60 projects at read time with **zero metric duplication**; (2) Creating a folder-level **aggregated Log Router sink (`--include-children`)** on `Production` automatically captures matching logs from current and **future** child projects into `sec-audit-vault` (once the sink's `writerIdentity` is granted `roles/logging.bucketWriter`).
- **Why distractors fail:**
  - **A & B:** Log Router sinks do not route Monitoring metrics, Shared VPC does not merge Monitoring/Logging across projects, and manual CLI reads don't scale.
  - **D:** **Log-based alerting policies** are single-project only (they do **not** span a Metrics Scope), and `_Required` isn't a central cross-project vault.
- **Review:** [`ace-observability-diagnostics-health.md`](../research/ace-observability-diagnostics-health.md)

### Question 43 — **C** *(Section 3.2 — Database CLIs, Auth Proxies & Restore Semantics)*
- **Why C is right:** (1) **Cloud SQL Auth Proxy** (and AlloyDB Auth Proxy) provides IAM-authenticated, TLS-encrypted tunnels without managing static IP allowlists, and `gcloud sql import`/`export` accesses GCS using the **Cloud SQL instance's own service account**; (2) **`cbt`** is Bigtable's data-plane CLI for reading/writing rows, whereas **`gcloud bigtable`** handles control-plane admin (instances, clusters, backups); (3) Restoring backups in **AlloyDB, Spanner, Firestore, and Bigtable always creates a NEW cluster/database/table**, whereas Cloud SQL can restore over an existing instance.
- **Why distractors fail:**
  - **A:** Reverses `gcloud bigtable` vs. `cbt` and falsely claims in-place overwrite restores across all five engines.
  - **B:** `--region` is not even a valid flag on `gcloud sql connect` (which is for ad-hoc sessions, not production microservices), and `gcloud sql import` uses the instance SA, not laptop credentials.
  - **D:** `gcloud firestore execute-sql` does not exist, and Spanner PITR (`version_retention_period` / `FOR SYSTEM_TIME AS OF`) runs online without shutting down the instance.
- **Review:** [`ace-databases-analytics-messaging.md`](../research/ace-databases-analytics-messaging.md)

### Question 44 — **D** *(Section 4.2 — Post-2024 Default SA Posture & Legacy OAuth Scopes)*
- **Why D is right:** (1) Organizations created after May 3, 2024 enforce **`constraints/iam.automaticIamGrantsForDefaultServiceAccounts`** by default, so the Compute Engine default service account is still created with zero automatic `roles/editor` grant—requiring explicit least-privilege IAM roles (best practice: dedicated user-managed SA + `--scopes=cloud-platform`); (2) Effective VM/node permissions equal the **intersection** of OAuth access scopes and IAM roles, and **access scopes cannot be changed on an existing GKE node pool** (you must create a new node pool and migrate Pods, or use Workload Identity Federation).
- **Why distractors fail:**
  - **A:** `--scopes=cloud-platform` authorizes the broadest OAuth scope so IAM governs access cleanly; `kubectl edit node` cannot change GCE VM OAuth scopes.
  - **B & C:** Static JSON keys are never required on GCE, default SAs are still created (just without `roles/editor`), and Autopilot does not rely on legacy node OAuth scope editing.
- **Review:** [`ace-iam-identity-service-accounts.md`](../research/ace-iam-identity-service-accounts.md) · [`ace-gke-cloud-run-event-driven.md`](../research/ace-gke-cloud-run-event-driven.md)

### Question 45 — **B** *(Section 2.3 — Regional Standard-Tier App LB & Global Proxy Network LB)*
- **Why B is right:** (1) A single-region HTTPS API optimizing for lower egress cost over global backbone entry fits a **Regional External Application Load Balancer** on **Standard Network Service Tier** (ISP "hot-potato" transit); (2) A global **non-HTTP TCP/TLS** service needing edge SSL offload, a single global anycast IP, and multi-region failover requires a **Global External Proxy Network Load Balancer**, which **mandates Premium Network Service Tier**.
- **Why distractors fail:**
  - **A & C:** Global Load Balancers **cannot** run on Standard Tier, Internal LBs are not internet-facing, and Application LBs only handle HTTP(S) (not arbitrary non-HTTP TCP).
  - **D:** Passthrough Network LBs are regional-only and **never** terminate HTTPS/SSL.
- **Review:** [`ace-networking-and-ngfw.md`](../research/ace-networking-and-ngfw.md)

### Question 46 — **B** *(Section 3.4 — VPC Flow Logs Timing vs. Firewall Rules Logging Protocols)*
- **Why B is right:** Two high-yield network logging mechanics: (1) **VPC Flow Logs** sample **egress packets *before* egress firewall rules** (so blocked outbound TCP `4444` appears in Flow Logs *and* Firewall Rules Logging), whereas **ingress packets are sampled *after* ingress firewall rules** (so blocked inbound TCP `23` is dropped before Flow Logs and appears *only* in the explicit rule's Firewall Rules Logging); (2) **Firewall Rules Logging records TCP and UDP connections only**—so **ICMP (`ping`) never appears in Firewall Rules Logging**, though allowed ICMP flows can appear in VPC Flow Logs.
- **Why distractors fail:**
  - **A, C & D:** Ignore pre-egress vs. post-ingress Flow Log sampling order and miss Firewall Rules Logging's TCP/UDP-only restriction.
- **Review:** [`ace-observability-diagnostics-health.md`](../research/ace-observability-diagnostics-health.md)

### Question 47 — **C** *(Section 1.2 — Cross-Organization Billing Accounts & Unlinking Impact)*
- **Why C is right:** Cloud Billing accounts sit **outside** any single Organization tree: **one Cloud Billing account can pay for projects across multiple GCP Organizations** (provided the operator holds `roles/billing.user` on the billing account and `roles/billing.projectManager` on each target project), while **one project links to at most one billing account** at a time. Running `gcloud billing projects unlink` on an active project **immediately shuts down paid billable services/resources**.
- **Why distractors fail:**
  - **A:** Billing accounts are not restricted 1:1 to a single Organization, and unlinking does not keep paid VMs/Cloud SQL running on Free Tier.
  - **B:** A project can never split charges across two billing accounts simultaneously.
  - **D:** Workforce Identity Federation has nothing to do with merging billing accounts, and unlinking stops paid services rather than bypassing 30-day project deletion rules.
- **Review:** [`ace-org-projects-billing.md`](../research/ace-org-projects-billing.md)

### Question 48 — **A** *(Section 2.4 — Gemini CLI vs. Google Antigravity)*
- **Why A is right:** (1) **Gemini CLI (`@google/gemini-cli`)** is Google's open-source terminal AI agent usable locally or in Cloud Shell, supporting installable **Extensions (`gemini-extension.json`)** that bundle **MCP servers**, playbooks (`GEMINI.md`), and custom `.toml` slash commands for `gcloud`, BigQuery, Cloud SQL, and Cloud Run; (2) **Google Antigravity** is Google's agent-first development platform (Antigravity IDE, desktop **Agent Manager**, `agy` CLI, built-in browser QA, and the **Google Cloud Developer Plugin** enforcing live-doc MCP grounding and IAM/cost guardrails).
- **Why distractors fail:**
  - **B, C & D:** Application Design Center is a Console visual Terraform/App Hub template canvas, Database Center is fleet DB ops, Config Connector is K8s CRDs, and Cloud Deployment Manager is legacy IaC.
- **Review:** [`ace-iac-ai-tooling-dev-platforms.md`](../research/ace-iac-ai-tooling-dev-platforms.md)

### Question 49 — **A, E** *(Section 4.2 — Multi-Cloud Workload Identity Federation Hardening & Direct IAM)*
- **Why A & E are right:** (1) When trusting shared public IdPs (AWS, GitLab, GitHub), you **must enforce a CEL `--attribute-condition`** on the Workload Identity Pool provider restricting your exact AWS account ID or GitLab group/project path—otherwise *any* tenant on that public IdP could satisfy basic issuer validation (**A**); (2) Because Cloud Storage natively supports federated principals, granting `roles/storage.objectViewer` directly to **`principalSet://iam.googleapis.com/projects/PROJECT_NUMBER/locations/global/workloadIdentityPools/POOL_ID/...`** (**E**) avoids both static JSON keys and intermediate GSA sprawl.
- **Why distractors fail:**
  - **B:** Workforce Identity Federation is org-level for **human** users, not AWS/GitLab workloads.
  - **C:** Omitting `--attribute-condition` on a public IdP opens a severe cross-tenant confused-deputy vulnerability.
  - **D:** Static JSON keys violate keyless federation best practices.
- **Review:** [`ace-iam-identity-service-accounts.md`](../research/ace-iam-identity-service-accounts.md)

### Question 50 — **D** *(Section 3.4 — Cloud Hub, Gemini Cloud Assist Investigations & Active Assist)*
- **Why D is right:** (1) **Cloud Hub** is Google Cloud's unified application-centric operations console (built on **App Hub**) combining **Personalized Service Health** outages/maintenance, Cloud Monitoring alerts, deployments, quotas/capacity, and Security Command Center posture; (2) **Gemini Cloud Assist Investigations** correlates logs, metrics, alerts, and Asset Inventory configs into automated root-cause hypotheses with Support handoff (requiring **`roles/geminicloudassist.investigationCreator`** or `investigationOwner`); (3) **Active Assist** (`google.compute.instance.IdleResourceRecommender` and Rightsizing) detects idle and oversized VMs.
- **Why distractors fail:**
  - **A:** Database Center focuses specifically on database fleets rather than full App Hub applications, Cloud Profiler profiles code CPU/heap, and Quota Adjuster raises quotas rather than identifying idle VMs.
  - **B & C:** Mismatch latency tracing, terminal CLI, visual blueprint design, and GCS WORM storage against the three operational requirements.
- **Review:** [`ace-observability-diagnostics-health.md`](../research/ace-observability-diagnostics-health.md) · [`ace-iac-ai-tooling-dev-platforms.md`](../research/ace-iac-ai-tooling-dev-platforms.md)

---

## Part 3: Domain Scoring Worksheet

Use this breakdown to pinpoint weak domains after grading your 50 answers:

| Exam Section | Weight | Question Numbers | Your Score | Target |
| :--- | :---: | :--- | :---: | :---: |
| **1. Setting up a cloud solution environment** | 20% | Q2, Q7, Q12, Q16, Q21, Q27, Q32, Q37, Q42, Q47 | ___ / 10 | ≥ 8 / 10 |
| **2. Planning and implementing a cloud solution** | 30% | Q1, Q5, Q8, Q11, Q15, Q18, Q22, Q25, Q28, Q31, Q35, Q38, Q41, Q45, Q48 | ___ / 15 | ≥ 12 / 15 |
| **3. Ensuring the successful operation of a cloud solution** | 30% | Q3, Q6, Q10, Q13, Q17, Q20, Q23, Q26, Q30, Q33, Q36, Q40, Q43, Q46, Q50 | ___ / 15 | ≥ 12 / 15 |
| **4. Configuring access and security** | 20% | Q4, Q9, Q14, Q19, Q24, Q29, Q34, Q39, Q44, Q49 | ___ / 10 | ≥ 8 / 10 |
| **Total** | **100%** | **Q1–Q50** *(Multi-select: Q8, Q16, Q23, Q30, Q39, Q49)* | **___ / 50** | **≥ 40 / 50 (80%+)** |
