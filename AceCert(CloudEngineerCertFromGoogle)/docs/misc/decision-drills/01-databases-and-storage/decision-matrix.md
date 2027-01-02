# 01 — Databases & Storage Decision Matrix (ACE Exam Guide Sections 2.2 & 3.2 + VM Storage 2.1)

> **Study protocol:** Review these trees, tables, and trap contrasts first. **Close this file before opening [drill.md](./drill.md)** so your recall is genuinely closed-book, then return here to patch any misses.

Scope: Operational & analytical databases, in-memory caching, messaging & stream/batch pipelines, Cloud Storage classes/policies/encryption, shared file & HPC storage, VM block storage (Persistent Disk vs. Hyperdisk vs. Local SSD), and data loading/transfer.

---

## 1. Decision Trees

### Tree 1 — Database & Cache Selector

```mermaid
flowchart TD
    Q1{"Primary workload type?"}
    Q1 -->|"Sub-ms in-memory cache"| R1["Memorystore for Valkey - Redis protocol and PSC, avoid deprecated Memcached"]
    Q1 -->|"OLAP analytics, BI, or ML"| R2["BigQuery - Serverless columnar SQL, billed per bytes read"]
    Q1 -->|"Operational DB / OLTP"| Q2{"Need relational ACID SQL?"}
    Q2 -->|"Yes"| Q3{"Global horizontal writes across regions?"}
    Q3 -->|"Yes"| R3["Cloud Spanner - Petabyte horizontal SQL, 99.999 pct multi-region SLA"]
    Q3 -->|"No - regional"| Q4{"Need 4x Postgres OLTP + live HTAP columnar?"}
    Q4 -->|"Yes"| R4["AlloyDB for PostgreSQL - Built-in columnar engine, 99.99 pct SLA"]
    Q4 -->|"No"| R5["Cloud SQL - MySQL, Postgres, SQL Server; Enterprise Plus for 99.99 pct and 35d PITR"]
    Q2 -->|"No - NoSQL"| Q5{"Single-key high-throughput IoT or time-series?"}
    Q5 -->|"Yes - sub-10ms PB scale"| R6["Cloud Bigtable - Wide-column NoSQL, HBase API, cbt CLI"]
    Q5 -->|"No - document DB"| Q6{"Need MongoDB/MQL or docs over 1 MiB?"}
    Q6 -->|"Yes"| R7["Firestore Enterprise - MongoDB compatible, 16 MiB docs, optional indexes"]
    Q6 -->|"No"| R8["Firestore Standard - Native mode for mobile/offline/realtime, Datastore mode for legacy"]
```

### Tree 2 — File, Object & Streaming/Transfer Selector

```mermaid
flowchart TD
    F1{"Storage vs. Messaging vs. Data Transfer?"}
    F1 -->|"Storage"| F2{"Need shared POSIX file system?"}
    F2 -->|"No - unstructured objects"| S1["Cloud Storage - Unlimited object store; FUSE is not full POSIX"]
    F2 -->|"Yes"| F3{"GPU/TPU AI training or multi-TB/s HPC?"}
    F3 -->|"Yes"| S2["Google Cloud Managed Lustre - Striped POSIX parallel file system"]
    F3 -->|"No - enterprise NAS"| F4{"Need SMB 3.0, instant snapshots, or cross-region repl?"}
    F4 -->|"Yes"| S3["Google Cloud NetApp Volumes - SMB and NFS, ONTAP snapshots and DR"]
    F4 -->|"No - Linux/GKE NFS only"| S4["Filestore - Managed NFSv3/v4.1, Zonal/Regional/Enterprise"]
    F1 -->|"Messaging / ETL"| M1{"Transform or aggregate batch/stream data?"}
    M1 -->|"Yes"| S5["Dataflow - Serverless Apache Beam, drain for zero-loss stop"]
    M1 -->|"No - message bus"| M2{"Need Kafka protocol, Connect, or offset replay?"}
    M2 -->|"Yes"| S6["Managed Service for Apache Kafka - Managed brokers, multi-cloud portable"]
    M2 -->|"No - serverless GCP-native"| S7["Pub/Sub - Zero broker ops, $0 idle, Push/Pull/BQ/GCS subs"]
    F1 -->|"Data Transfer to GCS"| T1{"Data volume and WAN link?"}
    T1 -->|"GBs to low TBs, ad-hoc"| S8["gcloud storage cp or rsync - Auto-parallel, replaces gsutil"]
    T1 -->|"TBs-PBs, cloud-to-cloud or fast WAN"| S9["Storage Transfer Service - S3/Azure/HTTP or on-prem agent pools"]
    T1 -->|"Tens of TBs-PBs, slow or saturated WAN"| S10["Transfer Appliance - Offline physical TA40 or TA300 V2 hardware"]
```

