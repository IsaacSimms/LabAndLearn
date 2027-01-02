# Decision Matrix: IAM, Organization Hierarchy, Identity & Cloud Billing (ACE Folder 03)

> **Study Flow:** Review these decision trees, comparison tables, and trap contrasts first. **Close this guide before opening [drill.md](./drill.md)** so you test active recall under closed-book exam conditions.

---

## 1. Visual Decision Trees

### Tree 1: Access Policy & Guardrail Selector (Allow vs. Deny vs. Org Policy vs. Custom Role)

```mermaid
flowchart TD
    A1["Start: Need to control access or enforce a guardrail"] --> A2{"Controlling WHO calls permissions or HOW resources are configured?"}
    A2 -->|"HOW resources are configured (IPs, regions, SA keys)"| A3["Organization Policy (constraints/...)"]
    A3 --> A4["Holds even against Project Owners; child CAN override; delegate roles/orgpolicy.policyAdmin at Org level only (scope via IAM Condition + Tags)"]
    A2 -->|"WHO can or cannot call IAM permissions"| A5{"Granting access or blocking inherited access?"}
    A5 -->|"Blocking access (overrides Allow across hierarchy)"| A6["IAM Deny Policy (Org, Folder, or Project)"]
    A6 --> A7["Evaluated before Allow; supports exceptionPrincipals for break-glass; child cannot bypass parent Deny"]
    A5 -->|"Granting access (strictly additive downward)"| A8{"Does a Predefined role satisfy least privilege?"}
    A8 -->|"Yes"| A9["Predefined Role (Google-managed, auto-updated)"]
    A8 -->|"No (tighter bundle needed)"| A10{"Used across multiple projects or a folder?"}
    A10 -->|"Yes"| A11["Organization-level Custom IAM Role (never Folder-level)"]
    A10 -->|"No (single project only)"| A12["Project-level Custom IAM Role (cannot share across projects)"]
```

### Tree 2: Identity & Federation Selector (Humans vs. External Apps vs. GKE Pods)

```mermaid
flowchart TD
    I1["Start: Who or what needs to authenticate to GCP?"] --> I2{"Human users or non-human workloads?"}
    I2 -->|"Human users (Console, gcloud, APIs)"| I3{"Need Cloud Identity, Google Workspace, or native Google Groups?"}
    I3 -->|"No: sync-less login from Entra ID, Okta, or SAML/OIDC IdP"| I4["Workforce Identity Federation (Org-level pool)"]
    I3 -->|"Yes: Google-managed identities in Cloud Identity"| I5{"Where do users currently live?"}
    I5 -->|"On-prem Active Directory or LDAP"| I6["Cloud Identity + GCDS (one-way sync into Cloud Identity) + SAML 2.0 SSO"]
    I5 -->|"Cloud IdP (Entra ID or Okta)"| I7["Cloud Identity + SCIM/Directory API auto-provisioning + SAML 2.0 SSO"]
    I5 -->|"Small team or initial bootstrap"| I8["Cloud Identity manual creation or CSV import"]
    I2 -->|"Non-human workloads (apps, CI/CD, containers)"| I9{"Running inside GKE or outside GCP?"}
    I9 -->|"Outside GCP (GitHub Actions, GitLab, AWS, Azure, on-prem)"| I10["Workload Identity Federation (Project-level pool; zero static JSON keys)"]
    I9 -->|"Pods inside GKE"| I11["Workload Identity Federation for GKE (PROJECT_ID.svc.id.goog)"]
    I11 --> I12{"Direct IAM supported by target API or GSA required?"}
    I12 -->|"Direct IAM (no GSA needed)"| I13["Bind role on resource to principal://.../svc.id.goog/subject/ns/NS/sa/KSA"]
    I12 -->|"GSA impersonation (100% API compatibility)"| I14["Two-way handshake: roles/iam.workloadIdentityUser on GSA + annotate KSA with iam.gke.io/gcp-service-account"]
```

