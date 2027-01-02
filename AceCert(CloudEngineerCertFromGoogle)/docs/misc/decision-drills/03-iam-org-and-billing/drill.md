# Decision Drill: IAM, Organization Hierarchy, Identity & Cloud Billing (ACE Folder 03)

> **Closed-Book Drill** | **Target Time:** ~25 minutes
> Keep [decision-matrix.md](./decision-matrix.md) closed until you finish all three stages, then grade yourself against the Answer Key at the bottom and revisit the matrix for any misses.

---

## Stage 1: Blank-Page Matrix Recall (14 Rows)

Fill in the blank columns (`___`) from memory before checking the Answer Key.

| # | IAM / Org / Billing Scenario | Correct Mechanism or Role | Scope / Rule / CLI Detail |
| --- | --- | --- | --- |
| 1 | Newly provisioned domain-backed Org (`acme-freight.com`) lets developers create unauthorized projects and self-serve billing accounts | ___ | ___ |
| 2 | Prevent all users—even Project Owners—from assigning external IPs to VMs in the `Clinical` folder and delegate constraint edits to a security team | ___ | ___ |
| 3 | Block a vendor group that inherited `roles/bigquery.dataEditor` at the `Data` folder from deleting tables in child project `claims-vault` | ___ | ___ |
| 4 | Share a tailored read-only audit role across five projects in the `Treasury` folder, then temporarily freeze all its assignments during a compliance review | ___ | ___ |
| 5 | Programmatically add `roles/pubsub.publisher` for one group on project `telemetry-hub` without risking erasing existing bindings | ___ | ___ |
| 6 | Allow 3,500 corporate staff in Ping Identity to sign in to Cloud Console and `gcloud` with zero user sync into Cloud Identity | ___ | ___ |
| 7 | Sync on-premises Active Directory (LDAP) users and groups one-way into Cloud Identity for an org adopting Google Workspace and Google Groups | ___ | ___ |
| 8 | Authenticate an external GitLab CI pipeline (outside GCP) to push images to Artifact Registry with zero downloadable JSON keys | ___ | ___ |
| 9 | Bind a GKE Standard Pod (`orders-ns/billing-ksa`) to a Google Cloud service account (`billing-gsa`) without mounting Kubernetes Secrets | ___ | ___ |
| 10 | Let a DevOps engineer deploy a Compute Engine VM configured to run as an existing service account `batch-sa` | ___ | ___ |
| 11 | Let a QA analyst run local `gcloud` commands as `qa-sa` using short-lived tokens valid for 4 hours (no static JSON keys) | ___ | ___ |
| 12 | Confirm prerequisites before creating a brand-new self-serve Cloud Billing account and linking existing project `warehouse-app` to it | ___ | ___ |
| 13 | Consolidate charges from two separate GCP Organizations (`north-org` and `south-org`) onto one single monthly invoice immediately without migrating projects | ___ | ___ |
| 14 | Automatically pause usage at 100% monthly spend with zero custom code in a sandbox project running only `Cloud Run` | ___ | ___ |

---

## Stage 2: "One-Constraint Flip" Pairs (6 Pairs = 12 Prompts)

Each pair shares the same base scenario with **one constraint flipped**. Write the exact mechanism/role for both A and B, and name what flipped.

### Pair 1: Resource Guardrail vs. Principal Permission Block
- **1A:** A freight company manages 18 projects inside the `SupplyChain` folder. The CISO mandates that **no one**—not even Project Owners—may provision Cloud Storage buckets or VMs outside `europe-west3` and `europe-west4`, while leaving open the option for an approved child project `sandbox-eu` to override the rule later to include `us-central1`. What should you configure?
- **1B:** Same 18 projects inside `SupplyChain`. The CISO instead mandates that **no one** except a break-glass SRE group (`sre-emergency@freightco.io`) may call `storage.buckets.delete` in any project under `SupplyChain`—even if they hold `roles/owner` or `roles/storage.admin`—and child projects must never be able to relax this block. What should you configure?

### Pair 2: Custom Role Suspension vs. Accidental Custom Role Deletion
- **2A:** A genomics team needs a custom IAM role `labSnapshotAuditor` usable across four projects inside the `Genomics` folder, and wants to suspend every assignment of that role for 48 hours during an external audit without deleting the role. Where must the role be created, and how should it be suspended?
- **2B:** Same custom role `labSnapshotAuditor`, except an engineer accidentally ran `gcloud iam roles delete` on it 5 days ago instead of suspending it. Can it still be restored? Separately, if the team sets a replacement custom role to `--stage=DEPRECATED`, will that stop existing users from exercising its permissions?

### Pair 3: Sync-Less Human Federation vs. External Non-Human Workload Federation
- **3A:** A European insurer manages 8,000 human underwriters and actuaries in Okta. They do **not** use Google Workspace, forbid syncing user accounts into Cloud Identity, and want those human employees to sign in to the Google Cloud Console and `gcloud` with their Okta credentials. What should you configure (and at what hierarchy level)?
- **3B:** Same insurer, except now they need an automated GitLab CI/CD runner hosted in their on-premises data center (non-human workload) to deploy Terraform configurations into a single GCP project `insure-deploy` without storing any static service account JSON keys. What should you configure (and at what hierarchy level)?

