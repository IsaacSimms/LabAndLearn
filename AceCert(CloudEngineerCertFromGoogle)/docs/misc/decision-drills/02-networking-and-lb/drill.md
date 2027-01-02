# 02 — Networking, Load Balancing & Cloud NGFW Decision Drill

> **Closed-Book Rules:** Close [decision-matrix.md](./decision-matrix.md) before starting. Target time: **~25 minutes**. Answer all three stages before scrolling below the `---` divider to grade yourself.

---

## Stage 1: Blank-Page Matrix Recall (14 Rows)

Fill in the **GCP Service or Rule** and **Key Detail / CLI / CIDR** columns from memory.

| # | Networking Scenario / Constraint | GCP Service or Rule | Key Detail / CLI / CIDR |
| :---: | :--- | :--- | :--- |
| 1 | Global public HTTPS SaaS customer portal needing a single anycast IP, URL path routing, Cloud CDN, and Cloud Armor | ___ | ___ |
| 2 | External single-region **UDP** telemetry collector where backend VMs must see the exact raw client source IP | ___ | ___ |
| 3 | External non-HTTP **TCP** trading engine needing TLS termination at Google's edge and global multi-region failover | ___ | ___ |
| 4 | Cost-optimized single-region external HTTPS API prioritizing lowest egress cost over Google fiber routing | ___ | ___ |
| 5 | Private VMs (no external IPs) must download third-party PyPI packages using fixed egress IPs allowlisted by a vendor | ___ | ___ |
| 6 | Private VMs (no external IPs) must read Cloud Storage and write BigQuery over Google's internal backbone only | ___ | ___ |
| 7 | Admin SSH to private Linux VMs without public IPs or a bastion host, with instant revocation when IAM is removed | ___ | ___ |
| 8 | Zero-downtime live doubling of primary subnet `10.72.4.0/25` (124 usable IPs -> 252 usable IPs) | ___ | ___ |
| 9 | Central platform team in one GCP Organization owns all VPC subnets, routes, and firewalls; app teams deploy from separate projects | ___ | ___ |
| 10 | Consume an internal billing API hosted in a partner's Org VPC when **both** VPCs use overlapping `10.0.0.0/16` CIDRs | ___ | ___ |
| 11 | Encrypted hybrid site-to-site link over the public internet with **99.99% SLA** and dynamic routing | ___ | ___ |
| 12 | Encrypting all traffic crossing a 100 Gbps Dedicated Interconnect link to meet regulatory compliance | ___ | ___ |
| 13 | Org-wide Folder firewall guardrails that pass non-matching traffic down to VPC policies, plus IAM-governed VM targeting | ___ | ___ |
| 14 | Allowing on-premises DNS servers to resolve records hosted in a GCP Cloud DNS private zone | ___ | ___ |

---

## Stage 2: "One-Constraint Flip" Pairs (6 Pairs = 12 Prompts)

Read each pair carefully. One constraint changes between **A** and **B** — identify the exact GCP answer for both and name what flipped.

### Pair 1 — Load Balancers & Network Service Tiers
- **1A:** You deploy an external **TLS-encrypted proprietary TCP** vessel-tracking server strictly in `europe-west4` for European fleets. You want Google's edge to terminate TLS and want the lowest possible external egress cost for this single-region deployment. Which load balancer and Network Service Tier do you choose?
- **1B:** You deploy the same single-region vessel-tracking server in `europe-west4` for European fleets, EXCEPT the telemetry protocol is **UDP** and backend Compute Engine VMs must inspect the unmodified original client IP address without proxy termination. Which load balancer and Network Service Tier do you choose?

### Pair 2 — Private VM Connectivity & Egress
- **2A:** Batch genomics VMs run in a private subnet in `asia-northeast1` with no external IP addresses. They must download genomic datasets from **Cloud Storage** and stream processed metrics to **BigQuery** without traversing the public internet. What should you enable?
- **2B:** The same private batch genomics VMs in `asia-northeast1` now also need to download third-party bioinformatics packages from **public GitHub and Bioconductor repositories**, while still blocking all unsolicited inbound internet connections. What should you deploy?