### Tree 3 — VM Block Storage Selector (PD vs. Hyperdisk vs. Local SSD)

```mermaid
flowchart TD
    B1{"Data must survive VM stop, restart, or crash?"}
    B1 -->|"No - ephemeral scratch"| D1["Local SSD - Lowest latency zonal scratch, cannot be boot disk"]
    B1 -->|"Yes - durable block"| B2{"Need read-only ML weights shared by up to 2500 VMs?"}
    B2 -->|"Yes"| D2["Hyperdisk ML - Zonal shared read-only training and inference weights"]
    B2 -->|"No"| B3{"Need synchronous 2-zone HA with RPO = 0?"}
    B3 -->|"Yes"| B4{"Modern series like N4/C4 or decoupled IOPS and throughput?"}
    B4 -->|"Yes"| D3["Hyperdisk Balanced HA - 2-zone sync RPO=0, up to 100K IOPS"]
    B4 -->|"No - legacy series like E2/N1/T2D"| D4["Regional Persistent Disk - pd-balanced or pd-ssd across 2 zones"]
    B3 -->|"No - zonal disk"| B5{"Workload I/O profile?"}
    B5 -->|"Tier-0 DB needing up to 350K IOPS"| D5["Hyperdisk Extreme - Provisioned IOPS only, large vCPU minimum"]
    B5 -->|"Sequential analytics like Spark/Hadoop/Kafka"| D6["Hyperdisk Throughput - Provisioned MiB/s only, HDD-like latency"]
    B5 -->|"General modern VM boot or DB"| D7["Hyperdisk Balanced - Decoupled IOPS and throughput, N4/C4 default"]
    B5 -->|"Legacy VM like E2/N1/T2D"| D8["Zonal Persistent Disk - pd-standard, pd-balanced, or pd-ssd"]
```

### Tree 4 — Cloud Storage Features & Class/Lifecycle Decision Tree

```mermaid
flowchart TD
    G1{"Which Cloud Storage decision?"}
    G1 -->|"Storage Class and Tiering"| G2{"Access pattern predictable?"}
    G2 -->|"No - unpredictable"| C1["Enable Autoclass - Auto 30d/90d/365d, waives retrieval/early-del, Delete lifecycle only"]
    G2 -->|"Yes - known schedule"| C2["Manual Class + Lifecycle SetStorageClass - Standard 0d, Nearline 30d, Coldline 90d, Archive 365d"]
    G1 -->|"Location and DR RPO"| G3{"Need 15-min RPO SLA across 2 specific regions?"}
    G3 -->|"Yes"| C3["Dual-region with --placement and --rpo=ASYNC_TURBO - Dual-region ONLY"]
    G3 -->|"No - continent-wide delivery"| C4["Multi-region like US or EU - Default async replication, no Turbo"]
    G3 -->|"No - single region co-location"| C5["Regional bucket - Multi-zone sync, lowest cost, free same-region egress"]
    G1 -->|"Retention and Deletion"| G4{"Need irreversible WORM compliance?"}
    G4 -->|"Yes - whole bucket"| C6["Bucket Lock - Set --retention-period then --lock-retention-period"]
    G4 -->|"Yes - per object"| C7["Object Retention Lock - Unlocked Governance or Locked Compliance"]
    G4 -->|"No - high-churn temp bucket"| C8["Disable Soft Delete with --clear-soft-delete - Default 7d bills deleted objects"]
    G1 -->|"External Temp Access"| C9["V4 Signed URL - 12h max keyless impersonation, 7d max key file; keep UBLA and PAP"]
```

---

## 2. Side-by-Side Comparison Tables

### 2.1 Operational & Analytical Databases + Cache

