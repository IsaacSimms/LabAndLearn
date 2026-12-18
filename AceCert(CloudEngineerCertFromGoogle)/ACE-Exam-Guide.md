# Google Cloud — Associate Cloud Engineer (ACE)

## At a Glance

| | Standard Exam | Renewal Exam | Renewal via Google Skills |
| --- | --- | --- | --- |
| **Format** | 50–60 MC / multi-select | 20 MC / multi-select | Designated courses / skill badges |
| **Length** | 2 hours | 1 hour | Complete in final year of active cert |
| **Cost** | $125 (+ tax) | $75 (+ tax) | — |
| **Validity** | 3 years | 3 years | 1 year |
| **Languages** | EN, JA, ES, PT | EN, JA | — |
| **Delivery** | Online-proctored or Pearson VUE | Online-proctored or Pearson VUE | Link CM Connect & Google Skills (same email) |

- **Prerequisites:** None (6+ months hands-on GCP recommended).
- **Expired cert / first time:** Must take the standard exam. (You can also renew an active cert by retaking the standard exam for 3 years.)
- **Core role:** Deploy and secure apps, services, and infrastructure; monitor multi-project operations; maintain and scale Google-managed and self-managed solutions (supported by AI tooling).

### Exam Weighting

| Section | Weight |
| --- | --- |
| 1. Setting up a cloud solution environment | ~20% |
| 2. Planning and implementing a cloud solution | ~30% |
| 3. Ensuring the successful operation of a cloud solution | ~30% |
| 4. Configuring access and security | ~20% |

> **60% of the exam** is Sections 2 and 3 (planning/implementing and operating solutions).

### High-Signal Things to Remember

- **Workforce vs. Workload Identity Federation:** *Workforce* = human users (Section 1.1). *Workload* = non-human workloads/apps outside GCP (Section 4.2).
- **Newer / renamed services on this guide** (watch out for outdated prep material):
  - **Agent Runtime on Gemini Enterprise Agent Platform** *(formerly Vertex AI Agent Engine)*
  - **Gemini Enterprise Agent Platform Workbench** *(formerly Vertex AI Workbench)*
  - **Cloud NGFW** (with secure Tags & service accounts), **Hyperdisk**, **NetApp Volumes**, **Managed Lustre**, **Managed Service for Apache Kafka**, **Database Center**, **Cloud Hub**, **Fabric FAST**, **Application Design Center**, **Gemini CLI**, **Gemini Cloud Assist**, and **Google Antigravity**.

---

## Exam Objectives

### Section 1: Setting Up a Cloud Solution Environment (~20%)

#### 1.1 Projects & Accounts
- **Hierarchy & governance:** Standalone organizations, resource hierarchy, organizational policies.
- **Identity & access:** Granting IAM roles within a project; managing users/groups in **Cloud Identity** (manual & automated); configuring **Workforce Identity Federation**.
- **Environment setup:** Enabling APIs, checking product availability across regions/zones, assessing quotas and requesting increases, initial cloud networking, provisioning **Google Cloud Observability**.
- **Asset visibility:** **Cloud Asset Inventory** and using **Gemini Cloud Assist** to analyze resources.

#### 1.2 Billing
- Create billing accounts and link projects.
- Set up budgets and alerts.
- Configure billing exports.

---

### Section 2: Planning and Implementing a Cloud Solution (~30%)

#### 2.1 Compute
- **Choosing compute:** Compute Engine, GKE, Cloud Run, Cloud Run functions, **Agent Runtime on Gemini Enterprise Agent Platform** *(formerly Vertex AI Agent Engine)*.
- **Compute Engine:** Launch VMs (availability policy, SSH keys), Spot VMs, custom machine types, **OS Login**, **VM Manager**, autoscaled **Managed Instance Groups (MIGs)** via instance templates.
- **VM storage:** Zonal Persistent Disk, Regional Persistent Disk, **Google Cloud Hyperdisk**.
- **GKE:** Install/configure `kubectl`; deploy clusters (**Autopilot**, regional, private); deploy containerized apps.
- **Serverless & events:** Deploy event-driven apps handling **Pub/Sub**, **Cloud Storage** object change notifications, and **Eventarc**.
- **Accelerators:** Know when to pick **GPUs vs. TPUs**.

#### 2.2 Storage & Data
- **Data products:** Cloud SQL, AlloyDB, Spanner, BigQuery, Firestore, Bigtable, Memorystore, Dataflow, Pub/Sub, **Google Cloud Managed Service for Apache Kafka**.
- **Storage products:** **Cloud Storage** (Standard, Nearline, Coldline, Archive), Filestore, **Google Cloud NetApp Volumes**, **Google Cloud Managed Lustre**.
- **Loading data:** CLI upload, load from Cloud Storage, **Storage Transfer Service**.
- **Redundancy:** Maintain multi-region redundancy across data solutions.