### Tree 3: Service Account Role & Credential Selector

```mermaid
flowchart TD
    S1["Start: Managing or using a Service Account (SA)"] --> S2{"Defining what the SA accesses, or who can manage/use the SA?"}
    S2 -->|"What the SA can access (SA as identity)"| S3["Grant least-privilege role TO the SA on the target resource or project"]
    S2 -->|"Who can attach, impersonate, or manage the SA (SA as resource)"| S4{"What exact action does the caller perform?"}
    S4 -->|"Attach SA to VM, Cloud Run, GKE node, or job (actAs)"| S5["roles/iam.serviceAccountUser on the SA"]
    S4 -->|"Mint short-lived OAuth or OIDC tokens directly (impersonation)"| S6["roles/iam.serviceAccountTokenCreator on the SA (--impersonate-service-account; 1h default, up to 12h with org policy)"]
    S4 -->|"Federated external workload or GKE KSA impersonating GSA"| S7["roles/iam.workloadIdentityUser on the GSA"]
    S4 -->|"Create, update, or delete service accounts"| S8["roles/iam.serviceAccountAdmin (does NOT grant actAs or key creation)"]
    S4 -->|"Create or manage static JSON keys (discouraged)"| S9["roles/iam.serviceAccountKeyAdmin (block org-wide via constraints/iam.disableServiceAccountKeyCreation)"]
```

### Tree 4: Billing Roles, Reporting & Cost-Control Selector

```mermaid
flowchart TD
    B1["Start: Billing access, reporting, or cost-control need"] --> B2{"Billing roles/linking, invoice/reporting, or spend control?"}
    B2 -->|"Delegate billing roles or link a project"| B10{"What billing action is needed?"}
    B10 -->|"Link existing project to existing billing account"| B11["Two-sided: roles/billing.projectManager (project) + roles/billing.user or billing.admin (billing account)"]
    B10 -->|"Create new billing account + link existing project"| B12["roles/billing.creator (Org; auto-grants billing.admin on new account) + roles/billing.projectManager (project)"]
    B10 -->|"Manage budgets and cost BQ exports (no linking)"| B13["roles/billing.costsManager (vs. roles/billing.viewer for read-only)"]
    B2 -->|"Single consolidated invoice across multiple Orgs"| B3["Link projects from all Orgs to ONE Cloud Billing Account (independent of Orgs; no project migration)"]
    B2 -->|"Unified SQL reporting or per-VM/disk attribution"| B4["BigQuery Billing Export (Detailed usage cost for resource IDs; multi-region US/EU dataset for prior-month backfill; does NOT merge invoices)"]
    B2 -->|"Controlling or capping spend"| B5{"Preventative resource cap or dollar spend threshold?"}
    B5 -->|"Hard preventative usage cap (vCPUs, IPs, API rate)"| B6["Cloud Quotas (lower project/regional quotas; roles/servicemanagement.quotaAdmin)"]
    B5 -->|"Dollar spend threshold"| B7{"Single project + single eligible API (Gemini API, Vertex AI, Cloud Run, Cloud Run functions) on monthly schedule?"}
    B7 -->|"Yes: native auto-pause at 100% gross list-price spend"| B8["Native Spend Cap Budget (no custom code required)"]
    B7 -->|"No: multi-service, Compute/GKE/BQ, multi-project, folder, or org"| B9["Standard Budget (alerts only; NEVER stops spend) + Pub/Sub + Cloud Run / Cloud Run function to unlink billing or stop workloads"]
```

---

## 2. Side-by-Side Comparison Matrices

### Resource Hierarchy, Allow vs. Deny vs. Organization Policy

