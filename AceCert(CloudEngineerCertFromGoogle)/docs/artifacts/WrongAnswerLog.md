# Wrong Answer Log 
## A collection of wrong answers and corrections from practice tests
### Answers marked - hazy I did not explicitly get wrong but I did have to research the answer
### Answers marked - check I got wrong or where hazy on, and have since determined I am confident in understanding the answer.

#### 1 - Database services - hazy
A company requires a relational database service that can scale horizontally to petabytes of data while maintaining high availability. Which Google Cloud service meets this requirement?
- Spanner
- Firestore
- Bigtable
- Cloud SQL

*Largely, i need to review all the different storage methodologies and their use cases*
**Answer: Spanner**

#### 2 - Cloud Run functions
Which of these statements about Cloud Run functions are correct? (Select three)
- Can be used to extend Cloud services.
- Can only be invoked by sending HTTP requests.
- Require servers or VMs to be provisioned.
- Is integrated with Cloud Logging.
- Is a scalable functions-as-a-service platform.

*Wrong pick: "Can only be invoked by sending HTTP requests" — functions can be triggered by both HTTP requests and cloud infrastructure events (e.g., Pub/Sub, Cloud Storage, Eventarc). Missed that Cloud Run functions integrate natively with Cloud Logging.*
**Answers: Can be used to extend Cloud services; Is integrated with Cloud Logging; Is a scalable functions-as-a-service platform.**

#### 3 - Organization Policies
Your security team wants to guarantee that no user—not even a Project Owner—can attach external IP addresses to Compute Engine VMs or deploy resources outside the `us` or `europe` regions across an entire production folder. You also need to delegate management of these guardrails to a central platform security group. What should you do?
- A. Create an Organization Policy enforcing `constraints/compute.vmExternalIpAccess` and `constraints/gcp.resourceLocations` on the production folder, and grant the security group `roles/orgpolicy.policyAdmin` at the Organization level.
- B. Grant the security group `roles/orgpolicy.policyAdmin` directly on the production folder and enforce both constraints there.
- C. Remove `roles/owner` from all project teams and replace it with an IAM allow policy at the folder level that omits external IP permissions.
- D. Configure VPC firewall egress deny rules on every project in the production folder.

*Wrong pick: B — While the Organization Policy constraints are applied on the production folder, `roles/orgpolicy.policyAdmin` can only be granted at the Organization level (not directly on a Folder or Project; use IAM Conditions with Tags to scope delegation).*
**Answer: A — Enforce both constraints on the production folder and grant `roles/orgpolicy.policyAdmin` at the Organization level.**

#### 4 - VM Block Storage & Hyperdisk - hazy
You are deploying a high-throughput transactional PostgreSQL database on Compute Engine using the `n4-standard-16` machine type. The database requires synchronous two-zone high availability (RPO = 0) within `us-central1` and the ability to independently scale provisioned IOPS and throughput without resizing disk capacity. Which block storage option should you configure?
- A. Regional Persistent Disk (`pd-ssd`) replicated across `us-central1-a` and `us-central1-b`
- B. Local SSD attached in RAID-0 across two zones
- C. Google Cloud Hyperdisk Balanced High Availability (`hyperdisk-balanced-high-availability`)
- D. Google Cloud Hyperdisk Throughput (`hyperdisk-throughput`) with Asynchronous Replication

*Wrong/hazy pick: D — Asynchronous Replication cannot guarantee RPO = 0 (writes return before reaching the second site, so recent transactions can be lost), and `hyperdisk-throughput` is zonal with HDD-like latency meant for sequential analytics (Hadoop/Spark/Kafka) where only throughput is provisioned (not independent IOPS + throughput). Also note `pd-ssd` (A) scales performance with disk size and is unsupported on `N4`/`C4` machine series, and Local SSD (B) is ephemeral and zonal.*
**Answer: C — Google Cloud Hyperdisk Balanced High Availability (`hyperdisk-balanced-high-availability`).**

#### 5 - VPC firewall rules: apply rules by SA rather then by address - hazy
What is one benefit of applying firewall rules by service account rather than by address?
- When a VM is created with a matching service account, the firewall rules apply securely based on identity, irrespective of the IP address.
- Firewall rules applied by service account automatically assign static public IP addresses to instances.
- Firewall rules applied by service account prevent instances from communicating across different VPC networks.
- Firewall rules applied by service account replace the need for Identity and Access Management (IAM) roles.
*Largely, Cloud networking is a weak point and i need to review the whole networking stack*
**Answer: When a VM is created with a matching service account, the firewall rules apply securely based on identity, irrespective of the IP address.**

#### 6 - VPC Network modes in GCP
What are the two modes of VPC networks offered in Google Cloud?
close
- 10-gigabit network, and 100-gigabit network
- IPv4 unicast network and IPv6 network
- Zonal and regional.
- Auto mode network and custom mode network.
*Wrong pick: I chose the 10-gigabit network, and 100-gigabit network answer. This question is
asking about the two provisioning/management modes for VPCs, not speeds or other attributes.*
**Answer: Auto mode network and custom mode network.**
