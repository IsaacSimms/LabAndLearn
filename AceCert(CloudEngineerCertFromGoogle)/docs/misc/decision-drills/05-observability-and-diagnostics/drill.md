# 05 — Observability, Diagnostics & Fleet Health: Closed-Book Drill

**Target Time:** ~25 minutes | **Rules:** Closed-book — complete all three stages before scrolling past `---` to the Answer Key. After scoring yourself, review any misses in [`decision-matrix.md`](./decision-matrix.md).

---

## Stage 1 — Blank-Page Matrix Recall (14 Rows)

Fill in the **GCP Tool or Feature** and the **Key Rule / Scope / IAM / Sink** from memory.

| # | Observability / Diagnostic Scenario | GCP Tool or Feature | Key Rule / Scope / IAM / Sink |
| --- | --- | --- | --- |
| 1 | Collect guest OS RAM utilization, `/var` filesystem fill %, and Nginx logs from Linux Compute Engine VMs | ___ | ___ |
| 2 | Scrape Prometheus `/metrics` across regional GKE clusters and run PromQL/Grafana queries with 24-month retention | ___ | ___ |
| 3 | Send an immediate PagerDuty alert carrying the offending username from a log payload on a single `BREAK_GLASS` log entry in one project | ___ | ___ |
| 4 | Alert on-call when HTTP 503 log errors exceed 30 occurrences in 5 minutes across 12 workload projects | ___ | ___ |
| 5 | Inspect who downloaded sensitive objects from a Cloud Storage bucket during a regulatory audit | ___ | ___ |
| 6 | Run SQL joins combining 180 days of Cloud Logging entries with BigQuery shipment tables without duplicating log storage | ___ | ___ |
| 7 | Stream all security logs across a Folder's child projects in real time to an on-premises SIEM appliance | ___ | ___ |
| 8 | Capture an unsampled log of every TCP connection blocked from entering VPC VMs (including traffic normally dropped by default) | ___ | ___ |
| 9 | Identify which downstream microservice or database RPC hop adds 650 ms of tail latency to an API call | ___ | ___ |
| 10 | Continuously locate which Go function inside one production container burns 90% CPU and leaks heap memory | ___ | ___ |
| 11 | Diagnose top-load PostgreSQL queries, wait events, execution plans, and missing `CREATE INDEX` statements on AlloyDB or Cloud SQL | ___ | ___ |
| 12 | Monitor multi-engine database fleet health, backup gaps, and NIST 800-53 compliance across 30 projects with AI queries | ___ | ___ |
| 13 | Determine whether an active Google Cloud regional outage or planned maintenance impacts your specific projects and fire alerts | ___ | ___ |
| 14 | Query which VMs and IAM bindings existed across your Organization 18 days ago, or export a resource snapshot to BigQuery | ___ | ___ |

---

## Stage 2 — "One-Constraint Flip" Pairs (6 Pairs = 12 Prompts)

For each pair, write the exact GCP tool/configuration for **A** and **B**, and name the **one constraint** that flipped the answer.

### Pair 1 — Log Alerting Scope & Semantics
- **1A:** A telehealth provider wants an immediate Slack alert containing the `doctor_id` field extracted from the JSON log payload **the instant any single** `"EMERGENCY_RECORD_OVERRIDE"` log entry appears in project `clinic-records-prod`. What should you configure?
- **1B:** The telehealth provider expands to 8 regional clinic projects (`clinic-us-1` through `clinic-eu-4`). Security now wants an alert **only if** `"EMERGENCY_RECORD_OVERRIDE"` occurs **more than 10 times within a 15-minute window** across all 8 projects combined. What should you configure?

### Pair 2 — VM Telemetry vs. Container Prometheus Monitoring
- **2A:** A maritime shipping firm runs 75 Debian Compute Engine VMs using a dedicated custom service account (`customs-vm-sa`). Built-in Cloud Monitoring already graphs CPU and disk I/O, but SREs need **guest OS memory usage, `/var/data` disk space, and `/var/log/manifest.log` ingestion**. What must you deploy and grant?
- **2B:** The same firm re-architects its manifest services onto 6 regional **GKE** clusters where every container already exposes **Prometheus `/metrics` endpoints**, and engineers want to keep their existing **PromQL** alerting rules and Grafana dashboards with 24-month retention without managing Prometheus storage disks. What should you adopt?

