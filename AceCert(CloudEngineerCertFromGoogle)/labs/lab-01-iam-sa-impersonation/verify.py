#!/usr/bin/env python3
"""Automated verification and teardown checks for Lab 01 (IAM & Keyless SA Impersonation)."""

from __future__ import annotations

from pathlib import Path
import sys
from typing import Any

LAB_DIR = Path(__file__).resolve().parent
LABS_ROOT = LAB_DIR.parent
if str(LABS_ROOT) not in sys.path:
    sys.path.insert(0, str(LABS_ROOT))
if str(LAB_DIR) not in sys.path:
    sys.path.insert(0, str(LAB_DIR))

from _shared.verify_common import (  # noqa: E402
    CheckResult,
    ScreenshotPrompt,
    execute_lab_verification,
    run_cli,
    run_gcloud,
)
from app import iam_probe  # noqa: E402

LAB_ID = "lab-01-iam-sa-impersonation"
LAB_TITLE = "IAM Custom Roles, Conditions & Keyless Service Account Impersonation"

SCREENSHOTS = [
    ScreenshotPrompt(
        filename="01-sa-permissions-tab.png",
        console_path="IAM & Admin -> Service Accounts -> ace-lab-01-reader-* -> Permissions",
        what_to_capture="Your user account granted Service Account Token Creator directly ON the service account (zero Keys tab entries).",
    ),
    ScreenshotPrompt(
        filename="02-bucket-conditional-iam.png",
        console_path="Cloud Storage -> Buckets -> ace-lab-01-iam-* -> Permissions",
        what_to_capture="reader-sa conditional Storage Object Viewer binding + writer-sa downgraded to Storage Object Creator.",
    ),
]


def _discover_resources(project_id: str, tf_outputs: dict[str, Any]) -> dict[str, str]:
    info = {
        "custom_role_id": str(tf_outputs.get("custom_role_id", "")),
        "reader_sa_email": str(tf_outputs.get("reader_sa_email", "")),
        "writer_sa_email": str(tf_outputs.get("writer_sa_email", "")),
        "bucket_name": str(tf_outputs.get("bucket_name", "")),
        "secret_id": str(tf_outputs.get("secret_id", "")),
    }

    if not info["reader_sa_email"] or not info["writer_sa_email"]:
        sa_resp = run_gcloud(["iam", "service-accounts", "list"], project=project_id)
        if sa_resp.returncode == 0 and isinstance(sa_resp.parsed_json, list):
            for sa in sa_resp.parsed_json:
                email = str(sa.get("email", ""))
                if email.startswith("ace-lab-01-reader-"):
                    info["reader_sa_email"] = email
                elif email.startswith("ace-lab-01-writer-"):
                    info["writer_sa_email"] = email

    if not info["bucket_name"]:
        b_resp = run_gcloud(["storage", "buckets", "list"], project=project_id)
        if b_resp.returncode == 0 and isinstance(b_resp.parsed_json, list):
            for b in b_resp.parsed_json:
                url = str(b.get("storage_url", b.get("name", ""))).rstrip("/")
                name = url[5:] if url.startswith("gs://") else url.split("/")[-1]
                if name.startswith("ace-lab-01-iam-"):
                    info["bucket_name"] = name
                    break

    if not info["secret_id"]:
        s_resp = run_gcloud(["secrets", "list"], project=project_id)
        if s_resp.returncode == 0 and isinstance(s_resp.parsed_json, list):
            for s in s_resp.parsed_json:
                name = str(s.get("name", "")).split("/")[-1]
                if name.startswith("ace-lab-01-secret-"):
                    info["secret_id"] = name
                    break

    if not info["custom_role_id"]:
        r_resp = run_gcloud(["iam", "roles", "list"], project=project_id)
        if r_resp.returncode == 0 and isinstance(r_resp.parsed_json, list):
            for r in r_resp.parsed_json:
                if not r.get("deleted", False):
                    rid = str(r.get("name", "")).split("/")[-1]
                    if rid.startswith("aceLab01StorageAuditor_"):
                        info["custom_role_id"] = rid
                        break

    return info


def _policy_has_role(policy: Any, role: str, member_substring: str | None = None) -> bool:
    if not isinstance(policy, dict):
        return False
    bindings = policy.get("bindings")
    if not isinstance(bindings, list):
        return False
    for binding in bindings:
        if not isinstance(binding, dict) or binding.get("role") != role:
            continue
        if member_substring is None:
            return True
        members = binding.get("members", [])
        if isinstance(members, list) and any(member_substring in str(m) for m in members):
            return True
    return False


