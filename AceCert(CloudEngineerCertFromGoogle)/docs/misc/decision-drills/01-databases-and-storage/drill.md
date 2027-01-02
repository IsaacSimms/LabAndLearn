# 01 — Databases & Storage Closed-Book Drill

- **Mode:** Closed-book (close [decision-matrix.md](./decision-matrix.md) before starting)
- **Target time:** ~25 minutes (Stage 1: 6 min · Stage 2: 8 min · Stage 3: 11 min)
- **Post-drill review:** Grade against the Answer Key below, then patch missed branches in [decision-matrix.md](./decision-matrix.md).

---

## Stage 1: Blank-Page Matrix Recall (14 Rows)

Fill in both blank columns from memory before checking the key.

| # | Workload / Constraint | GCP Service or Policy | Deciding Rule / CLI Flag |
| --- | --- | --- | --- |
| 1 | Global inventory ledger needing ACID SQL, horizontal write scaling across continents, and 99.999% SLA | ___ | ___ |
| 2 | Regional PostgreSQL app needing 4x OLTP throughput plus live columnar analytics (HTAP) without ETL lag | ___ | ___ |
| 3 | Regional PostgreSQL/MySQL app needing 99.99% HA SLA (incl. maintenance), 35-day PITR, and zero-data-loss cross-region switchover | ___ | ___ |
| 4 | Mobile app backend needing real-time push listeners and automatic offline client persistence | ___ | ___ |
| 5 | Petabyte-scale sensor stream writing 1M+ single-key rows/sec at sub-10 ms latency with HBase API compatibility | ___ | ___ |
| 6 | Serverless SQL warehouse where you must verify exact on-demand scan cost at $0 before running a query | ___ | ___ |
| 7 | New sub-millisecond open-source Redis-protocol cache with Private Service Connect (avoiding deprecated engines) | ___ | ___ |
| 8 | Shared Windows SMB 3.0 + Linux NFS file server needing instant space-efficient snapshots and cross-region replication | ___ | ___ |
| 9 | Multi-TB/s full-POSIX striped parallel file system feeding concurrent GPU/TPU training and checkpointing | ___ | ___ |
| 10 | Block disk on an `n4-standard-16` VM needing synchronous 2-zone HA (`RPO = 0`) and decoupled IOPS + throughput scaling | ___ | ___ |
| 11 | Unpredictable GCS access needing auto-tiering (30d/90d/365d), waived retrieval/early-delete fees, and a 5-year Delete rule | ___ | ___ |
| 12 | High-churn temporary GCS bucket unexpectedly billed for objects deleted nightly by scripts | ___ | ___ |
| 13 | GCS bucket pinned strictly to two chosen US regions with a guaranteed 15-minute RPO SLA for newly written objects | ___ | ___ |
| 14 | Stopping an active streaming Dataflow pipeline for an upgrade without dropping any in-flight windowed records | ___ | ___ |

---

## Stage 2: "One-Constraint Flip" Pairs (6 Pairs = 12 Prompts)

For each pair, name the exact GCP service/configuration for **A** and **B**, and explicitly state **what single constraint flipped the answer**.

### Pair 1 — Relational Database Boundaries
- **1A.** Harborline Pharmacy operates a single-region PostgreSQL fulfillment system in `us-east4`. Order volume has outgrown standard PostgreSQL, and operations analysts need to run live analytical aggregations directly against transactional tables with zero ETL delay.
- **1B.** Harborline Pharmacy expands internationally and needs a relational SQL ledger accepting concurrent ACID writes from clinics across North America, Europe, and Asia-Pacific with strong external consistency, unlimited horizontal write scaling, and a 99.999% SLA.

### Pair 2 — Enterprise Shared File Storage
- **2A.** Cinderbrook Animation runs a regional Linux render farm and GKE workloads in `us-west1` that need a simple, GCP-native, POSIX-compliant shared **NFSv4.1** directory mounted concurrently across nodes (`ReadWriteMany`).
- **2B.** Cinderbrook Animation migrates its artist workstations to Windows and now requires a shared **SMB 3.0** (plus NFS) file server with instant space-efficient snapshots and cross-region volume replication to `us-east1`.

