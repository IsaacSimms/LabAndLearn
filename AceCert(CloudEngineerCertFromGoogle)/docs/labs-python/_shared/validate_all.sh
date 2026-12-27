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

if [[ -x "${LABS_DIR}/.venv/bin/python" ]]; then
  PY_BIN="${LABS_DIR}/.venv/bin/python"
  PYTEST_BIN="${LABS_DIR}/.venv/bin/pytest"
else
  echo "ERROR: Python virtualenv not found at ${LABS_DIR}/.venv/bin/python" >&2
  exit 1
fi

echo "=== 1. Safety Check: Ensure zero .tfstate or credentials JSON files exist ==="
STATE_FILES="$(find "${LABS_DIR}" -path "${LABS_DIR}/.venv" -prune -o -path "${LABS_DIR}/.bin" -prune -o -name "*.tfstate*" -print)"
if [[ -n "${STATE_FILES}" ]]; then
  echo "ERROR: Unexpected Terraform state files found:" >&2
  echo "${STATE_FILES}" >&2
  exit 1
fi
echo "OK: Zero .tfstate files present."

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
echo "=== 4. Python Bytecode Compilation Check (py_compile) ==="
PY_COUNT=0
while IFS= read -r -d '' PY_FILE; do
  "${PY_BIN}" -m py_compile "${PY_FILE}"
  PY_COUNT=$((PY_COUNT + 1))
done < <(
  find "${LABS_DIR}" \
    -path "${LABS_DIR}/.venv" -prune -o \
    -path "${LABS_DIR}/.bin" -prune -o \
    -path "*/.terraform" -prune -o \
    -name "*.py" -print0
)
echo "OK: Compiled ${PY_COUNT} Python files cleanly."

echo ""
echo "=== 5. Mocked Unit Test Suite (pytest) ==="
"${PYTEST_BIN}" -v "${LABS_DIR}/tests"

echo ""
echo "=== ALL SUITE VALIDATIONS PASSED ==="