### Pair 3 — Routing Precedence (LPM vs. Priority)
- **3A:** Custom VPC `med-vpc` has two custom static routes toward inspection appliances: Route 1 targets `172.24.0.0/16` with priority `200` (`gw-alpha`), and Route 2 targets `172.24.12.0/24` with priority `900` (`gw-beta`). Which gateway receives a packet destined for `172.24.12.77`?
- **3B:** In the same VPC `med-vpc`, an engineer modifies Route 1 (`gw-alpha`, priority `200`) to target the **exact same destination CIDR** `172.24.12.0/24`, while Route 2 (`gw-beta`, priority `900`) stays `172.24.12.0/24`. Which gateway receives a packet destined for `172.24.12.77` now?

### Pair 4 — Multi-VPC Connectivity
- **4A:** Two business units operating in **separate GCP Organizations** maintain non-overlapping VPC CIDRs (`10.60.0.0/16` and `10.61.0.0/16`). Both teams require full bidirectional private VM-to-VM connectivity while keeping independent IAM and firewall administration. Which GCP networking feature should you use?
- **4B:** The same two separate GCP Organizations both provisioned their VPCs with the **overlapping CIDR `10.60.0.0/16`**, and Org B only needs to consume one internal REST API hosted in Org A without granting Org A routing access into Org B's VPC. Which GCP networking feature should you use?

### Pair 5 — Hybrid Connectivity & Encryption
- **5A:** A regional insurance branch in Austin needs a **500 Mbps** private off-internet link to `us-east4`. The branch has no equipment in any Google colocation facility, and compliance mandates **Layer 3 IPsec encryption** in transit. Which combination should you deploy?
- **5B:** The same insurer's Frankfurt primary data center already operates routers inside a Google colocation PoP, needs a **100 Gbps** private off-internet link, and compliance mandates **line-rate Layer 2 encryption** across the physical link. Which combination should you deploy?

### Pair 6 — Firewall Targeting & Cloud DNS
- **6A:** In VPC `retail-vpc`, 4 microservices run on separate VMs (1 dedicated microservice per VM) behind existing **Classic VPC Firewall Rules**; you want IAM-governed target selection without migrating to Cloud NGFW policies yet. Separately, VMs in `retail-vpc` must forward queries for `erp.fabrikam-corp.` to on-premises resolver `10.200.1.53`. Which two features fit?
- **6B:** In `retail-vpc`, security must target **15+ microservice groups per rule** with per-vNIC binding while preventing `compute.instanceAdmin.v1` holders from altering firewall targets. Separately, VPC `warehouse-vpc` must resolve DNS records hosted inside `retail-vpc`'s Cloud DNS namespace (no on-premises resolver involved). Which two features fit?

---

## Stage 3: ACE-Style Tie-Breaker MCQs (10 Questions)

*Q1–Q8 are single-select (choose one). Q9–Q10 are multi-select (choose two).*

### Q1
A maritime logistics team is creating a custom-mode subnet `vessel-sub` in `us-west2` that must support at least **55 Compute Engine VMs** initially without over-allocating RFC 1918 address space. Six months later, traffic grows and they must expand `vessel-sub` in place with zero downtime to support **220 VMs**. A GKE cluster in the VPC has Master Authorized Networks enabled referencing `vessel-sub`'s CIDR. Which initial prefix length and expansion steps are correct?
- **A.** Create `vessel-sub` as `/27`; later run `expand-ip-range --prefix-length=25` and update GKE Master Authorized Networks.
- **B.** Create `vessel-sub` as `/26`; later run `expand-ip-range --prefix-length=24` and add the expanded `/24` CIDR to GKE Master Authorized Networks.
- **C.** Create `vessel-sub` as `/26`; later run `expand-ip-range --prefix-length=28` and restart GKE nodes to refresh the CIDR.
- **D.** Create `vessel-sub` as `/26`; later create a new `/24` subnet and migrate all VMs because GCP subnets cannot expand in place without downtime.