### Pair 3 — VM Block Storage (Persistent Disk vs. Hyperdisk)
- **3A.** Solstice Freight deploys a regional routing database on **`n4-standard-16`** VMs in `us-west1` requiring synchronous two-zone high availability (`RPO = 0`) and the ability to independently scale provisioned IOPS and throughput without resizing capacity.
- **3B.** Solstice Freight deploys an identical two-zone synchronous HA (`RPO = 0`) routing database on **`t2d-standard-16`** VMs in `us-west1` and accepts performance scaling with disk capacity.

### Pair 4 — Cloud Storage Tiering (Autoclass vs. Manual Lifecycle)
- **4A.** Bramble Insurance stores millions of claim photos whose access is completely unpredictable—old claims can sit untouched for two years and then suddenly be read dozens of times in a day. The team wants automatic tiering down to Archive with **zero retrieval or early-deletion fees**, plus automatic deletion after 10 years.
- **4B.** Bramble Insurance stores nightly claims extracts with a strictly predictable schedule: files are read heavily for 14 days, must transition immediately on **day 15** to Coldline (virtually never read afterward), and must be deleted after 10 years.

### Pair 5 — Bulk Data Migration into Cloud Storage
- **5A.** Copperleaf Cartography needs to move **180 TB** of LiDAR survey tiles from an on-premises NFS server into Cloud Storage over a dedicated **10 Gbps Cloud Interconnect** link, with ongoing nightly incremental syncs and bandwidth throttling during business hours.
- **5B.** Copperleaf Cartography needs to perform a one-time bulk transfer of **180 TB** of archived LiDAR tiles from a remote field depot connected only by a shared **25 Mbps** internet link, and must get all data into Cloud Storage within 3 weeks.

### Pair 6 — Event Streaming & Messaging
- **6A.** Linden Grid Energy is building a greenfield GCP-native smart-thermostat alert platform with spiky morning/evening volume and near-zero overnight traffic. Events must fan out cleanly into Cloud Run, Dataflow, and a direct BigQuery subscription with **$0 idle cost** and zero broker sizing.
- **6B.** Linden Grid Energy integrates an acquired utility's telemetry stack whose existing consumers use the **Apache Kafka protocol**, rely on **Kafka Connect** connectors, rewind explicit partition **offsets** to replay historical windows, and must remain portable across clouds.

---

## Stage 3: ACE-Style Tie-Breaker MCQs (Q1–Q8 Single-Select, Q9–Q10 Multi-Select)

### Q1
VeloGrid Ad Exchange is building a real-time programmatic bidding platform on Google Cloud. The backend must handle 3 million single-row user-profile lookups and impression writes per second at under 8 ms latency across 400 TB of data, support an HBase-compatible client library, and allow on-call engineers to inspect sample rows directly from the command line during incident triage. Multi-row ACID SQL joins are not required. Which database and data-plane CLI tool should you select?
- A. Cloud Spanner and `gcloud spanner databases execute-sql`
- B. Cloud Bigtable and `gcloud bigtable rows read`
- C. Cloud Bigtable and the `cbt` CLI
- D. Firestore in Native mode and `gcloud firestore read`

### Q2
Clearwater Dental Billing runs a regional PostgreSQL 15 database on **Cloud SQL Enterprise** in `us-west1` with High Availability (HA) enabled. After a business-continuity review, leadership requires three changes: (1) a **99.99%** HA SLA inclusive of maintenance, (2) **30 days** of point-in-time recovery (PITR), and (3) **zero-data-loss planned switchover** to `us-east4` for regional disaster recovery. What should you do?
- A. Keep Cloud SQL Enterprise with HA enabled, because Cloud SQL HA replicates synchronously across multiple regions and supports 35-day PITR by default.
- B. Upgrade to **Cloud SQL Enterprise Plus** and configure a **cross-region DR replica** in `us-east4` for advanced DR switchover and failover.
- C. Keep Cloud SQL Enterprise and attach a Regional Persistent Disk replicated across `us-west1` and `us-east4`.
- D. Export nightly SQL dumps to a Multi-region `US` Cloud Storage bucket while remaining on Cloud SQL Enterprise.