### Pair 4: Attaching a Service Account vs. Direct Short-Lived Impersonation
- **4A:** A release engineer already holds `roles/run.admin` on project `stream-prod`. When they deploy a new Cloud Run service configured to run as `ingest-worker@stream-prod.iam.gserviceaccount.com`, deployment fails with an `iam.serviceAccounts.actAs` permission error. Which role must be granted, and on what resource?
- **4B:** The same release engineer instead wants to run `gcloud storage ls --impersonate-service-account=ingest-worker@stream-prod.iam.gserviceaccount.com` from their laptop to verify what `ingest-worker` can read via a short-lived OAuth 2.0 token (no JSON keys). Which role must be granted, and on what resource?

### Pair 5: Single Consolidated Invoice vs. Unified Multi-Org Cost Analytics
- **5A:** A renewable-energy group operates two separate GCP Organizations (`solar-org` and `wind-org`), each with its own Cloud Billing account. Finance demands that charges for **every project across both Organizations** appear on **one single monthly GCP invoice** starting immediately, without migrating projects between Organizations. What should you do?
- **5B:** Same two Organizations (`solar-org` and `wind-org`), except Finance agrees to keep both billing accounts and separate invoices, and instead wants FinOps engineers to run unified SQL queries breaking down costs per individual Compute Engine VM and persistent disk across both Organizations, including automatic retroactive backfill for the prior month. What should you configure?

### Pair 6: Native Spend Cap Budget vs. Multi-Service Project Cost Controls
- **6A:** An R&D squad runs an isolated sandbox project `fn-proto-01` containing **only** `Cloud Run functions` (no other GCP services). Finance wants Google Cloud to **natively pause** `Cloud Run functions` execution if monthly estimated gross list-price spend hits `$150`, with zero custom code. What should you configure?
- **6B:** The same R&D squad expands `fn-proto-01` to also run Compute Engine VMs, GKE Autopilot, and BigQuery. Finance now wants both (1) a **hard preventative cap** ensuring the project can never allocate more than 16 vCPUs in `us-east1` and (2) an automated mechanism to stop total monthly spend across all services if combined charges hit `$1,000`. What two mechanisms should you configure?

---

## Stage 3: ACE-Style Tie-Breaker MCQs (10 Questions)

*Q1–Q8 are single-select (A–D). Q9–Q10 are multi-select ("Choose two", A–E).*

### Q1
An advisory firm (`horizon-advisory.com`) is moving from a founder's **Standalone Organization** (`founder-org`) into a brand-new **domain-backed** Google Cloud Organization created via Cloud Identity in 2026. Within 48 hours of provisioning the domain-backed Organization, two issues surface:
1. A junior analyst creates an unapproved project and a new self-serve Cloud Billing account inside the Organization without requesting permission.
2. A Compute Engine VM launched with the default Compute Engine service account gets `403 Forbidden` when reading a Cloud Storage bucket, even though an older runbook states default Compute Engine service accounts automatically receive `roles/editor`.

What explains both behaviors, and what should the Cloud Identity Super Admin and delegated Organization Admin do?
- **A.** Domain-backed Organizations automatically grant `domain:horizon-advisory.com` `roles/resourcemanager.projectCreator` and `roles/billing.creator` at the Org root (not `organizationAdmin`), and post–May 2024 Organizations enforce `constraints/iam.automaticIamGrantsForDefaultServiceAccounts` by default; remove the broad domain bindings (granting them only to an approved provisioning group) and attach a dedicated least-privilege user-managed service account to the VM.
- **B.** Cloud Identity automatically grants `roles/resourcemanager.organizationAdmin` to all users in `domain:horizon-advisory.com` and disables Compute Engine APIs by default; downgrade all domain users to `roles/viewer` in the Google Admin console and grant `roles/editor` to the default Compute Engine service account.
- **C.** Standalone Organizations automatically copy their IAM bindings into every new domain-backed Organization; delete `founder-org` and set `--scopes=storage-full` on the VM without adding IAM roles.
- **D.** The analyst inherited `roles/billing.admin` from the default Google Workspace Super Admin group, and default Compute Engine service accounts require a downloaded static JSON key before reading Cloud Storage.