| Dimension | IAM Allow Policy | IAM Deny Policy (v2) | Organization Policy (`constraints/...`) |
| --- | --- | --- | --- |
| **Governs** | **Who** *can* call **which** permissions | **Who** *cannot* call **which** permissions | **How** resources may be configured (identity-agnostic) |
| **Attachment levels** | Org, Folder, Project, Resource | Org, Folder, Project | Org, Folder, Project |
| **Inheritance** | Strictly **additive** (union) downward | Inherited downward; **always overrides Allow** at any level | Inherited downward; **can be overridden** at child node |
| **Can child relax parent?** | **No** (cannot revoke inherited parent Allow) | **No** (use `exceptionPrincipals` in the Deny rule itself) | **Yes** (replaces parent by default; legacy list with `inheritFromParent: true` merges with Deny winning; `restoreDefault: true` resets) |
| **Stops Project Owners?** | No | **Yes** (unless in `exceptionPrincipals`) | **Yes** |
| **Admin delegation rule** | Grant IAM admin role at target node | `roles/iam.denyAdmin` at Org/Folder/Project | `roles/orgpolicy.policyAdmin` **ONLY at Organization level** (scope to a folder via IAM Condition + Tags) |

**Hierarchy & Bootstrap Quick Facts:**
- **Structure:** `Organization -> Folders (up to 10 levels deep, max 300 direct child folders/parent) -> Projects -> Resources`. Every node below Org has exactly one parent.
- **Project identifiers:** **Project Name** (mutable, not unique) | **Project ID** (immutable, globally unique, 6–30 chars, never reusable even after deletion) | **Project Number** (immutable, system-generated). Deleted projects have a **30-day soft-delete** window; **project liens** block deletion.
- **Domain-backed Org (Cloud Identity / Workspace):** On creation, `domain:example.com` automatically receives **`roles/resourcemanager.projectCreator`** and **`roles/billing.creator`** at the Org level (NOT `roles/resourcemanager.organizationAdmin`). Super Admin delegates `organizationAdmin`, who should revoke those broad domain bindings. New orgs also enforce the default security baseline (including disabling automatic `roles/editor` grants on default SAs post–May 3, 2024).
- **Standalone Organization:** Domainless Org auto-created for new Free Trial accounts (no Cloud Identity or verified DNS domain required). Creator gets `roles/cloudowner.admin` (Organization Owner) and `roles/resourcemanager.organizationAdmin`. Supports Folders, Org Policies, and federated org owners.

---

### IAM Role Types & Custom Role Lifecycle

| Feature | Basic (Primitive) | Predefined | Custom |
| --- | --- | --- | --- |
| **Examples** | `roles/viewer`, `roles/editor`, `roles/owner` | `roles/storage.objectViewer`, `roles/compute.instanceAdmin.v1` | `organizations/ORG_ID/roles/myAuditRole`, `projects/PROJ_ID/roles/myRole` |
| **Maintenance** | Google-managed (too broad for prod) | Google-managed, **auto-updated** (default choice) | **User-managed** (NOT auto-updated when APIs change) |
| **Where created** | Built-in | Built-in | **Organization** or **Project ONLY** (NEVER Folder; project custom roles cannot be shared across projects) |
| **Quota / Limits** | — | — | **300** per project + **300** per org; permissions must be `SUPPORTED` (or `TESTING`, avoid in prod); `NOT_SUPPORTED` fails creation |
| **Lifecycle / Delete** | — | — | `--stage=DISABLED` actively suspends all bindings without deleting; `--stage=DEPRECATED` is **informational only**; deleted roles have a **7-day** undelete window (Role ID locked up to ~44 days until permanent purge) |

---

### Identity & Federation 4-Way Matrix

