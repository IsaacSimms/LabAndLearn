# Lab 05 — GKE Standard, `kubectl` Operations & Workload Identity Federation

> **HOURLY COST REMINDER:** Even a minimal 1-node single-zone GKE Standard cluster incurs hourly Compute Engine VM charges while running (1 zonal cluster control plane is covered by GCP's free tier). Run `terraform destroy` in **Step 5** immediately after completing this lab!

- **ACE Exam Blueprint:** Section 2.1 (*GKE setup & `kubectl`*), Section 3.1 (*Inspect nodes/Pods/Services, Artifact Registry access, node pools, HPA*), Section 4.2 (*Use a Google Cloud service account with a GKE application via Workload Identity Federation*)
- **Mode:** Break/Fix + Operate
- **Estimated Time:** 60 minutes (note: GKE cluster creation + teardown each take ~5–8 minutes)
- **Estimated Ephemeral Cost:** `~$0.25–$0.40` (1–2 `e2-medium` nodes for ~1 hour; destroy immediately when done)

---

## Architecture & Scenario

You deployed a single-zone **GKE Standard** cluster (`--workload-pool=${PROJECT_ID}.svc.id.goog`) whose node pool runs a custom least-privilege node service account (`node-sa` with `roles/artifactregistry.reader` and `--workload-metadata=GKE_METADATA`).

Inside Kubernetes namespace **`lab-app`**, Deployment `gcs-reader` runs [`app/gcs_reader/main.py`](./app/gcs_reader/main.py) as Kubernetes ServiceAccount **`app-ksa`** to read `gs://ace-lab-05-data-*/config/cluster-welcome.json`. A dedicated Google Service Account (`app-gsa`) already holds `roles/storage.objectViewer` on that bucket—**yet the Pod logs `403 Forbidden` every 15 seconds!**

```text
  GKE Standard Cluster (`ace-lab-05-gke-*` in us-central1-a)
  workload_pool = "<PROJECT_ID>.svc.id.goog"
  +----------------------------------------------------------------------+
  | Node Pool (`e2-medium`, GKE_METADATA, SA: node-sa -> AR Reader ONLY) |
  |                                                                      |
  |  Namespace: lab-app                                                  |
  |  +----------------------------------------------------------------+  |
  |  | Deployment: gcs-reader  --->  Service: gcs-reader-svc (:80)    |  |
  |  | KSA: app-ksa            <---  HPA (min=2, max=4, CPU 70%)      |  |
  |  +-------------------------------+--------------------------------+  |
  +----------------------------------|-----------------------------------+
                                     |
               GKE Metadata Server (169.254.169.254)
      [BUG: Incomplete two-way Workload Identity handshake -> 403 Forbidden!]
                                     |
                                     v
             Google Service Account (`app-gsa`)
               `roles/storage.objectViewer`
                                     |
                                     v
           Private GCS Bucket (`gs://ace-lab-05-data-*/`)
              `config/cluster-welcome.json`
```

---

## Prerequisites

Confirm `kubectl` and `gke-gcloud-auth-plugin` are installed (from [`00-setup.md`](../00-setup.md)):

```bash
kubectl version --client
gke-gcloud-auth-plugin --version

cd "$(git rev-parse --show-toplevel)/docs/labs-python"
source _shared/env.sh
cd "${LABS_DIR}/lab-05-gke-kubectl-workload-identity"
```

---

## Step 1 — Deploy the GKE Standard Cluster & Supporting Resources

```bash
cd terraform
terraform init
terraform apply
```

Export outputs into shell variables:

```bash
export CLUSTER_NAME="$(terraform output -raw cluster_name)"
export CLUSTER_ZONE="$(terraform output -raw cluster_zone)"
export AR_PREFIX="$(terraform output -raw artifact_registry_prefix)"
export BUCKET_NAME="$(terraform output -raw bucket_name)"
export APP_GSA="$(terraform output -raw app_gsa_email)"
cd ..
```

---

## Step 2 — Build Image via Cloud Build, Fetch `kubeconfig` & Deploy Manifest

```bash
# 1. Build gcs-reader remotely in Cloud Build -> Artifact Registry (zero local Docker!)
export IMAGE_URI="${AR_PREFIX}/gcs-reader:v1"
gcloud builds submit ./app/gcs_reader \
  --project="${PROJECT_ID}" \
  --tag="${IMAGE_URI}"

# 2. Fetch cluster credentials into ~/.kube/config
gcloud container clusters get-credentials "${CLUSTER_NAME}" \
  --zone="${CLUSTER_ZONE}" \
  --project="${PROJECT_ID}"

# 3. Render image + bucket into k8s/deployment.yaml and apply to the cluster
sed -e "s|__IMAGE_URI__|${IMAGE_URI}|g" \
    -e "s|__BUCKET_NAME__|${BUCKET_NAME}|g" \
    k8s/deployment.yaml | kubectl apply -f -
```

Wait ~20 seconds for the Pod to start, then inspect the **`403 Forbidden`** symptom:

```bash
kubectl get nodes,pods,sa,svc -n lab-app
kubectl logs -n lab-app -l app=gcs-reader --tail=10
kubectl describe serviceaccount app-ksa -n lab-app
```

Notice two crucial architectural facts:
1. **Image pull succeeded** even though `app-ksa` is broken—because **the node's kubelet pulls images from Artifact Registry using `node-sa`** (`roles/artifactregistry.reader`), *not* the Pod's Workload Identity!
2. **GCS read failed with `403`** because `node-sa` has **zero** GCS permissions and `app-ksa` has not yet been bound to `app-gsa`!

---

## Step 3 — Break/Fix & `kubectl` Operational Tasks

> **Constraint:** Do **NOT** create any service account JSON keys or Kubernetes `Opaque` Secrets (`verify.py` fails if any `Opaque` Secret exists in `lab-app`!).

### Task A: Complete Both Halves of the Workload Identity Federation Handshake
1. **GCP IAM Half:** Grant the federated Kubernetes ServiceAccount (`app-ksa` in namespace `lab-app`) permission **on** `${APP_GSA}` to impersonate it via Workload Identity Federation.
2. **Kubernetes Half:** Add the required GKE Workload Identity annotation onto ServiceAccount `app-ksa` in namespace `lab-app` pointing to `${APP_GSA}`.
3. Trigger a rolling restart of `deployment/gcs-reader` in namespace `lab-app` (`kubectl rollout restart`) so running Pods pick up the new metadata server identity, then tail `kubectl logs` to confirm `"event": "wif_gcs_read_ok"` (`"status_code": 200`)!

### Task B: Scale the Workload, Configure HPA & Inspect Cluster Inventory
1. Scale `deployment/gcs-reader` in namespace `lab-app` to **`2` replicas**.
2. Create a **HorizontalPodAutoscaler (HPA)** targeting `deployment/gcs-reader` in `lab-app` (`min=2`, `max=4`, target CPU `70%`).
3. Inspect the `ClusterIP` Service endpoints and HPA status (`kubectl get pods,svc,endpoints,hpa -n lab-app`).

---

## Progressive Hints (No Spoilers)

<details>
<summary>Hint 1 — Task A (GCP IAM Half): Federated member syntax & macOS `zsh` quoting</summary>

Check `gcloud iam service-accounts add-iam-policy-binding --help` and bind the predefined Workload Identity user role *on* `${APP_GSA}`. The federated member syntax for a GKE KSA is `"serviceAccount:${PROJECT_ID}.svc.id.goog[NAMESPACE/KSA_NAME]"` (here `[lab-app/app-ksa]`).
**macOS `zsh` Warning:** Always wrap `--member="..."` in **quotes** so `zsh` does not treat `[lab-app/app-ksa]` as a filename glob (`zsh: no matches found`)!
</details>

<details>
<summary>Hint 2 — Task A (Kubernetes Half): KSA annotation key & Pod token refresh</summary>

Check `kubectl annotate --help` on `serviceaccount app-ksa` in namespace `lab-app`: GKE's Metadata Server looks for the annotation key `iam.gke.io/gcp-service-account` set to `${APP_GSA}`. Afterwards, check `kubectl rollout restart --help` on `deployment/gcs-reader` so existing Pods refresh their cached credentials immediately.
</details>

<details>
<summary>Hint 3 — Task B: `kubectl` vs. `gcloud` boundary for Pod scaling & HPA</summary>

Remember the ACE boundary: `gcloud container` manages **clusters and node pools**, whereas **`kubectl`** manages **Deployments, Services, and HPAs**. Check `kubectl scale --help` and `kubectl autoscale --help` (`--cpu-percent`, `--min`, `--max`). Note that percentage CPU HPA requires `resources.requests.cpu` on the Pod spec (already configured in `k8s/deployment.yaml`!).
</details>

---

## Step 4 — Automated Verification & Evidence Receipt

```bash
../.venv/bin/python verify.py
```

### Optional Console Screenshot Checklist
1. `evidence/01-gke-workload-identity-cluster.png` — **Kubernetes Engine → Clusters → `ace-lab-05-gke-*` → Security** showing Workload Identity enabled (`<PROJECT_ID>.svc.id.goog`).
2. `evidence/02-gke-workloads-and-hpa.png` — **Kubernetes Engine → Workloads → `gcs-reader`** showing `2/2` ready Pods, attached HPA, and healthy `200` logs.

---

## Step 5 — Cost-Safe Teardown & Orphan Audit (DO NOT SKIP!)

> **COST WARNING:** Tear down the GKE Standard cluster right now so `e2-medium` worker nodes do not bill overnight!

```bash
cd terraform
terraform destroy
cd ..

../.venv/bin/python verify.py --destroy-check
../.venv/bin/python ../_shared/audit_orphans.py
```

Review **[`SOLUTION.md`](./SOLUTION.md)** for exact commands and **ACE Exam Takeaways** on GKE Autopilot vs. Standard, Direct Federated `principal://` IAM vs. GSA Impersonation, Cluster Autoscaler vs. HPA vs. VPA, and StatefulSets.
