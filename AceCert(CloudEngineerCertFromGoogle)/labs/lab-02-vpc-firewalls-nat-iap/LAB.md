# Lab 02 — Custom VPC, SA Firewalls, Cloud NAT, OS Login + IAP & Live Subnet Expansion

- **ACE Exam Blueprint:** Section 2.3 (*Custom VPCs, subnets, VPC firewall rules & Cloud NGFW*), Section 3.3 (*Resize subnet IPv4 range, Cloud NAT, firewall management*), Section 2.1 (*OS Login & IAP SSH*), Section 3.4 (*VPC Flow Logs & Firewall Rules Logging*)
- **Mode:** Break/Fix + Operational Networking
- **Estimated Time:** 50 minutes
- **Estimated Ephemeral Cost:** `~$0.15` (2 `e2-micro` VMs + 1 regional Cloud NAT gateway for <1 hour — destroy immediately after verification)

---

## Architecture & Scenario

You are operating a **zero-public-IP** two-region application inside a single **global custom-mode VPC**:
- `client-vm` runs in `us-central1-a` (`frontend-subnet`, `10.20.0.0/24`) with **Cloud Router + Public Cloud NAT** and **Private Google Access**.
- `api-vm` runs in `us-east1-b` (`backend-subnet`, `10.20.4.0/24`) serving [`app/server/server.go`](./app/server/server.go) on TCP `8080` with **Private Google Access** (no Cloud NAT in `us-east1`).

```text
                       Global Custom-Mode VPC (ace-lab-02-vpc-*)
  +-------------------------------------------------------------------------------+
  |                                                                               |
  |  Region: us-central1                            Region: us-east1              |
  |  Subnet: frontend (10.20.0.0/24 -> /22)         Subnet: backend (10.20.4.0/24)|
  |  [PGA: ON | VPC Flow Logs: ON]                  [PGA: ON | No Cloud NAT]      |
  |                                                                               |
  |  +--------------------------+                   +--------------------------+  |
  |  | client-vm (NO public IP) | --- TCP 8080 ---> | api-vm (NO public IP)    |  |
  |  | SA: client-sa            |  [BUG 3: Broken   | SA: api-sa               |  |
  |  | [BUG 2: OS Login=FALSE]  |   SA Firewall!]   | Runs ace-server:8080     |  |
  |  +------------+-------------+                   +--------------------------+  |
  |               |                                                               |
  |               +---> Cloud Router + Cloud NAT ---> Outbound Internet (HTTPS)   |
  +---------------^---------------------------------------------------------------+
                  |
       IAP TCP Forwarding (TCP 22)
   [BUG 1: Wrong source CIDR on SSH rule!]
                  |
       Your macOS Terminal (`gcloud compute ssh --tunnel-through-iap`)
```

### Three Intentional Defects + Two Operational Tasks
1. **Defect 1 (IAP SSH Blocked):** `ace-lab-02-allow-iap-ssh-*` allows TCP `22` from `10.255.255.0/24` instead of Google's IAP TCP forwarding range.
2. **Defect 2 (OS Login Disabled):** `client-vm` has instance metadata `enable-oslogin=FALSE`, disabling IAM-governed Linux SSH identities.
3. **Defect 3 (Broken Inter-VM SA Firewall):** `ace-lab-02-allow-api-*` is `disabled`, points at TCP `9090` instead of `8080`, and sets `api-sa` as both source and target instead of allowing `client-sa` → `api-sa`.
4. **Operational Drill A:** Expand `frontend-subnet` live in-place from `/24` (`256` IPs) to `/22` (`1,024` IPs) with **zero VM downtime**.
5. **Operational Drill B:** Inspect outbound Cloud NAT connectivity and query sampled **VPC Flow Logs** in Cloud Logging.

---

## Prerequisites

