---
question: "For Google Cloud ACE Sections 2.2 and 3.2 (Storage and Data Transfer), how do Cloud Storage classes, lifecycle policies, security/encryption/CMEK, cost estimation, Filestore vs. NetApp Volumes vs. Managed Lustre, multi-region redundancy, and CLI/Storage Transfer Service data loading work?"
researched: 2026-12-19
confidence: confident
versions:
  - Google Cloud Storage docs (docs.cloud.google.com/storage/docs): checked 2026-12-19
  - Google Cloud CLI (`gcloud storage` / `gcloud transfer`) reference: checked 2026-12-19
  - Google Cloud Filestore, NetApp Volumes, Managed Lustre, Storage Transfer Service & Transfer Appliance docs: checked 2026-12-19
  - ACE-Exam-Guide.md (local repo): checked 2026-12-19
---

# Google Cloud ACE Sections 2.2 & 3.2: Storage and Data Transfer

## Answer

- **Four storage tiers (ACE Sections 2.2 and 3.2):**
  - **Cloud Storage (GCS)** for object data, tiered across Standard, Nearline, Coldline, and Archive with IAM-only Uniform Bucket-Level Access (UBLA), Soft Delete, Lifecycle/Autoclass, and Cloud KMS Customer-Managed Encryption Keys (CMEK).
  - **Filestore** for native NFS file shares.
  - **Google Cloud NetApp Volumes** for enterprise multi-protocol storage (NFS + SMB, plus snapshots and replication).
  - **Google Cloud Managed Lustre** for POSIX parallel file storage powering AI/ML and high-performance computing (HPC).
- **Multi-region redundancy:** Achieved via regional, dual-region (with optional 15-minute recovery point objective [RPO] Turbo Replication), or multi-region buckets.
- **Data loading:** Scales from **`gcloud storage`** (replacing legacy `gsutil`) with parallel composite uploads, to **Storage Transfer Service** for cloud-to-cloud and agent-based on-premises transfers, to **Transfer Appliance** for offline multi-terabyte shipments.

## Findings

### 1. Cloud Storage Classes, Autoclass, and Locations

