---
question: "For Google Cloud ACE Sections 2.1 and 3.1 (Compute Engine, VM Storage, and Accelerators), how should an engineer choose between GCP compute options, configure and operate Compute Engine VMs, MIGs, Zonal/Regional Persistent Disks vs. Google Cloud Hyperdisk, snapshots/images, and GPUs vs. TPUs?"
researched: 2026-12-19
confidence: confident
versions:
  - Google Cloud Compute Engine / Cloud Run / Cloud TPU / IAP / Gemini Platform docs: live official docs checked 2026-12-19 (docs.cloud.google.com)
  - Local ACE Exam Guide: /Users/isaacsimms/Desktop/repos/LabAndLearn/AceCert(CloudEngineerCertFromGoogle)/ACE-Exam-Guide.md
---

# GCP Compute Engine, VM Storage, and Accelerators for the ACE Exam

## Answer

Pick the highest-abstraction compute option that meets workload constraints: start with **Agent Runtime** (AI agents) and **Cloud Run / Cloud Run functions** (serverless containers and events), drop to **GKE** (Kubernetes orchestration) when needed, and use **Compute Engine** only when you need full OS/VM control.

On Compute Engine, anchor your architecture on five defaults:
- **Access:** **OS Login + Identity-Aware Proxy (IAP) tunneling** for secure access without public IPs.
- **Availability & scaling:** **Regional Instance Templates + Managed Instance Groups (MIGs)** for high availability (HA) and autoscaling.
- **Block storage:** **Hyperdisk** (on modern machine series) or **Persistent Disk** (on legacy series), with regional synchronous replication for RPO=0 HA.
- **Backups & images:** **Standard snapshots + schedules** for single-disk disaster recovery (DR), **Custom Images** for golden boot disks, and **Machine Images** for multi-disk VM cloning.
- **Accelerators:** **GPUs** for flexible or custom ML workloads, and **TPUs** for large-scale XLA matrix-heavy training.

## Findings

### 1. High-Level Compute Decision Matrix (ACE 2.1 & 3.1)

