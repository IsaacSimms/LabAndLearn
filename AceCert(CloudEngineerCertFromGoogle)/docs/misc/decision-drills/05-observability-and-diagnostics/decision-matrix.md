# 05 — Observability, Diagnostics & Fleet Health: Decision Matrix

**ACE Exam Scope:** Section **3.4** (Monitoring, Logging, Diagnostics, Health & Optimization), Section **3.2** (Database Center), and Section **1.1** (Google Cloud Observability setup & Cloud Asset Inventory with Gemini Cloud Assist).

> **How to use this guide:** Study the four decision trees, comparison tables, and traps below until the boundaries feel automatic. **Close this file before opening [`drill.md`](./drill.md)** so your timed recall test is genuinely closed-book.

---

## 1. Decision Trees

### Tree 1 — Metrics & Alerting

```mermaid
flowchart TD
    M1["Need metrics, dashboards, or alerting"] --> M2{"What telemetry source?"}
    M2 -->|GCE hypervisor metrics| M3["Built-in GCE Metrics (CPU, disk I/O, network - zero agent)"]
    M2 -->|VM memory, disk space, app logs| M4["Install Ops Agent (VM SA: metricWriter + logWriter)"]
    M2 -->|PromQL or GKE scraping| M5["Managed Service for Prometheus (24-month retention)"]
    M2 -->|App business KPIs| M6["Custom Metrics (OpenTelemetry or Cloud Monitoring API)"]
    M2 -->|Alert on log events| M7{"Count or rate over window OR multi-project?"}
    M7 -->|No| M8["Log-Based Alerting Policy (single entry, single project, extracts payload)"]
    M7 -->|Yes| M9["Log-Based Counter or Distribution Metric + Metric-Based Alert"]
    M3 --> M10{"Monitor or alert across multiple projects?"}
    M4 --> M10
    M5 --> M10
    M6 --> M10
    M9 --> M10
    M10 -->|Yes| M11["Central Metrics Scope (up to 375 recommended, 3,500 hard limit)"]
    M10 -->|No| M12["Project-Local Metrics Scope (+ Gemini Cloud Assist Investigations)"]
```

### Tree 2 — Log Routing, Buckets & Analytics

```mermaid
flowchart TD
    L1["Incoming log enters Cloud Logging Log Router"] --> L2{"Admin Activity, System Event, or Access Transparency?"}
    L2 -->|Yes| L3["_Required Bucket (400 days fixed, free, non-deletable)"]
    L2 -->|No| L4{"Drop noisy logs to cut billing?"}
    L4 -->|Yes| L5["Exclusion Filter on _Default Sink (e.g., noisy Policy Denied)"]
    L4 -->|No| L6{"Primary storage, SQL, or export goal?"}
    L6 -->|Standard retention or CMEK| L7["_Default (30d default) or Custom Bucket (1-3,650d, regional, CMEK, lock)"]
    L6 -->|SQL join with BigQuery no copy| L8["Upgrade Bucket to Log Analytics + Linked BigQuery Dataset"]
    L6 -->|Exported BI tables| L9["Log Router Sink to BigQuery (writerIdentity: bigquery.dataEditor)"]
    L6 -->|Cheap long-term archive| L10["Log Router Sink to Cloud Storage (writerIdentity: storage.objectCreator)"]
    L6 -->|Real-time SIEM or Splunk| L11["Log Router Sink to Pub/Sub to Dataflow to SIEM (pubsub.publisher)"]
    L7 --> L12{"Collecting across an Org or Folder?"}
    L9 --> L12
    L10 --> L12
    L11 --> L12
    L12 -->|Yes| L13["Aggregated Sink with --include-children (optional --intercept-children)"]
    L12 -->|No| L14["Project-Level Log Router Sink"]
```

### Tree 3 — Performance & Network Diagnostics

