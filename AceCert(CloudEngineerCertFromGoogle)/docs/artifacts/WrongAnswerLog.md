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