### Q2
Your company's Organization root enforces the boolean Organization Policy `constraints/iam.disableServiceAccountKeyCreation`. A regional security lead needs delegated permission to view and modify Organization Policies **strictly** for projects inside the `EMEA-Sandbox` folder (which carries the Resource Manager Tag `env=emea-sandbox`) so they can approve a narrow exception for one legacy vendor integration, without gaining Org Policy control over `Production` folders. How should you grant this permission?
- **A.** Grant `roles/orgpolicy.policyAdmin` to the regional security lead directly on the `EMEA-Sandbox` folder.
- **B.** Grant `roles/owner` to the regional security lead on the `EMEA-Sandbox` folder so they inherit full guardrail administration for child projects.
- **C.** Grant `roles/orgpolicy.policyAdmin` to the regional security lead at the **Organization** level, scoped with an **IAM Condition** matching the `env=emea-sandbox` Tag.
- **D.** Attach an IAM Deny policy on the `Production` folder denying `orgpolicy.policies.create` for the regional security lead, and grant `roles/orgpolicy.policyAdmin` directly on the legacy project.

### Q3
You need to resolve two IAM requirements on project `transit-core`, which sits inside the `Mobility` folder:
1. A CI script must add `group:ops-viewers@transit.io` with `roles/monitoring.viewer` to `transit-core` via `gcloud` without risking wiping out concurrent IAM bindings made by other engineers.
2. A contractor group (`group:contractors@partner.io`) inherited `roles/compute.admin` from the `Mobility` folder, and you must prevent them from deleting Compute Engine instances (`compute.instances.delete`) inside `transit-core` without moving `transit-core` out of `Mobility`.

Which combination satisfies both requirements?
- **A.** Run `gcloud projects set-iam-policy transit-core single-binding.json` (containing only `ops-viewers@transit.io`) for #1; run `gcloud projects remove-iam-policy-binding transit-core` for `contractors@partner.io` for #2.
- **B.** Run `gcloud projects add-iam-policy-binding transit-core` (or `get-iam-policy` -> preserve all existing bindings and `etag` -> `set-iam-policy`) for #1; attach an **IAM Deny policy** on `transit-core` denying `compute.instances.delete` for `contractors@partner.io` for #2.
- **C.** Run `gcloud projects add-iam-policy-binding transit-core` for #1; enforce an Organization Policy constraint on `transit-core` that removes `compute.instances.delete` only for `contractors@partner.io` for #2.
- **D.** Run `gcloud projects set-iam-policy transit-core` without an `etag` field so concurrent writes auto-merge for #1; grant `roles/compute.viewer` to `contractors@partner.io` on `transit-core` to override the parent `roles/compute.admin` binding for #2.

### Q4
A broadcast studio wants to create a custom IAM role `clipArchiver` that will be bound across six projects located inside the `Broadcast` folder. The security lead asks three design questions before creating it:
1. At what hierarchy level must `clipArchiver` be created?
2. How can all active bindings of `clipArchiver` be paused temporarily during a quarterly freeze without deleting the role?
3. If someone deletes `clipArchiver` by mistake, how long do administrators have to recover it with `gcloud iam roles undelete`?

Which option answers all three questions accurately?
- **A.** Create at the `Broadcast` **Folder** level; pause with `--stage=DISABLED`; recover within **30 days**.
- **B.** Create in one **Project** and reference it from the other five projects; pause with `--stage=DEPRECATED`; recover within **7 days**.
- **C.** Create at the **Organization** level; pause with `--stage=DEPRECATED`; recover within **30 days**.
- **D.** Create at the **Organization** level; pause with `--stage=DISABLED`; recover within **7 days**.

### Q5
A platform team enforces strict separation of duties around a deployment service account `pipeline-bot@build-prod.iam.gserviceaccount.com` inside project `build-prod`:
1. `pipeline-bot` itself must be able to upload release artifacts to `gs://build-releases-prod`.
2. A platform administrator must be able to **create, update, and delete** service accounts in `build-prod`, **without** being able to download static JSON keys or attach `pipeline-bot` to compute resources.
3. A release engineer must be able to attach `pipeline-bot` to a Compute Engine build runner VM.

Which IAM role assignments follow least privilege?
- **A.** Grant `roles/storage.objectCreator` to `pipeline-bot` **on `gs://build-releases-prod`**; grant `roles/iam.serviceAccountAdmin` to the platform administrator on `build-prod`; grant `roles/iam.serviceAccountUser` to the release engineer **on `pipeline-bot`**.
- **B.** Grant `roles/storage.objectCreator` on `pipeline-bot` to `gs://build-releases-prod`; grant `roles/iam.serviceAccountKeyAdmin` to the platform administrator on `build-prod`; grant `roles/iam.serviceAccountTokenCreator` to the release engineer on `build-prod`.
- **C.** Grant `roles/storage.objectCreator` to `pipeline-bot` on `gs://build-releases-prod`; grant `roles/iam.serviceAccountKeyAdmin` to the platform administrator on `build-prod`; grant `roles/iam.serviceAccountUser` to the release engineer on `build-prod` project-wide.
- **D.** Grant `roles/storage.admin` to the release engineer on `gs://build-releases-prod`; grant `roles/iam.serviceAccountAdmin` to `pipeline-bot`; grant `roles/iam.serviceAccountTokenCreator` to the platform administrator on `pipeline-bot`.