```mermaid
flowchart TD
    D1["App is slow, throwing errors, or dropping traffic"] --> D2{"What is the primary symptom?"}
    D2 -->|Network traffic or drops| D3{"Subnet traffic sampling OR per-rule allow/deny?"}
    D3 -->|Subnet 5-tuple sampling| D4["VPC Flow Logs (per subnet, sampled, ingress logged after firewall)"]
    D3 -->|Per-rule TCP/UDP audit| D5["Firewall Rules Logging (explicit rules only, unsampled, no implied rules)"]
    D2 -->|Unhandled exceptions| D6["Error Reporting (groups and deduplicates recurring stack traces)"]
    D2 -->|Slow SQL or DB load| D7["Query Insights + Index Advisor (Cloud SQL, AlloyDB, Spanner)"]
    D2 -->|Slow HTTP or RPC requests| D8{"Latency across hops OR hot code inside one process?"}
    D8 -->|Across microservice hops| D9["Cloud Trace (distributed end-to-end request latency waterfalls)"]
    D8 -->|CPU or heap in one service| D10["Cloud Profiler (continuous low-overhead CPU and memory flame graphs)"]
```

### Tree 4 — Fleet Health, Incidents & Optimization

```mermaid
flowchart TD
    H1["Need fleet visibility, outage status, or optimization"] --> H2{"What operational question?"}
    H2 -->|GCP outage hitting our projects| H3["Personalized Service Health (project-scoped GCP incidents, maintenance, alerts)"]
    H2 -->|DB fleet health, backups, NIST 800-53| H4["Database Center (AI-assisted multi-engine DB dashboard across projects)"]
    H2 -->|Unified App Hub app ops home| H5["Cloud Hub (active events, alerts, deployments, quotas, optimization)"]
    H2 -->|Idle VMs, rightsizing, excess IAM| H6["Active Assist Recommenders (cost, performance, unattended projects, IAM)"]
    H2 -->|Resource or IAM inventory history| H7["Cloud Asset Inventory + Gemini Cloud Assist (35-day history, exports, feeds)"]
```

---

## 2. Side-by-Side Comparison Tables

### 2.1 Monitoring, Agents & Multi-Project Scoping

| Feature / Tool | What It Collects or Does | Key Scope / Limit / Retention | IAM & Exam Notes |
| --- | --- | --- | --- |
| **Default GCE Hypervisor Metrics** | CPU utilization, disk I/O throughput/IOPS, network bytes/packets | Out of the box; zero agent required | Does **not** collect guest OS memory, filesystem disk space, processes, or VM log files |
| **Ops Agent** | Unified VM agent (Fluent Bit for logs + OpenTelemetry for metrics): guest OS memory, disk space, processes, third-party app logs/metrics, local OTLP/Prometheus | Installed per GCE VM (or via VM Manager OS Policy) | Replaces deprecated `stackdriver-agent` and `google-fluentd`; VM SA needs **`roles/monitoring.metricWriter`** + **`roles/logging.logWriter`** |
| **Managed Service for Prometheus (GMP)** | Fully managed Prometheus-compatible scraping & **PromQL** / Grafana queries on Google's Monarch backend | **24-month** retention; GKE, VMs, Cloud Run, hybrid/multi-cloud | Choose when prompt cites Prometheus endpoints, PromQL alerts, or Grafana at container/GKE scale |
| **Custom Metrics** | App-emitted business/SLO metrics (OpenTelemetry / Cloud Monitoring API) or **log-based metrics** | Standard Cloud Monitoring time-series | Pick app-emitted for direct instrumentation; pick log-based counter/distribution when data is already in logs |
| **Metrics Scope** | Central *scoping project* views and alerts across multiple *monitored projects* at read time without duplicating data | Up to **375** projects recommended (**3,500** hard limit) | Required for unified multi-project dashboards and metric-based alerts |
| **Gemini Cloud Assist (Monitoring)** | AI-guided SRE **Investigations** correlating alerts, logs, metrics, traces, and configs into root-cause hypotheses; PromQL help | Triggered from alerts, Logs Explorer, or Console chat | Accelerates alert triage and remediation; does not replace underlying agents or metrics collection |

### 2.2 Log-Based Alerting Policies vs. Log-Based Metrics + Metric Alerts

| Dimension | Log-Based Alerting Policy | Log-Based Metric (Counter / Distribution) + Metric Alert |
| --- | --- | --- |
| **Fires on** | Every **individual** matching log entry | Aggregated **count, rate, or numeric distribution (e.g., p99)** over a time window |
| **Multi-project Metrics Scope?** | **No** (single-project only) | **Yes** (works across projects via a central Metrics Scope) |
| **Extract log payload text into alert?** | **Yes** (native label/payload extraction) | Limited to metric labels (not arbitrary log bodies) |
| **Exam trigger** | *"Alert immediately with user details whenever a single security/break-glass log appears"* | *"Alert if error X occurs more than 15 times in 5 minutes"* or *"p99 latency from logs across 8 projects"* |