#### Storage Classes
All four classes deliver the same millisecond access latency, durability, and API—the trade-off is strictly **at-rest storage cost vs. minimum duration, retrieval fees, and operation costs** — [T2] [Cloud Storage classes](https://docs.cloud.google.com/storage/docs/storage-classes), [Cloud Storage pricing](https://cloud.google.com/storage/pricing).

| Class | Typical Access | Min Storage Duration | Retrieval Fee (per GiB) | Best For |
| :--- | :--- | :--- | :--- | :--- |
| **Standard** (`STANDARD`) | Frequently ("hot") | None | $0 | Active apps, web assets, short-lived data |
| **Nearline** (`NEARLINE`) | ≤ 1× / month | 30 days | ~$0.01 | Monthly backups, infrequent analytics |
| **Coldline** (`COLDLINE`) | ≤ 1× / quarter | 90 days | ~$0.02 | Quarterly disaster recovery (DR), audit logs |
| **Archive** (`ARCHIVE`) | ≤ 1× / year | 365 days | ~$0.05 | Long-term regulatory archive (still instant millisecond read—not tape) |

- Deleting, overwriting, or moving an object out of Nearline/Coldline/Archive before its minimum duration triggers a prorated **early deletion fee** for the remaining days — [T2] [Cloud Storage pricing](https://cloud.google.com/storage/pricing).

#### Autoclass
- **How it works:** Automatically moves objects down to colder tiers when unaccessed (**30d → Nearline**, **90d → Coldline**, **365d → Archive**) and promotes them back to Standard when read — [T2] [Autoclass](https://docs.cloud.google.com/storage/docs/autoclass).
- **Terminal class:** Defaults to **Nearline**; optionally configurable to **Archive** — [T2] [Autoclass](https://docs.cloud.google.com/storage/docs/autoclass).
- **Pricing trade-off:** Charges a management fee of **$0.0025 per 1,000 objects / 30 days** (plus a one-time enablement charge on existing buckets), but **waives retrieval fees and early deletion fees** — [T2] [Autoclass](https://docs.cloud.google.com/storage/docs/autoclass), [Cloud Storage pricing](https://cloud.google.com/storage/pricing).
- **Small objects & Lifecycle conflict:** Objects **< 128 KiB** stay in Standard and are excluded from the management fee. An Autoclass bucket **cannot** use Lifecycle rules with `SetStorageClass` or `matchesStorageClass` (Delete rules are still allowed) — [T2] [Autoclass](https://docs.cloud.google.com/storage/docs/autoclass).

#### Location Types & Turbo Replication

| Location Type | Redundancy Scope | Replication / RPO | Best For |
| :--- | :--- | :--- | :--- |
| **Region** (e.g., `us-central1`) | Multi-zone in 1 region | Synchronous across zones | Lowest cost; co-locating with Compute/GKE/BigQuery |
| **Dual-region** (predefined e.g., `NAM4`, `EUR4`, `ASIA1`, or **configurable** pair via `--placement`) | 2 specific regions in same multi-region | Default async (99.9% in 1h, 100% in 12h; ~$0.02/GiB US) **OR** **Turbo Replication** (`--rpo=ASYNC_TURBO`, **15-min RPO SLA**; ~$0.04/GiB US) | Data residency + regional DR + co-located analytics |
| **Multi-region** (e.g., `US`, `EU`, `ASIA`) | ≥ 2 geographic places across continent | Default async (~$0.02/GiB US); Turbo Replication **not available** | Global content delivery to distributed users |

- Turbo Replication applies **only to dual-region buckets** and guarantees replication of 100% of newly written objects within **15 minutes** regardless of object size — [T2] [Availability and durability](https://docs.cloud.google.com/storage/docs/availability-durability), [Bucket locations](https://docs.cloud.google.com/storage/docs/locations), [Cloud Storage pricing](https://cloud.google.com/storage/pricing).

```bash
# Configurable dual-region bucket with Turbo Replication, UBLA, PAP, and Autoclass
gcloud storage buckets create gs://my-dr-bucket \
  --location=us \
  --placement=us-central1,us-east1 \
  --rpo=ASYNC_TURBO \
  --uniform-bucket-level-access \
  --public-access-prevention \
  --enable-autoclass \
  --autoclass-terminal-storage-class=ARCHIVE
```
— [T2] [`gcloud storage buckets create`](https://docs.cloud.google.com/sdk/gcloud/reference/storage/buckets/create).

---

### 2. Object Security, Protection, Lifecycle, and Encryption

#### Access Control
- **Uniform Bucket-Level Access (UBLA) vs. ACLs:** UBLA disables legacy per-object Access Control Lists (ACLs) and enforces **IAM-only** permissions at the bucket/project level. Recommended by Google; **cannot be disabled after 90 consecutive days** — [T2] [Uniform bucket-level access](https://docs.cloud.google.com/storage/docs/uniform-bucket-level-access).
- **Public Access Prevention (PAP):** Blocks `allUsers` and `allAuthenticatedUsers` grants via IAM or ACLs. Set per bucket (`enforced`) or inherited from an org/folder policy (`inherited`) — [T2] [Public access prevention](https://docs.cloud.google.com/storage/docs/public-access-prevention).
- **Signed URLs:** Grant time-limited (`GET`/`PUT`/`DELETE`) access to a specific object for callers **without a Google account or IAM permissions**. V4 signing max duration is **7 days** (604,800s) with a service account private key, or **12 hours** when using keyless `--impersonate-service-account` — [T2] [Signed URLs](https://docs.cloud.google.com/storage/docs/access-control/signed-urls), [`gcloud storage sign-url`](https://docs.cloud.google.com/sdk/gcloud/reference/storage/sign-url).

```bash
# Keyless signed URL valid for 1 hour (max 12h with impersonation; max 7d with --private-key-file)
gcloud storage sign-url gs://my-bucket/report.pdf \
  --duration=1h \
  --http-verb=GET \
  --impersonate-service-account=signer-sa@my-proj.iam.gserviceaccount.com
```

#### Data Protection & Recovery
- **Soft Delete:** **Enabled by default** on newly created buckets with a **7-day** retention window (customizable **3–90 days**, or `0d` / `--clear-soft-delete` to disable). Deleted/overwritten objects stay hidden and restorable via `gcloud storage restore`, and **incur normal storage charges** while retained — [T2] [Soft delete](https://docs.cloud.google.com/storage/docs/soft-delete), [`gcloud storage restore`](https://docs.cloud.google.com/sdk/gcloud/reference/storage/restore).
- **Object Versioning:** Keeps noncurrent generations on overwrite or delete. Every noncurrent version is billed—always pair with Lifecycle rules (`numNewerVersions`, `daysSinceNoncurrentTime`) — [T2] [Object Lifecycle Management](https://docs.cloud.google.com/storage/docs/lifecycle).
- **Bucket Lock (Retention Policy) vs. Object Retention Lock:**
  - **Bucket Lock:** Applies a uniform minimum retention period to every object in the bucket. Once **locked** (`--lock-retention-period`), it **cannot be removed or shortened** (only increased), and the bucket cannot be deleted until all objects satisfy retention — [T2] [Bucket Lock](https://docs.cloud.google.com/storage/docs/bucket-lock).
  - **Object Retention Lock:** Sets write-once-read-many (WORM) retention **per object** in either `Unlocked` (authorized users can shorten/remove; XML `GOVERNANCE`) or `Locked` (immutable; XML `COMPLIANCE`) mode — [T2] [Object Retention Lock](https://docs.cloud.google.com/storage/docs/object-lock).
  - **Holds & Versioning interaction:** An **event-based hold** pauses deletion and resets an object's retention clock once released. Both Bucket Lock and Object Retention Lock can coexist with Object Versioning (live versions can still become noncurrent, while remaining protected from permanent deletion until retention expires) — [T2] [Bucket Lock](https://docs.cloud.google.com/storage/docs/bucket-lock), [Object Retention Lock](https://docs.cloud.google.com/storage/docs/object-lock).

```bash
# Configure Soft Delete (30d), enable Versioning, set & lock a 1-year Bucket Lock
gcloud storage buckets update gs://my-bucket --soft-delete-duration=30d --versioning
gcloud storage buckets update gs://my-bucket --retention-period=365d
gcloud storage buckets update gs://my-bucket --lock-retention-period   # IRREVERSIBLE

# Restore a soft-deleted object (list deleted generations first with `gcloud storage ls --soft-deleted`)
gcloud storage restore gs://my-bucket/file.txt#1700000000000000
```
— [T2] [`gcloud storage buckets update`](https://docs.cloud.google.com/sdk/gcloud/reference/storage/buckets/update), [`gcloud storage restore`](https://docs.cloud.google.com/sdk/gcloud/reference/storage/restore).

#### Object Lifecycle Management
- **Actions (3):** `SetStorageClass`, `Delete`, `AbortIncompleteMultipartUpload` — [T2] [Object Lifecycle Management](https://docs.cloud.google.com/storage/docs/lifecycle).
- **Common conditions:** `age`, `createdBefore`, `isLive`, `matchesStorageClass`, `matchesPrefix`/`matchesSuffix`, `numNewerVersions`, `daysSinceNoncurrentTime`, `daysSinceCustomTime`, `sizeAboveBytes`/`sizeBelowBytes` — [T2] [Object Lifecycle Management](https://docs.cloud.google.com/storage/docs/lifecycle).
- **Precedence:** `Delete` always beats `SetStorageClass`; among multiple `SetStorageClass` rules, the class with the **lowest at-rest storage price** wins — [T2] [Object Lifecycle Management](https://docs.cloud.google.com/storage/docs/lifecycle).
- **Apply via CLI:** `gcloud storage buckets update gs://my-bucket --lifecycle-file=lifecycle.json` — [T2] [`gcloud storage buckets update`](https://docs.cloud.google.com/sdk/gcloud/reference/storage/buckets/update).

#### Encryption: Google-Managed vs. CMEK vs. CSEK
All Cloud Storage data is encrypted at rest by default using envelope encryption (data encryption keys [DEKs] wrapped by key encryption keys [KEKs]) — [T2] [Customer-managed encryption keys](https://docs.cloud.google.com/storage/docs/encryption/customer-managed-keys).

| Option | Who Manages KEK | Where KEK Lives | Key Characteristics |
| :--- | :--- | :--- | :--- |
| **Google-managed** (default) | Google | Google internal KMS | Free, zero config, automatic rotation |
| **CMEK** (Cloud KMS / Cloud HSM / Cloud EKM) | Customer via Cloud KMS | Cloud KMS (software, FIPS 140-2 L3 HSM, or external EKM) | Customer controls rotation, IAM, audit logs, and crypto-shredding; billed per KMS key/ops |
| **CSEK** (Customer-supplied) | Customer externally | Never stored by Google (sent per API call) | AES-256 key sent on every read/write; **lost key = permanently unrecoverable data** |

- **CMEK prerequisites (high-frequency ACE topic):**
  1. The Cloud KMS key ring **must be in the same location** as the bucket (e.g., `us-central1` key ring for a `us-central1` bucket), though it **can live in a different project** — [T2] [Using CMEK](https://docs.cloud.google.com/storage/docs/encryption/using-customer-managed-keys).
  2. Grant **`roles/cloudkms.cryptoKeyEncrypterDecrypter`** to the bucket project's **Cloud Storage service agent** — [T2] [Using CMEK](https://docs.cloud.google.com/storage/docs/encryption/using-customer-managed-keys).
  3. Disabling or destroying a CMEK blocks reading object *data*, but **does not block reading most object metadata, listing objects, or deleting objects** — [T2] [Customer-managed encryption keys](https://docs.cloud.google.com/storage/docs/encryption/customer-managed-keys).

```bash
# 1. Authorize the project's Cloud Storage service agent to use the KMS key
gcloud storage service-agent \
  --project=MY_BUCKET_PROJECT \
  --authorize-cmek=projects/KMS_PROJ/locations/us-central1/keyRings/my-ring/cryptoKeys/my-key

# 2. Set default CMEK on the bucket
gcloud storage buckets update gs://my-bucket \
  --default-encryption-key=projects/KMS_PROJ/locations/us-central1/keyRings/my-ring/cryptoKeys/my-key
```
— [T2] [Using CMEK](https://docs.cloud.google.com/storage/docs/encryption/using-customer-managed-keys).

---

### 3. Storage Cost Estimation Factors

Use the [Google Cloud Pricing Calculator](https://cloud.google.com/products/calculator) and evaluate five cost levers — [T2] [Cloud Storage pricing](https://cloud.google.com/storage/pricing):

1. **Data storage (GiB/month):** Driven by **storage class × location type** (Region < Dual-region / Multi-region), plus hidden volume from **noncurrent object versions** and **soft-deleted objects**.
2. **Operations (per 1,000 ops):**
   - **Class A** (writes, lists, metadata mutations: `PUT`, `POST`, `LIST`) cost more than **Class B** (reads: `GET`). **Deletes are free.**
   - **Crucial inverse rule:** Operations get *more expensive* in colder classes (Archive Class A/B ops are ~10×–125× pricier than Standard).
3. **Retrieval & Early Deletion:** Applies to Nearline/Coldline/Archive ($0.01 / $0.02 / $0.05 per GiB retrieval; prorated early deletion if deleted/overwritten before 30/90/365 days), **unless managed by Autoclass**.
4. **Network Usage & Replication:**
   - **Ingress** into Cloud Storage is **free**.
   - **Same-region egress** to GCP services (Compute Engine, GKE, BigQuery) is **free**.
   - **Internet egress**, **cross-region egress**, and **dual/multi-region inter-region replication** ($0.02/GiB default; $0.04/GiB Turbo in US) are billed per GiB.
5. **Add-ons:** Autoclass management fee ($0.0025 / 1,000 objects / 30 days) or Rapid Cache if enabled.

---

### 4. File & HPC Storage Selection Matrix

The current ACE exam guide explicitly lists **Cloud Storage**, **Filestore**, **Google Cloud NetApp Volumes**, and **Google Cloud Managed Lustre** — [T1] [ACE-Exam-Guide.md](file:///Users/isaacsimms/Desktop/repos/LabAndLearn/AceCert(CloudEngineerCertFromGoogle)/ACE-Exam-Guide.md).

| Dimension | Cloud Storage (+ FUSE) | Filestore | Google Cloud NetApp Volumes | Google Cloud Managed Lustre |
| :--- | :--- | :--- | :--- | :--- |
| **Type** | Object storage (FUSE = user-space mount) | Managed network-attached storage (NAS) | Enterprise managed NAS/SAN (ONTAP) | Managed POSIX parallel file system |
| **Protocols** | HTTP/HTTPS API; FUSE mount | **NFSv3, NFSv4.1 only** (no SMB) | **NFS (v3/4.1/4.2), SMB (2.1/3.0/3.1.1)**; iSCSI, NVMe/TCP & S3 in Flex Unified ONTAP-mode | Native Lustre POSIX client (Compute Engine & GKE Container Storage Interface [CSI]) |
| **POSIX Compliance** | **No** (FUSE lacks file locking, `atime`, concurrency control—last-write-wins; atomic directory rename requires Hierarchical Namespace [HNS]) | **Yes** | **Yes** (via NFS) | **Yes** (full POSIX) |
| **Tiers / Scale** | Unlimited capacity; 4 classes | **Zonal** (100 GiB–100 TiB), **Regional** (multi-zone sync, 100 GiB–100 TiB), **Enterprise / Multishares for GKE** (1–10 TiB, up to 80 shares); legacy Basic HDD/SSD | **Flex Unified** (Default & ONTAP modes; legacy Flex File closed to new pools Sep 15, 2026), **Standard** (16 MiBps/TiB), **Premium** (64 MiBps/TiB), **Extreme** (128 MiBps/TiB); up to 20 PiB large volumes | **9,000 GiB (9 TiB) to 80.1 PiB**; up to **10 TBps** throughput; up to 5,800 read / 5,600 write IOPS per TiB |
| **Standout Features** | Cheapest per GB, global durability, lifecycle/Autoclass | Simple GCP-native NFS, GKE ReadWriteMany (RWX) multishares | Instant space-efficient snapshots, thin cloning, cross-region replication, auto-tiering | Striped parallel I/O for GPUs/TPUs; on-demand import/export + event-driven **Cloud Storage mirror** |
| **Pick When…** | Unstructured objects, data lakes, backups, static assets, ML datasets read via FUSE | Linux/GKE shared NFS folders, CMS, general enterprise apps | **Windows/SMB** workloads, mixed SMB+NFS, SAP/DBs, enterprise ONTAP snapshots/cloning/DR | **AI/ML training, checkpointing, HPC simulations** where NAS bottlenecks GPU/TPU clusters |

— [T2] [Cloud Storage FUSE overview](https://docs.cloud.google.com/storage/docs/cloud-storage-fuse/overview), [Filestore service tiers](https://docs.cloud.google.com/filestore/docs/service-tiers), [NetApp Volumes service levels](https://docs.cloud.google.com/netapp/volumes/docs/discover/service-levels), [Managed Lustre overview](https://docs.cloud.google.com/managed-lustre/docs/overview).

---

### 5. Moving & Loading Data

#### `gcloud storage` vs. Legacy `gsutil`
- **`gcloud storage`** is Google's recommended replacement for legacy **`gsutil`**. It parallelizes automatically (no `-m` flag needed), uses faster CRC32C hashing, and supports modern features like Soft Delete and Hierarchical Namespace — [T2] [Transition from `gsutil` to `gcloud storage`](https://docs.cloud.google.com/storage/docs/gsutil-transition-to-gcloud).
- **For the exam:** Recognize both (`gsutil -m cp -r` ≈ `gcloud storage cp -r`; `gsutil rsync -d -r` ≈ `gcloud storage rsync -r --delete-unmatched-destination-objects`).

```bash
# Copy recursively & synchronize a local directory to Cloud Storage
gcloud storage cp -r ./data/ gs://my-bucket/data/
gcloud storage rsync -r --delete-unmatched-destination-objects ./data/ gs://my-bucket/data/

# Legacy gsutil equivalents you may still encounter in exam questions
gsutil -m cp -r ./data/ gs://my-bucket/data/
gsutil -m rsync -r -d ./data/ gs://my-bucket/data/
```
— [T2] [`gcloud storage cp`](https://docs.cloud.google.com/sdk/gcloud/reference/storage/cp), [`gcloud storage rsync`](https://docs.cloud.google.com/sdk/gcloud/reference/storage/rsync), [Transition from `gsutil` to `gcloud storage`](https://docs.cloud.google.com/storage/docs/gsutil-transition-to-gcloud).

#### Parallel Composite Uploads
- Splits large files (default threshold **150 MiB**) into up to **32 chunks**, uploads chunks concurrently as temporary objects, composes the final object, and deletes the temporary chunks — [T2] [Parallel composite uploads](https://docs.cloud.google.com/storage/docs/parallel-composite-uploads).
- **Caveat:** Resulting composite objects have a **CRC32C hash only (no MD5 hash)**, and the uploader needs permission to delete temporary objects (`roles/storage.objectUser` covers this) — [T2] [Parallel composite uploads](https://docs.cloud.google.com/storage/docs/parallel-composite-uploads).

#### Storage Transfer Service & Transfer Appliance

| Tool | Scale & Pattern | Source / Architecture | Key Capabilities |
| :--- | :--- | :--- | :--- |
| **`gcloud storage`** | GBs to low TBs; ad-hoc / scripted | Local workstation / VM → GCS | Auto-parallelism, parallel composite uploads |
| **Storage Transfer Service (Cloud-to-Cloud)** | TBs to PBs; one-time or scheduled/event-driven | AWS S3, Azure Blob, HTTP/HTTPS URLs, GCS-to-GCS (fully managed server-side) | Scheduling, incremental sync, retries, metadata/prefix filters |
| **Storage Transfer Service (On-Premises)** | TBs to PBs over corporate WAN / Interconnect | Local POSIX/NFS/SMB via Docker/Podman **transfer agents** grouped into fault-tolerant **agent pools** | Dynamic scaling, **bandwidth throttling**, TLS + CRC32C validation, VPC Service Controls (VPC-SC) / Private Google Access |
| **Transfer Appliance** | Tens of TBs to PBs when online upload takes weeks/months | Physical encrypted SSD hardware shipped by Google: **TA40** (40 TB) or **TA300 V2** (300 TB), rackable or freestanding | Offline ingest without saturating corporate internet |

```bash
# Example: Create a recurring Storage Transfer Service job (AWS S3 -> GCS)
gcloud transfer jobs create s3://my-aws-bucket gs://my-gcp-bucket \
  --source-creds-file=aws-creds.json \
  --schedule-repeats-every=24h
```
— [T2] [Storage Transfer Service overview](https://docs.cloud.google.com/storage-transfer/docs/overview), [`gcloud transfer jobs create`](https://docs.cloud.google.com/sdk/gcloud/reference/transfer/jobs/create), [Transfer Appliance overview](https://docs.cloud.google.com/transfer-appliance/docs/4.0/overview).

---

### 6. Common ACE Exam Traps

1. **"Archive takes hours to restore like tape."** False — all 4 GCS classes have **millisecond** access latency; Archive just has a 365-day min duration and higher retrieval/operation fees.
2. **"Autoclass + Lifecycle SetStorageClass rules together."** Illegal — Autoclass buckets reject Lifecycle rules using `SetStorageClass` or `matchesStorageClass` (Delete rules are fine).
3. **"Turbo Replication on a Multi-region bucket."** Not supported — `--rpo=ASYNC_TURBO` (15-min RPO) works **only on Dual-region** buckets.
4. **"Disable UBLA later anytime."** False — UBLA becomes **permanent after 90 consecutive days**.
5. **"Temporary upload/download for external users without GCP accounts."** Use **Signed URLs** (not `allUsers`, and not creating IAM accounts). Remember max duration is **12 hours** with keyless impersonation vs. **7 days** with a key file.
6. **"Bucket Lock can be undone by an Org Admin or Google Support."** False — once locked, a retention period can only be **increased**, never reduced or removed.
7. **"CMEK key ring in `global` or a different region."** Fails — the Cloud KMS key ring **must match the bucket's location** (cross-project is fine; cross-location is not). Also remember: you must grant `roles/cloudkms.cryptoKeyEncrypterDecrypter` to the **Cloud Storage service agent**, not just the end user.
8. **"Destroying a CMEK hides object names and metadata."** False — listing, deleting, and reading most metadata still work; only object *data* becomes unreadable.
9. **"Need SMB for Windows VMs → pick Filestore."** Trap — Filestore is **NFS only**; pick **Google Cloud NetApp Volumes** for SMB (or mixed SMB/NFS).
10. **"Need full POSIX file locking on Cloud Storage → use Cloud Storage FUSE."** Trap — FUSE is **not** fully POSIX-compliant and has no file locking; pick **Filestore**, **NetApp Volumes**, or **Managed Lustre** (for AI/ML & HPC scale).
11. **"Soft Delete is free and opt-in."** Double trap — Soft Delete is **enabled by default (7 days)** on new buckets and **charges normal storage rates** for soft-deleted objects (disable with `--clear-soft-delete` for high-churn temp buckets).
12. **"Parallel composite upload gives an MD5 checksum."** False — composite objects only have a **CRC32C** hash.

## Recommendation

For ACE exam prep, organize your mental model around **decision trees rather than memorizing every pricing decimal**:

- **Object vs. File vs. Parallel:**
  - Unstructured, cheap, durable → **Cloud Storage**
  - Simple Linux or GKE NFS → **Filestore**
  - Windows SMB or enterprise snapshots, cloning, and replication → **NetApp Volumes**
  - GPU/TPU AI training or HPC throughput bottlenecks → **Managed Lustre** (paired with Cloud Storage as the cold data lake)
- **Transfer tool:**
  - Interactive or scripted (<1 TB) → **`gcloud storage`**
  - Automated cloud-to-cloud or recurring on-premises (TB+) → **Storage Transfer Service**
  - Slow or saturated WAN with tens–hundreds of TBs → **Transfer Appliance**
- **Security baseline for new buckets:** Enable **UBLA + Public Access Prevention** by default, use **Signed URLs** (impersonated) for temporary external access, and prefer **CMEK** over CSEK unless a strict "Google must never hold keys" mandate forces CSEK (trading away operational safety for zero-storage key custody).

## Ruled out

- **Legacy Filestore Basic HDD / Basic SSD and NetApp Volumes Flex File:** Covered only briefly as legacy context because Google recommends Zonal/Regional/Enterprise for Filestore and closed new Flex File pools effective September 15, 2026 in favor of Flex Unified — [T2] [Filestore service tiers](https://docs.cloud.google.com/filestore/docs/service-tiers), [NetApp Volumes service levels](https://docs.cloud.google.com/netapp/volumes/docs/discover/service-levels).
- **Database products in Section 2.2 / 3.2 (Cloud SQL, AlloyDB, Spanner, BigQuery, Firestore, Bigtable, Memorystore, Dataflow, Pub/Sub, Managed Kafka):** Out of scope for this storage & data transfer brief; cover in a separate Data & Databases research note.
- **Third-party blogs / exam-prep aggregator sites surfaced in search:** Dropped as evidence; all claims were re-verified directly against `docs.cloud.google.com` and `cloud.google.com`.

## Open questions

- **Exact ACE exam phrasing for `gcloud storage` vs. `gsutil`:** Official Google Cloud docs have transitioned fully to `gcloud storage`, while older ACE exam items have historically referenced `gsutil` (e.g., `gsutil -m cp`, `gsutil lifecycle set`). Public docs do not disclose the exact cutover ratio in the live exam pool—be ready to read both syntaxes.
- **Local CLI verification:** `gcloud` was not installed in this environment, so command flags were verified against T2 official reference documentation (`docs.cloud.google.com/sdk/gcloud/reference/...`) rather than live `--help` output.
