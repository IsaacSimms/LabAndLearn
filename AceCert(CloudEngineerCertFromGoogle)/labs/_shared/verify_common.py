"""Shared verification, CLI probe, and receipt-generation helpers for ACE labs."""

from __future__ import annotations

import argparse
from dataclasses import dataclass
from datetime import datetime, timezone
import json
import os
from pathlib import Path
import subprocess
import sys
import urllib.error
import urllib.request
from typing import Any, Callable, Sequence


@dataclass
class CheckResult:
    check_id: str
    title: str
    passed: bool
    detail: str
    hint: str = ""
    command: str = ""


@dataclass
class ScreenshotPrompt:
    filename: str
    console_path: str
    what_to_capture: str


@dataclass
class CommandResponse:
    returncode: int
    stdout: str
    stderr: str
    parsed_json: Any = None


def resolve_project_id(explicit_project: str | None = None) -> str:
    if explicit_project and explicit_project.strip():
        return explicit_project.strip()
    for env_key in ("PROJECT_ID", "GOOGLE_CLOUD_PROJECT", "CLOUDSDK_CORE_PROJECT", "TF_VAR_project_id"):
        val = os.environ.get(env_key, "").strip()
        if val and val != "your-ace-sandbox-project-id":
            return val
    resp = run_cli(["gcloud", "config", "get-value", "project"], timeout=15)
    candidate = resp.stdout.strip()
    if resp.returncode == 0 and candidate and candidate != "(unset)":
        return candidate
    raise RuntimeError(
        "Unable to determine GCP PROJECT_ID. Pass --project <PROJECT_ID> or `source _shared/env.sh`."
    )


def resolve_region(explicit_region: str | None = None, default: str = "us-central1") -> str:
    if explicit_region and explicit_region.strip():
        return explicit_region.strip()
    return os.environ.get("REGION") or os.environ.get("TF_VAR_region") or default


def resolve_zone(explicit_zone: str | None = None, default: str = "us-central1-a") -> str:
    if explicit_zone and explicit_zone.strip():
        return explicit_zone.strip()
    return os.environ.get("ZONE") or os.environ.get("TF_VAR_zone") or default


def resolve_secondary_region(explicit_region: str | None = None, default: str = "us-east1") -> str:
    if explicit_region and explicit_region.strip():
        return explicit_region.strip()
    return os.environ.get("SECONDARY_REGION") or os.environ.get("TF_VAR_secondary_region") or default


def run_cli(
    cmd: Sequence[str],
    *,
    timeout: int = 60,
    expect_json: bool = False,
    cwd: Path | None = None,
    env: dict[str, str] | None = None,
) -> CommandResponse:
    try:
        completed = subprocess.run(
            list(cmd),
            capture_output=True,
            text=True,
            timeout=timeout,
            cwd=str(cwd) if cwd else None,
            env=env,
            check=False,
        )
    except FileNotFoundError:
        return CommandResponse(
            returncode=127,
            stdout="",
            stderr=f"Required CLI binary not found: {cmd[0]}",
            parsed_json=None,
        )
    except subprocess.TimeoutExpired:
        return CommandResponse(
            returncode=124,
            stdout="",
            stderr=f"Command timed out after {timeout}s: {' '.join(cmd)}",
            parsed_json=None,
        )

    parsed: Any = None
    if expect_json and completed.returncode == 0:
        raw = completed.stdout.strip()
        if raw:
            try:
                parsed = json.loads(raw)
            except json.JSONDecodeError as exc:
                return CommandResponse(
                    returncode=completed.returncode,
                    stdout=completed.stdout,
                    stderr=f"{completed.stderr}\nJSON parse failure: {exc}".strip(),
                    parsed_json=None,
                )
        else:
            parsed = []

    return CommandResponse(
        returncode=completed.returncode,
        stdout=completed.stdout,
        stderr=completed.stderr,
        parsed_json=parsed,
    )