### Q6
Your Organization enforces `constraints/iam.disableServiceAccountKeyCreation`. A bioinformatics analyst runs a local validation script that mints short-lived credentials using `gcloud auth print-access-token --impersonate-service-account=validator@bio-prod.iam.gserviceaccount.com`. Standard 1-hour tokens succeed, but when the analyst passes `--lifetime=7200s` (2 hours) for a longer batch job, the command fails with a policy error. Assuming the analyst must continue using short-lived impersonation without static JSON keys, what must be in place?
- **A.** Grant the analyst `roles/iam.serviceAccountUser` on `validator@bio-prod.iam.gserviceaccount.com` and pass `--scopes=cloud-platform`.
- **B.** Keep `roles/iam.serviceAccountTokenCreator` on `validator@bio-prod.iam.gserviceaccount.com` for the analyst, and allow `validator@bio-prod.iam.gserviceaccount.com` in the **`constraints/iam.allowServiceAccountCredentialLifetimeExtension`** Organization Policy (permitting up to 12 hours / `43200s`).
- **C.** Temporarily override `constraints/iam.disableServiceAccountKeyCreation` on `bio-prod` and grant the analyst `roles/iam.serviceAccountKeyAdmin` so they can generate a 2-hour JSON key.
- **D.** Grant the analyst `roles/iam.workloadIdentityUser` on `bio-prod` and set `--lifetime=86400s` in `gcloud config`.

### Q7
A fintech enterprise wants strict least-privilege separation on its Cloud Billing account `01A2B3-C4D5E6-F7G8H9`:
- **Persona A (FinOps Lead):** Must create and edit **budgets**, inspect costs, and configure **Standard and Detailed usage cost BigQuery exports**, but must **NOT** link/unlink projects or modify payment methods.
- **Persona B (Project Onboarding Bot):** Must link existing newly onboarded projects in the `Apps` folder to billing account `01A2B3-C4D5E6-F7G8H9`, without viewing or editing budgets or payment methods.

Which role assignments satisfy both personas with least privilege?
- **A.** Persona A: `roles/billing.viewer` on the billing account. Persona B: `roles/billing.user` on the billing account only.
- **B.** Persona A: `roles/billing.admin` on the billing account. Persona B: `roles/billing.creator` at the Organization level.
- **C.** Persona A: `roles/billing.costsManager` on the billing account. Persona B: `roles/billing.user` on the billing account **and** `roles/billing.projectManager` on the `Apps` folder.
- **D.** Persona A: `roles/billing.costsManager` on the `Apps` folder. Persona B: `roles/billing.projectManager` on the billing account and `roles/billing.viewer` on the `Apps` folder.

### Q8
A fleet-telemetry daemon running on **Amazon EC2** inside an AWS account must publish messages to a Google Cloud Pub/Sub topic in project `ingest-gcp-prod` (project number `445566778899`). Your Organization enforces `constraints/iam.disableServiceAccountKeyCreation` and prohibits storing long-lived GCP credentials in AWS Secrets Manager. Which authentication architecture should you configure?
- **A.** Configure an Organization-level **Workforce Identity Federation** pool with a SAML 2.0 provider so the EC2 instances sign in via human SSO tokens.
- **B.** Install **Google Cloud Directory Sync (GCDS)** on the EC2 instances to synchronize AWS IAM roles into Cloud Identity groups.
- **C.** Enable the built-in `ingest-gcp-prod.svc.id.goog` GKE workload identity pool and annotate the EC2 instance metadata with `iam.gke.io/gcp-service-account`.
- **D.** Create a **project-level Workload Identity Pool** in `ingest-gcp-prod` with an **AWS provider**, map the AWS IAM role attributes, and grant the mapped `principalSet://` either `roles/pubsub.publisher` directly on the topic or `roles/iam.workloadIdentityUser` on a GSA holding `roles/pubsub.publisher`.

### Q9 *(Choose two)*
A platform team just created a new **GKE Standard** cluster `telemetry-gke` in project `fleet-ops` (project number `334455667788`) **without** passing any Workload Identity flags. Pods run under Kubernetes ServiceAccount `router-ksa` in namespace `edge` and need to read secrets from Secret Manager by impersonating a dedicated Google Cloud service account `router-gsa@fleet-ops.iam.gserviceaccount.com` (which already holds `roles/secretmanager.secretAccessor`). No static JSON keys may be mounted in Kubernetes Secrets. Which **two** sets of actions are BOTH required? *(Choose two)*
- **A.** Update the cluster with `--workload-pool=fleet-ops.svc.id.goog` and update the node pool with `--workload-metadata=GKE_METADATA`.
- **B.** Bind `roles/iam.workloadIdentityUser` on `router-gsa@fleet-ops.iam.gserviceaccount.com` to `serviceAccount:fleet-ops.svc.id.goog[edge/router-ksa]`, and annotate Kubernetes ServiceAccount `router-ksa` in namespace `edge` with `iam.gke.io/gcp-service-account=router-gsa@fleet-ops.iam.gserviceaccount.com`.
- **C.** Create a custom external Workload Identity Pool via `gcloud iam workload-identity-pools create` with an OIDC provider pointing to the GKE control plane IP.
- **D.** Grant `roles/iam.serviceAccountKeyAdmin` on `router-gsa` to the GKE node service account so kubelet can mint and rotate JSON keys into `edge`.
- **E.** Set `--scopes=cloud-platform` on the node pool and grant `roles/secretmanager.secretAccessor` directly to the GKE node service account.

