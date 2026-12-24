# Wrong Answer Log 
## A collection of wrong answers and corrections from practice tests
### Answers marked - hazy I did not explicitly get wrong but I did have to research the answer
### Answers marked - check I got wrong or where hazy on, and have since determined I am confident in understanding the answer.

#### 1 - Database services - hazy
A company requires a relational database service that can scale horizontally to petabytes of data while maintaining high availability. Which Google Cloud service meets this requirement?
Spanner
Firestore
Bigtable
Cloud SQL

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