### Q2
An internal risk-scoring API runs on Compute Engine Managed Instance Groups in `us-east1` over **HTTPS** behind a regional **Internal Application Load Balancer**. Client VMs in `us-east1` call the API successfully, but client VMs in `us-west1` (inside the **same global VPC**) and on-premises workloads connected over HA VPN time out when calling the load balancer's internal IP. What is the minimal fix?
- **A.** Configure VPC Network Peering between the `us-east1` and `us-west1` subnets and export custom routes.
- **B.** Replace the load balancer with a Global External Application Load Balancer on Premium Tier.
- **C.** Enable **Global Access** (`--allow-global-access`) on the Internal Application Load Balancer's forwarding rule.
- **D.** Enable Private Google Access on the `us-west1` subnet and add a static route to `default-internet-gateway`.

### Q3
Your security team created a **Cloud NGFW Global Network Firewall Policy** (`sec-global-policy`), associated it with VPC `fin-vpc`, and added a priority `100` egress `deny` rule blocking `203.0.113.0/24`. However, VMs in `fin-vpc` can still reach `203.0.113.50:443` because `fin-vpc` has an older **Classic VPC Firewall Rule** at priority `500` allowing egress `tcp:443` to `0.0.0.0/0`. Without deleting the legacy Classic VPC rule, how do you ensure `sec-global-policy` blocks the traffic?
- **A.** Lower the `sec-global-policy` deny rule priority from `100` to `10` so it outranks priority `500`.
- **B.** Update `fin-vpc` with `--network-firewall-policy-enforcement-order=BEFORE_CLASSIC_FIREWALL`.
- **C.** Change the Classic VPC Firewall Rule action from `allow` to `goto_next`.
- **D.** Attach a legacy network tag to the `sec-global-policy` deny rule targeting all VMs in `fin-vpc`.

### Q4
A compliance-hardened VPC `vault-vpc` has **deleted its default `0.0.0.0/0` internet route** so private VMs cannot reach the public internet. Subnets have Private Google Access enabled, and workloads must reach **only VPC Service Controls–supported Google APIs** (`restricted.googleapis.com`) privately over Google's backbone. Which custom static route and egress rule are required?
- **A.** Custom route for `199.36.153.4/30` with next hop `default-internet-gateway`, DNS mapping `*.googleapis.com` to `199.36.153.4/30`, and egress allow TCP `443`.
- **B.** Custom route for `199.36.153.8/30` with next hop `default-internet-gateway`, DNS mapping `*.googleapis.com` to `199.36.153.8/30`, and egress allow TCP `443`.
- **C.** Custom route for `199.36.153.4/30` with next hop pointing to a regional Public Cloud NAT gateway and egress allow TCP `443`.
- **D.** Custom route for `35.235.240.0/20` with next hop `default-internet-gateway` and egress allow TCP `443`.

### Q5
An acquired subsidiary's project `net-central` is moved into your GCP Organization. It contains a running **Auto-mode VPC** (`legacy-auto`). Your central network team wants to stop Google from auto-creating subnets in future regions, turn `net-central` into a **Shared VPC Host project**, and allow developers in attached service project `checkout-svc` to deploy VMs **only** into subnet `sub-east` (without permission to alter VPC routes or firewalls). Which sequence works?
- **A.** Recreate the VPC from scratch because Auto-mode VPCs cannot convert to Custom mode; then grant `checkout-svc` developers `roles/compute.networkAdmin` on `net-central`.
- **B.** Convert `legacy-auto` to Custom mode (`--switch-to-custom-subnet-mode`), have a `roles/compute.xpnAdmin` enable Shared VPC and attach `checkout-svc`, and grant `checkout-svc` developers `roles/compute.networkUser` specifically on subnet `sub-east`.
- **C.** Keep `legacy-auto` in Auto mode, attach `checkout-svc` via VPC Network Peering, and grant `roles/compute.xpnAdmin` to `checkout-svc` developers.
- **D.** Convert `legacy-auto` to Custom mode, enable Shared VPC, and convert it back to Auto mode once `sub-east` is assigned.