### 2.3 Cloud Audit Logs & Network Logs

#### Cloud Audit Logs (All Immutable)

| Audit Log Type | What It Records | On by Default? | Can Disable? | Bucket & Cost | Required Viewing Role |
| --- | --- | --- | --- | --- | --- |
| **Admin Activity** | API calls modifying config/metadata (create VM, change IAM) | **Yes** | No | `_Required` (400d), **Free** | `roles/logging.viewer` |
| **System Event** | Google-initiated system actions (live migration, auto-expiry) | **Yes** | No | `_Required` (400d), **Free** | `roles/logging.viewer` |
| **Data Access** | `ADMIN_READ`, `DATA_READ`, `DATA_WRITE` (read objects, query data) | **No (opt-in)** — **EXCEPT BigQuery (always ON)** | Yes (except BigQuery) | `_Default` (30d), **Billed** (watch volume!) | **`roles/logging.privateLogViewer`** (`logging.viewer` fails!) |
| **Policy Denied** | Access denied by IAM, Org Policy, or VPC Service Controls | **Yes** | No (drop via Log Router exclusion filter) | `_Default` (30d), **Billed** | `roles/logging.viewer` |

#### Network Logs: VPC Flow Logs vs. Firewall Rules Logging

| Dimension | VPC Flow Logs | Firewall Rules Logging |
| --- | --- | --- |
| **Enablement scope** | Per **VPC subnet** | Per **explicit** VPC firewall rule or Cloud NGFW policy rule |
| **Sampling** | **Sampled** (configurable rate & aggregation interval); 5-tuple IP flows | **Unsampled**, connection-based metadata |
| **Protocols** | IP traffic flows (TCP, UDP, ICMP, ESP, GRE) | **TCP and UDP only** |
| **Implied rules supported?** | N/A (subnet-level) | **No** — cannot log implied deny ingress or implied allow egress (add an explicit low-priority rule, e.g., priority `65534`) |
| **Firewall evaluation timing** | **Egress:** sampled *before* egress firewalls (denied egress can appear). **Ingress:** sampled *after* ingress firewalls (**denied ingress never appears**). | Records every TCP/UDP match on that explicit allow or deny rule |

### 2.4 Log Buckets & Log Router Sinks

#### Log Buckets

| Bucket | Default Contents | Default Retention | Configurable Range | Billing & Special Rules |
| --- | --- | --- | --- | --- |
| **`_Required`** | Admin Activity, System Event, Access Transparency | **400 days** | **No** (fixed, non-deletable) | **Free** ingestion & storage; cannot route custom logs into `_Required` |
| **`_Default`** | All other non-excluded project logs (app, Data Access, Policy Denied, VPC/Firewall) | **30 days** | **1–3,650 days** | Standard billing; `_Default` sink supports exclusion filters |
| **Custom Bucket** | Logs routed by custom Log Router sinks | **30 days** | **1–3,650 days** | Supports regional residency, **CMEK**, locked retention, and Log Analytics (org/folder buckets cannot extend retention — route to a project bucket) |

#### Log Destinations & Analytics

| Destination / Pattern | Best Use Case | Duplicates Log Storage? | Required Sink `writerIdentity` Role (Cross-Project / External) |
| --- | --- | --- | --- |
| **Log Analytics + Linked BigQuery Dataset** | Run SQL on logs **and join with BigQuery business tables** in place | **No** (read-only linked view over the log bucket) | None for link; upgrade bucket with `--enable-analytics` |
| **Log Router Sink -> BigQuery** | Export logs into mutable/partitioned BigQuery tables for BI pipelines | **Yes** | `roles/bigquery.dataEditor` on destination dataset/project |
| **Log Router Sink -> Cloud Storage** | Lowest-cost multi-year archival / compliance retention (Coldline/Archive) | **Yes** | `roles/storage.objectCreator` on destination bucket |
| **Log Router Sink -> Pub/Sub** | Real-time streaming to Dataflow or third-party/on-prem SIEM (Splunk, QRadar, Datadog) | Streaming bus | `roles/pubsub.publisher` on destination topic |
| **Log Router Sink -> Central Log Bucket** | Consolidate org/folder logs (`--include-children`, optional `--intercept-children`) into one central project bucket | Single central copy if intercepted | `roles/logging.bucketWriter` on destination project |

