---
question: "For Google Cloud ACE Section 2.4 plus the AI and developer platform objectives in Sections 1.1, 2.1, and 3.1, how do GCP's IaC tools (Terraform, Fabric FAST, Config Connector, Helm) and newer AI/dev platforms (Gemini CLI, Google Antigravity, Gemini Cloud Assist, Application Design Center, Agent Runtime on Gemini Enterprise Agent Platform, Gemini Enterprise Agent Platform Workbench, BigQuery notebooks, Cloud Workstations) fit together and what does an ACE need to know about each?"
researched: 2026-12-19
reconciled: 2026-12-19
confidence: partial
versions:
  - Google Cloud ACE Exam Guide: 2025–2026 edition (ACE-Exam-Guide.md & official PDF)
  - GoogleCloudPlatform/cloud-foundation-fabric (FAST): master (v44+ 0-org-setup & classic stages)
  - google-gemini/gemini-cli: @google/gemini-cli & gemini-extension.json
  - Google Antigravity: antigravity.google & Google Cloud Developer Plugin docs (checked 2026-12-19)
  - Google Cloud CLI (gcloud): infra-manager, container, artifacts, workbench, workstations references
  - Gemini Enterprise Agent Platform (Agent Runtime & Workbench): cloud.google.com/gemini/docs/agent-platform/ & vertexai.agent_engines SDK
  - Helm: v3.8+ OCI support with Artifact Registry
  - Application Design Center & Gemini Cloud Assist: cloud.google.com/application-design-center/docs & cloud.google.com/gemini/docs
  - BigQuery Studio / Colab Enterprise / BigQuery DataFrames: bigframes docs (checked 2026-12-19)
---

# GCP IaC Tools, AI Tooling, and Developer Platforms for the ACE Exam

## Answer

These twelve tools form a layered workflow across ACE Sections 1.1, 2.1, 2.4, 3.1, and 3.4:

- **IaC & packaging tools** provision and template cloud and Kubernetes resources: Terraform/Infrastructure Manager for general GCP, Fabric FAST for org-wide landing zones, Config Connector for Kubernetes-native GCP resources, and Helm for Kubernetes app packages.
- **AI-assisted & visual tools** accelerate authoring, architecture design, and operations: Gemini CLI in the terminal, Google Antigravity as an agentic IDE/platform, Application Design Center for Terraform-backed visual blueprints, and Gemini Cloud Assist in the Console and Observability.
- **Managed runtimes** host production AI agents, data notebooks, and secure cloud IDEs: Agent Runtime, Workbench, BigQuery notebooks, and Cloud Workstations.

`confidence` is `partial` because Google's ongoing Vertex AI → Gemini Enterprise Agent Platform rebrand still leaves legacy CLI/SDK names in active docs, and the public ACE guide lists Google Antigravity and Fabric FAST without detailed sub-rubrics.

---

## Findings

### 1. IaC & Packaging Tools (Section 2.4)

| Tool | Scope & Control Plane | When to Choose on the ACE Exam |
| --- | --- | --- |
| **Terraform (+ Infrastructure Manager)** | Declarative HCL provisioning for any GCP resource; **Infrastructure Manager** runs Terraform as a Google-managed service via Cloud Build & GCS state. | Default choice for general GCP provisioning, multi-cloud IaC, or managed serverless Terraform execution without self-hosting state/CI. |
| **Cloud Foundation Fabric FAST** | Opinionated, multi-stage Terraform **landing zone** toolkit from Google Cloud. | Bootstrapping a full enterprise GCP org (hierarchy, billing, IAM, org policies, Shared VPC networking, project factories). |
| **Config Connector** | Open-source **Kubernetes add-on** exposing GCP resources as Kubernetes CRDs (continuous reconciliation loop). | Teams standardized on Kubernetes/GitOps (`kubectl`, Argo CD, Config Sync) who want app + GCP infra managed together in YAML. |
| **Helm** | Kubernetes **package manager** bundling templated K8s manifests into versioned **charts**. | Packaging, parameterizing, installing, upgrading, and rolling back **Kubernetes workloads** on GKE (not general GCP infra). |