### Q6
You are deploying a global non-HTTP **TLS-encrypted telemetry broker** listening on TCP port `8883` across Compute Engine backends in `us-central1` and `europe-west1` behind a single static IPv4 address with TLS termination at Google's edge. You run `gcloud compute addresses create iot-ip --region=us-central1 --network-tier=STANDARD`, but attaching `iot-ip` to your load balancer fails. Why did it fail, and what should you configure?
- **A.** Use a **Global External Passthrough Network Load Balancer** with a `--global` Premium Tier static IP.
- **B.** Use a **Global External Application Load Balancer** with a `--global` Standard Tier static IP.
- **C.** Use a **Global External Proxy Network Load Balancer** with a **`--global`** static IP on **Premium Tier** (global load balancers require global IPs and Premium Tier).
- **D.** Keep the regional Standard Tier static IP and enable `--allow-global-access` on the forwarding rule.

### Q7
Your on-premises data center connects to GCP VPC `prod-vpc` over HA VPN. You created a Cloud DNS **private zone** `gcp.internal.` attached to `prod-vpc`. GCP VMs resolve `api.gcp.internal.` without issue, and `prod-vpc` already has a Cloud DNS forwarding zone for on-premises domains, yet on-premises engineers get `NXDOMAIN` / timeouts when querying `api.gcp.internal.`. What is missing?
- **A.** Create a Cloud DNS **Peering zone** in `prod-vpc` targeting the on-premises DNS server IP address.
- **B.** Change `gcp.internal.` from `--visibility=private` to `--visibility=public`.
- **C.** Create a Cloud DNS **Server Policy** with **`--enable-inbound-forwarding`** applied to `prod-vpc`, and configure on-premises DNS resolvers to forward `gcp.internal.` to the allocated inbound forwarder IP.
- **D.** Enable Private Google Access on every subnet in `prod-vpc` so DNS queries traverse `199.36.153.8/30`.

### Q8
Inside one GCP project, three custom-mode VPCs have non-overlapping CIDRs: `vpc-edge` (`10.1.0.0/16`), `vpc-transit` (`10.2.0.0/16`), and `vpc-data` (`10.3.0.0/16`). `vpc-edge` is peered with `vpc-transit`, and `vpc-transit` is peered with `vpc-data`, with `--export-custom-routes` and `--import-custom-routes` enabled on all peerings. A VM in `vpc-edge` still cannot reach a VM in `vpc-data`. Why, and what enables direct private VM-to-VM reachability?
- **A.** VPC Network Peering is **non-transitive** even with custom route exchange enabled; establish a direct VPC Network Peering between `vpc-edge` and `vpc-data`.
- **B.** Cloud Router BGP must be enabled in `vpc-transit` so BGP dynamically advertises `10.3.0.0/16` into `vpc-edge`.
- **C.** Switch all three VPCs to Auto mode so Google automatically generates cross-VPC subnet routes.
- **D.** Add a custom static route in `vpc-edge` for `10.3.0.0/16` with next hop `default-internet-gateway`.

### Q9 *(Choose two)*
Your organization enforces `constraints/compute.vmExternalIpAccess` across all production projects. Support engineers must connect via **RDP (TCP `3389`)** to private **Windows** Compute Engine VMs in `us-central1` without deploying a bastion host or assigning external IP addresses. Which **two** configurations are required? *(Choose two)*
- **A.** Create a firewall ingress allow rule permitting **TCP `3389`** from **`35.235.240.0/20`** targeting the Windows VMs.
- **B.** Grant support engineers **`roles/iap.tunnelResourceAccessor`** and connect using `gcloud compute start-iap-tunnel`.
- **C.** Enable `enable-oslogin=TRUE` in project metadata and grant support engineers `roles/compute.osLogin` to manage Windows RDP credentials.
- **D.** Deploy a regional Public Cloud NAT gateway on a Cloud Router in `us-central1` to allow inbound RDP sessions.
- **E.** Enable Private Google Access on the subnet and allow ingress TCP `3389` from `199.36.153.8/30`.

