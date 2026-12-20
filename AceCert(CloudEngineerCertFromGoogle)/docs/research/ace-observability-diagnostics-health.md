---
question: "For Google Cloud ACE Section 3.4 (Monitoring, Logging, Diagnostics, Health & Optimization), how do Cloud Monitoring, Cloud Logging, diagnostics tools, and Personalized Service Health / Cloud Hub / Active Assist work together in practice?"
researched: 2026-12-19
reconciled: 2026-12-19
confidence: confident
versions:
  - ACE-Exam-Guide.md: local workspace revision (Section 3.4)
  - Google Cloud Documentation (docs.cloud.google.com): Cloud Monitoring, Cloud Logging, VPC, Cloud NGFW, Trace, Profiler, Cloud SQL, AlloyDB, Spanner, Service Health, Cloud Hub, App Hub, Recommender, Gemini Cloud Assist (verified 2026-12-19)
  - Google Cloud CLI Reference (docs.cloud.google.com/sdk/gcloud/reference): logging, monitoring, beta monitoring channels, recommender (verified 2026-12-19)
---

# For Google Cloud ACE Section 3.4 (Monitoring, Logging, Diagnostics, Health & Optimization), how do Cloud Monitoring, Cloud Logging, diagnostics tools, and Personalized Service Health / Cloud Hub / Active Assist work together in practice?

## Answer