### Q3
Stratos Parcel Analytics queries a 15 TB BigQuery shipment table (`shipments_raw`) under **on-demand pricing**. An analyst ran `SELECT * FROM shipments_raw LIMIT 50` expecting negligible cost, but the project was billed for scanning all 15 TB. You need to (1) verify the exact cost-driving metric of future ad-hoc queries at **$0** before executing them, (2) hard-cap accidental runaway queries, and (3) minimize bytes scanned when queries filter by `ship_date` and `carrier_code`. What should you do?
- A. Run `bq query --dry_run` to check **bytes returned** and always append `LIMIT 100` to reduce on-demand scan costs.
- B. Run `SELECT COUNT(*) FROM shipments_raw` before each query to estimate billing, and ingest daily Parquet files through the BigQuery Storage Write API instead of `bq load` to eliminate load fees.
- C. Move `shipments_raw` into a `COLDLINE` Cloud Storage bucket as an external table and continue querying with `SELECT *` so storage costs halve after 30 days.
- D. Run `bq query --dry_run` to inspect **bytes read** at $0, set `--maximum_bytes_billed` on queries, project only needed columns, and **partition** by `ship_date` with **clustering** on `carrier_code`.

### Q4
Helios Climate Modeling runs an atmospheric simulation across 64 GPU Compute Engine VMs in `us-central1-a`. All 64 nodes concurrently **read and write** multi-terabyte checkpoints inside a shared directory hierarchy, require **full POSIX file locking**, and need **multi-TB/s striped parallel throughput** so GPUs do not stall waiting on storage I/O. Which storage service should you deploy?
- A. Google Cloud Managed Lustre
- B. Cloud Storage FUSE mounted on every GPU VM
- C. Google Cloud Hyperdisk ML attached to all 64 GPU VMs
- D. Filestore Zonal over NFSv3

### Q5
Kestrel Genomics has two open Cloud Storage tickets:
1. Create a compliance archive bucket whose objects remain **strictly inside `us-central1` and `us-west1`** with a guaranteed **15-minute RPO SLA** for newly written objects across both regions.
2. Fix an ephemeral scratch bucket (`gs://kestrel-scratch-run`) where batch jobs delete all intermediate files every 6 hours, yet billing shows persistent storage charges equal to roughly 7 days of data.

Which combination solves both tickets?
- A. Create a Multi-region `US` bucket with `--rpo=ASYNC_TURBO` for #1; enable Bucket Lock on `gs://kestrel-scratch-run` so deleted files purge immediately for #2.
- B. Create a configurable **Dual-region** bucket (`--location=us --placement=us-central1,us-west1 --rpo=ASYNC_TURBO`) for #1; disable the default 7-day **Soft Delete** policy (`gcloud storage buckets update gs://kestrel-scratch-run --clear-soft-delete`) for #2.
- C. Create a configurable Dual-region bucket (`--location=us --placement=us-central1,us-west1 --rpo=ASYNC_TURBO`) for #1; disable Uniform Bucket-Level Access (UBLA) on `gs://kestrel-scratch-run` to stop charging for deleted objects for #2.
- D. Create two Regional buckets (`us-central1` and `us-west1`) synced hourly by Storage Transfer Service for #1; enable Object Versioning on `gs://kestrel-scratch-run` to reclaim deleted space for #2.

### Q6
Alderbrook Legal Discovery must grant external opposing counsel—who do **not** have Google accounts—temporary read-only access for **4 hours** to download one confidential file (`gs://alderbrook-cases/exhibit-42.zip`). Corporate security bans `allUsers`, bans creating or downloading static service account JSON private keys, and mandates IAM-only permissions on the bucket. How should you grant access?
- A. Temporarily disable Uniform Bucket-Level Access (UBLA) and attach an object-level ACL for the attorneys' email addresses for 4 hours.
- B. Download a JSON private key for a dedicated service account and generate a 14-day V4 Signed URL using `--private-key-file`.
- C. Keep **Uniform Bucket-Level Access (UBLA)** and **Public Access Prevention (PAP)** enabled, and generate a **V4 Signed URL** valid for 4 hours using `gcloud storage sign-url --duration=4h --http-verb=GET --impersonate-service-account=<SA_EMAIL>`.
- D. Generate a keyless V4 Signed URL valid for 48 hours using `--impersonate-service-account` to give the attorneys extra download buffer.

