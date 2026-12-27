# Lab 03 — Solution Guide & ACE Exam Takeaways

> **Spoiler Warning:** Attempt [`LAB.md`](./LAB.md) with the progressive hints before reading below.

---

## Exact Fix & Operational Commands

> **Prerequisite Shell Context:** Run from `docs/labs/lab-03-compute-mig-lb-failover/` with `_shared/env.sh` sourced and `Step 1` Terraform outputs exported.

```bash
# Task A: Update the health-check firewall rule with Google's GFE / prober CIDRs
gcloud compute firewall-rules update "${HC_FW}" \
  --project="${PROJECT_ID}" \
  --source-ranges="130.211.0.0/22,35.191.0.0/16" \
  --rules=tcp:8080

# Poll backend health until 2/2 instances report HEALTHY (~30-60s)
gcloud compute backend-services get-health "${BACKEND_SVC}" \
  --global \
  --project="${PROJECT_ID}"

for i in {1..6}; do curl -s "${LB_URL}/"; echo ""; done

# Task B: Optional autohealing simulation (wait until MIG stabilizes & 2/2 HEALTHY before rolling out v2!)
curl -s -X POST "${LB_URL}/toggle-health"
gcloud compute instance-groups managed list-instances "${MIG_NAME}" \
  --region="${REGION}" \
  --project="${PROJECT_ID}"
# Wait ~90s for autohealing recreation to finish and stabilize:
gcloud compute instance-groups managed wait-until "${MIG_NAME}" \
  --stable \
  --region="${REGION}" \
  --project="${PROJECT_ID}"

# Zero-downtime rolling update to template v2
gcloud compute instance-groups managed rolling-action start-update "${MIG_NAME}" \
  --region="${REGION}" \
  --project="${PROJECT_ID}" \
  --version="template=${TPL_V2}" \
  --max-surge=1 \
  --max-unavailable=0

gcloud compute instance-groups managed wait-until "${MIG_NAME}" \
  --stable \
  --region="${REGION}" \
  --project="${PROJECT_ID}"

# Task C: Create a Standard disk snapshot & grow data disk live from 10GB -> 20GB
gcloud compute snapshots create ace-lab-03-snap-1 \
  --project="${PROJECT_ID}" \
  --source-disk="${DATA_DISK}" \
  --source-disk-zone="${ZONE}" \
  --snapshot-type=STANDARD \
  --storage-location=us

gcloud compute disks resize "${DATA_DISK}" \
  --project="${PROJECT_ID}" \
  --zone="${ZONE}" \
  --size=20GB \
  --quiet

# Verify end-to-end completion & write evidence/receipt.md
../.venv/bin/python verify.py
```

---

## High-Yield ACE Exam Takeaways

### 1. Health-Check Firewall CIDRs & Autohealing Traps (Sections 2.1, 2.3, 3.1)
- External Application Load Balancers (`130.211.0.0/22` and `35.191.0.0/16`) terminate HTTP/TLS at Google Front Ends (GFEs) and proxy traffic directly to private MIG VMs—**backend VMs never need public IPs**, **if and only if** a VPC ingress allow rule lets `130.211.0.0/22` and `35.191.0.0/16` reach the backend port!
- **Autohealing `--initial-delay` trap:** Set `initial_delay_sec` longer than your VM boot + startup-script duration; setting it too low causes the MIG to kill and recreate VMs in an endless boot loop.
- **Immutable Instance Templates:** You cannot edit an instance template in place—create a new template (`v2`) and run `rolling-action start-update`. Prefer **Regional Instance Templates** over Global ones for regional fault isolation.

### 2. Google Cloud Load Balancer Decision Matrix (Section 2.3)
| Scenario Keyword on ACE | Right Load Balancer | Tier Note |
| --- | --- | --- |
| Global HTTP/HTTPS, path/host routing, Cloud CDN, Cloud Armor | **Global External Application LB** | Requires **Premium Tier** (single global anycast IP). |
| Single-region HTTP/HTTPS or **Standard Network Tier** cost savings | **Regional External Application LB** | Supports **Standard** or **Premium** Tier. |
| Non-HTTP TCP/SSL needing global anycast IP or SSL offload | **Global External Proxy Network LB** | Proxy (terminates TCP/TLS); **Premium Tier**. |
| **UDP** traffic, non-TCP protocols, or **raw client IP without proxy** | **Passthrough Network LB** (External or Internal) | **Regional only** (Direct Server Return). |
| Private VPC microservices reachable across *all* VPC regions / VPN | **Regional Internal Application/Passthrough LB + Global Access** | Enable `--global-access` so cross-region clients can reach it. |

### 3. Persistent Disk vs. Google Cloud Hyperdisk (Section 2.1)
- **Persistent Disk (`pd-standard`, `pd-balanced`, `pd-ssd`):** Capacity and IOPS/throughput are **coupled** (you must grow disk size to get more IOPS, except `pd-extreme`). Supported on 1st/2nd-gen series (`E2`, `N1`, `N2`).
- **Google Cloud Hyperdisk:** **Mandatory on `N4`, `C4`, `A4`** (which reject `pd-*`). Decouples performance from capacity:
  - **`hyperdisk-balanced`:** General purpose, independent IOPS + throughput.
  - **`hyperdisk-balanced-high-availability`:** **Synchronous 2-zone replication (`RPO = 0`)** + independent IOPS + throughput—pick this for HA relational databases on `N4`/`C4`!
  - **`hyperdisk-extreme`:** Tier-0 SAP HANA/Oracle (provisioned IOPS up to 350k).
  - **`hyperdisk-throughput`:** Zonal, HDD-like latency for sequential analytics (Kafka/Spark/Hadoop; 2 TiB min).
  - **`hyperdisk-ml`:** Read-only ML model weights shared across up to **2,500 VMs**.

### 4. Standard Snapshots vs. Instant/Archive Snapshots vs. Images (Section 3.1)
- **Standard Snapshot:** Incremental, geo-redundant, survives disk deletion, **only snapshot type that supports Snapshot Schedules**.
- **Instant Snapshot:** Local to zone/region, fastest rollback (seconds), **deleted automatically if source disk is deleted** (not for DR!).
- **Archive Snapshot:** Cold compliance retention; cannot use snapshot schedules.
- **Custom Image:** Boot-disk golden OS image for stamping out MIG instance templates.
- **Machine Image:** Full multi-disk VM backup/clone (all disks + metadata + machine type); **cannot** be used in MIG instance templates.