| Dimension | Cloud Identity + GCDS / SCIM | Workforce Identity Federation (Sec 1.1) | Workload Identity Federation (Sec 4.2) | Workload Identity Federation for GKE (Sec 4.2) |
| --- | --- | --- | --- | --- |
| **Principal type** | Human users (Google-managed accounts) | **Human users** (external IdP, sync-less) | **Non-human apps / CI/CD outside GCP** | **Kubernetes Pods inside GKE** |
| **Identity source** | On-prem AD/LDAP (**GCDS** one-way sync) or Entra ID/Okta (**SCIM**); auth via SAML 2.0 SSO | External **OIDC** or **SAML 2.0** IdP (Entra ID, Okta, AD FS, Ping) | **AWS**, **OIDC** (GitHub Actions, GitLab, Azure, K8s), **SAML 2.0** | Kubernetes ServiceAccount (`KSA`) in GKE namespace |
| **Pool scope** | Cloud Identity directory (Org-wide) | **Organization-level** (`locations/global/workforcePools/...`) | **Project-level** (`projects/NUM/locations/global/workloadIdentityPools/...`) | Project-managed **`PROJECT_ID.svc.id.goog`** |
| **Sync into Cloud Identity?** | **Yes** (GCDS/SCIM pushes users/groups; never syncs passwords) | **No** (zero directory sync; no Google Workspace/Groups) | **No** (eliminates static SA JSON keys) | **No** (eliminates static SA JSON keys in K8s Secrets) |
| **How access is granted** | IAM bindings to `user:` / `group:` | IAM bindings to `principal://.../workforcePools/...` or `principalSet://.../group/...` | Direct IAM on resource OR `roles/iam.workloadIdentityUser` on GSA | **Direct IAM** (`principal://...svc.id.goog/subject/ns/NS/sa/KSA`) OR **GSA two-way handshake** (`roles/iam.workloadIdentityUser` on GSA to `serviceAccount:PROJECT_ID.svc.id.goog[NS/KSA]` + KSA annotation `iam.gke.io/gcp-service-account`) |
| **Key setup prerequisite** | Google Admin console + GCDS host / SCIM connector | Org-level workforce pool + OIDC/SAML provider | Project-level pool + provider + attribute mapping/condition | **Autopilot:** enabled by default. **Standard:** `--workload-pool=PROJECT_ID.svc.id.goog` + node pool `--workload-metadata=GKE_METADATA` |

---

### Service Account Types & Roles Granted *on* a Service Account

**Three SA Categories:**
1. **User-managed (`NAME@PROJECT_ID.iam.gserviceaccount.com`):** Dedicated least-privilege SA per workload. On GCE VMs, attach a dedicated user-managed SA with `--scopes=cloud-platform` and enforce least privilege strictly via IAM roles.
2. **Default (`PROJECT_NUMBER-compute@developer.gserviceaccount.com`, `PROJECT_ID@appspot.gserviceaccount.com`):** Historically auto-granted `roles/editor`; organizations created after **May 3, 2024** enforce `constraints/iam.automaticIamGrantsForDefaultServiceAccounts` by default.
3. **Google-managed Service Agents (`service-PROJECT_NUMBER@gcp-sa-SERVICE.iam.gserviceaccount.com`):** Let GCP services (GKE, Cloud Build, Pub/Sub, MIGs) operate on your project; cannot be deleted or have keys created—do not revoke their Service Agent roles.

| Role Granted *on* a Service Account (SA as Resource) | Core Permission | Exact Use Case | Exam Trap / Boundary |
| --- | --- | --- | --- |
| **`roles/iam.serviceAccountUser`** | `iam.serviceAccounts.actAs` | **Attach / run** a GCP resource (VM, Cloud Run, GKE node, Scheduler job) as that SA | Does **NOT** allow direct `--impersonate-service-account` token minting |
| **`roles/iam.serviceAccountTokenCreator`** | `iam.serviceAccounts.getAccessToken` (+ `signBlob`, `signJwt`, `getOpenIdToken`) | **Impersonate** SA directly via IAM Credentials API for short-lived tokens (no JSON keys) | Default lifetime **1h (`3600s`)**; up to **12h (`43200s`)** ONLY if `constraints/iam.allowServiceAccountCredentialLifetimeExtension` allows it |
| **`roles/iam.workloadIdentityUser`** | Federated `getAccessToken` | Allow federated external workload or GKE KSA to impersonate a GSA | Must pair with KSA annotation (`iam.gke.io/gcp-service-account`) on GKE |
| **`roles/iam.serviceAccountAdmin`** | `iam.serviceAccounts.create/delete/update` | Manage SA lifecycle (create, rename, disable, delete) | Does **NOT** grant `actAs` or static key creation |
| **`roles/iam.serviceAccountKeyAdmin`** | `iam.serviceAccountKeys.create/delete` | Create/manage static downloadable JSON keys | **Discouraged** anti-pattern; block org-wide with `constraints/iam.disableServiceAccountKeyCreation` |