### Q7
Marigold Ticketing needs three architecture and operations choices:
1. A new sub-millisecond seat-hold cache compatible with open-source Redis clients over Private Service Connect, avoiding deprecated GCP caching engines.
2. A serverless document database for its mobile ticket wallet requiring offline client persistence and real-time seat-status listeners.
3. Stopping an active streaming **Dataflow** fraud-detection pipeline before deploying an updated binary while guaranteeing **zero in-flight ticket events are lost**.

Which trio is correct?
- A. #1 **Memorystore for Valkey**; #2 **Firestore in Native mode**; #3 **`gcloud dataflow jobs drain`**
- B. #1 Memorystore for Memcached; #2 Firestore in Datastore mode; #3 `gcloud dataflow jobs cancel`
- C. #1 Memorystore for Valkey; #2 Cloud Bigtable; #3 `gcloud dataflow jobs cancel`
- D. #1 Memorystore for Memcached; #2 Firestore in Native mode; #3 `gcloud dataflow jobs drain`

### Q8
Juniper Media Vault uploads daily 250 MiB video audit bundles to a `COLDLINE` Cloud Storage bucket via `gcloud storage cp` (using default parallel composite uploads). An auditor raises three questions: (1) deleting objects after 20 days caused unexpected charges, (2) downloading a Coldline object returned data in milliseconds rather than hours, and (3) a downstream integrity job found no `MD5` hash on the 250 MiB objects. Which explanation is completely accurate?
- A. Coldline enforces a 30-day minimum duration (10-day early deletion fee), requires a multi-hour restore job before download, and computes both MD5 and CRC32C hashes automatically.
- B. Coldline enforces a 365-day minimum duration, serves downloads in milliseconds, and omits both CRC32C and MD5 hashes on parallel composite uploads.
- C. Enabling Autoclass on the bucket would enforce the 90-day minimum duration while restoring MD5 hashes on parallel composite uploads.
- D. Coldline enforces a **90-day** minimum storage duration (deleting at day 20 incurs a 70-day prorated early deletion fee); all Cloud Storage classes natively serve reads in **milliseconds**; and parallel composite uploads (>150 MiB) produce a **CRC32C hash only (no MD5 hash)**.

### Q9 *(Choose two)*
Northstar Health Claims is enabling **Customer-Managed Encryption Keys (CMEK)** via Cloud KMS on a new `europe-west4` **Cloud Storage** bucket in project `claims-prod` (using a KMS key hosted in central security project `sec-kms`) and on a new **Cloud SQL for MySQL** instance in `europe-west4`. Which **two** statements accurately describe Google Cloud's CMEK rules? *(Choose two)*
- A. Hosting the Cloud KMS key ring in the **`global`** location lets both `europe-west4` resources and future `us-central1` replicas share one key ring.
- B. The Cloud KMS key ring in `sec-kms` must reside in **`europe-west4`** (matching the resource location; cross-project keys are allowed), and each product's Google-managed **service agent** must hold `roles/cloudkms.cryptoKeyEncrypterDecrypter` on the key beforehand.
- C. Disabling the active Cloud KMS key version on the Cloud Storage bucket immediately blocks listing object names and deleting objects in the bucket.
- D. Cloud SQL CMEK (`--disk-encryption-key`) must be specified at **instance creation time** and cannot be enabled in place on an existing instance.
- E. Both Cloud SQL and Cloud Bigtable allow retroactively enabling CMEK in place on existing production instances via `patch` / `update` commands.