| Service | Model & Engine | Scale / Consistency / SLA | Backup, Restore & CMEK Rules | Primary Exam Fit |
| --- | --- | --- | --- | --- |
| **Cloud SQL** *(Enterprise vs. Enterprise Plus)* | Managed relational OLTP (MySQL, PostgreSQL, SQL Server) | Vertical primary + read replicas; **regional HA (multi-zone)** only. **Enterprise:** 99.95% SLA, 7d PITR, manual cross-region promote. **Enterprise Plus:** **99.99%** SLA (incl. maintenance), **35d PITR**, data cache, advanced cross-region DR failover & zero-data-loss switchover. | Restores in-place or to new instance. **CMEK immutable at creation**; cross-region replicas need KMS key in replica's region. Connect via **Cloud SQL Auth Proxy**. | Standard regional SQL apps, lift-and-shift MySQL/Postgres/SQL Server. |
| **AlloyDB for PostgreSQL** | Managed PostgreSQL-compatible OLTP + **HTAP** | Decoupled compute & storage; **4x faster OLTP** than standard Postgres; built-in **columnar engine** for live analytics; up to 5 cross-region secondary clusters; **99.99%** HA SLA. | Continuous backup + WAL; PITR 1–35d (default 14d). Restore creates a **new cluster**. Connect via **AlloyDB Auth Proxy**. | Demanding PostgreSQL OLTP needing live analytical queries (HTAP) without ETL lag. |
| **Cloud Spanner** | Global relational OLTP (GoogleSQL & PostgreSQL dialects) | **Unlimited horizontal write + read scaling** to petabytes; strong **external consistency**; up to **99.999%** multi-region SLA. | Scheduled/on-demand backups; PITR 1h–7d (`version_retention_period` + `FOR SYSTEM_TIME AS OF`). Restore creates a **new DB**. Multi-region CMEK via `gcloud`/API (`kmsKeyNames`). | Global financial ledgers, inventory, gaming backends needing global ACID SQL writes. |
| **Firestore** *(Native vs. Datastore; Standard vs. Enterprise)* | Serverless NoSQL document DB | Auto-scaling; strong consistency; regional or multi-region (`nam5`, `eur3`). **Native:** mobile/web/offline/realtime. **Datastore:** legacy App Engine API. **Standard:** covered indexes required, 1 MiB max doc. **Enterprise:** **MongoDB/MQL compatible**, optional indexes, joins/aggregations, **16 MiB** max doc. | GCS export/import, scheduled backups (restore creates a **new DB**), PITR up to 7d. CMEK matches `nam5`->`us`, `eur3`->`europe` (default quota 0 -> allowlist). | Mobile/web serverless apps, offline sync, or MongoDB-driver migrations (Enterprise). |
| **Cloud Bigtable** | Managed wide-column NoSQL (single row key) | Petabyte scale, millions of ops/sec, **sub-10 ms latency**; multi-cluster replication up to 8 regions (**eventually consistent**). No multi-row ACID. | Daily/on-demand table backups; restore creates a **new table**. **CMEK immutable at instance creation**; restoring CMEK backup requires CMEK destination. Admin: `gcloud bigtable`; data: **`cbt`**. | IoT telemetry, time-series, financial ticks, ad-tech, HBase / Apache Beam pipelines. |
| **BigQuery** | Serverless columnar OLAP data warehouse | Petabyte–exabyte scale; decoupled compute/storage; BigQuery ML. On-demand bills **bytes read** ($6.25/TiB, 1 TiB/mo free); Editions bill **slots**. | Unmodified tables/partitions drop **~50% to long-term storage after 90d**. Free batch `bq load` from GCS; streaming billed per GB. Partitioning + clustering cut scan cost. | BI dashboards, petabyte SQL analytics, log analysis (**not** single-row OLTP). |
| **Memorystore** *(Valkey / Redis / Memcached)* | Managed in-memory key-value cache | Sub-millisecond latency; horizontal sharding on **Valkey** and **Redis Cluster**. | **Pick Valkey** for new open-source Redis-protocol builds (+ Private Service Connect); **avoid Memcached** (deprecated by Google Cloud). | Session stores, leaderboards, hot DB query caching. |

> **Fleet governance:** Use **Database Center** for a single AI-assisted, cross-project dashboard covering inventory, availability/backup gaps, security posture (with SCC), and **NIST 800-53** compliance across Cloud SQL, AlloyDB, Spanner, Bigtable, Firestore, and Memorystore.

### 2.2 File, Object & HPC Storage