def run_gcloud(
    args: Sequence[str],
    *,
    project: str | None = None,
    expect_json: bool = True,
    timeout: int = 60,
) -> CommandResponse:
    cmd = ["gcloud", *args]
    if project and not any(a == "--project" or a.startswith("--project=") for a in args):
        cmd.append(f"--project={project}")
    if expect_json and not any(a == "--format" or a.startswith("--format=") for a in args):
        cmd.append("--format=json")
    if "--quiet" not in cmd:
        cmd.append("--quiet")
    return run_cli(cmd, timeout=timeout, expect_json=expect_json)


def http_probe(
    url: str,
    *,
    method: str = "GET",
    headers: dict[str, str] | None = None,
    data: bytes | None = None,
    timeout: int = 15,
) -> tuple[int, str, dict[str, str]]:
    req = urllib.request.Request(url=url, data=data, headers=headers or {}, method=method)
    try:
        with urllib.request.urlopen(req, timeout=timeout) as resp:
            body = resp.read().decode("utf-8", errors="replace")
            resp_headers = {k.lower(): v for k, v in resp.headers.items()}
            return resp.status, body, resp_headers
    except urllib.error.HTTPError as err:
        body = err.read().decode("utf-8", errors="replace") if err.fp else str(err)
        resp_headers = {k.lower(): v for k, v in err.headers.items()} if err.headers else {}
        return err.code, body, resp_headers
    except (urllib.error.URLError, TimeoutError, OSError) as err:
        return 0, str(err), {}


def load_terraform_outputs(terraform_dir: Path) -> dict[str, Any]:
    if not terraform_dir.exists():
        return {}
    tf_bin = os.environ.get("TERRAFORM_BIN", "")
    if not tf_bin:
        local_bin = terraform_dir.parent.parent / ".bin" / "terraform"
        tf_bin = str(local_bin) if local_bin.exists() else "terraform"
    resp = run_cli([tf_bin, "output", "-json"], cwd=terraform_dir, expect_json=True, timeout=20)
    if resp.returncode != 0 or not isinstance(resp.parsed_json, dict):
        return {}
    simplified: dict[str, Any] = {}
    for key, meta in resp.parsed_json.items():
        if isinstance(meta, dict) and "value" in meta:
            simplified[key] = meta["value"]
    return simplified


def build_arg_parser(lab_id: str, lab_title: str) -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(
        description=f"Verify completion (or clean teardown) for {lab_id}: {lab_title}"
    )
    parser.add_argument("--project", help="Target GCP Project ID (defaults to PROJECT_ID env or gcloud config)")
    parser.add_argument("--region", help="Primary GCP region (default: us-central1)")
    parser.add_argument("--zone", help="Primary GCP zone (default: us-central1-a)")
    parser.add_argument("--secondary-region", help="Secondary GCP region (default: us-east1)")
    parser.add_argument(
        "--destroy-check",
        action="store_true",
        help="Verify that lab resources have been cleanly destroyed and append teardown proof to receipt.md",
    )
    parser.add_argument(
        "--skip-orphan-audit",
        action="store_true",
        help="Skip project-wide audit_orphans.py check during --destroy-check",
    )
    parser.add_argument(
        "--receipt-path",
        type=Path,
        help="Override output path for evidence/receipt.md",
    )
    return parser


def _utc_and_local_timestamps() -> tuple[str, str]:
    now_utc = datetime.now(timezone.utc).replace(microsecond=0)
    now_local = now_utc.astimezone()
    return now_utc.isoformat(), now_local.isoformat()


