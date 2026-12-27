#!/usr/bin/env bash
set -euo pipefail

usage() {
  cat <<'EOF'
Usage:
  ./project_helper.sh status [PROJECT_ID]
  ./project_helper.sh create <NEW_PROJECT_ID> [--billing-account <BILLING_ACCOUNT_ID>] [--name <DISPLAY_NAME>] [--yes]
  ./project_helper.sh delete <PROJECT_ID> [--yes]

Notes for Personal Standalone Gmail GCP Accounts:
  1. Personal accounts have strict project-creation quotas (often 5-12 projects total).
  2. Deleting a project triggers a 30-day pending-deletion window during which the project
     STILL counts toward your quota, and its Project ID can NEVER be reused.
  3. Default recommendation: reuse ONE dedicated sandbox project across all 8 ACE labs
     and run `terraform destroy` + `audit_orphans.py` after each lab. Use `create`/`delete`
     only when you explicitly want a disposable project.
EOF
}

if [[ $# -lt 1 ]]; then
  usage
  exit 1
fi

ACTION="$1"
shift

case "${ACTION}" in
  -h|--help|help)
    usage
    exit 0
    ;;

  status)
    TARGET_PROJECT="${1:-${PROJECT_ID:-}}"
    if [[ -z "${TARGET_PROJECT}" ]]; then
      TARGET_PROJECT="$(gcloud config get-value project 2>/dev/null || true)"
    fi
    if [[ -z "${TARGET_PROJECT}" ]]; then
      echo "ERROR: Provide PROJECT_ID as an argument or set PROJECT_ID in your environment." >&2
      exit 1
    fi
    echo "=== Project Metadata (${TARGET_PROJECT}) ==="
    gcloud projects describe "${TARGET_PROJECT}" \
      --format="table(projectId,projectNumber,name,lifecycleState,createTime)"
    echo ""
    echo "=== Billing Association ==="
    gcloud billing projects describe "${TARGET_PROJECT}" \
      --format="table(projectId,billingAccountName,billingEnabled)"
    ;;

  create)
    if [[ $# -lt 1 ]]; then
      echo "ERROR: Missing <NEW_PROJECT_ID>." >&2
      usage
      exit 1
    fi
    NEW_PROJECT_ID="$1"
    shift
    BILLING_ACCOUNT=""
    DISPLAY_NAME="ACE Labs Sandbox"
    AUTO_YES="false"

    while [[ $# -gt 0 ]]; do
      case "$1" in
        --billing-account)
          BILLING_ACCOUNT="${2:-}"
          shift 2
          ;;
        --name)
          DISPLAY_NAME="${2:-}"
          shift 2
          ;;
        --yes|-y)
          AUTO_YES="true"
          shift
          ;;
        *)
          echo "ERROR: Unknown option '$1'" >&2
          usage
          exit 1
          ;;
      esac
    done

    cat <<EOF
WARNING (Personal Gmail GCP Quota Notice):
  - Project ID '${NEW_PROJECT_ID}' is globally unique, immutable, and permanently burned once created.
  - Personal Gmail accounts often allow only 5-12 active + pending-deletion projects.
EOF
    if [[ "${AUTO_YES}" != "true" ]]; then
      read -r -p "Create project '${NEW_PROJECT_ID}'? [y/N] " CONFIRM
      if [[ ! "${CONFIRM}" =~ ^[Yy]$ ]]; then
        echo "Aborted."
        exit 0
      fi
    fi

    gcloud projects create "${NEW_PROJECT_ID}" --name="${DISPLAY_NAME}"

    if [[ -n "${BILLING_ACCOUNT}" ]]; then
      echo "Linking billing account '${BILLING_ACCOUNT}' to '${NEW_PROJECT_ID}'..."
      gcloud billing projects link "${NEW_PROJECT_ID}" --billing-account="${BILLING_ACCOUNT}"
    else
      echo "NOTE: No --billing-account supplied. Link one before running billable labs:"
      echo "  gcloud billing accounts list"
      echo "  gcloud billing projects link ${NEW_PROJECT_ID} --billing-account=XXXXXX-XXXXXX-XXXXXX"
    fi

    echo ""
    echo "Project '${NEW_PROJECT_ID}' ready. Update docs/labs/_shared/env.sh with:"
    echo "  export PROJECT_ID=\"${NEW_PROJECT_ID}\""
    ;;

  delete)
    if [[ $# -lt 1 ]]; then
      echo "ERROR: Missing <PROJECT_ID>." >&2
      usage
      exit 1
    fi
    TARGET_PROJECT="$1"
    shift
    AUTO_YES="false"
    if [[ "${1:-}" == "--yes" || "${1:-}" == "-y" ]]; then
      AUTO_YES="true"
    fi

    cat <<EOF
DANGER:
  - Unlinking billing and deleting '${TARGET_PROJECT}' immediately shuts down all resources in it.
  - '${TARGET_PROJECT}' will remain in DELETE_REQUESTED state for 30 days (still counting against
    your project creation quota) and its Project ID can NEVER be reused.
  - Note: If any project liens exist, deletion will fail until removed with:
      gcloud alpha resource-manager liens list --project=${TARGET_PROJECT}
EOF
    if [[ "${AUTO_YES}" != "true" ]]; then
      read -r -p "Type the exact project ID ('${TARGET_PROJECT}') to confirm deletion: " CONFIRM_ID
      if [[ "${CONFIRM_ID}" != "${TARGET_PROJECT}" ]]; then
        echo "Confirmation did not match. Aborted."
        exit 1
      fi
    fi

    echo "Unlinking billing account from '${TARGET_PROJECT}' (if linked)..."
    gcloud billing projects unlink "${TARGET_PROJECT}" || true

    echo "Requesting deletion of project '${TARGET_PROJECT}'..."
    gcloud projects delete "${TARGET_PROJECT}" --quiet
    echo "Project '${TARGET_PROJECT}' scheduled for deletion (recoverable for 30 days via 'gcloud projects undelete ${TARGET_PROJECT}')."
    ;;

  *)
    echo "ERROR: Unknown command '${ACTION}'." >&2
    usage
    exit 1
    ;;
esac
