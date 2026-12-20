---
question: "For Google Cloud ACE Section 1 (1.1 Projects & Accounts and 1.2 Billing), how do resource hierarchy, standalone organizations, Organization Policies, APIs, region/zone availability, quotas, Cloud Asset Inventory, and billing configuration/exports work in practice, including key gcloud commands and exam pitfalls?"
researched: 2026-12-19
reconciled: 2026-12-19
confidence: confident
versions:
  - Google Cloud Documentation (docs.cloud.google.com): live docs checked 2026-12-19
  - ACE Exam Guide (ACE-Exam-Guide.md): workspace copy checked 2026-12-19
  - Google Cloud CLI (gcloud) Reference (docs.cloud.google.com/sdk/gcloud/reference): live reference checked 2026-12-19
---

# Google Cloud ACE Section 1 (1.1 Projects & Accounts, 1.2 Billing)

## Answer

In Google Cloud, the **Project** is the mandatory isolation unit for billing, APIs, quotas, and resources. Optional **Folders** and a root **Organization** (either domain-backed via Cloud Identity/Workspace or a domainless **Standalone Organization**) sit above projects to centralize ownership and cascade IAM and Organization Policy guardrails downward.

IAM controls *who* can act (additive down the tree), whereas Organization Policies control *what* configurations are allowed (overridable or mergeable down the tree, with denies winning).

Billing accounts sit alongside the hierarchy: one project links to at most one billing account, while one billing account can pay for projects across multiple organizations. Standard budgets only send alerts unless you attach Pub/Sub automation (or use narrow, service-specific spend cap budgets).

---

## Findings

### 1. Resource Hierarchy & Mental Model

Think of GCP's hierarchy as a single-parent tree where every node below the root has **exactly one parent** — [T2] [About resource hierarchy](https://docs.cloud.google.com/resource-manager/docs/cloud-platform-resource-hierarchy).

```text
Organization (root — optional for personal/free-tier, required for Folders & Org Policies)
  └── Folder (optional, up to 10 levels deep, max 300 direct child folders per parent)
        └── Project (mandatory container for all GCP resources, APIs, quotas, and billing link)
              └── Service Resources (VMs, GCS buckets, BigQuery datasets, VPCs, etc.)
```