| Service | Type & Protocols | Full POSIX? | Scale & Performance | Standout Features | Pick When... |
| --- | --- | --- | --- | --- | --- |
| **Cloud Storage (+ FUSE)** | Object store (HTTP/HTTPS API; FUSE user-space mount) | **No** (no file locking; last-write-wins; atomic dir rename needs HNS) | Unlimited capacity; 4 storage classes (all ms latency) | Cheapest per GB, Autoclass, WORM locks, Dual-region Turbo | Unstructured data, lakes, backups, static assets, read-heavy ML datasets. |
| **Filestore** | Managed NAS (**NFSv3, NFSv4.1 only** — no SMB) | **Yes** | Zonal / Regional (100 GiB–100 TiB); Enterprise / GKE Multishares (up to 80 shares) | Simple GCP-native NFS, GKE `ReadWriteMany` (RWX) | Linux VMs or GKE Pods needing simple shared NFS storage. |
| **Google Cloud NetApp Volumes** | Enterprise managed NAS/SAN (**SMB 2.1/3.0/3.1.1 + NFS v3/4.1/4.2**; iSCSI/NVMe/S3 in Flex Unified ONTAP) | **Yes** (NFS) | Flex Unified, Standard, Premium, Extreme; up to 20 PiB large volumes | **Instant space-efficient snapshots**, thin cloning, **cross-region replication**, auto-tiering | **Windows SMB 3.0**, mixed SMB+NFS, SAP/DBs, enterprise ONTAP DR/cloning. |
| **Google Cloud Managed Lustre** | Managed parallel file system (native Lustre POSIX client; GCE & GKE CSI) | **Yes** (full POSIX) | 9 TiB – 80.1 PiB; up to **10 TBps** throughput | Striped parallel I/O for GPUs/TPUs; GCS import/export & event-driven GCS mirror | **AI/ML training, concurrent checkpointing, HPC simulations** saturating NAS. |

### 2.3 VM Block Storage (Durable vs. Ephemeral)

| Disk Type | Scope & Replication | Perf Scaling | Max Perf / Size | Machine-Series Constraint | Best Fit |
| --- | --- | --- | --- | --- | --- |
| **Local SSD** | Zonal, physically attached (**ephemeral** — lost on stop/restart/crash) | Scales w/ # of 375 GiB partitions | Ultra-low latency; **no boot disk** | Most series | Ephemeral scratch space, hot recomputable caches, local temp sort. |
| **Zonal Persistent Disk** (`pd-standard`/`-balanced`/`-ssd`/`-extreme`) | Zonal durable | Scales with **disk size** (except `pd-extreme`) | Up to 64 TiB | Legacy series (`E2`, `N1`, `N2`, `N2D`, `C2D`, `C2`, `T2A`, `T2D`). **Unsupported on `N4`/`C4`/`A4`.** | General boot/data on legacy VM series. |
| **Regional Persistent Disk** | **Regional sync 2 zones (RPO = 0)** | Scales with **disk size** | Up to 64 TiB | Legacy series only (`E2`, `N1`, `N2`, `T2D`, etc.). Attachable only in its 2 replica zones. | 2-zone HA failover on legacy series. |
| **Hyperdisk Balanced** | Zonal (optional async cross-region DR) | **Decoupled IOPS & throughput** | 160K IOPS / 2,400 MiB/s; 4 GiB–64 TiB | Default on modern series (`N4`, `C4`, `C3`, `A4`). **Unsupported on `C2`/`T2A`/`T2D`/`N1+GPU`.** | Modern enterprise boot disks & DBs; multi-writer up to 8 VMs; torn-write protection. |
| **Hyperdisk Balanced HA** | **Regional sync 2 zones (RPO = 0)** | **Decoupled IOPS & throughput** | 100K IOPS / 2,400 MiB/s; 4 GiB–64 TiB | Modern series (`N4`, `C4`, etc.); attachable in its 2 replica zones. | Mission-critical HA DBs needing 2-zone RPO=0 + independent IOPS/throughput scaling. |
| **Hyperdisk Extreme** | Zonal (optional async DR) | **Provisioned IOPS only** | 350K IOPS / 5,000 MiB/s; 64 GiB–64 TiB | High minimum vCPU (e.g., `C3` >=88, `C4` >=96, `N2` >=80). | Tier-0 SAP HANA, Oracle, SQL Server. |
| **Hyperdisk Throughput** | Zonal | **Provisioned throughput only** | 9,600 IOPS / 2,400 MiB/s; 2–32 TiB | Modern series (HDD-like latency). | Sequential scale-out analytics (Hadoop, Spark, Kafka), cold bulk storage. |
| **Hyperdisk ML** | Zonal (**read-only** multi-attach) | **Provisioned throughput only** | Up to 2.1M MiB/s; 4 GiB–64 TiB | Attachable simultaneously to up to **2,500 VMs**. | Shared read-only ML model weights and training datasets. |