### Q10 *(Choose two)*
Cobalt Financial Services is standardizing Day-2 database and analytics runbooks across **Database Center**, managed database backup restores (**AlloyDB, Spanner, Firestore, Bigtable**), and **BigQuery** job auditing in the `EU` multi-region. Which **two** operational statements are accurate? *(Choose two)*
- A. **Database Center** provides a unified AI-assisted dashboard across projects for multi-engine database fleet inventory, backup/availability gaps, and industry compliance checks (such as NIST 800-53).
- B. Restoring a backup in AlloyDB, Spanner, Firestore, or Bigtable overwrites the existing live cluster, database, or table in place by default.
- C. `INFORMATION_SCHEMA.JOBS_BY_PROJECT` is a global BigQuery view that requires no region qualifier and aggregates jobs from every location automatically.
- D. Restoring a CMEK-encrypted Cloud Bigtable backup into another Bigtable instance works even if the destination instance uses Google-managed encryption.
- E. Auditing BigQuery jobs across the project via SQL requires querying the **region-scoped** view `` `region-eu.INFORMATION_SCHEMA.JOBS_BY_PROJECT` `` (and `bq ls -j --all_users` / `bq show -j <job_id>` from the CLI).

---

## Answer Key & Explanations

### Stage 1 — Completed Matrix Recall

| # | Workload / Constraint | GCP Service or Policy | Deciding Rule / CLI Flag |
| --- | --- | --- | --- |
| 1 | Global inventory ledger needing ACID SQL, horizontal write scaling across continents, and 99.999% SLA | **Cloud Spanner** | Unlimited horizontal ACID SQL writes + strong external consistency across regions |
| 2 | Regional PostgreSQL app needing 4x OLTP throughput plus live columnar analytics (HTAP) without ETL lag | **AlloyDB for PostgreSQL** | Built-in columnar engine + decoupled storage; 99.99% HA SLA |
| 3 | Regional PostgreSQL/MySQL app needing 99.99% HA SLA (incl. maintenance), 35-day PITR, and zero-data-loss cross-region switchover | **Cloud SQL Enterprise Plus** + cross-region DR replica | Enterprise = 99.95% / 7d PITR; Enterprise Plus = 99.99% / 35d PITR / advanced DR switchover |
| 4 | Mobile app backend needing real-time push listeners and automatic offline client persistence | **Firestore (Native mode)** | Native mode = Firebase/mobile SDKs, realtime & offline; Datastore mode = legacy App Engine API |
| 5 | Petabyte-scale sensor stream writing 1M+ single-key rows/sec at sub-10 ms latency with HBase API compatibility | **Cloud Bigtable** | Wide-column single-row-key NoSQL; `gcloud bigtable` (admin) vs. **`cbt`** (data plane) |
| 6 | Serverless SQL warehouse where you must verify exact on-demand scan cost at $0 before running a query | **BigQuery** | **`bq query --dry_run`** estimates **bytes read** (not returned) at $0; cap with `--maximum_bytes_billed` |
| 7 | New sub-millisecond open-source Redis-protocol cache with Private Service Connect (avoiding deprecated engines) | **Memorystore for Valkey** | Redis-protocol compatible + PSC; **Memcached is deprecated** for new builds |
| 8 | Shared Windows SMB 3.0 + Linux NFS file server needing instant space-efficient snapshots and cross-region replication | **Google Cloud NetApp Volumes** | Supports SMB 3.0 + NFS + ONTAP snapshots/replication (Filestore is NFS-only) |
| 9 | Multi-TB/s full-POSIX striped parallel file system feeding concurrent GPU/TPU training and checkpointing | **Google Cloud Managed Lustre** | Up to 10 TBps POSIX parallel I/O (GCS FUSE lacks full POSIX & file locking) |
| 10 | Block disk on an `n4-standard-16` VM needing synchronous 2-zone HA (`RPO = 0`) and decoupled IOPS + throughput scaling | **Hyperdisk Balanced High Availability** | `--type=hyperdisk-balanced-high-availability --region=... --replica-zones=...` (PD unsupported on `N4`/`C4`) |
| 11 | Unpredictable GCS access needing auto-tiering (30d/90d/365d), waived retrieval/early-delete fees, and a 5-year Delete rule | **Cloud Storage Autoclass** (+ `Delete` lifecycle rule) | `--enable-autoclass --autoclass-terminal-storage-class=ARCHIVE`; allows `Delete` lifecycle, blocks `SetStorageClass` |
| 12 | High-churn temporary GCS bucket unexpectedly billed for objects deleted nightly by scripts | **Cloud Storage Soft Delete** (disable it) | 7-day default bills deleted objects; disable via **`gcloud storage buckets update --clear-soft-delete`** |
| 13 | GCS bucket pinned strictly to two chosen US regions with a guaranteed 15-minute RPO SLA for newly written objects | **Configurable Dual-region + Turbo Replication** | `--location=us --placement=REG1,REG2 --rpo=ASYNC_TURBO` (**Dual-region ONLY**, never Multi-region) |
| 14 | Stopping an active streaming Dataflow pipeline for an upgrade without dropping any in-flight windowed records | **Dataflow `drain`** | **`gcloud dataflow jobs drain JOB_ID --region=...`** (`cancel` hard-stops and drops in-flight data) |

