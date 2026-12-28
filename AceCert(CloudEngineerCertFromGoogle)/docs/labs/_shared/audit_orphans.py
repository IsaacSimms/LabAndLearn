#!/usr/bin/env python3
"""Audit a GCP project for lingering resources created by the ACE Hands-On Labs suite."""

from __future__ import annotations

import argparse
from dataclasses import asdict, dataclass, field
import json
from pathlib import Path
import sys
from typing import Any, Sequence

LABS_ROOT = Path(__file__).resolve().parent.parent
if str(LABS_ROOT) not in sys.path:
    sys.path.insert(0, str(LABS_ROOT))

from _shared.verify_common import (  # noqa: E402
    CommandResponse,
    resolve_project_id,
    resolve_region,
    resolve_secondary_region,
    run_cli,
    run_gcloud,
)

DEFAULT_PREFIXES = (
    "ace-lab",
    "lab-01",
    "lab-02",
    "lab-03",
    "lab-04",
    "lab-05",
    "lab-06",
    "lab-07",
    "lab-08",
)


@dataclass
class OrphanResource:
    category: str
    name: str
    location: str
    match_reason: str


@dataclass
class AuditReport:
    project_id: str
    categories_checked: int = 0
    orphans: list[OrphanResource] = field(default_factory=list)
    skipped_categories: list[str] = field(default_factory=list)
    notes: list[str] = field(default_factory=list)


def _extract_labels(item: dict[str, Any]) -> dict[str, str]:
    for key in ("labels", "userLabels"):
        raw = item.get(key)
        if isinstance(raw, dict):
            return {str(k): str(v) for k, v in raw.items()}
    nested_meta = item.get("metadata")
    if isinstance(nested_meta, dict) and isinstance(nested_meta.get("labels"), dict):
        return {str(k): str(v) for k, v in nested_meta["labels"].items()}
    nested_res = item.get("resource")
    if isinstance(nested_res, dict) and isinstance(nested_res.get("labels"), dict):
        return {str(k): str(v) for k, v in nested_res["labels"].items()}
    return {}


def _extract_name(item: dict[str, Any]) -> str:
    for key in ("name", "id", "storage_url"):
        val = item.get(key)
        if isinstance(val, str) and val:
            cleaned = val.rstrip("/")
            if cleaned.startswith("gs://"):
                return cleaned[5:]
            return cleaned.split("/")[-1]
    meta = item.get("metadata")
    if isinstance(meta, dict) and isinstance(meta.get("name"), str):
        return meta["name"]
    return ""


def _extract_location(item: dict[str, Any], default: str = "global") -> str:
    for key in ("zone", "region", "location", "locationId"):
        val = item.get(key)
        if isinstance(val, str) and val:
            return val.rstrip("/").split("/")[-1]
    meta = item.get("metadata")
    if isinstance(meta, dict) and isinstance(meta.get("labels"), dict):
        loc = meta["labels"].get("cloud.googleapis.com/location")
        if isinstance(loc, str) and loc:
            return loc
    return default


def _matches_lab(item: dict[str, Any], prefixes: Sequence[str]) -> tuple[bool, str]:
    labels = _extract_labels(item)
    if labels.get("managed-by") == "ace-labs" or labels.get("managed_by") == "ace-labs":
        lab_tag = labels.get("lab", "ace-labs")
        return True, f"label managed-by=ace-labs (lab={lab_tag})"

    name = _extract_name(item).lower()
    for prefix in prefixes:
        if name.startswith(prefix.lower()):
            return True, f"name prefix '{prefix}'"
    return False, ""


def _is_api_disabled_or_empty(resp: CommandResponse) -> bool:
    err = resp.stderr.lower()
    markers = (
        "has not been used in project",
        "is disabled",
        "api has not been enabled",
        "accessnotconfigured",
        "not_found",
        "404",
    )
    return any(m in err for m in markers)