---

### Cloud Billing IAM Roles (Separation of Duties)

| Role | Where Granted | Can Do | Cannot Do (Exam Boundary) |
| --- | --- | --- | --- |
| **`roles/billing.creator`** | Organization | Create new self-serve Cloud Billing accounts (auto-grants `roles/billing.admin` on the new account) | Cannot link projects by itself without project-side role |
| **`roles/billing.admin`** | Org / Billing Account | Full control of existing billing account: payment methods, budgets, **all** BQ exports (cost + pricing), project linking, billing IAM | **Cannot create** new billing accounts |
| **`roles/billing.costsManager`** | Org / Billing Account | Manage **budgets**, view costs, configure **cost** BigQuery exports | **Cannot** link/unlink projects, manage payment methods, or configure Pricing export |
| **`roles/billing.viewer`** | Org / Billing Account | Read-only view of costs, invoices, transactions | Cannot edit budgets, exports, or link projects |
| **`roles/billing.user`** | Org / Billing Account | Link projects to this billing account | Cannot link an existing project alone—needs `roles/billing.projectManager` (or `projectCreator` for new projects) on the project side |
| **`roles/billing.projectManager`** | Org / Folder / Project | Link/unlink that project to/from a billing account | Must ALSO hold `roles/billing.user` (or `roles/billing.admin`) on the target billing account |

---

### Cost-Control & Reporting 4-Way Matrix

| Mechanism | Primary Purpose | Stops Spend Automatically? | Scope & Key Constraints |
| --- | --- | --- | --- |
| **Standard Budget (Alerts-Only)** | Email / Pub/Sub alerts at actual or forecasted thresholds | **NO** (alerts only; pair with Pub/Sub -> Cloud Run / Cloud Run function to unlink billing or stop workloads) | Billing account, Org, Folder, Project, Services, Labels; monthly/quarterly/yearly/custom |
| **Cloud Quotas** | **Hard preventative usage caps** (allocation, rate, concurrent) | **Yes** (blocks resource creation / API calls above limit) | Usually per-project (or per-region in project); adjustable via `roles/servicemanagement.quotaAdmin` (unlike fixed **System Limits**) |
| **Native Spend Cap Budget** | **Auto-pause** usage at 100% gross estimated list-price spend (no custom code) | **Yes** (native pause at 100%) | **ONLY** single project + single eligible API (**Gemini API**, **Vertex AI**, **Cloud Run**, or **Cloud Run functions**) on a **monthly** schedule |
| **BigQuery Billing Export** | SQL cost analytics & chargeback (**Standard** vs **Detailed** resource-level IDs) | **NO** (reporting only; does **NOT** merge invoices) | Multi-region (`US`/`EU`) dataset backfills current + prior month; regional dataset and **Pricing** export are strictly forward-only |

---

## 3. Exam Trigger Word -> Instant Answer