### Pair 3 — Log SQL Joins vs. Archival & Real-Time SIEM Streaming
- **3A:** A municipal transit agency stores 90 days of fare-gate logs in a regional Cloud Logging bucket. Analysts need to run standard **SQL joins** between those logs and fare-card reference tables in BigQuery **without storing a second exported copy** of the logs. What should you configure?
- **3B:** A new statutory rule requires the same agency to keep raw fare-gate logs for **7 years at the lowest possible storage cost** for rare legal discovery, **and** forward high-severity security logs in **real time** to an on-premises QRadar SIEM. What should you configure?

### Pair 4 — Subnet Traffic Visibility vs. Blocked Inbound Audit
- **4A:** A fintech network engineer needs sampled 5-tuple visibility into east-west traffic volumes and top talkers across VMs inside subnet `settlement-sub` to estimate cross-zone egress costs. What should you enable?
- **4B:** The same engineer now needs an **unsampled** audit record of every **rejected inbound TCP connection** targeting port `5432` on VMs in `settlement-sub`—including unsolicited probes currently dropped silently by Google Cloud's default VPC behavior. What should you configure?

### Pair 5 — Distributed Request Latency vs. In-Process Resource Hotspots
- **5A:** An airline baggage-routing backend consists of 9 Cloud Run services calling Pub/Sub and Cloud SQL. End-to-end `POST /bags/reroute` latency spikes from 120 ms to 2.4 seconds during peak boarding, and engineers do not yet know **which service hop or downstream RPC** causes the stall. Which tool should they inspect first?
- **5B:** Investigation narrows the 1.9-second stall entirely inside the `bag-allocator` Go service—no slow downstream RPCs or DB calls occur while its CPU stays pegged at 98%. Developers need continuous, low-overhead production **flame graphs** showing which exact functions burn CPU and allocate heap memory. Which tool should they use?

### Pair 6 — Database Fleet Posture vs. Full-Stack Application Operations
- **6A:** A regional bank's DBA lead manages 45 Cloud SQL, AlloyDB, Spanner, and Firestore instances across 14 projects and wants a single **AI-assisted console** to audit **database availability, missing backup/PITR configs, and NIST 800-53 compliance** using natural-language queries. Which console should they use?
- **6B:** The bank's SRE director instead registers the full retail-banking stack (load balancers, GKE, Cloud Run, and databases) in **App Hub** and wants one **application-centric operations home** combining active Personalized Service Health outages, Cloud Monitoring alerts, deployments, quotas, and Active Assist recommendations. Which console should they use?

---

## Stage 3 — ACE-Style Tie-Breaker MCQs (10 Questions)

*Q1–Q8 are single-select (`A`–`D`). Q9–Q10 are multi-select (`A`–`E`, Choose two).*

### Q1
A media studio installs the **Ops Agent** on 30 Linux video-transcoding Compute Engine VMs running with a minimal custom service account (`transcode-vm-sa@media-prod.iam.gserviceaccount.com`). Cloud Monitoring continues showing default VM CPU and network throughput, **but no guest OS memory metrics or `/var/log/ffmpeg.log` entries appear**, and local agent logs report `403 PERMISSION_DENIED`. What is the least-privilege fix?

- **A.** Grant `transcode-vm-sa` `roles/monitoring.metricWriter` and `roles/logging.logWriter` on project `media-prod`.
- **B.** Replace the Ops Agent with `stackdriver-agent` and `google-fluentd`, which push guest metrics over hypervisor metadata without IAM bindings.
- **C.** Grant `transcode-vm-sa` `roles/monitoring.viewer` and `roles/logging.privateLogViewer` on project `media-prod`.
- **D.** Enable VPC Flow Logs on the transcoding subnet and link `media-prod` to a central Metrics Scope.

