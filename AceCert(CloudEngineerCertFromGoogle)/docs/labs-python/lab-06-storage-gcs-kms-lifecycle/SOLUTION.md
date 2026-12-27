# Lab 06 — Solution Guide & ACE Exam Takeaways

> **Spoiler Warning:** Complete [`LAB.md`](./LAB.md) before reading below.

---

## Exact Commands

> **Prerequisite Shell Context:** Run from `docs/labs/lab-06-storage-gcs-kms-lifecycle/` with `_shared/env.sh` sourced and `Step 1` Terraform outputs exported.

```bash
# Task A: Inspect Dual-Region placement, Turbo Replication, CMEK & Service Agent binding
gcloud storage buckets describe "gs://${BUCKET_NAME}" --project="${PROJECT_ID}"
gcloud kms keys get-iam-policy "${KMS_KEY_ID}" --project="${PROJECT_ID}"

# Task B: Grant Service Account Token Creator ON signer-sa for keyless V4 Signed URLs
gcloud iam service-accounts add-iam-policy-binding "${SIGNER_SA}" \
  --project="${PROJECT_ID}" \
  --member="user:${USER_EMAIL}" \
  --role="roles/iam.serviceAccountTokenCreator"

# Task C: Run the 5-step Python CMEK + V4 Signed URL + Version Restore + UBLA client
../.venv/bin/python app/gcs_ops.py \
  --project "${PROJECT_ID}" \
  --bucket "${BUCKET_NAME}" \
  --signer-sa "${SIGNER_SA}"

# Task D: CLI equivalences to memorize for ACE
# (How you would create this same bucket directly via gcloud storage:)
# gcloud storage service-agent --project="${PROJECT_ID}" --authorize-cmek="${KMS_KEY_ID}"
# gcloud storage buckets create "gs://example-dr-bucket" \
#   --location=us --placement=us-central1,us-east1 --rpo=ASYNC_TURBO \
#   --uniform-bucket-level-access --public-access-prevention \
#   --default-encryption-key="${KMS_KEY_ID}"

# Run automated verification
../.venv/bin/python verify.py
```

---

## High-Yield ACE Exam Takeaways

### 1. Dual-Region + Turbo Replication (Section 2.2 — see [WrongAnswerLog.md](../../artifacts/WrongAnswerLog.md))
- **`--rpo=ASYNC_TURBO` (Turbo Replication — 15-minute RPO SLA)** is supported **ONLY on Dual-region buckets**—**never** on Multi-region (`US`, `EU`, `ASIA`) or single-Region buckets!
- When compliance pins data to **two specific regions** (e.g., `us-central1` and `us-east1`) with a 15-minute RPO SLA, create a **Configurable Dual-Region** bucket:
  `gcloud storage buckets create gs://... --location=us --placement=us-central1,us-east1 --rpo=ASYNC_TURBO`.

### 2. Cloud KMS CMEK Invariants (Section 3.2)
1. **Location alignment:** The KMS KeyRing location **must match** the bucket's location (`us-central1` KeyRing for `us-central1` bucket; `us` KeyRing for `US` multi-region or `US` configurable dual-region bucket; `nam4` KeyRing for predefined `NAM4` bucket). Cross-project KMS is allowed; cross-location KMS fails!
2. **Service Agent authorization:** Always grant **`roles/cloudkms.cryptoKeyEncrypterDecrypter`** to the **Cloud Storage service agent** (`service-PROJECT_NUMBER@gs-project-accounts.iam.gserviceaccount.com` or via `gcloud storage service-agent --authorize-cmek=...`)—granting it only to your user account fails!
3. **Crypto-shredding nuance:** Disabling/destroying a CMEK version makes object **payload data** unreadable, while **listing object names, reading most metadata, and deleting objects still work**.

### 3. Storage Classes, Autoclass, Soft Delete & Retention Traps (Sections 2.2 & 3.2)
- **All 4 classes (`STANDARD`, `NEARLINE` 30d, `COLDLINE` 90d, `ARCHIVE` 365d) have millisecond retrieval latency!** Colder classes reduce $/GiB at rest in exchange for minimum storage durations (early deletion fees), per-GiB retrieval fees, and **higher per-1,000 Class A/B operation fees**.
- **Autoclass trap:** Autoclass waives retrieval and early-deletion fees (charging a management fee on objects ≥ 128 KiB), **and forbids Lifecycle rules using `SetStorageClass` or `matchesStorageClass`** (`Delete` rules remain valid).
- **Soft Delete:** Enabled **by default (7 days)** on new buckets and **bills normal storage rates** until expired (`gcloud storage restore gs://bucket/obj#GENERATION`).
- **UBLA:** Irreversible after **90 consecutive days**.
- **Signed URLs:** Max duration is **12 hours** with keyless `--impersonate-service-account` vs. **7 days** with a static private key file.
- **Bucket Lock (`--lock-retention-period`):** **Permanently irreversible**—can only be extended, never shortened or removed.

### 4. Object vs. File vs. Parallel HPC Storage Selection (Section 2.2)
| Requirement on ACE | Pick This Service |
| --- | --- |
| Unstructured objects, backups, data lake, static assets | **Cloud Storage** *(Note: GCS FUSE is NOT POSIX-compliant and lacks file locking!)* |
| Linux VMs or GKE `ReadWriteMany` shared **NFS** (`NFSv3` / `NFSv4.1`) | **Filestore** |
| **Windows SMB** shares, mixed **SMB + NFS**, ONTAP instant snapshots/cloning/cross-region DR | **Google Cloud NetApp Volumes** |
| **AI/ML GPU/TPU training**, checkpointing, or **HPC** needing TB/s POSIX parallel file I/O | **Google Cloud Managed Lustre** |