### 2.5 Diagnostics, Health & Fleet Governance Tools

| Tool | Primary Question Answered | Scope & Core Capability |
| --- | --- | --- |
| **Cloud Trace** | *Which microservice or downstream RPC/DB hop makes this request slow?* | Distributed request latency waterfalls across services (OpenTelemetry; auto-captures on Cloud Run / App Engine) |
| **Cloud Profiler** | *Which function/line inside this process burns CPU or leaks heap memory?* | Continuous, low-overhead production CPU, heap, allocation, and wall-time flame graphs |
| **Error Reporting** | *What recurring unhandled exceptions/crashes are hitting production?* | Aggregates, deduplicates, and counts application stack traces with new-error alerts |
| **Query Insights & Index Advisor** | *Which SQL queries overload the DB and what indexes are missing?* | Top queries, wait events, execution plans, Sqlcommenter app-route attribution, and `CREATE INDEX` recommendations on **Cloud SQL, AlloyDB, and Spanner** |
| **Database Center** | *Is our multi-engine DB fleet healthy, backed up, and NIST 800-53 compliant?* | AI-assisted cross-project DB fleet dashboard (Cloud SQL, AlloyDB, Spanner, Bigtable, Firestore, Memorystore) covering availability, data protection, security, cost, compliance |
| **Cloud Hub (+ App Hub)** | *What is the full operational state of our business application right now?* | App-centric ops home uniting active Personalized Service Health events, Monitoring alerts, deployments, quotas, SCC security, support cases, and Active Assist |
| **Personalized Service Health** | *Is a Google Cloud outage or maintenance affecting OUR projects/regions?* | Project/org-scoped GCP infrastructure incident feed with API and Cloud Monitoring alert hooks (replaces manual status-page checks) |
| **Active Assist / Recommenders** | *Where are idle resources, over-sized VMs, unattended projects, or excess IAM roles?* | ML/heuristic recommendations across cost (Idle VM, VM Rightsizing, CUD, Unattended Project) and security (**IAM Recommender** ~90-day usage analysis) |
| **Cloud Asset Inventory** | *What resources or IAM bindings exist now—or existed within the last 35 days?* | Global org/folder/project metadata inventory; **35-day rolling history**; BigQuery/GCS exports; Pub/Sub real-time feeds; `analyze-move`; **Gemini Cloud Assist** natural-language queries |

---

## 3. Exam Trigger Word -> Instant Answer

| Exam Trigger Phrase | Instant Answer |
| --- | --- |
| *"GCE VM memory usage or disk space missing in Cloud Monitoring"* | Install **Ops Agent** (VM SA: `roles/monitoring.metricWriter` + `roles/logging.logWriter`) |
| *"Monitor/alert across 50+ projects centrally without copying metrics"* | Central **Metrics Scope** (scoping project; up to 375 recommended / 3,500 hard limit) |
| *"Scrape `/metrics` on GKE with PromQL / Grafana + 2-year retention"* | **Managed Service for Prometheus (GMP)** (24-month retention) |
| *"Alert immediately with log payload on a single matching log entry"* | **Log-based alerting policy** (single project only) |
| *"Alert when error occurs > N times in M minutes" / "p99 from logs across projects"* | **Log-based counter/distribution metric** + **metric-based alerting policy** (in Metrics Scope) |
| *"SQL join Cloud Logging with BigQuery business tables without duplicating storage"* | Upgrade bucket to **Log Analytics** (`--enable-analytics`) + **linked BigQuery dataset** |
| *"Cheapest 7-year archival of logs"* | **Log Router sink -> Cloud Storage** (Archive/Coldline lifecycle) |
| *"Stream logs in real time to on-prem Splunk / third-party SIEM"* | **Log Router sink -> Pub/Sub -> Dataflow -> SIEM** (use `--include-children` for org/folder) |
| *"Sink created cleanly but zero logs arrive in destination project"* | Grant the sink's **`writerIdentity`** the destination IAM writer role |
| *"Auditor with `roles/logging.viewer` cannot see Data Access audit logs"* | Grant **`roles/logging.privateLogViewer`** (and enable Data Access — opt-in except BigQuery) |
| *"Unexpected billing from Policy Denied logs in `_Default`"* | Cannot disable Policy Denied; add a **Log Router exclusion filter** on the `_Default` sink |
| *"Log blocked inbound TCP connections dropped by default VPC deny"* | Add an **explicit low-priority deny ingress rule** (e.g., `65534`) with **Firewall Rules Logging** |
| *"Sample subnet east-west traffic volumes / 5-tuple flows"* | **VPC Flow Logs** (enabled per subnet) |
| *"Which microservice or RPC hop is causing high request latency?"* | **Cloud Trace** |
| *"Continuous low-overhead CPU/heap flame graphs inside one service"* | **Cloud Profiler** |
| *"Group and alert on deduplicated application stack traces"* | **Error Reporting** |
| *"Slow SQL queries, wait events, and missing index DDL on Cloud SQL/AlloyDB/Spanner"* | **Query Insights & Index Advisor** |
| *"Multi-engine DB fleet health, backup gaps, and NIST 800-53 compliance across projects"* | **Database Center** (with Gemini) |
| *"Single app-centric ops console for App Hub apps (alerts, events, deployments, optimization)"* | **Cloud Hub** |
| *"Check if a GCP regional outage/maintenance impacts YOUR projects + alert on it"* | **Personalized Service Health** |
| *"Identify idle VMs, rightsize machines, find unattended projects, or trim excess `roles/editor`"* | **Active Assist / Recommenders** (Idle VM, Rightsizing, Unattended Project, IAM Recommender) |
| *"Which VMs or IAM bindings existed 25 days ago across the org?" / natural-language inventory* | **Cloud Asset Inventory** (35-day rolling history; export to BQ/GCS for >35d) + **Gemini Cloud Assist** |