### Q10 *(Choose two)*
Your security team is deploying a **Cloud NGFW Global Network Firewall Policy** for VPC `app-prod-vpc`. **18 distinct microservice tiers** must accept `tcp:8080` from an API gateway tier, and developers holding `roles/compute.instanceAdmin.v1` must **not** be able to modify which firewall rules apply to any VM. Which **two** statements accurately guide the configuration? *(Choose two)*
- **A.** Create Resource Manager **Secure Tags** (`tagKeys`/`tagValues`), bind them with `roles/resourcemanager.tagUser` (withheld from developers), and reference them via `--src-secure-tags` and `--target-secure-tags` in the Cloud NGFW policy rules.
- **B.** Explicitly associate `app-prod-vpc` with the Global Network Firewall Policy (`gcloud compute network-firewall-policies associations create`), because an unassociated policy enforces no rules.
- **C.** Use `--target-tags` (legacy network tags) in the Global Network Firewall Policy to target all 18 tiers without hitting service account limits.
- **D.** Place all 18 microservice service accounts in `--target-service-accounts` on a single rule to keep the policy compact.
- **E.** Reference the Secure Tags directly inside existing Classic VPC Firewall Rules to avoid creating a Network Firewall Policy.

---

## Answer Key & Explanations

### Stage 1: Completed Matrix

| # | Networking Scenario / Constraint | GCP Service or Rule | Key Detail / CLI / CIDR |
| :---: | :--- | :--- | :--- |
| 1 | Global public HTTPS SaaS customer portal (anycast IP, URL routing, CDN, Armor) | **Global External Application Load Balancer** | **Premium Tier** required + `--global` static IP |
| 2 | External single-region UDP telemetry collector needing raw client IP | **Regional External Passthrough Network LB** | L4 DSR preserves exact client IP; regional only; Standard or Premium Tier |
| 3 | External non-HTTP TCP trading engine (TLS offload + global failover) | **Global External Proxy Network LB** | L4 TCP/SSL proxy; **Premium Tier** required + `--global` IP |
| 4 | Cost-optimized single-region external HTTPS API | **Regional External Application LB** | **Standard Tier** (`--network-tier=STANDARD`) lowers egress cost |
| 5 | Private VMs downloading third-party PyPI with allowlisted egress IPs | **Public Cloud NAT** (on regional Cloud Router) | `--nat-external-ip-pool=IP1,IP2` (manual static IPs); outbound-only |
| 6 | Private VMs calling Cloud Storage & BigQuery privately | **Private Google Access (PGA)** | Subnet flag `--enable-private-ip-google-access`; `199.36.153.8/30` (`private`) or `199.36.153.4/30` (`restricted`) |
| 7 | Admin SSH to private Linux VMs (no bastion, IAM-linked revocation) | **IAP TCP Forwarding + OS Login** | Ingress TCP `22` from `35.235.240.0/20` + `roles/iap.tunnelResourceAccessor` + `enable-oslogin=TRUE` & `roles/compute.osLogin` |
| 8 | Zero-downtime live doubling of `10.72.4.0/25` | **In-place Subnet Expansion** | `gcloud compute networks subnets expand-ip-range SUB --region=R --prefix-length=24` (smaller prefix = bigger subnet; cannot shrink) |
| 9 | Central Org team owns VPC/subnets/firewalls; app teams deploy from separate projects | **Shared VPC** | Same Org; Host + Service projects; `roles/compute.xpnAdmin` + `roles/compute.networkUser` |
| 10 | Consume partner Org API with overlapping `10.0.0.0/16` CIDRs | **Private Service Connect (PSC)** | Producer Service Attachment + Consumer private IP endpoint; no CIDR overlap issue, unidirectional |
| 11 | Encrypted hybrid link over internet, 99.99% SLA, dynamic routing | **HA VPN** | IPsec encrypted, 2+ tunnels across 2 interfaces, **Cloud Router BGP only** |
| 12 | Encrypting 100 Gbps Dedicated Interconnect in transit | **HA VPN over Cloud Interconnect** or **MACsec** | L3 IPsec (HA VPN over Interconnect) or L2 line-rate encryption (MACsec on supported Dedicated links) |
| 13 | Org/Folder guardrails delegating remaining traffic + IAM-governed VM targeting | **Cloud NGFW Policies (Hierarchical + Network) & Secure Tags** | `goto_next` delegates downward; `--target-secure-tags` / `--src-secure-tags` via `roles/resourcemanager.tagUser` |
| 14 | On-prem DNS servers resolving GCP Cloud DNS private zone | **Cloud DNS Inbound Server Policy** | `gcloud dns policies create ... --enable-inbound-forwarding --networks=VPC` |

