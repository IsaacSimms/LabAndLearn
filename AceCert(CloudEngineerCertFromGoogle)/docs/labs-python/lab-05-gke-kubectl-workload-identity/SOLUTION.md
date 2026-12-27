# Lab 05 — Solution Guide & ACE Exam Takeaways

> **Spoiler Warning:** Complete [`LAB.md`](./LAB.md) using its progressive hints before reading below.

---

## Exact Fix & Operational Commands

> **Prerequisite Shell Context:** Run from `docs/labs/lab-05-gke-kubectl-workload-identity/` after completing `LAB.md` Steps 1 and 2 (`_shared/env.sh` sourced, Terraform outputs exported, `gcs-reader:v1` built via Cloud Build, and `k8s/deployment.yaml` applied).

```bash
# Task A (1/3): Bind GCP IAM half — allow KSA [lab-app/app-ksa] to impersonate app-gsa
gcloud iam service-accounts add-iam-policy-binding "${APP_GSA}" \
  --project="${PROJECT_ID}" \
  --role="roles/iam.workloadIdentityUser" \
  --member="serviceAccount:${PROJECT_ID}.svc.id.goog[lab-app/app-ksa]"

# Task A (2/3): Bind Kubernetes half — annotate app-ksa with the target GSA email
kubectl annotate serviceaccount app-ksa \
  --namespace=lab-app \
  "iam.gke.io/gcp-service-account=${APP_GSA}" \
  --overwrite

# Task A (3/3): Restart Pods so they fetch fresh federated credentials from GKE_METADATA
kubectl rollout restart deployment/gcs-reader -n lab-app
kubectl rollout status deployment/gcs-reader -n lab-app

# Confirm structured JSON log shows `wif_gcs_read_ok` (HTTP 200, zero JSON keys!)
kubectl logs -n lab-app -l app=gcs-reader --tail=10

# Task B: Scale Deployment to 2 replicas, configure HPA, and inspect Service/Endpoints
kubectl scale deployment/gcs-reader -n lab-app --replicas=2
kubectl autoscale deployment gcs-reader -n lab-app --cpu-percent=70 --min=2 --max=4
kubectl rollout status deployment/gcs-reader -n lab-app
kubectl get nodes,pods,svc,endpoints,hpa -n lab-app

# Run automated verification
../.venv/bin/python verify.py
```

---

## High-Yield ACE Exam Takeaways

### 1. GKE Workload Identity Federation: Classic GSA Pattern vs. Direct IAM (Section 4.2)
- **Autopilot vs. Standard:** **GKE Autopilot enables Workload Identity Federation automatically**. On **GKE Standard**, you must enable `--workload-pool=PROJECT_ID.svc.id.goog` on the cluster AND `--workload-metadata=GKE_METADATA` on node pools.
- **Classic GSA Impersonation (ACE Section 4.2 objective *"Use a Google Cloud service account with a GKE application"* — see [WrongAnswerLog.md](../../artifacts/WrongAnswerLog.md)):**
  1. Grant `roles/iam.workloadIdentityUser` on `GSA_EMAIL` to `serviceAccount:PROJECT_ID.svc.id.goog[NAMESPACE/KSA_NAME]`.
  2. Annotate `KSA_NAME` with `iam.gke.io/gcp-service-account=GSA_EMAIL`.
  *(Never pick `roles/iam.serviceAccountKeyAdmin` on the node SA, legacy `--scopes=storage-ro`, or mounting JSON keys in Kubernetes Secrets!)*
- **Newer Direct Federated Principal Pattern (also recognize on ACE):** Grant resource IAM roles directly to `principal://iam.googleapis.com/projects/PROJECT_NUMBER/locations/global/workloadIdentityPools/PROJECT_ID.svc.id.goog/subject/ns/NAMESPACE/sa/KSA_NAME` without an intermediate GSA (for APIs that support federated principals).

### 2. Artifact Registry Pulls vs. Pod API Calls (Section 3.1)
- **Who pulls the container image?** The **GKE Node Service Account** (via kubelet/`containerd`), which requires **`roles/artifactregistry.reader`** on the Artifact Registry repository. *(In orgs created after May 3, 2024, default Compute Engine SAs no longer auto-receive `roles/editor`, so `roles/artifactregistry.reader` must be granted explicitly!)*
- **Node debugging:** GKE Linux nodes use `cos_containerd`—debug containers on a node with **`crictl`**, never `docker`.

### 3. `gcloud` vs. `kubectl` & GKE Autoscaling Matrix (Sections 2.1 & 3.1)
| Scaling Mechanism | Managed By | Scales What? | Triggered By |
| --- | --- | --- | --- |
| **HPA** (Horizontal Pod Autoscaler) | `kubectl` | **Pod replica count** | Actual CPU/memory % of `requests`, or custom/external metrics. *(Requires `resources.requests`!)* |
| **VPA** (Vertical Pod Autoscaler) | `kubectl` / GKE | **Pod CPU & memory requests/limits** | Historical container usage (`Off` = recommend only; `Auto`/`Recreate` = evict & resize). *(Don't fight HPA on CPU/mem simultaneously!)* |
| **Cluster Autoscaler (CA)** | `gcloud container` | **Node count** inside existing node pools | **Unschedulable `Pending` Pod resource requests**—**NOT** actual node CPU% utilization! |
| **Node Auto-Provisioning (NAP) / ComputeClasses** | `gcloud` / K8s CRD | **Creates/deletes entire node pools** | `Pending` Pods needing machine types, GPUs, or TPUs absent from existing pools. |

- **Regional node-count trap:** In a 3-zone regional GKE Standard cluster, `--num-nodes=3` creates **9 total VMs** (3 per zone). Use `--total-min-nodes` / `--total-max-nodes` for cluster-wide autoscaler caps.
- **StatefulSet essentials:** Requires a **Headless Service (`clusterIP: None`)** for stable `pod-0`, `pod-1` DNS identities; deleting or scaling down a StatefulSet **does NOT delete its PersistentVolumeClaims (PVCs)**.
