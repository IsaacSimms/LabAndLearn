# 02 — Networking, Load Balancing & Cloud NGFW Decision Matrix

> **ACE Scope:** Section 2.3 (VPCs, Firewalls & Cloud NGFW, Hybrid Connectivity, Load Balancing & Network Service Tiers) and Section 3.3 (Subnet Expansion, Static IPs, Custom Routes, Cloud DNS, Cloud NAT, Firewall Management).
>
> **How to use:** Study the trees, tables, and traps here, then **close this file** before opening [drill.md](./drill.md) for a closed-book 25-minute drill.

---

## 1. Decision Trees

### 1.1 Load Balancer & Network Service Tier Selector

```mermaid
flowchart TD
    S["Traffic needs a GCP Load Balancer"] --> E{"External internet or Internal VPC?"}
    E -->|Internal| IP{"Protocol?"}
    IP -->|HTTP or HTTPS| IALB["Internal Application LB - L7 Proxy"]
    IP -->|TCP or SSL offload| IPNLB["Internal Proxy Network LB - L4 Proxy"]
    IP -->|UDP or Raw Client IP| IPAS["Internal Passthrough Network LB - L4 DSR Regional"]
    IALB --> GA["Enable Global Access if clients are in other regions or on-prem"]
    IPNLB --> GA
    IPAS --> GA

    E -->|External| EP{"Protocol and proxy need?"}
    EP -->|HTTP or HTTPS| ES{"Multi-region, single anycast IP, CDN, or Armor?"}
    ES -->|Yes| GALB["Global External Application LB - Premium Tier required"]
    ES -->|No single region| RALB["Regional External Application LB - Standard for cost or Premium"]

    EP -->|Non-HTTP TCP or SSL offload| PS{"Global multi-region failover?"}
    PS -->|Yes| GPNLB["Global External Proxy Network LB - Premium Tier required"]
    PS -->|No single region| RPNLB["Regional External Proxy Network LB - Standard or Premium"]

    EP -->|UDP, ESP, GRE, ICMP, or Raw Client IP| RPASS["Regional External Passthrough Network LB - L4 DSR, Standard or Premium"]
```

### 1.2 Private VM Connectivity & Access Selector

```mermaid
flowchart TD
    P["Private VM with no external IP"] --> D{"Traffic direction and destination?"}
    D -->|Inbound admin SSH or RDP| IAP["IAP TCP Forwarding - Ingress from 35.235.240.0/20 + roles/iap.tunnelResourceAccessor + OS Login for Linux"]
    D -->|Outbound to Google APIs only| PGA{"Need VPC-SC isolation or consumer endpoint IP?"}
    PGA -->|Standard subnet flag| PGAS["Private Google Access - private.googleapis.com 199.36.153.8/30 or restricted 199.36.153.4/30"]
    PGA -->|Private IP endpoint in VPC| PSCG["Private Service Connect endpoint for Google APIs"]
    D -->|Outbound to third-party public internet| NAT["Public Cloud NAT on regional Cloud Router - Manual IP pool if partner needs static allowlist"]
    D -->|Consume private service across VPCs or Orgs| PSC["Private Service Connect - Works with overlapping CIDRs, unidirectional consumer to producer"]
    D -->|Translate overlapping private or hybrid CIDRs| PNAT["Private Cloud NAT - Type PRIVATE on Cloud Router"]
```

### 1.3 Multi-VPC & Hybrid Connectivity Selector