---

### Stage 2 — "One-Constraint Flip" Answers

- **Pair 1 (Relational Database Boundaries):**
  - **What flipped:** Single-region PostgreSQL OLTP + live HTAP columnar analytics -> Multi-continent horizontal ACID SQL write scaling with strong external consistency and 99.999% SLA.
  - **1A:** **AlloyDB for PostgreSQL** (4x Postgres OLTP + built-in columnar engine eliminates ETL lag within a region).
  - **1B:** **Cloud Spanner** (the only GCP database offering global horizontal ACID SQL writes, strong external consistency, and up to 99.999% multi-region SLA).

- **Pair 2 (Enterprise Shared File Storage):**
  - **What flipped:** Linux/GKE NFS-only file share -> Windows **SMB 3.0** protocol + instant ONTAP snapshots and cross-region volume replication.
  - **2A:** **Filestore** (Regional or Enterprise/Multishares for GKE; simple GCP-native NFSv4.1).
  - **2B:** **Google Cloud NetApp Volumes** (supports SMB 3.0 + NFS, instant space-efficient snapshots, and cross-region replication; Filestore has no SMB support).

- **Pair 3 (VM Block Storage — PD vs. Hyperdisk):**
  - **What flipped:** VM machine series + decoupled performance requirement (`n4-standard-16` forbids Persistent Disk and supports decoupled Hyperdisk performance; `t2d-standard-16` forbids Hyperdisk completely and uses Persistent Disk).
  - **3A:** **Google Cloud Hyperdisk Balanced High Availability** (`hyperdisk-balanced-high-availability`) across two replica zones in `us-west1`.
  - **3B:** **Regional Persistent Disk** (`pd-balanced` or `pd-ssd`) across two replica zones in `us-west1`.

- **Pair 4 (Cloud Storage Tiering):**
  - **What flipped:** Unpredictable access needing waived retrieval/early-deletion fees -> Strictly predictable fixed-day transition (`age: 15`) below Autoclass's fixed 30/90/365-day thresholds.
  - **4A:** **Autoclass** (`--enable-autoclass --autoclass-terminal-storage-class=ARCHIVE`) paired with a **`Delete`** lifecycle rule at 3,650 days (Autoclass waives retrieval/early-delete fees and permits `Delete` rules while blocking `SetStorageClass`).
  - **4B:** **Object Lifecycle Management** with Autoclass **disabled** (`SetStorageClass` to `COLDLINE` at `age: 15` + `Delete` at `age: 3650`), because Autoclass only transitions at 30/90/365 days and rejects `SetStorageClass` rules.

- **Pair 5 (Bulk Data Migration):**
  - **What flipped:** Fast dedicated WAN (10 Gbps Interconnect) with recurring nightly incremental syncs -> Slow shared WAN (25 Mbps, where 180 TB would take ~2+ years online) requiring a one-time offline bulk move in 3 weeks.
  - **5A:** **Storage Transfer Service for on-premises data** (containerized transfer agent pool with bandwidth throttling and scheduled incremental sync).
  - **5B:** **Transfer Appliance** (`TA300 V2` 300 TB offline encrypted hardware shipped by Google).

- **Pair 6 (Event Streaming & Messaging):**
  - **What flipped:** Greenfield GCP-native serverless fan-out with $0 idle cost -> Existing Apache Kafka protocol clients, Kafka Connect, explicit partition offset replay, and multi-cloud portability.
  - **6A:** **Cloud Pub/Sub** (fully serverless, zero broker sizing, $0 idle, native Cloud Run / Dataflow / BigQuery subscriptions).
  - **6B:** **Google Cloud Managed Service for Apache Kafka** (Google-managed Kafka brokers with native Kafka protocol, Kafka Connect, and offset-based replay).