```bash
cd "$(git rev-parse --show-toplevel)/AceCert(CloudEngineerCertFromGoogle)/labs"
source _shared/env.sh
cd "${LABS_DIR}/lab-02-vpc-firewalls-nat-iap"
```

---

## Step 1 — Cross-Compile Static Linux Server & Deploy Baseline Infrastructure

```bash
# 1. Cross-compile a static Linux amd64 HTTP binary (Terraform uploads it to a private
#    GCS bucket; api-vm fetches it on boot over Private Google Access!)
mkdir -p bin
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o bin/server-linux-amd64 ./app/cmd/server

# 2. Deploy VPC, subnets, Cloud NAT, firewall rules, and private VMs
cd terraform
terraform init
terraform apply
```

Export resource names into shell variables:

```bash
export VPC_NAME="$(terraform output -raw vpc_name)"
export FRONTEND_SUBNET="$(terraform output -raw frontend_subnet_name)"
export IAP_FW="$(terraform output -raw iap_firewall_name)"
export API_FW="$(terraform output -raw api_firewall_name)"
export CLIENT_VM="$(terraform output -raw client_vm_name)"
export API_VM="$(terraform output -raw api_vm_name)"
export API_IP="$(terraform output -raw api_vm_internal_ip)"
export CLIENT_SA="$(terraform output -raw client_sa_email)"
export API_SA="$(terraform output -raw api_sa_email)"
cd ..
```

---

## Step 2 — Reproduce the SSH & Cross-Region Failure

Try connecting to `client-vm` over an IAP tunnel (expect a connection timeout / IAP tunnel failure):

```bash
gcloud compute ssh "${CLIENT_VM}" \
  --zone="${ZONE}" \
  --tunnel-through-iap \
  --ssh-flag="-o ConnectTimeout=8"
```

Inspect the VMs and firewall rules to spot all three defects:

```bash
gcloud compute instances describe "${CLIENT_VM}" --zone="${ZONE}" \
  --format="yaml(networkInterfaces,metadata,serviceAccounts)"
gcloud compute firewall-rules list --filter="network:${VPC_NAME}" \
  --format="table(name,direction,disabled,sourceRanges,sourceServiceAccounts,targetServiceAccounts,allowed)"
```

---

## Step 3 — Break/Fix & Operational Tasks

> **Important for Clean Teardown:** Update the existing Terraform-created firewall rules (`${IAP_FW}` and `${API_FW}`) **in place** using `gcloud compute firewall-rules update` rather than creating brand-new unmanaged firewall rules—that way `terraform destroy` removes the entire VPC cleanly in one pass!

### Task A: Restore Keyless Private SSH via OS Login + IAP TCP Forwarding
1. Enable **OS Login** on `${CLIENT_VM}` via instance metadata (`enable-oslogin=TRUE`).
2. Update `${IAP_FW}` in place so it allows ingress `tcp:22` strictly from Google's **IAP TCP forwarding IPv4 CIDR**.
3. Test SSH into `${CLIENT_VM}` via `--tunnel-through-iap` and verify outbound internet access through **Cloud NAT**:
   ```bash
   gcloud compute ssh "${CLIENT_VM}" --zone="${ZONE}" --tunnel-through-iap \
     --command="curl -I -sS --max-time 8 https://example.com | head -n 5"
   ```

### Task B: Fix Identity-Based Cross-Region Firewall Rule (`client-sa` → `api-sa`)
Notice that `client-vm` (`us-central1`) and `api-vm` (`us-east1`) sit in **different regions** inside the **same global VPC**—no VPN or peering is needed, only an ingress firewall rule!
1. Update `${API_FW}` in place so that:
   - The rule is **enabled**
   - It permits **`tcp:8080`**
   - Source is strictly **`${CLIENT_SA}`** (by service account, **not** IP CIDR or network tag!)
   - Target is strictly **`${API_SA}`**