| Exam Trigger Phrase | Instant Answer |
| --- | --- |
| *"Prevent anyone—even Project Owners—from using external IPs / deploying outside EU / creating SA keys"* | **Organization Policy** (`constraints/compute.vmExternalIpAccess`, `constraints/gcp.resourceLocations`, `constraints/iam.disableServiceAccountKeyCreation`) |
| *"Delegate Org Policy management for a single folder"* | Grant **`roles/orgpolicy.policyAdmin` at the Organization level** + **IAM Condition using Tags** |
| *"Block a group that inherited a parent folder Allow role from deleting resources in one child project"* | **IAM Deny Policy** on that project (Allow cannot revoke inherited parent Allow) |
| *"Unexpected shadow projects & billing accounts right after creating a domain-backed Org"* | Remove default **`domain:example.com`** bindings for **`roles/resourcemanager.projectCreator`** and **`roles/billing.creator`** at the Org root |
| *"Org hierarchy + Org Policies without Cloud Identity or verified DNS domain (Free Trial)"* | **Standalone Organization** |
| *"Custom IAM role shared across multiple projects in a folder"* | Create at **Organization** level (never Folder; project custom roles aren't shareable) |
| *"Suspend custom role bindings temporarily without deleting"* | `gcloud iam roles update ... --stage=DISABLED` (NOT `DEPRECATED`) |
| *"Recover an accidentally deleted custom IAM role"* | `gcloud iam roles undelete` within **7 days** |
| *"Human employees in Entra ID / Okta sign in to GCP with ZERO Cloud Identity sync"* | **Workforce Identity Federation** (Org-level pool) |
| *"Sync on-prem Active Directory / LDAP into Cloud Identity for Google Workspace + Groups"* | **Google Cloud Directory Sync (GCDS)** + SAML 2.0 SSO |
| *"GitHub Actions / GitLab / AWS / Azure workload accesses GCP without JSON keys"* | **Workload Identity Federation** (Project-level pool) |
| *"GKE Pod accesses GCP using a Google Cloud service account (no K8s Secrets)"* | **Workload Identity Federation for GKE**: `roles/iam.workloadIdentityUser` on GSA to `serviceAccount:PROJECT.svc.id.goog[NS/KSA]` + KSA annotation `iam.gke.io/gcp-service-account` |
| *"Attach SA to VM / Cloud Run fails with `actAs` denied"* | Grant **`roles/iam.serviceAccountUser`** **on the SA** |
| *"Run local `gcloud` as an SA with short-lived tokens (no JSON keys)"* | Grant **`roles/iam.serviceAccountTokenCreator`** **on the SA** + `--impersonate-service-account` |
| *"Impersonation token `--lifetime` > 1 hour (up to 12h) fails"* | Allow SA in **`constraints/iam.allowServiceAccountCredentialLifetimeExtension`** Org Policy |
| *"Create a NEW billing account and link an EXISTING project"* | Confirm **`roles/billing.projectManager`** on the project (creating the billing account via `roles/billing.creator` auto-grants `roles/billing.admin` on it) |
| *"Consolidate two separate GCP Organizations onto ONE invoice immediately"* | **Link projects from both Orgs to one Cloud Billing account** (do NOT migrate orgs; BigQuery export does not merge invoices) |
| *"Attribute spend down to individual VMs, disks, and GKE namespaces in BigQuery"* | **Detailed usage cost** billing export into a **multi-region (`US`/`EU`)** BigQuery dataset (+ GKE cost allocation) |
| *"Automatically pause a single-project Gemini API / Cloud Run sandbox at $X/month without code"* | **Native Spend Cap Budget** (single project + single eligible API + monthly) |
| *"Stop total spend across Compute Engine, GKE, and BigQuery at $X/month"* | **Standard Budget -> Pub/Sub -> Cloud Run / Cloud Run function** to unlink billing or stop resources (+ **Quotas** to prevent runaway usage) |

---

## 4. Don't Confuse These (High-Yield Trap Contrasts)

1. **`roles/orgpolicy.policyAdmin` placement vs. policy target:** You can *enforce* an Organization Policy on a Folder or Project, **but `roles/orgpolicy.policyAdmin` can ONLY be granted at the Organization level** (use IAM Conditions + Tags to scope delegation to a folder).
2. **Domain-backed Org bootstrap defaults:** Creating a traditional Org grants `roles/resourcemanager.projectCreator` and `roles/billing.creator` to `domain:example.com`—it does **NOT** grant `roles/resourcemanager.organizationAdmin` to domain users.
3. **Custom IAM role scope, stage & recovery:** Custom roles live at **Org or Project ONLY** (never Folder); **`--stage=DISABLED`** actively blocks bindings whereas **`--stage=DEPRECATED`** is informational only; deleted custom roles have a **7-day** undelete window (not 30 days—30 days is for soft-deleted *Projects*).
4. **`add-iam-policy-binding` vs. `set-iam-policy`:** `add-iam-policy-binding` safely appends one binding; `set-iam-policy` **replaces the entire allow policy** and wipes omitted bindings unless you `get-iam-policy`, preserve all existing bindings + `etag`, and update cleanly.
5. **Workforce vs. GCDS vs. Workload Identity:** **Workforce** (Org pool) = sync-less **human** users from Entra ID/Okta; **GCDS** = syncs on-prem AD/LDAP **into Cloud Identity**; **Workload** (Project pool) = **non-human** external apps/CI/CD.
6. **GKE Workload Identity handshake vs. `serviceAccountKeyAdmin` / node SA:** Never grant `roles/iam.serviceAccountKeyAdmin` or attach workload roles to the shared GKE node SA. GSA-based GKE Workload Identity requires BOTH sides: IAM binding (`roles/iam.workloadIdentityUser` on the GSA to `serviceAccount:PROJECT.svc.id.goog[NS/KSA]`) AND Kubernetes annotation (`iam.gke.io/gcp-service-account=<GSA>`). *(Note: GKE node image pulls from Artifact Registry DO use the node SA with `roles/artifactregistry.reader`—don't confuse kubelet image pulls with Pod runtime access!)*
7. **`serviceAccountUser` vs. `serviceAccountTokenCreator`:** `serviceAccountUser` (`actAs`) is for **attaching/deploying** a resource to run as the SA; `serviceAccountTokenCreator` is for **impersonating** the SA directly to mint short-lived tokens (`--impersonate-service-account`).
8. **Creating a new billing account vs. linking to an existing one:** Linking to an *existing* billing account needs `roles/billing.projectManager` (project) + `roles/billing.user` or `billing.admin` (billing account). Creating a *new* billing account auto-grants `roles/billing.admin` on it, so you must confirm `roles/billing.projectManager` on the existing project (and `roles/billing.creator` at Org level to create the account).
9. **Single invoice vs. BigQuery Billing Export:** BigQuery export consolidates **reporting/SQL analytics**—it does **NOT** merge invoices. Billing accounts are independent of Organizations: attach one billing account to projects in multiple Organizations for a single invoice.
10. **Standard Budgets vs. Native Spend Cap Budgets:** Standard budgets **never** stop spend (require Pub/Sub + Cloud Run / function). Native **Spend Cap Budgets** DO auto-pause at 100%, **but ONLY** for a single project + single eligible API (`Gemini API`, `Vertex AI`, `Cloud Run`, `Cloud Run functions`) on a monthly schedule. Never fall for "budgets can never pause natively under any circumstance" OR "use a spend cap budget for a multi-service Compute/BigQuery project."

---

## 5. High-Signal `gcloud` CLI Patterns

### IAM Allow, Safe Edits & Deny Policies

```bash
# Safely append one binding (never overwrites existing bindings)
gcloud projects add-iam-policy-binding PROJECT_ID \
  --member="group:devs@example.com" \
  --role="roles/viewer"

# Safe read-modify-write workflow if using set-iam-policy (preserve existing bindings + etag!)
gcloud projects get-iam-policy PROJECT_ID --format=json > policy.json
# Edit policy.json keeping existing bindings and etag, then apply:
gcloud projects set-iam-policy PROJECT_ID policy.json

# Create an IAM Deny policy on a project (or organizations/ORG_ID, folders/FOLDER_ID)
gcloud iam policies create deny-bucket-delete \
  --attachment-point="cloudresourcemanager.googleapis.com/projects/PROJECT_NUMBER" \
  --kind=denypolicies \
  --policy-file=deny-policy.json
```

### Custom IAM Roles & Lifecycle Stages

```bash
# Create an Organization-level custom role (shareable across folders/projects)
gcloud iam roles create storageAuditor \
  --organization=ORG_ID \
  --title="Storage Auditor" \
  --permissions="storage.buckets.get,storage.buckets.list,storage.objects.get" \
  --stage=GA

# Suspend all bindings immediately without deleting the role
gcloud iam roles update storageAuditor --organization=ORG_ID --stage=DISABLED

# Recover a soft-deleted custom role (must be within 7 days)
gcloud iam roles undelete storageAuditor --organization=ORG_ID
```

### Service Accounts, Attachment, Impersonation & GKE Workload Identity

```bash
# Create dedicated user-managed SA and attach to VM with full cloud-platform scope (IAM controls access)
gcloud iam service-accounts create worker-sa --display-name="Worker SA"
gcloud compute instances create worker-vm --zone=us-central1-a \
  --service-account="worker-sa@PROJECT_ID.iam.gserviceaccount.com" \
  --scopes=cloud-platform

# Grant impersonation permission ON the SA (SA as resource)
gcloud iam service-accounts add-iam-policy-binding \
  worker-sa@PROJECT_ID.iam.gserviceaccount.com \
  --member="user:alice@example.com" \
  --role="roles/iam.serviceAccountTokenCreator"

# Impersonate for one command or mint short-lived token (1h default; max 12h with org policy)
gcloud storage ls --impersonate-service-account="worker-sa@PROJECT_ID.iam.gserviceaccount.com"
gcloud auth print-access-token \
  --impersonate-service-account="worker-sa@PROJECT_ID.iam.gserviceaccount.com" \
  --lifetime=3600s

# GKE Standard prerequisites (already enabled by default on Autopilot)
gcloud container clusters update CLUSTER_NAME --region=us-central1 \
  --workload-pool=PROJECT_ID.svc.id.goog
gcloud container node-pools update POOL_NAME --cluster=CLUSTER_NAME --region=us-central1 \
  --workload-metadata=GKE_METADATA

# GKE two-way handshake (GSA impersonation)
gcloud iam service-accounts add-iam-policy-binding \
  app-gsa@PROJECT_ID.iam.gserviceaccount.com \
  --role="roles/iam.workloadIdentityUser" \
  --member="serviceAccount:PROJECT_ID.svc.id.goog[NAMESPACE/KSA_NAME]"
kubectl annotate serviceaccount KSA_NAME --namespace=NAMESPACE \
  iam.gke.io/gcp-service-account=app-gsa@PROJECT_ID.iam.gserviceaccount.com
```

### Organization Policies, Billing & Quotas

```bash
# Inspect effective Org Policy on a project, apply YAML, or reset child override
gcloud org-policies describe constraints/compute.vmExternalIpAccess \
  --project=PROJECT_ID --effective
gcloud org-policies set-policy org-policy.yaml
gcloud org-policies reset constraints/compute.vmExternalIpAccess --project=PROJECT_ID

# Link project to billing account and create a Pub/Sub-wired budget
gcloud billing projects link PROJECT_ID --billing-account=0X0X0X-0X0X0X-0X0X0X
gcloud billing budgets create \
  --billing-account=0X0X0X-0X0X0X-0X0X0X \
  --display-name="Prod Monthly Alert" \
  --budget-amount=1000USD \
  --filter-projects=projects/PROJECT_ID \
  --threshold-rule=percent=0.8 \
  --threshold-rule=percent=1.0,basis=forecasted-spend \
  --notifications-rule-pubsub-topic=projects/OPS_PROJ/topics/budget-alerts

# Inspect Cloud Quotas across services
gcloud quotas info list --service=compute.googleapis.com --project=PROJECT_ID
```