---

### Stage 3 — MCQ Answers & Distractor Breakdown

- **Q1 — C**
  - **Deciding trigger:** 3M single-key ops/sec + sub-10 ms latency + 400 TB + HBase API + CLI row inspection -> **Cloud Bigtable** + **`cbt` CLI**.
  - **Why A fails:** Cloud Spanner is relational ACID SQL, not an HBase-compatible wide-column NoSQL store for single-key millions-ops/sec ad streams.
  - **Why B fails:** `gcloud bigtable` is control-plane administration only (instances, clusters, backups); it cannot read table rows—data-plane reads require **`cbt`**.
  - **Why D fails:** Firestore is a document DB for mobile/web apps (not HBase wide-column at 3M ops/sec), and `gcloud firestore` has no `read` command.

- **Q2 — B**
  - **Deciding trigger:** 99.99% HA SLA incl. maintenance + 30d PITR (up to 35d) + zero-data-loss cross-region switchover -> **Cloud SQL Enterprise Plus** + **cross-region DR replica**.
  - **Why A fails:** Cloud SQL HA is **regional (multi-zone)** only—never multi-region—and Enterprise caps SLA at 99.95% and PITR at 7 days.
  - **Why C fails:** Regional Persistent Disks replicate across two zones in *one* region (not across regions), Cloud SQL abstracts underlying disks, and Enterprise still misses the 99.99% SLA and 30d PITR.
  - **Why D fails:** Nightly dumps produce up to 24 hours of data loss (violating zero-data-loss switchover) and do not raise Enterprise's SLA or PITR window.

- **Q3 — D**
  - **Deciding trigger:** On-demand BigQuery bills **bytes read** (not returned), `LIMIT` does not reduce bytes scanned -> `bq query --dry_run`, `--maximum_bytes_billed`, column projection, and **partitioning + clustering**.
  - **Why A fails:** BigQuery bills bytes **read**, not bytes returned, and `LIMIT 100` still scans every referenced column across all partitions.
  - **Why B fails:** `SELECT COUNT(*)` cannot price an arbitrary query, and the Storage Write API (streaming) is billed per GB whereas batch `bq load` from GCS is **free**.
  - **Why C fails:** Querying `SELECT *` on a Coldline external table adds GCS retrieval/operation charges without fixing full-table scans; native BigQuery already drops unmodified partitions ~50% after **90** days (not 30).

- **Q4 — A**
  - **Deciding trigger:** 64 GPU nodes doing concurrent **read/write** checkpointing + **full POSIX file locking** + **multi-TB/s** parallel throughput -> **Google Cloud Managed Lustre**.
  - **Why B fails:** Cloud Storage FUSE is not fully POSIX-compliant, lacks file locking (last-write-wins), and bottlenecks heavy concurrent GPU read/write checkpointing.
  - **Why C fails:** Hyperdisk ML is **read-only** (for shared model weights/datasets) and cannot accept concurrent writes.
  - **Why D fails:** Filestore Zonal is single-instance NFS NAS and cannot sustain multi-TB/s striped parallel throughput for 64 GPU nodes.

