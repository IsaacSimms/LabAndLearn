# Lab 03 — Regional MIG, Global Application Load Balancer, Rolling Update & Disk Ops

- **ACE Exam Blueprint:** Section 2.1 (*Instance templates, autoscaled Regional MIGs, Zonal/Regional Persistent Disk & Hyperdisk*), Section 2.3 (*Choosing/deploying Load Balancers & Network Service Tiers*), Section 3.1 (*Snapshots, images, MIG autohealing & rolling updates*)
- **Mode:** Break/Fix + Operate
- **Estimated Time:** 60 minutes
- **Estimated Ephemeral Cost:** `~$0.35` (Global External Application LB forwarding rule + 3 `e2-micro` VMs + 10–20 GB `pd-balanced` disk for ~1 hour — destroy immediately when done)

---

## Architecture & Scenario

You deployed a multi-zone web service behind a **Global External Application Load Balancer** (`EXTERNAL_MANAGED`) fronting a **Regional Managed Instance Group (MIG)** distributed across `us-central1-a` and `us-central1-b` (zero external IPs on the backend VMs!). Despite all VMs booting [`app/statusserver/server.go`](./app/statusserver/server.go) cleanly on port `8080`, curling the Load Balancer's global anycast IP returns **`HTTP 502`**, and the Backend Service marks every VM **`UNHEALTHY`**.

```text
                Internet Clients (`curl http://<GLOBAL_LB_IP>/`)
                                      |
                                      v
         +---------------------------------------------------------+
         | Global External Application Load Balancer (Premium Tier)|
         |  Fwd Rule (:80) -> HTTP Proxy -> URL Map -> Backend Svc |
         +----------------------------+----------------------------+
                                      |
               Google Front End (GFE) & Health Check Probers
              [BUG: Firewall blocks Google probe IPv4 CIDRs!]
                                      |
         +----------------------------v----------------------------+
         | Regional MIG (`ace-lab-03-mig-*`, Autoscaled 2..4 VMs)  |
         |  +-----------------------+   +-----------------------+  |
         |  | us-central1-a VM (v1) |   | us-central1-b VM (v1) |  |
         |  | status-server :8080   |   | status-server :8080   |  |
         |  +-----------------------+   +-----------------------+  |
         +---------------------------------------------------------+

         Auxiliary Storage Drill (`us-central1-a`):
         [storage-vm (e2-micro)] <--- attached --- [data-disk (10 GB pd-balanced)]
                                                    -> Create Standard Snapshot
                                                    -> Live Resize 10 GB -> 20 GB
```

---

## Prerequisites

```bash
cd "$(git rev-parse --show-toplevel)/AceCert(CloudEngineerCertFromGoogle)/labs"
source _shared/env.sh
cd "${LABS_DIR}/lab-03-compute-mig-lb-failover"
```

---

## Step 1 — Cross-Compile Static Linux Server & Deploy Baseline Infrastructure

```bash
# 1. Cross-compile the static Linux amd64 status-server binary (staged via private GCS
#    and downloaded on MIG VM boot over Private Google Access)
mkdir -p bin
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o bin/status-server-linux-amd64 ./app/cmd/status-server

