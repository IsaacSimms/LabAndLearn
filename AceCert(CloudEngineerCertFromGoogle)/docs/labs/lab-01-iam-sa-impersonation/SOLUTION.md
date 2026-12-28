# Lab 01 — Solution Guide & ACE Exam Takeaways

> **Spoiler Warning:** Try solving [`LAB.md`](./LAB.md) using its progressive hints before reading below.

---

## Root-Cause Diagnosis

Inspecting the initial state reveals three classic IAM misconfigurations:

```bash
# 1. Inspect who is allowed to impersonate reader-sa / writer-sa (initially empty!)
gcloud iam service-accounts get-iam-policy "${READER_SA}" --project="${PROJECT_ID}"
gcloud iam service-accounts get-iam-policy "${WRITER_SA}" --project="${PROJECT_ID}"

# 2. Inspect Secret Manager resource policy (initially empty!)
gcloud secrets get-iam-policy "${SECRET_ID}" --project="${PROJECT_ID}"

# 3. Inspect GCS bucket IAM policy (writer-sa has overly broad roles/storage.admin!)
gcloud storage buckets get-iam-policy "gs://${BUCKET_NAME}"
```

1. **Defect 1:** `iamcredentials.googleapis.com` requires `iam.serviceAccounts.getAccessToken` **on** the target service account resource (`roles/iam.serviceAccountTokenCreator`). Without it, ADC cannot exchange your user identity for a short-lived SA access token.
2. **Defect 2:** Secret Manager follows default-deny unless an ancestor or secret-level allow policy grants `roles/secretmanager.secretAccessor`.
3. **Defect 3:** `roles/storage.admin` grants `storage.buckets.getIamPolicy`, `storage.buckets.setIamPolicy`, and `storage.objects.delete`. An ingest-only writer needs only `roles/storage.objectCreator`.

---

## Exact Fix Commands

> **Prerequisite Shell Context:** Run the commands below from `docs/labs/lab-01-iam-sa-impersonation/` with `_shared/env.sh` sourced and the `Step 1` Terraform output variables exported.

```bash
# Task A: Grant keyless impersonation (Service Account Token Creator) ON both SAs
gcloud iam service-accounts add-iam-policy-binding "${READER_SA}" \
  --project="${PROJECT_ID}" \
  --member="user:${USER_EMAIL}" \
  --role="roles/iam.serviceAccountTokenCreator"

gcloud iam service-accounts add-iam-policy-binding "${WRITER_SA}" \
  --project="${PROJECT_ID}" \
  --member="user:${USER_EMAIL}" \
  --role="roles/iam.serviceAccountTokenCreator"

# Task B: Grant resource-scoped Secret Accessor strictly on the target secret
gcloud secrets add-iam-policy-binding "${SECRET_ID}" \
  --project="${PROJECT_ID}" \
  --member="serviceAccount:${READER_SA}" \
  --role="roles/secretmanager.secretAccessor"

# Task C: Replace roles/storage.admin on writer-sa with least-privilege roles/storage.objectCreator
gcloud storage buckets remove-iam-policy-binding "gs://${BUCKET_NAME}" \
  --member="serviceAccount:${WRITER_SA}" \
  --role="roles/storage.admin"

gcloud storage buckets add-iam-policy-binding "gs://${BUCKET_NAME}" \
  --member="serviceAccount:${WRITER_SA}" \
  --role="roles/storage.objectCreator"

# Wait ~10s for IAM eventual consistency, then verify:
../.venv/bin/python app/iam_probe.py \
  --project "${PROJECT_ID}" \
  --bucket "${BUCKET_NAME}" \
  --secret "${SECRET_ID}" \
  --reader-sa "${READER_SA}" \
  --writer-sa "${WRITER_SA}"

../.venv/bin/python verify.py
```

---

## High-Yield ACE Exam Takeaways

### 1. Permissions *ON* a Service Account (Section 4.2)
A service account is simultaneously an **identity** (principal in resource policies) and a **resource** (has its own IAM policy):