```mermaid
flowchart TD
    M["Connect workloads across networks"] --> W{"Inside GCP or Hybrid external?"}
    W -->|Same VPC different regions| SAME["No extra setup - VPC is global and subnet routes auto-connect all regions"]
    W -->|Multiple GCP VPCs| MV{"Overlapping CIDRs or service-only access?"}
    MV -->|Yes| MPSC["Private Service Connect - Service endpoint without CIDR conflicts or transitivity"]
    MV -->|No overlapping CIDRs| MO{"Central network team in one Org?"}
    MO -->|Yes| SVPC["Shared VPC - Host project owns network, Service projects get roles/compute.networkUser"]
    MO -->|No separate admins or Orgs| PEER["VPC Network Peering - Decentralized, non-transitive, export/import custom routes if needed"]

    W -->|On-prem or Multi-cloud| HY{"Target environment?"}
    HY -->|AWS, Azure, OCI, or Alibaba| CCI["Cross-Cloud Interconnect - 10 or 100 Gbps direct multi-cloud"]
    HY -->|On-prem over public internet| VPN{"Peer supports dynamic BGP?"}
    VPN -->|Yes| HAVPN["HA VPN - IPsec encrypted, 99.99% SLA, Cloud Router BGP"]
    VPN -->|No legacy static only| CVPN["Classic VPN - Legacy 99.9% SLA"]
    HY -->|On-prem private off-internet| IC{"10+ Gbps at a Google colo PoP?"}
    IC -->|Yes| DEDI["Dedicated Interconnect - 10 or 100 Gbps"]
    IC -->|No sub-10G or via carrier| PART["Partner Interconnect - 50 Mbps to 50 Gbps"]
    DEDI --> ENC{"Compliance requires encryption in transit?"}
    PART --> ENC
    ENC -->|Yes L3 IPsec| ICVPN["Add HA VPN over Cloud Interconnect"]
    ENC -->|Yes L2 Dedicated only| MAC["Enable MACsec on Dedicated Interconnect"]
    ENC -->|No private fiber sufficient| DONE["Use Interconnect VLAN attachments with Cloud Router BGP"]
```

### 1.4 Firewalls, Cloud NGFW & Routing Precedence Tree

```mermaid
flowchart TD
    R["Packet routing or firewall evaluation"] --> T{"Routing or Firewall?"}

    T -->|Routing| RT1["1. Policy-based routes and Subnet routes"]
    RT1 --> RT2["2. Longest Prefix Match ALWAYS wins before priority - /24 beats /16"]
    RT2 --> RT3{"Exact same destination CIDR tie?"}
    RT3 -->|Yes| RT4["3. Lowest priority number wins - 0 beats 1000"]
    RT4 --> RT5["4. Still tied? ECMP distributes traffic"]
    RT3 -->|No| RT6["Most specific CIDR wins regardless of priority"]

    T -->|Firewall| FW1{"Need Org/Folder guardrails, Secure Tags, goto_next, or FQDN/Geo?"}
    FW1 -->|Yes| NGFW["Cloud NGFW Policies - Hierarchical, Global, or Regional + IAM Secure Tags"]
    FW1 -->|No legacy single VPC| CVPC["Classic VPC Firewall Rules - Service Accounts or legacy Network Tags only"]
    NGFW --> ORD["Eval order: Hierarchical, System, Classic VPC vs Global/Regional NGFW, Implied 65535"]
    CVPC --> ORD
    ORD --> ORD2["Default AFTER_CLASSIC_FIREWALL - Switch VPC to BEFORE_CLASSIC_FIREWALL so NGFW runs first"]
```

---

## 2. Side-by-Side Comparison Tables

### 2.1 Load Balancers & Network Service Tiers

| Load Balancer | Layer & Protocols | Proxy vs. Passthrough | Scope | Tier & Key Exam Trigger |
| :--- | :--- | :--- | :--- | :--- |
| **Global External Application LB** | L7: HTTP(S) | **Proxy** (terminates TLS/HTTP) | Global (1 anycast IP) | **Premium Tier required.** URL/host routing, Cloud CDN, Cloud Armor. |
| **Regional External Application LB** | L7: HTTP(S) | **Proxy** | Regional | **Standard** (lower cost) or **Premium**. Data residency or single-region web API. |
| **Internal Application LB** | L7: HTTP(S) | **Proxy** | Regional or Cross-Region | Private VPC/hybrid microservices. Enable **Global Access** for multi-region/on-prem clients. |
| **Proxy Network LB** *(Ext / Int)* | L4: TCP, SSL/TLS | **Proxy** (`PROXY` protocol for client IP) | Global (Ext) / Regional / Cross-Region | Non-HTTP TCP needing **TLS offload** or **global multi-region TCP failover** (Global Ext = **Premium**). |
| **Passthrough Network LB** *(Ext / Int)* | L4: TCP, **UDP**, ESP, GRE, ICMP | **Passthrough** (DSR — backend sees raw client IP) | **Regional only** | **UDP**, non-TCP protocols, or exact **unmodified client IP** without proxy termination. |