def _scan_gcloud_list(
    report: AuditReport,
    *,
    category: str,
    args: Sequence[str],
    project_id: str,
    prefixes: Sequence[str],
    default_location: str = "global",
) -> None:
    resp = run_gcloud(args, project=project_id, expect_json=True)
    if resp.returncode != 0:
        if _is_api_disabled_or_empty(resp):
            report.skipped_categories.append(f"{category} (API not enabled)")
            return
        report.skipped_categories.append(f"{category} (query error: {resp.stderr.strip()[:120]})")
        return

    report.categories_checked += 1
    items = resp.parsed_json if isinstance(resp.parsed_json, list) else []
    for item in items:
        if not isinstance(item, dict):
            continue
        matched, reason = _matches_lab(item, prefixes)
        if matched:
            report.orphans.append(
                OrphanResource(
                    category=category,
                    name=_extract_name(item),
                    location=_extract_location(item, default=default_location),
                    match_reason=reason,
                )
            )


def _scan_routers_and_nats(
    report: AuditReport,
    *,
    project_id: str,
    prefixes: Sequence[str],
) -> None:
    resp = run_gcloud(["compute", "routers", "list"], project=project_id, expect_json=True)
    if resp.returncode != 0:
        if _is_api_disabled_or_empty(resp):
            report.skipped_categories.append("Cloud Routers & NAT (API not enabled)")
        else:
            report.skipped_categories.append(f"Cloud Routers & NAT (query error: {resp.stderr.strip()[:120]})")
        return

    report.categories_checked += 1
    routers = resp.parsed_json if isinstance(resp.parsed_json, list) else []
    for router in routers:
        if not isinstance(router, dict):
            continue
        matched, reason = _matches_lab(router, prefixes)
        r_name = _extract_name(router)
        r_region = _extract_location(router)
        nats = router.get("nats") if isinstance(router.get("nats"), list) else []
        if matched:
            nat_suffix = f" (+ {len(nats)} Cloud NAT)" if nats else ""
            report.orphans.append(
                OrphanResource(
                    category=f"Cloud Router{nat_suffix}",
                    name=r_name,
                    location=r_region,
                    match_reason=reason,
                )
            )
        else:
            for nat in nats:
                if isinstance(nat, dict):
                    nat_name = str(nat.get("name", ""))
                    if any(nat_name.lower().startswith(p.lower()) for p in prefixes):
                        report.orphans.append(
                            OrphanResource(
                                category="Cloud NAT",
                                name=f"{r_name}/{nat_name}",
                                location=r_region,
                                match_reason="NAT name prefix match",
                            )
                        )


def _scan_bigquery_datasets(
    report: AuditReport,
    *,
    project_id: str,
    prefixes: Sequence[str],
) -> None:
    resp = run_cli(
        ["bq", "ls", "--format=prettyjson", f"--project_id={project_id}"],
        expect_json=True,
        timeout=30,
    )
    if resp.returncode != 0:
        if resp.returncode == 127 or _is_api_disabled_or_empty(resp):
            report.skipped_categories.append("BigQuery Datasets (bq absent or API disabled)")
        else:
            report.skipped_categories.append(f"BigQuery Datasets (query error: {resp.stderr.strip()[:120]})")
        return

    report.categories_checked += 1
    datasets = resp.parsed_json if isinstance(resp.parsed_json, list) else []
    for ds in datasets:
        if not isinstance(ds, dict):
            continue
        ref = ds.get("datasetReference") if isinstance(ds.get("datasetReference"), dict) else {}
        ds_id = str(ref.get("datasetId", ""))
        labels = _extract_labels(ds)
        if labels.get("managed-by") == "ace-labs" or labels.get("managed_by") == "ace-labs":
            report.orphans.append(
                OrphanResource(
                    category="BigQuery Dataset",
                    name=ds_id,
                    location=str(ds.get("location", "US")),
                    match_reason="label managed-by=ace-labs",
                )
            )
        elif any(ds_id.lower().startswith(p.lower().replace("-", "_")) or ds_id.lower().startswith(p.lower()) for p in prefixes):
            report.orphans.append(
                OrphanResource(
                    category="BigQuery Dataset",
                    name=ds_id,
                    location=str(ds.get("location", "US")),
                    match_reason="dataset name prefix match",
                )
            )


