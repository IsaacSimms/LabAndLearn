#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
LABS_DIR="$(cd "${SCRIPT_DIR}/.." && pwd)"
EXPECTED_LABS="${EXPECTED_LABS:-8}"
export GODEBUG="${GODEBUG:-netdns=cgo}"

if command -v terraform >/dev/null 2>&1; then
  TF_BIN="$(command -v terraform)"
elif [[ -x "${LABS_DIR}/.bin/terraform" ]]; then
  TF_BIN="${LABS_DIR}/.bin/terraform"
else
  echo "ERROR: terraform not found in PATH or ${LABS_DIR}/.bin/terraform" >&2
  exit 1
fi

if command -v go >/dev/null 2>&1; then
  GO_BIN="$(command -v go)"
  GOFMT_BIN="$(command -v gofmt)"
elif [[ -x "${LABS_DIR}/.bin/go/bin/go" ]]; then
  GO_BIN="${LABS_DIR}/.bin/go/bin/go"
  GOFMT_BIN="${LABS_DIR}/.bin/go/bin/gofmt"
  export PATH="${LABS_DIR}/.bin/go/bin:${PATH}"
  export GOPATH="${GOPATH:-${LABS_DIR}/.bin/gopath}"
  export GOMODCACHE="${GOMODCACHE:-${LABS_DIR}/.bin/gopath/pkg/mod}"
  export GOCACHE="${GOCACHE:-${LABS_DIR}/.bin/gocache}"
else
  echo "ERROR: go toolchain not found in PATH or ${LABS_DIR}/.bin/go/bin/go" >&2
  exit 1
fi

echo "=== 1. Safety Check: Ensure zero .tfstate or residual Python files exist ==="
STATE_FILES="$(find "${LABS_DIR}" -path "${LABS_DIR}/.bin" -prune -o -name "*.tfstate*" -print)"
if [[ -n "${STATE_FILES}" ]]; then
  echo "ERROR: Unexpected Terraform state files found:" >&2
  echo "${STATE_FILES}" >&2
  exit 1
fi
PY_FILES="$(find "${LABS_DIR}" -path "${LABS_DIR}/.bin" -prune -o -path "*/.terraform" -prune -o -name "*.py" -print)"
if [[ -n "${PY_FILES}" ]]; then
  echo "ERROR: Unexpected .py files found in Go lab suite:" >&2
  echo "${PY_FILES}" >&2
  exit 1
fi
echo "OK: Zero .tfstate or .py files present."

echo ""
echo "=== 2. Terraform Format Check (recursive) ==="
"${TF_BIN}" fmt -check -recursive "${LABS_DIR}"
echo "OK: All Terraform files properly formatted."

echo ""
echo "=== 3. Terraform Init (-backend=false) & Validate ==="
mkdir -p "${LABS_DIR}/.bin/plugin-cache"
PLUGIN_ARGS=()
if [[ -d "${LABS_DIR}/.bin/plugin-cache/registry.terraform.io" ]]; then
  PLUGIN_ARGS=("-plugin-dir=${LABS_DIR}/.bin/plugin-cache")
else
  export TF_PLUGIN_CACHE_DIR="${LABS_DIR}/.bin/plugin-cache"
fi
TF_COUNT=0
shopt -s nullglob 2>/dev/null || true
for TF_ROOT in "${LABS_DIR}"/lab-*/terraform; do
  if [[ -d "${TF_ROOT}" ]]; then
    echo "--- Validating $(basename "$(dirname "${TF_ROOT}")")/terraform ---"
    "${TF_BIN}" -chdir="${TF_ROOT}" init -backend=false -input=false -no-color "${PLUGIN_ARGS[@]}" >/dev/null
    "${TF_BIN}" -chdir="${TF_ROOT}" validate -no-color
    TF_COUNT=$((TF_COUNT + 1))
  fi
done

if [[ "${TF_COUNT}" -ne "${EXPECTED_LABS}" ]]; then
  echo "ERROR: Expected ${EXPECTED_LABS} lab Terraform directories, validated ${TF_COUNT}." >&2
  exit 1
fi
echo "OK: Validated ${TF_COUNT}/${EXPECTED_LABS} Terraform configurations."

echo ""
echo "=== 4. Go Format Check (gofmt) ==="
UNFORMATTED="$(find "${LABS_DIR}" -path "${LABS_DIR}/.bin" -prune -o -path "*/.terraform" -prune -o -name "*.go" -print0 | xargs -0 "${GOFMT_BIN}" -l)"
if [[ -n "${UNFORMATTED}" ]]; then
  echo "ERROR: Unformatted Go files:" >&2
  echo "${UNFORMATTED}" >&2
  exit 1
fi
echo "OK: All Go files properly formatted."

echo ""
echo "=== 5. Cross-Compilation Check for Private GCE Linux VM Binaries ==="
TMP_BIN_DIR="$(mktemp -d)"
trap 'rm -rf "${TMP_BIN_DIR}"' EXIT
(
  cd "${LABS_DIR}"
  CGO_ENABLED=0 GOOS=linux GOARCH=amd64 "${GO_BIN}" build -o "${TMP_BIN_DIR}/lab02-server" ./lab-02-vpc-firewalls-nat-iap/app/cmd/server
  CGO_ENABLED=0 GOOS=linux GOARCH=amd64 "${GO_BIN}" build -o "${TMP_BIN_DIR}/lab03-status" ./lab-03-compute-mig-lb-failover/app/cmd/status-server
  CGO_ENABLED=0 GOOS=linux GOARCH=amd64 "${GO_BIN}" build -o "${TMP_BIN_DIR}/lab08-peer" ./lab-08-observability-logging-monitoring-peering/app/cmd/peer-ping
)
echo "OK: Linux amd64 static VM binaries cross-compiled cleanly."

echo ""
echo "=== 6. Go Vet & Mocked Unit Test Suite (Main Module + Cloud Build Service Modules) ==="
MODULES=(
  "${LABS_DIR}"
  "${LABS_DIR}/lab-04-cloud-run-eventarc-pubsub/app/ingest_api"
  "${LABS_DIR}/lab-04-cloud-run-eventarc-pubsub/app/event_worker"
  "${LABS_DIR}/lab-05-gke-kubectl-workload-identity/app/gcs_reader"
  "${LABS_DIR}/lab-08-observability-logging-monitoring-peering/app/traced_api"
)

for MOD_DIR in "${MODULES[@]}"; do
  echo "--- Vet & Test: ${MOD_DIR#${LABS_DIR}} ---"
  (
    cd "${MOD_DIR}"
    "${GO_BIN}" vet ./...
    "${GO_BIN}" test -v ./...
  )
done

echo ""
echo "=== ALL GO + TERRAFORM SUITE VALIDATIONS PASSED ==="
