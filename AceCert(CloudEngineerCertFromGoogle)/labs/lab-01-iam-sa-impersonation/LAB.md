# Lab 01 — IAM Custom Roles, Conditions & Keyless Service Account Impersonation

- **ACE Exam Blueprint:** Section 4.1 (*IAM policies, role types, custom roles*), Section 4.2 (*Service accounts, least privilege, permissions ON a service account, impersonation & short-lived credentials*) + Section 1.1/1.2 Governance & Billing IAM Callouts
- **Mode:** Break/Fix + Operate
- **Estimated Time:** 45 minutes
- **Estimated Ephemeral Cost:** `< $0.05` (IAM, 2 tiny GCS objects, 1 Secret Manager secret version — destroy immediately after verification)

---

## Architecture & Scenario

Your security team outlawed downloadable service account JSON keys across all workloads. An application benchmark tool ([`app/iam_probe.py`](./app/iam_probe.py)) runs locally using **Application Default Credentials (ADC)** and uses the **IAM Credentials API** (`iamcredentials.googleapis.com`) to mint short-lived (1-hour) OAuth 2.0 access tokens for two dedicated service accounts:

```text
+-----------------------------------+
| Your macOS Terminal (User ADC)    |
|  gcloud auth application-default  |
+-----------------+-----------------+
                  |  IAM Credentials API (short-lived token, 0 JSON keys)
                  |  [BUG 1: Missing token-minting IAM binding ON each SA!]
        +---------+---------+
        |                   |
        v                   v
+---------------+   +---------------+
|   reader-sa   |   |   writer-sa   |
+-------+---+---+   +-------+-------+
        |   |               |
        |   |               | 4) Upload objects to gs://ace-lab-01-iam-*/
        |   |               |    [BUG 3: Over-privileged with roles/storage.admin!]
        |   |               |
        |   +---------------+-----------------------+
        | 1) Custom Role:   |                       | 3) Read secret payload
        |    list/get meta  |                       |    [BUG 2: Missing binding!]
        | 2) Conditional    |                       |
        |    Object Viewer  |                       |
        |    (public-reports|                       |
        |     prefix only)  |                       |
        v                   v                       v
+-----------------------------------+    +----------------------------------+
| GCS Bucket (UBLA + PAP Enforced)  |    | Secret Manager                   |
|  - public-reports/q4-summary.txt  |    |  - ace-lab-01-secret-<suffix>    |
|  - confidential/payroll.txt       |    +----------------------------------+
+-----------------------------------+
```

### What Terraform Provisions (Including 3 Intentional Defects)
1. **Custom IAM Role** (`aceLab01StorageAuditor_<suffix>`): Allows `storage.buckets.get` and `storage.objects.list` (metadata only, no object payload reads).
2. **Conditional Predefined Role**: Grants `reader-sa` `roles/storage.objectViewer` on the bucket **with a CEL IAM Condition** restricting reads strictly to `public-reports/*` (`confidential/payroll.txt` must return `403`).
3. **Defect 1 (Impersonation Failure):** Neither `reader-sa` nor `writer-sa` grants your user identity permission *on* the service account to mint short-lived access tokens.
4. **Defect 2 (Missing Secret Access):** `reader-sa` cannot read `ace-lab-01-secret-<suffix>` in Secret Manager.
5. **Defect 3 (Violated Least Privilege):** `writer-sa` only needs to upload new objects, yet was granted `roles/storage.admin` on the bucket (allowing it to inspect/modify bucket IAM policies and delete arbitrary data).

---

## Prerequisites

Complete [`00-setup.md`](../00-setup.md) first, then load your environment in this terminal:

```bash
cd "$(git rev-parse --show-toplevel)/AceCert(CloudEngineerCertFromGoogle)/labs"
source _shared/env.sh
cd "${LABS_DIR}/lab-01-iam-sa-impersonation"
```

---

## Step 1 — Deploy Baseline Infrastructure

```bash
cd terraform
terraform init
terraform apply
```

Capture the Terraform outputs into shell variables for quick CLI operations:

```bash
export BUCKET_NAME="$(terraform output -raw bucket_name)"
export SECRET_ID="$(terraform output -raw secret_id)"
export READER_SA="$(terraform output -raw reader_sa_email)"
export WRITER_SA="$(terraform output -raw writer_sa_email)"
export CUSTOM_ROLE_ID="$(terraform output -raw custom_role_id)"
export USER_EMAIL="$(gcloud config get-value account)"
cd ..
```

---

## Step 2 — Observe the Failures with `app/iam_probe.py`

Run the keyless Python probe right now before changing anything:

```bash
../.venv/bin/python app/iam_probe.py \
  --project "${PROJECT_ID}" \
  --bucket "${BUCKET_NAME}" \
  --secret "${SECRET_ID}" \
  --reader-sa "${READER_SA}" \
  --writer-sa "${WRITER_SA}"
```

Observe how every probe fails initially with a `RefreshError` (`Permission 'iam.serviceAccounts.getAccessToken' denied on resource`). Also inspect the custom role and bucket IAM policy to understand what Terraform deployed:

```bash
gcloud iam roles describe "${CUSTOM_ROLE_ID}" --project="${PROJECT_ID}"
gcloud storage buckets get-iam-policy "gs://${BUCKET_NAME}"
```

---

## Step 3 — Break/Fix & Operational Tasks

Resolve all three IAM defects using **`gcloud`** (do **not** create or download any static service account JSON keys—`verify.py` explicitly checks that zero user-managed keys exist!).

### Task A: Enable Keyless Service Account Impersonation
Grant your active user (`user:${USER_EMAIL}`) the exact predefined IAM role **directly on both `reader-sa` and `writer-sa`** required to mint short-lived OAuth 2.0 access tokens.

Test from the CLI once applied:
```bash
gcloud storage ls "gs://${BUCKET_NAME}" --impersonate-service-account="${READER_SA}"
```

### Task B: Grant Resource-Scoped Secret Payload Access to `reader-sa`
Grant `reader-sa` the predefined least-privilege role required to access secret payload versions **strictly on `${SECRET_ID}`** (not project-wide!).

### Task C: Enforce Least Privilege on `writer-sa`
`writer-sa` should only be able to **create/upload new objects** in `gs://${BUCKET_NAME}` without reading existing confidential files, deleting objects, or reading bucket IAM policies:
1. Remove the overly broad `roles/storage.admin` binding for `writer-sa` from `gs://${BUCKET_NAME}`.
2. Grant `writer-sa` the least-privilege predefined role for creating new objects on `gs://${BUCKET_NAME}`.

### Task D: Re-run `iam_probe.py` Until All 5 Probes Pass
Re-run `app/iam_probe.py` from Step 2. All 5 scenarios must report `[PASS]`, proving:
- `reader-sa` reads `public-reports/q4-summary.txt` (`200`)
- `reader-sa` is blocked by the IAM Condition on `confidential/payroll.txt` (`403`)
- `reader-sa` reads the Secret Manager payload (`200`)
- `writer-sa` uploads `public-reports/probe-upload.txt` (`200`)
- `writer-sa` is denied `storage.buckets.getIamPolicy` (`403`)

---

## Progressive Hints (No Spoilers)

<details>
<summary>Hint 1 — Task A: Which role grants impersonation ON a service account?</summary>

Remember that a service account is **both an identity and a resource**. Don't bind impersonation at the project root if you only want to impersonate two specific SAs—use `gcloud iam service-accounts add-iam-policy-binding <SA_EMAIL>`. Also distinguish `roles/iam.serviceAccountUser` (attaching an SA to a VM/Cloud Run service via `actAs`) from the role that grants `iam.serviceAccounts.getAccessToken` for short-lived token minting.
</details>

<details>
<summary>Hint 2 — Task B: Resource-level IAM on Secret Manager</summary>

Check `gcloud secrets add-iam-policy-binding --help`. You want the predefined role whose sole job is reading secret version payloads (`secretmanager.versions.access`), not administering secret metadata (`roles/secretmanager.admin`) or only viewing secret names (`roles/secretmanager.viewer`).
</details>

<details>
<summary>Hint 3 — Task C: Modifying bucket-level IAM bindings</summary>

Use `gcloud storage buckets remove-iam-policy-binding` to strip `roles/storage.admin` from `serviceAccount:${WRITER_SA}`, and `gcloud storage buckets add-iam-policy-binding` to attach the role that permits creating objects (`storage.objects.create`) without `get`/`delete`/`getIamPolicy`. Note: IAM policy propagation can take 5–15 seconds before `iam_probe.py` reflects the removal.
</details>

---

## Step 4 — Automated Verification & Evidence Receipt

Run `verify.py` to audit your live GCP IAM policies, confirm zero static keys were created, execute all 5 live impersonation probes, and write a timestamped completion receipt to [`evidence/receipt.md`](./evidence/):

```bash
../.venv/bin/python verify.py
```

### Optional Console Screenshot Checklist
Before tearing down, capture 1–2 high-signal screenshots into `evidence/` (re-run `verify.py` afterwards if you want checkmarks `[x]` recorded in `receipt.md`):
1. `evidence/01-sa-permissions-tab.png` — **IAM & Admin → Service Accounts → `ace-lab-01-reader-*` → Permissions** showing your user granted the short-lived token-minting role directly *on* the service account (and zero keys under the *Keys* tab).
2. `evidence/02-bucket-conditional-iam.png` — **Cloud Storage → Buckets → `ace-lab-01-iam-*` → Permissions** showing the IAM Condition badge on `reader-sa` and the downgraded least-privilege object-upload role on `writer-sa`.

---

## Step 5 — Cost-Safe Teardown & Orphan Audit

Destroy all Lab 01 infrastructure and confirm a clean sandbox project:

```bash
cd terraform
terraform destroy
cd ..

# Confirm all Lab 01 resources are gone and append teardown proof to evidence/receipt.md
../.venv/bin/python verify.py --destroy-check

# Run full project-wide orphan resource audit
../.venv/bin/python ../_shared/audit_orphans.py
```

After completing the lab (or if you get stuck), review **[`SOLUTION.md`](./SOLUTION.md)** for exact commands, root-cause explanations, and critical **ACE Exam Callouts** on Organization Policies and Cloud Billing IAM roles.