### Q10 *(Choose two)*
A biotech company is setting up two Cloud Billing workflows for an existing research project `assay-dev` that runs Compute Engine VMs, BigQuery datasets, and Cloud Storage buckets:
1. **Workflow 1:** An operations lead must create a **brand-new** self-serve Cloud Billing account and immediately link `assay-dev` to that newly created account.
2. **Workflow 2:** Finance wants all paid services in `assay-dev` to **stop automatically** if combined monthly spend across Compute Engine, BigQuery, and Cloud Storage reaches `$2,000`.

Which **two** statements accurately describe what is required? *(Choose two)*
- **A.** For Workflow 1, the lead needs `roles/billing.creator` at the Organization level (creating the new billing account automatically grants `roles/billing.admin` on it) and must confirm `roles/billing.projectManager` (or `roles/owner`) on `assay-dev`.
- **B.** For Workflow 2, configure a standard Cloud Billing budget scoped to `assay-dev` that publishes threshold notifications to a **Pub/Sub** topic triggering a **Cloud Run function** (or Cloud Run service) to unlink billing or stop workloads at 100%.
- **C.** For Workflow 1, holding `roles/billing.admin` on an existing billing account automatically authorizes the lead to create new billing accounts without `roles/billing.creator`.
- **D.** For Workflow 2, create a native Cloud Billing **spend cap budget** on `assay-dev` covering Compute Engine, BigQuery, and Cloud Storage so GCP natively pauses the project at `$2,000`.
- **E.** For Workflow 2, enable Detailed usage cost export to BigQuery for `assay-dev`, which automatically disables billing once exported monthly spend exceeds `$2,000`.

---

## Answer Key & Explanations

### Stage 1: Completed Matrix Recall