| Network Service Tier *(External only)* | Routing Path | Capabilities & SLA | Pick When... |
| :--- | :--- | :--- | :--- |
| **Premium (default)** | Cold-potato (Google global fiber backbone close to user) | Required for **Global LBs**, global external static IPs, Cloud CDN; **99.99% SLA** | Low latency, multi-region external apps, global anycast IP |
| **Standard** | Hot-potato (public ISP transit to workload's region) | **Regional external LBs & regional external IPs only**; lower egress cost | Cost-sensitive, single-region external workloads |

### 2.2 Private VM Access & Egress

| Mechanism | Direction | Destination / Scope | Key Prerequisites & Limits |
| :--- | :--- | :--- | :--- |
| **Cloud NAT (Public)** | Outbound only | Third-party public internet (`apt`, GitHub, Stripe) | Regional **Cloud Router**; blocks unsolicited inbound; VMs with external IPs **bypass** NAT; use `--nat-external-ip-pool` for static allowlisted egress IPs. |
| **Cloud NAT (Private)** | Outbound / Hybrid NAT | Overlapping private/hybrid RFC 1918 CIDRs | `--type=PRIVATE` on regional Cloud Router. |
| **Private Google Access (PGA)** | Outbound only | Google APIs (`*.googleapis.com`) via Google backbone | Enabled **per subnet**; needs `0.0.0.0/0` OR `199.36.153.8/30` (`private`) / `199.36.153.4/30` (`restricted`, VPC-SC) route to `default-internet-gateway` + TCP `443` egress. Ignored by VMs with external IPs. |
| **IAP TCP Forwarding** | Inbound admin tunnel | Private VM TCP ports (`22` SSH, `3389` RDP) | Ingress allow from **`35.235.240.0/20`** + `roles/iap.tunnelResourceAccessor`. Pair with **OS Login** (Linux only) for IAM-synced SSH. No bastion needed. |
| **Private Service Connect (PSC)** | Consumer -> Producer | Google APIs, partner SaaS, or internal services | Private endpoint IP in consumer VPC -> service attachment in producer VPC. Works with **overlapping CIDRs**; unidirectional; avoids peering transitivity limits. |

### 2.3 Multi-VPC: Shared VPC vs. VPC Network Peering vs. PSC

| Dimension | Shared VPC | VPC Network Peering | Private Service Connect (PSC) |
| :--- | :--- | :--- | :--- |
| **Admin model** | **Centralized** (Host owns VPC/subnets/routes/firewalls) | **Decentralized** (each VPC keeps own IAM & firewalls) | **Service-oriented** (producer publishes, consumer consumes) |
| **Org boundary** | **Same GCP Organization** required | Same project, cross-project, or **cross-Org** | Same project, cross-project, or **cross-Org** |
| **Overlapping CIDRs** | N/A (single shared VPC) | **Forbidden** (cannot peer two Auto-mode VPCs) | **Supported** (NAT handled at PSC boundary) |
| **Transitivity** | Single VPC (all subnets reach each other) | **Non-transitive** (`A-B` + `B-C` does NOT reach `A-C`) | **Not needed** (direct service-level private endpoint) |
| **Key IAM / Setup** | `roles/compute.xpnAdmin` (Org/Folder), `roles/compute.networkUser` (Host/Subnet) | `roles/compute.networkAdmin` on both sides; explicit `--export/import-custom-routes` | Producer creates Service Attachment; consumer creates Forwarding Rule / Endpoint |

### 2.4 Hybrid Connectivity & Encryption

| Option | Path & Encryption | Bandwidth / SLA | Routing & When to Pick |
| :--- | :--- | :--- | :--- |
| **HA VPN** | Public internet, **IPsec encrypted** | ~1–3 Gbps/tunnel (ECMP scales); **99.99% SLA** | **Dynamic BGP only** (Cloud Router, 2+ tunnels across 2 interfaces). Default encrypted internet VPN. |
| **Classic VPN** | Public internet, **IPsec encrypted** | ~1–3 Gbps/tunnel; **99.9% SLA** | Legacy only — static routing when peer cannot speak BGP. |
| **Dedicated Interconnect** | Private physical fiber at Google colo PoP; **NOT encrypted** | **10 Gbps** or **100 Gbps** (up to 400G); 99.9% / 99.99% SLA | High-bandwidth, low-latency private link when you colocate routers at a Google PoP. |
| **Partner Interconnect** | Private link via carrier/service provider; **NOT encrypted** | **50 Mbps – 50 Gbps** | Cannot reach a Google PoP or need <10 Gbps private link. |
| **Cross-Cloud Interconnect** | Private fiber directly to AWS, Azure, OCI, Alibaba | **10 Gbps** or **100 Gbps** | High-speed multi-cloud without hairpinning through on-prem. |
| **HA VPN over Interconnect** | **L3 IPsec encryption** over Dedicated or Partner Interconnect | Tunnel-scaled via ECMP | Compliance requires **encrypted** traffic across Interconnect (works on Dedicated & Partner). |
| **MACsec** | **L2 encryption** on supported Dedicated Interconnect links | Line rate (10G / 100G) | Compliance requires line-rate encryption on **Dedicated Interconnect**. |

### 2.5 Firewalls, Cloud NGFW & Target Security Hierarchy

| Layer / Policy | Scope | Actions | Supports Secure Tags? | Supports Network Tags? |
| :--- | :--- | :--- | :--- | :--- |
| **Hierarchical Firewall Policy** | Org or Folder (inherited down) | `allow`, `deny`, `goto_next` | Yes | No |
| **Global Network Firewall Policy** | Project, associated with VPC(s) globally | `allow`, `deny`, `goto_next`, `apply_security_profile_group` | Yes | No |
| **Regional Network Firewall Policy** | Project + single region, associated with VPC | Same as Global | Yes | No |
| **Classic VPC Firewall Rules** | Single VPC | `allow`, `deny` | **No** | **Yes** |
| **Implied Rules (`65535`)** | Every VPC (non-deletable, non-loggable) | Implied **deny ingress**, **allow egress** (`0.0.0.0/0`) | N/A | N/A |

- **Evaluation order (default `AFTER_CLASSIC_FIREWALL`):** Hierarchical -> Regional System -> **Classic VPC Rules** -> Global NGFW -> Regional NGFW -> Implied (`65535`).
- **Optional `BEFORE_CLASSIC_FIREWALL`:** Moves Global & Regional NGFW Policies **ahead of** Classic VPC Rules.
- **Target Security Hierarchy (strongest -> weakest):**
  1. **IAM-Governed Secure Tags** (`tagKeys`/`tagValues`, `roles/resourcemanager.tagUser`) — **Cloud NGFW only**; binds per VM or per vNIC; supports `--src-secure-tags` and `--target-secure-tags`; separates firewall targeting from VM editing.
  2. **Service Accounts** (`--target-service-accounts`) — IAM identity; works in Classic VPC & Cloud NGFW (targets only); **1 SA per VM**, hard limit of **10 target SAs per rule**.
  3. **Legacy Network Tags** (`--target-tags`) — **Classic VPC rules only**; weak because anyone with `compute.instances.setTags` (e.g., Instance Admin) can edit tags and bypass rules.
  4. **IP Ranges / CIDRs** — Brittle for dynamic VMs; best reserved for static external sources, IAP (`35.235.240.0/20`), or on-prem CIDRs.

### 2.6 CIDR Quick-Math Table (`/20` through `/28`)

GCP reserves **4 IPs** in every primary subnet IPv4 range: **first** (network `.0`), **second** (default gateway `.1`), **second-to-last** (reserved by Google), and **last** (broadcast `.255`). Formula: **Usable IPs = `2^(32 - N) - 4`**. Smaller prefix `N` = **larger** subnet (each `-1` doubles size; `-2` quadruples).

| Prefix (`N`) | Host Bits (`32 - N`) | Total IPs (`2^(32-N)`) | Usable IPs (`-4`) | Subnet Mask | GCP Notes |
| :---: | :---: | :---: | :---: | :---: | :--- |
| `/20` | 12 | 4,096 | **4,092** | `255.255.240.0` | Default size of GCP Auto-mode regional subnets (from `10.128.0.0/9`) |
| `/21` | 11 | 2,048 | **2,044** | `255.255.248.0` | Double a `/22` |
| `/22` | 10 | 1,024 | **1,020** | `255.255.252.0` | Quadruple a `/24` |
| `/23` | 9 | 512 | **508** | `255.255.254.0` | Double a `/24` |
| `/24` | 8 | 256 | **252** | `255.255.255.0` | Classic Class-C-sized subnet |
| `/25` | 7 | 128 | **124** | `255.255.255.128` | Half a `/24` |
| `/26` | 6 | 64 | **60** | `255.255.255.192` | Small workload subnet |
| `/27` | 5 | 32 | **28** | `255.255.255.224` | Micro subnet |
| `/28` | 4 | 16 | **12** | `255.255.255.240` | Smallest common subnet (`/29` = 8 total / 4 usable is GCP minimum) |

- **Expansion rule:** Primary IPv4 ranges expand **in place with zero downtime** (`expand-ip-range`), **cannot shrink**, and require updating **GKE Master Authorized Networks** if the subnet CIDR is allowlisted on a GKE control plane.

### 2.7 Cloud DNS Zone Types & Server Policies

| Cloud DNS Resource | Direction / Visibility | Key Flag / Mechanism | Use Case |
| :--- | :--- | :--- | :--- |
| **Public zone** | Internet-facing | `--visibility=public` | Authoritative public DNS for external domains |
| **Private zone** | Internal VPC(s) only | `--visibility=private --networks=...` | Private DNS records inside one or more GCP VPCs |
| **Forwarding zone** | Outbound (GCP -> target DNS) | `--forwarding-targets=IP1,IP2` | Send GCP queries for `corp.local.` to on-prem DNS over VPN/Interconnect (egress uses `35.199.192.0/19`) |
| **Peering zone** | VPC -> Producer VPC DNS | `--target-network=PROD_VPC` | Consumer VPC resolves records from another GCP VPC's DNS namespace |
| **Server Policy (Inbound)** | Inbound (On-prem -> GCP DNS) | `--enable-inbound-forwarding` | Allocates inbound forwarder IPs in VPC subnets so on-prem resolvers can query GCP Private zones |
| **Server Policy (Outbound)** | Outbound VPC-wide override | `--alternative-name-servers=...` | Override default VPC DNS resolution with custom resolvers |

---

## 3. Exam Trigger Word -> Instant Answer

| Exam Trigger Phrase | Instant Answer |
| :--- | :--- |
| "UDP", "ESP/GRE", or "preserve exact raw client IP without proxy" | **Passthrough Network Load Balancer** (regional only) |
| "Single global anycast IP", "Cloud CDN", "Cloud Armor", "URL path routing" | **Global External Application LB** (**Premium Tier** required) |
| "Non-HTTP TCP with TLS offload" + "multi-region failover" | **Global External Proxy Network LB** (**Premium Tier** required) |
| "Single-region external HTTPS" + "lowest egress cost" | **Regional External Application LB** on **Standard Tier** |
| "VMs in another region or on-prem can't reach Regional Internal LB" | Enable **Global Access** (`--allow-global-access`) on the Internal LB |
| "Private VMs need `apt`/GitHub/Stripe outbound, block unsolicited inbound" | **Public Cloud NAT** (regional Cloud Router) |
| "External partner must allowlist fixed egress IPs from Cloud NAT" | Cloud NAT with **`--nat-external-ip-pool`** (manual static IPs) |
| "Private VMs need Cloud Storage / BigQuery (`*.googleapis.com`) only" | **Private Google Access** (subnet flag; `199.36.153.8/30` or `199.36.153.4/30` for VPC-SC) |
| "SSH/RDP to private VMs with no bastion host and no external IP" | **IAP TCP Forwarding** (`35.235.240.0/20` + `roles/iap.tunnelResourceAccessor`; add **OS Login** for Linux) |
| "Quadruple subnet IPv4 space with zero downtime" | `expand-ip-range --prefix-length=(N-2)` + update **GKE Master Authorized Networks** |
| "Shrink a subnet IPv4 range" | **Impossible in place** — create new smaller subnet, migrate workloads, delete old |
| "Route `/24` priority `1000` vs Route `/16` priority `100`" | **`/24` wins** — Longest Prefix Match (LPM) always beats `--priority` |
| "Central network team owns subnets/firewalls across Org projects" | **Shared VPC** (`roles/compute.xpnAdmin` + `roles/compute.networkUser`) |
| "Cross-Org private VPC connection, separate admins, non-overlapping CIDRs" | **VPC Network Peering** (non-transitive; explicit custom route export/import) |
| "Expose internal service across VPCs/Orgs with **overlapping CIDRs**" | **Private Service Connect (PSC)** |
| "Two Auto-mode VPCs fail to peer" | Overlapping `10.128.0.0/9` CIDRs — convert/rebuild as **Custom mode** |
| "Encrypted hybrid link over public internet with 99.99% SLA" | **HA VPN** (requires Cloud Router dynamic BGP) |
| "Private off-internet <10 Gbps or no Google colo access" | **Partner Interconnect** (50 Mbps – 50 Gbps) |
| "Encrypt Dedicated Interconnect traffic in transit for compliance" | **HA VPN over Cloud Interconnect** (L3 IPsec) or **MACsec** (L2 Dedicated) |
| "Developers with Instance Admin bypass firewall via VM tags" | Migrate to **Cloud NGFW Policies + IAM-governed Secure Tags** (`roles/resourcemanager.tagUser`) |
| "Org/Folder firewall blocks bad ports, lets VPC teams manage the rest" | **Hierarchical Firewall Policy** using **`goto_next`** action |
| "Global NGFW deny rule isn't blocking traffic allowed by Classic VPC rule" | Switch VPC enforcement order to **`BEFORE_CLASSIC_FIREWALL`** |
| "On-prem DNS must resolve GCP Private DNS zone records" | Cloud DNS **Server Policy** with **`--enable-inbound-forwarding`** |

---

## 4. Don't Confuse These (High-Yield Exam Traps)

1. **Smaller CIDR prefix = LARGER subnet (and never shrinks):** `/24` (256 IPs) -> `/22` (1,024 IPs) quadruples capacity in place with zero downtime; `/26` (64 IPs) attempts to shrink and fails. Remember to add the expanded CIDR to **GKE Master Authorized Networks** if enabled. VPC mode conversion is **one-way Auto -> Custom** only.
2. **Longest Prefix Match (LPM) vs. Route `--priority`:** `/24` with priority `1000` **always beats** `/16` with priority `100`. Priority *only* breaks ties when two routes have the exact same destination CIDR.
3. **Cloud NAT vs. Private Google Access vs. IAP:**
   - **Cloud NAT** = outbound to **third-party public internet** (VMs with external IPs bypass it!).
   - **PGA** = outbound to **Google APIs (`*.googleapis.com`) only** (no effect on VMs with external IPs).
   - **IAP TCP Forwarding** (`35.235.240.0/20`) = **inbound** SSH/RDP admin tunnel without a bastion host. Pair with **OS Login** for Linux only (Windows uses RDP + `start-iap-tunnel`).
4. **Private != Encrypted on Interconnect:** Dedicated and Partner Interconnect stay off the public internet, **but are unencrypted by default**. Add **HA VPN over Cloud Interconnect** (L3 IPsec) or **MACsec** (L2 on supported Dedicated links) whenever compliance requires encryption in transit.
5. **External vs. Internal & Passthrough vs. Proxy vs. Application LB:** Check exposure first (External vs. Internal), then protocol (**UDP / raw client IP** -> Regional Passthrough Network LB; **TCP/SSL offload** -> Proxy Network LB; **HTTP/S, CDN, Armor** -> Application LB), then tier (**Global External LB or global external static IP requires Premium Tier**; Standard Tier is regional only).
6. **Secure Tags vs. Network Tags vs. Service Accounts:**
   - **Secure Tags** = Cloud NGFW policies **only** (never Classic VPC rules), IAM-governed (`Tag Admin`/`Tag User`), supports `--src-secure-tags` & `--target-secure-tags`.
   - **Network Tags** = Classic VPC rules **only** (never Cloud NGFW), insecure unmanaged strings editable by Instance Admin.
   - **Service Accounts** = IAM identity-based (works regardless of IP), but limited to **1 SA per VM** and **max 10 target SAs per firewall rule** (hard limit).
7. **Unassociated NGFW Policy & Default Order:** Creating a Global/Regional Network Firewall Policy does nothing until you **associate** it with a VPC. By default (`AFTER_CLASSIC_FIREWALL`), Classic VPC rules evaluate *before* Global/Regional NGFW policies.
8. **Shared VPC vs. VPC Peering vs. PSC:** Shared VPC = centralized Host inside **one Org**. Peering = decentralized/cross-Org, **non-transitive** (even with custom routes exported/imported), **no overlapping CIDRs**. PSC = service-scoped, **allows overlapping CIDRs**, unidirectional.
9. **Cloud DNS Forwarding Zone vs. Inbound Server Policy vs. Peering Zone:** Forwarding zone = **GCP -> on-prem**; Inbound Server Policy = **on-prem -> GCP**; Peering zone = **GCP VPC -> another GCP VPC**. Always end `--dns-name` with a trailing dot (e.g., `"corp.internal."`).
10. **Global VPC, Regional Subnets:** Never create a VPN or VPC peering to connect two regions inside the *same* VPC—subnet routes connect all regions in a VPC automatically.

---

## 5. High-Signal `gcloud` CLI Patterns

```bash
# 1) Custom VPC, subnet with PGA, live subnet expansion, and Auto -> Custom conversion
gcloud compute networks create app-vpc --subnet-mode=custom
gcloud compute networks subnets create app-sub \
  --network=app-vpc --region=us-central1 --range=10.72.0.0/24 \
  --enable-private-ip-google-access
gcloud compute networks subnets expand-ip-range app-sub \
  --region=us-central1 --prefix-length=22
gcloud compute networks update legacy-vpc --switch-to-custom-subnet-mode

# 2) Static IPs (regional external, global external, regional internal)
gcloud compute addresses create edge-ip --region=us-central1 --network-tier=STANDARD
gcloud compute addresses create global-lb-ip --global --ip-version=IPV4
gcloud compute addresses create db-int-ip --region=us-central1 --subnet=app-sub --addresses=10.72.0.50

# 3) Custom static route (remember LPM beats --priority)
gcloud compute routes create to-nva \
  --network=app-vpc --destination-range=172.24.12.0/24 \
  --next-hop-instance=nva-vm --next-hop-instance-zone=us-central1-a --priority=500

# 4) Cloud Router + Public Cloud NAT (use --nat-external-ip-pool=ip1,ip2 for fixed allowlist)
gcloud compute routers create nat-rtr --network=app-vpc --region=us-central1
gcloud compute routers nats create nat-gw \
  --router=nat-rtr --region=us-central1 \
  --nat-all-subnet-ip-ranges --auto-allocate-nat-external-ips

# 5) IAP SSH/RDP firewall rule + IAP SSH tunnel
gcloud compute firewall-rules create allow-iap-ssh \
  --network=app-vpc --direction=INGRESS --priority=1000 --action=ALLOW \
  --rules=tcp:22 --source-ranges=35.235.240.0/20 --target-service-accounts=app@proj.iam.gserviceaccount.com
gcloud compute ssh private-vm --zone=us-central1-a --tunnel-through-iap

# 6) Cloud NGFW Global Network Firewall Policy + VPC association + Secure Tag rule + Order
gcloud compute network-firewall-policies create prod-ngfw --global
gcloud compute network-firewall-policies associations create \
  --firewall-policy=prod-ngfw --network=app-vpc --name=app-assoc --global-firewall-policy
gcloud compute network-firewall-policies rules create 1000 \
  --firewall-policy=prod-ngfw --global-firewall-policy \
  --action=allow --direction=INGRESS --layer4-configs=tcp:8080 \
  --src-secure-tags=tagValues/111111111111 --target-secure-tags=tagValues/222222222222
gcloud compute networks update app-vpc --network-firewall-policy-enforcement-order=BEFORE_CLASSIC_FIREWALL

# 7) VPC Peering with custom route exchange (run symmetrically on peer VPC)
gcloud compute networks peerings create peer-a-to-b \
  --network=vpc-a --peer-network=vpc-b --export-custom-routes --import-custom-routes

# 8) Cloud DNS Private zone, Forwarding zone, and Inbound Server Policy
gcloud dns managed-zones create priv-zone --dns-name="svc.internal." \
  --description="Internal DNS" --visibility=private --networks=app-vpc
gcloud dns managed-zones create onprem-fwd --dns-name="erp.corp." \
  --description="Forward to on-prem" --visibility=private --networks=app-vpc \
  --forwarding-targets=10.200.1.53
gcloud dns policies create allow-inbound-dns --networks=app-vpc \
  --enable-inbound-forwarding --description="On-prem to GCP DNS"
```
