# Lab 06 — Configurable Dual-Region GCS (Turbo Replication), Cloud KMS CMEK, Lifecycle & V4 Signed URLs

- **ACE Exam Blueprint:** Section 2.2 (*Cloud Storage classes & multi-region/dual-region redundancy*), Section 3.2 (*Object security, Lifecycle management, Soft Delete, Versioning, CMEK & storage cost factors*), Section 4.2 (*Keyless V4 Signed URLs via SA impersonation*)
- **Mode:** Deploy & Operate
- **Estimated Time:** 45 minutes
- **Estimated Ephemeral Cost:** `~$0.15` (1 Cloud KMS CryptoKey version @ $0.06/mo prorated/scheduled for 24h destruction + tiny Dual-Region GCS objects — destroy promptly when finished)

---

## Architecture & Scenario

Your compliance team requires an encrypted audit-vault bucket in the United States that:
1. Pins data strictly inside **`us-central1` and `us-east1`** (Configurable Dual-Region) with a **15-minute Recovery Point Objective (RPO) SLA** (**Turbo Replication**, `rpo = "ASYNC_TURBO"`).
2. Encrypts all objects with a **Customer-Managed Encryption Key (CMEK)** in **Cloud KMS** (`location = "us"`, matching the dual-region `US` container), authorizing the project's **Cloud Storage Service Agent** with `roles/cloudkms.cryptoKeyEncrypterDecrypter`.
3. Enforces **Uniform Bucket-Level Access (UBLA)**, **Public Access Prevention**, **Object Versioning**, **7-day Soft Delete**, and **Object Lifecycle Management** (`30d → NEARLINE`, `90d → COLDLINE`, `30d noncurrent → Delete`).
4. Shares individual objects temporarily with external auditors (who have no Google account) via **keyless V4 Signed URLs** signed through `iamcredentials.googleapis.com` (`signBlob`), without creating static JSON key files.

```text
  Cloud KMS (`location = "us"`)
  +---------------------------------------------------------+
  | KeyRing: ace-lab-06-ring-*  (non-deletable, $0 empty)   |
  | CryptoKey: ace-lab-06-key-* (destroy_scheduled = 86400s)|
  +----------------------------+----------------------------+
                               | roles/cloudkms.cryptoKeyEncrypterDecrypter
                               | granted to GCS Service Agent:
                               | service-<PROJ_NUM>@gs-project-accounts...
                               v
  Configurable Dual-Region GCS Bucket (`gs://ace-lab-06-vault-*`)
  +-------------------------------------------------------------------+
  | Location: US  |  Placement: [US-CENTRAL1, US-EAST1]               |
  | RPO: ASYNC_TURBO (15-min SLA) | UBLA: ON | PAP: enforced          |
  | Versioning: ON | Soft Delete: 7d | Lifecycle: Std->Near->Cold->Del|
  +-------------------------------------------------------------------+
           ^                                           ^
           | ADC + Impersonation (`signer-sa`)         | Unauthenticated HTTPS GET
           | (`roles/iam.serviceAccountTokenCreator`)  | (Time-boxed V4 Signed URL)
           +--------------------+----------------------+
                                |
                   `app/gcs_ops.py` & `gcloud storage`
```

---

## Prerequisites

```bash
cd "$(git rev-parse --show-toplevel)/AceCert(CloudEngineerCertFromGoogle)/labs"
source _shared/env.sh
cd "${LABS_DIR}/lab-06-storage-gcs-kms-lifecycle"
```

---

## Step 1 — Provision Cloud KMS CMEK & Dual-Region Bucket

```bash
cd terraform
terraform init
terraform apply
```

Export outputs into shell variables:

```bash
export BUCKET_NAME="$(terraform output -raw bucket_name)"
export KMS_KEY_ID="$(terraform output -raw kms_crypto_key_id)"
export GCS_AGENT="$(terraform output -raw gcs_service_agent_email)"
export SIGNER_SA="$(terraform output -raw signer_sa_email)"
export USER_EMAIL="$(gcloud config get-value account)"
cd ..
```

---

## Step 2 — Operational Tasks

### Task A: Inspect CMEK, Service Agent Authorization, Dual-Region Placement & Lifecycle
1. Run `gcloud storage buckets describe "gs://${BUCKET_NAME}"` and verify:
   - `location: US` with `custom_placement_config.data_locations: [US-CENTRAL1, US-EAST1]`
   - `rpo: ASYNC_TURBO`
   - `default_kms_key` matches `${KMS_KEY_ID}`
   - `uniform_bucket_level_access: true` and `public_access_prevention: enforced`
2. Run `gcloud kms keys get-iam-policy "${KMS_KEY_ID}"` and confirm the project's Cloud Storage Service Agent (`${GCS_AGENT}`) holds `roles/cloudkms.cryptoKeyEncrypterDecrypter`.

### Task B: Authorize Keyless V4 URL Signing on `signer-sa`
Grant your user account (`user:${USER_EMAIL}`) the predefined IAM role **on** `${SIGNER_SA}` that allows calling `iam.serviceAccounts.signBlob` and minting short-lived tokens—so both `gcloud storage sign-url --impersonate-service-account` and [`app/gcs_ops.py`](./app/gcs_ops.py) can sign V4 URLs without downloading a private key file!

### Task C: Run the End-to-End Python Storage Client (`app/gcs_ops.py`)
Execute `app/gcs_ops.py` to:
1. Validate CMEK, Dual-Region placement, `ASYNC_TURBO`, UBLA, Versioning, and Lifecycle metadata.
2. Upload `reports/audit-trail.txt` **v1** and overwrite it with **v2**, verifying CMEK encryption and noncurrent generation tracking.
3. Mint a **keyless V4 Signed URL** via `${SIGNER_SA}` and perform an unauthenticated HTTP `GET` to prove external read access succeeds despite `public_access_prevention = "enforced"`.
4. Delete the live object and **restore** noncurrent generation **v1** back to live status.
5. Attempt a legacy object-level ACL mutation and prove **UBLA** rejects it.

```bash
../.venv/bin/python app/gcs_ops.py \
  --project "${PROJECT_ID}" \
  --bucket "${BUCKET_NAME}" \
  --signer-sa "${SIGNER_SA}"