# 2. Deploy VPC, Regional Instance Templates (v1 & v2), Regional MIG, and Global LB
cd terraform
terraform init
terraform apply
```

Export key Terraform outputs:

```bash
export LB_IP="$(terraform output -raw lb_ip_address)"
export LB_URL="$(terraform output -raw lb_url)"
export HC_FW="$(terraform output -raw health_check_firewall_name)"
export MIG_NAME="$(terraform output -raw mig_name)"
export BACKEND_SVC="$(terraform output -raw backend_service_name)"
export TPL_V2="$(terraform output -raw template_v2_self_link)"
export DATA_DISK="$(terraform output -raw data_disk_name)"
cd ..
```

---

## Step 2 — Diagnose the `502` / Unhealthy Backends

Wait ~60 seconds for the Global Forwarding Rule to propagate, then probe the Load Balancer and inspect backend health:

```bash
curl -i "${LB_URL}/"
gcloud compute backend-services get-health "${BACKEND_SVC}" --global --project="${PROJECT_ID}"
gcloud compute firewall-rules describe "${HC_FW}" --project="${PROJECT_ID}"
```

Notice that `${HC_FW}` targets tag `ace-lab-03-mig` on `tcp:8080`, **but** its `sourceRanges` only lists `10.30.0.0/24`! Because external GFE proxies and Google Cloud centralized health-check probers originate outside `10.30.0.0/24`, every `/healthz` probe is silently dropped by the VPC's implied deny ingress rule.

---

## Step 3 — Break/Fix & Operational Tasks

### Task A: Fix the Health-Check Firewall Rule & Verify Multi-Zone Traffic
1. Update `${HC_FW}` **in place** (`gcloud compute firewall-rules update`) so `tcp:8080` is permitted from **both** official Google Cloud health-check / GFE IPv4 CIDR blocks.
2. Wait 30–60 seconds and poll `get-health` until both MIG instances report `HEALTHY`.
3. Run a loop against `${LB_URL}/` to observe JSON responses (`version: "v1"`) served across both `us-central1-a` and `us-central1-b`:
   ```bash
   for i in {1..6}; do curl -s "${LB_URL}/"; echo ""; done
   ```

### Task B: Trigger Simulated App Failure & Observe Autohealing, Then Roll Out `v2`
1. Simulate an application failure on one backend instance and watch the MIG **autohealer** detect `/healthz → HTTP 500` and recreate that VM:
   ```bash
   curl -s -X POST "${LB_URL}/toggle-health"
   gcloud compute instance-groups managed list-instances "${MIG_NAME}" --region="${REGION}"
   ```
   Wait ~1–2 minutes until the recreated VM returns to `RUNNING` and `get-health` reports **`2/2 HEALTHY`** again before proceeding!
2. Roll out the pre-created **`v2` Regional Instance Template** (`${TPL_V2}`) across `${MIG_NAME}` using a zero-downtime rolling update and wait for the MIG to stabilize.
3. Confirm `curl -s "${LB_URL}/"` now returns `"version": "v2"`.

### Task C: Create a Standard Disk Snapshot & Live-Resize the Auxiliary Data Disk
1. Create a **Standard** disk snapshot named `ace-lab-03-snap-1` from `${DATA_DISK}` (in `${ZONE}`).
2. Without stopping `storage-vm`, resize `${DATA_DISK}` live from `10GB` to **`20GB`**.

> **ACE Exam Callout — Persistent Disk vs. Google Cloud Hyperdisk (`N4`/`C4`):**
> - **1st/2nd-gen series (`E2`, `N1`, `N2`):** Pair with Persistent Disk (`pd-balanced`, `pd-ssd`), where IOPS and throughput scale linearly with disk capacity.
> - **Modern series (`N4`, `C4`, `A4`):** **`pd-*` disks are NOT supported**—you must configure **Google Cloud Hyperdisk**, which decouples performance from capacity.
> - **High-availability DB signal:** For a transactional database on **`n4-standard-16`** needing **synchronous two-zone HA (`RPO = 0`)** plus independently scaled IOPS and throughput, always choose **`hyperdisk-balanced-high-availability`** (never `pd-ssd`, ephemeral Local SSD, or async-replicated `hyperdisk-throughput`).

---

## Progressive Hints (No Spoilers)

<details>
<summary>Hint 1 — Task A: Google's two health-check / GFE source CIDRs</summary>

Global External Application Load Balancers and centralized MIG health checks originate from two Google-owned IPv4 ranges (`130.211.0.0/22` and `35.191.0.0/16`). Check `gcloud compute firewall-rules update --help` to pass comma-separated source ranges on `${HC_FW}`.
</details>

<details>
<summary>Hint 2 — Task B: Rolling update & stabilization subcommands for a Regional MIG</summary>

Check `gcloud compute instance-groups managed rolling-action start-update --help` (look at `--version` and `--region`) and `gcloud compute instance-groups managed wait-until --help` (`--stable`) to block until all instances finish updating to `${TPL_V2}`.
</details>

<details>
<summary>Hint 3 — Task C: Snapshot creation & live disk resize subcommands</summary>

Check `gcloud compute snapshots create --help` (specify `--source-disk`, `--source-disk-zone`, and `--snapshot-type`) to create `ace-lab-03-snap-1`, and `gcloud compute disks resize --help` to grow `${DATA_DISK}` online to `20GB`.
</details>

---

## Step 4 — Automated Verification & Evidence Receipt

```bash
go run ./cmd/verify
```

### Optional Console Screenshot Checklist
1. `evidence/01-lb-healthy-backends.png` — **Network services → Load balancing → `ace-lab-03-url-map-*`** showing `2 / 2` Healthy backends across two zones.
2. `evidence/02-disk-snapshot-and-resize.png` — **Compute Engine → Storage → Snapshots** (or **Disks**) showing `ace-lab-03-snap-1` (`READY`) and `ace-lab-03-data-*` (`20 GB`).

---

## Step 5 — Cost-Safe Teardown & Orphan Audit

> **Delete your manual snapshot first!** Manual snapshots created via `gcloud` sit outside Terraform state and accrue ongoing storage charges until deleted.

```bash
# 1. Delete the manual snapshot created during Task C
gcloud compute snapshots delete ace-lab-03-snap-1 --project="${PROJECT_ID}" --quiet || true

# 2. Destroy all Terraform-managed Load Balancer, MIG, VM, and Disk resources
cd terraform
terraform destroy
cd ..

# 3. Confirm zero lingering resources remain
go run ./cmd/verify --destroy-check
go run ../cmd/audit-orphans
```

Review **[`SOLUTION.md`](./SOLUTION.md)** for exact commands and **ACE Exam Takeaways** across Load Balancer selection, Snapshots vs. Custom Images vs. Machine Images, and Hyperdisk tiers.
