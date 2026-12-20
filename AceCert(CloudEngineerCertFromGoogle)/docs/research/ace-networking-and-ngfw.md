---
question: For Google Cloud ACE Sections 2.3 and 3.3 (Networking and Cloud NGFW), how do GCP VPCs, subnets, Shared VPC, VPC Network Peering, Cloud VPN/Interconnect, Load Balancers, Network Service Tiers, Cloud DNS, Cloud NAT, static IPs/routes, and VPC firewall rules vs. Cloud NGFW policies with secure Tags work?
researched: 2026-12-19
confidence: confident
versions:
  - ACE Exam Guide (repo copy): ACE-Exam-Guide.md (current standard exam guide)
  - Google Cloud VPC, Hybrid Connectivity, Load Balancing, DNS, NAT, and Cloud NGFW docs: live cloud.google.com documentation checked 2026-12-19
  - Google Cloud CLI (`gcloud compute` / `gcloud dns` reference): current GA command syntax checked 2026-12-19
---

# How GCP Networking & Cloud NGFW Work for ACE Sections 2.3 and 3.3

## Answer

In Google Cloud, a **VPC is global** while **subnets are regional**, allowing VMs in different regions to talk over private IPs without a VPN or extra routing setup. For multi-project and hybrid topologies, you choose between **Shared VPC** (centralized network admin inside one Organization) and **VPC Network Peering** (decentralized, non-transitive, non-overlapping CIDRs), paired with **HA VPN** (encrypted over the internet) or **Cloud Interconnect** (Dedicated, Partner, or Cross-Cloud private physical links). Traffic delivery maps cleanly to **Application (L7)** vs. **Proxy/Passthrough Network (L4)** load balancers on **Premium** (global) or **Standard** (regional) tiers. On the security side, GCP is moving from legacy **VPC firewall rules + network tags** to **Cloud NGFW policies (hierarchical, global, regional) + IAM-governed secure Tags**.

---

## Findings

### 1. VPC Mental Model, Subnet Resizing & Private Google Access