### Q2
An airline's FinOps team notices a sharp spike in Cloud Logging ingestion and storage charges inside project `crew-scheduling` after a misconfigured CI runner generated millions of IAM-blocked API requests. Logs Explorer confirms the entries are **Policy Denied** audit logs. Why are these logs generating charges, and how should you stop paying for the noisy CI entries without losing Admin Activity audit logs?

- **A.** Policy Denied audit logs are stored in `_Required` alongside Admin Activity logs; shorten `_Required` retention from 400 days to 7 days.
- **B.** Policy Denied audit logs are enabled by default, routed to `_Default` (billed, 30-day default retention), and cannot be disabled directly; add a **Log Router exclusion filter** on the `_Default` sink excluding the noisy CI principal's Policy Denied entries.
- **C.** Policy Denied audit logs are opt-in via Data Access audit settings; uncheck Policy Denied for the CI service account in Cloud Audit Logs configuration.
- **D.** Delete the `_Default` log bucket so Google Cloud automatically moves Policy Denied entries into `_Required` at zero cost.

### Q3
A clinical-trials compliance officer holding **`roles/logging.viewer`** investigates two projects: `trial-storage` (Cloud Storage buckets) and `trial-warehouse` (BigQuery datasets). In Logs Explorer, the officer sees `Admin Activity` entries in both projects, **but sees zero `DATA_READ` audit logs in either project**. After you grant the officer the appropriate viewing role, BigQuery `DATA_READ` entries appear immediately, **yet Cloud Storage `DATA_READ` entries remain absent** despite active downloads. Why?

- **A.** `roles/logging.viewer` already reads Data Access logs, so the missing entries mean `_Required` rolled over after 30 days on `trial-storage`.
- **B.** Cloud Storage does not support Data Access audit logs; only BigQuery emits `DATA_READ`, and viewing them requires `roles/bigquery.dataViewer`.
- **C.** Reading Data Access audit logs requires **`roles/logging.privateLogViewer`**, and Data Access audit logs are **disabled by default for Cloud Storage** (must be explicitly enabled) whereas **BigQuery Data Access audit logs are always enabled by default**.
- **D.** Both Cloud Storage and BigQuery disable Data Access audit logs by default; viewing them requires `roles/logging.bucketWriter` on `_Default`.

### Q4
A platform engineer creates a Folder-level aggregated Log Router sink (`--folder=FIN_FOLDER_ID --include-children`) routing application audit logs from 15 finance projects into a dedicated BigQuery dataset in project `central-sec-analytics`. The `gcloud logging sinks create` command succeeds, yet **zero rows** appear in BigQuery over the next two hours despite active audit events in the 15 projects. What is the most likely cause and fix?

- **A.** BigQuery sinks do not support `--include-children`; change the sink destination to Cloud Storage and schedule nightly loads.
- **B.** Folder-level sinks require all 15 finance projects to be added to `central-sec-analytics`'s Cloud Monitoring Metrics Scope before logs route.
- **C.** BigQuery sinks only export logs from `_Required`; upgrade the destination dataset with `--enable-analytics` first.
- **D.** The sink's auto-generated **`writerIdentity`** service account has not been granted **`roles/bigquery.dataEditor`** on the destination dataset (or project `central-sec-analytics`).

### Q5
An energy-grid IoT backend running on Cloud Run already emits structured JSON logs containing a numeric field `meter_parse_ms` for every batch processed. Without changing application code or deploying Prometheus scrapers, SREs want a Cloud Monitoring chart showing the **99th-percentile (`p99`)** of `meter_parse_ms` over rolling 5-minute windows and an alert whenever p99 exceeds 500 ms across 3 regional projects. What should they configure?

- **A.** Create a **log-based alerting policy** filtering `jsonPayload.meter_parse_ms > 500` inside a central Metrics Scope.
- **B.** Create a **log-based distribution metric** extracting `jsonPayload.meter_parse_ms`, then attach a **metric-based alerting policy** inside a central **Metrics Scope** covering the 3 projects.
- **C.** Deploy **Managed Service for Prometheus** sidecars on Cloud Run to scrape Cloud Logging buckets with PromQL.
- **D.** Enable **Cloud Profiler** on the Cloud Run revisions to calculate rolling p99 percentiles from JSON log payloads.

