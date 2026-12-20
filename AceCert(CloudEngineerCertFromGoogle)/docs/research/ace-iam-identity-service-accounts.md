---
question: "For Google Cloud ACE Section 4 (4.1 IAM and 4.2 Service Accounts) plus Section 1.1 Identity (Cloud Identity and Workforce Identity Federation), how do GCP IAM policies, hierarchy inheritance, role types, custom roles, service accounts, impersonation, short-lived credentials, GKE Workload Identity Federation, and Workforce vs. Workload Identity Federation work?"
researched: 2026-12-19
confidence: confident
versions:
  - Google Cloud IAM API: v1 (roles/allow policies) & v2 (deny policies)
  - Google Cloud Organization Policy API: v2 (`orgpolicy.googleapis.com`)
  - Google Cloud CLI (`gcloud`) reference: current online docs (`docs.cloud.google.com/sdk/gcloud/reference`)
  - Google Kubernetes Engine (GKE): Workload Identity Federation for GKE (`svc.id.goog`)
  - Google Cloud ACE Exam Guide: local `ACE-Exam-Guide.md` (Section 1.1, 4.1, 4.2)
---

# GCP IAM, Identity, Service Accounts, and Federation for the ACE Exam

## Answer

GCP authorization rests on a strict top-down hierarchy (**Organization → Folders → Projects → Resources**). **IAM allow policies** are purely additive—children inherit parent grants and cannot revoke them. To enforce guardrails downward, use **IAM deny policies** (who cannot use which permissions) and **Organization Policies** (what resource configurations are prohibited).

Human identities come from **Cloud Identity** (synced or manually provisioned Google accounts) or sync-less **Workforce Identity Federation** (Section 1.1). Non-human identities avoid static JSON keys by using least-privilege **user-managed service accounts**, **impersonation** with short-lived tokens, **Workload Identity Federation** for external apps (Section 4.2), and **Workload Identity Federation for GKE** (`PROJECT_ID.svc.id.goog`) for Kubernetes Pods.

---

## Findings

### 1. Resource Hierarchy, IAM Allow vs. Deny Policies, and Org Policies (Sec 1.1 & 4.1)

