#!/usr/bin/env python3
"""Keyless IAM probe exercising ADC -> short-lived Service Account impersonation."""

from __future__ import annotations

import argparse
import base64
from dataclasses import asdict, dataclass
import json
import urllib.parse
from typing import Any, Sequence

import google.auth
from google.auth import impersonated_credentials
from google.auth.exceptions import RefreshError
from google.auth.transport.requests import AuthorizedSession

CLOUD_PLATFORM_SCOPE = ["https://www.googleapis.com/auth/cloud-platform"]


@dataclass
class ProbeOutcome:
    probe_id: str
    description: str
    expected: str
    actual_status: int
    passed: bool
    detail: str


def build_impersonated_session(target_principal: str, lifetime: int = 3600) -> AuthorizedSession:
    source_credentials, _ = google.auth.default(scopes=CLOUD_PLATFORM_SCOPE)
    target_credentials = impersonated_credentials.Credentials(
        source_credentials=source_credentials,
        target_principal=target_principal,
        target_scopes=CLOUD_PLATFORM_SCOPE,
        lifetime=lifetime,
    )
    return AuthorizedSession(target_credentials)


def _safe_request(
    session_factory: Any,
    target_sa: str,
    method: str,
    url: str,
    **kwargs: Any,
) -> tuple[int, str]:
    try:
        session = session_factory(target_sa)
        resp = session.request(method, url, timeout=20, **kwargs)
        return resp.status_code, resp.text
    except RefreshError as exc:
        return 403, f"Token minting / impersonation RefreshError: {exc}"
    except Exception as exc:  # pragma: no cover
        return 0, f"Unexpected client error: {exc}"


def run_probes(
    *,
    project_id: str,
    bucket_name: str,
    secret_id: str,
    reader_sa: str,
    writer_sa: str,
    session_factory: Any = build_impersonated_session,
) -> list[ProbeOutcome]:
    outcomes: list[ProbeOutcome] = []

    pub_obj = urllib.parse.quote("public-reports/q4-summary.txt", safe="")
    pub_url = f"https://storage.googleapis.com/storage/v1/b/{bucket_name}/o/{pub_obj}?alt=media"
    code_1, body_1 = _safe_request(session_factory, reader_sa, "GET", pub_url)
    outcomes.append(
        ProbeOutcome(
            probe_id="reader-allowed-prefix",
            description=f"reader-sa reads gs://{bucket_name}/public-reports/q4-summary.txt",
            expected="HTTP 200 (allowed by IAM Condition)",
            actual_status=code_1,
            passed=(code_1 == 200),
            detail="Read succeeded via short-lived token" if code_1 == 200 else body_1[:160],
        )
    )

    conf_obj = urllib.parse.quote("confidential/payroll.txt", safe="")
    conf_url = f"https://storage.googleapis.com/storage/v1/b/{bucket_name}/o/{conf_obj}?alt=media"
    code_2, body_2 = _safe_request(session_factory, reader_sa, "GET", conf_url)
    blocked_by_condition = (code_2 == 403) and ("RefreshError" not in body_2)
    outcomes.append(
        ProbeOutcome(
            probe_id="reader-denied-confidential",
            description=f"reader-sa blocked from gs://{bucket_name}/confidential/payroll.txt",
            expected="HTTP 403 (denied by IAM Condition, AFTER valid impersonation)",
            actual_status=code_2,
            passed=blocked_by_condition,
            detail="Properly denied 403 by prefix IAM Condition" if blocked_by_condition else f"Status {code_2}: {body_2[:140]}",
        )
    )

    secret_url = f"https://secretmanager.googleapis.com/v1/projects/{project_id}/secrets/{secret_id}/versions/latest:access"
    code_3, body_3 = _safe_request(session_factory, reader_sa, "GET", secret_url)
    secret_ok = False
    secret_detail = body_3[:160]
    if code_3 == 200:
        try:
            payload_b64 = json.loads(body_3).get("payload", {}).get("data", "")
            decoded = base64.b64decode(payload_b64).decode("utf-8", errors="replace")
            secret_ok = len(decoded) > 0
            secret_detail = f"Secret version accessed ({len(decoded)} bytes)"
        except Exception as exc:
            secret_detail = f"200 response parse error: {exc}"
    outcomes.append(
        ProbeOutcome(
            probe_id="reader-secret-access",
            description=f"reader-sa accesses Secret Manager secret '{secret_id}'",
            expected="HTTP 200 (roles/secretmanager.secretAccessor)",
            actual_status=code_3,
            passed=secret_ok,
            detail=secret_detail,
        )
    )

    upload_url = f"https://storage.googleapis.com/upload/storage/v1/b/{bucket_name}/o?uploadType=media&name=public-reports%2Fprobe-upload.txt"
    code_4, body_4 = _safe_request(
        session_factory,
        writer_sa,
        "POST",
        upload_url,
        data=b"Uploaded via short-lived impersonated writer-sa token.\n",
        headers={"Content-Type": "text/plain"},
    )
    outcomes.append(
        ProbeOutcome(
            probe_id="writer-object-create",
            description=f"writer-sa uploads new object to gs://{bucket_name}/public-reports/probe-upload.txt",
            expected="HTTP 200 (roles/storage.objectCreator)",
            actual_status=code_4,
            passed=(code_4 == 200),
            detail="Object upload succeeded" if code_4 == 200 else body_4[:160],
        )
    )

    iam_url = f"https://storage.googleapis.com/storage/v1/b/{bucket_name}/iam"
    code_5, body_5 = _safe_request(session_factory, writer_sa, "GET", iam_url)
    least_priv_enforced = (code_5 == 403) and ("RefreshError" not in body_5)
    outcomes.append(
        ProbeOutcome(
            probe_id="writer-least-privilege",
            description=f"writer-sa CANNOT read bucket IAM policy on gs://{bucket_name}",
            expected="HTTP 403 (overly broad roles/storage.admin removed)",
            actual_status=code_5,
            passed=least_priv_enforced,
            detail="Properly denied 403 on storage.buckets.getIamPolicy"
            if least_priv_enforced
            else ("OVER-PRIVILEGED: writer-sa still has bucket admin permissions (HTTP 200)!" if code_5 == 200 else body_5[:140]),
        )
    )

    return outcomes


def main(argv: Sequence[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description="Run keyless ADC Service Account impersonation probes.")
    parser.add_argument("--project", required=True)
    parser.add_argument("--bucket", required=True)
    parser.add_argument("--secret", required=True)
    parser.add_argument("--reader-sa", required=True)
    parser.add_argument("--writer-sa", required=True)
    parser.add_argument("--json", action="store_true")
    args = parser.parse_args(argv)

    outcomes = run_probes(
        project_id=args.project,
        bucket_name=args.bucket,
        secret_id=args.secret,
        reader_sa=args.reader_sa,
        writer_sa=args.writer_sa,
    )

    if args.json:
        print(json.dumps([asdict(o) for o in outcomes], indent=2))
    else:
        print("=== ACE Lab 01 — Keyless Impersonation & Least-Privilege Probe ===")
        for item in outcomes:
            badge = "PASS" if item.passed else "FAIL"
            print(f"[{badge}] {item.probe_id}: {item.description}")
            print(f"       Expected: {item.expected} | Actual HTTP: {item.actual_status}")
            print(f"       Detail:   {item.detail}")

    return 0 if all(o.passed for o in outcomes) else 1


if __name__ == "__main__":
    raise SystemExit(main())