### Q6
A logistics company's **AlloyDB for PostgreSQL** cluster suffers severe read latency spikes every Monday morning during warehouse shift changes. **Cloud Trace** confirms 92% of request time is spent inside database query execution rather than application code, and **Error Reporting** shows zero unhandled exceptions. Engineers want to inspect top-load SQL statements, wait events, execution plans, and concrete `CREATE INDEX` recommendations mapped back to application routes. Which GCP tool should they use?

- **A.** **Cloud Profiler** attached to the AlloyDB primary node.
- **B.** **Database Center** NIST 800-53 compliance dashboard.
- **C.** **Query Insights and Index Advisor** (paired with Sqlcommenter tags from the app).
- **D.** **Cloud Asset Inventory** exported to BigQuery.

### Q7
During a sudden latency spike affecting services in `europe-west4`, an on-call SRE needs to verify within 60 seconds whether **Google Cloud itself** is experiencing an infrastructure outage or planned maintenance affecting **only the company's projects in `europe-west4`**, and wants future matching Google Cloud incidents to trigger Cloud Monitoring alerts to Slack automatically. Which service directly solves this?

- **A.** **Personalized Service Health** (with Cloud Monitoring alert policies on Service Health event signals).
- **B.** **Active Assist Idle Resource Recommender** filtered to `europe-west4`.
- **C.** **Cloud Asset Inventory** real-time Pub/Sub feed.
- **D.** **VPC Flow Logs** aggregated at 1-minute intervals on `europe-west4` subnets.

### Q8
A cloud architect at a retail chain evaluates **Cloud Asset Inventory** across 90 projects for four tasks:
1. Natural-language queries via **Gemini Cloud Assist** to find publicly exposed buckets.
2. Checking which principals held `roles/owner` **28 days ago**.
3. Running `analyze-move` before relocating a project to a new folder.
4. Serving as a **strongly consistent, real-time authorization check inside a live checkout API request path**.

Which statement is accurate?