| Role Granted *ON* the SA | Key Permission | When to Choose on ACE |
| --- | --- | --- |
| `roles/iam.serviceAccountUser` | `iam.serviceAccounts.actAs` | **Attaching** an SA to a Compute Engine VM, Cloud Run service, or GKE node pool. |
| `roles/iam.serviceAccountTokenCreator` | `iam.serviceAccounts.getAccessToken`, `signBlob` | **Direct impersonation** (`--impersonate-service-account`, ADC short-lived tokens, keyless Signed URLs). |
| `roles/iam.workloadIdentityUser` | Federated `getAccessToken` | Allowing an external OIDC/AWS workload or **GKE Kubernetes ServiceAccount** to impersonate the GSA. |

### 2. Custom IAM Roles Lifecycle & Scope (Section 4.1)
- Custom roles can be defined at the **Project** or **Organization** level—**never at the Folder level** (define at the Org level to bind on a Folder).
- Google **never auto-updates** custom roles when services add new permissions; prefer **Predefined roles** whenever one fits.
- Setting `--stage=DISABLED` immediately deactivates all bindings using that custom role without deleting it. Deleting a custom role enters a **7-day undelete window** + up to **30 days** permanent purge (~37–44 days before the `role_id` can be reused).

### 3. Org-Level Governance Callout: IAM vs. Organization Policies (Section 1.1 & 4.1)
*(Why we cover this as an exam callout: personal Gmail projects lack an Organization/Folder node, unless provisioned as a fresh Free Trial Standalone Organization.)*
- **IAM Allow policies** are purely **additive** down `Organization -> Folder -> Project -> Resource`. A child allow policy can **never** revoke a permission granted higher up.
- **IAM Deny policies** override IAM Allow policies downward (governs *who* cannot use *which* permissions, with optional `exceptionPrincipals`).
- **Organization Policies** govern *how resources may be configured* regardless of IAM roles—even blocking Project Owners (e.g., `constraints/compute.vmExternalIpAccess`, `constraints/gcp.resourceLocations`, `constraints/iam.disableServiceAccountKeyCreation`).
- **Classic ACE Trap:** Even when enforcing an Organization Policy constraint on a specific **Folder** (e.g., `folders/production`), the role **`roles/orgpolicy.policyAdmin` can ONLY be granted at the Organization level**—never directly on a Folder or Project!

```bash
# Exam CLI recognition (requires an Organization resource):
gcloud organizations add-iam-policy-binding ORG_ID \
  --member="group:platform-sec@example.com" \
  --role="roles/orgpolicy.policyAdmin"

gcloud org-policies set-policy folder-vm-no-ext-ip.yaml
```

### 4. Cloud Billing IAM Roles & Cross-Org Consolidation Callout (Section 1.2)
- **Linking an existing project to a billing account requires permissions on BOTH sides:**
  1. On the **Project**: `roles/billing.projectManager` (*Project Billing Manager*) or `roles/owner`.
  2. On the **Billing Account**: `roles/billing.user` (*Billing Account User*) or `roles/billing.admin` (*Billing Account Administrator*).
- **Creating a new billing account trap:** Creating a new self-serve billing account requires `roles/billing.creator` at the Organization level and automatically grants you `roles/billing.admin` on that new billing account—so the prerequisite role you must verify beforehand on an existing project is **`roles/billing.projectManager`**!
- **Single Invoice Across Two Merging Organizations:** Cloud Billing accounts live *alongside* Organizations, not trapped inside one Org. To get a **single consolidated invoice** across two GCP Organizations immediately, **attach one Organization's Cloud Billing account to the projects in the other Organization**. Exporting both billing accounts to BigQuery consolidates *analytics queries*, **not** invoices!
- **Workforce vs. Workload Identity Federation:**
  - **Workforce Identity Federation** (Section 1.1, Org-level pool) = **Human users** (employees/contractors via Okta/Entra SAML/OIDC without syncing into Cloud Identity).
  - **Workload Identity Federation** (Section 4.2, Project-level pool) = **Non-human apps/workloads** (GitHub Actions, AWS, Azure, on-prem K8s, GKE Pods without static JSON keys).