- **Q5 — B**
  - **Deciding trigger:** Two exact regions + 15-min RPO SLA = **configurable Dual-region + `--rpo=ASYNC_TURBO`**; persistent 7-day charges on deleted temp objects = default **Soft Delete** (`--clear-soft-delete`).
  - **Why A fails:** Turbo Replication is **Dual-region only** (unsupported on Multi-region `US`, which also doesn't pin data to two specific regions), and Bucket Lock *blocks* deletion rather than purging faster.
  - **Why C fails:** UBLA governs IAM vs. ACL access control and has zero effect on Soft Delete billing.
  - **Why D fails:** Hourly Storage Transfer Service sync violates a 15-min RPO SLA, and Object Versioning retains noncurrent copies—increasing storage costs rather than reclaiming space.

- **Q6 — C**
  - **Deciding trigger:** External non-Google users + 4-hour single-object download + no static JSON keys + IAM-only -> **V4 Signed URL** via `--impersonate-service-account` (within 12h max) with UBLA + PAP kept enabled.
  - **Why A fails:** Violates IAM-only policy, fails if UBLA has been on >90 days (irreversible), and GCS ACLs still require Google accounts.
  - **Why B fails:** Violates the ban on static SA JSON keys, and V4 Signed URLs cap at **7 days** even with a private key file (never 14 days).
  - **Why D fails:** Keyless `--impersonate-service-account` Signed URLs have a **12-hour maximum** duration, so `--duration=48h` fails.

- **Q7 — A**
  - **Deciding trigger:** New open-source Redis-protocol cache avoiding deprecated engines -> **Memorystore for Valkey**; mobile offline/realtime document DB -> **Firestore Native mode**; zero-loss streaming Dataflow stop -> **`drain`**.
  - **Why B fails:** Memcached is deprecated; Datastore mode lacks mobile offline/realtime SDKs; `cancel` drops in-flight Dataflow records.
  - **Why C fails:** Cloud Bigtable is wide-column analytics/IoT with no mobile offline persistence/listeners; `cancel` drops in-flight records.
  - **Why D fails:** Memorystore for Memcached is deprecated for new builds—choose Valkey.

- **Q8 — D**
  - **Deciding trigger:** Coldline min duration = **90 days**; all GCS classes = **millisecond** access; parallel composite uploads (>150 MiB) = **CRC32C only (no MD5)**.
  - **Why A fails:** 30 days is Nearline (Coldline is 90 days); no GCS class requires a multi-hour tape-like restore; composite objects lack MD5 hashes.
  - **Why B fails:** 365 days is Archive (not Coldline), and parallel composite uploads *do* provide a CRC32C checksum.
  - **Why C fails:** Autoclass *waives* early deletion fees rather than enforcing a 90-day penalty, and does not add MD5 hashes to composite objects.

- **Q9 — B and D**
  - **Deciding trigger:** KMS key ring location must match data location (`europe-west4`, cross-project OK) + **service agent** needs `roles/cloudkms.cryptoKeyEncrypterDecrypter` (**B**); Cloud SQL CMEK is creation-time immutable (**D**).
  - **Why A fails:** A `global` KMS key ring cannot encrypt regional `europe-west4` resources; each region/replica needs a KMS key in its own location.
  - **Why C fails:** Disabling a GCS CMEK blocks reading object *data*, but listing objects, deleting objects, and reading most object metadata still succeed.
  - **Why E fails:** Both Cloud SQL and Bigtable CMEK must be set at **creation time** and cannot be retroactively patched in place.

- **Q10 — A and E**
  - **Deciding trigger:** Cross-project AI-assisted DB fleet health/compliance = **Database Center** (**A**); SQL BigQuery job auditing requires the region-qualified `` `region-eu.INFORMATION_SCHEMA.JOBS_BY_PROJECT` `` view (**E**).
  - **Why B fails:** AlloyDB, Spanner, Firestore, and Bigtable backup restores always create a **new** cluster/database/table (only Cloud SQL supports in-place restore over the same instance).
  - **Why C fails:** `INFORMATION_SCHEMA.JOBS_BY_PROJECT` is strictly **region-scoped** and errors without a region qualifier.
  - **Why D fails:** Restoring a CMEK-encrypted Bigtable backup to another instance requires the destination instance to also use CMEK.

---

## Self-Check Mastery Bar

| Stage | Passing Mastery Target | If Below Target |
| --- | --- | --- |
| **Stage 1 (Matrix Recall)** | **>= 12 / 14** | Re-drill Section 3 (*Exam Trigger Word -> Instant Answer*) in [decision-matrix.md](./decision-matrix.md). |
| **Stage 2 (One-Constraint Flips)** | **>= 11 / 12** | Re-trace the 4 Mermaid trees in [decision-matrix.md](./decision-matrix.md) and articulate the exact boundary condition out loud. |
| **Stage 3 (Tie-Breaker MCQs)** | **>= 9 / 10** | Review every missed item's **Don't Confuse These** entry in Section 4 of [decision-matrix.md](./decision-matrix.md) and re-take missed MCQs in 48 hours. |