- **A.** Cloud Asset Inventory supports all four tasks, including strongly consistent real-time authorization checks inside the checkout API.
- **B.** Cloud Asset Inventory natively retains only 7 days of history (requiring a prior BigQuery export for task #2), though it is recommended for real-time API authorization checks.
- **C.** Cloud Asset Inventory tracks Compute Engine VMs only; IAM policies and Cloud Storage buckets must be queried through Cloud Hub.
- **D.** Cloud Asset Inventory supports tasks #1, #2 (within its **35-day rolling history**), and #3, **but is NOT designed for real-time production control-plane checks** where stale metadata breaks security or availability (call the underlying service API directly).

### Q9 *(Choose two)*
A network security engineer enables **VPC Flow Logs** (sampling rate `1.0`) on subnet `payments-sub` and enables **Firewall Rules Logging** on explicit VPC firewall rules `allow-https-in` and `deny-bad-egress`. Which **two** statements accurately describe what Cloud Logging will record? *(Choose two)*

- **A.** Outbound TCP connections blocked by `deny-bad-egress` can appear in **both** VPC Flow Logs (egress is sampled *before* egress firewall evaluation) and Firewall Rules Logging.
- **B.** Unsolicited inbound TCP probes dropped by Google Cloud's **implied deny ingress** rule will appear in **neither** VPC Flow Logs (ingress is sampled *after* ingress firewall evaluation) **nor** Firewall Rules Logging (implied rules cannot be logged).
- **C.** Firewall Rules Logging captures ICMP ping sweeps alongside TCP and UDP connections at a configurable 50% sampling rate.
- **D.** Enabling Firewall Rules Logging on `allow-https-in` automatically activates logging on the VPC's implied allow egress and implied deny ingress rules.
- **E.** Raising the VPC Flow Logs sampling rate on `payments-sub` to `1.0` ensures all firewall-blocked inbound packets are logged.

### Q10 *(Choose two)*
A SaaS operations team wants to reduce manual toil and cloud waste across its projects without writing custom scripts. They need:
1. Automated ML-driven suggestions to rightsize over-provisioned VMs, clean up idle VMs and unattended projects, and remove excess IAM roles based on ~90 days of observed usage.
2. AI-assisted root-cause triage launched directly from a firing Cloud Monitoring alert that automatically correlates related metrics, logs, traces, and resource configurations into hypotheses and remediation steps.

Which **two** Google Cloud capabilities should they adopt? *(Choose two)*

- **A.** **Active Assist Recommenders** (VM Rightsizing, Idle VM, Unattended Project, and **IAM Recommender** `google.iam.policy.Recommender`).
- **B.** **Gemini Cloud Assist Investigations** (for Cloud Monitoring / Observability).
- **C.** **Error Reporting**, which automatically resizes idle Compute Engine instances and trims unused IAM permissions.
- **D.** **Database Center**, which correlates GKE deployment rollouts with Compute Engine IAM bindings.
- **E.** **Cloud Profiler**, which replaces Cloud Monitoring alerts with cross-VPC configuration root-cause investigations.

---

## Answer Key & Explanations

### Stage 1 — Completed Matrix Recall (14 Rows)

| # | Observability / Diagnostic Scenario | GCP Tool or Feature | Key Rule / Scope / IAM / Sink |
| --- | --- | --- | --- |
| 1 | Collect guest OS RAM utilization, `/var` filesystem fill %, and Nginx logs from Linux Compute Engine VMs | **Ops Agent** | Replaces deprecated `stackdriver-agent` and `google-fluentd`; VM SA requires **`roles/monitoring.metricWriter`** + **`roles/logging.logWriter`** |
| 2 | Scrape Prometheus `/metrics` across regional GKE clusters and run PromQL/Grafana queries with 24-month retention | **Managed Service for Prometheus (GMP)** | Built on Google's Monarch backend; **24-month** retention; managed or self-deployed collection across GKE, VMs, Cloud Run, hybrid |
| 3 | Send an immediate PagerDuty alert carrying the offending username from a log payload on a single `BREAK_GLASS` log entry in one project | **Log-Based Alerting Policy** | Fires on **individual** matching entries with native payload extraction; **single-project only**; cannot compute counts or rates |
| 4 | Alert on-call when HTTP 503 log errors exceed 30 occurrences in 5 minutes across 12 workload projects | **Log-Based Counter Metric + Metric-Based Alerting Policy (in Metrics Scope)** | Log-based metrics create Cloud Monitoring time-series for window thresholds; central **Metrics Scope** covers up to 375 recommended (3,500 hard limit) projects |
| 5 | Inspect who downloaded sensitive objects from a Cloud Storage bucket during a regulatory audit | **Data Access Audit Logs (`DATA_READ`)** | **Opt-in** (except BigQuery, always ON); stored in `_Default` (billed); requires **`roles/logging.privateLogViewer`** (`roles/logging.viewer` is insufficient) |
| 6 | Run SQL joins combining 180 days of Cloud Logging entries with BigQuery shipment tables without duplicating log storage | **Log Analytics + Linked BigQuery Dataset** | Update bucket retention (`1–3,650d`) + `--enable-analytics`; run `gcloud logging links create` to expose a read-only BigQuery dataset with no duplicate export |
| 7 | Stream all security logs across a Folder's child projects in real time to an on-premises SIEM appliance | **Folder Aggregated Log Router Sink (`--include-children`) -> Pub/Sub (-> Dataflow -> SIEM)** | Grant the sink's **`writerIdentity`** `roles/pubsub.publisher` on the target Pub/Sub topic |
| 8 | Capture an unsampled log of every TCP connection blocked from entering VPC VMs (including traffic normally dropped by default) | **Firewall Rules Logging on an explicit low-priority deny ingress rule** | Unsampled, **TCP/UDP only**, explicit rules only (cannot log implied deny ingress — add e.g. priority `65534` deny rule); VPC Flow Logs miss dropped ingress |
| 9 | Identify which downstream microservice or database RPC hop adds 650 ms of tail latency to an API call | **Cloud Trace** | Distributed end-to-end request latency waterfalls across microservice/RPC/DB hops (OpenTelemetry supported) |
| 10 | Continuously locate which Go function inside one production container burns 90% CPU and leaks heap memory | **Cloud Profiler** | Continuous, low-overhead production **CPU, heap, allocation, and wall-time flame graphs** inside a single service's code |
| 11 | Diagnose top-load PostgreSQL queries, wait events, execution plans, and missing `CREATE INDEX` statements on AlloyDB or Cloud SQL | **Query Insights & Index Advisor** | Supported on **Cloud SQL, AlloyDB, and Spanner**; maps SQL load to app routes via **Sqlcommenter** and suggests `CREATE INDEX` DDL |
| 12 | Monitor multi-engine database fleet health, backup gaps, and NIST 800-53 compliance across 30 projects with AI queries | **Database Center** | AI-assisted cross-project DB fleet dashboard (Cloud SQL, AlloyDB, Spanner, Bigtable, Firestore, Memorystore) with Gemini natural-language queries |
| 13 | Determine whether an active Google Cloud regional outage or planned maintenance impacts your specific projects and fire alerts | **Personalized Service Health** | Project/org-scoped GCP infrastructure incidents & maintenance with Service Health API and Cloud Monitoring alert hooks |
| 14 | Query which VMs and IAM bindings existed across your Organization 18 days ago, or export a resource snapshot to BigQuery | **Cloud Asset Inventory** | **35-day rolling history**; `search-all-resources` / `search-all-iam-policies`; export to BigQuery/GCS for >35d retention; pair with Gemini Cloud Assist |

---

### Stage 2 — One-Constraint Flip Answers (6 Pairs)

- **Pair 1** — **What flipped:** Alerting on a *single matching log entry with payload text inside one project* -> alerting on a *count/rate threshold over a time window across 8 projects*.
  - **1A:** **Log-based alerting policy** in `clinic-records-prod` (fires per entry and extracts `doctor_id` into the notification).
  - **1B:** **Log-based counter metric** + **metric-based alerting policy** inside a central **Metrics Scope** monitoring all 8 clinic projects (log-based alerts cannot compute counts/rates or span a Metrics Scope).
- **Pair 2** — **What flipped:** Collecting *guest OS memory, disk space, and VM log files on Compute Engine* -> scraping *Prometheus `/metrics` endpoints with PromQL/Grafana on GKE with 24-month retention*.
  - **2A:** Install the **Ops Agent** on the 75 GCE VMs and grant `customs-vm-sa` **`roles/monitoring.metricWriter`** and **`roles/logging.logWriter`** (never deprecated `stackdriver-agent`/`google-fluentd`).
  - **2B:** **Google Cloud Managed Service for Prometheus (GMP)** (Monarch backend, native PromQL/Grafana, 24-month retention, zero self-managed Prometheus storage).
- **Pair 3** — **What flipped:** *Interactive SQL joins without duplicating log storage* -> *lowest-cost 7-year archival plus real-time external SIEM streaming*.
  - **3A:** Upgrade the regional log bucket with **Log Analytics** (`--enable-analytics`) and create a **linked BigQuery dataset** (`gcloud logging links create`) for read-only SQL joins without exporting copies.
  - **3B:** Create two **Log Router sinks**: (1) sink to **Cloud Storage** (Coldline/Archive lifecycle; `writerIdentity` needs `roles/storage.objectCreator`) for cheapest 7-year archival, and (2) filtered sink to **Pub/Sub** (-> Dataflow -> QRadar SIEM; `writerIdentity` needs `roles/pubsub.publisher`) for real-time streaming.
- **Pair 4** — **What flipped:** *Sampled subnet-level east-west traffic volume visibility* -> *unsampled per-connection logging of denied inbound TCP traffic including default implied deny*.
  - **4A:** Enable **VPC Flow Logs** on subnet `settlement-sub`.
  - **4B:** Create an **explicit low-priority deny ingress rule** (e.g., priority `65534` on VPC firewall or Cloud NGFW) with **Firewall Rules Logging** enabled—VPC Flow Logs sample ingress *after* firewall drops, and Firewall Rules Logging cannot log implied rules directly.
- **Pair 5** — **What flipped:** *Unknown latency across distributed microservice/RPC hops* -> *known single-service CPU/memory bottleneck needing code-level function profiling*.
  - **5A:** **Cloud Trace** (distributed request latency waterfalls pinpointing which service or DB hop is slow).
  - **5B:** **Cloud Profiler** (continuous low-overhead in-process CPU and heap flame graphs inside `bag-allocator`).
- **Pair 6** — **What flipped:** *Multi-engine database-fleet posture, backups, and NIST 800-53 compliance* -> *full-stack App Hub application-centric operations home spanning alerts, outages, deployments, and optimization*.
  - **6A:** **Database Center** (with Gemini natural-language fleet queries).
  - **6B:** **Cloud Hub** (backed by **App Hub**, unifying Personalized Service Health, Cloud Monitoring alerts, deployments, quotas, and Active Assist).

---

### Stage 3 — MCQ Answer Key & Distractor Breakdown

- **Q1 — A**
  - **Deciding trigger:** Ops Agent is already installed and returns `403 PERMISSION_DENIED` while default hypervisor metrics (CPU/network) still work -> missing VM service account writer permissions.
  - **Why wrong options fail:**
    - **B:** `stackdriver-agent` and `google-fluentd` are deprecated/replaced by Ops Agent and still require IAM writer roles.
    - **C:** `roles/monitoring.viewer` and `roles/logging.privateLogViewer` are read-only roles, not write roles.
    - **D:** VPC Flow Logs and Metrics Scopes do not grant VM metric/log ingestion permissions.

- **Q2 — B**
  - **Deciding trigger:** Policy Denied audit logs are always ON (cannot be disabled), stored in **`_Default`** (billed), and controlled via Log Router exclusion filters.
  - **Why wrong options fail:**
    - **A:** Policy Denied logs land in `_Default` (not `_Required`), and `_Required`'s 400-day retention is fixed and non-modifiable.
    - **C:** Policy Denied is a separate audit log category enabled by default, not an opt-in Data Access toggle.
    - **D:** You cannot delete `_Default` to push Policy Denied into free `_Required` storage (`_Required` strictly holds Admin Activity, System Event, and Access Transparency).

- **Q3 — C**
  - **Deciding trigger:** Two classic Data Access Audit Log rules combined: viewing requires `roles/logging.privateLogViewer`, and BigQuery is the lone service with Data Access always ON by default.
  - **Why wrong options fail:**
    - **A:** `roles/logging.viewer` cannot read Data Access audit logs, and `_Required` is fixed at 400 days (and does not store Data Access logs).
    - **B:** Cloud Storage fully supports Data Access audit logs once opted in, and reading Cloud Logging Data Access entries requires `roles/logging.privateLogViewer`, not `roles/bigquery.dataViewer`.
    - **D:** BigQuery Data Access logs are always ON by default (cannot be disabled), and `roles/logging.bucketWriter` is for writing logs, not viewing private audit logs.

- **Q4 — D**
  - **Deciding trigger:** Sink creation succeeded (`--include-children` works for BigQuery), yet zero rows arrive cross-project -> missing destination IAM role on the sink's **`writerIdentity`**.
  - **Why wrong options fail:**
    - **A:** BigQuery sinks fully support org/folder aggregated sinks with `--include-children`.
    - **B:** Cloud Monitoring Metrics Scopes are unrelated to Cloud Logging sink delivery.
    - **C:** Log Router sinks evaluate all incoming logs before bucket storage (not just `_Required`), and `--enable-analytics` applies to Cloud Logging buckets, not BigQuery datasets.

- **Q5 — B**
  - **Deciding trigger:** Extracting a numeric **p99 distribution** from existing structured logs with rolling-window alerting across **3 projects** -> **log-based distribution metric** + **metric-based alert in a Metrics Scope**.
  - **Why wrong options fail:**
    - **A:** Log-based alerting policies fire on single matching entries, cannot compute p99 distributions over windows, and are single-project only.
    - **C:** Managed Service for Prometheus scrapes Prometheus `/metrics` endpoints (not Cloud Logging buckets), and the prompt rules out deploying scrapers.
    - **D:** Cloud Profiler captures in-process CPU/heap flame graphs, not percentiles over JSON log fields.

- **Q6 — C**
  - **Deciding trigger:** Slow SQL queries, wait events, execution plans, app-route correlation, and missing `CREATE INDEX` suggestions on **AlloyDB** (after Trace/Error Reporting ruled out app code & exceptions).
  - **Why wrong options fail:**
    - **A:** Cloud Profiler profiles application process CPU/heap code, not managed AlloyDB SQL execution plans or indexes.
    - **B:** Database Center evaluates cross-project fleet posture/compliance/backups, not individual SQL query execution plans and Sqlcommenter route attribution.
    - **D:** Cloud Asset Inventory tracks GCP resource/IAM metadata, not live SQL query performance or missing indexes.

- **Q7 — A**
  - **Deciding trigger:** Project- and region-scoped check for **Google Cloud infrastructure outages or planned maintenance** with Cloud Monitoring alert integration -> **Personalized Service Health**.
  - **Why wrong options fail:**
    - **B:** Active Assist Idle Resource Recommender flags underutilized VMs/resources, not GCP service outages.
    - **C:** Cloud Asset Inventory feeds track changes to *your* resource/IAM metadata, not Google Cloud platform incidents.
    - **D:** VPC Flow Logs sample subnet IP traffic and cannot report Google Cloud infrastructure outages or planned maintenance.

- **Q8 — D**
  - **Deciding trigger:** Cloud Asset Inventory's exact boundaries: **35-day rolling history** (covers 28 days ago), Gemini Cloud Assist integration, `analyze-move`, and **not** strongly consistent for live control-plane/authorization paths.
  - **Why wrong options fail:**
    - **A:** Cloud Asset Inventory is explicitly not intended for real-time production control-plane checks where stale metadata breaks security or availability.
    - **B:** Native rolling history is **35 days** (not 7 days), and it must not be used for real-time API authorization checks.
    - **C:** Cloud Asset Inventory covers resources, IAM policies, Org Policies, and Access Context Manager policies across GCP services (not just VMs).

- **Q9 — A, B**
  - **Deciding trigger:** VPC Flow Logs sample **egress before** egress firewalls (denied egress can appear) and **ingress after** ingress firewalls (denied ingress never appears); Firewall Rules Logging is **unsampled**, **TCP/UDP only**, and **ignores implied rules**.
  - **Why wrong options fail:**
    - **C:** Firewall Rules Logging records **TCP and UDP only** (not ICMP) and is **unsampled** (not 50% sampled).
    - **D:** Implied allow egress and implied deny ingress rules **never** support Firewall Rules Logging automatically; you must create explicit low-priority rules.
    - **E:** Even at `1.0` sampling, VPC Flow Logs capture ingress *after* ingress firewall evaluation, so blocked inbound traffic never reaches Flow Logs.

- **Q10 — A, B**
  - **Deciding trigger:** ML cost/sizing/unattended-project/90-day IAM usage optimization -> **Active Assist Recommenders**; alert-launched AI root-cause correlation across metrics/logs/traces/configs -> **Gemini Cloud Assist Investigations**.
  - **Why wrong options fail:**
    - **C:** Error Reporting groups unhandled exception stack traces; it does not resize VMs or recommend IAM removals.
    - **D:** Database Center monitors multi-engine database fleets (health, backups, compliance), not GKE deployments or Compute Engine IAM bindings.
    - **E:** Cloud Profiler captures in-process CPU/heap flame graphs; it does not replace alerting policies or run cross-VPC configuration investigations.

---

### Self-Check Mastery Bar (36 Points Total)

*Score 1 pt per Stage 1 row (14), 1 pt per Stage 2 prompt (12), and 1 pt per Stage 3 question (10 — full point on Q9/Q10 only if both options match).*

- **33–36 / 36 — Exam-Ready:** Instant discrimination across Monitoring, Logging, Diagnostics, and Fleet Health.
- **27–32 / 36 — Close, Patch Traps:** Re-drill Section 4 ("Don't Confuse These") in [`decision-matrix.md`](./decision-matrix.md) for any missed pairs or MCQs.
- **< 27 / 36 — Re-Study & Retake:** Close the Answer Key, walk all four Mermaid trees in [`decision-matrix.md`](./decision-matrix.md), and redo Stages 1–3 tomorrow.
