#!/usr/bin/env python3
"""Exercise CMEK Dual-Region GCS operations: versioning, keyless V4 Signed URL, restore & UBLA."""

from __future__ import annotations

import argparse
from dataclasses import asdict, dataclass
from datetime import datetime, timedelta, timezone
import json
from typing import Any, Callable, Sequence
import urllib.request

import google.auth
from google.api_core.exceptions import BadRequest, GoogleAPICallError
from google.auth import impersonated_credentials
from google.cloud import storage

CLOUD_PLATFORM_SCOPE = ["https://www.googleapis.com/auth/cloud-platform"]


@dataclass
class StepOutcome:
    step_id: str
    passed: bool
    detail: str


def _default_http_get(url: str) -> tuple[int, str]:
    with urllib.request.urlopen(url, timeout=15) as resp:
        return resp.status, resp.read().decode("utf-8", errors="replace")


def build_impersonated_signing_creds(signer_sa_email: str) -> Any:
    source_creds, _ = google.auth.default(scopes=CLOUD_PLATFORM_SCOPE)
    return impersonated_credentials.Credentials(
        source_credentials=source_creds,
        target_principal=signer_sa_email,
        target_scopes=CLOUD_PLATFORM_SCOPE,
        lifetime=3600,
    )


def run_storage_drill(
    *,
    project_id: str,
    bucket_name: str,
    signer_sa_email: str,
    storage_client: Any = None,
    signing_credentials: Any = None,
    http_get_fn: Callable[[str], tuple[int, str]] = _default_http_get,
) -> list[StepOutcome]:
    client = storage_client or storage.Client(project=project_id)
    bucket = client.get_bucket(bucket_name)
    outcomes: list[StepOutcome] = []

    placement = sorted((bucket.custom_placement_config or {}).get("data_locations", []))
    rpo = str(bucket.rpo or "")
    kms_key = str(bucket.default_kms_key_name or "")
    ubla = bool(bucket.iam_configuration.uniform_bucket_level_access_enabled)
    versioning = bool(bucket.versioning_enabled)
    rules = list(bucket.lifecycle_rules or [])
    outcomes.append(StepOutcome("bucket-cmek-turbo-metadata", rpo == "ASYNC_TURBO" and len(placement) == 2 and bool(kms_key) and ubla and versioning and len(rules) >= 3, f"rpo={rpo}"))

    target_obj = "reports/audit-trail.txt"
    blob = bucket.blob(target_obj)
    blob.upload_from_string("ACE Lab 06 — Generation v1 (Original Approved Record)\n", content_type="text/plain")
    v1_gen = blob.generation
    blob.upload_from_string("ACE Lab 06 — Generation v2 (Accidental Overwrite)\n", content_type="text/plain")
    v2_gen = blob.generation
    blob.reload()
    obj_kms = str(blob.kms_key_name or "")
    versions = list(client.list_blobs(bucket_name, prefix=target_obj, versions=True))
    outcomes.append(StepOutcome("versioned-cmek-uploads", len(versions) >= 2 and v1_gen != v2_gen and (kms_key in obj_kms if kms_key else False), f"versions={len(versions)}"))

    sign_creds = signing_credentials or build_impersonated_signing_creds(signer_sa_email)
    signed_url = blob.generate_signed_url(version="v4", expiration=timedelta(minutes=15), method="GET", credentials=sign_creds)
    http_code, signed_body = http_get_fn(signed_url)
    outcomes.append(StepOutcome("keyless-v4-signed-url", http_code == 200 and "Generation v2" in signed_body, f"http={http_code}"))

    blob.delete()
    bucket.copy_blob(bucket.blob(target_obj, generation=v1_gen), bucket, new_name=target_obj)
    restored_blob = bucket.blob(target_obj)
    restored_text = restored_blob.download_as_text(encoding="utf-8")
    outcomes.append(StepOutcome("noncurrent-version-restore", "Generation v1" in restored_text, f"restored={v1_gen}"))

    acl_blocked = False
    try:
        restored_blob.acl.all().grant_read()
        restored_blob.acl.save()
    except (BadRequest, GoogleAPICallError):
        acl_blocked = True
    outcomes.append(StepOutcome("ubla-blocks-object-acls", acl_blocked, f"blocked={acl_blocked}"))

    if all(o.passed for o in outcomes):
        bucket.blob("reports/drill-complete.json").upload_from_string(
            json.dumps({"completed_at_utc": datetime.now(timezone.utc).isoformat(), "restored_from_generation": v1_gen, "steps": [asdict(o) for o in outcomes]}, indent=2),
            content_type="application/json",
        )
    return outcomes


def main(argv: Sequence[str] | None = None) -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--project", required=True)
    parser.add_argument("--bucket", required=True)
    parser.add_argument("--signer-sa", required=True)
    parser.add_argument("--json", action="store_true")
    args = parser.parse_args(argv)

    outcomes = run_storage_drill(project_id=args.project, bucket_name=args.bucket, signer_sa_email=args.signer_sa)
    if args.json:
        print(json.dumps([asdict(o) for o in outcomes], indent=2))
    else:
        for o in outcomes:
            print(f"[{'PASS' if o.passed else 'FAIL'}] {o.step_id}: {o.detail}")
    return 0 if all(o.passed for o in outcomes) else 1


if __name__ == "__main__":
    raise SystemExit(main())