#### 2.3 Networking
- **VPCs:** Custom mode VPC with subnets, **Shared VPC**, **VPC Network Peering**.
- **Firewalls:** VPC firewall rules and **Cloud NGFW** policies (ingress/egress, action, source, destination, targets, protocols, ports); using **Tags (secure Tags)** and service accounts in Cloud NGFW rules.
- **Connectivity:** Cloud VPN, VPC Network Peering, Cloud Interconnect.
- **Delivery:** Choosing/deploying load balancers; **Network Service Tiers**.

#### 2.4 Tooling
- **IaC:** Terraform, **Fabric FAST**, Config Connector, Helm.
- **AI-assisted:** **Gemini CLI**, **Google Antigravity**, **Gemini Cloud Assist**, **Application Design Center**.

---

### Section 3: Ensuring the Successful Operation of a Cloud Solution (~30%)

#### 3.1 Managing Compute
- **Compute Engine:** Remotely connect, view running instances, work with snapshots & images (create, view, delete, schedule snapshots).
- **GKE / Kubernetes:** Inspect inventory (nodes, Pods, Services); grant GKE access to **Artifact Registry**; manage node pools (add, edit, remove, autoscale); manage Pods, Services, StatefulSets; **HPA & VPA**; Autopilot Pod resource requests.
- **Cloud Run & traffic:** Deploy new versions, configure autoscaling, adjust traffic splitting (Cloud Run, Cloud Run functions, GKE).
- **Accelerators, AI & dev environments:** Attach GPUs/TPUs; deploy agents to **Agent Runtime on Gemini Enterprise Agent Platform**; manage notebooks in **Gemini Enterprise Agent Platform Workbench** *(formerly Vertex AI Workbench)* and **BigQuery**; manage **Cloud Workstations**.

#### 3.2 Managing Storage & Data
- **Cloud Storage:** Manage and secure objects; configure object lifecycle management policies.
- **Querying:** Retrieve data from Cloud SQL, BigQuery, Bigtable, Spanner, Firestore, AlloyDB.
- **Backup & restore:** Cloud SQL, Firestore, Spanner, AlloyDB, Bigtable.
- **Operations, cost & security:** Review **Dataflow** and **BigQuery** job status; estimate data storage costs; manage DB fleet with **Database Center**; configure **CMEK** (customer-managed encryption keys).

#### 3.3 Managing Networking
- Resize a subnet's IPv4 address range.
- Reserve static external or internal IP addresses.
- Add custom static routes in a VPC.
- Use **Cloud DNS** and **Cloud NAT**.
- Manage VPC firewall rules and **Cloud NGFW** policies.

#### 3.4 Monitoring & Logging
- **Monitoring:** Metric-based alerts, custom metrics (from apps or logs), **Ops Agent**, **Managed Service for Prometheus**, **Gemini Cloud Assist** for Cloud Monitoring.
- **Logging & audit:** View/filter logs and inspect specific log messages; configure log buckets, log analytics, and log routers; export logs (e.g., on-prem, BigQuery); configure **VPC Flow Logs**, audit logs, and firewall logs.
- **Diagnostics:** **Cloud Trace**, **Cloud Profiler**, **Query Insights**, **index advisor**.
- **Health & optimization:** **Personalized Service Health**, **Cloud Hub** (active events & app health), **Active Assist** (resource optimization).

---

### Section 4: Configuring Access and Security (~20%)

#### 4.1 IAM
- View and create IAM policies.
- Attach roles and understand **policy inheritance** down the org hierarchy.
- Role types and defining **custom IAM roles**.

#### 4.2 Service Accounts
- Create service accounts (including Google-managed).
- Apply **least-privilege** IAM policies; assign service accounts to resources; manage IAM permissions *on* a service account.
- Service account **impersonation** and **short-lived credentials**.
- Use a Google Cloud service account with a **GKE** application.
- Provision **Workload Identity Federation**.

---

## Key Links

- **Prep:** [Cloud Engineer Learning Path](https://www.cloudskillsboost.google/paths/11) · [Sample Questions](https://docs.google.com/forms/d/e/1FAIpQLSfexWKtXT2OSFJ-obA4iT3GmzgiOCGvjrT9OfxilWC1yPtmfQ/viewform) · [GCP Free Trial ($300 credit + 20+ free products)](https://console.cloud.google.com/freetrial?redirectPath=/welcome) · [Google Skills](https://www.skills.google/)
- **Guides:** [Standard Exam Guide (PDF)](https://services.google.com/fh/files/misc/associate_cloud_engineer_exam_guide_english.pdf) · [Renewal Exam Guide (PDF)](https://services.google.com/fh/files/misc/associate_cloud_engineer_renewal_exam_guide_english.pdf)
- **Register & Logistics:** [Register / CM Connect](https://cp.certmetrics.com/google/en/login) · [Online Testing Requirements](https://www.pearsonvue.com/us/en/onvue/requirements.html) · [Pearson VUE Test Centers](https://www.pearsonvue.com/us/en/test-takers/test-centers.html)
- **FAQs & Community:** [Certification FAQs](https://support.google.com/cloud-certification/#topic=9433215) · [Renewal FAQs](https://support.google.com/cloud-certification/answer/9907853?sjid=10159424711448208692-NC) · [Learning Community](https://discuss.google.dev/c/google-cloud/14)
