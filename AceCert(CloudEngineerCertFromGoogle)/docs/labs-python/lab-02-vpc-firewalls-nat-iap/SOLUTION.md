# Lab 02 — Solution Guide & ACE Exam Takeaways

> **Spoiler Warning:** Complete [`LAB.md`](./LAB.md) using the progressive hints before reading below.

---

## Exact Fix & Operational Commands

> **Prerequisite Shell Context:** Run from `docs/labs/lab-02-vpc-firewalls-nat-iap/` with `_shared/env.sh` sourced and `Step 1` Terraform outputs exported.

```bash
# Task A: Enable OS Login on client-vm and fix IAP TCP forwarding CIDR (35.235.240.0/20)
gcloud compute instances add-metadata "${CLIENT_VM}" \
  --project="${PROJECT_ID}" \
  --zone="${ZONE}" \
  --metadata=enable-oslogin=TRUE

gcloud compute firewall-rules update "${IAP_FW}" \
  --project="${PROJECT_ID}" \
  --source-ranges=35.235.240.0/20 \
  --rules=tcp:22

# Verify keyless SSH over IAP + outbound internet via Cloud NAT:
gcloud compute ssh "${CLIENT_VM}" \
  --project="${PROJECT_ID}" \
  --zone="${ZONE}" \
  --tunnel-through-iap \
  --command="curl -I -sS --max-time 8 https://example.com | head -n 5"

# Task B: Re-enable and fix SA-targeted cross-region firewall rule (client-sa -> api-sa on tcp:8080)
gcloud compute firewall-rules update "${API_FW}" \
  --project="${PROJECT_ID}" \
  --no-disabled \
  --rules=tcp:8080 \
  --source-service-accounts="${CLIENT_SA}" \
  --target-service-accounts="${API_SA}"

# Verify cross-region private HTTP over the global VPC:
gcloud compute ssh "${CLIENT_VM}" \
  --project="${PROJECT_ID}" \
  --zone="${ZONE}" \
  --tunnel-through-iap \
  --command="curl -sS http://${API_IP}:8080/healthz"

# Task C: Expand frontend-subnet in place from /24 to /22 (zero downtime)
gcloud compute networks subnets expand-ip-range "${FRONTEND_SUBNET}" \
  --project="${PROJECT_ID}" \
  --region="${REGION}" \
  --prefix-length=22 \
  --quiet

# Task D: Query sampled VPC Flow Logs & unsampled Firewall Rules Logs
gcloud logging read \
  "resource.type=\"gce_subnetwork\" AND resource.labels.subnetwork_name=\"${FRONTEND_SUBNET}\"" \
  --project="${PROJECT_ID}" \
  --limit=5 \
  --format=json

gcloud logging read \
  "logName:\"compute.googleapis.com%2Ffirewall\" AND jsonPayload.rule_details.reference:\"${API_FW}\"" \
  --project="${PROJECT_ID}" \
  --limit=5 \
  --format=json

# Run automated verification:
../.venv/bin/python verify.py
```

---

## High-Yield ACE Exam Takeaways

### 1. Two-Layer Pattern for Bastionless Private SSH (Sections 2.1 & 4.2)
When VMs have **no external IP addresses** (often enforced by `constraints/compute.vmExternalIpAccess`):
1. **Identity Layer — OS Login (`enable-oslogin=TRUE`):** Ties Linux accounts/UIDs directly to Google IAM (`roles/compute.osLogin` for standard shell; `roles/compute.osAdminLogin` for `sudo`). Revoking IAM access immediately revokes SSH—eliminating stale SSH public keys in project metadata. *(Note: Enabling OS Login disables metadata-based `ssh-keys` on that VM, and users also need `roles/iam.serviceAccountUser` if a service account is attached to the VM.)*
2. **Transport Layer — IAP TCP Forwarding:** Tunnels TCP `22` (or RDP `3389`) over HTTPS into your VPC without a bastion host. Requires:
   - IAM role **`roles/iap.tunnelResourceAccessor`**
   - VPC ingress allow rule from **`35.235.240.0/20`**

### 2. Global VPCs, Subnet Modes & Live CIDR Expansion (Sections 2.3 & 3.3)
- **Two VPC subnet modes:** **Auto mode** (creates one subnet per region inside `10.128.0.0/9` — never use in production because two auto-mode VPCs overlap and cannot peer!) and **Custom mode** (explicit regional subnets and CIDRs). You can convert Auto → Custom (one-way), **never** Custom → Auto.
- **VPCs are global; subnets are regional:** VMs in `us-central1` and `us-east1` inside the same VPC communicate directly over internal RFC 1918 IPs—never create a Cloud VPN between two regions of the same VPC!
- **Expand only, never shrink:** `gcloud compute networks subnets expand-ip-range --prefix-length=22` expands a primary IPv4 CIDR live with zero downtime. Shrinking a subnet CIDR is **impossible** without creating a replacement subnet.

### 3. Cloud NAT vs. Private Google Access (Section 2.3 & 3.3)
| Feature | Scope | What It Enables for Private VMs (No External IP) | Inbound Internet? |
| --- | --- | --- | --- |
| **Private Google Access (PGA)** | Per **Subnet** | Reach **Google APIs & services** (`*.googleapis.com`, GCS, Secret Manager, Artifact Registry) over Google's backbone. | No (outbound only) |
| **Public Cloud NAT** | Per **Region** (on a Cloud Router) | Reach **external internet endpoints** (`apt`, PyPI, GitHub, third-party webhooks). VMs *with* external IPs bypass Public NAT. | No (outbound-initiated only) |

### 4. Classic VPC Firewall Rules vs. Cloud NGFW Policies & Secure Tags (Section 2.3 & 3.3)
The current 4-section ACE blueprint tests the shift from classic VPC firewall rules to **Cloud NGFW** policies:
- **Network Tags** (classic VPC rules only): Arbitrary strings editable by anyone with VM edit rights (`compute.instances.setTags`)—unsafe for strict security boundaries.
- **Service Accounts** (classic VPC rules & NGFW targets): IAM-governed identity regardless of IP address, but limited to **1 SA per VM** and **10 target SAs per rule** (and cannot be used as `src` match in NGFW policies).
- **IAM-Governed Tags / Secure Tags** (**Cloud NGFW policies ONLY** — Hierarchical, Global Network, Regional Network): Resource Manager `tagKeys`/`tagValues` governed separately via IAM (`roles/resourcemanager.tagAdmin` / `tagUser`), bindable per VM or per vNIC, supporting `allow`, `deny`, and **`goto_next`** delegation!

### 5. VPC Flow Logs vs. Firewall Rules Logging (Section 3.4)
- **VPC Flow Logs** (enabled per **subnet**): **Sampled** 5-tuple IP flows. Egress is sampled *before* egress firewall evaluation; ingress is sampled *after* ingress firewall evaluation (so **blocked ingress packets do NOT appear in VPC Flow Logs**).
- **Firewall Rules Logging** (enabled per **explicit rule**): **Unsampled** TCP/UDP connection records. Cannot be enabled on Google's **implied deny ingress (`65535`)** rule—create an explicit priority `65534` deny rule with logging enabled if you must audit dropped ingress attempts.
