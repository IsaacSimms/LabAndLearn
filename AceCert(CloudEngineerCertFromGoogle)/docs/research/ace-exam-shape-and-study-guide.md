---
question: What is the official structure, domain weighting, exam format, timing, registration/retake/renewal policy, official preparation path, and official sample-question style for the Google Cloud Certified Associate Cloud Engineer (ACE) exam?
researched: 2026-12-19
reconciled: 2026-12-19
confidence: confident
versions:
  - Google Cloud ACE Standard Exam Guide PDF: 4-section revision (Skia/PDF m151, verified 2026-12-19)
  - Google Cloud ACE Renewal Exam Guide PDF: 4-section streamlined revision (Skia/PDF m151, verified 2026-12-19)
  - Google Cloud ACE Certification Page & Certification Help Center: live pages verified 2026-12-19
  - Official ACE Sample Questions (Google Forms): 20-question set verified 2026-12-19
  - Pearson VUE OnVUE Requirements: live page verified 2026-12-19
  - Local context inspected: ACE-Exam-Guide.md
---

# Official Structure, Policies, Prep Path, and Question Style for the Google Cloud Associate Cloud Engineer (ACE) Exam

## Answer

The Google Cloud Certified Associate Cloud Engineer (ACE) exam is a **2-hour, $125 USD**, closed-book, proctored assessment of **50–60 multiple-choice and multiple-select questions**, delivered via Pearson VUE (onsite or OnVUE online). It is scored **pass/fail only**, remains valid for **3 years**, and has **no prerequisites** (**6+ months** of hands-on GCP experience is recommended).

The current official blueprint covers **four domains**: Setting up a cloud solution environment (**~20%**), Planning and implementing a cloud solution (**~30%**), Ensuring the successful operation of a cloud solution (**~30%**), and Configuring access and security (**~20%**). It includes newer GCP infrastructure and AI-assisted tooling not yet reflected in older 5-section prep materials or the 20-question official sample set.

Two recent policy shifts affect candidates certifying now:
- **October 29, 2026:** CM Connect sign-in moved to Google Skills credentials.
- **February 1, 2027:** The shorter renewal exam retires, leaving Google Skills continuing education (+1 year) or the standard exam (+3 years, 50% renewal voucher) as the long-term renewal paths.

---

## Findings

### 1. Exam Format, Timing, and Scoring

