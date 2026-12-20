---
question: "For Google Cloud ACE Sections 2.1 and 3.1 (GKE, Cloud Run, Cloud Run functions, and Event-Driven Serverless), how do GKE cluster modes/operations, Kubernetes workloads/autoscaling, Cloud Run traffic & scaling, and Pub/Sub/Cloud Storage/Eventarc triggers work, including the exact gcloud vs. kubectl boundary?"
researched: 2026-12-19
confidence: confident
versions:
  - ACE Exam Guide (repo copy): ACE-Exam-Guide.md
  - GKE Documentation (cloud.google.com): current (covers GKE 1.29–1.37; Autopilot bursting 1.30.2+, node pool auto-creation via ComputeClass 1.33.3+)
  - Cloud Run & Cloud Run functions Docs (cloud.google.com): post-August 2024 convergence (Cloud Run Admin API / Cloud Functions v2 API)
  - Kubernetes Upstream Docs (kubernetes.io): StatefulSet (v1.25+), Gateway API v1 (HTTPRoute)
  - Pub/Sub, Cloud Storage, Eventarc Docs (cloud.google.com): current (Eventarc Standard & Advanced)
---

# For Google Cloud ACE Sections 2.1 and 3.1 (GKE, Cloud Run, Cloud Run functions, and Event-Driven Serverless), how do GKE cluster modes/operations, Kubernetes workloads/autoscaling, Cloud Run traffic & scaling, and Pub/Sub/Cloud Storage/Eventarc triggers work, including the exact gcloud vs. kubectl boundary?

## Answer

- **CLI boundary (`gcloud` vs. `kubectl`):** On GCP, **`gcloud` manages Google Cloud infrastructure** (creating and sizing GKE clusters and node pools, fetching credentials, deploying Cloud Run services and functions, and configuring Pub/Sub, Cloud Storage, and Eventarc). **`kubectl` manages in-cluster Kubernetes objects** (Pods, Deployments, StatefulSets, Services, Horizontal and Vertical Pod Autoscalers, and Gateway `HTTPRoute`s) after authenticating via `gcloud container clusters get-credentials` and `gke-gcloud-auth-plugin`.
- **Serverless compute:** **Cloud Functions (2nd gen) converged onto Cloud Run as "Cloud Run functions"**, meaning functions run as Cloud Run container services with immutable revisions, concurrency up to 1,000, and percentage traffic splitting.
- **Event-driven pipelines:** Pipelines connect **Cloud Storage**, **Pub/Sub** (pull subscriptions for high-throughput or private GKE consumers, push subscriptions for HTTPS and Cloud Run webhooks, and export subscriptions directly to BigQuery or Cloud Storage), and **Eventarc** (managed CloudEvents routing over Pub/Sub transport).

---

## Findings

### 1. GKE Cluster Modes, Topologies, Private Access, and the `gcloud` vs. `kubectl` Boundary

#### Autopilot vs. Standard & Regional vs. Zonal

