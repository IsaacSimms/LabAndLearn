# Google Cloud Associate Cloud Engineer (ACE) — Mastery Practice Exam: Strong Areas

## Exam Simulation Guide

- **Format:** 50 brand-new ACE-style questions (44 single-select, 6 multi-select *"Choose two"*), shuffled across your strongest domains with realistic day-2 twists and zero scenario overlap against [ace-practice-exam.md](./ace-practice-exam.md), [ace-practice-exam-2.md](./ace-practice-exam-2.md), or [ace-practice-exam-weak-areas.md](./ace-practice-exam-weak-areas.md).
- **Recommended Timer:** **120 minutes (2 hours)** — ~2.4 minutes per question. Closed-book, no breaks.
- **Strong-Area Mastery Distribution (Based on Exam #1 Strengths):**
  - **Cluster A — Organization, Projects, Quotas, APIs, Asset Inventory & Billing Ops (12 questions):** Standalone Organizations, project lifecycle & liens, quotas vs. system limits, Service Usage APIs, billing budgets & spend caps, BigQuery billing exports, Cloud Asset Inventory.
  - **Cluster B — IAM Inheritance, Service Accounts, Short-Lived Credentials, Signed URLs & Audit Logs (13 questions):** Allow vs. Deny policies, `add-iam-policy-binding` vs. `set-iam-policy`, SA impersonation vs. `actAs`, post-May-2024 default SA posture, Workload Identity Federation, keyless V4 Signed URLs, UBLA/Bucket Lock, IAM Recommender, Cloud Audit Logs & explicit deny firewall logging.
  - **Cluster C — Serverless, Cloud Run, Event-Driven, GKE Scaling & AI/Dev Platforms (13 questions):** Agent Runtime, Application Design Center, Cloud Run resource types/concurrency/sticky splits, Eventarc Standard vs. Advanced, GKE `gcloud` vs. `kubectl`, Autopilot vs. Standard, regional per-zone bounds, HPA/VPA, Gateway API, Cloud Workstations & BigQuery notebooks.
  - **Cluster D — Databases, Analytics, Dataflow, Messaging, Shared VPC & Log Analytics (12 questions):** Cloud Spanner, Cloud SQL HA/DR, AlloyDB, Firestore, Bigtable, Memorystore for Valkey, BigQuery cost/loading/auditing, Dataflow `drain` vs. `cancel`, Pub/Sub vs. Managed Kafka, Shared VPC, Log Analytics linked BigQuery datasets & Log Router sinks.
- **Accuracy & Sourcing:** Every scenario, CLI flag, IAM role, quota, and distractor rationale is grounded in the primary-source study docs in [`docs/research/`](../research/) and [ACE-Exam-Guide.md](../../ACE-Exam-Guide.md).
- **How to use:** Use this exam to lock in fast, automatic execution on your strong areas so you bank guaranteed exam points quickly and save time for harder networking/compute questions on test day. Target **≥ 44 / 50 (88%+)** cold.

---

## Part 1: Practice Exam Questions (Q1–Q50)

### Question 1
An engineering team built a multi-turn financial-advisor AI agent using Google's Agent Development Kit (ADK) and LangChain. They need to deploy it to production with serverless autoscaling, persistent per-user Sessions, long-term Memory Bank recall across months, built-in evaluation, canary revision traffic splitting, and dedicated IAM Agent Identity with minimal operational overhead. Which Google Cloud compute platform should they choose?

- **A.** Compute Engine Stateless MIG running Docker containers with Memorystore for Valkey
- **B.** Cloud Run Jobs writing session JSON files to a Cloud Storage FUSE mount
- **C.** Agent Runtime on Gemini Enterprise Agent Platform
- **D.** GKE Standard cluster running a StatefulSet with manual Redis Sentinel sidecars

### Question 2
A QA team group was granted `roles/bigquery.dataOwner` on the `Product` folder so they can manage tables across dev and staging projects. Inside the `Product` folder sits a regulated project `billing-ledger-prod` where you must prevent that QA group from deleting any BigQuery tables while keeping their full permissions intact in all other projects under `Product` and without moving `billing-ledger-prod` out of the folder. What should you do?

- **A.** Attach an IAM deny policy to `billing-ledger-prod` denying `bigquery.tables.delete` for the QA group.
- **B.** Run `gcloud projects remove-iam-policy-binding billing-ledger-prod` to strip the QA group's `roles/bigquery.dataOwner` role.
- **C.** Add a child IAM allow policy on `billing-ledger-prod` granting the QA group only `roles/bigquery.dataViewer` to override the folder binding.
- **D.** Create an Organization Policy on `billing-ledger-prod` that disables BigQuery table deletion for the QA group.

### Question 3
A research project runs Compute Engine GPU instances, GKE Standard clusters, and Cloud SQL databases. Finance insists that costs must automatically halt whenever monthly spend across all services in the project reaches \$1,500 so runaway experiments cannot exceed budget. What should you implement?

- **A.** Create a standard alerts-only Cloud Billing budget for \$1,500, because Google Cloud automatically suspends project billing at 100%.
- **B.** Create a native Cloud Billing spend cap budget scoped across all services in the project.
- **C.** Export Standard usage costs to BigQuery and configure a Cloud Monitoring uptime check at \$1,500.
- **D.** Create a Cloud Billing budget for \$1,500 publishing notifications to a Pub/Sub topic that triggers a Cloud Run function (or Cloud Run service) to unlink the billing account (or stop resources) when the threshold is reached.

### Question 4
A global airline reservation platform requires full ANSI SQL with ACID transactions, strong external consistency across North America, Europe, and Asia, seamless horizontal write and read scaling to 150 TB, and a 99.999% multi-region availability SLA. Which managed database should you choose?

- **A.** Cloud SQL Enterprise Plus with cross-region read replicas
- **B.** Cloud Spanner with a multi-region instance configuration
- **C.** AlloyDB for PostgreSQL with cross-region secondary clusters
- **D.** BigQuery with a multi-region `US` dataset

### Question 5
You deployed revision `checkout-00001-aaa` of a Cloud Run service, then ran a blue/green test routing `80%` of live traffic to `checkout-00001-aaa` and `20%` to `checkout-00002-bbb`. After validating a fix, you deploy `checkout-00003-ccc` using `gcloud run deploy` with no traffic flags, but `checkout-00003-ccc` receives `0%` of requests. Why did this occur, and how should you restore automatic `100%` traffic routing to the latest revision?

- **A.** Cloud Run traffic splits are sticky once pinned to named revisions; run `gcloud run services update-traffic checkout --region=REGION --to-latest`.
- **B.** Cloud Run always deploys new revisions with `--no-traffic` by default; redeploy with `--force-traffic=100`.
- **C.** Cloud Run delays traffic shifts until container memory utilization reaches 60%; lower `--memory` on the new revision.
- **D.** Cloud Run does not allow modifying traffic splits after a canary rollout; delete and recreate the service.

### Question 6 *(Choose two)*
Your organization runs CI/CD deployments from GitHub Actions and AWS Lambda workloads that push images to Artifact Registry and update Cloud Run services. Security mandates eliminating all static service account JSON keys and blocking anyone from creating new static keys anywhere in the Organization. Which two actions should you take?

- **A.** Migrate GitHub Actions and AWS Lambda to Workforce Identity Federation pools at the Organization level.
- **B.** Enforce `constraints/iam.disableServiceAccountKeyCreation` at the Organization level.
- **C.** Enforce `constraints/iam.automaticIamGrantsForDefaultServiceAccounts` at the Organization level to automatically delete existing static JSON keys.
- **D.** Store encrypted service account JSON keys in Cloud KMS and rotate them every 14 days from a cron VM.
- **E.** Configure project-level Workload Identity Federation pools (OIDC for GitHub Actions with `--attribute-condition`, and AWS provider for Lambda) and grant `roles/iam.workloadIdentityUser` on the target service accounts.

### Question 7
FinOps wants to break down monthly GCP spending in BigQuery down to individual Compute Engine VMs, Persistent Disks, and GKE namespaces, and wants Google Cloud to natively backfill as much historical billing data as possible when the export is enabled today. What should you configure?

- **A.** Enable Pricing data export to a regional BigQuery dataset so the previous 12 months of usage backfill automatically.
- **B.** Enable Standard usage cost export to a regional BigQuery dataset in `us-west1`.
- **C.** Grant FinOps `roles/billing.viewer` and schedule a Cloud Function to scrape PDF invoices into BigQuery.
- **D.** Enable Detailed usage cost export to a multi-region (`US` or `EU`) BigQuery dataset (natively backfilling the current + previous month) and enable GKE cost allocation on GKE clusters.

### Question 8
Your security analytics team wants to run standard SQL joins combining the past 90 days of `_Default` Cloud Logging entries with customer account tables already in BigQuery, without duplicating log storage into an exported BigQuery table and with minimal operational overhead. What should you do?

- **A.** Create a Log Router sink exporting `_Default` logs to a new BigQuery dataset and shorten `_Default` retention to 1 day.
- **B.** Export `_Default` logs to Cloud Storage via a Log Router sink and query them as BigQuery external tables.
- **C.** Upgrade the `_Default` log bucket with Log Analytics (`--enable-analytics`), set retention to 90 days, and create a read-only linked BigQuery dataset (`gcloud logging links create`).
- **D.** Query the `_Required` log bucket directly from BigQuery using `region-us.INFORMATION_SCHEMA.JOBS_BY_PROJECT`.

### Question 9
An SRE needs to run `gcloud` diagnostic commands locally using the permissions of an audit service account `auditor@prod-sec.iam.gserviceaccount.com` via `--impersonate-service-account`. Downloading static JSON keys is strictly banned. Which least-privilege IAM role should you grant the SRE **on that service account**?

- **A.** `roles/iam.serviceAccountUser`
- **B.** `roles/iam.serviceAccountTokenCreator`
- **C.** `roles/iam.serviceAccountKeyAdmin`
- **D.** `roles/iam.workloadIdentityUser`

### Question 10
You scale a stateless web Deployment in a 3-node GKE Standard cluster from 4 replicas to 12 replicas. Five new Pods remain stuck in `Pending`, and `kubectl describe pod` reports `0/3 nodes are available: 3 Insufficient memory`. Cluster Autoscaler is currently disabled. What should you do to schedule those Pods with minimal disruption?

- **A.** Resize the GKE node pool or enable Cluster Autoscaler on the node pool using `gcloud container clusters resize` / `gcloud container node-pools update`.
- **B.** Run `kubectl scale nodepool default-pool --replicas=6` to add three worker nodes.
- **C.** Delete the GKE cluster and recreate it with larger machine types using `gcloud container clusters create`.
- **D.** Run `kubectl scale deployment web --replicas=4` to eliminate the Pending Pods.

### Question 11
You need to shut down a production **streaming** Apache Beam pipeline running on Cloud Dataflow prior to deploying a breaking pipeline upgrade. Every in-flight record currently buffered in open windows must finish processing and land in BigQuery before the job stops, with zero data loss. Which command should you run?

- **A.** `gcloud dataflow jobs cancel JOB_ID --region=us-east1`
- **B.** `gcloud dataflow jobs stop JOB_ID --region=us-east1 --graceful`
- **C.** `gcloud compute instance-groups managed delete` on the Dataflow worker MIG
- **D.** `gcloud dataflow jobs drain JOB_ID --region=us-east1`

### Question 12
An engineer accidentally deleted a staging project (`payments-stg-42`) 6 days ago and now asks whether it can be recovered, or if they can immediately create a brand-new project reusing the exact Project ID `payments-stg-42`. Management also wants to block accidental deletion of critical projects going forward. What is accurate?

- **A.** Deleted projects cannot be recovered after 24 hours, though the Project ID `payments-stg-42` becomes reusable immediately.
- **B.** Rename another project's Display Name to `payments-stg-42`, which reassigns its Project ID automatically.
- **C.** Recover the project with `gcloud projects undelete payments-stg-42` (within the 30-day soft-delete window; Project IDs are never reusable even after permanent deletion), and apply a project lien (`resourcemanager.projects.delete`) to protect critical projects.
- **D.** Open a Google Support ticket to reassign `payments-stg-42`'s Project Number to a newly created project.

### Question 13
You need object uploads in a Cloud Storage bucket inside **Project A** to invoke a private Cloud Run service in **Project B** (`--no-allow-unauthenticated`). Why does **Eventarc Standard** alone not satisfy this requirement, and which two architectures work?

- **A.** Eventarc Standard supports cross-project Google sources natively by adding `--destination-run-project=project-b`.
- **B.** Eventarc Standard does not support cross-project delivery for Google sources; use Eventarc Advanced (central Bus + enrollments) OR Cloud Storage Pub/Sub notifications → Pub/Sub topic → authenticated Push subscription (granting `roles/run.invoker` to the push SA on Project B's Cloud Run service).
- **C.** Configure Cloud Storage notifications directly in the Google Cloud Console UI to POST HTTP requests to Project B's Cloud Run URL without Pub/Sub.
- **D.** Run a Cloud Scheduler job every second in Project B calling `gcloud storage ls` on Project A's bucket.

### Question 14
An external auditor without a Google account needs temporary read-only access for **8 hours** to download a single compliance archive (`gs://audit-vault-prod/q3-bundle.zip`). Your organization enforces `constraints/iam.disableServiceAccountKeyCreation`, preventing private JSON key downloads. How should you grant access?

- **A.** Generate a keyless V4 Signed URL valid for 8 hours using `gcloud storage sign-url gs://audit-vault-prod/q3-bundle.zip --duration=8h --http-verb=GET --impersonate-service-account=SA_EMAIL` (max 12 hours with keyless impersonation).
- **B.** Grant `allUsers` `roles/storage.objectViewer` on `gs://audit-vault-prod` with an 8-hour IAM Condition.
- **C.** Generate a V4 Signed URL valid for 7 days using `--impersonate-service-account=SA_EMAIL`, since keyless impersonation supports up to 7 days.
- **D.** Disable Uniform Bucket-Level Access and add an object ACL granting `READER` to the auditor's source IP address.

### Question 15 *(Choose two)*
Security is investigating two logging visibility gaps in a production project:
1. An auditor holding `roles/logging.viewer` sees Admin Activity, System Event, and Policy Denied audit logs, but cannot see **Data Access** audit logs that were enabled for Cloud Storage.
2. Firewall Rules Logging is enabled on all explicit VPC firewall rules, yet inbound port scans dropped by Google's default implied deny ingress rule (`65535`) never appear in Firewall Logs or VPC Flow Logs.

Which two changes resolve both gaps?

- **A.** Route Cloud Storage Data Access audit logs into the `_Required` log bucket so `roles/logging.viewer` can read them.
- **B.** Increase VPC Flow Logs sampling to `1.0` so packets dropped by the implied deny ingress rule are logged before firewall evaluation.
- **C.** Grant the auditor `roles/logging.privateLogViewer` so they can view Data Access audit logs.
- **D.** Create an explicit low-priority deny ingress firewall rule (e.g., priority `65534`) with Firewall Rules Logging enabled, because Firewall Rules Logging cannot log implied rules and VPC Flow Logs sample ingress after firewall evaluation.
- **E.** Enable `DATA_READ` audit logging on BigQuery because BigQuery Data Access audit logs are disabled by default.

### Question 16
Your company runs a single Google Cloud Organization with `net-host-prod`, `payments-app`, and `inventory-app` projects. A central networking team must exclusively own and manage all VPC subnets, custom routes, and firewall policies, while developers in `payments-app` and `inventory-app` deploy VMs and GKE clusters into approved subnets and communicate privately over RFC 1918 IPs with minimal operational overhead. What should you configure?

- **A.** Create separate VPCs in all three projects, peer both app VPCs to `net-host-prod`, and rely on transitive peering between `payments-app` and `inventory-app`.
- **B.** Enable Shared VPC with `net-host-prod` as the Host project and `payments-app`/`inventory-app` as Service projects, granting service-project principals `roles/compute.networkUser` on the designated subnets.
- **C.** Connect all three projects using HA VPN tunnels over the public internet.
- **D.** Create Auto-mode VPCs in all three projects and link them via VPC Network Peering.

### Question 17
Your platform engineering group wants to provide application developers with a governed visual + AI-assisted canvas inside the Google Cloud Console to assemble approved "golden pattern" application templates that compile directly to native **Terraform**, deploy through **Infrastructure Manager**, and automatically register deployed components in **App Hub**. Which Google Cloud service fits this requirement?

- **A.** Google Antigravity
- **B.** Gemini CLI
- **C.** Cloud Workstations
- **D.** Application Design Center

### Question 18
An independent developer signs up for a brand-new Google Cloud Free Trial using a personal Gmail address with no verified custom domain, no Google Workspace subscription, and no Cloud Identity tenant, yet wants to test Folders, org-level IAM, and Organization Policies. What is true about their setup?

- **A.** Google Cloud automatically provisions a domainless Standalone Organization (`<username>-org`) for eligible new Free Trial accounts, enabling Folders, org-level IAM, and Organization Policies without Cloud Identity or a verified DNS domain.
- **B.** They cannot create Folders or Organization Policies until they purchase Google Workspace and verify a DNS domain.
- **C.** They can create Folders directly underneath a Cloud Billing account without any Organization resource.
- **D.** They must first deploy a Workforce Identity Pool to unlock Organization provisioning.

### Question 19
You are launching a new Compute Engine VM inside a Google Cloud Organization created in 2025. The VM needs read-only access to objects in a single Cloud Storage bucket `gs://config-bundles`. Which service account and access-scope setup follows Google Cloud best practices?

- **A.** Use the Compute Engine default service account and rely on its automatic `roles/editor` project grant.
- **B.** Attach a dedicated user-managed service account with `roles/owner` and restrict it with `--scopes=storage-ro`.
- **C.** Create a dedicated user-managed service account, grant it `roles/storage.objectViewer` on `gs://config-bundles`, and attach it to the VM with `--scopes=cloud-platform`.
- **D.** Attach no service account to the VM and inject a downloaded static JSON key via instance metadata.

### Question 20
Your data team has three BigQuery tasks in the `EU` multi-region:
1. Check how many bytes an ad-hoc SQL query will scan before running it, at **\$0 query cost**.
2. Load 800 GB of nightly Parquet files from Cloud Storage into BigQuery at the lowest possible ingestion cost.
3. Audit all BigQuery jobs run across the project in the `EU` multi-region over the last 7 days using SQL.

Which combination is right?

- **A.** Run the query with `LIMIT 1` to check bytes for free; use the Storage Write API streaming endpoint for free ingestion; query `INFORMATION_SCHEMA.JOBS_BY_PROJECT` without a region qualifier.
- **B.** Run `bq query --dry_run` to estimate scanned bytes at \$0; use `bq load --source_format=PARQUET` (batch loads from Cloud Storage are free); query `` `region-eu.INFORMATION_SCHEMA.JOBS_BY_PROJECT` ``.
- **C.** Run `bq query --maximum_bytes_billed=0` to estimate bytes; stream files via Dataflow; query `region-global.INFORMATION_SCHEMA.JOBS`.
- **D.** Run `bq show -j` before running the query; convert Parquet to CSV before loading; query `_Required` Cloud Audit Logs.

### Question 21
While scaling out a new regional workload in `europe-west4`, deployment fails because your project hit its regional `IN_USE_ADDRESSES` quota. At the same time, an architect asks to expand Resource Manager folder nesting depth from 10 levels to 12 levels. Which statement is accurate?

- **A.** Both limits can be increased via Cloud Quotas by any user holding `roles/servicemanagement.quotaAdmin`.
- **B.** Neither limit can be raised; create a second Cloud Billing account to double project regional IP quotas.
- **C.** Holding `roles/servicemanagement.quotaViewer` is sufficient to submit quota increase requests for both.
- **D.** Regional `IN_USE_ADDRESSES` is an adjustable allocation quota (requestable via Cloud Quotas with `roles/servicemanagement.quotaAdmin`), whereas the 10-level folder nesting cap is a fixed system limit that cannot be increased.

### Question 22
You create a **regional** GKE Standard cluster across 3 zones in `us-east1` with one node pool configured with `--enable-autoscaling --min-nodes=2 --max-nodes=6`. An engineer also proposes running both **Horizontal Pod Autoscaler (HPA)** and **Vertical Pod Autoscaler (VPA)** in `Auto` mode targeting CPU on the same Deployment simultaneously. What is the maximum total number of nodes that pool can scale to, and what is wrong with the engineer's plan?

- **A.** Maximum 18 total nodes (`--max-nodes` is per zone; use `--total-max-nodes` for cluster-wide pool bounds); standard HPA and VPA must not both target CPU/memory simultaneously because they fight each other (use VPA `Off`, pair VPA with HPA on custom/external metrics, or use Multidimensional Pod Autoscaling).
- **B.** Maximum 6 total nodes; HPA and VPA in `Auto` mode work together cleanly on CPU out of the box.
- **C.** Maximum 18 total nodes; VPA is unavailable on GKE Standard clusters.
- **D.** Maximum 6 total nodes; enable Compute Engine MIG autoscaling on the node pool instead of GKE Cluster Autoscaler.

### Question 23
An internal security review discovers that dozens of engineers still hold `roles/editor` on production projects from an initial migration 6 months ago. You want to inspect actual permission usage over roughly the past 90 days and transition teams to Google-managed least-privilege roles without maintaining manual custom permission lists. What should you do?

- **A.** Replace `roles/editor` with `roles/owner` scoped to individual projects so permissions narrow automatically.
- **B.** Create one custom IAM role per individual engineer so Google automatically updates each role when new GCP APIs launch.
- **C.** Review Active Assist IAM Recommender (`google.iam.policy.Recommender`) insights and migrate teams from `roles/editor` to the recommended Predefined roles bound to Google Groups.
- **D.** Run `gcloud asset search-all-resources` to automatically prune unused permissions from `roles/editor`.

### Question 24 *(Choose two)*
A cloud operator needs to link an existing project `data-prod-01` to an existing Cloud Billing account `02B3C4-D5E6F7-A8B9C0`. Following least privilege (without granting `roles/billing.admin` or `roles/owner`), which two IAM roles must the operator hold?

- **A.** `roles/billing.projectManager` on `data-prod-01` (or its ancestor Folder/Organization)
- **B.** `roles/billing.creator` on the Organization
- **C.** `roles/billing.costsManager` on billing account `02B3C4-D5E6F7-A8B9C0`
- **D.** `roles/billing.user` on billing account `02B3C4-D5E6F7-A8B9C0` (or the Organization)
- **E.** `roles/resourcemanager.projectCreator` on `data-prod-01`

### Question 25
A compliance team needs two capabilities across your entire Google Cloud Organization:
1. Answer *"Which IAM policy bindings and Compute Engine VMs existed across the Organization 25 days ago?"*
2. Keep a 3-year historical archive of resource configurations and receive near-real-time notifications whenever any Cloud SQL instance is modified.

Which Google Cloud service and configuration meets both requirements?

- **A.** Query Cloud Monitoring Metrics Scope for #1 and enable VPC Flow Logs for #2.
- **B.** Query Cloud Asset Inventory (which natively retains 35 days of history) for #1; configure Cloud Asset Inventory exports to BigQuery/Cloud Storage (for 3-year retention) and Pub/Sub feeds (for real-time change notifications) for #2.
- **C.** Query Cloud Asset Inventory natively for all 3 years without configuring exports, and poll `gcloud sql instances list` every 60 seconds for #2.
- **D.** Query `_Default` Cloud Logging bucket (400-day default retention) for #1 and Cloud Trace for #2.

### Question 26
You are migrating two containerized backend services to Cloud Run with minimal operational overhead:
1. A nightly batch report generator that runs for 20 minutes, writes PDFs to Cloud Storage, and exits with code `0`.
2. An always-on queue consumer that pulls messages continuously from a Managed Service for Apache Kafka cluster and never listens on an HTTP port.

Which pair of Cloud Run resource types should you deploy?

- **A.** Cloud Run Services for #1; Cloud Run Jobs for #2
- **B.** Cloud Run Instances for #1; Cloud Run Services with `--no-allow-unauthenticated` for #2
- **C.** Cloud Run Worker pools for #1; Cloud Run functions (1st gen) for #2
- **D.** Cloud Run Jobs for #1; Cloud Run Worker pools for #2

### Question 27
An engineer holding `roles/compute.instanceAdmin.v1` on project `analytics-prod` tries to create a Compute Engine VM attached to an existing service account `etl-runner@analytics-prod.iam.gserviceaccount.com`. Creation fails with `Permission 'iam.serviceAccounts.actAs' denied`. Which least-privilege IAM role should you grant, and on which resource?

- **A.** Grant `roles/iam.serviceAccountTokenCreator` at the project level.
- **B.** Grant `roles/iam.serviceAccountAdmin` at the project level.
- **C.** Grant `roles/iam.serviceAccountUser` directly on `etl-runner@analytics-prod.iam.gserviceaccount.com`.
- **D.** Grant `roles/editor` directly on `etl-runner@analytics-prod.iam.gserviceaccount.com`.

### Question 28
You are decommissioning a sandbox project and try to disable `compute.googleapis.com` using `gcloud services disable compute.googleapis.com`, which fails because `container.googleapis.com` depends on it. Which IAM role is required to enable/disable APIs, and how do you disable both services cleanly in one command?

- **A.** `roles/serviceusage.serviceUsageAdmin`; run `gcloud services disable compute.googleapis.com --force`.
- **B.** `roles/servicemanagement.quotaAdmin`; run `gcloud services disable compute.googleapis.com --cascade`.
- **C.** `roles/resourcemanager.projectIamAdmin`; run `gcloud projects unlink-api compute.googleapis.com`.
- **D.** `roles/viewer`; run `gcloud services disable compute.googleapis.com --async`.

### Question 29
A retail enterprise is lifting and shifting an on-premises **Apache Kafka** event-streaming backbone to Google Cloud. Dozens of downstream Java and Go microservices depend on native Kafka client libraries, Kafka Connect connectors, and explicit consumer-group partition offset replay. The team wants Google to patch and manage the brokers while avoiding application rewrites. Which service should you choose?

- **A.** Cloud Pub/Sub with Pull subscriptions
- **B.** Google Cloud Managed Service for Apache Kafka
- **C.** Eventarc Standard
- **D.** Cloud Tasks

### Question 30
A junior engineer needed to add `group:sec-auditors@example.com` with `roles/viewer` to project `core-prod`. They wrote a minimal JSON file containing only that binding and executed `gcloud projects set-iam-policy core-prod auditors.json`. Seconds later, every CI/CD service account and admin lost access to `core-prod`. Why did this happen, and how should single IAM bindings be updated safely?

- **A.** `set-iam-policy` converts omitted principals into an IAM Deny policy automatically.
- **B.** `set-iam-policy` only supports YAML files; JSON files reset the project policy.
- **C.** Granting `roles/viewer` automatically revokes all higher roles on the project.
- **D.** `set-iam-policy` replaces the entire allow policy on the project, wiping out any existing bindings omitted from the file; use `gcloud projects add-iam-policy-binding` for single bindings (or `get-iam-policy` preserving existing bindings and the `etag` field before running `set-iam-policy`).

### Question 31
A Cloud Run service experiences occasional cold-start latency spikes for its first user request each morning, and during traffic bursts it scales so aggressively that it exhausts connection limits on a backing Cloud SQL instance. Additionally, an engineer asks whether Cloud Run will automatically scale out when container **memory** usage crosses 80%. Which statement is accurate?

- **A.** Cloud Run autoscales on memory utilization by default; set `--max-memory-target=0.80` and `--cold-start=false`.
- **B.** Cloud Run scales on memory and disk I/O; use `--concurrency=0` to cap Cloud SQL connections.
- **C.** Set `--min-instances=1` (or higher) to eliminate cold starts (incurring idle charges) and `--max-instances` to cap scale-out and protect Cloud SQL; note that Cloud Run autoscales on CPU utilization and request concurrency (default 60% target)—it does NOT autoscale on memory.
- **D.** Cloud Run ignores `--max-instances` during traffic bursts and requires a Compute Engine MIG for connection capping.

### Question 32
You are designing three Pub/Sub ingestion paths in Google Cloud:
1. A private GKE cluster with no public HTTPS endpoint needs high-throughput, batched message processing with flexible ack deadline extensions.
2. A Cloud Run HTTP service wants messages delivered automatically as authenticated HTTP POST requests.
3. Raw JSON telemetry messages must land directly into a BigQuery table with zero stream transformations and lowest operational cost (no Dataflow needed).

Which trio of Pub/Sub subscription types matches #1, #2, and #3?

- **A.** #1 Pull subscription; #2 Push subscription; #3 BigQuery Export subscription
- **B.** #1 Push subscription; #2 Pull subscription; #3 Dataflow streaming template
- **C.** #1 BigQuery Export subscription; #2 Pull subscription; #3 Push subscription
- **D.** #1 Cloud Storage Export subscription; #2 Eventarc Standard; #3 Pull subscription

### Question 33 *(Choose two)*
Your team is deciding between **GKE Autopilot** and **GKE Standard** for a new production microservices platform. Which two statements accurately describe **GKE Autopilot**?

- **A.** Autopilot lets you run Zonal clusters on routes-based networking and bills you per underlying Compute Engine VM.
- **B.** Autopilot is always regional, enforces VPC-native networking, enables Workload Identity Federation by default, and bills based on Pod resource requests (vCPU, memory, storage).
- **C.** Since GKE 1.30.2+, Autopilot supports Pod bursting (`limits > requests` or unset limits, `Burstable` QoS) so Pods can use spare node capacity while still being billed on requests, and supports direct federated KSA IAM bindings without an intermediate GSA where supported.
- **D.** Autopilot disables Vertical Pod Autoscaling (VPA) and requires manual node pool resizing with `gcloud container node-pools`.
- **E.** Autopilot automatically converts an existing Zonal Standard cluster into Autopilot in place with zero downtime.

### Question 34
An Organization attaches an IAM **Deny policy** at the Organization root blocking `compute.instances.delete` for all principals across the company so nobody can accidentally wipe production VMs. However, a designated break-glass SRE group (`group:breakglass-sre@example.com`) must be exempt from that deny rule during disaster recovery. How should you configure the IAM Deny policy?

- **A.** Grant `group:breakglass-sre@example.com` `roles/owner` on the projects, because `roles/owner` overrides IAM Deny policies.
- **B.** Add a child IAM Allow policy on each production project granting `compute.instances.delete` to `group:breakglass-sre@example.com`.
- **C.** Create a second IAM Allow policy with `--priority=0` to evaluate before the Deny policy.
- **D.** Include `principalSet://goog/group/breakglass-sre@example.com` inside the Deny rule's `exceptionPrincipals` field.

### Question 35
A developer prototype project `ai-prompt-sandbox` runs **only** the `Gemini API` (no VMs, GKE, or BigQuery). Finance wants Google Cloud to **natively pause** `Gemini API` usage at \$300/month of gross estimated list-price spend without writing Pub/Sub or Cloud Run billing-unlink automation. Is this supported?

- **A.** Yes—create a native Cloud Billing spend cap budget scoped to the single project `ai-prompt-sandbox` and single eligible API service (`Gemini API`) on a monthly schedule.
- **B.** No—Cloud Billing budgets can never pause any Google Cloud API natively.
- **C.** Yes—create an Organization-wide spend cap budget covering all folders and all GCP services on a quarterly schedule.
- **D.** Yes—create a Cloud Monitoring alerting policy on `billing/cost` with `--auto-disable-billing`.

### Question 36
An e-commerce company is choosing managed GCP data stores for three distinct workloads:
1. A high-performance PostgreSQL operational database needing 4× standard PostgreSQL throughput **plus** a built-in columnar engine for real-time analytical queries (HTAP) without ETL lag.
2. An industrial IoT pipeline ingesting 3 million single-key sensor rows/second at single-digit millisecond latency, scaling horizontally to petabytes.
3. A sub-millisecond session cache needing Redis-protocol compatibility and Private Service Connect without legacy engines.

Which trio matches #1, #2, and #3?

- **A.** #1 Cloud SQL Enterprise; #2 Firestore; #3 Memorystore for Memcached
- **B.** #1 BigQuery; #2 Cloud Spanner; #3 Cloud Storage FUSE
- **C.** #1 AlloyDB for PostgreSQL; #2 Cloud Bigtable; #3 Memorystore for Valkey
- **D.** #1 Cloud Spanner; #2 AlloyDB for PostgreSQL; #3 Cloud Bigtable

### Question 37
A team is migrating legacy 1st-gen Cloud Functions to modern **Cloud Run functions** (formerly 2nd gen). Which set of capabilities accurately distinguishes **Cloud Run functions** (2nd gen) from 1st-gen functions?

- **A.** Runs on legacy `*.cloudfunctions.net`, limited to 1 concurrent request per instance, and does not support traffic splitting.
- **B.** Runs directly as a Cloud Run service (`*.run.app`), supports up to 1,000 concurrent requests per instance, up to 60-minute HTTP timeout, immutable revision traffic splitting, and uses Artifact Registry exclusively.
- **C.** Eliminates all IAM authentication requirements and scales automatically based on memory utilization.
- **D.** Requires managing a GKE Standard node pool underneath every deployed function.

### Question 38
A data migration script run locally via `gcloud auth print-access-token --impersonate-service-account=migrator@proj.iam.gserviceaccount.com` fails when requesting `--lifetime=14400s` (4 hours), even though the caller holds `roles/iam.serviceAccountTokenCreator`. Afterward, when the developer finishes impersonating persistently via `gcloud config set auth/impersonate_service_account`, they want to return `gcloud` to their normal user identity. What is required for both?

- **A.** Default impersonated token lifetime is 24 hours; the failure is caused by missing `roles/iam.serviceAccountKeyAdmin`.
- **B.** Impersonated tokens can never exceed 1 hour under any circumstance; run `gcloud auth revoke` to stop impersonation.
- **C.** Grant `roles/iam.serviceAccountUser` to extend lifetime to 7 days; delete `~/.config/gcloud` to stop impersonation.
- **D.** Default token lifetime is 1 hour (3600s), and extending up to 12 hours (43200s) requires the Organization Policy `constraints/iam.allowServiceAccountCredentialLifetimeExtension` allowing that service account; stop persistent CLI impersonation with `gcloud config unset auth/impersonate_service_account`.

### Question 39
Your security team creates an Organization-level aggregated **Log Router sink** (`--organization=ORG_ID --include-children`) routing all `cloudaudit.googleapis.com` logs from every child folder and project into a central BigQuery dataset in project `sec-audit-central`. After creating the sink, zero audit logs appear in the BigQuery dataset. What is the most likely root cause?

- **A.** The sink's auto-generated `writerIdentity` service account has not been granted `roles/bigquery.dataEditor` on the destination BigQuery dataset in `sec-audit-central`.
- **B.** Organization-level aggregated sinks cannot write to BigQuery datasets; they can only write to Cloud Storage.
- **C.** `--include-children` only forwards logs from the Organization root and ignores child folders.
- **D.** Cloud Audit Logs cannot be routed through Log Router sinks because they are stored in `_Required`.

### Question 40
When a traditional Google Workspace company first creates a Google Cloud Organization resource, two things happen by default that surprise new cloud admins: employees across `domain:company.com` can suddenly create projects and self-serve billing accounts, and an admin later asks whether they can rename an existing project's Display Name versus its Project ID. What is true?

- **A.** Workspace grants every domain user `roles/resourcemanager.organizationAdmin` by default, and both Project Name and Project ID are mutable.
- **B.** No domain-wide IAM roles are granted at Organization bootstrap, and Project Numbers can be edited in the Console.
- **C.** On traditional Organization creation, `domain:company.com` receives `roles/resourcemanager.projectCreator` and `roles/billing.creator` by default (revoke and delegate to a provisioning group); Project Name is mutable, whereas Project ID and Project Number are immutable after creation.
- **D.** Only `roles/viewer` is granted at bootstrap, and renaming the Project Name automatically changes the Project ID.

### Question 41
A platform team running GKE wants to perform native weighted canary traffic splitting (`90%` to `v1` Service, `10%` to `v2` Service) using Google Cloud's recommended modern Kubernetes Layer 7 routing API without introducing a full service mesh or replica-ratio workarounds. Which Kubernetes/GKE resource should they deploy?

- **A.** Standard Kubernetes `Ingress` with `BackendConfig` weights
- **B.** GKE Gateway API with an `HTTPRoute` specifying `spec.rules[].backendRefs[].weight` (e.g., `90` and `10`), plus a `HealthCheckPolicy` if the app does not return `200` on `GET /`
- **C.** A Kubernetes `NodePort` Service with `--traffic-split=90,10`
- **D.** A Compute Engine Unmanaged Instance Group in front of the Pods

### Question 42 *(Choose two)*
Your compliance team manages two Cloud Storage requirements:
1. Financial audit records in `gs://fin-worm-7yr` must be protected with a 7-year bucket-wide WORM retention policy that no one—not even a Project Owner—can shorten or remove, plus individual records under active litigation must freeze deletion and **reset** their 7-year clock when the litigation hold lifts.
2. An engineering team asks to turn off **Uniform Bucket-Level Access (UBLA)** on a bucket where UBLA was turned on 120 days ago so they can add legacy object ACLs.

Which two statements are accurate?

- **A.** Set a 7-year retention policy and lock it (`--lock-retention-period`, irreversible and can only be increased), and apply event-based holds to records under litigation (which reset the retention clock upon release).
- **B.** Use Soft Delete set to 7 years for WORM compliance and Temporary Holds to reset the retention clock.
- **C.** Disable UBLA on the 120-day-old bucket with `gcloud storage buckets update --no-uniform-bucket-level-access`.
- **D.** Enable Autoclass to make the bucket immutable for 7 years.
- **E.** Inform the engineering team that UBLA becomes permanent after 90 consecutive days and cannot be disabled.

### Question 43
A mobile gaming studio is building a real-time player-profile and live-leaderboard backend that requires automatic offline/real-time client synchronization, flexible document schemas, native multi-region availability (`nam5`), 7-day point-in-time recovery (PITR), and optional MongoDB-compatible drivers for an Enterprise workload. Which database service should they pick?

- **A.** Cloud Bigtable
- **B.** Cloud SQL for MySQL
- **C.** BigQuery
- **D.** Cloud Firestore

### Question 44
A platform architect is reviewing **Cloud Quotas** across a multi-project Organization and asks how quotas behave across projects, what the three quota types are, and how to automate quota increases based on real usage trends. Which statement is accurate?

- **A.** Quotas are shared across all projects in an Organization, consist only of Allocation and Billing quotas, and can only be raised via email tickets.
- **B.** Rate quotas never refill automatically, Concurrent quotas are fixed system limits, and Quota Adjuster decreases quotas only.
- **C.** Most quotas are project-scoped (Project A's usage does not consume Project B's quota); the three quota types are Allocation, Rate (refills automatically per window), and Concurrent; and Cloud Quotas Quota Adjuster can automate quota increases based on usage trends.
- **D.** Allocation quotas apply globally across all regions equally and cannot be inspected via `gcloud quotas info list`.

### Question 45
You are selecting managed developer and data-science workspaces for three teams:
1. Enterprise developers need containerized VS Code / JetBrains IDEs running strictly inside a private VPC / VPC Service Controls perimeter so source code never leaves GCP onto laptops.
2. Data analysts want collaborative SQL + Python notebooks directly inside BigQuery Studio using `bigframes` to push pandas execution server-side into BigQuery.
3. ML researchers need dedicated JupyterLab Compute Engine VMs with custom containers, persistent disks, and attached GPUs that they can `start`/`stop` to save cost.

Which trio matches #1, #2, and #3?

- **A.** #1 Gemini CLI; #2 Cloud Workstations; #3 Agent Runtime
- **B.** #1 Cloud Workstations; #2 BigQuery notebooks (Colab Enterprise in BigQuery Studio); #3 Gemini Enterprise Agent Platform Workbench (formerly Vertex AI Workbench)
- **C.** #1 Application Design Center; #2 Dataflow; #3 Cloud Run Jobs
- **D.** #1 Cloud Shell; #2 Bigtable Studio; #3 Cloud Build

### Question 46
A CTO believes that enabling **High Availability (HA)** on a **Cloud SQL** for PostgreSQL instance in `us-central1` protects the database against a complete failure of the entire `us-central1` region. How should you clarify Cloud SQL HA and provide true cross-region disaster recovery?

- **A.** Cloud SQL HA replicates synchronously across zones within a single region (surviving zonal failures, not regional outages); for cross-region disaster recovery, configure a cross-region read replica (or Cloud SQL Enterprise Plus cross-region DR replica) in another region.
- **B.** Cloud SQL HA automatically replicates synchronously across three continents with `RPO = 0`.
- **C.** Enabling HA on Cloud SQL automatically promotes the instance into a multi-region Cloud Spanner cluster.
- **D.** Cloud SQL cannot replicate across regions; you must export SQL dumps to Cloud Storage every hour.

### Question 47
After an aggressive IAM cleanup on a production project, an engineer notices that a Compute Engine **Managed Instance Group (MIG) autoscaler** suddenly stopped adding and removing VMs during peak load, even though the autoscaler configuration was untouched. What most likely broke?

- **A.** The engineer removed `roles/viewer` from the VM's user-managed service account.
- **B.** The engineer deleted the Compute Engine default service account's static JSON keys.
- **C.** The engineer revoked `roles/iam.serviceAccountTokenCreator` from the project's human developers.
- **D.** The engineer removed the Google-managed Compute Engine Service Agent (`service-PROJECT_NUMBER@compute-system.iam.gserviceaccount.com` with `roles/compute.serviceAgent`), which MIG autoscaling requires to manage instances.

### Question 48
A GKE Standard cluster has **Cluster Autoscaler (CA)** enabled on its `default-pool` (`e2-standard-4`). Engineers complain that CA did not scale up when CPU utilization on existing Pods hit 90% (no Pods were `Pending`). Later, another team deploys a GPU Pod that requires an `a2-highgpu-1g` node, which does not exist in any current node pool. What explains both situations?

- **A.** Cluster Autoscaler scales strictly on live CPU %; create a Compute Engine MIG autoscaler on the node pool to add GPU VMs.
- **B.** Cluster Autoscaler automatically creates brand-new GPU node pools by default even without Node Auto-Provisioning enabled.
- **C.** Cluster Autoscaler scales existing node pools based on unschedulable Pending Pod resource requests—NOT actual CPU/memory utilization; to automatically create and delete entire new node pools for different machine families or GPUs, enable Node Auto-Provisioning (NAP) (or a GKE `ComputeClass` with `nodePoolAutoCreation`).
- **D.** GKE Standard does not support GPU node pools; migrate the cluster to Cloud Run.

### Question 49 *(Choose two)*
Your cloud governance team uses **Cloud Asset Inventory** across a large Organization. Which two statements accurately describe Cloud Asset Inventory capabilities and boundaries?

- **A.** Cloud Asset Inventory guarantees real-time synchronous consistency and should replace live service APIs inside latency-critical production control planes.
- **B.** You can search across an entire Organization for principals holding `roles/owner` using `gcloud asset search-all-iam-policies` and evaluate project migration impacts beforehand using `analyze-move`.
- **C.** Cloud Asset Inventory natively retains 365 days of historical snapshots without needing BigQuery or Cloud Storage exports.
- **D.** Cloud Asset Inventory is eventually consistent and should NOT be used for real-time production control-plane checks where stale state breaks availability or security—call the underlying service API directly when live state is required.
- **E.** Cloud Asset Inventory only tracks Compute Engine VMs and excludes IAM policies and Organization Policies.

### Question 50
A data architect is comparing **Cloud Spanner** and **BigQuery**, and also asks about **Data Access audit logs** on BigQuery. Which statement is accurate?

- **A.** Both Cloud Spanner and BigQuery are OLAP data warehouses; BigQuery Data Access audit logs are disabled by default and must be opted in.
- **B.** Cloud Spanner is an OLTP relational database (high-concurrency ACID row transactions with external consistency), whereas BigQuery is a serverless OLAP columnar analytics warehouse; additionally, BigQuery is the one GCP service whose Data Access audit logs are always ON by default.
- **C.** BigQuery is designed for single-row ACID OLTP updates, whereas Cloud Spanner is for petabyte columnar BI warehousing; BigQuery Data Access logs land in `_Required` for 400 days.
- **D.** Neither Cloud Spanner nor BigQuery supports SQL; both require NoSQL document APIs.

---

## Part 2: Answer Key & Explanations (Q1–Q50)

### Question 1 — **C** *(Cluster C — Agent Runtime on Gemini Enterprise Agent Platform)*
- **Why C is right:** **Agent Runtime on Gemini Enterprise Agent Platform** *(formerly Vertex AI Agent Engine)* is Google Cloud's serverless managed runtime purpose-built for production AI agents (ADK, LangChain, LangGraph, LlamaIndex) with built-in **Sessions**, **Memory Bank**, **Evaluation Service**, revision traffic splitting, and dedicated **IAM Agent Identity**.
- **Why distractors fail:**
  - **A & D:** Compute Engine MIGs and GKE StatefulSets add heavy VM/cluster operational overhead and require building session, memory, and evaluation plumbing yourself.
  - **B:** Cloud Run Jobs are run-to-completion batch tasks, and Cloud Storage FUSE is non-POSIX and unsuitable as a concurrent per-user session store.
- **Review:** [`ace-compute-engine-vm-storage.md`](../research/ace-compute-engine-vm-storage.md) · [`ace-iac-ai-tooling-dev-platforms.md`](../research/ace-iac-ai-tooling-dev-platforms.md)

### Question 2 — **A** *(Cluster B — IAM Allow Inheritance vs. IAM Deny Policies)*
- **Why A is right:** **IAM allow policies** inherit additively downward and can never be revoked or narrowed by a child allow policy. **IAM deny policies** are evaluated *before* allow policies and override inherited allows—so attaching a deny policy for `bigquery.tables.delete` on `billing-ledger-prod` blocks table deletion there without affecting any other project in `Product`.
- **Why distractors fail:**
  - **B:** The allow binding lives on the `Product` folder, not on `billing-ledger-prod`, so removing a project-level binding does nothing.
  - **C:** Child allow policies can only broaden permissions, never narrow an inherited folder allow grant.
  - **D:** Organization Policies are identity-agnostic resource configuration guardrails, not per-principal permission blocks on `bigquery.tables.delete`.
- **Review:** [`ace-iam-identity-service-accounts.md`](../research/ace-iam-identity-service-accounts.md)

### Question 3 — **D** *(Cluster A — Cloud Billing Budgets & Programmatic Spend Capping)*
- **Why D is right:** Standard alerts-only budgets **do not stop spending** at 100%. To halt spend automatically across all services in a project (GCE, GKE, Cloud SQL), connect the budget to a **Pub/Sub topic** that triggers a **Cloud Run function / Cloud Run service** to unlink billing (or stop resources).
- **Why distractors fail:**
  - **A:** Standard Cloud Billing budgets send alerts only and never suspend billing on their own.
  - **B:** Native spend cap budgets apply *only* to a **single project + single eligible API** (`Gemini API`, `Vertex AI / Agent Platform`, `Cloud Run`, `Cloud Run functions`)—not across GCE, GKE, and Cloud SQL.
  - **C:** BigQuery billing exports provide retrospective cost analysis, and Cloud Monitoring uptime checks do not unlink billing.
- **Review:** [`ace-org-projects-billing.md`](../research/ace-org-projects-billing.md)

### Question 4 — **B** *(Cluster D — Cloud Spanner vs. Cloud SQL, AlloyDB & BigQuery)*
- **Why B is right:** **Cloud Spanner** is Google Cloud's only database delivering full SQL + ACID transactions, **unlimited horizontal write and read scaling**, **strong external consistency** across continents, and up to a **99.999%** multi-region availability SLA.
- **Why distractors fail:**
  - **A:** Cloud SQL scales writes vertically on a single regional primary (cross-region replicas are asynchronous read replicas).
  - **C:** AlloyDB for PostgreSQL offers 99.99% SLA with async cross-region secondary clusters, not globally distributed strong write consistency.
  - **D:** BigQuery is an OLAP columnar analytics warehouse, not an OLTP reservation ledger.
- **Review:** [`ace-databases-analytics-messaging.md`](../research/ace-databases-analytics-messaging.md)

### Question 5 — **A** *(Cluster C — Cloud Run Sticky Traffic Splits)*
- **Why A is right:** Once traffic is split or pinned to named Cloud Run revisions (`80/20`), that split stays **sticky**—subsequent `gcloud run deploy` revisions receive `0%` traffic until you explicitly reset routing with **`gcloud run services update-traffic checkout --region=REGION --to-latest`**.
- **Why distractors fail:**
  - **B:** `gcloud run deploy` routes 100% to the latest revision by default unless traffic was previously pinned or `--no-traffic` was passed (`--force-traffic` does not exist).
  - **C:** Cloud Run scales on CPU and concurrency (not memory) and does not gate traffic on memory utilization.
  - **D:** Cloud Run supports updating and resetting traffic splits at any time without recreating the service.
- **Review:** [`ace-gke-cloud-run-event-driven.md`](../research/ace-gke-cloud-run-event-driven.md)

### Question 6 — **B, E** *(Cluster B — Eliminating Static SA Keys & Workload Identity Federation)*
- **Why B & E are right:** Enforcing **`constraints/iam.disableServiceAccountKeyCreation`** at the Organization level prevents any new static JSON keys (**B**), while migrating GitHub Actions and AWS Lambda to project-level **Workload Identity Federation** pools (with `--attribute-condition` and `roles/iam.workloadIdentityUser`) replaces static keys with short-lived federated tokens (**E**).
- **Why distractors fail:**
  - **A:** **Workforce** Identity Federation (Org-level) is for **human** users, not non-human GitHub Actions or AWS Lambda workloads.
  - **C:** `iam.automaticIamGrantsForDefaultServiceAccounts` stops auto-granting `roles/editor` to default SAs; it does not block or delete static JSON keys.
  - **D:** Rotating static keys still violates the mandate to eliminate all static JSON keys.
- **Review:** [`ace-iam-identity-service-accounts.md`](../research/ace-iam-identity-service-accounts.md)

### Question 7 — **D** *(Cluster A — Detailed Billing Export & Multi-Region Backfill)*
- **Why D is right:** **Detailed usage cost** export includes resource-level IDs (individual VMs, disks, and GKE namespaces when GKE cost allocation is enabled), and exporting to a **multi-region (`US` or `EU`)** BigQuery dataset natively backfills the **current + previous month** (regional datasets are forward-only).
- **Why distractors fail:**
  - **A:** Pricing data export contains SKU rate cards (not usage) and is **never retroactive**.
  - **B:** Standard export lacks individual VM/disk resource-level IDs, and regional datasets never backfill retroactive data.
  - **C:** Scraping PDF invoices is brittle and unnecessary when native BigQuery export exists.
- **Review:** [`ace-org-projects-billing.md`](../research/ace-org-projects-billing.md)

### Question 8 — **C** *(Cluster D — Cloud Logging Log Analytics & Linked BigQuery Datasets)*
- **Why C is right:** Upgrading `_Default` with **Log Analytics** (`--enable-analytics`), configuring retention to 90 days (1–3,650 days allowed), and creating a **read-only linked BigQuery dataset** (`gcloud logging links create`) lets you SQL-join logs with BigQuery business tables **without duplicating log storage**.
- **Why distractors fail:**
  - **A & B:** Log Router sinks export and duplicate log data into BigQuery or Cloud Storage.
  - **D:** `_Required` stores Admin Activity, System Event, and Access Transparency logs (not `_Default` app logs), and `INFORMATION_SCHEMA.JOBS_BY_PROJECT` queries BigQuery job metadata.
- **Review:** [`ace-observability-diagnostics-health.md`](../research/ace-observability-diagnostics-health.md)

### Question 9 — **B** *(Cluster B — Service Account Impersonation)*
- **Why B is right:** **`roles/iam.serviceAccountTokenCreator`** (`iam.serviceAccounts.getAccessToken`) lets a principal impersonate a service account via the IAM Credentials API and mint short-lived OAuth 2.0 tokens using `gcloud ... --impersonate-service-account`.
- **Why distractors fail:**
  - **A:** `roles/iam.serviceAccountUser` (`actAs`) is for *attaching* a service account to a GCP resource (like a VM), not directly minting tokens locally.
  - **C:** `roles/iam.serviceAccountKeyAdmin` manages static JSON keys, which are banned.
  - **D:** `roles/iam.workloadIdentityUser` is for federated external or GKE workloads impersonating a GSA, not interactive `gcloud` user impersonation.
- **Review:** [`ace-iam-identity-service-accounts.md`](../research/ace-iam-identity-service-accounts.md)

### Question 10 — **A** *(Cluster C — GKE `gcloud container` vs. `kubectl` Boundary)*
- **Why A is right:** `Insufficient memory` means existing worker nodes lack allocatable capacity for the Pending Pods. Resizing a GKE node pool or enabling Cluster Autoscaler is a **GCP infrastructure** operation done with **`gcloud container`**—not `kubectl`.
- **Why distractors fail:**
  - **B:** `kubectl scale nodepool` does not exist; `kubectl` only manages in-cluster Kubernetes objects.
  - **C:** Deleting and recreating the cluster causes unnecessary downtime.
  - **D:** Scaling the Deployment back down to 4 avoids scheduling the requested workload rather than adding capacity.
- **Review:** [`ace-gke-cloud-run-event-driven.md`](../research/ace-gke-cloud-run-event-driven.md)

### Question 11 — **D** *(Cluster D — Dataflow Streaming `drain` vs. `cancel`)*
- **Why D is right:** **`gcloud dataflow jobs drain`** stops ingesting new data, advances the watermark to infinity, and **finishes processing and writing all in-flight windowed records** before terminating cleanly with zero data loss.
- **Why distractors fail:**
  - **A:** `cancel` halts workers immediately and can drop in-flight records.
  - **B:** `gcloud dataflow jobs stop` is not a valid subcommand.
  - **C:** Manually deleting Dataflow's managed worker MIG breaks pipeline state and loses in-flight data.
- **Review:** [`ace-databases-analytics-messaging.md`](../research/ace-databases-analytics-messaging.md)

### Question 12 — **C** *(Cluster A — Project Soft-Delete, Immutable IDs & Project Liens)*
- **Why C is right:** Deleted projects stay recoverable during a **30-day soft-delete** window via **`gcloud projects undelete`**. Project IDs are **globally unique, immutable, and never reusable** even after permanent deletion. Applying a **project lien** (`resourcemanager.projects.delete`) blocks accidental deletion until removed by an authorized admin.
- **Why distractors fail:**
  - **A:** The recovery window is 30 days (not 24 hours), and Project IDs are never reusable.
  - **B & D:** Project Display Name is mutable and never changes the immutable Project ID, and Project Numbers are system-generated and immutable.
- **Review:** [`ace-org-projects-billing.md`](../research/ace-org-projects-billing.md)

### Question 13 — **B** *(Cluster C — Cross-Project Eventarc & Pub/Sub Push)*
- **Why B is right:** **Eventarc Standard does not support cross-project delivery** for Google sources. Valid cross-project patterns are **Eventarc Advanced** (central Bus + enrollments) OR **Cloud Storage Pub/Sub notifications → Pub/Sub topic → authenticated Push subscription** with **`roles/run.invoker`** granted to the push SA on Project B's private Cloud Run service.
- **Why distractors fail:**
  - **A:** Eventarc Standard is strictly single-project for Google sources.
  - **C:** Cloud Storage Pub/Sub notifications cannot even be configured in the Console UI (use `gcloud storage`/API) and publish to Pub/Sub topics, not direct HTTP endpoints.
  - **D:** Polling every second wastes operations and is not event-driven.
- **Review:** [`ace-gke-cloud-run-event-driven.md`](../research/ace-gke-cloud-run-event-driven.md)

### Question 14 — **A** *(Cluster B — Keyless V4 Signed URLs)*
- **Why A is right:** **V4 Signed URLs** provide temporary, object-level access for callers without a Google account. Signing via **`--impersonate-service-account`** uses the IAM Credentials API with zero static JSON keys and supports up to **12 hours** max (covering the 8-hour window cleanly).
- **Why distractors fail:**
  - **B:** `allUsers` exposes the entire bucket publicly to the internet and fails under Public Access Prevention.
  - **C:** Keyless impersonation caps Signed URLs at **12 hours** (7 days requires a static private key file, blocked by org policy).
  - **D:** Object ACLs cannot grant access by source IP address, and disabling UBLA is an anti-pattern (impossible after 90 days).
- **Review:** [`ace-storage-and-data-transfer.md`](../research/ace-storage-and-data-transfer.md) · [`ace-iam-identity-service-accounts.md`](../research/ace-iam-identity-service-accounts.md)

### Question 15 — **C, D** *(Cluster B — Audit Logs & Explicit Deny Firewall Rules Logging)*
- **Why C & D are right:** Viewing **Data Access** audit logs explicitly requires **`roles/logging.privateLogViewer`** (`roles/logging.viewer` is insufficient) (**C**). **Firewall Rules Logging cannot log Google's implied deny ingress rule** (`65535`), and VPC Flow Logs sample ingress *after* firewall evaluation—so logging dropped inbound traffic requires an **explicit low-priority deny ingress rule** (e.g., priority `65534`) with logging enabled (**D**).
- **Why distractors fail:**
  - **A:** `_Required` is fixed to Admin Activity, System Event, and Access Transparency logs—you cannot route Data Access logs into `_Required`.
  - **B:** Even at `1.0` sampling, VPC Flow Logs capture ingress *after* firewall rules, so dropped ingress packets never appear there.
  - **E:** BigQuery Data Access audit logs are **always ON by default** (the one exception to opt-in Data Access logging).
- **Review:** [`ace-observability-diagnostics-health.md`](../research/ace-observability-diagnostics-health.md)

### Question 16 — **B** *(Cluster D — Shared VPC Architecture)*
- **Why B is right:** **Shared VPC** centralizes network governance inside a single Organization: `net-host-prod` (Host project) exclusively owns subnets, routes, and firewalls, while `payments-app` and `inventory-app` attach as Service projects and consume approved subnets via `roles/compute.networkUser`.
- **Why distractors fail:**
  - **A:** VPC Network Peering is **non-transitive** (`payments-app` cannot reach `inventory-app` through `net-host-prod`), and peering decentralizes firewall control.
  - **C:** HA VPN over the internet adds unnecessary cost, latency, and complexity within the same Organization.
  - **D:** Auto-mode VPCs share identical `10.128.0.0/9` CIDRs and cannot be peered due to IP overlap.
- **Review:** [`ace-networking-and-ngfw.md`](../research/ace-networking-and-ngfw.md)

### Question 17 — **D** *(Cluster C — Application Design Center)*
- **Why D is right:** **Application Design Center** is the visual + Gemini Cloud Assist canvas inside the Google Cloud Console where platform teams publish governed "golden pattern" templates that compile to native **Terraform**, deploy via **Infrastructure Manager**, and auto-register in **App Hub**.
- **Why distractors fail:**
  - **A:** Google Antigravity is an agentic development IDE/platform, not the Cloud Console App Hub visual template canvas.
  - **B:** Gemini CLI is an open-source terminal AI agent.
  - **C:** Cloud Workstations provides VPC-native containerized developer IDEs.
- **Review:** [`ace-iac-ai-tooling-dev-platforms.md`](../research/ace-iac-ai-tooling-dev-platforms.md)

### Question 18 — **A** *(Cluster A — Standalone Organizations)*
- **Why A is right:** Eligible new Google Cloud Free Trial accounts automatically receive a domainless **Standalone Organization** (`<username>-org`), unlocking Folders, org-level IAM, and Organization Policies without Cloud Identity, Google Workspace, or a verified DNS domain.
- **Why distractors fail:**
  - **B:** Outdated assumption—Standalone Organizations remove the Workspace/domain requirement for eligible new Free Trial accounts.
  - **C:** Folders require an Organization resource and never live under a Billing Account.
  - **D:** Workforce Identity Pools require an Organization to exist first.
- **Review:** [`ace-org-projects-billing.md`](../research/ace-org-projects-billing.md)

### Question 19 — **C** *(Cluster B — Dedicated VM Service Accounts & Post-2024 Posture)*
- **Why C is right:** Google Cloud best practice is to attach a **dedicated user-managed service account**, grant it **least-privilege IAM roles** (`roles/storage.objectViewer` scoped to `gs://config-bundles`), and set **`--scopes=cloud-platform`** so IAM cleanly controls permissions instead of legacy VM OAuth scopes.
- **Why distractors fail:**
  - **A:** Organizations created after May 3, 2024 enforce `iam.automaticIamGrantsForDefaultServiceAccounts`, so the Compute Engine default SA no longer gets `roles/editor`—and relying on `roles/editor` violates least privilege anyway.
  - **B:** Granting `roles/owner` and filtering with legacy OAuth scopes is an anti-pattern.
  - **D:** Embedding downloaded static JSON keys in instance metadata is a severe security anti-pattern.
- **Review:** [`ace-iam-identity-service-accounts.md`](../research/ace-iam-identity-service-accounts.md)

### Question 20 — **B** *(Cluster D — BigQuery Dry Run, Free Batch Load & Regional Job Auditing)*
- **Why B is right:** **`bq query --dry_run`** estimates exact scanned bytes at **\$0** without running the query; **`bq load --source_format=PARQUET`** batch-loads from Cloud Storage for **free**; and **`INFORMATION_SCHEMA.JOBS_BY_PROJECT`** is strictly **region-scoped** (must qualify `` `region-eu` ``).
- **Why distractors fail:**
  - **A:** `LIMIT 1` does **not** reduce bytes scanned, streaming incurs per-GB ingestion charges, and omitting `region-eu` fails.
  - **C:** `--maximum_bytes_billed` caps query execution rather than running a free dry-run estimate, Dataflow streaming incurs compute/streaming costs, and `region-global` is invalid.
  - **D:** `bq show -j` inspects an already-submitted job, Parquet is superior to CSV (columnar + auto-schema), and `_Required` logs do not replace BigQuery job cost views.
- **Review:** [`ace-databases-analytics-messaging.md`](../research/ace-databases-analytics-messaging.md)

### Question 21 — **D** *(Cluster A — Quotas vs. System Limits)*
- **Why D is right:** Regional `IN_USE_ADDRESSES` is an adjustable **allocation quota** (increase requested via Cloud Quotas with **`roles/servicemanagement.quotaAdmin`**), whereas the 10-level folder nesting cap is a fixed architectural **system limit** that can never be raised.
- **Why distractors fail:**
  - **A:** System limits cannot be increased via Cloud Quotas.
  - **B:** Adding a second billing account does not multiply project quotas.
  - **C:** `roles/servicemanagement.quotaViewer` is strictly read-only and cannot submit quota increase requests.
- **Review:** [`ace-org-projects-billing.md`](../research/ace-org-projects-billing.md)

### Question 22 — **A** *(Cluster C — Regional GKE Per-Zone Multiplier & HPA/VPA Conflict)*
- **Why A is right:** In a 3-zone regional GKE cluster, `--min-nodes=2 --max-nodes=6` are **per-zone** bounds → up to **18 total nodes** (`6 × 3`; use `--total-max-nodes` for cluster-wide pool bounds). Standard **HPA and VPA must not both target CPU/memory simultaneously** on the same Deployment because they conflict (use VPA `Off`, pair VPA with HPA on custom/external metrics, or use **Multidimensional Pod Autoscaling**).
- **Why distractors fail:**
  - **B:** Misses the 3-zone multiplier (`6 × 3 = 18`) and misses the HPA/VPA CPU conflict.
  - **C:** VPA is fully supported on GKE Standard (and enabled by default on Autopilot).
  - **D:** Never enable Compute Engine MIG autoscaling on GKE node pools—it conflicts with GKE Cluster Autoscaler.
- **Review:** [`ace-gke-cloud-run-event-driven.md`](../research/ace-gke-cloud-run-event-driven.md)

### Question 23 — **C** *(Cluster B — Active Assist IAM Recommender)*
- **Why C is right:** **Active Assist IAM Recommender** (`google.iam.policy.Recommender`) analyzes ~90 days of actual permission usage and recommends Google-managed, auto-updated **Predefined roles** assigned to **Google Groups** rather than individuals or coarse `roles/editor`.
- **Why distractors fail:**
  - **A:** `roles/owner` is *broader* than `roles/editor`.
  - **B:** Custom roles are **not auto-updated by Google**, and creating one per individual causes massive maintenance sprawl and hits the 300-role limit.
  - **D:** `gcloud asset search-all-resources` searches metadata; it does not analyze unused permissions or edit IAM policies.
- **Review:** [`ace-iam-identity-service-accounts.md`](../research/ace-iam-identity-service-accounts.md) · [`ace-observability-diagnostics-health.md`](../research/ace-observability-diagnostics-health.md)

### Question 24 — **A, D** *(Cluster A — Two-Sided Billing IAM Linking)*
- **Why A & D are right:** Linking an existing project to an existing Cloud Billing account following least privilege requires permission on **both sides**: **`roles/billing.projectManager`** on the project (or its ancestor Folder/Org) (**A**) AND **`roles/billing.user`** on the target billing account (or Org) (**D**).
- **Why distractors fail:**
  - **B:** `roles/billing.creator` creates new billing accounts; it does not link projects to existing billing accounts.
  - **C:** `roles/billing.costsManager` manages budgets and cost exports and explicitly **cannot link projects**.
  - **E:** `roles/resourcemanager.projectCreator` creates new projects rather than relinking an existing project.
- **Review:** [`ace-org-projects-billing.md`](../research/ace-org-projects-billing.md)

### Question 25 — **B** *(Cluster A — Cloud Asset Inventory History, Exports & Feeds)*
- **Why B is right:** **Cloud Asset Inventory** natively retains a **35-day rolling history** of resources and IAM policies (answering 25 days ago directly), exports snapshots to **BigQuery or Cloud Storage** for multi-year archives, and publishes **Pub/Sub feeds** for near-real-time change notifications.
- **Why distractors fail:**
  - **A:** Metrics Scope handles time-series metrics (not IAM/resource history), and VPC Flow Logs sample network packets.
  - **C:** Native Cloud Asset Inventory history caps at 35 days (exports are required for 3 years), and 60-second CLI polling is brittle.
  - **D:** `_Default` retains logs for 30 days by default (`_Required` is 400 days), and Cloud Trace tracks microservice latency.
- **Review:** [`ace-org-projects-billing.md`](../research/ace-org-projects-billing.md)

### Question 26 — **D** *(Cluster C — Cloud Run Jobs vs. Cloud Run Worker Pools)*
- **Why D is right:** **Cloud Run Jobs** execute run-to-completion batch workloads (like a 20-minute nightly report generator that exits `0`), while **Cloud Run Worker pools** run continuous non-HTTP background pull consumers (like Kafka or Pub/Sub pull workers) that never listen on an HTTP port.
- **Why distractors fail:**
  - **A & B:** Cloud Run Services expect an HTTP listening port (not suited for non-HTTP Kafka pull loops or batch jobs), and Cloud Run Instances are for long-lived singletons.
  - **C:** Reverses Worker pools, and 1st-gen Cloud Functions are event/HTTP functions limited to 9-minute timeouts (not 24/7 Kafka pull consumers).
- **Review:** [`ace-compute-engine-vm-storage.md`](../research/ace-compute-engine-vm-storage.md) · [`ace-gke-cloud-run-event-driven.md`](../research/ace-gke-cloud-run-event-driven.md)

### Question 27 — **C** *(Cluster B — Least-Privilege `iam.serviceAccounts.actAs`)*
- **Why C is right:** Attaching a service account to a Compute Engine VM checks `iam.serviceAccounts.actAs` on that specific service account. Granting **`roles/iam.serviceAccountUser`** directly **on** `etl-runner` follows least privilege (narrower than granting it project-wide, which would let the engineer attach *any* SA in the project).
- **Why distractors fail:**
  - **A:** `roles/iam.serviceAccountTokenCreator` is for direct token minting/impersonation rather than `actAs` resource attachment, and project scope is overly broad.
  - **B:** `roles/iam.serviceAccountAdmin` manages SA lifecycle (create/delete) and is overly broad at project scope.
  - **D:** `roles/editor` is a coarse basic role and is not the least-privilege role for `actAs` on an SA.
- **Review:** [`ace-iam-identity-service-accounts.md`](../research/ace-iam-identity-service-accounts.md)

### Question 28 — **A** *(Cluster A — Service Usage API Role & `--force`)*
- **Why A is right:** Enabling and disabling APIs requires **`roles/serviceusage.serviceUsageAdmin`**. When dependent services (`container.googleapis.com`) are still enabled, **`gcloud services disable compute.googleapis.com --force`** disables both cleanly in one command.
- **Why distractors fail:**
  - **B:** `roles/servicemanagement.quotaAdmin` manages quotas, and `--cascade` is not a valid flag.
  - **C & D:** `gcloud projects unlink-api` does not exist, and `roles/viewer` cannot disable APIs.
- **Review:** [`ace-org-projects-billing.md`](../research/ace-org-projects-billing.md)

### Question 29 — **B** *(Cluster D — Managed Service for Apache Kafka vs. Pub/Sub)*
- **Why B is right:** **Google Cloud Managed Service for Apache Kafka** is the right pick when migrating existing Kafka ecosystems that depend on native Kafka clients, Kafka Connect connectors, and explicit partition/offset replay with Google managing broker operations.
- **Why distractors fail:**
  - **A:** Cloud Pub/Sub is GCP's serverless messaging service, but migrating native Kafka clients and Kafka Connect connectors to Pub/Sub requires application rewrites.
  - **C & D:** Eventarc routes CloudEvents and Cloud Tasks dispatches asynchronous HTTP tasks—neither replaces an Apache Kafka commit-log cluster.
- **Review:** [`ace-databases-analytics-messaging.md`](../research/ace-databases-analytics-messaging.md)

### Question 30 — **D** *(Cluster B — `set-iam-policy` vs. `add-iam-policy-binding`)*
- **Why D is right:** **`gcloud projects set-iam-policy`** **replaces the entire IAM allow policy** on the resource, wiping out every binding omitted from the file. Always use **`gcloud projects add-iam-policy-binding`** for single additions—or run `get-iam-policy`, preserve existing bindings plus the `etag` concurrency field, and then call `set-iam-policy`.
- **Why distractors fail:**
  - **A:** `set-iam-policy` overwrites the allow policy; it does not create an IAM Deny policy.
  - **B:** `set-iam-policy` supports both JSON and YAML equally.
  - **C:** Adding `roles/viewer` never revokes other roles; omitting existing bindings in `auditors.json` caused the outage.
- **Review:** [`ace-iam-identity-service-accounts.md`](../research/ace-iam-identity-service-accounts.md)

### Question 31 — **C** *(Cluster C — Cloud Run Scaling Controls & Memory Non-Autoscaling)*
- **Why C is right:** Setting **`--min-instances=1`** (or higher) keeps warm instances ready to eliminate cold starts (at idle cost), and **`--max-instances`** caps scale-out to protect downstream Cloud SQL connection limits. Crucially, Cloud Run autoscales on **CPU utilization and request concurrency** (default 60% target)—it **does NOT autoscale on memory**.
- **Why distractors fail:**
  - **A & B:** Cloud Run never autoscales on memory or disk I/O (`--max-memory-target` and `--cold-start` are fabricated flags).
  - **D:** Cloud Run strictly enforces `--max-instances` during traffic bursts (excess requests queue or return 429/503 rather than exceeding the cap).
- **Review:** [`ace-gke-cloud-run-event-driven.md`](../research/ace-gke-cloud-run-event-driven.md)

### Question 32 — **A** *(Cluster D — Pub/Sub Pull, Push & Export Subscriptions)*
- **Why A is right:** (1) **Pull subscriptions** fit private GKE workloads (no public HTTPS endpoint), high throughput, batching, and flexible ack deadline extensions; (2) **Push subscriptions** deliver authenticated HTTP POST webhooks to Cloud Run; (3) **BigQuery Export subscriptions** write raw messages directly to BigQuery without Dataflow compute/ops overhead.
- **Why distractors fail:**
  - **B, C, D:** Push subscriptions require a public HTTPS endpoint (unsuitable for private GKE), and Dataflow adds unnecessary compute cost/ops when no stream transformation is needed.
- **Review:** [`ace-gke-cloud-run-event-driven.md`](../research/ace-gke-cloud-run-event-driven.md)

### Question 33 — **B, C** *(Cluster C — GKE Autopilot Architecture & Capabilities)*
- **Why B & C are right:** **GKE Autopilot** is always regional, enforces VPC-native networking, enables Workload Identity Federation by default, and bills on **Pod resource requests** (**B**). Since GKE 1.30.2+, Autopilot supports **Pod bursting** (`limits > requests` or unset limits, `Burstable` QoS) and supports **direct federated KSA IAM bindings** without an intermediate GSA on compatible APIs (**C**).
- **Why distractors fail:**
  - **A:** Autopilot does not support Zonal clusters, routes-based networking, or per-VM node billing.
  - **D:** VPA is enabled by default in Autopilot, and Google manages nodes automatically (no manual `gcloud container node-pools` resizing).
  - **E:** Cluster mode (Standard vs. Autopilot) and availability type (Zonal vs. Regional) are immutable and cannot be converted in place.
- **Review:** [`ace-gke-cloud-run-event-driven.md`](../research/ace-gke-cloud-run-event-driven.md) · [`ace-iam-identity-service-accounts.md`](../research/ace-iam-identity-service-accounts.md)

### Question 34 — **D** *(Cluster B — IAM Deny Policies with `exceptionPrincipals`)*
- **Why D is right:** Every IAM Deny policy rule supports an **`exceptionPrincipals`** list so designated break-glass identities (such as `principalSet://goog/group/breakglass-sre@example.com`) are cleanly exempt from the deny rule without weakening protection for everyone else.
- **Why distractors fail:**
  - **A, B, C:** IAM Deny policies are always evaluated *before* IAM Allow policies—neither `roles/owner`, child allow policies, nor fabricated allow priorities can override a matching Deny rule.
- **Review:** [`ace-iam-identity-service-accounts.md`](../research/ace-iam-identity-service-accounts.md)

### Question 35 — **A** *(Cluster A — Native Cloud Billing Spend Cap Budgets)*
- **Why A is right:** Google Cloud natively supports **spend cap budgets** that automatically pause usage at 100% gross estimated list-price spend **only** for a **single project + single eligible API service** (`Gemini API`, `Gemini Enterprise Agent Platform / Vertex AI`, `Cloud Run`, `Cloud Run functions`) on a **monthly** schedule.
- **Why distractors fail:**
  - **B:** Outdated—native spend cap budgets *do* exist for those four specific eligible APIs in single-project, monthly scope.
  - **C:** Spend cap budgets explicitly exclude organizations, folders, multi-project scopes, non-eligible services, and quarterly schedules.
  - **D:** `--auto-disable-billing` on a Cloud Monitoring alert does not exist.
- **Review:** [`ace-org-projects-billing.md`](../research/ace-org-projects-billing.md)

### Question 36 — **C** *(Cluster D — AlloyDB, Bigtable & Memorystore for Valkey)*
- **Why C is right:** (1) **AlloyDB for PostgreSQL** delivers 4× standard PostgreSQL throughput plus a built-in columnar engine for real-time HTAP analytics; (2) **Cloud Bigtable** is a wide-column NoSQL store built for millions of single-key IoT writes/sec at single-digit ms latency to petabytes; (3) **Memorystore for Valkey** provides sub-millisecond Redis-compatible caching with Private Service Connect.
- **Why distractors fail:**
  - **A:** Cloud SQL lacks AlloyDB's built-in HTAP columnar engine, Firestore is not designed for 3M/sec wide-column IoT telemetry, and Memcached is not Redis-protocol compatible.
  - **B & D:** BigQuery is OLAP (not PostgreSQL OLTP), and Bigtable/Cloud Storage FUSE are not sub-millisecond in-memory caches.
- **Review:** [`ace-databases-analytics-messaging.md`](../research/ace-databases-analytics-messaging.md)

### Question 37 — **B** *(Cluster C — Cloud Run Functions 2nd Gen Convergence)*
- **Why B is right:** **Cloud Run functions** (formerly 2nd gen) run directly as **Cloud Run services** (`*.run.app`), supporting up to **1,000 concurrent requests per instance**, up to **60-minute HTTP timeouts**, immutable revision **traffic splitting**, and **Artifact Registry** exclusively.
- **Why distractors fail:**
  - **A:** Describes legacy **1st-gen** Cloud Functions (`*.cloudfunctions.net`, concurrency = 1, no traffic splitting).
  - **C:** Cloud Run functions enforce IAM (`--no-allow-unauthenticated` / `roles/run.invoker`) and do not autoscale on memory.
  - **D:** Cloud Run functions are fully serverless and do not require managing a GKE Standard node pool.
- **Review:** [`ace-gke-cloud-run-event-driven.md`](../research/ace-gke-cloud-run-event-driven.md)

### Question 38 — **D** *(Cluster B — Extending Impersonated Token Lifetimes & Unsetting Impersonation)*
- **Why D is right:** Impersonated OAuth 2.0 access tokens default to **1 hour (3600s)**; requesting up to **12 hours (43200s)** requires allowing the target service account under the Organization Policy **`constraints/iam.allowServiceAccountCredentialLifetimeExtension`**. To stop persistent CLI impersonation, run **`gcloud config unset auth/impersonate_service_account`**.
- **Why distractors fail:**
  - **A & C:** Default lifetime is 1 hour (not 24h), `serviceAccountKeyAdmin` manages static keys, and `serviceAccountUser` does not extend token lifetime to 7 days.
  - **B:** Tokens *can* be extended up to 12 hours with the org policy, and `gcloud auth revoke` logs out your user account rather than simply unsetting impersonation.
- **Review:** [`ace-iam-identity-service-accounts.md`](../research/ace-iam-identity-service-accounts.md)

### Question 39 — **A** *(Cluster D — Log Router Sink `writerIdentity` IAM Permissions)*
- **Why A is right:** Every Log Router sink has a unique **`writerIdentity`** service account; when routing to a cross-project or external destination (such as a central BigQuery dataset), logs silently fail to land until you grant that `writerIdentity` the destination writer role (**`roles/bigquery.dataEditor`** on the dataset).
- **Why distractors fail:**
  - **B:** Organization-level aggregated sinks fully support BigQuery, Cloud Storage, Pub/Sub, and Cloud Logging buckets.
  - **C:** `--include-children` explicitly includes all child folders and projects under the Organization.
  - **D:** Cloud Audit Logs are evaluated by the Log Router and can be exported via sinks cleanly.
- **Review:** [`ace-observability-diagnostics-health.md`](../research/ace-observability-diagnostics-health.md)

### Question 40 — **C** *(Cluster A — Organization Bootstrap Defaults & Project Attributes)*
- **Why C is right:** When a traditional domain-backed Organization is created, all domain users (`domain:company.com`) receive **`roles/resourcemanager.projectCreator`** and **`roles/billing.creator`** by default (best practice: revoke those domain-wide grants and delegate to a provisioning group). **Project Name** is mutable, while **Project ID** and **Project Number** are immutable after creation.
- **Why distractors fail:**
  - **A:** Domain users do *not* receive `organizationAdmin`, and Project ID is immutable.
  - **B:** Those two creator roles *are* granted by default, and Project Numbers are system-generated and immutable.
  - **D:** Renaming Project Name never changes the immutable Project ID.
- **Review:** [`ace-org-projects-billing.md`](../research/ace-org-projects-billing.md)

### Question 41 — **B** *(Cluster C — GKE Gateway API Traffic Splitting)*
- **Why B is right:** **GKE Gateway API** is Google's recommended Layer 7 routing API supporting native weighted traffic splitting via `HTTPRoute` (`spec.rules[].backendRefs[].weight`, e.g., `90` / `10`). Note that Gateway API does not infer health checks from Pod readiness probes, so attach a **`HealthCheckPolicy`** if your app does not return `200` on `GET /`.
- **Why distractors fail:**
  - **A:** Standard Kubernetes `Ingress` does not support native weighted traffic splitting (and `BackendConfig` is not valid on Gateway API).
  - **C:** `NodePort` Services do not support `--traffic-split` percentages.
  - **D:** Unmanaged Instance Groups are Compute Engine VM groups, not a Kubernetes L7 canary routing API.
- **Review:** [`ace-gke-cloud-run-event-driven.md`](../research/ace-gke-cloud-run-event-driven.md)

### Question 42 — **A, E** *(Cluster B — Bucket Lock, Event-Based Holds & UBLA 90-Day Rule)*
- **Why A & E are right:** Locking a 7-year bucket retention policy (`--lock-retention-period`) enforces irreversible WORM compliance (can only be increased, never shortened or removed), and **event-based holds** freeze deletion during litigation and **reset the 7-year retention clock upon release** (**A**). Once **Uniform Bucket-Level Access (UBLA)** has been active for **90 consecutive days**, it becomes permanent and cannot be disabled (**E**).
- **Why distractors fail:**
  - **B:** Soft Delete caps at 90 days (not 7 years, and is not WORM), and Temporary Holds do *not* reset the retention clock when released.
  - **C:** UBLA cannot be turned off after 90 consecutive days.
  - **D:** Autoclass automates storage-class tiering and does not enforce WORM immutability.
- **Review:** [`ace-storage-and-data-transfer.md`](../research/ace-storage-and-data-transfer.md)

### Question 43 — **D** *(Cluster D — Cloud Firestore Capabilities)*
- **Why D is right:** **Cloud Firestore** is Google's serverless NoSQL document database featuring real-time/offline mobile & web client synchronization, native multi-region locations (`nam5`, `eur3`), **7-day PITR**, and **MongoDB compatibility** in Firestore Enterprise Edition.
- **Why distractors fail:**
  - **A:** Cloud Bigtable is a wide-column store for high-throughput IoT/time-series without mobile offline sync or document/MongoDB drivers.
  - **B:** Cloud SQL is a rigid-schema regional relational database without real-time mobile client sync.
  - **C:** BigQuery is an OLAP analytics warehouse, not a mobile game operational backend.
- **Review:** [`ace-databases-analytics-messaging.md`](../research/ace-databases-analytics-messaging.md)

### Question 44 — **C** *(Cluster A — Cloud Quotas Scope, Types & Quota Adjuster)*
- **Why C is right:** Most GCP quotas are **project-scoped** (usage in Project A does not consume Project B's quota). The three quota types are **Allocation** (max resources), **Rate** (max calls/time window, refills automatically), and **Concurrent** (max simultaneous operations), and **Quota Adjuster** automates quota increases based on usage trends.
- **Why distractors fail:**
  - **A:** Most quotas are per-project (not shared across an org) and managed via Cloud Quotas Console/CLI/API rather than email tickets.
  - **B:** Rate quotas *do* refill automatically, Concurrent quotas are adjustable quotas (not fixed system limits), and Quota Adjuster automates increases.
  - **D:** Regional allocation quotas (like regional CPUs or static IPs) are per-region and inspectable via `gcloud quotas info list`.
- **Review:** [`ace-org-projects-billing.md`](../research/ace-org-projects-billing.md)

### Question 45 — **B** *(Cluster C — Cloud Workstations, BigQuery Notebooks & Workbench)*
- **Why B is right:** (1) **Cloud Workstations** provides managed VPC-native containerized IDEs (Code-OSS, JetBrains) inside private VPC / VPC Service Controls perimeters; (2) **BigQuery notebooks** (Colab Enterprise in BigQuery Studio) combines SQL, Python, and `bigframes` server-side pandas directly on BigQuery; (3) **Gemini Enterprise Agent Platform Workbench** *(formerly Vertex AI Workbench)* provides dedicated JupyterLab Compute Engine VMs with GPUs, persistent disks, and `start`/`stop` lifecycle control.
- **Why distractors fail:**
  - **A, C, D:** Gemini CLI is a local/Cloud Shell terminal AI agent, Agent Runtime hosts production AI agents (not JupyterLab VMs), Cloud Shell is ephemeral and outside private VPC-SC perimeters, and Application Design Center is a visual Terraform template canvas.
- **Review:** [`ace-iac-ai-tooling-dev-platforms.md`](../research/ace-iac-ai-tooling-dev-platforms.md)

### Question 46 — **A** *(Cluster D — Cloud SQL Regional HA vs. Cross-Region DR)*
- **Why A is right:** Enabling **HA on Cloud SQL** replicates synchronously across **zones within a single region**—protecting against zonal outages, **not** full-region failures. True cross-region DR requires a **cross-region read replica** (or Cloud SQL Enterprise Plus cross-region DR replica).
- **Why distractors fail:**
  - **B & C:** Cloud SQL HA never replicates synchronously across continents or converts into Cloud Spanner.
  - **D:** Cloud SQL natively supports cross-region read replicas and Enterprise Plus DR replicas—hourly SQL dumps are unnecessary.
- **Review:** [`ace-databases-analytics-messaging.md`](../research/ace-databases-analytics-messaging.md)

### Question 47 — **D** *(Cluster B — Google-Managed Service Agents)*
- **Why D is right:** MIG autoscaling relies on the Google-managed **Compute Engine Service Agent** (`service-PROJECT_NUMBER@compute-system.iam.gserviceaccount.com` holding **`roles/compute.serviceAgent`**). Removing its IAM binding during an IAM cleanup immediately breaks MIG autoscaling.
- **Why distractors fail:**
  - **A:** The VM's own user-managed SA governs what code *inside* the VM calls, not GCP's MIG autoscaler control plane.
  - **B:** Default SAs do not use static JSON keys for MIG autoscaling.
  - **C:** Human developer impersonation permissions have no effect on automated MIG autoscaling.
- **Review:** [`ace-compute-engine-vm-storage.md`](../research/ace-compute-engine-vm-storage.md) · [`ace-iam-identity-service-accounts.md`](../research/ace-iam-identity-service-accounts.md)

### Question 48 — **C** *(Cluster C — GKE Cluster Autoscaler vs. Node Auto-Provisioning)*
- **Why C is right:** **Cluster Autoscaler (CA)** scales existing node pools strictly based on **unschedulable Pending Pod resource requests—NOT live CPU/memory utilization** (use HPA to create more Pods first if CPU is high). Because CA only scales *existing* node pools, automatically creating and deleting entire new node pools for GPUs or new machine families requires **Node Auto-Provisioning (NAP)** (or a GKE `ComputeClass` with `nodePoolAutoCreation`).
- **Why distractors fail:**
  - **A:** CA does not scale on live CPU %, and you must **never** enable Compute Engine MIG autoscaling on GKE node pools.
  - **B:** CA cannot create new node pools without NAP (or `ComputeClass` auto-creation).
  - **D:** GKE Standard fully supports GPU node pools.
- **Review:** [`ace-gke-cloud-run-event-driven.md`](../research/ace-gke-cloud-run-event-driven.md)

### Question 49 — **B, D** *(Cluster A — Cloud Asset Inventory Search, Move Analysis & Consistency)*
- **Why B & D are right:** Cloud Asset Inventory supports org-wide IAM searches (`gcloud asset search-all-iam-policies`) and pre-migration checks (`analyze-move`) (**B**). Crucially, it is eventually consistent and **not** meant for real-time production control-plane checks where stale data breaks availability or security—call the underlying service API directly when live state is required (**D**).
- **Why distractors fail:**
  - **A:** Directly contradicts Cloud Asset Inventory's consistency boundary.
  - **C:** Native Cloud Asset Inventory history is **35 days** (not 365 days); longer retention requires exports to BigQuery/GCS.
  - **E:** Cloud Asset Inventory tracks resources across GCP services **plus** IAM policies, Organization Policies, and OS inventory data.
- **Review:** [`ace-org-projects-billing.md`](../research/ace-org-projects-billing.md)

### Question 50 — **B** *(Cluster D — Cloud Spanner vs. BigQuery & BigQuery Data Access Audit Logs)*
- **Why B is right:** Both scale to petabytes and use SQL, but **Cloud Spanner = OLTP** (high-concurrency ACID row transactions with strong external consistency) and **BigQuery = OLAP** (serverless columnar analytics/BI warehouse). Additionally, **BigQuery** is the one GCP service whose **Data Access audit logs are always ON by default**.
- **Why distractors fail:**
  - **A & C:** Reverses or conflates OLTP vs. OLAP; BigQuery Data Access logs are always ON by default and land in `_Default` (30d, billed)—not `_Required`.
  - **D:** Both Cloud Spanner and BigQuery natively support ANSI/GoogleSQL.
- **Review:** [`ace-databases-analytics-messaging.md`](../research/ace-databases-analytics-messaging.md) · [`ace-observability-diagnostics-health.md`](../research/ace-observability-diagnostics-health.md)

---

## Part 3: Mastery Scoring Worksheet (Strong Areas)

Use this breakdown to confirm fast, automatic mastery on your strong areas (aim for **≥ 88% cold** so you bank easy points quickly on exam day):

| Mastery Cluster | Question Numbers | Your Score | Mastery Target |
| :--- | :--- | :---: | :---: |
| **A. Org, Projects, Quotas, APIs, Asset Inventory & Billing Ops** | Q3, Q7, Q12, Q18, Q21, Q24, Q25, Q28, Q35, Q40, Q44, Q49 | ___ / 12 | ≥ 11 / 12 |
| **B. IAM Policies, Service Accounts, Tokens, Signed URLs & Audit Logs** | Q2, Q6, Q9, Q14, Q15, Q19, Q23, Q27, Q30, Q34, Q38, Q42, Q47 | ___ / 13 | ≥ 11 / 13 |
| **C. Serverless, Cloud Run, Event-Driven, GKE Scaling & AI/Dev Platforms** | Q1, Q5, Q10, Q13, Q17, Q22, Q26, Q31, Q33, Q37, Q41, Q45, Q48 | ___ / 13 | ≥ 11 / 13 |
| **D. Databases, Analytics, Dataflow, Messaging, Shared VPC & Log Analytics** | Q4, Q8, Q11, Q16, Q20, Q29, Q32, Q36, Q39, Q43, Q46, Q50 | ___ / 12 | ≥ 11 / 12 |
| **Total** | **Q1–Q50** *(Multi-select: Q6, Q15, Q24, Q33, Q42, Q49)* | **___ / 50** | **≥ 44 / 50 (88%+)** |