* **Hierarchy & additive allow inheritance:** Every GCP resource (except the Organization root) has one parent. An effective allow policy is the **union** of the policy on that resource plus all policies inherited from its ancestors—a child allow policy can only broaden access and **cannot revoke** a grant inherited from a parent. — [T2] [Allow policies](https://docs.cloud.google.com/iam/docs/allow-policies)
* **IAM Deny policies override allow policies:** Attached to an Organization, Folder, or Project and inherited downward, deny policies are always evaluated **before** allow policies. Each deny rule specifies `deniedPrincipals`, `deniedPermissions`, optional `exceptionPrincipals` (break-glass overrides), and an optional `denialCondition`. — [T2] [Deny policies overview](https://docs.cloud.google.com/iam/docs/deny-overview)
* **IAM Deny vs. Organization Policies:** They solve different guardrail problems and work together as defense-in-depth. — [T2] [Organization Policy Service](https://docs.cloud.google.com/organization-policy/overview), [T2] [Deny policies overview](https://docs.cloud.google.com/iam/docs/deny-overview)

| Guardrail | Focus | Scope / Inheritance | Common Exam Examples |
| --- | --- | --- | --- |
| **IAM Allow Policy** | **Who** *can* call **which** permissions | Org, Folder, Project, Resource (additive union down) | Grant `roles/storage.objectViewer` to a group on a project |
| **IAM Deny Policy** | **Who** *cannot* call **which** permissions | Org, Folder, Project (overrides allow down; supports `exceptionPrincipals`) | Block everyone except break-glass admins from deleting Cloud SQL instances |
| **Organization Policy** | **How** resources may be configured (identity-agnostic) | Org, Folder, Project (constraints inherited down) | Block external IPs, restrict regions, `iam.disableServiceAccountKeyCreation` |

**Exact `gcloud` commands (Allow, Deny, Org Policy):** — [T2] [gcloud iam policies create](https://docs.cloud.google.com/sdk/gcloud/reference/iam/policies/create), [T2] [Allow policies](https://docs.cloud.google.com/iam/docs/allow-policies)

```bash
# View a project's allow policy
gcloud projects get-iam-policy PROJECT_ID

# Safely append a single role binding (does not overwrite existing bindings)
gcloud projects add-iam-policy-binding PROJECT_ID \
    --member="group:devs@example.com" \
    --role="roles/viewer"

# Replace the ENTIRE allow policy from a file (caution: overwrites missing bindings!)
gcloud projects set-iam-policy PROJECT_ID policy.json

# Create an IAM deny policy (attachment point uses org ID, folder ID, or project number/ID)
gcloud iam policies create deny-sql-delete \
    --attachment-point="cloudresourcemanager.googleapis.com/projects/PROJECT_NUMBER" \
    --kind=denypolicies \
    --policy-file=deny-policy.json

# Apply an Organization Policy (v2 API)
gcloud org-policies set-policy org-policy.yaml
```

---

### 2. IAM Role Types & Custom Roles (Sec 4.1)

* **Three role types:** — [T2] [IAM roles overview](https://docs.cloud.google.com/iam/docs/roles-overview)
  * **Basic (primitive):** `roles/viewer`, `roles/editor`, `roles/owner`. Coarse, project-wide across almost all services; avoid in production.
  * **Predefined:** Granular, service-specific roles managed and auto-updated by Google (e.g., `roles/storage.objectAdmin`, `roles/compute.instanceAdmin.v1`). Default choice for least privilege.
  * **Custom:** User-defined bundles of specific permissions (`service.resource.verb`). **Not auto-updated by Google** when services add new permissions; you own maintenance.
* **Custom role scope & quotas:** Can be defined at the **Organization** or **Project** level—**never at the Folder level** (to apply a custom role to a folder, define it at the Organization level). Hard limit: **300 custom roles per project** and **300 per organization** (project roles do not count against the org quota). — [T2] [Creating and managing custom roles](https://docs.cloud.google.com/iam/docs/creating-custom-roles)
* **Permission support levels for custom roles:** Every permission has a support level checked via `queryTestablePermissions`: — [T2] [Custom roles permission support](https://docs.cloud.google.com/iam/docs/custom-roles-permissions-support)
  * `SUPPORTED`: Production-ready for custom roles.
  * `TESTING`: Usable, but may behave unexpectedly; not recommended for production.
  * `NOT_SUPPORTED`: Cannot be included in a custom role (creation fails).
* **Custom role launch stages & deletion lifecycle:** — [T1] [IAM REST API v1 Role schema](https://docs.cloud.google.com/iam/docs/reference/rest/v1/roles), [T2] [Creating and managing custom roles](https://docs.cloud.google.com/iam/docs/creating-custom-roles)
  * **Launch stages:** `stage` accepts `ALPHA`, `BETA`, `GA`, `EAP`, `DEPRECATED`, and `DISABLED`. Most stages are informational metadata (note: `ALPHA` omits the `stage` field in API responses), whereas **`DISABLED` actively inactivates all existing bindings** for that role without deleting it.
  * **Deletion lifecycle:** Deleting a custom role starts a **7-day undelete grace period** (the role still counts toward the 300-role quota), followed by up to **30 days** of permanent removal. The Role ID cannot be reused until permanent deletion completes (up to ~44 days total).

**Exact `gcloud` commands (Custom Roles):** — [T2] [gcloud iam roles create](https://docs.cloud.google.com/sdk/gcloud/reference/iam/roles/create), [T2] [Creating and managing custom roles](https://docs.cloud.google.com/iam/docs/creating-custom-roles)

```bash
# Create a project-level custom role inline (use --organization=ORG_ID for org-level)
gcloud iam roles create storageAuditor \
    --project=PROJECT_ID \
    --title="Storage Auditor" \
    --description="Read-only bucket and object metadata" \
    --permissions="storage.buckets.get,storage.buckets.list,storage.objects.get" \
    --stage=GA

# Or create from a YAML file (title, description, stage, includedPermissions)
gcloud iam roles create networkSpecialist \
    --organization=ORG_ID \
    --file=role-definition.yaml

# Disable a custom role (inactivates bindings without deleting)
gcloud iam roles update storageAuditor --project=PROJECT_ID --stage=DISABLED

# Undelete a soft-deleted custom role (must be within 7 days)
gcloud iam roles undelete storageAuditor --project=PROJECT_ID
```

---

### 3. Cloud Identity Provisioning & SSO (Sec 1.1)

* **Cloud Identity** is Google's Identity as a Service (IDaaS) directory. It stores Google-managed user and group identities used to create a GCP Organization and manage IAM via Google Groups. — [T2] [Federating Google Cloud with Active Directory](https://docs.cloud.google.com/architecture/identity/federating-gcp-with-active-directory-introduction)
* **Manual vs. automated provisioning:**
  * **Manual:** Create users/groups individually or via CSV upload in the Google Admin console (suitable for small teams or initial bootstrap). — [T2] [Federating Google Cloud with Active Directory](https://docs.cloud.google.com/architecture/identity/federating-gcp-with-active-directory-introduction)
  * **Automated (on-prem Active Directory / LDAP):** Run **Google Cloud Directory Sync (GCDS)** on a local host to perform scheduled, **one-way** sync of users, groups, and organizational units (OUs) from AD/LDAP into Cloud Identity. — [T2] [Federating Google Cloud with Active Directory](https://docs.cloud.google.com/architecture/identity/federating-gcp-with-active-directory-introduction)
  * **Automated (cloud identity providers / IdPs):** Use native **SCIM / Directory API** auto-provisioning connectors from **Microsoft Entra ID** (*Google Cloud/G Suite Connector*) or **Okta** to push user and group lifecycle changes one-way into Cloud Identity. — [T2] [Federating Google Cloud with Active Directory](https://docs.cloud.google.com/architecture/identity/federating-gcp-with-active-directory-introduction)
* **SAML 2.0 SSO with Cloud Identity:** Provisioning never syncs passwords. Instead, configure a third-party **SAML 2.0** SSO profile in the Google Admin console so authentication (and MFA / conditional access) stays with your corporate IdP. Google supports multi-IdP SSO profiles scoped to OUs or groups. — [T2] [Federating Google Cloud with Active Directory](https://docs.cloud.google.com/architecture/identity/federating-gcp-with-active-directory-introduction)

---

### 4. Workforce vs. Workload Identity Federation (Sec 1.1 vs. Sec 4.2)

Exam trap: the names look nearly identical, but they serve completely different principals and live at different hierarchy levels. — [T2] [Workforce Identity Federation](https://docs.cloud.google.com/iam/docs/workforce-identity-federation), [T2] [Workload Identity Federation](https://docs.cloud.google.com/iam/docs/workload-identity-federation)

| Dimension | Workforce Identity Federation (Sec 1.1) | Workload Identity Federation (Sec 4.2) |
| --- | --- | --- |
| **Who / What authenticates** | **Human users** (employees, contractors, partners) accessing Console, `gcloud`, APIs | **Non-human workloads / apps outside GCP** (AWS, Azure, GitHub Actions, GitLab, on-prem K8s) |
| **Replaces** | Syncing users into Cloud Identity (sync-less federation) | Static, downloadable service account JSON keys |
| **Pool scope** | **Organization-level** (`locations/global/workforcePools/...`) | **Project-level** (`projects/PROJECT_NUMBER/locations/global/workloadIdentityPools/...`) |
| **Protocols / IdPs** | **SAML 2.0** and **OIDC** (Entra ID, Okta, AD FS, Ping, etc.) | **AWS**, **OIDC** (Azure, GitHub, GitLab, K8s), **SAML 2.0** |
| **Principal identifier** | `principal://iam.googleapis.com/locations/global/workforcePools/POOL_ID/subject/SUB` or `principalSet://.../group/GROUP` | `principalSet://iam.googleapis.com/projects/PROJECT_NUMBER/locations/global/workloadIdentityPools/POOL_ID/attribute.ATTR/VAL` |
| **Access pattern** | Direct IAM allow policies on GCP resources | Direct IAM allow policies on resources **or** impersonate a Google Cloud service account (GSA) via `roles/iam.workloadIdentityUser` |

**Exact `gcloud` commands (Workforce Identity Federation — Humans):** — [T2] [gcloud iam workforce-pools create](https://docs.cloud.google.com/sdk/gcloud/reference/iam/workforce-pools/create), [T2] [Workforce Identity Federation](https://docs.cloud.google.com/iam/docs/workforce-identity-federation)

```bash
# 1. Create an org-level workforce pool
gcloud iam workforce-pools create my-workforce-pool \
    --organization=ORG_ID \
    --location=global \
    --display-name="Corporate Workforce Pool"

# 2. Add an OIDC provider (or use create-saml with --idp-metadata-path=metadata.xml)
gcloud iam workforce-pools providers create-oidc my-oidc-idp \
    --workforce-pool=my-workforce-pool \
    --location=global \
    --issuer-uri="https://idp.example.com" \
    --client-id="CLIENT_ID" \
    --client-secret-value="CLIENT_SECRET" \
    --attribute-mapping="google.subject=assertion.sub,google.groups=assertion.groups"

# 3. Grant IAM role to a federated group
gcloud projects add-iam-policy-binding PROJECT_ID \
    --member="principalSet://iam.googleapis.com/locations/global/workforcePools/my-workforce-pool/group/cloud-engineers" \
    --role="roles/viewer"
```

**Exact `gcloud` commands (Workload Identity Federation — External Non-Human Workloads):** — [T2] [gcloud iam workload-identity-pools create](https://docs.cloud.google.com/sdk/gcloud/reference/iam/workload-identity-pools/create), [T2] [Workload Identity Federation](https://docs.cloud.google.com/iam/docs/workload-identity-federation)

```bash
# 1. Create a project-level workload identity pool
gcloud iam workload-identity-pools create github-pool \
    --project=PROJECT_ID \
    --location=global \
    --display-name="GitHub Actions Pool"

# 2. Add an OIDC provider with attribute mapping + condition
gcloud iam workload-identity-pools providers create-oidc github-provider \
    --project=PROJECT_ID \
    --location=global \
    --workload-identity-pool=github-pool \
    --issuer-uri="https://token.actions.githubusercontent.com" \
    --attribute-mapping="google.subject=assertion.sub,attribute.repository=assertion.repository" \
    --attribute-condition="assertion.repository == 'my-org/my-repo'"

# 3. Allow the external workload to impersonate a GSA (or bind directly on a resource)
gcloud iam service-accounts add-iam-policy-binding \
    deployer@PROJECT_ID.iam.gserviceaccount.com \
    --role="roles/iam.workloadIdentityUser" \
    --member="principalSet://iam.googleapis.com/projects/PROJECT_NUMBER/locations/global/workloadIdentityPools/github-pool/attribute.repository/my-org/my-repo"
```

---

### 5. Service Accounts, Permissions *on* a Service Account, and Impersonation (Sec 4.2)

* **Three categories of service accounts (SAs):** — [T2] [Service account types](https://docs.cloud.google.com/iam/docs/service-account-types)
  1. **User-managed (`NAME@PROJECT_ID.iam.gserviceaccount.com`):** Created and owned by you. Best practice: create a dedicated SA per workload with least-privilege roles.
  2. **Default (user-managed, auto-created):** Created when enabling Compute Engine (`PROJECT_NUMBER-compute@developer.gserviceaccount.com`) or App Engine (`PROJECT_ID@appspot.gserviceaccount.com`). Historically auto-granted `roles/editor`, but **organizations created after May 3, 2024 enforce `iam.automaticIamGrantsForDefaultServiceAccounts` by default**, preventing that automatic Editor grant.
  3. **Google-managed Service Agents (`service-PROJECT_NUMBER@gcp-sa-SERVICE.iam.gserviceaccount.com`):** Created and managed by Google so GCP services (e.g., Cloud Build, Pub/Sub, GKE) can act on project resources. You cannot create keys for or delete service agents.
* **Service accounts are both an identity AND a resource:** You grant roles *to* a service account (what the SA can access) AND grant roles *on* a service account (who can attach or impersonate that SA). — [T2] [Service account overview](https://docs.cloud.google.com/iam/docs/service-account-overview), [T2] [Manage access to service accounts](https://docs.cloud.google.com/iam/docs/service-account-permissions)

| Role Granted *on* a Service Account | Key Permission | What It Allows |
| --- | --- | --- |
| **`roles/iam.serviceAccountUser`** | `iam.serviceAccounts.actAs` | **Attach** the SA to a GCP resource (Compute Engine VM, Cloud Run service, GKE node) or run jobs as that SA. |
| **`roles/iam.serviceAccountTokenCreator`** | `iam.serviceAccounts.getAccessToken` (plus `signBlob`, `signJwt`, `getOpenIdToken`) | **Impersonate** the SA directly via IAM Credentials API to mint short-lived tokens without static JSON keys. |
| **`roles/iam.workloadIdentityUser`** | `iam.serviceAccounts.getAccessToken` (federated) | Allow a federated external workload or GKE Kubernetes ServiceAccount to impersonate the GSA. |

* **Impersonation & short-lived credentials vs. static JSON keys:**
  * Static JSON keys are long-lived, non-expiring secrets that leak easily; block their creation org-wide with the **`constraints/iam.disableServiceAccountKeyCreation`** org policy. — [T2] [Service account impersonation](https://docs.cloud.google.com/iam/docs/service-account-impersonation)
  * Impersonation uses the IAM Credentials API (`iamcredentials.googleapis.com`) to mint short-lived OAuth 2.0 access tokens. Default lifetime is **1 hour (3600s)**; you can request up to **12 hours (43200s)** with `--lifetime` only if **`constraints/iam.allowServiceAccountCredentialLifetimeExtension`** permits it for that service account. — [T2] [Create short-lived credentials](https://docs.cloud.google.com/iam/docs/create-short-lived-credentials-direct)
* **Compute Engine best practice:** Attach a dedicated user-managed SA with `--scopes=cloud-platform` (full OAuth scope) and control actual permissions strictly via IAM roles on the SA rather than legacy VM access scopes. — [T2] [Service account overview](https://docs.cloud.google.com/iam/docs/service-account-overview)

**Exact `gcloud` commands (Service Accounts & Impersonation):** — [T2] [Service account impersonation](https://docs.cloud.google.com/iam/docs/service-account-impersonation), [T2] [Create short-lived credentials](https://docs.cloud.google.com/iam/docs/create-short-lived-credentials-direct)

```bash
# Create a user-managed service account
gcloud iam service-accounts create app-worker \
    --display-name="App Worker SA"

# Grant the SA a least-privilege role on the project
gcloud projects add-iam-policy-binding PROJECT_ID \
    --member="serviceAccount:app-worker@PROJECT_ID.iam.gserviceaccount.com" \
    --role="roles/storage.objectViewer"

# Attach the SA to a Compute Engine VM (caller needs roles/iam.serviceAccountUser on the SA)
gcloud compute instances create worker-vm \
    --zone=us-central1-a \
    --service-account="app-worker@PROJECT_ID.iam.gserviceaccount.com" \
    --scopes=cloud-platform

# Grant a user permission ON the SA to impersonate it
gcloud iam service-accounts add-iam-policy-binding \
    app-worker@PROJECT_ID.iam.gserviceaccount.com \
    --member="user:alice@example.com" \
    --role="roles/iam.serviceAccountTokenCreator"

# Impersonate for one command, or mint a short-lived token (default 1h; max 12h with org policy)
gcloud storage ls --impersonate-service-account="app-worker@PROJECT_ID.iam.gserviceaccount.com"
gcloud auth print-access-token \
    --impersonate-service-account="app-worker@PROJECT_ID.iam.gserviceaccount.com" \
    --lifetime=3600s

# Or impersonate persistently in gcloud config (unset when done)
gcloud config set auth/impersonate_service_account app-worker@PROJECT_ID.iam.gserviceaccount.com
gcloud config unset auth/impersonate_service_account
```

---

### 6. Workload Identity Federation for GKE (Sec 4.2)

* **How it works:** GKE binds Kubernetes ServiceAccounts (KSAs) to Google Cloud IAM using a project-managed workload identity pool named **`PROJECT_ID.svc.id.goog`**. A **GKE Metadata Server** running on each node (`GKE_METADATA`) intercepts Pod metadata requests and exchanges the Pod's KSA token via the Security Token Service (STS) for short-lived Google Cloud credentials—no static JSON keys stored in Kubernetes Secrets. — [T2] [Workload Identity Federation for GKE](https://docs.cloud.google.com/kubernetes-engine/docs/how-to/workload-identity)
* **Autopilot vs. Standard:** **GKE Autopilot enables Workload Identity Federation by default** (no cluster/node-pool flags needed). On **GKE Standard**, you must enable `--workload-pool=PROJECT_ID.svc.id.goog` on the cluster and `--workload-metadata=GKE_METADATA` on node pools. — [T2] [Workload Identity Federation for GKE](https://docs.cloud.google.com/kubernetes-engine/docs/how-to/workload-identity)
* **Two authorization patterns (know both for ACE!):** — [T2] [Workload Identity Federation for GKE](https://docs.cloud.google.com/kubernetes-engine/docs/how-to/workload-identity)
  1. **Direct IAM access (Google's current recommendation where supported):** Grant IAM roles directly to the KSA's federated `principal://` identifier on the target resource. Eliminates creating/managing an intermediate GSA.
  2. **GSA impersonation (classic pattern & 100% API compatibility):** Required when calling APIs that do not yet accept direct federated principals—or when the exam explicitly asks how to *"use a Google Cloud service account with a GKE application."* Annotate the KSA with `iam.gke.io/gcp-service-account` and bind `roles/iam.workloadIdentityUser` on the GSA.

**Exact `gcloud` & `kubectl` commands (GKE Workload Identity Federation):** — [T2] [Workload Identity Federation for GKE](https://docs.cloud.google.com/kubernetes-engine/docs/how-to/workload-identity)

```bash
# Standard cluster setup (skip in Autopilot, where it is enabled by default)
gcloud container clusters create my-cluster \
    --region=us-central1 \
    --workload-pool=PROJECT_ID.svc.id.goog

# Enable GKE Metadata Server on an existing Standard node pool
gcloud container node-pools update my-node-pool \
    --cluster=my-cluster \
    --region=us-central1 \
    --workload-metadata=GKE_METADATA

# --- Pattern A: Direct IAM access (no GSA required) ---
gcloud projects add-iam-policy-binding PROJECT_ID \
    --role="roles/storage.objectViewer" \
    --member="principal://iam.googleapis.com/projects/PROJECT_NUMBER/locations/global/workloadIdentityPools/PROJECT_ID.svc.id.goog/subject/ns/NAMESPACE/sa/KSA_NAME"

# --- Pattern B: GSA impersonation (required when using a GSA with GKE) ---
# 1. Allow the KSA to impersonate the GSA
gcloud iam service-accounts add-iam-policy-binding \
    my-gsa@PROJECT_ID.iam.gserviceaccount.com \
    --role="roles/iam.workloadIdentityUser" \
    --member="serviceAccount:PROJECT_ID.svc.id.goog[NAMESPACE/KSA_NAME]"

# 2. Annotate the Kubernetes ServiceAccount
kubectl annotate serviceaccount KSA_NAME \
    --namespace=NAMESPACE \
    iam.gke.io/gcp-service-account=my-gsa@PROJECT_ID.iam.gserviceaccount.com
```

---

## Recommendation

For ACE exam mastery and real-world GCP architecture, default to these decision heuristics—each turns on an explicit operational tradeoff:

* **Cloud Identity + GCDS/SCIM vs. Workforce Identity Federation:** Choose **Cloud Identity** when users also need Google Workspace, Cloud Identity device management, or native Google Groups. Choose **Workforce Identity Federation** when an enterprise wants sync-less, GCP-only access for employees or contractors managed solely in Entra ID, Okta, or AD FS (tradeoff: zero sync infrastructure vs. no Workspace or native Google account features).
* **Predefined vs. Custom Roles:** Always start with **Predefined roles** and create **Custom roles** only when no predefined role satisfies least privilege (tradeoff: tighter permission boundaries vs. ongoing manual maintenance since custom roles never auto-update).
* **GKE Direct IAM vs. GSA Impersonation:** In production, prefer **Direct IAM** (`principal://...svc.id.goog/subject/ns/.../sa/...`) to eliminate GSA sprawl, falling back to **GSA impersonation** (`roles/iam.workloadIdentityUser` + KSA annotation) for APIs with federation limits. For the ACE exam specifically, memorize **both**—Section 4.2 explicitly lists *"Use a Google Cloud service account with a GKE application,"* which directly tests Pattern B.

---

## Ruled out

* **Basic roles (`Owner`/`Editor`/`Viewer`) in production:** Ruled out by Google's least-privilege guidance; they grant overly broad cross-service permissions.
* **Revoking parent allow policies via child allow policies:** Impossible in GCP IAM; allow policies are strictly additive. Use **IAM Deny policies** (permission/principal guardrails) or restructure the folder/project hierarchy instead.
* **Folder-level custom roles:** Not supported by GCP IAM; define shared custom roles at the Organization level.
* **Static downloadable service account JSON keys:** Ruled out as an anti-pattern whenever impersonation, attached service accounts, or Workload Identity Federation can be used; enforce `constraints/iam.disableServiceAccountKeyCreation`.
* **Restricting Compute Engine VM access with legacy OAuth scopes instead of IAM roles:** Superseded by setting `--scopes=cloud-platform` and enforcing least privilege through IAM roles bound to a dedicated user-managed service account.
* **Local `gcloud` CLI execution (`gcloud --help`):** Checked locally (`which gcloud`), not installed in this environment; CLI syntax was verified directly against `docs.cloud.google.com/sdk/gcloud/reference/` instead.

---

## Open questions

* **Live exam phrasing on GKE Workload Identity Federation:** Because Google updated its documentation to recommend direct KSA IAM bindings while the ACE exam guide (Sec 4.2) still phrases the objective as *"Use a Google Cloud service account with a GKE application,"* live exam questions may test either the classic GSA impersonation flow (`iam.gke.io/gcp-service-account` + `roles/iam.workloadIdentityUser`) or the newer direct `principal://` flow—study both.
* **Per-API limits on direct federated principals:** Google documents that certain products/APIs do not support direct `principal://` / `principalSet://` bindings for Workload or Workforce Identity Federation and require GSA impersonation; the exact supported-product matrix evolves continuously and should be checked per service before designing a direct-federation workload.