| Attribute | Official Specification | Source |
| --- | --- | --- |
| **Questions** | 50–60 multiple-choice and multiple-select | [T2] [ACE Certification Page](https://cloud.google.com/learn/certification/cloud-engineer) |
| **Exam Timer** | 2 hours (120 min) once launched; appointment adds **15 min** for check-in, agreements, and surveys | [T2] [ACE Certification Page](https://cloud.google.com/learn/certification/cloud-engineer), [Registration & Scheduling](https://support.google.com/cloud-certification/answer/9907651) |
| **Fee** | **$125 USD** (+ applicable tax) per attempt | [T2] [ACE Certification Page](https://cloud.google.com/learn/certification/cloud-engineer) |
| **Languages** | English, Japanese, Spanish, Portuguese | [T2] [ACE Certification Page](https://cloud.google.com/learn/certification/cloud-engineer) |
| **Eligibility & Prereqs** | Age **18+**; **no prerequisites**; **6+ months** hands-on GCP recommended | [T2] [Certification FAQs](https://support.google.com/cloud-certification/answer/9438208), [ACE Certification Page](https://cloud.google.com/learn/certification/cloud-engineer) |
| **Scoring** | **Pass/fail only** (no numeric score or published passing threshold). Provisional result on screen immediately; official confirmation emailed in **7–10 days**. | [T2] [Certification FAQs](https://support.google.com/cloud-certification/answer/9438208) |
| **Failure Feedback** | Section-level performance report in Candidate Portal (*Exam History*) **only if you fail**. Passing depends on total correct questions across the exam, not passing each section individually. | [T2] [Certification FAQs](https://support.google.com/cloud-certification/answer/9438208) |
| **Breaks & Aids** | Strictly closed-book; **no breaks** allowed (leaving camera view or taking an unapproved break cancels the session and rejects the result). Accommodations require pre-approval before scheduling (5–7 business days review; 15–30 days to arrange). | [T2] [Online Proctored Exams](https://support.google.com/cloud-certification/answer/9907748), [Accommodations](https://support.google.com/cloud-certification/answer/9908050) |

---

### 2. Official Domain Structure and Weightings (4-Section Blueprint)

The authoritative exam blueprint is the **4-section Standard Exam Guide PDF** linked directly from the ACE certification page. **60% of the exam** tests building and operating solutions (Sections 2 and 3). — [T1] [Standard Exam Guide PDF](https://services.google.com/fh/files/misc/associate_cloud_engineer_exam_guide_english.pdf)

| Section | Weight |
| --- | --- |
| **1. Setting up a cloud solution environment** | **~20%** |
| **2. Planning and implementing a cloud solution** | **~30%** |
| **3. Ensuring the successful operation of a cloud solution** | **~30%** |
| **4. Configuring access and security** | **~20%** |

#### Sub-domains & Key Scope

**Section 1 — Setting up a cloud solution environment (~20%)**
- **1.1 Projects & accounts:** Resource hierarchy, standalone orgs, org policies, project IAM, Cloud Identity (manual/automated), APIs, quotas, initial networking, Google Cloud Observability setup, regional/zonal availability, Cloud Asset Inventory + Gemini Cloud Assist, **Workforce Identity Federation**.
- **1.2 Billing:** Billing accounts, project linking, budgets/alerts, billing exports.

**Section 2 — Planning and implementing a cloud solution (~30%)**
- **2.1 Compute:** Compute Engine (MIGs, Spot VMs, custom types, OS Login, VM Manager, Zonal/Regional PD & **Hyperdisk**), GKE (`kubectl`, Autopilot, regional, private), serverless/events (Cloud Run, Cloud Run functions, Pub/Sub, GCS notifications, Eventarc), **Agent Runtime on Gemini Enterprise Agent Platform** *(formerly Vertex AI Agent Engine)*, GPUs vs. TPUs.
- **2.2 Storage & data:** Cloud SQL, BigQuery, Firestore, Spanner, Bigtable, AlloyDB, Dataflow, Pub/Sub, **Managed Service for Apache Kafka**, Memorystore; Cloud Storage classes, Filestore, **NetApp Volumes**, **Managed Lustre**; loading data & multi-region redundancy.
- **2.3 Networking:** Custom/Shared VPC, VPC Peering, VPC firewalls & **Cloud NGFW** (with **secure Tags** & service accounts), Cloud VPN/Interconnect, load balancers, Network Service Tiers.
- **2.4 Tooling:** IaC (**Fabric FAST**, Config Connector, Terraform, Helm) & AI-assisted tooling (**Gemini CLI**, **Google Antigravity**, **Gemini Cloud Assist**, **Application Design Center**).

**Section 3 — Ensuring the successful operation of a cloud solution (~30%)**
- **3.1 Managing compute:** VM access/inventory/snapshots/images; GKE inventory, Artifact Registry access, node pools, Pods/Services/StatefulSets, HPA/VPA, Autopilot resource requests; Cloud Run revisions/autoscaling/traffic splitting; GPUs/TPUs, Agent Runtime deployments, **Gemini Enterprise Agent Platform Workbench** *(formerly Vertex AI Workbench)* & BigQuery notebooks, Cloud Workstations.
- **3.2 Managing storage & data:** GCS security & lifecycle rules, querying/backing up/restoring databases, cost estimation, Dataflow/BigQuery job status, **Database Center**, **CMEK**.
- **3.3 Managing networking:** Resizing IPv4 subnets, static internal/external IPs, custom static routes, Cloud DNS, Cloud NAT, VPC firewalls & Cloud NGFW.
- **3.4 Monitoring & logging:** Metric alerts, custom metrics, Ops Agent, Managed Service for Prometheus, Gemini Cloud Assist for Monitoring; log buckets/analytics/routers/exports, VPC Flow/audit/firewall logs; Cloud Trace, Cloud Profiler, Query Insights, index advisor; Personalized Service Health, **Cloud Hub**, Active Assist.

**Section 4 — Configuring access and security (~20%)**
- **4.1 IAM:** Viewing/creating IAM policies, org hierarchy policy inheritance, basic/predefined/custom roles.
- **4.2 Service accounts:** Creating (including Google-managed), least-privilege policies, resource attachment, IAM *on* a service account, impersonation, short-lived credentials, GKE + GCP service accounts, **Workload Identity Federation**.

#### Blueprint Verification Notes
- **Contradiction on Google's own site:** The legacy HTML page at [cloud.google.com/learn/certification/guides/cloud-engineer](https://cloud.google.com/learn/certification/guides/cloud-engineer) is still live and displays the **outdated 5-section blueprint** (~20% / ~17.5% / ~25% / ~20% / ~17.5%, still citing Cloud Functions, Cloud Run for Anthos, and Cloud Foundation Toolkit). The main [ACE Certification Page](https://cloud.google.com/learn/certification/cloud-engineer) points exclusively to the **4-section PDF** above, which is the authoritative blueprint. — [T1] [Standard Exam Guide PDF](https://services.google.com/fh/files/misc/associate_cloud_engineer_exam_guide_english.pdf), [T2] [ACE Certification Page](https://cloud.google.com/learn/certification/cloud-engineer)
- **Local `ACE-Exam-Guide.md` check:** Your local [ACE-Exam-Guide.md](file:///Users/isaacsimms/Desktop/repos/LabAndLearn/AceCert(CloudEngineerCertFromGoogle)/ACE-Exam-Guide.md) accurately matches the current 4-section Standard PDF blueprint and weights, but omits two recent policy updates noted below (CM Connect login transition and the Feb 1, 2027 retirement of shorter renewal exams). — [T1] Local file inspection vs. [Certification Renewal Options](https://support.google.com/cloud-certification/answer/9907853)

---

### 3. Registration, Rescheduling, Retakes, and Testing Delivery

#### Registration, Rescheduling, and Discounts
- **Portal & login change:** Schedule exams via **CM Connect** (`cp.certmetrics.com/google/en/login`), which hands off to Pearson VUE. Since **October 29, 2026**, CM Connect no longer accepts standalone email/password logins—you must sign in with **Google Skills** (or Google Skills for Partners) credentials. — [T2] [Registration & Scheduling](https://support.google.com/cloud-certification/answer/9907651), [Certification Renewal Options](https://support.google.com/cloud-certification/answer/9907853)
- **Name matching:** Your CM Connect legal first/last name must use **Romanized characters** and match your government-issued photo ID **exactly**, or you will be denied entry and forfeit your fee. — [T2] [Registration & Scheduling](https://support.google.com/cloud-certification/answer/9907651)
- **Reschedule / cancel:** Free if changed **more than 24 hours** before start time (and any voucher remains reusable). Updating **within 24 hours** incurs a late fee for both onsite and online exams; no-shows forfeit the full fee and consume vouchers. — [T2] [Rescheduling or Canceling](https://support.google.com/cloud-certification/answer/9908049), [Vouchers & Discounts](https://support.google.com/cloud-certification/answer/10055456)
- **Discounts:** Students completing a faculty-facilitated Google Cloud Career Launchpad cohort earn a **50% voucher** for ACE. Certified individuals receive a **50% renewal discount code** in CM Connect. — [T2] [Vouchers & Discounts](https://support.google.com/cloud-certification/answer/10055456)

#### Retake Policy (Associate & Professional Exams)
- **Attempt cap:** Maximum **4 attempts within a 2-year period**, across all languages and delivery methods (onsite + online combined). Full exam fee applies to every attempt. — [T2] [Retake Policy](https://support.google.com/cloud-certification/answer/9749448)
- **Mandatory waiting periods:**
  - After 1st fail: wait **14 days**
  - After 2nd fail: wait **60 days**
  - After 3rd fail: wait **365 days** before a 4th attempt — [T2] [Retake Policy](https://support.google.com/cloud-certification/answer/9749448)
- **No early retakes / workarounds:** Attempting to circumvent retake limits (e.g., alternate account) or retaking while actively certified outside your renewal window can trigger exam rejection, fee forfeiture, revocation, and program ban. — [T2] [Retake Policy](https://support.google.com/cloud-certification/answer/9749448), [Certification FAQs](https://support.google.com/cloud-certification/answer/9438208)

#### Online (Pearson OnVUE) vs. Onsite (Pearson VUE Test Center)

| Requirement | Online Proctored (OnVUE) | Onsite (Pearson VUE Test Center) |
| --- | --- | --- |
| **Check-in** | Run OnVUE system test **≥24h ahead**; start check-in **30 min early** (ID photos + **360° room scan**; proctor verification takes 5–15 min). | Arrive **≥15 min early**; personal belongings go in a locker/compartment. |
| **ID required** | **1 primary** unexpired government photo ID (name, photo, signature). Note: OnVUE prohibits U.S. military/DoW CAC, digital/paper IDs (except specific countries). | **2 forms of ID**: 1 primary government photo ID (name, photo, signature) + 1 secondary ID (name + signature, e.g., credit/debit card, school ID, SS card). |
| **Hardware & Network** | Windows 10+ or macOS 14+; **single monitor only** (disconnect external monitors); webcam, mic, speakers; **≥6 Mbps down / 2 Mbps up**; no VPN, corporate/public Wi-Fi, VMs, or beta OS. | Provided by test center. |
| **Environment & Conduct** | Quiet, well-lit private room alone; completely empty desk; **no food, drink, headphones/earbuds** (Google Cloud's policy is stricter than OnVUE's general unmarked-beverage allowance); no talking/reading aloud, no leaving camera view, no photographing the provisional score screen. | No food or drink in testing area; no unauthorized items; proctor-monitored room. |

— [T2] [Testing Requirements](https://support.google.com/cloud-certification/answer/9907852), [Online Proctored Exams](https://support.google.com/cloud-certification/answer/9907748), [Acceptable IDs](https://support.google.com/cloud-certification/answer/9907450), [Pearson VUE OnVUE Requirements](https://www.pearsonvue.com/us/en/onvue/requirements.html)

---

### 4. Certification Validity and Renewal Policy

- **Standard validity & reminders:** Certifications remain valid for **3 years** from the exam date. Renewal reminders begin 180 days before the inactive date and repeat every 30 days thereafter. — [T2] [Certification Renewal Options](https://support.google.com/cloud-certification/answer/9907853)
- **Grace period & lapse:** A **30-day grace period** after the inactive date still allows renewal while keeping your Series ID. Beyond 30 days past inactive, you must retake the full-price standard exam (which restores your original Series ID upon passing). — [T2] [Certification Renewal Options](https://support.google.com/cloud-certification/answer/9907853)

| Renewal Path | Window Opens | Extension | Key Rules & Status |
| --- | --- | --- | --- |
| **Continuing Education (Google Skills)** | **365 days** before inactive date | **+1 year** added to current inactive date | Complete designated courses/skill badges *after* the 1-year window opens (earlier completions do not count; activities cannot be double-counted across certs). Link CM Connect & Google Skills with matching email + consent to data sharing. |
| **Standard Exam** | **180 days** before inactive date | **+3 years** from exam date | $125 list price (eligible for your **50% renewal discount code** in CM Connect). |
| **Shorter Renewal Exam** *(Retiring)* | **180 days** before inactive date | **+3 years** from exam date | **Retiring Feb 1, 2027** (available only through Jan 31, 2027). 1 hour, 20 questions, $75, English and Japanese; covers Section 2 (~40%), Section 3 (~40%), and Section 4.2 (~20%) only. No score report on fail. |

— [T1] [Renewal Exam Guide PDF](https://services.google.com/fh/files/misc/associate_cloud_engineer_renewal_exam_guide_english.pdf), [T2] [Certification Renewal Options](https://support.google.com/cloud-certification/answer/9907853)

---

### 5. Official Preparation Path and Realistic Timeframes

#### Google's Official 5-Step Preparation Path
Google's official ACE page outlines five steps ([T2] [ACE Certification Page](https://cloud.google.com/learn/certification/cloud-engineer)):
1. **Hands-on GCP practice (6+ months recommended):** Use the **Google Cloud Free Trial** (**$300 Welcome credit for 90 days**, no auto-charge) plus **20+ Always Free products**. — [T2] [GCP Free Program](https://cloud.google.com/free), [Free Cloud Features Docs](https://cloud.google.com/free/docs/free-cloud-features)
   - *Key Always Free monthly limits:* 1 `e2-micro` VM; 5 GB Standard Cloud Storage; 1 TiB BigQuery queries (corrected 2026-12-19: was 1 TB; source T2, Google Cloud Free Cloud Features & BigQuery Pricing, https://cloud.google.com/free/docs/free-cloud-features); 2M Cloud Run & Cloud Run functions requests; 1 GKE Autopilot/Zonal cluster; Cloud Shell 5 GB; Firestore 1 GB; Pub/Sub 10 GB; Artifact Registry 0.5 GB; and Logging/Monitoring allotments.
2. **Audit your skills against the Standard Exam Guide PDF** (4-section version). — [T1] [Standard Exam Guide PDF](https://services.google.com/fh/files/misc/associate_cloud_engineer_exam_guide_english.pdf)
3. **Complete the Cloud Engineer Learning Path on Google Skills** (`cloudskillsboost.google/paths/11` / `skills.google`) and finish with the readiness course *"Preparing for the Associate Cloud Engineer Examination"* / *"Preparing for Your Associate Cloud Engineer Journey"*. On Google's official infrastructure training page, the core path lists — [T2] [Cloud Infrastructure Training](https://cloud.google.com/learn/training/cloud-infrastructure):
   - **6 courses:**
     - *Preparing for Your Associate Cloud Engineer Journey*
     - *Google Cloud Fundamentals: Core Infrastructure*
     - *Architecting with Google Compute Engine*
     - *Getting Started with Google Kubernetes Engine*
     - *Logging, Monitoring and Observability in Google Cloud*
     - *Getting Started with Terraform for Google Cloud*
   - **4 skill badges** (hands-on labs + unassisted timed challenge labs):
     - *Getting Started: Create and Manage Cloud Resources*
     - *Perform Foundational Infrastructure Tasks in Google Cloud*
     - *Set Up and Configure a Cloud Environment in Google Cloud*
     - *Automating Infrastructure on Google Cloud with Terraform*
   - **Access costs:** Free Google Developer Program Standard tier includes **35 Google Skills credits/month** (with GEAR signup); Google Skills Pro subscription is **$29/month** for unlimited labs/courses; partner employees get no-cost access via Google Skills for Partners. — [T2] [Google Developer Program Pricing](https://developers.google.com/program/plans-and-pricing), [Certification Renewal Options](https://support.google.com/cloud-certification/answer/9907853)
4. **Take the 20 official sample questions** to learn the question framing. — [T1] [Official Sample Questions Form](https://docs.google.com/forms/d/e/1FAIpQLSfexWKtXT2OSFJ-obA4iT3GmzgiOCGvjrT9OfxilWC1yPtmfQ/viewform)
5. **Schedule your exam** after verifying online/onsite testing requirements.

#### Realistic Study Timeframes (What Official Sources Actually Say)
- Google's ACE certification page does **not** prescribe a fixed study-week formula; its sole readiness benchmark is **6+ months of hands-on GCP experience**. — [T2] [ACE Certification Page](https://cloud.google.com/learn/certification/cloud-engineer)
- Across official Google Cloud training catalogs, structured certificate tracks estimate **40–90 hours** of coursework and labs (paced up to **16 weeks** in structured cohorts). Google's Coursera *Preparing for Google Cloud Certification: Cloud Engineer* track estimates ~**1.5 months at 5 hrs/week** for the core video/lab sequence alone, which does *not* cover the additional hands-on practice and newer exam-guide topics. — [T2] [Google Cloud Training / Career Certificate Guidelines](https://cloud.google.com/learn/training/cloud-infrastructure)

---

### 6. Official Sample-Question Style and Patterns

Inspecting all **20 questions** in the official [Associate Cloud Engineer Sample Questions](https://docs.google.com/forms/d/e/1FAIpQLSfexWKtXT2OSFJ-obA4iT3GmzgiOCGvjrT9OfxilWC1yPtmfQ/viewform) form directly reveals four consistent patterns ([T1]):

1. **Question mechanics:** 19 of 20 are single-select (4 options, A–D); 1 of 20 (Q20) is multi-select (*"Choose 2"* out of 5 options, A–E). Google explicitly warns on the form that the sample questions **do not represent the full topic range or exam difficulty**, and your score on them does not predict exam results.
2. **Short scenario + constraint-driven stem:** Every question presents a 2–4 sentence real-world engineering scenario ending in *"What should you do?"* (or *"Which Google Cloud product...?"*) paired with explicit optimization criteria:
   - *"apply the principle of least privilege and follow Google-recommended practices"* (Q1)
   - *"least amount of maintenance"* / *"minimal setup"* / *"minimal administration"* (Q2, Q3, Q9)
   - *"most cost-effective"* / *"most economical"* (Q4, Q7, Q15, Q16, Q18)
   - *"avoid downtime"* / *"least amount of effort"* (Q10, Q12)
3. **Distractor elimination hinges on GCP-native defaults:** Wrong options often technically work on paper but violate a constraint:
   - Cron scripts instead of GCS Object Lifecycle Management (Q6)
   - Per-user IAM or basic roles instead of Google Groups + predefined roles (Q1–Q2)
   - Self-hosted OpenVPN on a VM or Dedicated Interconnect instead of Cloud VPN for small/low-cost connectivity (Q5)
   - Budgets/alerts instead of **quotas** when asked to *prevent* runaway consumption (Q19)
   - Recreating subnets instead of expanding the subnet CIDR in place (Q12)
4. **Critical coverage gap in the sample set:** None of the 20 sample questions cover the newest additions in the 4-section PDF guide—specifically **Cloud NGFW / secure Tags**, **Hyperdisk / NetApp Volumes / Managed Lustre**, **Managed Service for Apache Kafka**, **Database Center**, **Cloud Hub**, **Fabric FAST**, **Workforce/Workload Identity Federation**, or **AI tooling** (**Gemini CLI, Gemini Cloud Assist, Google Antigravity, Application Design Center, Agent Runtime / Workbench on Gemini Enterprise Agent Platform**). — [T1] [Official Sample Questions Form](https://docs.google.com/forms/d/e/1FAIpQLSfexWKtXT2OSFJ-obA4iT3GmzgiOCGvjrT9OfxilWC1yPtmfQ/viewform) vs. [Standard Exam Guide PDF](https://services.google.com/fh/files/misc/associate_cloud_engineer_exam_guide_english.pdf)

---

## Recommendation

For a candidate with general cloud/IT experience who is new to GCP specifics:

1. **Anchor every study decision to the 4-section Standard PDF—not older 5-section guides or the sample questions alone.** Allocate ~60% of hands-on lab time to Sections 2 and 3 (Compute Engine/MIGs, GKE Autopilot vs. Standard, Cloud Run/Eventarc, IAM/service accounts, VPC/Cloud NGFW, Storage/Database selection, Cloud Monitoring/Logging). Then explicitly patch the **newest blueprint services** (AI tooling, Cloud NGFW with secure Tags, Hyperdisk, Workload/Workforce Identity Federation, Database Center, Cloud Hub, Fabric FAST) using official Google Cloud product docs, because older training courses and the official 20-question sample form lag behind the current PDF.
2. **Pair the Cloud Engineer Learning Path (specifically the 4 unassisted Challenge Lab skill badges) with a $300 Free Trial sandbox** rather than passively watching lectures. Practice the same tasks in both Console and `gcloud`/`kubectl`/Terraform, since ACE tests operational fluency and GCP-native defaults.
3. **Choose an onsite Pearson VUE test center if your home/work setup is tightly locked down** (corporate VPN, dual monitors, background noise, or U.S. military CAC as primary ID); OnVUE's zero-tolerance termination rules forfeit the $125 fee on minor environment or network violations.

**Key tradeoff:** Spending 1–2 months on a $29/mo Google Skills Pro subscription accelerates hands-on coverage with pre-provisioned sandboxes and auto-graded challenge labs (avoiding surprise billing). By contrast, using the free 35 credits/month + $300 GCP Free Trial minimizes cash spend at the cost of slower pacing and manual lab setup.

---

## Ruled out

- **Legacy 5-section HTML exam guide (`cloud.google.com/learn/certification/guides/cloud-engineer`):** Eliminated as a study blueprint; superseded by the 4-section PDF linked from the main ACE certification page.
- **Shorter Renewal Exam as a future renewal plan:** Eliminated for anyone certifying now; officially retiring **February 1, 2027** (before a new 3-year certification's renewal window opens).
- **Third-party exam blogs, brain-dumps, and aggregator sites:** Excluded as evidence; all exam logistics, policies, and weights were verified directly against T1/T2 Google Cloud and Pearson VUE sources.

---

## Open questions

- **Exact current module list inside `skills.google/paths/11`:** Direct unauthenticated fetches to `cloudskillsboost.google/paths/11` returned HTTP 403, so the 6 courses + 4 skill badges listed above come from Google's public [Cloud Infrastructure Training](https://cloud.google.com/learn/training/cloud-infrastructure) page (which still references legacy Deployment Manager in its summary line). Sign into Google Skills to verify whether newer modules (e.g., Gemini Cloud Assist, Cloud NGFW, Hyperdisk) have been added directly to Path 11.
- **Exact passing score and unscored pretest items:** Google Cloud intentionally does not publish a numeric passing threshold or confirm whether unscored pretest questions are included in the 50–60 count.
- **Exact late-reschedule fee amount:** Google's [Rescheduling or Canceling](https://support.google.com/cloud-certification/answer/9908049) policy confirms a late fee applies within 24 hours of exam start, but does not publish the exact dollar amount publicly outside the CM Connect / Pearson checkout flow.