| Service | Abstraction | Pick When... | Key Capabilities / Exam Signals |
| --- | --- | --- | --- |
| **Compute Engine (GCE)** | IaaS (VMs) | You need OS/kernel control, lift-and-shift legacy apps, custom licensing, or full host networking. | Custom machine types, Spot VMs, MIGs, Hyperdisk/PD, GPUs/TPUs. — [T2] [Compute Engine docs](https://docs.cloud.google.com/compute/docs/disks) |
| **GKE** | Managed Kubernetes (Autopilot / Standard) | You need portable Kubernetes orchestration, multi-container Pods, StatefulSets, sidecars, or fine-grained cluster networking. | Autopilot manages nodes (pay per Pod requests); regional & private clusters; HPA/VPA. — [T1] [ACE-Exam-Guide.md](file:///Users/isaacsimms/Desktop/repos/LabAndLearn/AceCert(CloudEngineerCertFromGoogle)/ACE-Exam-Guide.md) |
| **Cloud Run** | Serverless containers / source-to-container | You want zero cluster/VM ops, scale-to-zero, fast autoscaling, and built-in HTTPS/gRPC/WebSockets or background jobs. | 4 resource types: **Services** (HTTP/events), **Jobs** (run-to-completion), **Worker pools** (always-on queue consumers like Kafka/Pub/Sub), **Instances** (long-lived singletons); built-in traffic splitting. — [T2] [What is Cloud Run](https://docs.cloud.google.com/run/docs/overview/what-is-cloud-run) |
| **Cloud Run functions** | Serverless event-driven functions (FaaS) | You want single-purpose code triggered by HTTP, Pub/Sub, Cloud Storage, or Eventarc with minimal boilerplate. | Formerly *Cloud Functions*; now unified on Cloud Run infrastructure (1st gen & v2 API remain for legacy compatibility). — [T2] [Functions overview](https://docs.cloud.google.com/functions/docs/concepts/overview) |
| **Agent Runtime (Gemini Enterprise Agent Platform)** | Managed serverless AI agent runtime | You are deploying, scaling, and governing production AI agents (ADK, LangChain, LangGraph, LlamaIndex, custom). | Formerly *Vertex AI Agent Engine*; provides serverless scaling, **Sessions**, **Memory Bank**, **Evaluation Service**, **IAM Agent Identity**, **Agent Gateway**, and Cloud Trace/Logging. — [T1] [ACE-Exam-Guide.md](file:///Users/isaacsimms/Desktop/repos/LabAndLearn/AceCert(CloudEngineerCertFromGoogle)/ACE-Exam-Guide.md) · [T2] [Scale your agents](https://docs.cloud.google.com/gemini/platform/scale) |

**Exam Trap:** Do not confuse **Cloud Run** (general stateless containers/APIs) with **Agent Runtime on Gemini Enterprise Agent Platform** when the prompt specifically asks to host/scale AI agents with managed sessions, long-term memory, and agent evaluation. — [T2] [Scale your agents](https://docs.cloud.google.com/gemini/platform/scale)

---

### 2. Compute Engine VM Lifecycle, Configuration & Operations

#### Availability Policies & Live Migration
- **Host maintenance policy** controls what happens during host maintenance: `MIGRATE` (live migration, default for standard VMs) vs. `TERMINATE` (stop VM). — [T2] [Set host maintenance policy](https://docs.cloud.google.com/compute/docs/instances/setting-vm-host-options)
- **E2 VMs** can *only* live migrate during host maintenance (unless Spot/preemptible). — [T2] [Set host maintenance policy](https://docs.cloud.google.com/compute/docs/instances/setting-vm-host-options)
- **Must use `TERMINATE` (cannot live migrate):** VMs with **GPUs or TPUs**, **Spot / preemptible VMs**, bare metal instances, H4D, instances with Cloud RDMA NICs, and Z3/Z4D/Z4M above Titanium SSD thresholds. — [T2] [Set host maintenance policy](https://docs.cloud.google.com/compute/docs/instances/setting-vm-host-options)

#### Spot VMs
- Excess capacity priced up to **91% cheaper** than standard on-demand VMs (applies to many machine types, GPUs, TPUs, and Local SSDs). — [T2] [Spot VMs](https://docs.cloud.google.com/compute/docs/instances/spot)
- **No minimum or maximum runtime** (unlike legacy preemptible VMs' 24-hour cap), unless you set a runtime limit. — [T2] [Spot VMs](https://docs.cloud.google.com/compute/docs/instances/spot)
- **Limitations:** Can be preempted at any time (`STOP` by default, or `DELETE`). They offer **no live migration**, **no automatic restart**, **no SLA**, and **no Free Tier credits**, and are unsupported on bare metal and A4X/A4X Max/A5X. Best for stateless or fault-tolerant batch jobs. — [T2] [Spot VMs](https://docs.cloud.google.com/compute/docs/instances/spot)

```bash
gcloud compute instances create batch-worker-1 \
    --zone=us-central1-a \
    --machine-type=e2-standard-4 \
    --provisioning-model=SPOT \
    --instance-termination-action=STOP
```

#### Custom Machine Types
- Available **only** on general-purpose `N` and `E` series (`N4`, `N4D`, `N4A`, `N2`, `N2D`, `E2`, `N1`) and accelerator-optimized `G2`—ideal when predefined ratios waste RAM/vCPU or per-vCPU software licenses. — [T2] [Create a VM with a custom machine type](https://docs.cloud.google.com/compute/docs/instances/creating-instance-with-custom-machine-type)
- Use `-ext` suffix for extended memory beyond standard memory-to-vCPU ratios (e.g., `n2-custom-2-20480-ext`). — [T2] [Create a VM with a custom machine type](https://docs.cloud.google.com/compute/docs/instances/creating-instance-with-custom-machine-type)

```bash
# Shorthand (SERIES-custom-VCPUS-MEMORY_MB) or explicit flags:
gcloud compute instances create app-vm \
    --zone=us-central1-a \
    --machine-type=n2-custom-4-16384
# Equivalent explicit flags:
gcloud compute instances create app-vm \
    --zone=us-central1-a \
    --custom-vm-type=n2 --custom-cpu=4 --custom-memory=16384MB
```

#### Remote Access & Fleet Operations

| Tool / Feature | Purpose | Key Mechanics & IAM |
| --- | --- | --- |
| **Metadata SSH Keys** | Default SSH auth when OS Login is off. | Keys stored in project or instance metadata (`gcloud compute ssh` auto-manages keys). Harder to revoke at scale. — [T2] [Add SSH keys to VMs](https://docs.cloud.google.com/compute/docs/connect/add-ssh-keys) |
| **OS Login** | Recommended IAM-based Linux SSH management at scale. | Set metadata `enable-oslogin=TRUE` (project or VM). Ties Linux UID to Google Identity, supports 2FA, and revokes access immediately when the IAM role is removed. Roles: `roles/compute.osLogin` (non-sudo) vs. `roles/compute.osAdminLogin` (sudo). — [T2] [About OS Login](https://docs.cloud.google.com/compute/docs/oslogin) |
| **IAP TCP Forwarding** | Secure SSH/RDP to VMs with **no external IP**. | Requires an ingress firewall rule allowing TCP `22`/`3389` from **`35.235.240.0/20`** (IPv4) or `2600:2d00:1:7::/64` (IPv6), plus IAM role **`roles/iap.tunnelResourceAccessor`**. — [T2] [Use IAP for TCP forwarding](https://docs.cloud.google.com/iap/docs/using-tcp-forwarding) |
| **Serial Console** | Out-of-band text console for boot, GRUB, kernel, or network lockouts. | 4 virtual ports (port 1 = serial console). Read-only logs via `getSerialPortOutput` / Cloud Logging; interactive access requires metadata `serial-port-enable=TRUE`. — [T2] [Troubleshooting using the serial console](https://docs.cloud.google.com/compute/docs/troubleshooting/troubleshooting-using-serial-console) |
| **VM Manager** | Fleet OS management (Windows & Linux). | Uses the guest OS Config agent for 3 services: **Patch** (on-demand/scheduled OS patches + compliance), **OS Inventory** (installed packages/kernel/vulnerabilities), and **OS Policies** (declarative package/repo enforcement). Managed via `gcloud compute os-config patch-jobs` / `os-policy-assignments` (Console or CLI). — [T2] [About VM Manager](https://docs.cloud.google.com/compute/docs/vm-manager) |

```bash
# Metadata SSH Keys (default when OS Login is off)
gcloud compute ssh my-vm --zone=us-central1-a

# OS Login (IAM-based Linux SSH)
gcloud compute instances create my-vm --zone=us-central1-a --metadata=enable-oslogin=TRUE

# IAP TCP Forwarding (SSH or RDP without an external IP)
gcloud compute ssh my-vm --zone=us-central1-a --tunnel-through-iap
gcloud compute start-iap-tunnel my-win-vm 3389 --local-host-port=localhost:13389 --zone=us-central1-a

# Serial Console (enable interactive access, then connect to port 1)
gcloud compute instances add-metadata my-vm --zone=us-central1-a --metadata=serial-port-enable=TRUE
gcloud compute connect-to-serial-port my-vm --zone=us-central1-a --port=1
```

**Exam Traps:**
- Enabling **OS Login** disables metadata-based SSH keys on that VM; if SSH stops working after turning on OS Login, check for `roles/compute.osLogin` or `roles/compute.osAdminLogin` (plus `roles/iam.serviceAccountUser` if the VM has a service account attached). — [T2] [About OS Login](https://docs.cloud.google.com/compute/docs/oslogin)
- For **IAP tunneling**, memorize the source CIDR **`35.235.240.0/20`** and IAM role **`roles/iap.tunnelResourceAccessor`** (and remember: no public IP or bastion host is needed). — [T2] [Use IAP for TCP forwarding](https://docs.cloud.google.com/iap/docs/using-tcp-forwarding)

---

### 3. Instance Templates & Managed Instance Groups (MIGs)

#### Instance Templates
- **Immutable** VM blueprints (machine type, boot image, disks, startup script, labels, network) required to create MIGs; to "update" a template, create a new template and roll it out. — [T2] [Instance templates](https://docs.cloud.google.com/compute/docs/instance-templates)
- **Regional vs. Global:** Google recommends **regional** instance templates (`--instance-template-region`) for fault isolation and data residency unless you must reuse the same template across multiple regions. Referencing a zonal resource (e.g., an existing zonal disk) restricts the template to that zone. — [T2] [Instance templates](https://docs.cloud.google.com/compute/docs/instance-templates)

#### Zonal vs. Regional & Stateless vs. Stateful MIGs
- **Managed vs. Unmanaged:** Only **MIGs** provide autoscaling, autohealing, multi-zone HA, and automated rolling/canary updates. Unmanaged instance groups only group heterogeneous VMs behind a load balancer. — [T2] [Instance groups](https://docs.cloud.google.com/compute/docs/instance-groups)
- **Zonal vs. Regional MIG:** Zonal runs in one zone; **Regional MIG** spreads VMs across multiple zones in a region to survive zonal outages (recommended for production). — [T2] [Instance groups](https://docs.cloud.google.com/compute/docs/instance-groups)
- **Stateless vs. Stateful MIG:**

| Feature | Stateless MIG (Default) | Stateful MIG |
| --- | --- | --- |
| **Best for** | Web frontends, stateless APIs, batch workers from a queue. | Databases (MySQL, Postgres, Cassandra, Kafka), legacy monoliths, checkpointed batch. |
| **Preserved on recreate/update** | Instance name only (disks/IPs recreated fresh). | Instance name, **persistent disks**, **IP addresses**, and **instance metadata**. |
| **Autohealing & Rolling Updates** | Yes | Yes |
| **Horizontal Autoscaling** | **Yes** | **No** (scaling stateful shards requires app-level rebalancing). |

— [T2] [Stateful MIGs](https://docs.cloud.google.com/compute/docs/instance-groups/stateful-migs)

#### Autoscaling, Autohealing & Rolling Updates

- **Autoscaler signals:** Average **CPU utilization** (default), **HTTP load balancing serving capacity**, **Cloud Monitoring metrics**, or **schedules**. When multiple signals are configured, the autoscaler picks the **largest** recommended replica count. Requires the Compute Engine Service Agent (`service-PROJECT_NUMBER@compute-system.iam.gserviceaccount.com` with `roles/compute.serviceAgent`). — [T2] [Autoscaling groups of instances](https://docs.cloud.google.com/compute/docs/autoscaler)

```bash
# 1. Create a regional instance template
gcloud compute instance-templates create web-tpl-v1 \
    --instance-template-region=us-central1 \
    --machine-type=e2-standard-4 \
    --image-family=debian-13 --image-project=debian-cloud

# 2. Create a regional MIG from the template
gcloud compute instance-groups managed create web-mig \
    --region=us-central1 --size=3 \
    --template=projects/PROJECT_ID/regions/us-central1/instanceTemplates/web-tpl-v1

# 3. Configure CPU autoscaling
gcloud compute instance-groups managed set-autoscaling web-mig \
    --region=us-central1 --min-num-replicas=2 --max-num-replicas=20 \
    --target-cpu-utilization=0.60 --cool-down-period=90

# 4. Attach an autohealing health check & run a rolling update
gcloud compute health-checks create http web-hc --port=80
gcloud compute instance-groups managed update web-mig \
    --region=us-central1 --health-check=web-hc --initial-delay=180
gcloud compute instance-groups managed rolling-action start-update web-mig \
    --region=us-central1 --version=template=projects/PROJECT_ID/regions/us-central1/instanceTemplates/web-tpl-v2
```
— [T2] [Create instance templates](https://docs.cloud.google.com/compute/docs/instance-templates/create-instance-templates) · [T2] [Scaling based on CPU](https://docs.cloud.google.com/compute/docs/autoscaler/scaling-cpu)

**Exam Traps:**
- If an autoscaler stops scaling after IAM cleanup, check that the **Compute Engine Service Agent** (`roles/compute.serviceAgent`) wasn't removed. — [T2] [Autoscaling groups of instances](https://docs.cloud.google.com/compute/docs/autoscaler)
- **Autohealing** uses an application-level health check (HTTP/TCP) rather than just checking VM status; set `--initial-delay` long enough for boot/startup scripts or the MIG will enter a recreate loop. — [T2] [Instance groups](https://docs.cloud.google.com/compute/docs/instance-groups)

---

### 4. VM Block Storage: Persistent Disk vs. Regional PD vs. Google Cloud Hyperdisk

- **Temporary vs. Durable:** **Local SSD / Titanium SSD** is physically attached ephemeral storage—fastest latency, **lost on VM stop/suspend/restart/crash**, and **cannot be a boot disk**. Durable block storage (**Hyperdisk** and **Persistent Disk**) is network-attached, encrypted at rest/in transit by default, and survives VM stop/delete. — [T2] [Choose a disk type](https://docs.cloud.google.com/compute/docs/disks)
- **Core Architectural Difference:**
  - **Persistent Disk (1st gen):** Performance scales with **disk size** (except `pd-extreme`, which allows provisioned IOPS). To get more IOPS/throughput on `pd-balanced`/`pd-ssd`, you must grow capacity. — [T2] [Choose a disk type](https://docs.cloud.google.com/compute/docs/disks)
  - **Google Cloud Hyperdisk (next gen, recommended):** Built on Titanium storage offload, Hyperdisk **decouples performance from capacity**—you independently provision and live-adjust IOPS and/or throughput without resizing the disk. It also adds **built-in torn write protection** (128 KB atomic writes on 1 MB boundaries, letting databases like MySQL/InnoDB disable doublewrite buffers for up to 25% higher write throughput), **Hyperdisk Storage Pools** (bulk capacity/performance), and **Asynchronous Replication** (cross-region DR for Balanced, Balanced HA, and Extreme). — [T2] [Google Cloud Hyperdisk overview](https://docs.cloud.google.com/compute/docs/disks/hyperdisks)

#### Storage Comparison Matrix

| Disk Type | Scope / Replication | Decoupled Perf? | Max IOPS / Throughput (per volume) | Size Range | Best Fit |
| --- | --- | --- | --- | --- | --- |
| **`pd-standard`** (HDD) | Zonal (or Regional 2-zone) | No (scales w/ size) | Lower HDD-tier | Up to 64 TiB | Bulk sequential, cold/batch, dev/test on legacy series. |
| **`pd-balanced`** (SSD) | Zonal (or Regional 2-zone) | No (scales w/ size) | Mid SSD-tier | Up to 64 TiB | Default general-purpose boot/data on 1st/2nd-gen series (E2, N1, N2). |
| **`pd-ssd`** (SSD) | Zonal (or Regional 2-zone) | No (scales w/ size) | Higher SSD-tier | Up to 64 TiB | Low-latency DBs/apps on legacy series. |
| **`pd-extreme`** (SSD) | Zonal only | Provisioned IOPS | High enterprise DB | — | Legacy high-IOPS DBs on older series. |
| **Regional PD** (`pd-standard`/`-balanced`/`-ssd`) | **Regional (sync 2 zones, RPO=0)** | No (scales w/ size) | Same tier as zonal PD | Up to 64 TiB | HA failover across 2 zones on legacy machine series; attachable only to VMs in its 2 replica zones. |
| **Hyperdisk Balanced** (`hyperdisk-balanced`) | Zonal (async DR optional) | **Yes** (IOPS & throughput) | **160,000 IOPS** / **2,400 MiB/s** | 4 GiB – 64 TiB | Default for modern series: enterprise apps, boot disks, Postgres/MySQL; multi-writer up to 8 VMs. |
| **Hyperdisk Balanced HA** (`hyperdisk-balanced-high-availability`) | **Regional (sync 2 zones, RPO=0)** | **Yes** (IOPS & throughput) | **100,000 IOPS** / **2,400 MiB/s** | 4 GiB – 64 TiB | Mission-critical HA DBs/clusters needing zonal failover; multi-writer up to 8 VMs. |
| **Hyperdisk Extreme** (`hyperdisk-extreme`) | Zonal (async DR optional) | **IOPS only** (throughput scales w/ IOPS) | **350,000 IOPS** / **5,000 MiB/s** | 64 GiB – 64 TiB | Tier-0 SAP HANA, Oracle, SQL Server (requires min vCPUs, e.g., C3 ≥88, C4 ≥96, N2 ≥80). |
| **Hyperdisk Throughput** (`hyperdisk-throughput`) | Zonal | **Throughput only** (IOPS scales w/ throughput) | **9,600 IOPS** / **2,400 MiB/s** | 2 TiB – 32 TiB | Scale-out analytics (Hadoop, Spark, Kafka), cold data (HDD-like latency). |
| **Hyperdisk ML** (`hyperdisk-ml`) | Zonal | **Throughput only** | **33.5M IOPS** / **2.1M MiB/s** | 4 GiB – 64 TiB | Read-only shared training/inference weights attached to up to **2,500 VMs**. |

— [T2] [Choose a disk type](https://docs.cloud.google.com/compute/docs/disks) · [T2] [Google Cloud Hyperdisk overview](https://docs.cloud.google.com/compute/docs/disks/hyperdisks) · [T2] [Create and manage regional disks](https://docs.cloud.google.com/compute/docs/disks/regional-persistent-disk)

```bash
# Create a Hyperdisk Balanced volume with decoupled IOPS and throughput
gcloud compute disks create db-data \
    --zone=us-central1-a --size=500GB \
    --type=hyperdisk-balanced \
    --provisioned-iops=20000 --provisioned-throughput=500

# Create a Regional disk (works for pd-balanced/pd-ssd or hyperdisk-balanced-high-availability)
gcloud compute disks create ha-db-disk \
    --region=us-central1 --replica-zones=us-central1-a,us-central1-b \
    --size=500GB --type=hyperdisk-balanced-high-availability

# Attach a regional disk to a VM in one of the replica zones
gcloud compute instances attach-disk db-vm-1 \
    --disk=ha-db-disk --disk-scope=regional --device-name=ha-db-disk --zone=us-central1-a
```
— [T2] [Add a Hyperdisk volume](https://docs.cloud.google.com/compute/docs/disks/add-hyperdisk) · [T2] [Create and manage regional disks](https://docs.cloud.google.com/compute/docs/disks/regional-persistent-disk)

**Exam Traps:**
- **Machine series gates disk choice:** Latest machine series (e.g., C4, N4, A4) **do not support Persistent Disk**—they require Hyperdisk. Older series (`E2`, `N1`, `N2`, `N2D`, `C2D`) default to Persistent Disk and require contacting a Google account team to enable Hyperdisk Balanced/HA. `C2`, `T2A`, `T2D`, and `N1+GPU` do not support Hyperdisk at all. — [T2] [Choose a disk type](https://docs.cloud.google.com/compute/docs/disks) · [T2] [Google Cloud Hyperdisk overview](https://docs.cloud.google.com/compute/docs/disks/hyperdisks)
- **You still pay for stopped/unattached disks:** Provisioned capacity (and provisioned Hyperdisk/`pd-extreme` performance) is billed continuously until the disk is **deleted**, even while attached to a stopped VM or detached. — [T2] [Choose a disk type](https://docs.cloud.google.com/compute/docs/disks)
- **Performance ceiling is capped by the VM:** A Hyperdisk volume can only reach its provisioned IOPS/throughput if the attached VM's machine type supports equal or higher limits. — [T2] [Google Cloud Hyperdisk overview](https://docs.cloud.google.com/compute/docs/disks/hyperdisks)

---

### 5. Snapshots vs. Custom Images vs. Machine Images

| Backup / Template Option | Scope | Incremental? | Survives Source Disk Delete? | Supports Snapshot Schedules? | Recovery Time (RTO) & Primary Use Case |
| --- | --- | --- | --- | --- | --- |
| **Instant Snapshot** | Single disk (local zone/region, **not** geo-redundant) | Yes | **No** (deleted with source disk) | **No** | **Fastest (seconds).** Quick rollback from user/app error. *Not supported on Hyperdisk ML or Hyperdisk Throughput.* |
| **Standard Snapshot** | Single disk (geo-redundant, global by default; regional scope in Preview) | Yes | **Yes** | **Yes** | **Fast (minutes).** Primary DR backup, cross-zone/region disk cloning, scheduled backups. |
| **Archive Snapshot** | Single disk (geo-redundant cold tier, separate incremental chain) | Yes | **Yes** | **No** | **Slowest.** Lowest-cost multi-month/year compliance & audit retention. |
| **Custom Image** | Single **boot disk** (OS + apps) | No | **Yes** | No | **Golden base image** for stamping out many identical VMs or MIG instance templates. |
| **Machine Image** | **Entire VM** (config, labels, metadata, tags, maintenance policy + **all disks** crash-consistent) | Yes (differential across disks) | **Yes** | No | **Multi-disk VM backup** and full **instance cloning**. *Cannot be used as a base image for MIG templates.* |

— [T2] [Archive and standard disk snapshots](https://docs.cloud.google.com/compute/docs/disks/snapshots) · [T2] [Machine images](https://docs.cloud.google.com/compute/docs/machine-images)

#### Snapshot Schedules (Best Practice for Regular Backups)
- Created as a **regional resource policy** in the **same region as the disk** (though snapshot storage location can be a different region/multi-region). — [T2] [Create schedules for disk snapshots](https://docs.cloud.google.com/compute/docs/disks/scheduled-snapshots)
- **CLI/Console always requires `--max-retention-days`** (REST can omit it for indefinite retention). Works with **CMEK** (customer-managed encryption keys), but **not CSEK** (customer-supplied encryption keys). — [T2] [Create schedules for disk snapshots](https://docs.cloud.google.com/compute/docs/disks/scheduled-snapshots)

```bash
# Standard / Archive snapshot (pass --snapshot-type=standard or archive)
gcloud compute snapshots create data-snap-1 \
    --source-disk=db-data --source-disk-zone=us-central1-a \
    --snapshot-type=standard --storage-location=us

# Instant snapshot (in-place, fast rollback)
gcloud compute instant-snapshots create data-instant-1 \
    --source-disk=db-data --zone=us-central1-a

# Snapshot schedule + attach to disk
gcloud compute resource-policies create snapshot-schedule daily-backup \
    --region=us-central1 --daily-schedule --start-time=02:00 \
    --max-retention-days=14 --on-source-disk-delete=keep-auto-snapshots \
    --storage-location=us
gcloud compute disks add-resource-policies db-data \
    --resource-policies=daily-backup --zone=us-central1-a

# Custom image (boot disk golden image) vs. Machine image (entire multi-disk VM)
gcloud compute images create web-golden-v1 \
    --source-disk=web-boot-disk --source-disk-zone=us-central1-a --family=web-golden
gcloud compute machine-images create prod-vm-clone \
    --source-instance=prod-vm --source-instance-zone=us-central1-a
```
— [T2] [Create snapshots](https://docs.cloud.google.com/compute/docs/disks/create-snapshots) · [T2] [Create instant snapshots](https://docs.cloud.google.com/compute/docs/disks/create-instant-snapshots) · [T2] [Create schedules for disk snapshots](https://docs.cloud.google.com/compute/docs/disks/scheduled-snapshots) · [T2] [Create custom images](https://docs.cloud.google.com/compute/docs/images/create-custom) · [T2] [Create machine images](https://docs.cloud.google.com/compute/docs/machine-images/create-machine-images)

**Exam Traps:**
- **Archive & Instant snapshots cannot use snapshot schedules**—only **Standard snapshots** can be scheduled. — [T2] [Archive and standard disk snapshots](https://docs.cloud.google.com/compute/docs/disks/snapshots)
- Deleting a disk **deletes all its Instant Snapshots** (Instant Snapshots do *not* protect against zonal failure or disk deletion). — [T2] [Archive and standard disk snapshots](https://docs.cloud.google.com/compute/docs/disks/snapshots)
- **Quick selection rule:** — [T2] [Machine images](https://docs.cloud.google.com/compute/docs/machine-images)
  - Back up a **single disk** periodically → **Standard snapshot + schedule**.
  - Stamp out **100 identical VMs from a configured OS** → **Custom image**.
  - Capture a point-in-time backup or clone of a **VM with 3 attached disks plus its metadata/machine type** → **Machine image**.

---

### 6. Accelerators: GPUs vs. TPUs (When to Choose & How to Attach)

#### Decision Guide: CPUs vs. GPUs vs. TPUs
- **CPUs:** Quick prototyping, small models/batch sizes, heavy custom C++ ops, or host I/O/network-bound workloads. — [T2] [Introduction to Cloud TPU](https://docs.cloud.google.com/tpu/docs/intro-to-tpu)
- **GPUs:** Medium-to-large ML models, **custom PyTorch/JAX/CUDA ops** or TensorFlow ops unsupported on TPU, workloads with **frequent branching** or non-matrix ops, **graphics/virtual workstations (NVIDIA RTX vWS)**, video transcoding, and general single-host inference/fine-tuning. — [T2] [Introduction to Cloud TPU](https://docs.cloud.google.com/tpu/docs/intro-to-tpu) · [T2] [GPU machine types](https://docs.cloud.google.com/compute/docs/gpus)
- **Cloud TPUs:** Custom Google ASICs with Matrix Multiply Units (MXUs) and high-bandwidth memory (HBM), compiled via **XLA**. Pick TPUs for models **dominated by large matrix multiplications** with **no custom ops inside the main training loop**, **large effective batch sizes**, **training runs lasting weeks/months**, or **ultra-large embeddings** (ranking/recommendation). **Avoid TPUs** for frequent branching, heavy element-wise ops, or high-precision arithmetic. — [T2] [Introduction to Cloud TPU](https://docs.cloud.google.com/tpu/docs/intro-to-tpu)

#### How to Provision / Attach (Crucial CLI Distinction)
1. **GPUs on Accelerator-Optimized series (`A2`, `A3`, `A4`, `A4X`, `A5X`, `G2`, `G4`):** GPUs are **pre-attached** by `--machine-type`—do **not** pass `--accelerator`. Always set `--maintenance-policy=TERMINATE`. — [T2] [GPU machine types](https://docs.cloud.google.com/compute/docs/gpus) · [T2] [Create an accelerator-optimized GPU VM](https://docs.cloud.google.com/compute/docs/gpus/create-gpu-vm-accelerator-optimized)
2. **GPUs on General-Purpose `N1`** (excludes `f1-micro`/`g1-small`; e.g., NVIDIA T4/P4): Attach explicitly with `--accelerator=type=...,count=...` and `--maintenance-policy=TERMINATE`. — [T2] [Create a general-purpose GPU VM](https://docs.cloud.google.com/compute/docs/gpus/create-gpu-vm-general-purpose)
3. **TPUs:** Google has moved TPU provisioning into **Compute Engine** (single-host TPU slice = **VM instance**; multi-host TPU slice = **MIG with an accelerator topology workload policy**). The legacy Cloud TPU API (`gcloud compute tpus tpu-vm ...`) is officially **deprecated**, though older exam prep materials may still reference `gcloud compute tpus tpu-vm`. — [T2] [Introduction to Cloud TPU](https://docs.cloud.google.com/tpu/docs/intro-to-tpu) · [T2] [TPU resources in Compute Engine](https://docs.cloud.google.com/tpu/docs/tpus-in-compute-engine)

```bash
# GPU on accelerator-optimized machine (GPU pre-attached by machine type; no --accelerator flag)
gcloud compute instances create train-a3 \
    --zone=us-central1-a --machine-type=a3-highgpu-1g \
    --maintenance-policy=TERMINATE \
    --image-family=debian-13 --image-project=debian-cloud

# GPU attached to N1 general-purpose VM (uses --accelerator flag)
gcloud compute instances create infer-t4 \
    --zone=us-east1-d --machine-type=n1-standard-4 \
    --accelerator=type=nvidia-tesla-t4,count=1 \
    --maintenance-policy=TERMINATE \
    --image-family=ubuntu-2204-lts --image-project=ubuntu-os-cloud

# TPU VM via modern Compute Engine API (single-host TPU slice)
gcloud compute instances create tpu-worker-1 \
    --zone=europe-west4-a --machine-type=ct6e-standard-4t \
    --image-project=ubuntu-os-accelerator-images \
    --image-family=ubuntu-accel-2204-amd64-tpu-v5e-v5p-v6e \
    --maintenance-policy=TERMINATE

# Legacy Cloud TPU API commands (deprecated, but still recognize for older ACE study material)
# gcloud compute tpus tpu-vm ssh TPU_NAME --zone=ZONE --worker=all
```
— [T2] [Create an accelerator-optimized GPU VM](https://docs.cloud.google.com/compute/docs/gpus/create-gpu-vm-accelerator-optimized) · [T2] [Create a general-purpose GPU VM](https://docs.cloud.google.com/compute/docs/gpus/create-gpu-vm-general-purpose) · [T2] [Quickstart: Create a TPU instance](https://docs.cloud.google.com/tpu/docs/quickstart-create-tpu-instance) · [T2] [Manage TPU VMs](https://docs.cloud.google.com/tpu/docs/managing-tpus-tpu-vm)

**Exam Traps:**
- Passing `--accelerator` with `a2-*`, `a3-*`, or `g2-*` is invalid/unnecessary; `--accelerator` is only for attaching GPUs to **N1** VMs. — [T2] [GPU machine types](https://docs.cloud.google.com/compute/docs/gpus)
- **GPU and TPU VMs cannot live migrate**—forgetting `--maintenance-policy=TERMINATE` causes VM creation to fail. — [T2] [Set host maintenance policy](https://docs.cloud.google.com/compute/docs/instances/setting-vm-host-options)
- Also note **regional/zonal availability** and **quotas**: GPUs and TPUs are only available in specific zones and typically start with low/zero default quota, so checking zone availability and requesting quota increases (ACE Section 1.1) is a common prerequisite. — [T2] [Overview of creating an instance with attached GPUs](https://docs.cloud.google.com/compute/docs/gpus/create-vm-with-gpus)

## Recommendation

For ACE study and real-world architecture on GCP, anchor your mental decision trees on **modern defaults** rather than legacy 2021–2023 guides:
1. Default to **Cloud Run** (or **Agent Runtime** for AI agents) before reaching for GKE or Compute Engine; drop to GCE only when OS/kernel control, legacy lift-and-shift, or specialized VM/storage topologies are required.
2. On GCE, treat **OS Login + IAP (`35.235.240.0/20`)**, **regional instance templates + regional MIGs**, **Hyperdisk** (with `Balanced HA` for RPO=0), and **Standard snapshots + schedules** as your baseline production stack.
3. The core study tradeoff is **current platform reality vs. exam-bank lag**: Google Cloud has deprecated the standalone Cloud TPU API in favor of Compute Engine TPU VMs/MIGs, and renamed *Vertex AI Agent Engine* to *Agent Runtime on Gemini Enterprise Agent Platform*. Know the **new names and GCE TPU syntax** for the current exam guide, while still recognizing legacy `gcloud compute tpus tpu-vm` and `pd-*` flags so older practice questions do not trip you up.

## Ruled out

- **Legacy Cloud TPU API (`gcloud compute tpus tpu-vm create`) as primary recommendation:** Explicitly marked deprecated / no longer under active development in official Cloud TPU docs; kept only as a recognition note for legacy exam questions. — [T2] [Introduction to Cloud TPU](https://docs.cloud.google.com/tpu/docs/intro-to-tpu) · [T2] [TPU resources in Compute Engine](https://docs.cloud.google.com/tpu/docs/tpus-in-compute-engine)
- **Preemptible VMs (v1) with 24-hour hard limit:** Superseded by **Spot VMs** (same discounts, no 24-hour max runtime). — [T2] [Spot VMs](https://docs.cloud.google.com/compute/docs/instances/spot)
- **Broken/404 doc paths checked (do not re-fetch):** `compute/docs/machine-images/choose-backup-and-recovery-option`, `compute/docs/troubleshooting/interacting-with-serial-console`, `compute/docs/tpus`, `compute/docs/disks/create-hyperdisk`, `compute/docs/instance-groups/create-mig`, `tpu/docs/migrate-from-tpu-api` (superseded by canonical URLs cited above).
- **Secondary blogs/aggregators** (`medium.com`, `dev.to`, `stackoverflow.com`, `gcpstudyhub.com`, `nirvanalabs.io`): Excluded as evidence; all claims verified directly against `docs.cloud.google.com` and the local `ACE-Exam-Guide.md`.

## Open questions

- **Live exam item lag on TPU CLI:** Official Google Cloud docs now deprecate the Cloud TPU API in favor of `gcloud compute instances create --machine-type=ct6e-...` and MIGs, while the current ACE Exam Guide says "Attach GPUs/TPUs" without naming the specific CLI subgroup. Which CLI syntax appears on the live exam pool cannot be verified from public primary docs.
- **Hyperdisk Balanced vs. Balanced HA baseline pricing/free IOPS:** Official overview docs specify provisioned limits and note that Hyperdisk Balanced/HA bill for provisioned capacity, IOPS, and throughput, while exact free-baseline thresholds (e.g., 3,000 IOPS / 140 MiB/s) live on the separate Disk Pricing page not fetched in this pass.
- **Exact `gcloud` local binary verification:** `gcloud` CLI is not installed in the local workspace (`gcloud not found`), so CLI flags were verified from official Google Cloud documentation (T2) rather than local `gcloud --help` (T1).