2. Test cross-region private HTTP connectivity from inside `${CLIENT_VM}`:
   ```bash
   gcloud compute ssh "${CLIENT_VM}" --zone="${ZONE}" --tunnel-through-iap \
     --command="curl -sS http://${API_IP}:8080/healthz"
   ```

### Task C: Expand `frontend-subnet` Live from `/24` to `/22`
Without stopping `${CLIENT_VM}`, expand `${FRONTEND_SUBNET}` in `${REGION}` from `10.20.0.0/24` to a `/22` prefix length. Confirm `${CLIENT_VM}` stays running without interruption.

### Task D: Inspect VPC Flow Logs & Firewall Rules Logs
Generate a few HTTP requests between `${CLIENT_VM}` and `${API_VM}`, wait ~30 seconds, and query both network telemetry streams via `gcloud logging read`:
1. **Sampled Subnet VPC Flow Logs:** Filter on `resource.type="gce_subnetwork"` for `${FRONTEND_SUBNET}`.
2. **Unsampled Firewall Rules Logs:** Filter on `logName:"compute.googleapis.com%2Ffirewall"` (Terraform already enabled rule logging on `${API_FW}`) and compare its connection records against the sampled 5-tuple Flow Logs.

---

## Progressive Hints (No Spoilers)

<details>
<summary>Hint 1 — Task A: Enabling OS Login & finding Google's IAP TCP forwarding CIDR</summary>

Check `gcloud compute instances add-metadata --help` to toggle instance-level `enable-oslogin`, and `gcloud compute firewall-rules update --help` to replace `--source-ranges` on `${IAP_FW}`. Recall from the ACE Compute Engine guide that IAP TCP forwarding probes always originate from a dedicated `/20` IPv4 block in `35.235.x.0/20` (specifically `35.235.240.0/20`).
</details>

<details>
<summary>Hint 2 — Task B: Re-enabling & targeting a firewall rule by Service Account</summary>

Inspect `gcloud compute firewall-rules update --help`: look for the boolean flag that re-enables a disabled firewall rule, the flag that updates allowed `PROTOCOL:PORT` specs, and the two service-account flags that match caller identity and target VM identity (without IP ranges or network tags).
</details>

<details>
<summary>Hint 3 — Task C: Live subnet expansion subcommand</summary>

Inspect `gcloud compute networks subnets --help` for the subcommand that expands an existing subnet's primary IPv4 CIDR in place by `--prefix-length`. Remember for the ACE exam: primary IPv4 subnet CIDRs can **only be expanded** (smaller prefix number, e.g., `/24` → `/22`), **never shrunk**!
</details>

---

## Step 4 — Automated Verification & Evidence Receipt

Run `go run ./cmd/verify` to verify zero external IPs, OS Login, IAP SSH CIDR, SA-based firewall targeting, Cloud NAT, `/22` subnet expansion, and a live IAP SSH → cross-region HTTP health probe:

```bash
go run ./cmd/verify
```

### Optional Console Screenshot Checklist
1. `evidence/01-vpc-subnets-expanded.png` — **VPC network → VPC networks → `ace-lab-02-vpc-*` → Subnets** showing `10.20.0.0/22`, *Private Google Access: On*, and *Flow logs: On*.
2. `evidence/02-vpc-flow-logs-explorer.png` — **Logging → Logs Explorer** filtering `resource.type="gce_subnetwork"` showing sampled 5-tuple IP flow metadata.

---

## Step 5 — Cost-Safe Teardown & Orphan Audit

Cloud NAT gateways and Compute Engine VMs bill hourly while provisioned. Tear down immediately:

```bash
cd terraform
terraform destroy
cd ..

go run ./cmd/verify --destroy-check
go run ../cmd/audit-orphans
```

Review **[`SOLUTION.md`](./SOLUTION.md)** afterwards for exact commands and **ACE Exam Takeaways** (including Classic VPC Firewalls vs. **Cloud NGFW + IAM-governed Secure Tags**).