> **Billing rule:** Durable disks (PD & Hyperdisk, including provisioned IOPS/throughput) bill continuously even when the VM is **stopped** or the disk is **unattached**, until the disk is deleted. Attached VM machine-type limits cap actual disk throughput/IOPS.

### 2.4 Cloud Storage Classes, Locations & Protection Policies

| Class | Access Cadence | Min Duration (Early-Delete Penalty) | Retrieval Fee (per GiB) | Latency & Ops Rule |
| --- | --- | --- | --- | --- |
| **Standard** | Hot / frequent | None | $0 | Millisecond access; cheapest Class A/B ops. |
| **Nearline** | <= 1x / month | **30 days** | ~$0.01 | Millisecond access; higher op cost than Standard. |
| **Coldline** | <= 1x / quarter | **90 days** | ~$0.02 | Millisecond access; higher op cost than Nearline. |
| **Archive** | <= 1x / year | **365 days** | ~$0.05 | **Still millisecond access** (not tape); highest Class A/B ops (deletes are free). |

| Feature / Policy | Exact Behavior & Exam Constraints |
| --- | --- |
| **Autoclass** | Auto-tiers unaccessed objects (**30d -> Nearline, 90d -> Coldline, 365d -> Archive**; default terminal Nearline, optional Archive) and promotes to Standard on read. Charges $0.0025/1,000 objects/30d (objects **<128 KiB** stay Standard & exempt). **Waives retrieval & early-deletion fees.** **Blocks** Lifecycle `SetStorageClass` and `matchesStorageClass`; **allows ONLY `Delete` lifecycle rules**. |
| **Soft Delete** | **Enabled by default (7 days)** on new buckets (customizable 3–90d). Retains deleted/overwritten objects for `gcloud storage restore` and **bills normal storage rates**. Disable on high-churn temp buckets via `--clear-soft-delete`. |
| **Dual-Region + Turbo Replication** | Predefined (`NAM4`, `EUR4`, `ASIA1`) or **configurable** (`--location=us --placement=us-central1,us-east1`). `--rpo=ASYNC_TURBO` guarantees **15-min RPO SLA** for new objects — supported on **Dual-region ONLY** (never Multi-region or Region). |
| **Bucket Lock vs. Object Retention Lock** | **Bucket Lock:** Uniform retention across entire bucket; once locked (`--lock-retention-period`), **irreversible** (can only increase, never shorten/remove). **Object Retention Lock:** Per-object WORM in `Unlocked` (Governance) or `Locked` (Compliance) mode. Event-based hold pauses deletion & resets retention clock on release. |
| **UBLA & PAP** | **UBLA** disables ACLs for IAM-only control; **permanent after 90 consecutive days**. **PAP** blocks `allUsers` and `allAuthenticatedUsers`. |
| **V4 Signed URLs** | Temporary `GET`/`PUT`/`DELETE` access to one object for users **without a Google account**. Max duration: **12 hours** with keyless `--impersonate-service-account` vs. **7 days** with a static SA private key file. |
| **CMEK vs. CSEK** | **CMEK:** KMS key ring **must match bucket/DB location** (cross-project OK); grant `roles/cloudkms.cryptoKeyEncrypterDecrypter` to the **service agent** first. Disabling/destroying GCS CMEK blocks object *data* reads only (listing, deleting, most metadata still work). **CSEK:** Key sent per API call; lost key = permanent data loss. |

### 2.5 Messaging, Pipelines & Data Transfer

| Category | Option | Key Operational Rule & Best Fit |
| --- | --- | --- |
| **Messaging** | **Cloud Pub/Sub** | Fully serverless, zero broker/partition sizing, $0 at idle (pay per GB), at-least-once default, ordering keys, up to 31d retention, Push/Pull/BigQuery/GCS subscriptions. Default for greenfield GCP event-driven apps. |
| **Messaging** | **Managed Service for Apache Kafka** | Google-managed Kafka brokers (you size vCPU/RAM/partitions), standard **Apache Kafka protocol**, **Kafka Connect** & Kafka Streams, explicit consumer-group **offset replay**, multi-cloud portability. |
| **Processing** | **Dataflow** | Serverless **Apache Beam** unified batch/streaming ETL; exactly-once streaming with Pub/Sub pull + BigQuery Storage Write API. Stop streaming jobs with **`drain`** (finishes in-flight data) vs. **`cancel`** (hard stop, drops data). |
| **Transfer** | **`gcloud storage cp` / `rsync`** | Auto-parallel CLI (replaces `gsutil -m`), GBs to low TBs. Parallel composite uploads (>150 MiB, <=32 chunks) yield **CRC32C only (no MD5)** and need delete perms for temp chunks. |
| **Transfer** | **Storage Transfer Service** | Managed server-side cloud-to-cloud (AWS S3, Azure Blob, HTTP/HTTPS, GCS-to-GCS) OR **on-premises agent pools** (Docker/Podman, POSIX/NFS/SMB, **bandwidth throttling**, TLS + CRC32C) for TBs–PBs over WAN/Interconnect. |
| **Transfer** | **Transfer Appliance** | Physical encrypted SSD hardware (**TA40** 40 TB / **TA300 V2** 300 TB) shipped offline when WAN is slow or saturated and online upload would take weeks/months. |

