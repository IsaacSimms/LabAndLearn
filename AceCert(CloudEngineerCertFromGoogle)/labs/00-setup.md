# 00 — macOS Bootstrap, Authentication & Cost-Safety Setup

Welcome to the **Google Cloud Associate Cloud Engineer (ACE) Hands-On Labs Suite**. Complete this one-time setup on your Mac before starting [Lab 01](./lab-01-iam-sa-impersonation/LAB.md).

> **Account Assumption:** Every lab in this suite is engineered for a **personal standalone Gmail Google Cloud account** (no GCP Organization or Folders required) using a single reusable sandbox project and a total ephemeral budget under **~$30** across all 8 labs when destroyed promptly after each session.

---

## 1. Install `gcloud`, `terraform`, and `go` on macOS

No Docker Desktop installation is required anywhere in this suite—containerized workloads in Labs 04, 05, and 08 build remotely via **Cloud Build (`gcloud builds submit`)** into Artifact Registry.

### Install Google Cloud CLI (`gcloud`, `bq`, `kubectl`, GKE Auth Plugin)

```bash
brew install --cask gcloud-cli
```

Add `gcloud` to your `zsh` PATH if Homebrew prints shell-init instructions, open a fresh terminal tab, and install the CLI components used across Labs 05, 07, and 08 (`kubectl`, `gke-gcloud-auth-plugin`, `cloud-sql-proxy`, and `alpha`):

```bash
gcloud components install kubectl gke-gcloud-auth-plugin cloud-sql-proxy alpha --quiet
```

> **ACE Exam Note:** Since Kubernetes 1.26, `kubectl` requires `gke-gcloud-auth-plugin` to exchange Google Cloud credentials with GKE control planes. Missing this binary causes `kubectl` commands against GKE to fail immediately.

### Install Terraform

```bash
brew tap hashicorp/tap
brew install hashicorp/tap/terraform
```

### Install Go (`1.26+`)

```bash
brew install go
```

Verify all installed CLIs:

```bash
gcloud version
kubectl version --client
cloud-sql-proxy --version
terraform version
go version
```

---

## 2. Create or Select Your Sandbox GCP Project

### Why Default to 1 Reusable Sandbox Project?
Personal Gmail accounts enforce strict project-creation quotas (often **5–12 projects total**). Deleting a project enters a **30-day soft-delete (`DELETE_REQUESTED`)** recovery period during which:
1. The project **still counts against your project quota**.
2. Its globally unique **Project ID is permanently burned** and can never be reused.
3. Fresh projects take 3–5 minutes of initial API enablement overhead.

Reusing **one dedicated sandbox project** (`ace-sandbox-<yymm>-<rand>`) across all 8 labs—paired with `terraform destroy` + `go run ./cmd/verify --destroy-check` + `go run ./cmd/audit-orphans` after every lab—avoids quota lockouts while keeping costs near zero between sessions.

### Create Your Sandbox Project (or Reuse an Existing One)

```bash
cd "$(git rev-parse --show-toplevel)/AceCert(CloudEngineerCertFromGoogle)/labs"

# Pick a globally unique Project ID (6-30 chars, lowercase letters, digits, hyphens)
export PROJECT_ID="ace-sandbox-$(date +%y%m)-$(LC_ALL=C tr -dc 'a-z0-9' </dev/urandom | head -c 4)"
echo "Candidate PROJECT_ID: ${PROJECT_ID}"

# Create the project (or use ./_shared/project_helper.sh create <PROJECT_ID>)
gcloud projects create "${PROJECT_ID}" --name="ACE Labs Sandbox"

# List your active billing account ID (format: 0X0X0X-0X0X0X-0X0X0X)
gcloud billing accounts list

# Link the project to your billing account
gcloud billing projects link "${PROJECT_ID}" --billing-account="0X0X0X-0X0X0X-0X0X0X"
```

> **Optional Disposable Projects:** If you ever want a completely fresh project for a heavy lab (such as Lab 05 GKE or Lab 07 Cloud SQL), use [`_shared/project_helper.sh`](./_shared/project_helper.sh):
> ```bash
> ./_shared/project_helper.sh create my-disposable-ace-proj --billing-account 0X0X0X-0X0X0X-0X0X0X
> ./_shared/project_helper.sh status my-disposable-ace-proj
> ```

---

## 3. Authenticate `gcloud` and Application Default Credentials (ADC)

Terraform and the Go verification/workload CLIs authenticate via **Application Default Credentials (ADC)**—zero static service account JSON key files are downloaded or stored on disk.

```bash
# 1. Authenticate your interactive gcloud CLI session
gcloud auth login

# 2. Set your active sandbox project
gcloud config set project "${PROJECT_ID}"

# 3. Populate Application Default Credentials for Terraform & Go SDKs
gcloud auth application-default login

# 4. Set the ADC quota/billing project so user-credential API calls succeed cleanly
gcloud auth application-default set-quota-project "${PROJECT_ID}"
```

---