- **Global VPC, regional subnets:** A VPC spans all GCP regions worldwide; subnets are regional resources whose VMs can span multiple zones inside that region and reach other subnets in the same VPC via auto-generated subnet routes. — [T2] [VPC network overview](https://cloud.google.com/vpc/docs/vpc)
- **Auto mode vs. Custom mode:**
  - **Auto mode** automatically creates one subnet per region from `10.128.0.0/9` (plus adds new subnets when Google launches new regions). Because every auto-mode VPC shares the same CIDRs, two auto-mode VPCs cannot be peered. — [T2] [Subnets](https://cloud.google.com/vpc/docs/subnets)
  - **Custom mode** creates zero subnets by default; you control regions and RFC 1918 CIDRs. You can convert Auto → Custom (one-way, irreversible), never Custom → Auto. — [T2] [Create and manage VPC networks](https://cloud.google.com/vpc/docs/create-modify-vpc-networks)
- **Resizing a subnet's primary IPv4 range (expand only, never shrink):** You can expand a subnet's primary IPv4 CIDR in place with **zero downtime** by specifying a smaller prefix length (e.g., `/24` → `/22`), provided the expanded range is contiguous and does not overlap any existing subnet or peered range. Shrinking is **not supported**—to shrink, create a new subnet, migrate workloads, and delete the old one. — [T2] [Subnets](https://cloud.google.com/vpc/docs/subnets)
- **Private Google Access (PGA):** Enabled **per subnet**, PGA lets VMs with **only internal IPs** reach Google APIs and services (`*.googleapis.com`) over Google's backbone without traversing the public internet. It has no effect on VMs that already have external IPs. — [T2] [Private Google Access](https://cloud.google.com/vpc/docs/private-google-access)
- **PGA routing & firewall prerequisites:** The VPC must still have a route for the Google APIs VIPs (either the default `0.0.0.0/0` route or an explicit route for `199.36.153.8/30`) pointing to `default-internet-gateway`, and egress firewall rules must allow TCP `443`. Even though the next hop is named `default-internet-gateway`, traffic stays on Google's internal network. — [T2] [Configure Private Google Access](https://cloud.google.com/vpc/docs/configure-private-google-access)

```bash
# Create a custom-mode VPC and a subnet with Private Google Access
gcloud compute networks create app-vpc --subnet-mode=custom
gcloud compute networks subnets create app-us-central \
  --network=app-vpc --region=us-central1 --range=10.10.0.0/24 \
  --enable-private-ip-google-access

# Expand primary IPv4 range live (e.g., /24 -> /22); cannot shrink
gcloud compute networks subnets expand-ip-range app-us-central \
  --region=us-central1 --prefix-length=22
```
— [T2] [Create and manage VPC networks](https://cloud.google.com/vpc/docs/create-modify-vpc-networks), [gcloud compute networks subnets expand-ip-range](https://cloud.google.com/sdk/gcloud/reference/compute/networks/subnets/expand-ip-range)

> **Exam traps (VPCs):**
> - Don't pick "create a second VPC per region" or "set up VPN between regions in the same VPC"—VPCs are global.
> - Don't pick "shrink the subnet"—you can only expand primary IPv4 ranges.
> - Private Google Access is for **Google APIs** (Cloud Storage, BigQuery, etc.), *not* general public internet access (use Cloud NAT for that).

---

### 2. Cross-VPC & Hybrid / Multi-Cloud Connectivity

#### Shared VPC vs. VPC Network Peering

| Dimension | Shared VPC | VPC Network Peering |
| :--- | :--- | :--- |
| **Control model** | **Centralized** — one Host project owns the VPC, subnets, routes, and firewalls; Service projects attach and consume subnets. | **Decentralized** — each VPC keeps its own admins, IAM, and firewall rules. |
| **Org boundary** | Requires a **GCP Organization**; Host and Service projects must be in the **same Org**. | Works within one project, across projects, or **across different Organizations** (e.g., SaaS). |
| **Routing & IP rules** | Single shared VPC; no peering hops. | **Non-transitive** (`A↔B` + `B↔C` does **not** let `A` reach `C`); **no overlapping CIDRs**. |
| **Key IAM roles** | `roles/compute.xpnAdmin` (at Org/Folder) to set up Host/Service; `roles/compute.networkUser` (on Host or specific subnets) for Service project users/SAs. | `roles/compute.networkAdmin` on each side (both sides must create a peering for it to become `ACTIVE`). |

— [T2] [Shared VPC overview](https://cloud.google.com/vpc/docs/shared-vpc), [VPC Network Peering](https://cloud.google.com/vpc/docs/vpc-peering)

- **Peering custom route exchange:** Subnet routes exchange automatically on peering, but **custom routes** (static routes and Cloud Router BGP routes) do **not** exchange unless one side exports and the other imports them explicitly. — [T2] [VPC Network Peering](https://cloud.google.com/vpc/docs/vpc-peering)

```bash
# Peer two VPCs and exchange custom routes (run symmetrical command on vpc-b)
gcloud compute networks peerings create vpc-a-to-b \
  --network=vpc-a --peer-network=vpc-b \
  --export-custom-routes --import-custom-routes
```
— [T2] [VPC Network Peering](https://cloud.google.com/vpc/docs/vpc-peering)

#### Cloud VPN vs. Cloud Interconnect

| Option | Path & Encryption | Bandwidth / SLA | Routing & When to Pick |
| :--- | :--- | :--- | :--- |
| **HA VPN** | Public internet, **IPsec encrypted** | ~1–3 Gbps per tunnel (250k pps), scale via ECMP; **99.99% SLA** (2+ tunnels across 2 interfaces) | **Dynamic BGP only** (Cloud Router). Default choice for encrypted hybrid links over the internet. |
| **Classic VPN** | Public internet, **IPsec encrypted** | ~1–3 Gbps per tunnel; **99.9% SLA** (legacy; 99.3% on older single-tunnel definitions) | Legacy only — supports static routes when peer cannot do BGP. Prefer HA VPN. |
| **Dedicated Interconnect** | Direct private physical fiber at a Google colocation PoP; **not encrypted by default** | **10 Gbps** or **100 Gbps** circuits (up to 400G); 99.9% / 99.99% SLA depending on topology | High-bandwidth, low-latency on-prem traffic when you can meet Google in a colo facility. |
| **Partner Interconnect** | Private link via a supported telecom/carrier; **not encrypted by default** | **50 Mbps – 50 Gbps** | On-prem site cannot reach a Google colo, or needs <10 Gbps private connectivity. |
| **Cross-Cloud Interconnect** | Direct private link to **AWS, Azure, OCI, or Alibaba Cloud** | **10 Gbps** or **100 Gbps** (partner options for sub-10G) | High-speed multi-cloud traffic without hairpinning through on-prem or using public internet. |

— [T2] [Cloud VPN overview](https://cloud.google.com/network-connectivity/docs/vpn/concepts/overview), [Cloud VPN SLA](https://cloud.google.com/vpn/sla), [Choosing a Network Connectivity product](https://cloud.google.com/network-connectivity/docs/interconnect/concepts/choose-product)

- **Encrypting Interconnect:** Interconnect traffic is private (off the public internet) but **unencrypted by default**. Add **MACsec** (L2 encryption on supported Dedicated Interconnect links) or **HA VPN over Cloud Interconnect** (L3 IPsec) when compliance requires encryption in transit. — [T2] [Choosing a Network Connectivity product](https://cloud.google.com/network-connectivity/docs/interconnect/concepts/choose-product)

> **Exam traps (Connectivity):**
> - **Peering is non-transitive** and **fails on overlapping CIDRs** (including two `default` or auto-mode VPCs).
> - **Interconnect ≠ encrypted:** If a question demands *encrypted* traffic over Interconnect, pair it with **HA VPN over Cloud Interconnect** or **MACsec**.
> - **HA VPN requires BGP** (Cloud Router); Classic VPN is only for legacy/static-route peers.

---

### 3. Load Balancing Decision Matrix & Network Service Tiers

#### Choosing a Google Cloud Load Balancer

| Load Balancer | Layer & Protocols | Proxy vs. Passthrough | Scope | Pick When... |
| :--- | :--- | :--- | :--- | :--- |
| **Global External Application LB** | L7: HTTP(S) | **Proxy** (terminates TLS/HTTP) | Global (single anycast IP, multi-region backends) | Public web apps/APIs needing global reach, URL/host routing, Cloud CDN, or Cloud Armor. Requires **Premium Tier**. |
| **Regional External Application LB** | L7: HTTP(S) | **Proxy** | Regional | Public HTTP(S) app restricted to one region (data residency) or cost-optimized on **Standard Tier**. |
| **Internal Application LB** | L7: HTTP(S) | **Proxy** | Regional (or Cross-region) | Private HTTP(S) microservices inside a VPC or over VPN/Interconnect. |
| **Proxy Network LB** *(External or Internal)* | L4: TCP, SSL/TLS | **Proxy** (terminates TCP/TLS; `PROXY` protocol preserves client IP) | Global (External) or Regional (External/Internal) | Non-HTTP TCP traffic needing SSL offload or global multi-region failover (External Global requires **Premium Tier**). |
| **Passthrough Network LB** *(External or Internal)* | L4: TCP, UDP, ESP, GRE, ICMP | **Passthrough** (Direct Server Return; backend sees raw client IP) | Regional only | **UDP** traffic, non-TCP protocols, or apps requiring the exact client source IP without proxy termination. |

— [T2] [Choose a load balancer](https://cloud.google.com/load-balancing/docs/choosing-load-balancer)

- **Global Access on Internal LBs:** Regional internal load balancers default to serving clients in the **same region only**. Enabling **Global Access** lets clients in *any* VPC region (or on-prem via VPN/Interconnect) reach the regional internal LB. — [T2] [Choose a load balancer](https://cloud.google.com/load-balancing/docs/choosing-load-balancer)

#### Network Service Tiers (External Traffic Only)

| Tier | Routing Path | Capabilities & SLA | When to Use |
| :--- | :--- | :--- | :--- |
| **Premium (default)** | Enters/exits Google's private global fiber backbone as close to the user as possible ("cold-potato" routing). | Required for **Global LBs**, global anycast IPs, Cloud CDN; **99.99% SLA**. | Latency-sensitive or multi-region external workloads. |
| **Standard** | Traverses public internet/ISP transit to/from the workload's GCP region ("hot-potato" routing). | **Regional external LBs & regional IPs only**; lower egress cost. | Cost-sensitive, single-region external workloads. |

— [T2] [Network Service Tiers overview](https://cloud.google.com/network-tiers/docs/overview)

> **Exam traps (Load Balancing & Tiers):**
> - **UDP or preserve client IP without proxy?** → **Passthrough Network LB** (never Application LB or Proxy Network LB).
> - **Single global IP on Standard Tier?** → Impossible; global LBs and global external static IPs require **Premium Tier**.
> - **Classic names vs. current names:** The ACE exam uses the current names (*Application Load Balancer*, *Proxy Network Load Balancer*, *Passthrough Network Load Balancer*). — [T1] [ACE-Exam-Guide.md](/Users/isaacsimms/Desktop/repos/LabAndLearn/AceCert(CloudEngineerCertFromGoogle)/ACE-Exam-Guide.md), [T2] [Choose a load balancer](https://cloud.google.com/load-balancing/docs/choosing-load-balancer)

---

### 4. Operational Networking (ACE Section 3.3)

#### Static IP Addresses (External & Internal)

- **Scope rules:**
  - **Regional external IPs:** Attach to VMs, Cloud NAT, or regional external LBs (support `PREMIUM` or `STANDARD` tier).
  - **Global external IPs (`--global`):** Attach to global external LBs and require `PREMIUM` tier.
  - **Internal static IPs:** Regional and reserved from a specific `--subnet`. — [T2] [Reserve a static external IP](https://cloud.google.com/compute/docs/ip-addresses/reserve-static-external-ip-address), [gcloud compute addresses create](https://cloud.google.com/sdk/gcloud/reference/compute/addresses/create)

```bash
# Regional static external IP (use --network-tier=STANDARD for cost savings)
gcloud compute addresses create web-ip --region=us-central1 --network-tier=PREMIUM

# Global static external IP (for Global External Application / Proxy Network LB)
gcloud compute addresses create global-lb-ip --global --ip-version=IPV4

# Regional static internal IP inside a subnet (omit --addresses to auto-pick)
gcloud compute addresses create app-int-ip \
  --region=us-central1 --subnet=app-us-central --addresses=10.10.0.50
```
— [T2] [gcloud compute addresses create](https://cloud.google.com/sdk/gcloud/reference/compute/addresses/create)

#### Custom Static Routes & Routing Order

- **Routing order (most specific wins first):** GCP evaluates routes in stages:
  1. Special system paths
  2. Policy-based routes
  3. Subnet routes
  4. Private Service Connect global endpoints
  5. **Longest Prefix Match (LPM)** across static/dynamic routes (e.g., `/24` always beats `/16` and `0.0.0.0/0`)
  6. Custom route preference
  7. Usable next hops
  8. **Priority** (`0` = highest, `65535` = lowest; default `1000`)
  9. ECMP if tied — [T2] [Routes overview](https://cloud.google.com/vpc/docs/routes)
- **Key rule:** `--priority` **only breaks ties between routes with the exact same destination CIDR**; it never overrides a longer (more specific) prefix. — [T2] [Routes overview](https://cloud.google.com/vpc/docs/routes)

```bash
# Add a custom static route for a specific CIDR via a next-hop VM or gateway
gcloud compute routes create to-appliance \
  --network=app-vpc --destination-range=192.168.10.0/24 \
  --next-hop-instance=fw-vm --next-hop-instance-zone=us-central1-a \
  --priority=500
```
— [T2] [Use routes](https://cloud.google.com/vpc/docs/using-routes)

#### Cloud DNS

| Zone Type | Visibility | Purpose |
| :--- | :--- | :--- |
| **Public zone** | Internet (`--visibility=public`, default) | Authoritative DNS for public domains. |
| **Private zone** | Specified VPCs (`--visibility=private`) | Internal DNS resolution inside one or more VPCs; invisible to the internet. |
| **Forwarding zone** | Private (`--forwarding-targets`) | Sends queries for a namespace (e.g., `corp.local.`) to target DNS servers (e.g., on-prem over VPN/Interconnect). |
| **Peering zone** | Private (`--target-network`) | Lets a consumer VPC resolve DNS records using a producer VPC's DNS namespace. |

— [T2] [Zones overview](https://cloud.google.com/dns/docs/zones)

```bash
# Private DNS zone bound to a VPC (trailing dot on --dns-name is required)
gcloud dns managed-zones create internal-zone \
  --dns-name="internal.example.com." --description="Internal app DNS" \
  --visibility=private --networks=app-vpc

# Forwarding zone to on-prem DNS resolvers
gcloud dns managed-zones create onprem-fwd \
  --dns-name="corp.example.com." --description="Forward to on-prem" \
  --visibility=private --networks=app-vpc \
  --forwarding-targets=192.168.1.10,192.168.1.20
```
— [T2] [Create a private zone](https://cloud.google.com/dns/docs/zones), [gcloud dns managed-zones create](https://cloud.google.com/sdk/gcloud/reference/dns/managed-zones/create)

#### Cloud NAT

- **What it does:** Managed, software-defined **regional** NAT attached to a **Cloud Router** in the same VPC and region (no NAT VM bottleneck):
  - **Public NAT:** Lets private VMs (no external IP) initiate outbound internet connections (e.g., OS updates, third-party APIs) while blocking unsolicited inbound internet connections.
  - **Private NAT (`--type=PRIVATE`):** Translates traffic across overlapping private/hybrid CIDRs. — [T2] [Cloud NAT overview](https://cloud.google.com/nat/docs/overview)
- **Bypass & egress IP control:** VMs that already have external IPs bypass Public NAT. Use `--nat-external-ip-pool` instead of `--auto-allocate-nat-external-ips` when external partners require static allowlisted egress IPs. — [T2] [Cloud NAT overview](https://cloud.google.com/nat/docs/overview), [gcloud compute routers nats create](https://cloud.google.com/sdk/gcloud/reference/compute/routers/nats/create)

```bash
# 1) Create a regional Cloud Router, then 2) attach a Public Cloud NAT gateway
gcloud compute routers create nat-router --network=app-vpc --region=us-central1
gcloud compute routers nats create nat-gw \
  --router=nat-router --region=us-central1 \
  --nat-all-subnet-ip-ranges --auto-allocate-nat-external-ips
```
— [T2] [gcloud compute routers nats create](https://cloud.google.com/sdk/gcloud/reference/compute/routers/nats/create)

> **Exam traps (Operational Networking):**
> - **Cloud NAT vs. Private Google Access:** Need private VMs to reach **third-party internet endpoints** (e.g., `apt`, GitHub, Stripe) → **Cloud NAT**. Need private VMs to reach **Google APIs** (`*.googleapis.com`) → **Private Google Access**.
> - **Route priority trap:** A route to `10.0.1.0/24` with priority `1000` **always beats** `10.0.0.0/16` with priority `100` (longest prefix match comes before priority).
> - **Unused static external IPs incur charges**; ephemeral IPs attached to running VMs or reserved IPs in use are billed differently (release unattached static IPs).

---

### 5. VPC Firewall Rules vs. Cloud NGFW Policies & Secure Tags

#### Core Mechanics (Shared Across Firewalls)

- **Stateful & distributed:** GCP firewalls are enforced at each VM's vNIC and are **stateful**—if an ingress/egress request is allowed, its return packets are automatically permitted. — [T2] [VPC firewall rules](https://cloud.google.com/firewall/docs/firewalls)
- **Two implied rules (lowest priority, `65535`):**
  1. **Implied allow egress** (`0.0.0.0/0`, priority `65535`) — all outbound traffic allowed unless blocked by a higher-priority deny rule.
  2. **Implied deny ingress** (`0.0.0.0/0`, priority `65535`) — all inbound traffic blocked unless allowed by a higher-priority allow rule. — [T2] [VPC firewall rules](https://cloud.google.com/firewall/docs/firewalls)
- **Rule anatomy:**
  - **Direction:** `INGRESS` or `EGRESS`.
  - **Priority:** Lower integer is evaluated first (`0–65535` in VPC rules; `0–2147483647` in NGFW policies).
  - **Action:** `allow` or `deny` (plus `goto_next` and `apply_security_profile_group` in NGFW policies).
  - **Matching fields:** Source/destination, target, and protocols/ports. — [T2] [VPC firewall rules](https://cloud.google.com/firewall/docs/firewalls), [gcloud compute network-firewall-policies rules create](https://cloud.google.com/sdk/gcloud/reference/compute/network-firewall-policies/rules/create)

#### VPC Firewall Rules vs. Cloud NGFW Firewall Policies

| Policy Layer | Scope | Key Actions | Purpose |
| :--- | :--- | :--- | :--- |
| **Hierarchical Firewall Policy** | Organization or Folder (inherited downward) | `allow`, `deny`, `goto_next` | Mandatory org/folder security guardrails that project admins cannot override (`goto_next` delegates remaining traffic down). |
| **Global Network Firewall Policy** | Project-scoped, associated with VPC(s) across **all regions** | `allow`, `deny`, `goto_next`, `apply_security_profile_group` | Modern replacement for classic VPC firewall rules; supports IAM-governed secure Tags, FQDN/geo/threat-intel objects. |
| **Regional Network Firewall Policy** | Project + single region, associated with a VPC | Same as Global | Region-specific rules within a VPC. |
| **Classic VPC Firewall Rules** | Single VPC network | `allow`, `deny` | Legacy per-VPC rules; **no** `goto_next`, **no** secure Tags. |

— [T2] [Firewall policies overview](https://cloud.google.com/firewall/docs/firewall-policies-overview), [Using network firewall policies](https://cloud.google.com/firewall/docs/using-firewall-policies)

- **Evaluation order (first matching `allow` or `deny` stops evaluation; `goto_next` continues):**
  - **Default (`AFTER_CLASSIC_FIREWALL`):**
    1. Hierarchical Firewall Policies (Org → Folders top-down)
    2. Regional System Firewall Policies
    3. Classic VPC Firewall Rules
    4. Global Network Firewall Policies
    5. Regional Network Firewall Policies
    6. Implied Rules (`65535`)
  - **Optional (`BEFORE_CLASSIC_FIREWALL`):** Moves **Global & Regional Network Firewall Policies (4 & 5)** *ahead of* **Classic VPC Firewall Rules (3)** via `gcloud compute networks update ... --network-firewall-policy-enforcement-order=BEFORE_CLASSIC_FIREWALL`. — [T2] [Firewall policies overview](https://cloud.google.com/firewall/docs/firewall-policies-overview)

#### Targeting: IAM-Governed Secure Tags vs. Network Tags vs. Service Accounts

| Mechanism | Supported In | Governance & Scope | Key Limits |
| :--- | :--- | :--- | :--- |
| **IAM-Governed Tags (Secure Tags)** | **Cloud NGFW policies only** (Hierarchical, Global, Regional). **NOT** classic VPC firewall rules. | Resource Manager key-value pairs (`tagKeys`/`tagValues`) controlled by IAM (`Tag Admin` / `Tag User`). Can bind per VM or **per vNIC** on multi-NIC VMs. | Recommended modern target and ingress source (`--target-secure-tags`, `--src-secure-tags`). |
| **Network Tags** | **Classic VPC firewall rules only**. **NOT** Cloud NGFW policies. | Arbitrary unmanaged strings; anyone with `compute.instances.setTags` (e.g., Instance Admin) can add/remove them. | Security risk (self-service bypass); must migrate to secure Tags for NGFW policies. |
| **Service Accounts** | Classic VPC firewall rules & Cloud NGFW policies (as **targets**). | IAM-controlled identity (`*.iam.gserviceaccount.com`). | **1 service account per VM**; hard limit of **10 target service accounts per rule** (cannot be increased); cannot use as match source in NGFW policies. |

— [T2] [Tags for firewalls](https://cloud.google.com/firewall/docs/tags-firewalls), [Firewall quotas & limits](https://cloud.google.com/vpc/docs/quota)

```bash
# Classic VPC firewall rule (uses --target-tags or --target-service-accounts)
gcloud compute firewall-rules create allow-web-classic \
  --network=app-vpc --direction=INGRESS --priority=1000 --action=ALLOW \
  --rules=tcp:80,tcp:443 --source-ranges=0.0.0.0/0 --target-tags=web

# Cloud NGFW Global Network Firewall Policy + association + secure-Tag rule
gcloud compute network-firewall-policies create app-ngfw --global
gcloud compute network-firewall-policies associations create \
  --firewall-policy=app-ngfw --network=app-vpc \
  --name=app-vpc-assoc --global-firewall-policy
gcloud compute network-firewall-policies rules create 1000 \
  --firewall-policy=app-ngfw --global-firewall-policy \
  --action=allow --direction=INGRESS --layer4-configs=tcp:443 \
  --src-secure-tags=tagValues/123456789012 \
  --target-secure-tags=tagValues/987654321098
```
— [T2] [Using VPC firewall rules](https://cloud.google.com/firewall/docs/using-firewalls), [Using global network firewall policies](https://cloud.google.com/firewall/docs/using-firewall-policies), [gcloud compute network-firewall-policies rules create](https://cloud.google.com/sdk/gcloud/reference/compute/network-firewall-policies/rules/create)

> **Exam traps (Firewalls & Cloud NGFW):**
> - **Compatibility split:** Secure Tags work **only** in Cloud NGFW policies (not classic VPC firewall rules); Network Tags work **only** in classic VPC firewall rules (not Cloud NGFW policies).
> - **Why Secure Tags beat Network Tags:** A developer with VM edit permissions can attach a network tag like `allow-ssh` to bypass security; Secure Tags separate VM editing from Tag binding via IAM (`roles/resourcemanager.tagUser`).
> - **Why `goto_next` exists:** Without `goto_next`, a Hierarchical Firewall Policy rule that `allow`s or `deny`s traffic stops evaluation immediately; `goto_next` lets org admins delegate matching traffic down to project/VPC policies.
> - **Don't forget VPC association:** Creating a Global/Regional Network Firewall Policy does nothing until you associate it with a VPC network.

---

## Recommendation

For ACE exam preparation (Sections 2.3 and 3.3) and new GCP builds, **default to the modern GCP primitives** rather than legacy ones:

1. **VPC & Connectivity:** Always design with **Custom mode VPCs**. Use **Shared VPC** when one team governs networking inside an Org (trading project-team network autonomy for centralized security), or **VPC Network Peering** for independent/cross-org VPCs (accepting non-transitivity and non-overlapping CIDR planning). Prefer **HA VPN** over Classic VPN unless a legacy peer cannot speak BGP.
2. **Delivery:** Match the LB strictly to protocol + proxy need (**Application LB** for HTTP(S), **Proxy Network LB** for TCP/SSL offload, **Passthrough Network LB** for UDP/raw source IP), and stay on **Premium Tier** unless a single-region workload explicitly optimizes for egress cost (**Standard Tier**).
3. **Firewalls:** Prefer **Cloud NGFW Global/Regional Network Firewall Policies + IAM-governed secure Tags** over classic VPC firewall rules + network tags. The tradeoff is slightly higher upfront IAM setup (`Tag Admin` / `Tag User` + policy association), which eliminates network-tag spoofing and the 1-SA-per-VM / 10-SAs-per-rule ceiling.

---

## Ruled out

- **Legacy / superseded options ruled out for new designs:**
  - **Auto mode VPCs** for production or peered architectures (hardcoded `10.128.0.0/9` causes CIDR overlap).
  - **Classic VPN** for new production deployments (lower SLA and manual failover vs. HA VPN).
  - **Network tags** for IAM-enforced micro-segmentation (unmanaged strings; unsupported in Cloud NGFW policies).
  - **Shrinking a subnet IPv4 range** in place (unsupported by GCP).
- **Out-of-scope / non-primary intermediaries dropped:** Third-party blog posts, study-guide aggregators, and Stack Overflow answers returned during search were used only to locate canonical `cloud.google.com` documentation and excluded as evidence.

---

## Open questions

- **Cloud NGFW tiers (Essentials vs. Standard vs. Enterprise) on ACE:** The ACE Exam Guide explicitly lists Cloud NGFW policies, secure Tags, and service accounts, but does not state whether Cloud NGFW Enterprise features (intrusion prevention via `apply_security_profile_group`, TLS inspection) are tested beyond awareness.
- **Hands-on quota/billing checks:** No live GCP project was queried (`read-only` research only); exact per-project quotas (e.g., max subnets per VPC, max peering groups, Cloud NAT port allocation per VM) should be verified in a sandbox project with `gcloud compute project-info describe` if needed for lab exercises.