---

## 3. Exam Trigger Word -> Instant Answer

| Exam Trigger Phrase | Instant Answer |
| --- | --- |
| Global relational SQL + ACID + horizontal write scaling + petabytes + 99.999% SLA | **Cloud Spanner** |
| PostgreSQL + 4x OLTP + live analytical queries / columnar engine / HTAP without ETL lag | **AlloyDB for PostgreSQL** |
| Regional MySQL/Postgres/SQL Server + 99.99% SLA incl. maintenance + 35d PITR + zero-data-loss cross-region switchover | **Cloud SQL Enterprise Plus** + cross-region DR replica |
| Mobile/web app + offline persistence + real-time listeners | **Firestore (Native mode)** |
| Existing MongoDB drivers/MQL + 6–16 MiB docs + optional indexes / aggregations | **Firestore Enterprise edition** |
| Petabyte IoT/time-series + millions of single-key writes/sec + sub-10 ms latency + HBase API | **Cloud Bigtable** (data plane: **`cbt` CLI**) |
| Serverless petabyte SQL analytics + estimate on-demand scan cost at $0 | **BigQuery** + **`bq query --dry_run`** (bills **bytes read**, not returned) |
| Free BigQuery ingest from GCS (Parquet/Avro/ORC/CSV/JSON) | **`bq load`** (streaming Storage Write API costs per GB) |
| Sub-millisecond open-source Redis-protocol cache + PSC + avoid deprecated engine | **Memorystore for Valkey** (never Memcached) |
| Single AI-assisted cross-project DB fleet health, backup gaps, NIST 800-53 compliance | **Database Center** |
| Existing Kafka clients, Kafka Connect, explicit partition offset replay, multi-cloud portability | **Managed Service for Apache Kafka** |
| Stop streaming Dataflow pipeline with zero in-flight data loss | **`gcloud dataflow jobs drain`** (never `cancel`) |
| Shared **SMB 3.0** (+ NFS) + instant snapshots + cross-region volume replication | **Google Cloud NetApp Volumes** |
| Simple Linux or GKE `ReadWriteMany` **NFS-only** shared file system | **Filestore** |
| **Multi-TB/s POSIX parallel file system** for GPU/TPU training & concurrent checkpointing | **Google Cloud Managed Lustre** |
| `N4`/`C4` VM + synchronous 2-zone HA (`RPO = 0`) + decoupled IOPS & throughput | **Hyperdisk Balanced High Availability** (`hyperdisk-balanced-high-availability`) |
| Read-only ML weights attached concurrently to hundreds/thousands of GPU VMs | **Hyperdisk ML** (up to 2,500 VMs) |
| Sequential Hadoop/Spark/Kafka analytics block disk with provisioned MiB/s only | **Hyperdisk Throughput** |
| Unpredictable GCS access + zero retrieval/early-delete fees + Delete lifecycle rule | **Autoclass** (+ `Delete` lifecycle rule only; no `SetStorageClass`) |
| High-churn GCS bucket still billed for objects deleted nightly | **Soft Delete** (7d default) -> disable with **`--clear-soft-delete`** |
| Pin GCS data to 2 exact regions + guaranteed **15-min RPO SLA** | Configurable **Dual-region** (`--placement=... --rpo=ASYNC_TURBO`) |
| Irreversible bucket-wide WORM compliance (even Org Admin / Google Support can't shorten) | **Bucket Lock** (`--retention-period` + `--lock-retention-period`) |
| Temporary object download/upload for external user without a Google account or static SA key | **V4 Signed URL** via `--impersonate-service-account` (**12h max**) |
| TBs–PBs from S3/Azure or on-prem over good WAN with bandwidth throttling | **Storage Transfer Service** (agent pools for on-prem) |
| Tens/hundreds of TBs over slow or saturated WAN | **Transfer Appliance** (TA40 / TA300 V2) |

---

## 4. Don't Confuse These (High-Yield Exam Traps)

1. **Cloud SQL HA vs. Multi-Region DR:** Cloud SQL HA replicates synchronously across **zones within one region**—it does **not** survive a regional outage. Multi-region DR requires a **cross-region read replica** (manual promote on Enterprise; advanced DR failover/zero-data-loss switchover on Enterprise Plus).
2. **AlloyDB vs. Spanner vs. BigQuery:** All three speak SQL, but **AlloyDB** = regional high-perf PostgreSQL OLTP + live HTAP columnar analytics; **Spanner** = global horizontal ACID **OLTP** writes; **BigQuery** = serverless columnar **OLAP** warehouse (never single-row OLTP).
3. **BigQuery Bytes Read vs. Bytes Returned (and the `LIMIT` Trap):** On-demand pricing bills **bytes read/scanned**, never bytes returned. `SELECT * ... LIMIT 10` still scans the full table. Always inspect cost with `bq query --dry_run` ($0), guard with `--maximum_bytes_billed`, select specific columns, and **partition + cluster** tables.
4. **Hyperdisk Balanced HA vs. Hyperdisk Throughput (+ Async Replication) vs. Regional PD:**
   - **Asynchronous Replication** never guarantees `RPO = 0` (recent writes can be lost).
   - **Hyperdisk Throughput** is zonal, HDD-like latency, throughput-only (for Spark/Hadoop/Kafka), not transactional DBs.
   - **Persistent Disk** scales perf with size and is **unsupported on `N4`/`C4`/`A4`**; **Hyperdisk** is unsupported on `C2`/`T2A`/`T2D`/`N1+GPU`.
5. **Autoclass + Lifecycle `SetStorageClass` vs. `Delete`:** Autoclass **blocks** `SetStorageClass` and `matchesStorageClass` rules, **but `Delete` lifecycle rules ARE allowed**. Also remember objects `<128 KiB` stay in Standard and skip the management fee.
6. **Soft Delete vs. Bucket Lock vs. Object Versioning:** **Soft Delete** is ON by default (**7 days**) and **bills storage for deleted objects** (disable with `--clear-soft-delete` on temp buckets). **Bucket Lock** *prevents* deletion for WORM compliance—it never purges faster. **Object Versioning** retains noncurrent copies (also billed—pair with lifecycle rules).
7. **Dual-Region Turbo Replication vs. Multi-Region:** `--rpo=ASYNC_TURBO` (15-min RPO SLA) works **ONLY on Dual-region buckets**—never Multi-region (`US`/`EU`) or single Region.
8. **Filestore vs. NetApp Volumes vs. Managed Lustre vs. GCS FUSE:** **Filestore** is **NFS-only** (no SMB 3.0). Pick **NetApp Volumes** for **SMB 3.0** (+ NFS, instant snapshots, cross-region replication). Pick **Managed Lustre** for **multi-TB/s POSIX parallel GPU/TPU AI & HPC**. **GCS FUSE** is **not** full POSIX (no file locking).
9. **Memorystore for Valkey vs. Deprecated Memcached:** Always pick **Memorystore for Valkey** for new open-source Redis-protocol caches; **Memorystore for Memcached is deprecated**.
10. **CMEK Immutability, Location & Metadata:** Cloud SQL and Bigtable CMEK must be set at **creation time** (cannot toggle in place). KMS key ring **must match data location** (cross-project is allowed; `global` fails). Grant `roles/cloudkms.cryptoKeyEncrypterDecrypter` to the **service agent** beforehand. Destroying a GCS CMEK blocks reading object *data*, **not** listing, deleting, or reading most metadata.
11. **Backup Restore Targets:** **AlloyDB, Spanner, Firestore, and Bigtable** restores always create a **new** cluster/database/table; only **Cloud SQL** supports restoring in place over the same instance.
12. **Archive Latency & Composite Object Checksums:** GCS **Archive** still serves reads in **milliseconds** (no tape restore delay), just with 365-day min duration and higher retrieval/op fees. Parallel composite uploads (>150 MiB) produce a **CRC32C hash only (no MD5)**.
13. **UBLA 90-Day Lock-In & Signed URL Max Duration:** UBLA becomes **irreversible after 90 consecutive days**. Keyless V4 Signed URLs (`--impersonate-service-account`) cap at **12 hours** (static key file caps at **7 days**).
14. **Bigtable `gcloud` vs. `cbt`, and BigQuery `INFORMATION_SCHEMA` Scope:** Use `gcloud bigtable` for admin and **`cbt`** for data-plane row reads/writes. BigQuery `INFORMATION_SCHEMA.JOBS_BY_PROJECT` is **strictly region-scoped** (e.g., `` `region-us.INFORMATION_SCHEMA.JOBS_BY_PROJECT` ``).
15. **Database Center vs. Cloud Hub:** **Database Center** is the AI-assisted multi-engine database fleet health/backup/NIST 800-53 compliance dashboard; **Cloud Hub** is general app-centric operations/events.

---

## 5. High-Signal CLI Patterns

```bash
# --- Cloud Storage: Dual-Region Turbo + UBLA + PAP + Autoclass ---
gcloud storage buckets create gs://my-dr-bucket \
  --location=us --placement=us-central1,us-east1 --rpo=ASYNC_TURBO \
  --uniform-bucket-level-access --public-access-prevention \
  --enable-autoclass --autoclass-terminal-storage-class=ARCHIVE

# Disable default 7-day Soft Delete on high-churn temp buckets & restore soft-deleted objects
gcloud storage buckets update gs://my-temp-bucket --clear-soft-delete
gcloud storage ls --soft-deleted gs://my-prod-bucket/
gcloud storage restore gs://my-prod-bucket/file.csv#1700000000000000

# Bucket Lock (irreversible once locked) & Lifecycle JSON
gcloud storage buckets update gs://my-worm-bucket --retention-period=365d
gcloud storage buckets update gs://my-worm-bucket --lock-retention-period
gcloud storage buckets update gs://my-bucket --lifecycle-file=lifecycle.json

# Keyless V4 Signed URL (12h max) & CMEK service-agent authorization
gcloud storage sign-url gs://my-bucket/doc.pdf --duration=4h --http-verb=GET \
  --impersonate-service-account=signer-sa@my-proj.iam.gserviceaccount.com
gcloud storage service-agent --project=BUCKET_PROJ \
  --authorize-cmek=projects/KMS_PROJ/locations/us-central1/keyRings/RING/cryptoKeys/KEY
gcloud storage buckets update gs://my-bucket \
  --default-encryption-key=projects/KMS_PROJ/locations/us-central1/keyRings/RING/cryptoKeys/KEY

# Data loading & transfer (gcloud storage replaces legacy gsutil)
gcloud storage cp -r ./data/ gs://my-bucket/data/
gcloud storage rsync -r --delete-unmatched-destination-objects ./data/ gs://my-bucket/data/
gcloud transfer jobs create s3://src-bucket gs://dest-bucket \
  --source-creds-file=aws-creds.json --schedule-repeats-every=24h

# --- BigQuery: Cost Guardrails, Free Batch Load, CMEK & Job Auditing ---
bq query --dry_run --use_legacy_sql=false 'SELECT id FROM `ds.tbl` WHERE dt="2026-01-01"'
bq query --use_legacy_sql=false --maximum_bytes_billed=1073741824 'SELECT id FROM `ds.tbl`'
bq load --source_format=PARQUET my_ds.my_tbl gs://my-bucket/path/*.parquet
bq mk --dataset --location=US --default_kms_key=projects/KMS_PROJ/locations/us/keyRings/R/cryptoKeys/K PROJ:sec_ds
bq ls -j --all_users
bq show -j JOB_ID

# --- Databases & Dataflow Operations ---
gcloud sql connect my-sql --user=postgres
gcloud spanner databases execute-sql my-db --instance=my-inst --sql='SELECT 1' --query-mode=PROFILE
cbt read my-bigtable-table count=5
gcloud firestore databases update --database='(default)' --enable-pitr
gcloud dataflow jobs drain JOB_ID --region=us-central1   # graceful zero-loss streaming stop
gcloud dataflow jobs cancel JOB_ID --region=us-central1  # immediate hard stop (drops in-flight)

# --- VM Block Storage: Hyperdisk Balanced & Regional Hyperdisk Balanced HA ---
gcloud compute disks create db-data --zone=us-central1-a --size=500GB \
  --type=hyperdisk-balanced --provisioned-iops=20000 --provisioned-throughput=500
gcloud compute disks create ha-db-disk --region=us-central1 \
  --replica-zones=us-central1-a,us-central1-b --size=500GB \
  --type=hyperdisk-balanced-high-availability
gcloud compute instances attach-disk db-vm-1 --disk=ha-db-disk \
  --disk-scope=regional --device-name=ha-db-disk --zone=us-central1-a
```