In practice, these four pillars form an end-to-end operational loop mapped onto **App Hub** applications inside **Cloud Hub** — [T1] [ACE-Exam-Guide.md](file:///Users/isaacsimms/Desktop/repos/LabAndLearn/AceCert(CloudEngineerCertFromGoogle)/ACE-Exam-Guide.md#L106-L110); [T2] [Cloud Hub overview](https://docs.cloud.google.com/hub/docs/overview).

- **Cloud Monitoring** and **Personalized Service Health** detect *what* is wrong (an application metric/log breach vs. a Google Cloud infrastructure outage).
- **Cloud Logging** captures the immutable audit, network, and application event trail for *who/what happened*.
- **Diagnostics** (Trace, Profiler, Query Insights, Index Advisor) isolate *why* latency, CPU/memory, or SQL queries are slow.
- **Active Assist** feeds continuous cost, sizing, and least-privilege IAM optimizations back into operations.

**Gemini Cloud Assist** sits across the stack to correlate metrics, logs, and traces into automated root-cause investigations — [T2] [Gemini Cloud Assist overview](https://docs.cloud.google.com/cloud-assist/overview).

## Findings

### How the Four Pillars Connect in an Incident

1. **Detect & Triage:** **Cloud Hub** shows an active **Cloud Monitoring** alert alongside **Personalized Service Health** (ruling in or out a Google Cloud outage) scoped to an **App Hub** application — [T2] [Cloud Hub overview](https://docs.cloud.google.com/hub/docs/overview); [T2] [Personalized Service Health overview](https://docs.cloud.google.com/service-health/docs/overview).
2. **Investigate Events:** **Logs Explorer** / **Log Analytics** inspects app errors, **Cloud Audit Logs**, **VPC Flow Logs**, and **Firewall Rules Logging** — or **Gemini Cloud Assist Investigations** correlates logs, metrics, and configs automatically — [T2] [Analyze logs](https://docs.cloud.google.com/logging/docs/log-analytics); [T2] [Gemini Cloud Assist overview](https://docs.cloud.google.com/cloud-assist/overview).
3. **Pinpoint Root Cause:** **Cloud Trace** identifies the slow microservice or DB hop; from there, **Cloud Profiler** locates hot CPU/heap code paths, or **Query Insights** and **Index Advisor** identify the slow SQL query and missing index — [T2] [Cloud Trace overview](https://docs.cloud.google.com/trace/docs/overview); [T2] [Cloud Profiler overview](https://docs.cloud.google.com/profiler/docs/about-profiler); [T2] [Cloud SQL Query Insights](https://docs.cloud.google.com/sql/docs/postgres/using-query-insights).
4. **Optimize Continuously:** **Active Assist Recommenders** surface idle VMs, rightsizing, and over-privileged IAM roles in **Cloud Hub** and Recommendation Hub — [T2] [What is Active Assist](https://docs.cloud.google.com/recommender/docs/whatis-activeassist).

---

### 1. Cloud Monitoring

- **Metrics Scopes (multi-project monitoring):** Every project has its own metrics scope by default; adding other *monitored projects* to a central *scoping project* lets SREs chart and alert across projects at read time without duplicating metrics — [T2] [Metrics scopes overview](https://docs.cloud.google.com/monitoring/settings). Officially supports up to **375 projects** per metrics scope (hard limit **3,500**, with potential query performance degradation) — [T2] [Cloud Monitoring quotas](https://docs.cloud.google.com/monitoring/quotas).
- **Ops Agent (replaces legacy agents):** Unified VM telemetry agent (Fluent Bit for logs + OpenTelemetry for metrics) replacing the legacy Monitoring and Logging agents — [T2] [Ops Agent overview](https://docs.cloud.google.com/monitoring/agent/ops-agent). Out of the box, GCE hypervisor metrics cover CPU, disk I/O, and network, **not** OS-level memory utilization, disk space usage, processes, or third-party app logs/metrics. Install **Ops Agent** to collect those and to scrape local Prometheus/OTLP metrics — [T2] [Ops Agent overview](https://docs.cloud.google.com/monitoring/agent/ops-agent).
- **Custom Metrics:** Created either directly from applications (via Cloud Monitoring API, OpenTelemetry, or Ops Agent) or derived from Cloud Logging via **log-based metrics** (counter or distribution metrics) — [T2] [Log-based metrics overview](https://docs.cloud.google.com/logging/docs/logs-based-metrics).
- **Alerting Policies (Metric-Based vs. Log-Based):**
  - *Metric-based alerting policies* evaluate time-series metrics (built-in, Ops Agent, custom, PromQL, or **log-based metrics**) against thresholds/rates over a window and respect the project's **metrics scope** — [T2] [gcloud monitoring policies create](https://docs.cloud.google.com/sdk/gcloud/reference/monitoring/policies/create).
  - *Log-based alerting policies* fire directly on individual matching log entries without an intermediate metric and can extract log payload fields into notifications. They do **not** compute counts or rates (use a log-based metric for counts) and are scoped to a single project rather than a metrics scope — [T2] [Configure log-based alerting policies](https://docs.cloud.google.com/logging/docs/alerting/log-based-alerts).
- **Managed Service for Prometheus (GMP):** Fully managed Prometheus-compatible monitoring built on Google's **Monarch** backend; supports **PromQL** (and Grafana), retains data for **24 months**, and monitors GKE, VMs, Cloud Run, and hybrid/multi-cloud via managed or self-deployed collection — [T2] [Managed Service for Prometheus](https://docs.cloud.google.com/stackdriver/docs/managed-prometheus).
- **Gemini Cloud Assist for Cloud Monitoring:** Acts as an AI-guided SRE via **Investigations** (launched from Monitoring alerts, Logs Explorer, or chat) to correlate logs, metrics, traces, and configs into root-cause hypotheses and remediation steps. It also supports alert-triggered investigations and PromQL/query assistance — [T2] [Gemini Cloud Assist overview](https://docs.cloud.google.com/cloud-assist/overview).

---

### 2. Cloud Logging

#### Log Buckets, Retention & Log Analytics

| Bucket | What Lands Here | Default Retention | Configurable? | Notes |
| --- | --- | --- | --- | --- |
| `_Required` | Admin Activity, System Event, Access Transparency | **400 days** | No (fixed, non-deletable) | Free ingestion & storage — [T2] [Configure log buckets](https://docs.cloud.google.com/logging/docs/buckets) |
| `_Default` | All other non-excluded project logs (app logs, Data Access, Policy Denied, VPC/Firewall) | **30 days** | **1–3,650 days** | Standard storage billing; sink can be edited/excluded — [T2] [Configure log buckets](https://docs.cloud.google.com/logging/docs/buckets) |
| Custom bucket | Logs routed by custom Log Router sinks | **30 days** | **1–3,650 days** | Can be regional, CMEK-encrypted, or locked; org/folder buckets cannot extend retention (route to a project bucket instead) — [T2] [Configure log buckets](https://docs.cloud.google.com/logging/docs/buckets) |

- **Logs Explorer:** Interactive search and filtering using Logging Query Language (e.g., `resource.type="gce_instance" AND severity>=ERROR` or `protoPayload.serviceName="bigquery.googleapis.com"`).
- **Log Analytics (also branded Observability Analytics in docs) & Linked Datasets:** Upgrading a log bucket (`--enable-analytics`) lets you run standard **SQL** (including pipe syntax) directly on log data. Creating a **linked BigQuery dataset** exposes the log bucket to BigQuery as a **read-only dataset** so you can join logs with business tables **without** exporting/duplicating data via a sink — [T2] [Analyze logs](https://docs.cloud.google.com/logging/docs/log-analytics).

#### Log Router & Sinks

- **How it works:** The **Log Router** evaluates every incoming log against inclusion and **exclusion filters** on sinks before storage — [T2] [Route log entries](https://docs.cloud.google.com/logging/docs/routing/overview).
- **Supported destinations** — [T2] [Route log entries](https://docs.cloud.google.com/logging/docs/routing/overview):
  - **Cloud Logging log buckets** (same project or a central project).
  - **Cloud Storage** (cheap archival).
  - **BigQuery** (exported tables).
  - **Pub/Sub** (real-time streaming to Dataflow or third-party SIEMs like **Splunk**/Datadog; Google's reference pattern for Splunk/on-prem is `Log Router sink → Pub/Sub → Dataflow → Splunk`) — [T2] [Stream logs to Splunk](https://docs.cloud.google.com/architecture/stream-logs-from-google-cloud-to-splunk).
  - **Org/folder aggregated sinks:** Cloud Storage and other sinks can be created at the org or folder level using `--include-children` (and optional `--intercept-children`).
- **Writer identity:** Each sink has a service account (`writerIdentity`); for cross-project or external destinations, you must grant it destination IAM permissions (e.g., `roles/storage.objectCreator`, `roles/bigquery.dataEditor`, `roles/pubsub.publisher`, `roles/logging.bucketWriter`) — [T2] [gcloud logging sinks create](https://docs.cloud.google.com/sdk/gcloud/reference/logging/sinks/create).

#### Cloud Audit Logs (All Immutable)

| Audit Log Type | Captures | On by Default? | Can Disable? | Bucket / Cost / Viewing Role |
| --- | --- | --- | --- | --- |
| **Admin Activity** | User API calls modifying config/metadata (create VM, edit IAM) | **Yes** | No | `_Required` (400d), free; viewable with `roles/logging.viewer` — [T2] [Cloud Audit Logs](https://docs.cloud.google.com/logging/docs/audit) |
| **System Event** | Google-initiated system actions (e.g., live migration, auto-expiration) | **Yes** | No | `_Required` (400d), free; viewable with `roles/logging.viewer` — [T2] [Cloud Audit Logs](https://docs.cloud.google.com/logging/docs/audit) |
| **Data Access** | `ADMIN_READ`, `DATA_READ`, `DATA_WRITE` (reading objects, querying data) | **No (opt-in)** — **except BigQuery (always ON)** | Yes (except BigQuery) | `_Default` (30d), billed; requires **`roles/logging.privateLogViewer`** (not just `roles/logging.viewer`!) — [T2] [Cloud Audit Logs](https://docs.cloud.google.com/logging/docs/audit) |
| **Policy Denied** | Access blocked by IAM, Org Policy, or VPC Service Controls | **Yes** | No (use exclusion filter to drop) | `_Default` (30d), billed; viewable with `roles/logging.viewer` — [T2] [Cloud Audit Logs](https://docs.cloud.google.com/logging/docs/audit) |

#### Network Logs: VPC Flow Logs vs. Firewall Rules Logging

- **VPC Flow Logs:** Enabled **per subnet**; **samples** VM network packets aggregated into 5-tuple IP flows (configurable sampling rate, aggregation interval, and metadata) — [T2] [VPC Flow Logs](https://docs.cloud.google.com/vpc/docs/flow-logs). **Critical firewall interaction:** Egress packets are sampled *before* egress firewall rules (denied egress can still appear); ingress packets are sampled *after* ingress firewall rules (denied ingress does **not** appear) — [T2] [VPC Flow Logs](https://docs.cloud.google.com/vpc/docs/flow-logs).
- **Firewall Rules Logging:** Enabled **per explicit VPC firewall rule or Cloud NGFW policy rule**. Logging is **connection-based and unsampled**, records **TCP and UDP only**, and **does NOT support implied deny ingress or implied allow egress rules** (create an explicit low-priority rule if you need to log denied traffic) — [T2] [Firewall policy rules logging](https://docs.cloud.google.com/firewall/docs/firewall-policy-rules-logging-overview).

---

### 3. Diagnostics

| Tool | What It Diagnoses | How You Use It in Practice |
| --- | --- | --- |
| **Cloud Trace** | Distributed request **latency** across microservices & RPC/DB hops | Spot *which service or downstream call* makes a request slow (supports OpenTelemetry; auto-captures on App Engine/Cloud Run) — [T2] [Cloud Trace overview](https://docs.cloud.google.com/trace/docs/overview) |
| **Cloud Profiler** | Production **CPU, heap/memory, allocation, wall-time** hotspots | Continuous, low-overhead flame graphs pinpointing *which function/line of code* consumes CPU or memory — [T2] [Cloud Profiler overview](https://docs.cloud.google.com/profiler/docs/about-profiler) |
| **Query Insights** | Database query performance & load (**Cloud SQL**, **AlloyDB**, **Spanner**) | Identify top queries by load, wait events, execution plans, and link queries to app routes via **Sqlcommenter** — [T2] [Cloud SQL Query Insights](https://docs.cloud.google.com/sql/docs/postgres/using-query-insights); [T2] [Spanner Query Statistics](https://docs.cloud.google.com/spanner/docs/introspection/query-statistics) |
| **Index Advisor** | Missing or suboptimal database indexes (**Cloud SQL**, **AlloyDB**, **Spanner**) | Analyzes regular query workload to recommend `CREATE INDEX` / `ALTER INDEX` statements (including ScaNN vector indexes in AlloyDB; GoogleSQL & PostgreSQL dialects in Spanner) — [T2] [Cloud SQL Index Advisor](https://docs.cloud.google.com/sql/docs/postgres/use-index-advisor); [T2] [AlloyDB Index Advisor](https://docs.cloud.google.com/alloydb/docs/use-index-advisor-with-query-insights); [T2] [Spanner Index Advisor](https://docs.cloud.google.com/spanner/docs/index-advisor) |

---

### 4. Health & Optimization

- **Personalized Service Health:** Filters Google Cloud outages, degradations, and planned maintenance to only events affecting **your** projects/organization, with Cloud Monitoring alert integration and Service Health API access (replaces manually checking the public status page) — [T2] [Personalized Service Health overview](https://docs.cloud.google.com/service-health/docs/overview).
- **App Hub + Cloud Hub:**
  - **App Hub** groups resources across projects into logical **applications** with owner, environment, and criticality metadata — [T2] [App Hub overview](https://docs.cloud.google.com/app-hub/docs/overview).
  - **Cloud Hub** is the single application-centric operations console unifying **active events** (Personalized Service Health incidents & maintenance), **health** (Cloud Monitoring alerts/metrics), deployments, quotas/capacity, security posture (Security Command Center), support cases, and optimization — [T2] [Cloud Hub overview](https://docs.cloud.google.com/hub/docs/overview).
- **Active Assist & Recommenders:** Portfolio of ML/heuristic **Recommenders** surfacing actionable fixes in Recommendation Hub, Cloud Hub, API/CLI, and BigQuery exports — [T2] [What is Active Assist](https://docs.cloud.google.com/recommender/docs/whatis-activeassist):
  - *Cost / Performance:* **Idle VM Recommender** (`google.compute.instance.IdleResourceRecommender`), **VM Machine Type Rightsizing**, Committed Use Discount (CUD) recommender.
  - *Security:* **IAM Recommender** (`google.iam.policy.Recommender`) analyzes ~90 days of permission usage to enforce least privilege by removing excess roles.

---

### 5. Exact Inline `gcloud` Commands

All syntax verified against the official Google Cloud CLI Reference — [T2] [gcloud logging](https://docs.cloud.google.com/sdk/gcloud/reference/logging/read); [T2] [gcloud monitoring](https://docs.cloud.google.com/sdk/gcloud/reference/monitoring/policies/create); [T2] [gcloud recommender](https://docs.cloud.google.com/sdk/gcloud/reference/recommender/recommendations/list):

- **Read filtered logs (newest first, default `--freshness=1d`):**
  `gcloud logging read 'resource.type="gce_instance" AND severity>=ERROR' --limit=20 --format=json`
- **Update `_Default` bucket retention & enable Log Analytics:**
  `gcloud logging buckets update _Default --location=global --retention-days=90 --enable-analytics`
- **Create a read-only linked BigQuery dataset on an analytics bucket:**
  `gcloud logging links create my_bq_link --bucket=_Default --location=global`
- **Create a Log Router sink (org/folder aggregated sink with `--include-children`):**
  `gcloud logging sinks create org-bq-sink bigquery.googleapis.com/projects/DEST_PROJ/datasets/audit_logs --organization=ORG_ID --include-children --log-filter='logName:"cloudaudit.googleapis.com"'`
  *(Destination prefixes: `storage.googleapis.com/BUCKET`, `bigquery.googleapis.com/projects/.../datasets/...`, `pubsub.googleapis.com/projects/.../topics/...`, `logging.googleapis.com/projects/.../locations/.../buckets/...`.)*
- **Create a log-based counter metric:**
  `gcloud logging metrics create http_500_count --description="Count 500 errors" --log-filter='httpRequest.status=500'`
- **Create a notification channel (`beta` track) and a metric alerting policy:**
  - Notification channel: `gcloud beta monitoring channels create --display-name="On-Call Email" --type=email --channel-labels=email_address=ops@example.com`
  - Metric alerting policy: `gcloud monitoring policies create --display-name="High VM CPU" --condition-display-name="CPU > 80%" --condition-filter='resource.type="gce_instance" AND metric.type="compute.googleapis.com/instance/cpu/utilization"' --duration=60s --if='> 0.8' --notification-channels="projects/PROJECT_ID/notificationChannels/CHANNEL_ID"` (corrected 2026-12-19: was `--if='val() > 0.8'`; source T2, gcloud monitoring policies create, https://docs.cloud.google.com/sdk/gcloud/reference/monitoring/policies/create)
- **List Active Assist recommendations (e.g., IAM Recommender):**
  `gcloud recommender recommendations list --project=PROJECT_ID --location=global --recommender=google.iam.policy.Recommender`

---

### 6. High-Yield ACE Exam Traps

- **VM Memory / Disk Space missing in Cloud Monitoring:** GCE default metrics do **not** include guest OS memory or disk utilization — install the **Ops Agent** (never pick the deprecated Stackdriver / legacy Monitoring or Logging agents) — [T2] [Ops Agent overview](https://docs.cloud.google.com/monitoring/agent/ops-agent).
- **Data Access Audit Logs:** Disabled by default **except BigQuery** (always on), and **`roles/logging.viewer` cannot read them** — you need **`roles/logging.privateLogViewer`** — [T2] [Cloud Audit Logs](https://docs.cloud.google.com/logging/docs/audit).
- **Policy Denied Audit Logs:** Enabled **by default** (cannot disable, only exclude via Log Router exclusion filter) and stored in **`_Default`** (billed, 30d), **not** `_Required` — [T2] [Cloud Audit Logs](https://docs.cloud.google.com/logging/docs/audit).
- **Log-based Alert vs. Log-based Metric:** Need an alert when a *specific error string appears once* (with log payload included)? Use a **log-based alert**. Need an alert when an error occurs *more than N times in 5 minutes* or *across multiple projects in a metrics scope*? Create a **log-based metric** + **metric-based alert** — [T2] [Configure log-based alerting policies](https://docs.cloud.google.com/logging/docs/alerting/log-based-alerts).
- **Query logs with SQL without duplicating storage:** Upgrade the log bucket for **Log Analytics** and create a **linked BigQuery dataset** instead of exporting copies via a BigQuery Log Router sink — [T2] [Analyze logs](https://docs.cloud.google.com/logging/docs/log-analytics).
- **Sink not delivering logs:** Almost always missing IAM permissions for the sink's **`writerIdentity`** service account on the destination — [T2] [Route log entries](https://docs.cloud.google.com/logging/docs/routing/overview).
- **Can't see blocked ingress in Firewall Logs or Flow Logs:** Firewall Rules Logging **cannot** log Google's implied deny ingress rule (add an explicit priority 65534 deny rule with logging enabled), and VPC Flow Logs sample ingress *after* firewall evaluation — [T2] [Firewall policy rules logging](https://docs.cloud.google.com/firewall/docs/firewall-policy-rules-logging-overview); [T2] [VPC Flow Logs](https://docs.cloud.google.com/vpc/docs/flow-logs).
- **Trace vs. Profiler:** Slow *request latency across services* = **Cloud Trace**; high *CPU or memory inside a specific service's code* = **Cloud Profiler** — [T2] [Cloud Trace overview](https://docs.cloud.google.com/trace/docs/overview); [T2] [Cloud Profiler overview](https://docs.cloud.google.com/profiler/docs/about-profiler).
- **Multi-project monitoring vs. multi-project logging:** Use a **Metrics Scope** (scoping project) for multi-project metrics/alerts, and an **org/folder aggregated sink (`--include-children`)** routing to a central project log bucket/BigQuery/Storage for multi-project logs — [T2] [Metrics scopes overview](https://docs.cloud.google.com/monitoring/settings); [T2] [Route log entries](https://docs.cloud.google.com/logging/docs/routing/overview).
- **Outage check vs. app-wide ops:** Checking whether *Google Cloud itself* is having an outage impacting your projects = **Personalized Service Health**; unified *application-centric* ops console pulling together Personalized Service Health events, Monitoring alerts, deployments, and Active Assist = **Cloud Hub** (backed by **App Hub**) — [T2] [Personalized Service Health overview](https://docs.cloud.google.com/service-health/docs/overview); [T2] [Cloud Hub overview](https://docs.cloud.google.com/hub/docs/overview).

## Recommendation

For ACE Section 3.4 study, anchor your mental model on **which tool answers which operational question** (the four-step incident flow above) and drill the **Audit Logs table**, **Log-based Alert vs. Metric**, **Ops Agent**, and **VPC/Firewall logging traps** rather than memorizing obscure CLI flags. The tradeoff: this prioritizes scenario discrimination (which drives most ACE questions) over exhaustive REST/flag memorization, which is easy to look up in production but rarely tested beyond core `gcloud logging` / `gcloud monitoring` verbs.

## Ruled out

- **Legacy Monitoring Agent (`stackdriver-agent`) & Legacy Logging Agent (`google-fluentd`):** Superseded by **Ops Agent** for Compute Engine VMs — [T2] [Ops Agent overview](https://docs.cloud.google.com/monitoring/agent/ops-agent).
- **Cloud Debugger & Error Reporting as standalone Section 3.4 focus:** Cloud Debugger was deprecated and is absent from the current exam guide; Section 3.4 explicitly centers diagnostics on Cloud Trace, Cloud Profiler, Query Insights, and Index Advisor — [T1] [ACE-Exam-Guide.md](file:///Users/isaacsimms/Desktop/repos/LabAndLearn/AceCert(CloudEngineerCertFromGoogle)/ACE-Exam-Guide.md#L106-L110).
- **Checked dead/moved doc paths (avoid re-checking):** `docs.cloud.google.com/cloud-hub/docs/overview` (404; live URL is `docs.cloud.google.com/hub/docs/overview`), `docs.cloud.google.com/sdk/gcloud/reference/monitoring/channels/create` (404; lives under `beta/monitoring/channels/create`), `docs.cloud.google.com/monitoring/alerts/using-log-based-alerts` (404; live URL is `docs.cloud.google.com/logging/docs/alerting/log-based-alerts`).

## Open questions

- **Console naming drift ("Log Analytics" vs. "Observability Analytics"):** Current docs at `/logging/docs/log-analytics` use *Observability Analytics*, while `ACE-Exam-Guide.md` and `gcloud logging buckets update --enable-analytics` still use *Log Analytics*. Expect either label to refer to the same SQL-on-log-buckets capability.
- **GA promotion of `gcloud monitoring channels`:** As of 2026-12-19, `gcloud beta monitoring channels create` is documented under `beta` (no GA reference page at `/monitoring/channels/create`), though exam questions typically test the concept or `gcloud monitoring policies`.