```

### Task D: Inspect Noncurrent vs. Soft-Deleted Generations via `gcloud storage`
On a **Versioning-enabled** bucket, deleting the live object transitions that version to **noncurrent**, whereas deleting a specific `#<GENERATION>` sends that generation into the **7-day Soft Delete** retention window! Practice both with `gcloud storage`:
```bash
# 1. List all live + noncurrent object versions
gcloud storage ls --all-versions --long "gs://${BUCKET_NAME}/reports/**"

# 2. Delete one specific noncurrent generation (#GENERATION) to trigger Soft Delete, then list it
NONCURRENT_URI="$(gcloud storage ls --all-versions "gs://${BUCKET_NAME}/reports/audit-trail.txt" | head -n 1)"
gcloud storage rm "${NONCURRENT_URI}"
gcloud storage ls --soft-deleted "gs://${BUCKET_NAME}/reports/**"

# 3. Also test generating a 30-minute keyless Signed URL directly from gcloud:
gcloud storage sign-url "gs://${BUCKET_NAME}/reports/audit-trail.txt" \
  --duration=30m \
  --http-verb=GET \
  --impersonate-service-account="${SIGNER_SA}"
```

---

## Progressive Hints (No Spoilers)

<details>
<summary>Hint 1 — Task B: Which role on `signer-sa` enables keyless `signBlob`?</summary>

Recall from Lab 01 Task A which predefined IAM role granted *on* a service account (`gcloud iam service-accounts add-iam-policy-binding --help`) bundles `iam.serviceAccounts.getAccessToken` and `iam.serviceAccounts.signBlob` (`roles/iam.serviceAccountTokenCreator`).
</details>

---

## Step 3 — Automated Verification & Evidence Receipt

```bash
../.venv/bin/python verify.py
```

### Optional Console Screenshot Checklist
1. `evidence/01-gcs-dual-region-turbo-cmek.png` — **Cloud Storage → Buckets → `ace-lab-06-vault-*` → Configuration** showing Dual-region (`US-CENTRAL1`, `US-EAST1`), Turbo replication (`15-minute RPO`), Customer-managed key, and Uniform access control.
2. `evidence/02-gcs-lifecycle-and-versions.png` — **Cloud Storage → Buckets → `ace-lab-06-vault-*` → Lifecycle** (or **Objects** with *Live and noncurrent objects* toggled on).

---

## Step 4 — Cost-Safe Teardown & Cloud KMS KeyRing Note

> **Important Cloud KMS Lifecycle Behavior:** By Google Cloud design, **Cloud KMS KeyRings can never be deleted**—not even by Project Owners or Terraform. During `terraform destroy`, Terraform removes the bucket, IAM bindings, and `CryptoKey` state entry while scheduling active CryptoKey versions for destruction after `destroy_scheduled_duration = "86400s"` (24 hours, the GCP minimum). Once destroyed, **empty KeyRings and destroyed key versions cost $0.00/month**, and Lab 06's `random_id` suffix prevents any naming conflict on future runs!

```bash
cd terraform
terraform destroy
cd ..

../.venv/bin/python verify.py --destroy-check
../.venv/bin/python ../_shared/audit_orphans.py
```

Review **[`SOLUTION.md`](./SOLUTION.md)** for exact commands and **ACE Exam Takeaways** covering Storage Classes, Autoclass vs. Lifecycle, Bucket Lock, and File/HPC Storage (`Filestore` vs. `NetApp Volumes` vs. `Managed Lustre`).
