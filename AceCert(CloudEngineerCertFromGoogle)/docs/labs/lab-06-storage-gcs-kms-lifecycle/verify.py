#!/usr/bin/env python3
"""Automated verification and teardown checks for Lab 06 (Dual-Region GCS, CMEK & Lifecycle)."""

from __future__ import annotations

from pathlib import Path
import sys
from typing import Any

LAB_DIR = Path(__file__).resolve().parent
LABS_ROOT = LAB_DIR.parent
if str(LABS_ROOT) not in sys.path:
    sys.path.insert(0, str(LABS_ROOT))

from _shared.verify_common import CheckResult, ScreenshotPrompt, execute_lab_verification, run_gcloud  # noqa: E402

LAB_ID = "lab-06-storage-gcs-kms-lifecycle"
LAB_TITLE = "Configurable Dual-Region GCS (Turbo Replication), Cloud KMS CMEK, Lifecycle & V4 Signed URLs"
SCREENSHOTS = [
    ScreenshotPrompt("01-gcs-dual-region-turbo-cmek.png", "Cloud Storage -> Configuration", "Dual-region + ASYNC_TURBO + CMEK"),
    ScreenshotPrompt("02-gcs-lifecycle-and-versions.png", "Cloud Storage -> Lifecycle", "Lifecycle rules & versions"),
]


def _extract_bucket_meta(project_id: str, expected_name: str) -> dict[str, Any] | None:
    resp = run_gcloud(["storage", "buckets", "list"], project=project_id)
    for item in (resp.parsed_json or []):
        if isinstance(item, dict):
            url = str(item.get("storage_url", item.get("name", ""))).rstrip("/")
            name = url[5:] if url.startswith("gs://") else url.split("/")[-1]
            if (expected_name and name == expected_name) or name.startswith("ace-lab-06-vault-"):
                desc = run_gcloud(["storage", "buckets", "describe", f"gs://{name}"], project=project_id)
                return desc.parsed_json if (desc.returncode == 0 and isinstance(desc.parsed_json, dict)) else item
    return None


def run_live_checks(project_id: str, region: str, zone: str, secondary_region: str, tf_outputs: dict[str, Any]) -> list[CheckResult]:
    meta = _extract_bucket_meta(project_id, str(tf_outputs.get("bucket_name", "")))
    if not meta:
        return [CheckResult("dual-region-bucket", "Dual-Region bucket", False, "Missing")]

    raw_res = meta.get("resource") if isinstance(meta.get("resource"), dict) else meta
    b_name = str(meta.get("name") or raw_res.get("name") or "").replace("gs://", "").rstrip("/")
    rpo = str(meta.get("rpo") or raw_res.get("rpo") or "")
    cpc = meta.get("custom_placement_config") or raw_res.get("customPlacementConfig") or {}
    placements = sorted([str(x).upper() for x in (cpc.get("data_locations") or cpc.get("dataLocations") or [])])
    dr_ok = rpo == "ASYNC_TURBO" and placements == sorted([region.upper(), secondary_region.upper()])

    kms_key = str(meta.get("default_kms_key") or (raw_res.get("encryption") or {}).get("defaultKmsKeyName") or "")
    ubla = bool(meta.get("uniform_bucket_level_access") or (raw_res.get("iamConfiguration") or {}).get("uniformBucketLevelAccess", {}).get("enabled"))
    ver_on = bool(meta.get("versioning_enabled") or (raw_res.get("versioning") or {}).get("enabled"))
    soft_sec = int((meta.get("soft_delete_policy") or raw_res.get("softDeletePolicy") or {}).get("retentionDurationSeconds", (meta.get("soft_delete_policy") or {}).get("retention_duration_seconds", 0)) or 0)
    lifecycle = (meta.get("lifecycle_config") or raw_res.get("lifecycle") or {}).get("rule") or meta.get("lifecycle_rules") or []
    sec_ok = ("ace-lab-06-key-" in kms_key) and ubla and ver_on and soft_sec >= 604800 and len(lifecycle) >= 3

    signer_sa = str(tf_outputs.get("signer_sa_email", ""))
    sa_pol = run_gcloud(["iam", "service-accounts", "get-iam-policy", signer_sa], project=project_id) if signer_sa else None
    has_tc = any(isinstance(b, dict) and b.get("role") == "roles/iam.serviceAccountTokenCreator" and bool(b.get("members")) for b in (((sa_pol.parsed_json if sa_pol else {}) or {}).get("bindings") or []))

    marker_resp = run_gcloud(["storage", "cat", f"gs://{b_name}/reports/drill-complete.json"], project=project_id, expect_json=True)
    drill_done = marker_resp.returncode == 0 and isinstance(marker_resp.parsed_json, dict) and len(marker_resp.parsed_json.get("steps", [])) == 5

    return [
        CheckResult("dual-region-turbo", "Dual-Region + ASYNC_TURBO", dr_ok, rpo),
        CheckResult("cmek-ubla-lifecycle", "CMEK, UBLA, Versioning, Soft Delete & Lifecycle", sec_ok, kms_key),
        CheckResult("signer-impersonation-iam", "Token Creator on signer-sa", has_tc, str(has_tc)),
        CheckResult("gcs-ops-drill-executed", "gcs_ops.py 5-step drill", drill_done, str(drill_done)),
    ]


def run_destroy_checks(project_id: str, region: str, zone: str, secondary_region: str) -> list[CheckResult]:
    b_resp = run_gcloud(["storage", "buckets", "list"], project=project_id)
    buckets = [b for b in (b_resp.parsed_json or []) if isinstance(b, dict) and "ace-lab-06-vault-" in str(b.get("storage_url", b.get("name", "")))]
    sa_resp = run_gcloud(["iam", "service-accounts", "list"], project=project_id)
    sas = [s for s in (sa_resp.parsed_json or []) if isinstance(s, dict) and str(s.get("email", "")).startswith("ace-lab-06-")]
    return [
        CheckResult("destroy-bucket", "Bucket deleted", len(buckets) == 0, "Clean"),
        CheckResult("destroy-signer-sa", "Signer SA deleted", len(sas) == 0, "Clean"),
    ]


if __name__ == "__main__":
    raise SystemExit(execute_lab_verification(lab_dir=LAB_DIR, lab_id=LAB_ID, lab_title=LAB_TITLE, run_live_checks=run_live_checks, run_destroy_checks=run_destroy_checks, screenshots=SCREENSHOTS))