---

## 4. "Don't Confuse These" — High-Yield Trap Contrasts

1. **Hypervisor Metrics vs. Ops Agent (and legacy agents):** Default GCE metrics stop at the hypervisor (CPU, disk I/O, network). Guest OS memory, filesystem utilization, and app log files require the **Ops Agent**—never pick deprecated `stackdriver-agent` or `google-fluentd`, and always verify the VM service account holds `roles/monitoring.metricWriter` and `roles/logging.logWriter`.
2. **Log-Based Alert vs. Log-Based Counter/Distribution Metric:** A **log-based alert** fires per matching entry, carries payload text, and is **single-project only**—it cannot count occurrences over a window or span a Metrics Scope. Any *"more than N times in M minutes"*, *"p99 from log fields"*, or *"across multiple projects"* requirement demands a **log-based metric + metric-based alerting policy**.
3. **Database Center vs. Cloud Hub:** **Database Center** is purpose-built for **multi-engine database fleet governance** across projects (health, backup/PITR gaps, **NIST 800-53** compliance, Gemini DB queries). **Cloud Hub** is the broader **App Hub application-centric operations console** uniting Monitoring alerts, Personalized Service Health events, deployments, quotas, and Active Assist for full application stacks.
4. **Cloud Trace vs. Cloud Profiler vs. Error Reporting vs. VPC Flow Logs:**
   - **Cloud Trace** = distributed **request latency across service/DB hops**.
   - **Cloud Profiler** = **in-process CPU/heap flame graphs** inside a single service's code.
   - **Error Reporting** = grouped **unhandled exceptions/stack traces**.
   - **VPC Flow Logs** = **subnet-level sampled network packet flows** (no RPC or code visibility).
5. **Query Insights & Index Advisor vs. Managed Service for Prometheus:** Slow SQL execution plans, lock waits, and missing `CREATE INDEX` recommendations on Cloud SQL/AlloyDB/Spanner belong to **Query Insights & Index Advisor**—not Managed Service for Prometheus (which scrapes time-series/PromQL metrics).
6. **Data Access Audit Logs vs. Admin Activity & Policy Denied:**
   - **Data Access** is **opt-in** (*except BigQuery, always ON*), billed in `_Default`, and requires **`roles/logging.privateLogViewer`** (`roles/logging.viewer` hides it!).
   - **Admin Activity & System Event** are always ON, free, immutable for 400 days in **`_Required`**, readable with `roles/logging.viewer`.
   - **Policy Denied** is always ON (cannot disable—filter with an exclusion filter), stored in **`_Default` (billed, not `_Required`)**, readable with `roles/logging.viewer`.