| Dimension | GKE Autopilot (Recommended default) | GKE Standard |
| --- | --- | --- |
| **Management & Billing** | Google manages nodes, upgrades, repairs, and bin-packing; billed on **Pod resource requests** (vCPU, memory, storage) — [T2] [GKE Autopilot overview](https://docs.cloud.google.com/kubernetes-engine/docs/concepts/autopilot-overview) | You manage node pools, machine types, OS images, and scaling; billed on underlying Compute Engine VMs — [T2] [GKE configuration overview](https://docs.cloud.google.com/kubernetes-engine/docs/concepts/configuration-overview) |
| **Availability** | **Always regional** (replicated control plane across zones) — [T2] [GKE configuration overview](https://docs.cloud.google.com/kubernetes-engine/docs/concepts/configuration-overview) | **Regional** (high-availability control plane and multi-zone nodes) or **Zonal** (single control plane/zone; dev/test) — [T2] [GKE configuration overview](https://docs.cloud.google.com/kubernetes-engine/docs/concepts/configuration-overview) |
| **Networking** | **VPC-native only** (alias IP ranges); hardened defaults — [T2] [GKE configuration overview](https://docs.cloud.google.com/kubernetes-engine/docs/concepts/configuration-overview) | **VPC-native** (default) or Routes-based — [T2] [GKE configuration overview](https://docs.cloud.google.com/kubernetes-engine/docs/concepts/configuration-overview) |
| **Release Channel** | Enrolled in Rapid, Regular, or Stable automatically — [T2] [GKE Autopilot overview](https://docs.cloud.google.com/kubernetes-engine/docs/concepts/autopilot-overview) | Any channel or static version — [T2] [GKE configuration overview](https://docs.cloud.google.com/kubernetes-engine/docs/concepts/configuration-overview) |
| **Hybrid option** | Dedicated Autopilot cluster, *or* run Autopilot workloads inside a Standard cluster via **Autopilot ComputeClasses** — [T2] [GKE Autopilot overview](https://docs.cloud.google.com/kubernetes-engine/docs/concepts/autopilot-overview) | Manual Standard node pools + optional ComputeClasses — [T2] [GKE node pools](https://docs.cloud.google.com/kubernetes-engine/docs/how-to/node-pools) |

- **Immutable choices:** Availability type (regional vs. zonal), cluster mode, and VPC-native vs. routes-based networking **cannot be changed after cluster creation** — you must create a new cluster and migrate — [T2] [GKE configuration overview](https://docs.cloud.google.com/kubernetes-engine/docs/concepts/configuration-overview).

#### Private Clusters & Network Isolation

- **Private nodes** (`--enable-private-nodes`): Worker nodes have internal IPs only (no external IPs). Private Google Access is enabled automatically unless using Shared VPC; add **Cloud NAT** if private nodes need outbound internet access — [T2] [Customize GKE network isolation](https://docs.cloud.google.com/kubernetes-engine/docs/how-to/latest/network-isolation).
- **Control plane access:** GKE exposes two endpoint types — [T2] [About GKE network isolation](https://docs.cloud.google.com/kubernetes-engine/docs/concepts/network-isolation), [T2] [Customize GKE network isolation](https://docs.cloud.google.com/kubernetes-engine/docs/how-to/latest/network-isolation):
  - **DNS-based endpoint (recommended):** An immutable fully qualified domain name (FQDN) governed by IAM and VPC Service Controls, removing the need for bastion hosts.
  - **IP-based endpoints:** Public or private IPs restricted with `--enable-master-authorized-networks` (up to 100 CIDRs on GKE 1.29+).
- **VPC-native IP layout:** Node IPs come from the subnet's **primary** IP range; Pod IPs and Service IPs come from **two secondary** IP ranges on that same subnet — [T2] [Customize GKE network isolation](https://docs.cloud.google.com/kubernetes-engine/docs/how-to/latest/network-isolation).

```bash
# Create an Autopilot cluster with private nodes and authorized networks
gcloud container clusters create-auto my-autopilot \
  --location=us-central1 \
  --enable-private-nodes \
  --enable-master-authorized-networks \
  --master-authorized-networks=203.0.113.0/24

# Install kubectl + required GKE auth plugin (required since Kubernetes 1.26)
gcloud components install kubectl gke-gcloud-auth-plugin

# Fetch cluster credentials into ~/.kube/config (use --internal-ip from a VPC bastion)
gcloud container clusters get-credentials my-autopilot --location=us-central1
gcloud container clusters get-credentials my-private-cluster --location=us-central1 --internal-ip
```
— [T2] [Install kubectl and configure cluster access](https://docs.cloud.google.com/kubernetes-engine/docs/how-to/cluster-access-for-kubectl), [T2] [Customize GKE network isolation](https://docs.cloud.google.com/kubernetes-engine/docs/how-to/latest/network-isolation).

#### The `gcloud` vs. `kubectl` Boundary

| Tool | Owns | Typical ACE Tasks |
| --- | --- | --- |
| **`gcloud container ...`** | **GCP control plane & infrastructure outside and beneath Kubernetes** | Create/delete/upgrade clusters, manage Standard node pools, toggle Cluster Autoscaler or Node Auto-Provisioning (NAP), configure authorized networks, fetch kubeconfig (`get-credentials`) — [T2] [GKE node pools](https://docs.cloud.google.com/kubernetes-engine/docs/how-to/node-pools), [T2] [Configure cluster access](https://docs.cloud.google.com/kubernetes-engine/docs/how-to/cluster-access-for-kubectl) |
| **`kubectl ...`** | **Kubernetes API objects inside the cluster** | Inspect nodes, Pods, and Services (`get`/`describe`/`logs`), apply manifests (`apply -f`), manage Deployments, StatefulSets, Services, Ingress, and Gateway `HTTPRoute`s, configure Horizontal/Vertical Pod Autoscalers (HPA/VPA), run `rollout undo` — [T2] [Configure cluster access](https://docs.cloud.google.com/kubernetes-engine/docs/how-to/cluster-access-for-kubectl), [T1] [Kubernetes StatefulSets](https://kubernetes.io/docs/concepts/workloads/controllers/statefulset/) |

> **Exam traps (Section 1):**
> - Forgetting `gke-gcloud-auth-plugin` breaks `kubectl` against GKE clusters (required since Kubernetes 1.26) — [T2] [Configure cluster access](https://docs.cloud.google.com/kubernetes-engine/docs/how-to/cluster-access-for-kubectl).
> - Expanding a VPC subnet's primary IP range for a cluster with authorized networks **requires adding the expanded CIDR to authorized networks**, or new nodes fail to register with the control plane — [T2] [Customize GKE network isolation](https://docs.cloud.google.com/kubernetes-engine/docs/how-to/latest/network-isolation).
> - Never pick `kubectl` to resize a GKE node pool or create a cluster; never pick `gcloud` to create a Deployment, Service, or HPA.

---

### 2. GKE Operations: Artifact Registry, Node Pools, Workloads, and Autoscaling

#### Granting GKE Access to Artifact Registry

- **Node identity pulls images:** GKE nodes pull images using the **node's IAM service account (SA)** (defaults to the Compute Engine default SA, though a **custom least-privilege SA** is best practice). At minimum, node SAs need `roles/container.defaultNodeServiceAccount` for GKE system tasks plus **`roles/artifactregistry.reader`** to pull private images — [T2] [Integrating Artifact Registry with GKE](https://docs.cloud.google.com/artifact-registry/docs/integrate-gke), [T2] [GKE node pools](https://docs.cloud.google.com/kubernetes-engine/docs/how-to/node-pools).
- **Post–May 3, 2024 org policy:** Organizations created after May 3, 2024 enforce `iam.automaticIamGrantsForDefaultServiceAccounts`, so the Compute Engine default SA no longer gets `roles/editor` automatically — you **must explicitly grant `roles/artifactregistry.reader`** — [T2] [Integrating Artifact Registry with GKE](https://docs.cloud.google.com/artifact-registry/docs/integrate-gke).
- **Cross-project pulls:** Grant `roles/artifactregistry.reader` on the Artifact Registry repository (or its project) to the GKE cluster's **node service account** — [T2] [Integrating Artifact Registry with GKE](https://docs.cloud.google.com/artifact-registry/docs/integrate-gke).
- **Access scopes:** Default node access scopes include read-only storage, and **access scopes cannot be changed on existing nodes** (you must create a new node pool) — [T2] [Integrating Artifact Registry with GKE](https://docs.cloud.google.com/artifact-registry/docs/integrate-gke).
- **Container runtime debugging:** Linux nodes run `cos_containerd`, so node-level troubleshooting uses **`crictl`**, not `docker` — [T2] [Integrating Artifact Registry with GKE](https://docs.cloud.google.com/artifact-registry/docs/integrate-gke).
- **Pod-to-GCP API auth (Section 4.2 tie-in):** Use **Workload Identity Federation for GKE** (binding a Kubernetes ServiceAccount to a Google IAM ServiceAccount) for application Pods calling GCP APIs; image pulls themselves are performed by the node kubelet using the node SA — [T2] [GKE configuration overview](https://docs.cloud.google.com/kubernetes-engine/docs/concepts/configuration-overview), [T2] [Integrating Artifact Registry with GKE](https://docs.cloud.google.com/artifact-registry/docs/integrate-gke).

```bash
# Grant least-privilege Artifact Registry read access to a custom GKE node SA
gcloud artifacts repositories add-iam-policy-binding my-repo \
  --location=us-central1 \
  --member="serviceAccount:gke-node-sa@PROJECT_ID.iam.gserviceaccount.com" \
  --role="roles/artifactregistry.reader"
```

#### Node Pools, Cluster Autoscaler (CA), and Node Auto-Provisioning (NAP)

- **Node pool management (Standard only):** Add, update, resize, upgrade, and delete pools with `gcloud container node-pools`. Use `--service-account` for a custom least-privilege SA — [T2] [GKE node pools](https://docs.cloud.google.com/kubernetes-engine/docs/how-to/node-pools).
- **Cluster Autoscaler (CA):** Scales existing node pools by adding or removing VMs in the underlying Managed Instance Group (MIG). Crucially, CA scales based on **Pod resource requests (unschedulable Pending Pods), NOT actual CPU or memory utilization** — [T2] [About GKE cluster autoscaling](https://docs.cloud.google.com/kubernetes-engine/docs/concepts/cluster-autoscaler).
- **Node Auto-Provisioning (NAP) & ComputeClasses:** Goes beyond CA in Standard clusters by **automatically creating and deleting entire node pools** to match the machine family, GPUs/TPUs, or architecture requested by Pending Pods. In GKE 1.33.3+, a workload-level `ComputeClass` (`nodePoolAutoCreation.enabled: true`) can trigger pool auto-creation even without cluster-level NAP enabled — [T2] [Configure node pool auto-creation](https://docs.cloud.google.com/kubernetes-engine/docs/how-to/node-auto-provisioning).

```bash
# Add a node pool with Cluster Autoscaler enabled (per-zone limits vs. total limits)
gcloud container node-pools create highmem-pool \
  --cluster=my-std-cluster --location=us-central1 \
  --machine-type=e2-highmem-4 \
  --service-account=gke-node-sa@PROJECT_ID.iam.gserviceaccount.com \
  --enable-autoscaling --min-nodes=1 --max-nodes=5

# Edit an existing node pool's autoscaling using total pool bounds (GKE 1.24+)
gcloud container node-pools update highmem-pool \
  --cluster=my-std-cluster --location=us-central1 \
  --enable-autoscaling --total-min-nodes=3 --total-max-nodes=15

# Delete a node pool (cordons/drains nodes)
gcloud container node-pools delete highmem-pool \
  --cluster=my-std-cluster --location=us-central1
```
— [T2] [GKE node pools](https://docs.cloud.google.com/kubernetes-engine/docs/how-to/node-pools), [T2] [Autoscaling a cluster](https://docs.cloud.google.com/kubernetes-engine/docs/how-to/cluster-autoscaler).

#### Core Kubernetes Workloads & Objects

| Object | Purpose | Key Exam Facts |
| --- | --- | --- |
| **Pod** | Smallest deployable unit (1+ shared-network containers) | Ephemeral; inspect with `kubectl get/describe/logs` — [T2] [Configure cluster access](https://docs.cloud.google.com/kubernetes-engine/docs/how-to/cluster-access-for-kubectl) |
| **Deployment** | Declarative stateless replicas + rolling updates/rollbacks | Interchangeable Pods; scale/update via `kubectl scale` / `kubectl rollout undo` — [T1] [Kubernetes StatefulSets](https://kubernetes.io/docs/concepts/workloads/controllers/statefulset/) |
| **StatefulSet** | Stateful workloads needing sticky identity & storage | Stable unique DNS (`web-0`, `web-1`), ordered deploy/scale, per-Pod `volumeClaimTemplates`. **Requires a Headless Service (`clusterIP: None`)**. Deleting or scaling down a StatefulSet **does NOT delete its PersistentVolumeClaims (PVCs)** (data safety) — [T1] [Kubernetes StatefulSets](https://kubernetes.io/docs/concepts/workloads/controllers/statefulset/) |
| **Service** | Stable virtual IP/DNS fronting Pods via label selectors | `ClusterIP` (internal), `NodePort`, `LoadBalancer` (provisions a GCP Load Balancer), or Headless (`clusterIP: None`) — [T1] [Kubernetes StatefulSets](https://kubernetes.io/docs/concepts/workloads/controllers/statefulset/) |

```bash
# Inspect inventory & operate workloads
kubectl get nodes,pods,svc,deployments,statefulsets -A
kubectl describe pod POD_NAME
kubectl apply -f manifest.yaml
kubectl autoscale deployment web --cpu-percent=70 --min=2 --max=10
kubectl rollout status deployment/web && kubectl rollout undo deployment/web
```

#### HPA vs. VPA vs. Autopilot Pod Resource Requests/Limits

- **HPA (Horizontal Pod Autoscaler):** Scales **Pod replica count** based on actual CPU or memory utilization (% of requests), custom metrics, or external metrics (e.g., Pub/Sub queue depth). Percentage targets **require resource `requests`**, HPA cannot scale DaemonSets, and it never scales *down* if a configured metric is unavailable. Always target the **Deployment**, not its underlying ReplicaSet — [T2] [Horizontal Pod autoscaling](https://docs.cloud.google.com/kubernetes-engine/docs/concepts/horizontalpodautoscaler).
- **VPA (Vertical Pod Autoscaler):** Adjusts **container CPU and memory requests and limits** based on historical usage (enabled by default in Autopilot; control-plane managed in GKE) — [T2] [Vertical Pod autoscaling](https://docs.cloud.google.com/kubernetes-engine/docs/concepts/verticalpodautoscaler):
  - `Auto` / `Recreate`: Evicts and recreates Pods to resize (pair with a PodDisruptionBudget).
  - `Initial`: Sets requests and limits on Pod creation only.
  - `Off`: Generates recommendations only without applying changes.
  - `InPlaceOrRecreate` (Preview, GKE 1.34+).
- **Autopilot Pod requests & limits:**
  - If omitted, Autopilot injects defaults (e.g., **0.5 vCPU / 2 GiB memory** for general-purpose, Balanced, and Scale-Out ComputeClasses; **1 GiB ephemeral storage**; DaemonSet containers default to 50 mCPU / 100 MiB) — [T2] [Resource requests in Autopilot](https://docs.cloud.google.com/kubernetes-engine/docs/concepts/autopilot-resource-requests).
  - Requests **below minimum** are automatically raised into range; requests **above maximum** are **rejected** — [T2] [Resource requests in Autopilot](https://docs.cloud.google.com/kubernetes-engine/docs/concepts/autopilot-resource-requests).
  - **Limits & Bursting:** Historically, Autopilot forced `limits == requests` (`Guaranteed` Quality of Service [QoS]). Since **GKE 1.30.2-gke.1394000+**, Autopilot supports **Pod bursting** (`limits > requests` or limits unset, producing `Burstable` QoS), letting Pods use unused node capacity while still billing on requests (at higher eviction priority under pressure) — [T2] [Configure Pod bursting in GKE](https://docs.cloud.google.com/kubernetes-engine/docs/how-to/pod-bursting-gke).

> **Exam traps (Section 2):**
> - **Per-zone multiplier:** In a 3-zone regional cluster, `--num-nodes=3 --min-nodes=1 --max-nodes=5` means **9 initial nodes (min 3, max 15 total)**. Use `--total-min-nodes` / `--total-max-nodes` for cluster-wide pool bounds (mutually exclusive with `--min-nodes`/`--max-nodes`) — [T2] [Autoscaling a cluster](https://docs.cloud.google.com/kubernetes-engine/docs/how-to/cluster-autoscaler).
> - **Never enable Compute Engine MIG autoscaling** on GKE node pools — it conflicts with GKE Cluster Autoscaler — [T2] [About GKE cluster autoscaling](https://docs.cloud.google.com/kubernetes-engine/docs/concepts/cluster-autoscaler).
> - **Do not combine standard HPA and VPA on CPU or memory simultaneously** — they fight each other. Either pair VPA with HPA on *custom/external metrics*, use VPA `Off` mode, or use **Multidimensional Pod Autoscaling** (horizontal CPU + vertical memory) — [T2] [Horizontal Pod autoscaling](https://docs.cloud.google.com/kubernetes-engine/docs/concepts/horizontalpodautoscaler).

---

### 3. Cloud Run, Cloud Run Functions, Scaling, and Traffic Splitting

#### Cloud Run Functions (2nd Gen Convergence)

Since **August 2024**, "Cloud Functions (2nd gen)" is **Cloud Run functions**: functions are built into containers and deployed directly as **Cloud Run services** — [T2] [Compare Cloud Run functions](https://docs.cloud.google.com/run/docs/functions/comparison).

| Feature | Cloud Run functions (formerly 2nd gen) | Cloud Run functions (1st gen) |
| --- | --- | --- |
| **Underlying runtime** | **Cloud Run service** (`*.run.app`) — [T2] [Compare Cloud Run functions](https://docs.cloud.google.com/run/docs/functions/comparison) | Legacy Google internal (`*.cloudfunctions.net`) — [T2] [Compare Cloud Run functions](https://docs.cloud.google.com/run/docs/functions/comparison) |
| **CLI / API** | `gcloud run deploy --source .` (Cloud Run Admin API, recommended) or `gcloud functions deploy --gen2` (v2 API) — [T2] [Compare Cloud Run functions](https://docs.cloud.google.com/run/docs/functions/comparison) | `gcloud functions deploy --no-gen2` — [T2] [Compare Cloud Run functions](https://docs.cloud.google.com/run/docs/functions/comparison) |
| **Concurrency** | Up to **1,000** concurrent requests/instance — [T2] [Compare Cloud Run functions](https://docs.cloud.google.com/run/docs/functions/comparison) | **1** request/instance — [T2] [Compare Cloud Run functions](https://docs.cloud.google.com/run/docs/functions/comparison) |
| **Max timeout** | **60 min** (HTTP) / **9 min** (event-driven v2 API) — [T2] [Compare Cloud Run functions](https://docs.cloud.google.com/run/docs/functions/comparison) | **9 min** — [T2] [Compare Cloud Run functions](https://docs.cloud.google.com/run/docs/functions/comparison) |
| **Instance size** | Up to 16 GiB RAM / 4 vCPU (functions) — [T2] [Compare Cloud Run functions](https://docs.cloud.google.com/run/docs/functions/comparison) | Up to 8 GB RAM / 2 vCPU — [T2] [Compare Cloud Run functions](https://docs.cloud.google.com/run/docs/functions/comparison) |
| **Traffic splitting** | **Supported** (immutable Cloud Run revisions) — [T2] [Compare Cloud Run functions](https://docs.cloud.google.com/run/docs/functions/comparison) | **Not supported** — [T2] [Compare Cloud Run functions](https://docs.cloud.google.com/run/docs/functions/comparison) |
| **Image registry** | **Artifact Registry only** — [T2] [Compare Cloud Run functions](https://docs.cloud.google.com/run/docs/functions/comparison) | Artifact Registry or deprecated Container Registry — [T2] [Compare Cloud Run functions](https://docs.cloud.google.com/run/docs/functions/comparison) |

- **API compatibility note:** Functions created with the **Cloud Functions v2 API** can be managed by *both* APIs, whereas functions created directly with the **Cloud Run Admin API** (`gcloud run deploy`) cannot be modified with the Cloud Functions API — [T2] [Compare Cloud Run functions](https://docs.cloud.google.com/run/docs/functions/comparison).

#### Revisions, Scaling Controls, and Concurrency

- **Immutable revisions:** Every code or configuration change (including `--concurrency` or environment variables) creates a new immutable revision — [T2] [Configure concurrency](https://docs.cloud.google.com/run/docs/configuring/concurrency).
- **Autoscaling drivers:** Cloud Run scales horizontally on **CPU utilization** and **request concurrency**, targeting **60%** for both by default (default max concurrency is **80** per instance; max **1,000**). **Cloud Run does NOT autoscale on memory utilization** — [T2] [About instance autoscaling in Cloud Run](https://docs.cloud.google.com/run/docs/about-instance-autoscaling), [T2] [Configure concurrency](https://docs.cloud.google.com/run/docs/configuring/concurrency).
- **`--min-instances`:** Default `0` (scale to zero). Set `>= 1` to eliminate cold starts or when running background CPU work outside request handling (incurs idle charges) — [T2] [About instance autoscaling in Cloud Run](https://docs.cloud.google.com/run/docs/about-instance-autoscaling).
- **`--max-instances`:** Caps scale-out to control spend and protect downstream databases/quotas — [T2] [What is Cloud Run](https://docs.cloud.google.com/run/docs/overview/what-is-cloud-run).

```bash
# Deploy a container or source-based Cloud Run service with scaling controls
gcloud run deploy my-api \
  --image=us-docker.pkg.dev/PROJECT_ID/my-repo/my-api:v2 \
  --region=us-central1 \
  --min-instances=1 --max-instances=20 --concurrency=80 \
  --no-traffic --tag=canary

# Gradual canary split (90% old, 10% new)
gcloud run services update-traffic my-api \
  --region=us-central1 \
  --to-revisions=my-api-00001-abc=90,my-api-00002-def=10

# Instant rollback to a known-good revision
gcloud run services update-traffic my-api \
  --region=us-central1 \
  --to-revisions=my-api-00001-abc=100

# Resume automatic 100% routing to future deployments
gcloud run services update-traffic my-api --region=us-central1 --to-latest
```
— [T2] [Rollbacks, gradual rollouts, and traffic migration](https://docs.cloud.google.com/run/docs/rollouts-rollbacks-traffic-migration), [T2] [Configure concurrency](https://docs.cloud.google.com/run/docs/configuring/concurrency).

#### Traffic Splitting Across Cloud Run, Cloud Run Functions, and GKE

| Platform | How Traffic Splitting Works | Key Caveat |
| --- | --- | --- |
| **Cloud Run & Cloud Run functions (2nd gen)** | Built-in `gcloud run services update-traffic --to-revisions=REV1=90,REV2=10` (in-flight requests drain cleanly) — [T2] [Cloud Run traffic migration](https://docs.cloud.google.com/run/docs/rollouts-rollbacks-traffic-migration) | **Sticky split:** Once pinned/split, future deployments keep the old split until you run `--to-latest`! Rollbacks do **not** re-run deployment health checks — [T2] [Cloud Run traffic migration](https://docs.cloud.google.com/run/docs/rollouts-rollbacks-traffic-migration) |
| **Cloud Run functions (1st gen)** | **Not supported** — [T2] [Compare Cloud Run functions](https://docs.cloud.google.com/run/docs/functions/comparison) | Must upgrade to Cloud Run functions for canary/blue-green splits |
| **GKE — Gateway API (recommended)** | `HTTPRoute` with `spec.rules[].backendRefs[].weight` (proportional weights across two Kubernetes `Service`s, e.g., `weight: 90` / `weight: 10`) — [T1] [Gateway API HTTP traffic splitting](https://gateway-api.sigs.k8s.io/guides/user-guides/traffic-splitting/), [T2] [GKE GatewayClass capabilities](https://docs.cloud.google.com/kubernetes-engine/docs/how-to/gatewayclass-capabilities) | Requires a VPC-native cluster and the `HttpLoadBalancing` add-on, plus a proxy-only subnet for regional or cross-regional Gateways (always enabled on Autopilot). Does **not** infer health checks from Pod readiness probes (`HealthCheckPolicy` is required if the endpoint does not return `200` on `GET /`) — [T2] [Deploying Gateways](https://docs.cloud.google.com/kubernetes-engine/docs/how-to/deploying-gateways) |
| **GKE — Ingress** | Basic Layer 7 (L7) host/path routing; no native weighted traffic splitting in the standard Ingress spec (requires a service mesh or replica-ratio hacks; use Gateway API instead) — [T2] [Deploying Gateways](https://docs.cloud.google.com/kubernetes-engine/docs/how-to/deploying-gateways) | Uses `BackendConfig`/`FrontendConfig` (not valid on Gateway, which uses `Policy` CustomResourceDefinitions [CRDs]) — [T2] [Deploying Gateways](https://docs.cloud.google.com/kubernetes-engine/docs/how-to/deploying-gateways) |

---

### 4. Event-Driven Patterns: Pub/Sub, Cloud Storage Notifications, and Eventarc

#### Pub/Sub Subscription Types (Pull vs. Push vs. Export)

| Type | Delivery Model | Best Fit on ACE |
| --- | --- | --- |
| **Pull** | Subscriber pulls & acks messages; client controls flow and can extend ack deadlines arbitrarily — [T2] [Choose a Pub/Sub subscription type](https://docs.cloud.google.com/pubsub/docs/subscriber) | **High throughput (GBs/s)**, batching, long processing times, or **private GKE/Compute Engine workloads** with no public HTTPS endpoint — [T2] [Choose a Pub/Sub subscription type](https://docs.cloud.google.com/pubsub/docs/subscriber) |
| **Push** | Pub/Sub sends an `HTTP POST` with 1 message per request to a public HTTPS endpoint (non-self-signed cert); Pub/Sub manages flow control — [T2] [Choose a Pub/Sub subscription type](https://docs.cloud.google.com/pubsub/docs/subscriber) | **Cloud Run / Cloud Run functions / App Engine** webhooks or fan-in from multiple topics to one HTTP handler — [T2] [Choose a Pub/Sub subscription type](https://docs.cloud.google.com/pubsub/docs/subscriber) |
| **Export** | Pub/Sub writes directly to **BigQuery**, **Cloud Storage**, or **Bigtable (Preview)** — [T2] [Choose a Pub/Sub subscription type](https://docs.cloud.google.com/pubsub/docs/subscriber) | Direct ingestion without Dataflow when no stream transformation is needed (lower cost/ops) — [T2] [Choose a Pub/Sub subscription type](https://docs.cloud.google.com/pubsub/docs/subscriber) |

```bash
# Create topic + Pull subscription (e.g., for private GKE consumer)
gcloud pubsub topics create orders
gcloud pubsub subscriptions create orders-gke-pull --topic=orders

# Create Push subscription (e.g., to Cloud Run webhook)
gcloud pubsub subscriptions create orders-run-push \
  --topic=orders \
  --push-endpoint=https://my-api-xyz.a.run.app/pubsub
```
— [T2] [Create a push subscription](https://docs.cloud.google.com/pubsub/docs/create-push-subscription).

#### Cloud Storage Pub/Sub Notifications

- Sends object-change messages (`OBJECT_FINALIZE`, `OBJECT_METADATA_UPDATE`, `OBJECT_DELETE`, `OBJECT_ARCHIVE`, `OBJECT_INITIALIZE`) directly to a Pub/Sub topic in any project — [T2] [Pub/Sub notifications for Cloud Storage](https://docs.cloud.google.com/storage/docs/pubsub-notifications).
- **Limits:** Up to **100** notification configs per bucket total (max **10** for Eventarc, max **10** per specific event type) — [T2] [Pub/Sub notifications for Cloud Storage](https://docs.cloud.google.com/storage/docs/pubsub-notifications).
- **Console limitation (Exam trap!):** You **cannot** create or manage Cloud Storage Pub/Sub notifications in the Google Cloud console — you must use `gcloud storage` or client libraries — [T2] [Configure Pub/Sub notifications](https://docs.cloud.google.com/storage/docs/reporting-changes).

```bash
gcloud storage buckets notifications create gs://my-bucket \
  --topic=my-topic \
  --event-types=OBJECT_FINALIZE
```
— [T2] [Configure Pub/Sub notifications](https://docs.cloud.google.com/storage/docs/reporting-changes).

#### Eventarc Triggers (Standard vs. Advanced)

- **What Eventarc does:** Managed serverless event router delivering standardized **CloudEvents** over HTTP from Google Cloud sources (direct sources like Cloud Storage/Pub/Sub, or **Cloud Audit Logs** for 90+ GCP services) to destinations like **Cloud Run**, **GKE**, or **Workflows** — [T2] [Eventarc overview](https://docs.cloud.google.com/eventarc/docs/overview), [T2] [Receive direct Cloud Storage events with Eventarc](https://docs.cloud.google.com/eventarc/standard/docs/run/create-trigger-storage-gcloud).
- **Standard vs. Advanced:**
  - **Eventarc Standard:** Provider-to-destination triggers (filter on event type + attributes), 512 KB max event size, supports Pub/Sub dead-letter topics, **no cross-project delivery** — [T2] [Eventarc overview](https://docs.cloud.google.com/eventarc/docs/overview).
  - **Eventarc Advanced:** Central **Bus** + enrollments (many-to-many routing), **cross-project delivery**, Common Expression Language (CEL) transformations, 1 MB max event size — [T2] [Eventarc overview](https://docs.cloud.google.com/eventarc/docs/overview).
- **Choosing between Cloud Storage → Pub/Sub vs. Eventarc** — [T2] [Pub/Sub notifications for Cloud Storage](https://docs.cloud.google.com/storage/docs/pubsub-notifications), [T2] [Eventarc overview](https://docs.cloud.google.com/eventarc/docs/overview):
  - **Use Eventarc** when you want standardized CloudEvents, Audit Log triggers, or direct Cloud Run/GKE routing without manually wiring Pub/Sub subscriptions.
  - **Use Cloud Storage → Pub/Sub directly** when you need raw Pub/Sub messages, Pull consumers in private GKE, Export subscriptions to BigQuery/Cloud Storage, or cross-project delivery without Eventarc Advanced.

```bash
# Route direct Cloud Storage finalize events to Cloud Run via Eventarc Standard
gcloud eventarc triggers create storage-events-trigger \
  --location=us-central1 \
  --destination-run-service=helloworld-events \
  --destination-run-region=us-central1 \
  --event-filters="type=google.cloud.storage.object.v1.finalized" \
  --event-filters="bucket=my-bucket" \
  --service-account=my-trigger-sa@PROJECT_ID.iam.gserviceaccount.com
```
— [T2] [Receive direct Cloud Storage events with Eventarc](https://docs.cloud.google.com/eventarc/standard/docs/run/create-trigger-storage-gcloud).

> **Exam traps (Section 4):**
> - **Cloud Run is private by default:** Authenticated Cloud Run targets require granting `roles/run.invoker` to the Eventarc/Pub/Sub push service account (don't blindly allow `--allow-unauthenticated` in org-policy-restricted projects) — [T2] [Receive direct Cloud Storage events with Eventarc](https://docs.cloud.google.com/eventarc/standard/docs/run/create-trigger-storage-gcloud).
> - **Eventarc Standard is single-project** for Google source delivery; cross-project routing requires Eventarc Advanced or Cloud Storage → Pub/Sub → subscriber — [T2] [Eventarc overview](https://docs.cloud.google.com/eventarc/docs/overview).
> - **No in-order first-in, first-out (FIFO) guarantee** in Eventarc; design consumers to be idempotent — [T2] [Eventarc overview](https://docs.cloud.google.com/eventarc/docs/overview).

---

## Recommendation

For ACE exam scenario questions, use this decision ladder (trading operational control against management overhead):

1. **Compute choice:** Pick **Cloud Run** (or **Cloud Run functions** for single-purpose, source-deployed event handlers) when workloads are stateless HTTP or event-driven and scale-to-zero or rapid revision rollouts matter. Pick **GKE Autopilot** for Kubernetes workloads unless the prompt explicitly requires custom node OS/kernel tuning, custom node pools, or zonal cost savings (**GKE Standard**).
2. **Traffic splitting:** Use built-in `gcloud run services update-traffic` on Cloud Run / 2nd-gen functions, and **GKE Gateway API (`HTTPRoute` weights)** — not legacy Ingress — on GKE.
3. **Event wiring:** Default to **Eventarc** for standardized CloudEvents triggers to Cloud Run/GKE (especially for Audit Log events), **Pub/Sub Pull** for high-throughput or private-cluster GKE consumers, and **Pub/Sub Export** when landing raw events directly in BigQuery or Cloud Storage without transformation.

---

## Ruled out

- **Legacy/deprecated options eliminated:**
  - *Container Registry (`gcr.io`)* — deprecated; Cloud Run functions (2nd gen) require **Artifact Registry** (`LOCATION-docker.pkg.dev/...`) — [T2] [Compare Cloud Run functions](https://docs.cloud.google.com/run/docs/functions/comparison).
  - *`docker` CLI on GKE nodes* — Linux GKE nodes use `cos_containerd`; use `crictl` for node-level container debugging — [T2] [Integrating Artifact Registry with GKE](https://docs.cloud.google.com/artifact-registry/docs/integrate-gke).
  - *Outdated assumption that GKE Autopilot never supports bursting* — Superseded in GKE 1.30.2+ by Autopilot Pod bursting (`limits > requests`) — [T2] [Configure Pod bursting in GKE](https://docs.cloud.google.com/kubernetes-engine/docs/how-to/pod-bursting-gke).
  - *Compute Engine MIG autoscaling on GKE node pools* — Conflicts with GKE Cluster Autoscaler — [T2] [About GKE cluster autoscaling](https://docs.cloud.google.com/kubernetes-engine/docs/concepts/cluster-autoscaler).
- **Dead URLs checked (do not re-fetch):**
  - `https://cloud.google.com/kubernetes-engine/docs/how-to/network-isolation` (404; live page is `https://docs.cloud.google.com/kubernetes-engine/docs/how-to/latest/network-isolation`).
  - `https://cloud.google.com/kubernetes-engine/docs/how-to/isolate-networks` (404).
  - `https://cloud.google.com/kubernetes-engine/docs/how-to/traffic-management` (404; Gateway capabilities live at `gatewayclass-capabilities` and `deploying-gateways`, and `HTTPRoute` weight spec at `gateway-api.sigs.k8s.io/guides/user-guides/traffic-splitting/`).

---

## Open questions

- **Live ACE exam bank version lag:** Google Cloud docs include recent features such as GKE DNS-based control-plane endpoints, Autopilot Pod bursting (1.30.2+), VPA `InPlaceOrRecreate` (Preview, 1.34+), and Eventarc Advanced. Public documentation does not disclose the exact cutoff date for which of these newer features appear on the current ACE exam item bank. Candidates should know both the classic exam patterns (e.g., private cluster flags, `limits == requests` baseline, Eventarc Standard) and the current documented behaviors.