| # | IAM / Org / Billing Scenario | Correct Mechanism or Role | Scope / Rule / CLI Detail |
| --- | --- | --- | --- |
| 1 | Domain-backed Org lets devs create shadow projects & billing accounts | Remove default Org-level **`roles/resourcemanager.projectCreator`** and **`roles/billing.creator`** from `domain:acme-freight.com` | Granted to the entire domain automatically on Org creation (NOT `organizationAdmin`); reassign only to an approved provisioning group or automation SA |
| 2 | Block external IPs even for Project Owners in `Clinical` folder + delegate edits | **Organization Policy** (`constraints/compute.vmExternalIpAccess`) + **`roles/orgpolicy.policyAdmin`** | Enforce constraint on `Clinical` folder; grant `roles/orgpolicy.policyAdmin` **ONLY at Organization level** with an **IAM Condition + Tags** to scope delegation |
| 3 | Block vendor group with inherited folder `bigquery.dataEditor` from deleting tables in `claims-vault` | **IAM Deny Policy** (v2) on `claims-vault` | Allow policies are strictly additive and cannot revoke inherited parent grants; Deny overrides Allow (`gcloud iam policies create --kind=denypolicies`) |
| 4 | Custom role shared across 5 projects in `Treasury` folder + temporary freeze | **Organization-level Custom IAM Role** + **`--stage=DISABLED`** | Custom roles can NEVER be created at Folder level (Org or Project only; project roles aren't shared); `--stage=DISABLED` suspends bindings (`DEPRECATED` is informational only) |
| 5 | Safely add one binding to `telemetry-hub` via CLI | **`gcloud projects add-iam-policy-binding`** | Safe append; `set-iam-policy` overwrites the entire allow policy unless you first `get-iam-policy` and preserve all existing bindings + `etag` |
| 6 | 3,500 Ping Identity human users sign in with zero Cloud Identity sync | **Workforce Identity Federation** | **Organization-level** workforce pool (`locations/global/workforcePools/...`) with SAML 2.0 or OIDC provider; sync-less human access |
| 7 | One-way sync of on-prem AD/LDAP into Cloud Identity for Workspace + Groups | **Google Cloud Directory Sync (GCDS)** + SAML 2.0 SSO | Runs on local host, syncs users/groups/OUs one-way into Cloud Identity (never syncs passwords; SAML handles login) |
| 8 | External GitLab CI pushes to Artifact Registry with no JSON keys | **Workload Identity Federation** | **Project-level** workload identity pool + OIDC provider + attribute condition; bind `roles/artifactregistry.writer` directly or `roles/iam.workloadIdentityUser` on a GSA |
| 9 | Bind GKE Standard Pod (`orders-ns/billing-ksa`) to `billing-gsa` without K8s Secrets | **Workload Identity Federation for GKE** (two-way handshake) | Standard requires `--workload-pool=PROJECT.svc.id.goog` + `--workload-metadata=GKE_METADATA`; bind `roles/iam.workloadIdentityUser` on GSA to `serviceAccount:PROJECT.svc.id.goog[orders-ns/billing-ksa]` AND annotate KSA with `iam.gke.io/gcp-service-account` |
| 10 | Let DevOps attach existing `batch-sa` to a new Compute Engine VM | **`roles/iam.serviceAccountUser`** (`iam.serviceAccounts.actAs`) | Grant **on `batch-sa`** (SA as resource) alongside Compute Engine create permissions; use `--scopes=cloud-platform` on the VM |
| 11 | Local `gcloud` short-lived impersonation as `qa-sa` for 4 hours | **`roles/iam.serviceAccountTokenCreator`** + **`constraints/iam.allowServiceAccountCredentialLifetimeExtension`** | Grant `serviceAccountTokenCreator` **on `qa-sa`**; use `--impersonate-service-account` + `--lifetime=14400s` (default 1h; Org Policy required for >1h up to 12h) |
| 12 | Prerequisites to create a new billing account and link existing `warehouse-app` | **`roles/billing.creator`** (Org) + **`roles/billing.projectManager`** (on `warehouse-app`) | Creating a new billing account automatically grants `roles/billing.admin` on it, so confirm `roles/billing.projectManager` (or Owner) on the existing project |
| 13 | Single monthly invoice across `north-org` and `south-org` immediately | **Link all projects in both Orgs to ONE Cloud Billing Account** | Billing accounts are independent of Organizations (`gcloud billing projects link`); no project migration needed; BigQuery export does NOT merge invoices |
| 14 | Auto-pause at 100% monthly spend with zero custom code for `Cloud Run`-only sandbox | **Native Spend Cap Budget** | Auto-pauses natively at 100% gross list-price spend ONLY for **single project + single eligible API** (`Gemini API`, `Vertex AI`, `Cloud Run`, `Cloud Run functions`) on a **monthly** schedule |

---

### Stage 2: One-Constraint Flip Answers

- **Pair 1:**
  - **What flipped:** Identity-agnostic **resource configuration** guardrail (that a child may override) vs. **principal/permission** block with a break-glass exception (that a child cannot relax).
  - **1A:** **Organization Policy** enforcing `constraints/gcp.resourceLocations` on the `SupplyChain` folder (blocks even Project Owners; a child project can override later if authorized).
  - **1B:** **IAM Deny Policy** attached to the `SupplyChain` folder denying `storage.buckets.delete` for `principalSet://goog/public:all` with `sre-emergency@freightco.io` in `exceptionPrincipals` (overrides Allow everywhere below; children cannot override parent Deny).

- **Pair 2:**
  - **What flipped:** Controlled **non-destructive suspension** of an Org-level custom role vs. recovering a **soft-deleted** custom role and understanding informational `--stage=DEPRECATED`.
  - **2A:** Create `labSnapshotAuditor` at the **Organization** level (custom roles can never be created at the Folder level and project custom roles cannot be shared across projects), and suspend all bindings with `gcloud iam roles update labSnapshotAuditor --organization=ORG_ID --stage=DISABLED`.
  - **2B:** **Yes**, it can still be restored because deleted custom roles have a **7-day undelete window** (`gcloud iam roles undelete`, and day 5 is inside the window). **No**, setting `--stage=DEPRECATED` is purely informational metadata and does **not** block permissions (only `--stage=DISABLED` suspends bindings).

- **Pair 3:**
  - **What flipped:** **Human** external users authenticating sync-lessly vs. a **non-human** external CI/CD workload authenticating without static keys.
  - **3A:** **Workforce Identity Federation** with an **Organization-level** workforce pool (`locations/global/workforcePools/...`) and an Okta OIDC or SAML 2.0 provider (human users, zero Cloud Identity sync; unlike GCDS which syncs on-prem AD/LDAP *into* Cloud Identity).
  - **3B:** **Workload Identity Federation** with a **Project-level** workload identity pool in `insure-deploy` and a GitLab OIDC provider + attribute condition, granting direct IAM or `roles/iam.workloadIdentityUser` on a deployment GSA.

- **Pair 4:**
  - **What flipped:** **Attaching** a service account to a GCP compute resource (`actAs`) vs. **minting short-lived tokens** directly for local impersonation.
  - **4A:** Grant **`roles/iam.serviceAccountUser`** (`iam.serviceAccounts.actAs`) to the release engineer **on the service account `ingest-worker@stream-prod.iam.gserviceaccount.com`** (SA as resource).
  - **4B:** Grant **`roles/iam.serviceAccountTokenCreator`** (`iam.serviceAccounts.getAccessToken`) to the release engineer **on `ingest-worker@stream-prod.iam.gserviceaccount.com`** (SA as resource).

- **Pair 5:**
  - **What flipped:** Merging **invoices** across Organizations vs. merging **granular SQL reporting** without merging invoices.
  - **5A:** Attach **one** of the Cloud Billing accounts to the projects in the other Organization (`gcloud billing projects link`). Billing accounts are independent of Organizations, producing a single consolidated invoice immediately with no org migration.
  - **5B:** Enable **Detailed usage cost** billing export from both billing accounts into a shared **multi-region (`US` or `EU`)** BigQuery dataset (Detailed includes VM/disk resource IDs; multi-region datasets backfill current + previous month, whereas regional datasets are strictly forward-only).

- **Pair 6:**
  - **What flipped:** Single project + single eligible API (`Cloud Run functions`) on a monthly schedule vs. a **multi-service** project (Compute Engine, GKE, BigQuery) needing both a preventative usage cap and a hard cross-service spend stop.
  - **6A:** Create a native Cloud Billing **Spend Cap Budget** scoped to single project `fn-proto-01` and single eligible API `Cloud Run functions` on a monthly schedule at `$150` (auto-pauses natively at 100%).
  - **6B:** (1) Lower the regional Compute Engine **`CPUS` Cloud Quota** in `us-east1` to `16` for a hard preventative usage cap; (2) create a **Standard Budget** (`$1,000`) wired to a **Pub/Sub** topic triggering a **Cloud Run / Cloud Run function** to unlink billing or stop workloads (native spend cap budgets do not support Compute Engine, GKE, BigQuery, or multi-service scopes).

---

### Stage 3: Tie-Breaker MCQ Answers

- **Q1 — A**
  - **Deciding trigger:** Traditional domain-backed Org bootstrap grants `projectCreator` + `billing.creator` to `domain:...`, AND post–May 2024 orgs enforce `constraints/iam.automaticIamGrantsForDefaultServiceAccounts` by default.
  - *Why B fails:* Domain users never receive `roles/resourcemanager.organizationAdmin` by default, GCP IAM isn't managed in Google Admin console, and granting `roles/editor` to the default SA violates least privilege.
  - *Why C fails:* Standalone Organizations do not copy IAM bindings into new domain-backed Organizations, and legacy VM OAuth scopes (`--scopes=storage-full`) cannot substitute for IAM roles.
  - *Why D fails:* Domain users get `roles/billing.creator` (not `billing.admin`), and Compute Engine VMs authenticate via the metadata server, never requiring static JSON keys.

- **Q2 — C**
  - **Deciding trigger:** `roles/orgpolicy.policyAdmin` can **ONLY** be granted at the **Organization** level—use IAM Conditions + Resource Manager Tags to delegate scoped management to a folder.
  - *Why A fails:* GCP rejects assigning `roles/orgpolicy.policyAdmin` directly on a Folder or Project.
  - *Why B fails:* `roles/owner` does not include Organization Policy administration (guardrails intentionally hold even against Owners).
  - *Why D fails:* `roles/orgpolicy.policyAdmin` still cannot be granted directly on a project, and IAM Deny is not how Org Policy delegation is scoped.

- **Q3 — B**
  - **Deciding trigger:** Safe incremental binding (`add-iam-policy-binding` or `get-iam-policy` + preserve bindings + `etag` + `set-iam-policy`) AND overriding an inherited parent Allow grant (requires **IAM Deny policy**).
  - *Why A fails:* `set-iam-policy` with a single-binding JSON wipes out all existing project bindings, and `remove-iam-policy-binding` on a child project cannot remove a binding inherited from a parent folder.
  - *Why C fails:* Organization Policies are identity-agnostic resource configuration guardrails; they cannot block a specific IAM permission for one contractor group.
  - *Why D fails:* Omitting `etag` disables optimistic concurrency protection (blindly overwrites concurrent edits), and Allow policies are strictly additive so adding `roles/compute.viewer` never revokes `roles/compute.admin`.

- **Q4 — D**
  - **Deciding trigger:** Shared custom roles require **Organization** level (never Folder), active suspension requires **`--stage=DISABLED`**, and custom role recovery is a **7-day** undelete window.
  - *Why A fails:* Custom roles cannot be created at the Folder level, and 30 days is the soft-delete window for *Projects*, not custom roles (7 days).
  - *Why B fails:* Project-level custom roles cannot be shared across other projects, and `--stage=DEPRECATED` is informational only (does not suspend bindings).
  - *Why C fails:* `--stage=DEPRECATED` does not block active bindings, and the undelete window is 7 days (not 30 days).

- **Q5 — A**
  - **Deciding trigger:** SA as identity (grant role TO SA on bucket), SA lifecycle without keys/`actAs` (`roles/iam.serviceAccountAdmin`), and attaching SA to a VM (`roles/iam.serviceAccountUser` ON the SA).
  - *Why B fails:* Reverses identity/resource binding on the bucket, grants `serviceAccountKeyAdmin` (allows static JSON keys, violates constraint), and grants `serviceAccountTokenCreator` instead of `serviceAccountUser`.
  - *Why C fails:* `roles/iam.serviceAccountKeyAdmin` explicitly grants static key management instead of SA lifecycle management, and granting `serviceAccountUser` project-wide violates least privilege across all SAs in `build-prod`.
  - *Why D fails:* Gives the human engineer broad bucket admin, gives the bot SA admin rights, and gives the platform admin impersonation rights instead of SA lifecycle management.

- **Q6 — B**
  - **Deciding trigger:** Short-lived impersonation tokens default to 1 hour (`3600s`) and require `roles/iam.serviceAccountTokenCreator` + **`constraints/iam.allowServiceAccountCredentialLifetimeExtension`** for lifetimes up to 12 hours (`43200s`).
  - *Why A fails:* `roles/iam.serviceAccountUser` is for attaching SAs to GCP resources (`actAs`), not direct token minting, and `--scopes` is a GCE VM flag.
  - *Why C fails:* Violates the explicit constraint forbidding static JSON keys and weakening `disableServiceAccountKeyCreation`.
  - *Why D fails:* `roles/iam.workloadIdentityUser` is for federated workloads (not human local impersonation), and maximum extended lifetime is 12 hours (`43200s`), not 24 hours (`86400s`).

- **Q7 — C**
  - **Deciding trigger:** `roles/billing.costsManager` handles budgets + cost exports without linking/payment control; linking existing projects requires **two-sided** permissions (`roles/billing.user` on billing account + `roles/billing.projectManager` on folder/projects).
  - *Why A fails:* `roles/billing.viewer` is read-only (cannot create budgets or BigQuery exports), and `roles/billing.user` alone cannot link existing projects without `roles/billing.projectManager` on the project/folder side.
  - *Why B fails:* `roles/billing.admin` grants excessive linking and payment-method control to Persona A, and `roles/billing.creator` creates new billing accounts rather than linking to an existing one.
  - *Why D fails:* Swaps scopes (`costsManager` belongs on the billing account/Org, `projectManager` belongs on Org/Folder/Project) and omits `roles/billing.user` on the billing account.

- **Q8 — D**
  - **Deciding trigger:** Non-human external workload on AWS EC2 needing keyless GCP access = **Project-level Workload Identity Federation** with an **AWS provider**.
  - *Why A fails:* Workforce Identity Federation (Org-level) is for **human** users, not EC2 daemons.
  - *Why B fails:* GCDS synchronizes on-premises Active Directory/LDAP human directories into Cloud Identity, not AWS IAM roles.
  - *Why C fails:* `PROJECT_ID.svc.id.goog` and `iam.gke.io/gcp-service-account` only apply to GKE Pods, not external AWS EC2 instances.

- **Q9 — A, B**
  - **Deciding trigger:** On **GKE Standard**, Workload Identity Federation requires BOTH cluster/node-pool enablement (`--workload-pool` + `--workload-metadata=GKE_METADATA`) AND the two-way KSA-to-GSA handshake (`roles/iam.workloadIdentityUser` on GSA + KSA annotation).
  - *Why C fails:* GKE uses the project-managed `PROJECT_ID.svc.id.goog` pool automatically when enabled—never a custom external OIDC pool pointing to the control plane IP.
  - *Why D fails:* Static JSON keys and `roles/iam.serviceAccountKeyAdmin` violate the keyless security requirement.
  - *Why E fails:* Granting `roles/secretmanager.secretAccessor` to the shared GKE node SA exposes secrets to every Pod scheduled on that node, violating Pod-level least privilege.

- **Q10 — A, B**
  - **Deciding trigger:** Creating a new billing account (`billing.creator`) auto-grants `billing.admin` on it (confirm `billing.projectManager` on existing `assay-dev`), AND multi-service auto-stopping requires **Standard Budget -> Pub/Sub -> Cloud Run / Cloud Run function**.
  - *Why C fails:* `roles/billing.admin` manages existing billing accounts and **cannot** create new billing accounts (`roles/billing.creator` is required).
  - *Why D fails:* Native **spend cap budgets** apply ONLY to a single project + single eligible API (`Gemini API`, `Vertex AI`, `Cloud Run`, or `Cloud Run functions`) on a monthly schedule—never Compute Engine, BigQuery, Cloud Storage, or multi-service scopes.
  - *Why E fails:* BigQuery billing export is strictly for SQL analytics and reporting; it never stops or disables billing.

---

### Self-Check Mastery Bar

| Stage | Total Items | Exam-Ready Target | Action if Below Target |
| --- | --- | --- | --- |
| **Stage 1: Matrix Recall** | 14 rows | **>= 12 / 14** exact mechanism + rule | Re-drill the specific comparison table in [decision-matrix.md](./decision-matrix.md) |
| **Stage 2: Constraint Flips** | 12 prompts (6 pairs) | **>= 10 / 12** with exact flip named | Review Section 4 (*Don't Confuse These*) in [decision-matrix.md](./decision-matrix.md) |
| **Stage 3: Tie-Breaker MCQs** | 10 questions | **>= 9 / 10** (both options right on Q9–Q10) | Log every miss in `WrongAnswerLog.md` and re-run Stage 1 & 3 in 48 hours |