def audit_project(
    *,
    project_id: str,
    regions: Sequence[str] = ("us-central1", "us-east1"),
    prefixes: Sequence[str] = DEFAULT_PREFIXES,
) -> AuditReport:
    report = AuditReport(project_id=project_id)
    unique_regions = list(dict.fromkeys(r for r in regions if r))

    scans: list[tuple[str, list[str], str]] = [
        ("Compute Engine VM", ["compute", "instances", "list"], "zonal"),
        ("Compute Engine Disk", ["compute", "disks", "list"], "zonal"),
        ("Compute Engine Snapshot", ["compute", "snapshots", "list"], "global"),
        ("Compute Engine Static IP", ["compute", "addresses", "list"], "global"),
        ("Compute Forwarding Rule", ["compute", "forwarding-rules", "list"], "global"),
        ("Cloud Run Service", ["run", "services", "list", "--platform=managed"], "regional"),
        ("GKE Cluster", ["container", "clusters", "list"], "regional"),
        ("Cloud SQL Instance", ["sql", "instances", "list"], "regional"),
        ("Cloud Storage Bucket", ["storage", "buckets", "list"], "multi/dual/regional"),
        ("Pub/Sub Topic", ["pubsub", "topics", "list"], "global"),
        ("Pub/Sub Subscription", ["pubsub", "subscriptions", "list"], "global"),
        ("Firestore Database", ["firestore", "databases", "list"], "regional"),
    ]

    for category, cmd_args, default_loc in scans:
        _scan_gcloud_list(
            report,
            category=category,
            args=cmd_args,
            project_id=project_id,
            prefixes=prefixes,
            default_location=default_loc,
        )

    _scan_routers_and_nats(report, project_id=project_id, prefixes=prefixes)

    for reg in unique_regions:
        _scan_gcloud_list(
            report,
            category=f"Artifact Registry Repo ({reg})",
            args=["artifacts", "repositories", "list", f"--location={reg}"],
            project_id=project_id,
            prefixes=prefixes,
            default_location=reg,
        )

    _scan_bigquery_datasets(report, project_id=project_id, prefixes=prefixes)

    report.notes.append(
        "Note: Empty Cloud KMS KeyRings (Lab 06) cannot be deleted in GCP by design and incur $0 cost once key versions are scheduled for destruction."
    )
    return report


def main(argv: Sequence[str] | None = None) -> int:
    parser = argparse.ArgumentParser(
        description="Audit active GCP project for lingering ACE lab resources (`managed-by=ace-labs` or lab prefixes)."
    )
    parser.add_argument("--project", help="GCP Project ID (defaults to PROJECT_ID env or gcloud config)")
    parser.add_argument("--region", help="Primary region to scan for regional repos (default: us-central1)")
    parser.add_argument("--secondary-region", help="Secondary region to scan (default: us-east1)")
    parser.add_argument("--json", action="store_true", help="Emit JSON report")
    args = parser.parse_args(argv)

    try:
        project_id = resolve_project_id(args.project)
    except RuntimeError as exc:
        print(f"ERROR: {exc}", file=sys.stderr)
        return 2

    region = resolve_region(args.region)
    secondary = resolve_secondary_region(args.secondary_region)
    report = audit_project(project_id=project_id, regions=[region, secondary])

    if args.json:
        print(json.dumps(asdict(report), indent=2))
    else:
        print(f"=== ACE Labs Orphan Resource Audit (Project: {report.project_id}) ===")
        print(f"Categories checked: {report.categories_checked}")
        if report.skipped_categories:
            print(f"Categories skipped: {len(report.skipped_categories)} ({', '.join(report.skipped_categories)})")
        if not report.orphans:
            print("\n[CLEAN] Zero orphaned `managed-by=ace-labs` or lab-prefixed billable resources found.")
        else:
            print(f"\n[WARNING] Found {len(report.orphans)} lingering resource(s):")
            for item in report.orphans:
                print(f"  - [{item.category}] {item.name} ({item.location}) — matched via {item.match_reason}")
        for note in report.notes:
            print(f"\n{note}")

    return 0 if not report.orphans else 1


if __name__ == "__main__":
    raise SystemExit(main())