- **Terraform & Infrastructure Manager:** Infrastructure Manager (`config.googleapis.com`) acts as managed Terraform-as-a-Service on GCP—executing root modules ("blueprints") from GCS, Git, or local paths via Cloud Build, storing state automatically in GCS, tracking immutable **revisions**, and supporting **previews** (plans) before apply. Do not declare an external `backend` block in Terraform code deployed through Infrastructure Manager because GCP manages state automatically. — [T2] [Google Cloud Infrastructure Manager Docs](https://cloud.google.com/infrastructure-manager/docs/overview)
- **Cloud Foundation Fabric FAST:** Hosted in `GoogleCloudPlatform/cloud-foundation-fabric`, FAST structures a production GCP landing zone into sequential Terraform stages with forward-only contracts, per-stage least-privilege service accounts, and YAML/JSON **factories** (configuration-as-data) for folders, projects, and networks. Historically organized as `0-bootstrap` → `1-resman` → `2-networking` (plus security/project-factory stages), newer v44+ releases consolidate initial org bootstrapping into `0-org-setup` with `datasets/classic` and `datasets/hardened`. — [T1] [Cloud Foundation Fabric Repository (`fast/stages/0-org-setup`)](https://github.com/GoogleCloudPlatform/cloud-foundation-fabric/blob/master/fast/stages/0-org-setup/README.md)
- **Config Connector vs. Config Controller:** Config Connector introduces Kubernetes CRDs for GCP services (e.g., Cloud SQL, GCS, BigQuery, IAM) and continuously reconciles drift back to declared YAML via GKE Workload Identity. It can be enabled as a **GKE Standard add-on** (`--update-addons=ConfigConnector=ENABLED`), installed manually via its operator (recommended when avoiding GKE version lag), or consumed through **Config Controller**—a dedicated Google-managed control plane bundling Config Connector + Config Sync (GitOps) + Policy Controller. — [T2] [Google Cloud Config Connector & Config Controller Docs](https://cloud.google.com/config-connector/docs/overview)
- **Helm on GKE & Artifact Registry:** Artifact Registry stores Helm 3.8+ charts as **OCI artifacts** inside standard **Docker-format** repositories (`--repository-format=docker`). GKE nodes or GitOps tools (e.g., Config Sync `RootSync`) need `roles/artifactregistry.reader` to pull private charts. — [T2] [Google Cloud Artifact Registry Helm Docs](https://cloud.google.com/artifact-registry/docs/helm/manage-charts)

**Key IaC & Packaging Commands:**
```bash
# Infrastructure Manager (managed Terraform)
gcloud services enable config.googleapis.com
# (corrected 2026-12-19: was --preview=my-preview without --service-account; source T2, gcloud infra-manager previews create, https://docs.cloud.google.com/sdk/gcloud/reference/infra-manager/previews/create)
gcloud infra-manager previews create my-preview --location=us-central1 \
  --service-account=projects/PROJ/serviceAccounts/SA@PROJ.iam.gserviceaccount.com \
  --deployment=projects/PROJ/locations/us-central1/deployments/my-dep --gcs-source=gs://BUCKET/dir/
gcloud infra-manager deployments apply projects/PROJ/locations/us-central1/deployments/my-dep \
  --service-account=projects/PROJ/serviceAccounts/SA@PROJ.iam.gserviceaccount.com --gcs-source=gs://BUCKET/dir/

# Enable Config Connector GKE Standard add-on (requires Workload Identity enabled)
gcloud container clusters update CLUSTER --zone=ZONE --update-addons=ConfigConnector=ENABLED

# Push & deploy a Helm chart via Artifact Registry OCI
gcloud artifacts repositories create helm-repo --repository-format=docker --location=us-central1
gcloud auth print-access-token | helm registry login -u oauth2accesstoken --password-stdin https://us-central1-docker.pkg.dev
helm package ./my-chart && helm push my-chart-0.1.0.tgz oci://us-central1-docker.pkg.dev/PROJ/helm-repo
helm install my-release oci://us-central1-docker.pkg.dev/PROJ/helm-repo/my-chart --version 0.1.0
```

---

### 2. AI-Assisted Design, CLI & Operations Tooling (Sections 1.1, 2.4, 3.4)

| Tool | Where It Lives | Primary Job |
| --- | --- | --- |
| **Gemini CLI** | Terminal (local or Cloud Shell) | Open-source terminal AI agent; runs natural-language cloud, code, and DB workflows via **Extensions & MCP**. |
| **Google Antigravity** | Desktop IDE / Agent Manager / `agy` CLI | Google's **agentic development platform** for orchestrating parallel autonomous coding/testing/deployment agents across editor, terminal, and browser. |
| **Gemini Cloud Assist** | Google Cloud Console & Observability | In-console AI collaborator for **analyzing resources** (Asset Inventory), **Investigations** (root-cause analysis across logs/metrics), architecture, and cost. |
| **Application Design Center** | Google Cloud Console (App Hub ecosystem) | Visual + AI canvas to design governed **application templates**, generate **Terraform**, deploy via **Infrastructure Manager**, and auto-register in **App Hub**. |

- **Gemini CLI (`@google/gemini-cli`):** Open-source AI terminal agent usable locally or in **Cloud Shell**. Its **Extensions** framework (`gemini-extension.json`) bundles **MCP (Model Context Protocol) servers**, context playbooks (`GEMINI.md`), and custom slash commands (`.toml`). First-party Google Cloud extensions include `gcloud` (conversational resource management), Data Cloud (`bigquery-data-analytics`, `alloydb`, `cloud-sql-*`), Cloud Run (`/deploy`), and security analysis (`/security:analyze`). — [T1] [google-gemini/gemini-cli Repository](https://github.com/google-gemini/gemini-cli) & [T2] [Google Cloud Gemini CLI Docs](https://cloud.google.com/gemini/docs)
- **Google Antigravity:** Google's agent-first development platform. It spans a VS Code-derived **Antigravity IDE** (plus extensions for VS Code, JetBrains, Android Studio, and Xcode), a desktop **Agent Manager** for parallel multi-agent orchestration with built-in browser QA, the **`agy` CLI**, a Python SDK, and cloud-sandboxed remote agents. Its **Google Cloud Developer Plugin** grounds agents in live Google Cloud docs via MCP and enforces safety/cost guardrails (least-privilege IAM + explicit approval before enabling billable APIs or provisioning resources). — [T2] [Google Antigravity Official Site](https://antigravity.google) & [T2] [ACE Exam Guide (Section 2.4)](file:///Users/isaacsimms/Desktop/repos/LabAndLearn/AceCert(CloudEngineerCertFromGoogle)/ACE-Exam-Guide.md#L84-L87)
- **Gemini Cloud Assist (Sections 1.1, 2.4, 3.4):** Embedded across the Google Cloud Console to connect design, resource analysis, and operations. In **Section 1.1**, it queries **Cloud Asset Inventory** metadata/history to analyze resources, relationships, and config drift. In **Section 3.4**, **Investigations** runs automated root-cause analysis across **Cloud Logging**, **Cloud Monitoring**, alerts, and Asset Inventory, offering remediation steps and context-complete handoff to Google Cloud Support. Running Investigations requires the `logging`, `monitoring`, and `cloudresourcemanager` APIs and the `roles/geminicloudassist.investigationCreator` or `investigationOwner` role. — [T2] [Google Cloud Gemini Cloud Assist Docs](https://cloud.google.com/gemini/docs)
- **Application Design Center (Section 2.4):** Visual canvas (with Gemini Cloud Assist Design Agent) where platform teams publish governed "golden pattern" **application templates** and developers instantiate them. Every design compiles to native **Terraform** (`main.tf`, `variables.tf`, `outputs.tf`) that can be exported to Git/CI or deployed directly via **Infrastructure Manager**. Deployments automatically register components in **App Hub** for unified application-centric monitoring and security posture. — [T2] [Application Design Center Overview](https://cloud.google.com/application-design-center/docs/overview)

**Key Gemini CLI Commands:**
```bash
npm install -g @google/gemini-cli@latest
gemini extensions install https://github.com/gemini-cli-extensions/gcloud
gemini extensions list
gemini extensions update --all
```

---

### 3. AI Agent, Notebook & Dev Runtimes (Sections 2.1, 3.1)

| Service | Underlying Model | What Runs Here & When to Pick It |
| --- | --- | --- |
| **Agent Runtime on Gemini Enterprise Agent Platform** *(fka Vertex AI Agent Engine)* | Serverless managed runtime | Deploying, scaling, and operating **production AI agents** (ADK, LangChain, LangGraph, LlamaIndex) with built-in sessions, Memory Bank, traffic splitting, and sandboxes. |
| **Gemini Enterprise Agent Platform Workbench** *(fka Vertex AI Workbench)* | Managed Compute Engine VMs (JupyterLab) | Dedicated **ML / data-science JupyterLab** instances needing custom containers, persistent disks, GPUs, and full VM/OS control. |
| **BigQuery notebooks** | Colab Enterprise inside BigQuery Studio | Collaborative **SQL + Python + serverless Spark** analytics directly on BigQuery data using `bigframes` (server-side pandas) with scheduled notebook runs. |
| **Cloud Workstations** | Containerized IDEs on VPC-native GCE VMs | **Enterprise cloud IDEs** (Code-OSS, JetBrains, custom containers) inside a private VPC / VPC Service Controls perimeter so source code never touches laptops. |

- **Agent Runtime on Gemini Enterprise Agent Platform (Sections 2.1 & 3.1):** Fully managed serverless compute target for production AI agents (listed alongside Compute Engine, GKE, and Cloud Run in ACE Section 2.1). It supports deploying from Python agent objects/source, **`adk deploy agent_engine`** (Agent Development Kit CLI), containers, or Git. Built-in capabilities include **revisions and traffic splitting** (canary rollouts and instant rollbacks), managed **Sessions** and **Memory Bank**, secure **Code Execution** sandboxes, native agent identity, **Private Service Connect (PSC) / VPC-SC**, and guardrails (e.g., Model Armor). — [T2] [Agent Runtime ADK Quickstart](https://cloud.google.com/gemini/docs/agent-platform/quickstart-adk) & [T2] [Vertex AI `agent_engines` Python Reference](https://cloud.google.com/python/docs/reference/aiplatform/latest/vertexai.agent_engines)
- **Gemini Enterprise Agent Platform Workbench (Section 3.1):** Managed JupyterLab environments backed by Compute Engine VMs prepackaged with ML frameworks (TensorFlow, PyTorch) and native BigQuery/GCS access. Supports CPU or GPU accelerators, custom containers, lifecycle controls (`start`/`stop` to save cost), in-place upgrades, and scheduled/one-time notebook executions via the `gcloud workbench instances` command group. — [T2] [Google Cloud `gcloud workbench` Reference](https://cloud.google.com/sdk/gcloud/reference/workbench/instances)
- **BigQuery notebooks / Colab Enterprise (Section 3.1):** Integrated into **BigQuery Studio**, blending SQL cells, Python cells, serverless Apache Spark (Spark Connect), Gemini code assist, and Git versioning. **BigQuery DataFrames (`bigframes`)** provides a pandas-like API (`bigframes.pandas`) that pushes execution server-side into BigQuery's engine (avoiding notebook RAM limits) plus BigQuery ML/AI accessors. Notebooks can be **scheduled** (powered by Dataform execution concepts) to write outputs and logs to GCS under user or custom service-account credentials (`Notebook Executor User`). — [T2] [BigQuery Studio & Colab Enterprise Notebooks Docs](https://cloud.google.com/bigquery/docs/notebooks-introduction)
- **Cloud Workstations (Section 3.1):** Managed, VPC-native cloud dev environments supporting private clusters via Private Service Connect (PSC), Cloud NAT for egress, and VPC Service Controls to prevent code exfiltration — [T2] [Google Cloud Workstations Overview & CLI Reference](https://cloud.google.com/sdk/gcloud/reference/workstations/configs/create). Built from three resources:
  - **Workstation Clusters:** Regional VPC attachments (*not* GKE clusters).
  - **Workstation Configurations:** Reusable admin templates defining machine type, container image, timeouts, Shielded VM, and `--disable-public-ip-addresses`.
  - **Workstations:** Individual developer instances with persistent home disks and ephemeral compute VMs rebuilt on restart.

**Key Runtime & Dev-Environment Commands:**
```bash
# Agent Runtime (ADK CLI)
adk deploy agent_engine --project=PROJ --region=us-central1 ./my_agent

# Agent Platform Workbench (JupyterLab VM)
gcloud workbench instances create my-nb --location=us-central1-a --machine-type=n1-standard-4
gcloud workbench instances stop my-nb --location=us-central1-a
gcloud workbench instances upgrade my-nb --location=us-central1-a

# Cloud Workstations (cluster -> config -> workstation -> ssh)
gcloud workstations clusters create ws-cluster --region=us-central1 --network=VPC --subnetwork=SUBNET
# (corrected 2026-12-19: --container-custom-image was --container-image; source T2, gcloud workstations configs create, https://docs.cloud.google.com/sdk/gcloud/reference/workstations/configs/create)
gcloud workstations configs create ws-config --cluster=ws-cluster --region=us-central1 \
  --machine-type=e2-standard-4 --disable-public-ip-addresses \
  --container-custom-image=us-central1-docker.pkg.dev/cloud-workstations-images/predefined/code-oss:latest
gcloud workstations create my-ws --cluster=ws-cluster --config=ws-config --region=us-central1
gcloud workstations start my-ws --cluster=ws-cluster --config=ws-config --region=us-central1
gcloud workstations ssh my-ws --cluster=ws-cluster --config=ws-config --region=us-central1
```

---

### 4. Naming & Documentation Transition Watchouts

Google Cloud is mid-transition from **Vertex AI** branding to the **Gemini Enterprise Agent Platform** umbrella, which creates traps if you mix older prep courses with the current exam guide:
- **Vertex AI** → **Gemini Enterprise Agent Platform**; **Vertex AI Studio** → **Agent Studio**. — [T2] [Google Cloud Agent Platform Docs](https://cloud.google.com/gemini/docs/agent-platform/quickstart-adk)
- **Vertex AI Agent Engine** → **Agent Runtime on Gemini Enterprise Agent Platform** (note: CLI/SDK identifiers still say `adk deploy agent_engine` and `vertexai.agent_engines`). — [T2] [ACE Exam Guide](file:///Users/isaacsimms/Desktop/repos/LabAndLearn/AceCert(CloudEngineerCertFromGoogle)/ACE-Exam-Guide.md#L33-L37) & [T1] [Python SDK `vertexai.agent_engines`](https://cloud.google.com/python/docs/reference/aiplatform/latest/vertexai.agent_engines)
- **Vertex AI Workbench** → **Gemini Enterprise Agent Platform Workbench** / **Agent Platform Workbench** (CLI remains `gcloud workbench instances`). — [T2] [ACE Exam Guide](file:///Users/isaacsimms/Desktop/repos/LabAndLearn/AceCert(CloudEngineerCertFromGoogle)/ACE-Exam-Guide.md#L33-L37) & [T2] [`gcloud workbench` Docs](https://cloud.google.com/sdk/gcloud/reference/workbench/instances)
- **Fabric FAST layout evolution:** Older labs reference `0-bootstrap` + `1-resman`; v44+ docs consolidate org setup into `0-org-setup`. Know both names conceptually as the sequential landing-zone bootstrap pattern. — [T1] [Cloud Foundation Fabric Repository](https://github.com/GoogleCloudPlatform/cloud-foundation-fabric/blob/master/fast/stages/0-org-setup/README.md)

---

## Recommendation

Study these twelve tools as **decision groups**, because ACE scenario questions primarily test *which tool fits the constraint* rather than obscure flags:
1. **Landing zone vs. general IaC vs. K8s-native IaC vs. K8s app packaging:** Pick **Fabric FAST** for full enterprise org foundations; **Terraform / Infrastructure Manager** for general GCP provisioning; **Config Connector** when an org wants GCP resources managed via `kubectl`/GitOps CRDs; and **Helm** strictly for packaging Kubernetes apps.
2. **Terminal vs. Agentic IDE vs. Visual Blueprint vs. Console Ops:** Pick **Gemini CLI** for terminal/Cloud Shell workflows + MCP extensions; **Google Antigravity** for multi-agent IDE coding/testing workflows; **Application Design Center** for standardized visual templates compiling to Terraform + App Hub; and **Gemini Cloud Assist** for Console resource analysis (Asset Inventory) and Observability troubleshooting (Investigations).
3. **Production AI agents vs. ML VMs vs. SQL/Python analytics vs. Enterprise IDEs:** Pick **Agent Runtime** to deploy/scale AI agents; **Workbench** for customizable GPU/JupyterLab ML VMs; **BigQuery notebooks** for serverless SQL+Python (`bigframes`) on warehouse data; and **Cloud Workstations** for VPC-isolated, zero-local-code developer IDEs.

*Tradeoff:* Going deep on every CLI flag across all twelve tools has low ROI for ACE compared to mastering core Compute/GKE/IAM/Networking (which remain the bulk of Sections 2–4); prioritize scenario selection and the high-frequency `gcloud` / `helm` / `adk` entry-point commands above.

---

## Ruled out

- **Cloud Deployment Manager:** Not listed on the current ACE exam guide; superseded by Terraform and Infrastructure Manager for GCP IaC.
- **Treating `gcloud workstation-configs` as valid syntax:** Ruled out—secondary summaries occasionally fabricate this group; the official T2 `gcloud` command group is `gcloud workstations configs create`.
- **Treating Cloud Workstations clusters as GKE clusters:** Ruled out—official docs explicitly note workstation clusters are regional VPC constructs unrelated to GKE.
- **Secondary/non-primary sources checked during discovery and dropped as evidence:** Medium articles, third-party blogs (`druce.ai`, `doit.com`, `workspaceblog.in`, `oneuptime.com`, `daily.dev`), Wikipedia, and YouTube summaries were ignored as citations in favor of T1/T2 Google Cloud docs and GitHub repos.

---

## Open questions

1. **Exact exam-item depth for Google Antigravity and Fabric FAST:** The official ACE exam guide lists both under Section 2.4 without sub-bullet rubrics, so public primary docs do not reveal whether exam items test conceptual tool selection only or specific Antigravity (`agy` / MCP plugin) and FAST stage details.
2. **Completion timeline for Vertex AI → Gemini Enterprise Agent Platform renaming:** Official CLI commands (`gcloud workbench`, `adk deploy agent_engine`) and Python SDK paths (`vertexai.agent_engines`) still retain legacy identifiers while exam guides and product pages use the new names; future SDK/CLI releases may introduce aliases or renamed command groups.
3. **Config Connector on GKE Autopilot:** GKE add-on enablement (`--update-addons=ConfigConnector=ENABLED`) targets GKE Standard; verify current Autopilot operator support before recommending Config Connector directly on an Autopilot cluster in production.