## 4. Configure a $30 Cloud Billing Budget Alert (Required Safety Guardrail)

Before provisioning any infrastructure, set a **$30 monthly budget** with email alerts at **25% ($7.50)**, **50% ($15.00)**, **90% ($27.00)**, and **100% ($30.00)** (both actual and forecasted spend).

### Option A — Via CLI

```bash
# Enable the Cloud Billing Budgets API on your sandbox project
gcloud services enable billingbudgets.googleapis.com --project="${PROJECT_ID}"

# Create the $30 budget scoped to your sandbox project
BILLING_ACCOUNT_ID="$(gcloud billing projects describe "${PROJECT_ID}" --format='value(billingAccountName)' | cut -d'/' -f2)"

gcloud billing budgets create \
  --billing-account="${BILLING_ACCOUNT_ID}" \
  --display-name='ACE Hands-On Labs $30 Guardrail' \
  --budget-amount=30USD \
  --filter-projects="projects/${PROJECT_ID}" \
  --threshold-rule=percent=0.25 \
  --threshold-rule=percent=0.5 \
  --threshold-rule=percent=0.9 \
  --threshold-rule=percent=1.0,basis=forecasted-spend
```

### Option B — Via Google Cloud Console
1. Open **Billing → Budgets & alerts → Create budget**.
2. Name it `ACE Hands-On Labs $30 Guardrail`, scope it to your sandbox project, and set **Target amount** to **$30.00**.
3. Add threshold rules at `25%`, `50%`, `90%` (Actual), and `100%` (Forecasted), ensuring **Email alerts to billing admins and users** is checked.

> **ACE Exam Trap (Section 1.2):**
> - **Alerts-only budgets do NOT stop spending:** Reaching 100% sends notifications while resources continue running. To automate a hard spend cap across general infrastructure (VMs, GKE, Cloud SQL), route budget notifications to a **Pub/Sub topic** that triggers a **Cloud Run function** calling `gcloud billing projects unlink` (or stopping specific instances).
> - **Single-service spend-cap exception:** Native GCP **spend-cap budgets** can pause usage at 100%, *only* when scoped to a single project and a single eligible API (`Cloud Run`, `Cloud Run functions`, `Gemini API`, or `Gemini Enterprise Agent Platform / Vertex AI`).

---

## 5. Configure `env.sh`, Go Modules, and Python `.venv`

The 4 Go labs (`02`, `03`, `05`, `08`) share [`labs/go.mod`](./go.mod) (plus standalone Cloud Build modules for containerized services in Labs 05 and 08), and the 4 Python labs (`01`, `04`, `06`, `07`) share one repo-scoped virtualenv at `labs/.venv`. Both share one gitignored environment file at `labs/_shared/env.sh`.

```bash
cd "$(git rev-parse --show-toplevel)/AceCert(CloudEngineerCertFromGoogle)/labs"

# 1. Create your local gitignored env.sh (auto-populates PROJECT_ID if already exported above)
cp _shared/env.sh.example _shared/env.sh
if [[ -n "${PROJECT_ID:-}" ]]; then
  sed -i '' "s/your-ace-sandbox-project-id/${PROJECT_ID}/" _shared/env.sh
fi
```

Verify `_shared/env.sh` contains your real sandbox `PROJECT_ID` (edit it if you skipped Section 2's `export PROJECT_ID`), then load it, pre-download Go dependencies, and initialize `labs/.venv`:

```bash
source _shared/env.sh

# 2. Pre-download Go SDK dependencies defined in labs/go.mod
go mod download

# 3. Create the repo-scoped Python virtualenv for Labs 01, 04, 06, and 07
python3 -m venv .venv
.venv/bin/pip install -r requirements.txt
```

> **Tip:** Sourcing `_shared/env.sh` exports `LABS_DIR`, `PROJECT_ID`/`REGION`/`ZONE`, **and** `TF_VAR_project_id`/`TF_VAR_region`/`TF_VAR_zone`, so `terraform plan`, `terraform apply`, `terraform destroy`, and `go run ./cmd/verify` work immediately in every lab directory without copying `terraform.tfvars` files around.

---

## 6. Run the Preflight Verification

Confirm your local environment, GCP credentials, billing linkage, and orphan auditor all work before starting Lab 01:

```bash
cd "$(git rev-parse --show-toplevel)/AceCert(CloudEngineerCertFromGoogle)/labs"
source _shared/env.sh

# 1. Verify gcloud identity, project, and ADC token
gcloud auth list
gcloud auth application-default print-access-token >/dev/null && echo "ADC token: OK"
./_shared/project_helper.sh status "${PROJECT_ID}"

# 2. Run the project orphan-resource auditor (should report [CLEAN])
go run ./cmd/audit-orphans

# 3. Run the offline static & unit validation harness
./_shared/validate_all.sh
```

Once all three checks pass, proceed to **[Lab 01 — IAM Custom Roles, Conditions & Keyless Service Account Impersonation](./lab-01-iam-sa-impersonation/LAB.md)**!