- **Organization (`organizations/ORG_ID`):** Root node representing a company/entity. Owns all child projects so resources survive employee departure, eliminates shadow projects, and provides the attachment point for org-wide IAM and Organization Policies — [T2] [About resource hierarchy](https://docs.cloud.google.com/resource-manager/docs/cloud-platform-resource-hierarchy).
  - **Traditional org:** Automatically provisioned when a Google Workspace or Cloud Identity user creates a project (1:1 with the Workspace/Cloud Identity account). On creation, all domain users receive `roles/resourcemanager.projectCreator` and `roles/billing.creator` by default so work isn't disrupted. The Workspace/Cloud Identity Super Admin delegates `roles/resourcemanager.organizationAdmin` to cloud admins, who typically revoke those broad defaults — [T2] [Set up a Google Cloud organization resource](https://docs.cloud.google.com/resource-manager/docs/creating-managing-organization).
  - **Security baseline:** New organization resources automatically enforce a default bundle of Organization Policy constraints ("Google Cloud security baseline") to prevent insecure postures out of the box — [T2] [Set up a Google Cloud organization resource](https://docs.cloud.google.com/resource-manager/docs/creating-managing-organization).
- **Folders (`folders/FOLDER_ID`):** Optional isolation boundaries modeling departments, teams, or environments (`dev`/`staging`/`prod`). Require an Organization resource. Nesting is capped at **10 levels deep** and **300 direct child folders** per parent — [T2] [About resource hierarchy](https://docs.cloud.google.com/resource-manager/docs/cloud-platform-resource-hierarchy), [T2] [Creating and managing folders](https://docs.cloud.google.com/resource-manager/docs/creating-managing-folders).
- **Projects:** The fundamental organizing unit required to enable APIs, link billing, enforce most quotas, and create resources. Every project has three attributes — [T2] [About resource hierarchy](https://docs.cloud.google.com/resource-manager/docs/cloud-platform-resource-hierarchy), [T2] [Creating and managing projects](https://docs.cloud.google.com/resource-manager/docs/creating-managing-projects):

| Attribute | Mutability | Uniqueness | Notes |
| --- | --- | --- | --- |
| **Project Name** | Mutable | Not unique | Human-friendly display label in Console |
| **Project ID** | **Immutable** after creation | **Globally unique** across GCP | 6–30 chars, lowercase letters/numbers/hyphens, starts with letter, cannot end with hyphen, never reusable even after deletion |
| **Project Number** | **Immutable** (system-generated) | **Globally unique** | Read-only numeric ID used internally by APIs and default service accounts |

- **Project deletion:** Deleting a project puts it in a **30-day soft-delete** recovery window (it still counts against project quota during those 30 days) — [T2] [Creating and managing projects](https://docs.cloud.google.com/resource-manager/docs/creating-managing-projects).
- **Project liens (Preview):** Liens block project deletion until an Org Admin or Project Owner (with `roles/resourcemanager.lienModifier`) removes the lien; GCP also places liens automatically for cross-project dependencies like shared service accounts — [T2] [Project liens](https://docs.cloud.google.com/resource-manager/docs/project-liens).

```bash
# Inspect orgs, folders, projects
gcloud organizations list
gcloud resource-manager folders create --display-name="prod" --organization=ORG_ID
gcloud projects create my-app-prod-01 --folder=FOLDER_ID --name="My App Prod"
gcloud config set project my-app-prod-01

# Protect or soft-delete/restore a project
gcloud alpha resource-manager liens create --project=my-app-prod-01 \
  --restrictions=resourcemanager.projects.delete --reason="Production workload"
gcloud projects delete my-app-prod-01
gcloud projects undelete my-app-prod-01
```

---

### 2. Standalone Organizations

- **What they are:** Domainless organization resources that let you use the full hierarchy (folders, org policies, org-level IAM) **without Cloud Identity or a verified DNS domain** — [T2] [Standalone organizations overview](https://docs.cloud.google.com/resource-manager/docs/standalone-organization-overview).
- **Provisioning & eligibility:** Automatically created for **new Free Trial** customers when they sign in to Cloud Console with a Google email address and accept terms. Not available retroactively for existing Google Cloud accounts; one org is created per user account (though one user can be invited to own/administer multiple orgs) — [T2] [Standalone organizations overview](https://docs.cloud.google.com/resource-manager/docs/standalone-organization-overview).
- **Naming & ownership:** Default name is `<username>-org` (special characters replaced with `-`; editable, cannot use a DNS domain name). The creator receives `roles/cloudowner.admin` (**Organization Owner**, managed outside IAM on the Organization details page) and `roles/resourcemanager.organizationAdmin` — [T2] [Standalone organizations overview](https://docs.cloud.google.com/resource-manager/docs/standalone-organization-overview).
- **Why use them:** Supports adding **federated identities** as org owners, running multiple orgs for testing/sandboxes, and assigning multiple org owners to avoid single points of failure — [T2] [Standalone organizations overview](https://docs.cloud.google.com/resource-manager/docs/standalone-organization-overview).

---

### 3. Policy Inheritance & Organization Policies vs. IAM

- **IAM vs. Organization Policy:** IAM governs **who** can perform actions on resources; Organization Policy governs **what** configurations are permitted on resources regardless of a user's IAM permissions — [T2] [Organization Policy overview](https://docs.cloud.google.com/organization-policy/overview).

| Dimension | IAM Allow Policy | IAM Deny Policy | Organization Policy |
| --- | --- | --- | --- |
| **Governs** | Who can do what | Who is blocked from what | What resource configs are allowed (guardrails) |
| **Inheritance** | Strictly **additive** downward | Inherited downward; **always overrides Allow** | Inherited downward; **can be overridden or merged** at child |
| **Can child relax parent?** | No (cannot revoke inherited Allow) | No | Yes — unless caller lacks Org Policy Admin rights |

- **Constraint types:** Each policy attaches one constraint to an org, folder, or project and supports **active mode**, **dry-run mode**, and **conditional enforcement via Tags** (e.g., `environment=development`) — [T2] [Organization Policy overview](https://docs.cloud.google.com/organization-policy/overview).
  - **Managed constraints** (modern replacement for legacy constraints): Google-managed boolean or parameterized list constraints (e.g., `iam.managed.disableServiceAccountCreation`). Inherited managed constraints are **not merged** with child policies — [T2] [Organization Policy overview](https://docs.cloud.google.com/organization-policy/overview), [T2] [Hierarchy evaluation](https://docs.cloud.google.com/organization-policy/hierarchy-evaluation).
  - **Legacy managed constraints:** Boolean (enforced / not enforced) or List (allow/deny lists, e.g., `constraints/gcp.resourceLocations`, `constraints/compute.vmExternalIpAccess`).
  - **Custom constraints:** User-defined CEL expressions targeting specific resource fields (boolean enforced/not enforced) — [T2] [Organization Policy overview](https://docs.cloud.google.com/organization-policy/overview).
- **Exact hierarchy evaluation rules** — [T2] [Hierarchy evaluation](https://docs.cloud.google.com/organization-policy/hierarchy-evaluation):
  1. No policy set anywhere → Google-managed **constraint default** applies (note: some defaults restrict operations even without an explicit policy).
  2. Child sets a policy → **replaces (supersedes)** parent by default.
  3. Child sets `inheritFromParent: true` (legacy list constraints) → **merges** with parent, and **deny always overrides allow** during reconciliation.
  4. Child sets `restoreDefault: true` → ignores parent policy and restores Google's default behavior.
- **Required role (exam favorite):** `roles/orgpolicy.policyAdmin` (**Organization Policy Administrator**) can **only be granted at the Organization level** (use IAM Conditions with Tags if you need to delegate scoped management to a folder/environment) — [T2] [Organization Policy overview](https://docs.cloud.google.com/organization-policy/overview), [T2] [Organization Policy IAM roles](https://docs.cloud.google.com/organization-policy/using-constraints#required_roles).

```bash
# View effective inherited org policy on a project
gcloud org-policies describe constraints/compute.vmExternalIpAccess \
  --project=my-app-prod-01 --effective

# List policies set at org level & apply from YAML
gcloud org-policies list --organization=ORG_ID
gcloud org-policies set-policy policy.yaml
gcloud org-policies reset constraints/compute.vmExternalIpAccess --project=my-app-prod-01
```

---

### 4. Enabling APIs (`gcloud services`)

- **Project-scoped:** APIs/services are enabled per project via the **Service Usage API**. Many billable APIs require an active linked billing account before use — [T2] [Enable and disable services](https://docs.cloud.google.com/service-usage/docs/enable-disable).
- **Required role:** `roles/serviceusage.serviceUsageAdmin` (grants `serviceusage.services.enable/disable/get/list`) — [T2] [Enable and disable services](https://docs.cloud.google.com/service-usage/docs/enable-disable).
- **Dependency pitfall:** Disabling a service that other enabled services depend on fails unless you pass `--force`, which automatically disables all dependent services as well — [T2] [gcloud services disable](https://docs.cloud.google.com/sdk/gcloud/reference/services/disable).

```bash
gcloud services list --enabled
gcloud services list --available --filter="name:compute"
gcloud services enable compute.googleapis.com container.googleapis.com
gcloud services disable compute.googleapis.com --force
```

---

### 5. Regions, Zones, and Product Availability

- **Regions & Zones:** A **region** is an independent geographic area containing **three or more zones** (physically distinct failure domains connected by low-latency, high-bandwidth links). Distribute workloads across multiple zones for HA and multiple regions for DR — [T2] [Geography and regions](https://docs.cloud.google.com/docs/geography-and-regions).
- **Resource scopes** determine visibility, naming uniqueness, and failure blast radius — [T2] [Global, regional, and zonal resources](https://docs.cloud.google.com/compute/docs/regions-zones/global-regional-zonal-resources):
  - **Global:** Project-wide (VPC networks, classic VPC firewall rules, VM images, snapshots, global instance templates) (corrected 2026-12-19: was "firewall rules, ... instance templates" listed solely as global; source T2, Compute Engine Global, regional, and zonal resources, https://docs.cloud.google.com/compute/docs/regions-zones/global-regional-zonal-resources).
  - **Regional:** Scoped to one region across all its zones (subnets, regional static external IPs, regional persistent disks, regional MIGs, regional instance templates).
  - **Zonal:** Scoped to a single zone (Compute Engine VM instances, zonal persistent disks, GPUs/TPUs).
- **Checking availability:** Not all products, machine types, or accelerators exist in every region/zone. Verify in the [Cloud Locations / Products by region](https://cloud.google.com/about/locations) matrix or via CLI:

```bash
gcloud compute regions list
gcloud compute zones list --filter="region:us-central1"
gcloud compute machine-types list --zones=us-central1-a --filter="name~n2-standard"
gcloud compute accelerator-types list --zones=us-central1-a
```

---

### 6. Quotas & System Limits (Cloud Quotas)

- **Quotas vs. System Limits:** **Quotas** restrict consumption per project (or sometimes folder/org) to ensure fairness and prevent runaway spend and can usually be adjusted. **System limits** are fixed architectural caps (e.g., max file size, folder nesting depth) that **cannot** be increased — [T2] [Cloud Quotas overview](https://docs.cloud.google.com/docs/quotas/overview).
- **Three quota types** — [T2] [Cloud Quotas overview](https://docs.cloud.google.com/docs/quotas/overview):
  1. **Allocation quotas:** Max allocated resources (e.g., vCPUs per region, static IPs, projects per org).
  2. **Rate quotas:** Max API calls/operations per time window (e.g., requests/minute), refilling automatically.
  3. **Concurrent quotas:** Max simultaneous long-running operations (e.g., concurrent VM inserts).
- **Scope:** Most quotas are **project-level** (usage in Project A does not consume Project B's quota; regional quotas apply per region within a project) — [T2] [View and manage quotas](https://docs.cloud.google.com/docs/quotas/view-manage).
- **Adjustments & Quota Adjuster:** Quota increases are generally requested at the project level (some products support org-level), while decreases can be requested at project, folder, or org level. **Quota Adjuster** can automate quota increases based on usage trends — [T2] [View and manage quotas](https://docs.cloud.google.com/docs/quotas/view-manage).
- **Required roles:** `roles/servicemanagement.quotaViewer` to view; `roles/servicemanagement.quotaAdmin` to request adjustments — [T2] [View and manage quotas](https://docs.cloud.google.com/docs/quotas/view-manage).

```bash
# Compute Engine project-wide and regional quotas (shows limit & current usage)
gcloud compute project-info describe --project=my-app-prod-01
gcloud compute regions describe us-central1 --project=my-app-prod-01

# Cloud Quotas CLI (GA for info/preferences inspection across all services)
gcloud quotas info list --service=compute.googleapis.com --project=my-app-prod-01
gcloud quotas preferences list --project=my-app-prod-01

# Request a quota change via Cloud Quotas (alpha command for creating preferences)
gcloud alpha quotas preferences create \
  --project=my-app-prod-01 --service=compute.googleapis.com \
  --quota-id=CPUS-per-project-region --preferred-value=100 \
  --dimensions=region=us-central1 --justification="Prod launch capacity"
```

---

### 7. Cloud Asset Inventory & Gemini Cloud Assist

- **What it is:** A global metadata inventory across orgs, folders, or projects covering GCP resources, IAM/org policies, Access Context Manager policies, and OS inventory runtime data — [T2] [Cloud Asset Inventory overview](https://docs.cloud.google.com/asset-inventory/docs/overview).
- **Key capabilities:**
  - **35-day rolling history:** Query create/update/delete snapshots from any timestamp in the past 35 days (unchanged assets return latest state) — [T2] [Cloud Asset Inventory overview](https://docs.cloud.google.com/asset-inventory/docs/overview).
  - **Search & SQL:** Search across org/folder/project using `search-all-resources` and `search-all-iam-policies`, or query directly with BigQuery SQL — [T2] [Cloud Asset Inventory overview](https://docs.cloud.google.com/asset-inventory/docs/overview).
  - **Export & real-time feeds:** Export snapshots to **BigQuery** or **Cloud Storage** for retention beyond 35 days; subscribe to **Pub/Sub feeds** for real-time asset change notifications — [T2] [Cloud Asset Inventory overview](https://docs.cloud.google.com/asset-inventory/docs/overview).
  - **Policy & move analysis:** Run IAM/Org Policy analyzers ("who has access to what") and `analyze-move` before migrating a project/resource — [T2] [Cloud Asset Inventory overview](https://docs.cloud.google.com/asset-inventory/docs/overview).
- **Consistency caveat:** Cloud Asset Inventory is **not** designed for real-time production control-plane checks where stale data breaks availability or security—call the underlying service API directly when live state is required — [T2] [Cloud Asset Inventory overview](https://docs.cloud.google.com/asset-inventory/docs/overview).
- **Gemini Cloud Assist integration:** Explicitly on the current ACE exam guide for analyzing resources alongside Cloud Asset Inventory — [T1] [ACE-Exam-Guide.md](file:///Users/isaacsimms/Desktop/repos/LabAndLearn/AceCert(CloudEngineerCertFromGoogle)/ACE-Exam-Guide.md). In Cloud Console, Gemini Cloud Assist lets operators query asset metadata in natural language (e.g., publicly exposed buckets, outdated GKE clusters) and suggest IAM/Org Policy or Terraform remediations — [T2] [Gemini Cloud Assist overview](https://docs.cloud.google.com/gemini/docs/cloud-assist/overview).

```bash
# Search resources and IAM policies across an entire organization
gcloud asset search-all-resources --scope=organizations/ORG_ID \
  --asset-types="compute.googleapis.com/Instance" --query="state=RUNNING"

gcloud asset search-all-iam-policies --scope=organizations/ORG_ID \
  --query="policy:roles/owner"

# Export snapshot (within last 35 days) to BigQuery or Cloud Storage
gcloud asset export --organization=ORG_ID --content-type=resource \
  --bigquery-table="projects/audit-proj/datasets/cai_ds/tables/assets"
```

---

### 8. Cloud Billing: Accounts, Linking, Roles, Budgets, and Exports

#### Billing Account Mental Model
- **Relationship to hierarchy:** A Cloud Billing account accrues costs and routes them to a **Google payments account** — [T2] [Cloud Billing concepts](https://docs.cloud.google.com/billing/docs/concepts).
  - **1 project → at most 1 billing account** (linking a project to a new billing account moves it off the old one; unlinking or linking to a closed account **shuts down paid resources**) — [T2] [gcloud billing projects link](https://docs.cloud.google.com/sdk/gcloud/reference/billing/projects/link).
  - **1 billing account → many projects**, including projects across **multiple organizations** (as long as the user has linking permissions on both the billing account and target projects) — [T2] [Cloud Billing concepts](https://docs.cloud.google.com/billing/docs/concepts).
- **Account types** — [T2] [Cloud Billing concepts](https://docs.cloud.google.com/billing/docs/concepts):
  - **Self-serve (online):** Auto-paid via credit card or bank account (Postpay or Prepay).
  - **Invoiced (offline):** Monthly invoice for eligible enterprises.
  - **Subaccounts:** Used by resellers on invoiced billing to segregate customer invoices, IAM, and exports under a parent billing account.

#### Billing IAM Roles (Separation of Duties)
Billing roles live on the **Organization** or **Billing Account** (except `projectManager` on the project) and are separate from Google payments center permissions — [T2] [Overview of Cloud Billing access control](https://docs.cloud.google.com/billing/docs/how-to/billing-access):

| Role | Scope | What it allows |
| --- | --- | --- |
| `roles/billing.creator` | Org | Create new self-serve billing accounts |
| `roles/billing.admin` | Org / Billing Account | Full billing account control (payment methods, exports, budgets, linking, IAM) — **cannot create** new billing accounts |
| `roles/billing.costsManager` | Org / Billing Account | Manage budgets, view costs, configure **cost** BigQuery exports (no pricing export, no project linking) |
| `roles/billing.viewer` | Org / Billing Account | Read-only cost/transaction view (finance/auditors) |
| `roles/billing.user` | Org / Billing Account | Link projects to this billing account (pair with `projectCreator` or `billing.projectManager`) |
| `roles/billing.projectManager` | Org / Folder / Project | Link/unlink that project to/from a billing account (requires `roles/billing.user` on target billing account) |

```bash
gcloud billing accounts list
gcloud billing projects describe my-app-prod-01
gcloud billing projects link my-app-prod-01 --billing-account=0X0X0X-0X0X0X-0X0X0X
gcloud billing projects unlink my-app-prod-01
```

#### Budgets, Alerts, and Spend Capping
- **Alerts-only budgets (default):** Scope to a whole billing account, orgs/folders/projects, services, or labels over monthly/quarterly/yearly/custom windows; trigger emails at actual or forecasted spend thresholds (e.g., 50%, 90%, 100%) — [T2] [Create, edit, or delete budgets](https://docs.cloud.google.com/billing/docs/how-to/budgets).
- **CRITICAL — Alerts-only budgets do NOT stop spending:** Reaching 100% triggers notifications only; services keep running and accruing charges — [T2] [Create, edit, or delete budgets](https://docs.cloud.google.com/billing/docs/how-to/budgets).
- **Programmatic cost capping pattern (classic ACE scenario):** Configure the budget to publish notifications to a **Pub/Sub topic** → trigger a **Cloud Run function** (or Cloud Run service) → call the Cloud Billing API to **unlink billing** from the project (or shut down specific VMs/services). Note: unlinking billing stops paid services immediately and risks data/service disruption — [T2] [Create, edit, or delete budgets](https://docs.cloud.google.com/billing/docs/how-to/budgets).
- **Spend cap budgets (newer, narrow scope):** GCP now offers native **spend cap budgets** that automatically pause usage at 100% gross estimated list-price spend. This applies **ONLY** to a **single project + single eligible API service** (`Gemini API`, `Gemini Enterprise Agent Platform / Vertex AI`, `Cloud Run`, `Cloud Run functions`) on a monthly schedule, excluding folders, orgs, labels, and multi-project budgets — [T2] [Spend cap budgets](https://docs.cloud.google.com/billing/docs/how-to/budgets-spend-caps).

```bash
# (corrected 2026-12-19: --filter-projects was projects/PROJECT_NUMBER; source T2, gcloud billing budgets create, https://docs.cloud.google.com/sdk/gcloud/reference/billing/budgets/create)
gcloud billing budgets create \
  --billing-account=0X0X0X-0X0X0X-0X0X0X \
  --display-name="Dev Monthly Cap Alert" \
  --budget-amount=500USD \
  --filter-projects=projects/PROJECT_ID \
  --threshold-rule=percent=0.5 \
  --threshold-rule=percent=0.9 \
  --threshold-rule=percent=1.0,basis=forecasted-spend \
  --notifications-rule-pubsub-topic=projects/my-ops-proj/topics/budget-alerts
```

#### Billing Exports to BigQuery
Enable exports in Console (Billing → Billing export) into a dedicated BigQuery dataset (BigQuery storage/query fees apply); requires `roles/billing.admin` (or `roles/billing.costsManager` for cost exports only) — [T2] [Export Cloud Billing data to BigQuery](https://docs.cloud.google.com/billing/docs/how-to/export-data-bigquery), [T2] [Cloud Billing access control](https://docs.cloud.google.com/billing/docs/how-to/billing-access).

| Export Type | Granularity / Contents | Retroactive Backfill? |
| --- | --- | --- |
| **Standard usage cost** | Account, invoice, service, SKU, project, labels, location, cost, credits | **Multi-region (US/EU) dataset:** current + previous month (up to 5 days). **Regional dataset:** No (forward-only) |
| **Detailed usage cost** | Everything in Standard + **resource-level IDs** (specific VMs, disks; GKE requires enabling GKE cost allocation) | Same as Standard |
| **FOCUS usage cost** *(Preview)* | Detailed cost normalized to FinOps FOCUS open spec | Same as Standard |
| **Pricing data** | Account-specific SKU pricing, tiers, units, discounts | **Never retroactive** (forward-only from enablement) |

---

### 9. High-Yield ACE Exam Pitfalls

1. **Project ID vs. Name vs. Number:** Project ID is globally unique and immutable (never reusable even after deletion); Display Name is mutable and non-unique; Project Number is system-generated.
2. **Default Org permissions:** Creating a traditional org grants `projectCreator` and `billing.creator` to the *entire domain*—you must remove those bindings to enforce centralized provisioning.
3. **IAM vs. Org Policy:** If a question asks how to "prevent anyone—even Project Owners—from creating external IPs or resources outside EU", that is an **Organization Policy**, not IAM.
4. **Org Policy Admin placement:** `roles/orgpolicy.policyAdmin` can only be assigned at the **Organization** level, not directly on a folder or project.
5. **Budgets don't cap spend:** Unless the question specifically targets a single eligible API service's spend cap budget, capping spend requires **Budget → Pub/Sub → Cloud Run / Cloud Run function → disable billing / stop resources**.
6. **Linking a project needs TWO roles:** A user linking an existing project to a billing account needs `roles/billing.projectManager` on the **project** AND `roles/billing.user` on the **billing account** (or `roles/billing.admin`).
7. **Billing export timing & granularity:** Need VM/disk-level cost attribution? Choose **Detailed usage cost** export (not Standard). Enable exports early—regional datasets and Pricing exports never backfill, and multi-region US/EU datasets only backfill back to the start of the previous month.
8. **Cloud Asset Inventory limits:** Only keeps **35 days** of history natively (export to BigQuery/GCS for longer retention) and is **eventually consistent** (not for live production control-plane enforcement).
9. **System limits vs. Quotas:** You can request a **quota** increase (`roles/servicemanagement.quotaAdmin`), never a **system limit** increase.

---

## Recommendation

When studying and practicing ACE Section 1.1 & 1.2, structure hands-on labs around a single **Standalone Organization** (if using a fresh Free Trial account) or a dedicated sandbox folder with two projects (e.g., `dev` and `ops`) linked to one billing account. Practice five core workflows:
- Set a dry-run Org Policy
- Enable and disable APIs
- Inspect quotas via `gcloud quotas`
- Run `gcloud asset search-all-resources`
- Wire a $1 budget to a Pub/Sub topic and enable BigQuery Detailed export

**Tradeoff:** Using a real Free Trial org builds authentic hands-on muscle memory for `gcloud` flags and IAM/billing boundaries, though it requires discipline to tear down resources and avoid accidentally unlinking billing on a project holding active data. Relying solely on Qwiklabs/Google Skills avoids billing risk at the cost of less persistence across org-level configs.

---

## Ruled out

- **Stale exam myth — "Billing exports are never retroactive":** Ruled out as an absolute statement. Current docs confirm multi-region (US/EU) datasets backfill Standard/Detailed/FOCUS cost exports from the start of the previous month, while regional datasets and Pricing exports remain strictly forward-only — [T2] [Export Cloud Billing data to BigQuery](https://docs.cloud.google.com/billing/docs/how-to/export-data-bigquery).
- **Stale exam myth — "You always need Cloud Identity / Google Workspace to get an Organization":** Ruled out. **Standalone organizations** provide an org node without Cloud Identity or a DNS domain for new Free Trial signups — [T2] [Standalone organizations overview](https://docs.cloud.google.com/resource-manager/docs/standalone-organization-overview).
- **Stale exam myth — "Budgets can never pause spending natively":** Narrowly updated. Alerts-only budgets still never auto-cap spend, but **spend cap budgets** now natively pause usage for four specific API services on a single-project monthly scope — [T2] [Spend cap budgets](https://docs.cloud.google.com/billing/docs/how-to/budgets-spend-caps).
- **Sources checked that added no new primary evidence:** Third-party blog summaries returned by web search (`medium.com`, `jayendrapatil.com`, `dev.to`, `stackoverflow.com`) were dropped in favor of the canonical `docs.cloud.google.com` documentation pages verified directly.

---

## Open questions

- **Local CLI verification:** `gcloud` was not installed in this workspace environment, so CLI command synopses were verified against the live `docs.cloud.google.com/sdk/gcloud/reference` pages (T2) rather than local `gcloud --help` execution (T1). In particular, confirm whether `gcloud alpha quotas preferences create` and `gcloud alpha resource-manager liens create` have promoted to GA in the specific SDK version you install locally.
- **Sibling Section 1.1 topics deferred:** Cloud Identity user/group lifecycle management, Workforce Identity Federation, initial VPC networking setup, and Google Cloud Observability provisioning are outside this file's scope (covered in sibling IAM/Networking/Observability docs).