def run_live_checks(
    project_id: str,
    region: str,
    zone: str,
    secondary_region: str,
    tf_outputs: dict[str, Any],
) -> list[CheckResult]:
    res = _discover_resources(project_id, tf_outputs)
    results: list[CheckResult] = []

    role_id = res["custom_role_id"]
    if not role_id:
        results.append(CheckResult("custom-role", "Project custom IAM role provisioned", False, "Custom role not found."))
    else:
        r_desc = run_gcloud(["iam", "roles", "describe", role_id], project=project_id)
        perms = r_desc.parsed_json.get("includedPermissions", []) if isinstance(r_desc.parsed_json, dict) else []
        ok = r_desc.returncode == 0 and "storage.objects.list" in perms
        results.append(CheckResult("custom-role", "Project custom IAM role provisioned", ok, f"Role {role_id} perms={perms}"))

    acct_resp = run_cli(["gcloud", "config", "get-value", "account"], timeout=15)
    active_user = acct_resp.stdout.strip()

    for label, sa_email in (("reader-sa", res["reader_sa_email"]), ("writer-sa", res["writer_sa_email"])):
        if not sa_email:
            results.append(CheckResult(f"impersonate-{label}", f"Token Creator granted on {label}", False, "SA not found."))
            continue
        pol_resp = run_gcloud(["iam", "service-accounts", "get-iam-policy", sa_email], project=project_id)
        has_tc = _policy_has_role(pol_resp.parsed_json, "roles/iam.serviceAccountTokenCreator", active_user or "user:")
        keys_resp = run_gcloud(["iam", "service-accounts", "keys", "list", f"--iam-account={sa_email}", "--managed-by=user"], project=project_id)
        zero_keys = keys_resp.returncode == 0 and isinstance(keys_resp.parsed_json, list) and len(keys_resp.parsed_json) == 0
        results.append(
            CheckResult(
                f"impersonate-{label}",
                f"Keyless Token Creator granted on {label}",
                has_tc and zero_keys,
                f"tokenCreator={has_tc}, zeroKeys={zero_keys}",
            )
        )

    secret_id = res["secret_id"]
    reader_sa = res["reader_sa_email"]
    if not secret_id or not reader_sa:
        results.append(CheckResult("secret-iam", "Secret Manager accessor granted to reader-sa", False, "Missing"))
    else:
        sec_pol = run_gcloud(["secrets", "get-iam-policy", secret_id], project=project_id)
        has_sec = _policy_has_role(sec_pol.parsed_json, "roles/secretmanager.secretAccessor", f"serviceAccount:{reader_sa}")
        results.append(CheckResult("secret-iam", "Resource-scoped Secret Accessor granted to reader-sa", has_sec, f"bound={has_sec}"))

    bucket_name = res["bucket_name"]
    writer_sa = res["writer_sa_email"]
    if not bucket_name or not writer_sa:
        results.append(CheckResult("bucket-least-priv", "Bucket least-privilege IAM", False, "Missing"))
    else:
        b_pol = run_gcloud(["storage", "buckets", "get-iam-policy", f"gs://{bucket_name}"], project=project_id)
        still_admin = _policy_has_role(b_pol.parsed_json, "roles/storage.admin", f"serviceAccount:{writer_sa}")
        has_creator = _policy_has_role(b_pol.parsed_json, "roles/storage.objectCreator", f"serviceAccount:{writer_sa}")
        results.append(CheckResult("bucket-least-priv", "writer-sa downgraded to Object Creator", (not still_admin) and has_creator, f"admin={still_admin}, creator={has_creator}"))

    if all([bucket_name, secret_id, reader_sa, writer_sa]):
        probes = iam_probe.run_probes(
            project_id=project_id,
            bucket_name=bucket_name,
            secret_id=secret_id,
            reader_sa=reader_sa,
            writer_sa=writer_sa,
        )
        failed = [p for p in probes if not p.passed]
        results.append(CheckResult("live-iam-probe", "End-to-end ADC impersonation probe", len(failed) == 0, f"failed={len(failed)}"))

    return results


def run_destroy_checks(project_id: str, region: str, zone: str, secondary_region: str) -> list[CheckResult]:
    res = _discover_resources(project_id, {})
    return [
        CheckResult("destroy-sas", "Lab 01 service accounts deleted", not res["reader_sa_email"] and not res["writer_sa_email"], "Clean"),
        CheckResult("destroy-bucket", "Lab 01 GCS bucket deleted", not res["bucket_name"], "Clean"),
        CheckResult("destroy-secret", "Lab 01 Secret Manager secret deleted", not res["secret_id"], "Clean"),
    ]


if __name__ == "__main__":
    raise SystemExit(
        execute_lab_verification(
            lab_dir=LAB_DIR,
            lab_id=LAB_ID,
            lab_title=LAB_TITLE,
            run_live_checks=run_live_checks,
            run_destroy_checks=run_destroy_checks,
            screenshots=SCREENSHOTS,
        )
    )