def write_receipt(
    *,
    receipt_path: Path,
    lab_id: str,
    lab_title: str,
    project_id: str,
    region: str,
    results: Sequence[CheckResult],
    screenshots: Sequence[ScreenshotPrompt] = (),
) -> Path:
    receipt_path.parent.mkdir(parents=True, exist_ok=True)
    ts_utc, ts_local = _utc_and_local_timestamps()
    all_passed = bool(results) and all(r.passed for r in results)
    overall = "PASSED" if all_passed else "INCOMPLETE"

    lines: list[str] = [
        f"# Lab Completion Receipt — `{lab_id}`",
        "",
        f"- **Lab Title:** {lab_title}",
        f"- **Project ID:** `{project_id}`",
        f"- **Primary Region:** `{region}`",
        f"- **Verified At (UTC):** `{ts_utc}`",
        f"- **Verified At (Local):** `{ts_local}`",
        f"- **Overall Status:** **{overall}** ({sum(1 for r in results if r.passed)}/{len(results)} checks passed)",
        "",
        "## Automated Verification Checks",
        "",
        "| Check ID | Check | Status | Details |",
        "| --- | --- | --- | --- |",
    ]

    for res in results:
        status_badge = "PASS" if res.passed else "FAIL"
        safe_detail = res.detail.replace("\n", " ").replace("|", "\\|")
        lines.append(f"| `{res.check_id}` | {res.title} | **{status_badge}** | {safe_detail} |")

    failed = [r for r in results if not r.passed and r.hint]
    if failed:
        lines.extend(["", "## Diagnostic Nudges for Remaining Checks", ""])
        for res in failed:
            lines.append(f"- **`{res.check_id}` ({res.title}):** {res.hint}")

    if screenshots:
        lines.extend(
            [
                "",
                "## Optional Console Screenshot Checklist",
                "",
                "Save screenshots into `evidence/` using the filenames below to retain visual Console proof:",
                "",
            ]
        )
        for shot in screenshots:
            shot_file = receipt_path.parent / shot.filename
            mark = "x" if shot_file.exists() else " "
            lines.append(
                f"- [{mark}] `evidence/{shot.filename}` — *{shot.console_path}*: {shot.what_to_capture}"
            )

    lines.extend(
        [
            "",
            "## Cost-Safe Teardown Next Steps",
            "",
            "```bash",
            "cd terraform && terraform destroy",
            "cd .. && ../.venv/bin/python verify.py --destroy-check",
            "../.venv/bin/python ../_shared/audit_orphans.py",
            "```",
            "",
        ]
    )

    receipt_path.write_text("\n".join(lines), encoding="utf-8")
    return receipt_path


def append_destroy_receipt(
    *,
    receipt_path: Path,
    lab_id: str,
    project_id: str,
    destroy_results: Sequence[CheckResult],
    orphan_summary: str,
) -> Path:
    receipt_path.parent.mkdir(parents=True, exist_ok=True)
    ts_utc, ts_local = _utc_and_local_timestamps()
    all_clean = bool(destroy_results) and all(r.passed for r in destroy_results)
    status = "CLEAN TEARDOWN VERIFIED" if all_clean else "TEARDOWN INCOMPLETE"

    block: list[str] = []
    if receipt_path.exists():
        existing = receipt_path.read_text(encoding="utf-8").rstrip()
        block.extend([existing, "", "---", ""])
    else:
        block.extend([f"# Lab Teardown Receipt — `{lab_id}`", ""])

    block.extend(
        [
            "## Teardown & Orphan Audit Verification",
            "",
            f"- **Project ID:** `{project_id}`",
            f"- **Checked At (UTC):** `{ts_utc}`",
            f"- **Checked At (Local):** `{ts_local}`",
            f"- **Teardown Status:** **{status}**",
            f"- **Orphan Audit Summary:** {orphan_summary}",
            "",
            "| Check ID | Resource Teardown Check | Status | Details |",
            "| --- | --- | --- | --- |",
        ]
    )
    for res in destroy_results:
        badge = "CLEAN" if res.passed else "LINGERING"
        safe_detail = res.detail.replace("\n", " ").replace("|", "\\|")
        block.append(f"| `{res.check_id}` | {res.title} | **{badge}** | {safe_detail} |")
    block.append("")

    receipt_path.write_text("\n".join(block), encoding="utf-8")
    return receipt_path