---

### Stage 2: "One-Constraint Flip" Answers

- **Pair 1 (Load Balancers & Service Tiers):**
  - **What flipped:** Protocol changed from **TCP with TLS offload** (1A) to **UDP + raw unmodified client IP** (1B).
  - **1A:** **Regional External Proxy Network Load Balancer** on **Standard Tier** (L4 TCP/TLS proxy terminates TLS; single region + lowest egress cost -> Standard Tier).
  - **1B:** **Regional External Passthrough Network Load Balancer** on **Standard Tier** (L4 DSR handles UDP and preserves the raw client source IP without proxy termination; regional only).

- **Pair 2 (Private VM Connectivity & Egress):**
  - **What flipped:** Outbound destination changed from **Google APIs only** (2A) to **third-party public internet repositories** (2B).
  - **2A:** **Private Google Access (PGA)** enabled on the `asia-northeast1` subnet (lets private VMs reach `*.googleapis.com` over Google's backbone).
  - **2B:** **Public Cloud NAT** on a regional Cloud Router in `asia-northeast1` (lets private VMs initiate outbound third-party internet traffic while blocking unsolicited inbound connections; PGA cannot reach GitHub/Bioconductor).

- **Pair 3 (Routing Precedence):**
  - **What flipped:** Destination CIDR overlap changed from **different prefix lengths (`/16` vs `/24`)** (3A) to an **exact CIDR tie (`/24` vs `/24`)** (3B).
  - **3A:** **`gw-beta`** — **Longest Prefix Match (LPM)** always beats `--priority`, so `/24` (priority `900`) beats `/16` (priority `200`).
  - **3B:** **`gw-alpha`** — Because both routes now match the exact same `/24` prefix, `--priority` breaks the tie and lower number (`200`) beats `900`.

- **Pair 4 (Multi-VPC Connectivity):**
  - **What flipped:** CIDRs changed from **non-overlapping + full bidirectional VPC mesh** (4A) to **overlapping CIDRs + unidirectional single-service exposure** (4B).
  - **4A:** **VPC Network Peering** (works across Organizations, preserves independent IAM/firewalls, supports non-overlapping bidirectional VPC-to-VPC routing).
  - **4B:** **Private Service Connect (PSC)** (handles overlapping `10.60.0.0/16` CIDRs cleanly and exposes only the published API unidirectionally).

- **Pair 5 (Hybrid Connectivity & Encryption):**
  - **What flipped:** Bandwidth/colo access/encryption layer changed from **500 Mbps without Google PoP + L3 IPsec** (5A) to **100 Gbps at Google PoP + line-rate L2 encryption** (5B).
  - **5A:** **Partner Interconnect** + **HA VPN over Cloud Interconnect** (Partner covers 50 Mbps–50 Gbps via a carrier; HA VPN adds L3 IPsec encryption).
  - **5B:** **Dedicated Interconnect** (100 Gbps at Google colo PoP) + **MACsec** (line-rate Layer 2 encryption on supported Dedicated Interconnect links).

- **Pair 6 (Firewall Targeting & Cloud DNS):**
  - **What flipped:** Firewall scope changed from **Classic VPC rules with <=10 SAs** (6A) to **Cloud NGFW with >10 tiers + per-vNIC IAM targeting** (6B); DNS target changed from **on-prem resolver** (6A) to **another GCP VPC's DNS namespace** (6B).
  - **6A:** **Service Accounts** (`--target-service-accounts`, valid in Classic VPC rules since 4 <= 10 limit and 1 SA per VM) + **Cloud DNS Forwarding Zone** (`--forwarding-targets=10.200.1.53`).
  - **6B:** **Cloud NGFW Network Firewall Policy + IAM-Governed Secure Tags** (avoids the 10-SA limit, supports per-vNIC binding, and blocks Instance Admin tag tampering) + **Cloud DNS Peering Zone** (`--target-network=retail-vpc`).

---

### Stage 3: MCQ Answer Key & Explanations

- **Q1 — B**
  - **Deciding trigger:** `2^(32 - N) - 4` usable IPs (55 VMs needs `/26` = 60 usable; 220 VMs needs `/24` = 252 usable) + live in-place expansion + updating GKE Master Authorized Networks.
  - **A fails:** `/27` only has `32 - 4 = 28` usable IPs (too small for 55 VMs) and `/25` only has `124` usable IPs (too small for 220 VMs).
  - **C fails:** `/28` has only `12` usable IPs (larger prefix number = smaller subnet; GCP cannot shrink subnets).
  - **D fails:** Primary IPv4 ranges expand in place with zero downtime; recreation/migration is only required to shrink.

- **Q2 — C**
  - **Deciding trigger:** Regional Internal LBs default to same-region clients only; **Global Access** opens them to other regions in the same VPC and on-prem over VPN/Interconnect.
  - **A fails:** A GCP VPC is global; you cannot and do not peer two subnets inside the same VPC.
  - **B fails:** An External LB exposes a private internal API onto the public internet.
  - **D fails:** Private Google Access only reaches `*.googleapis.com`, not your internal load balancers.

- **Q3 — B**
  - **Deciding trigger:** Default VPC evaluation order (`AFTER_CLASSIC_FIREWALL`) evaluates Classic VPC Firewall Rules *before* Global/Regional Network Firewall Policies, so the Classic `allow` short-circuits evaluation.
  - **A fails:** Priority is only compared within the same policy tier, never between a Global NGFW policy and a Classic VPC rule.
  - **C fails:** Classic VPC Firewall Rules only support `allow` and `deny`; `goto_next` exists only in Cloud NGFW policies.
  - **D fails:** Cloud NGFW policies do not support legacy network tags (they use Secure Tags or Service Accounts), and targeting wouldn't change evaluation order.

- **Q4 — A**
  - **Deciding trigger:** `restricted.googleapis.com` (VPC Service Controls–supported APIs only) uses VIP range **`199.36.153.4/30`** routed to `default-internet-gateway` (traffic still stays on Google's internal backbone).
  - **B fails:** `199.36.153.8/30` is `private.googleapis.com`, which reaches Google APIs *not* protected by VPC Service Controls.
  - **C fails:** Cloud NAT is not a static route next hop and is for third-party internet egress, not Private Google Access.
  - **D fails:** `35.235.240.0/20` is the IAP TCP forwarding ingress source range, not a Google APIs VIP range.

- **Q5 — B**
  - **Deciding trigger:** Auto -> Custom VPC conversion is supported one-way; Shared VPC requires `roles/compute.xpnAdmin` for Host/Service wiring and subnet-scoped `roles/compute.networkUser` for least-privilege workload deployment.
  - **A fails:** Auto -> Custom conversion works in place without recreating the VPC, and `roles/compute.networkAdmin` violates least privilege by letting developers alter routes/firewalls.
  - **C fails:** Keeping Auto mode still auto-creates subnets in future regions, Peering is not Shared VPC, and developers must not get `roles/compute.xpnAdmin`.
  - **D fails:** Converting Custom -> Auto is impossible (conversion is strictly one-way).

- **Q6 — C**
  - **Deciding trigger:** Global non-HTTP TCP with TLS termination = **Global External Proxy Network LB**, which mandates a **`--global`** static IP on **Premium Tier**.
  - **A fails:** Passthrough Network LBs are regional-only and never terminate TLS.
  - **B fails:** Application LBs handle HTTP(S) only (not raw TCP `8883`), and global LBs cannot use Standard Tier.
  - **D fails:** `--allow-global-access` applies to regional Internal LBs, not External Standard Tier LBs.

- **Q7 — C**
  - **Deciding trigger:** Resolving GCP Private DNS records *from on-premises* requires a Cloud DNS **Server Policy** with **`--enable-inbound-forwarding`**.
  - **A fails:** Cloud DNS Peering zones forward queries to another **GCP VPC**, not to/from on-premises DNS servers.
  - **B fails:** Making the zone public exposes internal hostnames to the entire internet.
  - **D fails:** Private Google Access handles outbound Google API calls from GCP VMs, not inbound on-premises DNS queries.

- **Q8 — A**
  - **Deciding trigger:** **VPC Network Peering is strictly non-transitive** — `vpc-edge` cannot reach `vpc-data` through `vpc-transit` even when custom routes are exported/imported.
  - **B fails:** Dynamic BGP custom routes learned via Cloud Router still do not transit across two VPC peerings.
  - **C fails:** Auto-mode VPCs all use `10.128.0.0/9` and cannot even be peered due to CIDR overlap.
  - **D fails:** `default-internet-gateway` does not route private RFC 1918 addresses between separate VPCs.

- **Q9 — A, B**
  - **Deciding trigger:** Inbound bastion-less RDP to private Windows VMs uses **IAP TCP Forwarding** — firewall ingress `tcp:3389` from `35.235.240.0/20` (A) + `roles/iap.tunnelResourceAccessor` with `start-iap-tunnel` (B).
  - **C fails:** OS Login (`enable-oslogin=TRUE`, `roles/compute.osLogin`) manages POSIX/SSH identities on **Linux** VMs only, not Windows RDP.
  - **D fails:** Public Cloud NAT is outbound-only and blocks unsolicited inbound RDP connections.
  - **E fails:** Private Google Access (`199.36.153.8/30`) is outbound-only to Google APIs, not inbound RDP.

- **Q10 — A, B**
  - **Deciding trigger:** Cloud NGFW Global Network Firewall Policies use **IAM-governed Secure Tags** (`roles/resourcemanager.tagUser` separated from Instance Admin, no 10-SA ceiling) AND must be **associated** with a VPC to take effect.
  - **C fails:** Cloud NGFW policies do not support legacy `--target-tags`, and `compute.instanceAdmin.v1` lets developers edit legacy network tags.
  - **D fails:** Service-account-targeted firewall rules have a hard, non-increasable limit of **10 target service accounts per rule** (18 will fail).
  - **E fails:** Secure Tags work **only** in Cloud NGFW policies, never in Classic VPC Firewall Rules.

---

### Self-Check Mastery Bar

- **Stage 1 (Blank-Page Recall):** `12+/14` both service & key detail right without peeking.
- **Stage 2 (One-Constraint Flips):** `11+/12` prompts right AND explicitly named every constraint flip.
- **Stage 3 (Tie-Breaker MCQs):** `9+/10` right (both answers required for credit on Q9 and Q10).
- **Missed anything?** Re-open [decision-matrix.md](./decision-matrix.md), target the specific trap in Section 4, and re-run missed items tomorrow.