7. **Log Analytics + Linked BigQuery Dataset vs. BigQuery Log Router Sink:** Need to run SQL joins between logs and BigQuery business tables **without paying for duplicate exported storage**? Upgrade the log bucket for **Log Analytics** and create a **linked BigQuery dataset** (read-only view). Use a **BigQuery sink** only when you explicitly need exported mutable tables in BigQuery.
8. **VPC Flow Logs vs. Firewall Rules Logging (Blocked-Ingress Blind Spot):** Neither tool logs Google's implied deny ingress rule out of the box. **VPC Flow Logs** sample ingress *after* ingress firewall evaluation (so dropped inbound packets never appear, even at `1.0` sampling; egress is sampled *before* egress firewalls). **Firewall Rules Logging** is unsampled and TCP/UDP-only, but only works on **explicit** rules—create an explicit low-priority deny rule (e.g., `65534`) with logging enabled.
9. **Personalized Service Health vs. Cloud Hub:** **Personalized Service Health** answers *"Is Google Cloud having an incident or maintenance affecting my projects/regions?"* and triggers alerts/API feeds. **Cloud Hub** embeds Personalized Service Health events alongside your own Cloud Monitoring alerts, deployments, and Active Assist optimizations scoped by **App Hub**.
10. **Cloud Asset Inventory vs. Cloud Audit Logs vs. Active Assist:** **Cloud Asset Inventory** provides **point-in-time & 35-day rolling state snapshots** of resources/IAM across the org (export to BQ/GCS for longer retention; **not** strongly consistent for live control-plane authorization checks). **Cloud Audit Logs** record the immutable API event trail (*who called what*). **Active Assist** generates ML optimization and IAM least-privilege recommendations.
11. **Log Sink Creation vs. `writerIdentity` IAM:** Creating a cross-project or external Log Router sink automatically creates a sink service account (`writerIdentity`) **with zero destination permissions**. Until you grant it `roles/bigquery.dataEditor`, `roles/storage.objectCreator`, `roles/pubsub.publisher`, or `roles/logging.bucketWriter` on the target, routed logs are silently dropped.

---

## 5. High-Signal CLI Patterns

```bash
# --- Cloud Logging ---
# Read filtered logs (newest first; default --freshness=1d)
gcloud logging read 'resource.type="gce_instance" AND severity>=ERROR' --limit=20 --format=json

# Extend _Default retention (1-3,650d) and enable Log Analytics (SQL)
gcloud logging buckets update _Default --location=global --retention-days=90 --enable-analytics

# Expose analytics-enabled log bucket to BigQuery without duplicating storage
gcloud logging links create my_bq_link --bucket=_Default --location=global

# Org/folder aggregated sink (--include-children; then grant writerIdentity IAM on destination!)
gcloud logging sinks create org-audit-bq \
  bigquery.googleapis.com/projects/DEST_PROJ/datasets/audit_logs \
  --organization=ORG_ID --include-children \
  --log-filter='logName:"cloudaudit.googleapis.com"'

# Create a log-based counter metric (for threshold/rate or cross-project alerting)
gcloud logging metrics create http_500_count \
  --description="Count HTTP 500 responses" \
  --log-filter='httpRequest.status=500'

# --- Cloud Monitoring ---
# Create notification channel (beta track) and metric-based alerting policy
gcloud beta monitoring channels create \
  --display-name="On-Call Email" --type=email \
  --channel-labels=email_address=ops@example.com

gcloud monitoring policies create \
  --display-name="High VM CPU" --condition-display-name="CPU > 80%" \
  --condition-filter='resource.type="gce_instance" AND metric.type="compute.googleapis.com/instance/cpu/utilization"' \
  --duration=60s --if='> 0.8' \
  --notification-channels="projects/PROJECT_ID/notificationChannels/CHANNEL_ID"

# --- Cloud Asset Inventory & Active Assist ---
# Search live resources and IAM bindings across an Organization
gcloud asset search-all-resources --scope=organizations/ORG_ID \
  --asset-types="compute.googleapis.com/Instance" --query="state=RUNNING"

gcloud asset search-all-iam-policies --scope=organizations/ORG_ID \
  --query="policy:roles/owner"

# Export asset snapshot (within 35-day history) to BigQuery for long-term retention
gcloud asset export --organization=ORG_ID --content-type=resource \
  --bigquery-table="projects/AUDIT_PROJ/datasets/cai_ds/tables/assets"

# List Active Assist recommendations (e.g., IAM Recommender ~90-day usage analysis)
gcloud recommender recommendations list \
  --project=PROJECT_ID --location=global \
  --recommender=google.iam.policy.Recommender
```