def execute_lab_verification(
    *,
    lab_dir: Path,
    lab_id: str,
    lab_title: str,
    run_live_checks: Callable[[str, str, str, str, dict[str, Any]], Sequence[CheckResult]],
    run_destroy_checks: Callable[[str, str, str, str], Sequence[CheckResult]],
    screenshots: Sequence[ScreenshotPrompt] = (),
    argv: Sequence[str] | None = None,
) -> int:
    parser = build_arg_parser(lab_id, lab_title)
    args = parser.parse_args(argv)

    try:
        project_id = resolve_project_id(args.project)
    except RuntimeError as exc:
        print(f"ERROR: {exc}", file=sys.stderr)
        return 2

    region = resolve_region(args.region)
    zone = resolve_zone(args.zone)
    secondary_region = resolve_secondary_region(args.secondary_region)
    receipt_path = args.receipt_path or (lab_dir / "evidence" / "receipt.md")

    if args.destroy_check:
        print(f"=== [{lab_id}] Running post-destroy teardown checks in project '{project_id}' ===")
        destroy_results = list(run_destroy_checks(project_id, region, zone, secondary_region))

        orphan_summary = "Skipped (--skip-orphan-audit)"
        if not args.skip_orphan_audit:
            from _shared import audit_orphans

            report = audit_orphans.audit_project(
                project_id=project_id,
                regions=[region, secondary_region],
            )
            orphan_clean = len(report.orphans) == 0
            if orphan_clean:
                orphan_summary = f"0 orphaned ace-labs resources across {report.categories_checked} checked categories."
            else:
                orphan_summary = f"{len(report.orphans)} lingering resource(s) detected across project."
            destroy_results.append(
                CheckResult(
                    check_id="orphan-audit",
                    title="Project-wide orphan resource audit",
                    passed=orphan_clean,
                    detail=orphan_summary,
                    hint="Run `../.venv/bin/python ../_shared/audit_orphans.py` to inspect lingering items.",
                )
            )

        for res in destroy_results:
            icon = "[CLEAN]" if res.passed else "[LINGERING]"
            print(f"  {icon} {res.check_id}: {res.title} — {res.detail}")

        append_destroy_receipt(
            receipt_path=receipt_path,
            lab_id=lab_id,
            project_id=project_id,
            destroy_results=destroy_results,
            orphan_summary=orphan_summary,
        )
        print(f"\nUpdated teardown receipt: {receipt_path}")
        return 0 if all(r.passed for r in destroy_results) else 1

    print(f"=== [{lab_id}] Verifying '{lab_title}' in project '{project_id}' ({region}) ===")
    tf_outputs = load_terraform_outputs(lab_dir / "terraform")
    results = list(run_live_checks(project_id, region, zone, secondary_region, tf_outputs))

    for res in results:
        icon = "[PASS]" if res.passed else "[FAIL]"
        print(f"  {icon} {res.check_id}: {res.title} — {res.detail}")
        if not res.passed and res.hint:
            print(f"         Hint: {res.hint}")

    write_receipt(
        receipt_path=receipt_path,
        lab_id=lab_id,
        lab_title=lab_title,
        project_id=project_id,
        region=region,
        results=results,
        screenshots=screenshots,
    )
    print(f"\nReceipt written to: {receipt_path}")

    all_passed = bool(results) and all(r.passed for r in results)
    if all_passed and screenshots:
        print("\nOptional Console Screenshots (save under evidence/ before tearing down):")
        for shot in screenshots:
            print(f"  - evidence/{shot.filename}: {shot.console_path} ({shot.what_to_capture})")
    if all_passed:
        print("\nAll checks PASSED! Remember to tear down resources immediately when finished:")
        print("  cd terraform && terraform destroy")
        return 0

    print("\nVerification INCOMPLETE — resolve the failed checks above and re-run verify.py.")
    return 1
