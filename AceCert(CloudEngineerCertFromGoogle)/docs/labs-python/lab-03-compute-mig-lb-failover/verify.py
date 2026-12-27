#!/usr/bin/env python3
"""Automated verification and teardown checks for Lab 03 (MIG, Global Application LB & Disk Ops)."""

from __future__ import annotations

import json
from pathlib import Path
import sys
from typing import Any

LAB_DIR = Path(__file__).resolve().parent
LABS_ROOT = LAB_DIR.parent
if str(LABS_ROOT) not in sys.path:
    sys.path.insert(0, str(LABS_ROOT))

from _shared.verify_common import (  # noqa: E402
    CheckResult,
    ScreenshotPrompt,
    execute_lab_verification,
    http_probe,
    run_gcloud,
)

LAB_ID = "lab-03-compute-mig-lb-failover"
LAB_TITLE = "Regional MIG, Global Application Load Balancer, Rolling Update & Disk Snapshot/Resize"
REQUIRED_HC_CIDRS = {"130.211.0.0/22", "35.191.0.0/16"}

SCREENSHOTS = [
    ScreenshotPrompt("01-lb-healthy-backends.png", "Network services -> Load balancing", "2/2 Healthy backends"),
    ScreenshotPrompt("02-disk-snapshot-and-resize.png", "Compute Engine -> Storage -> Snapshots", "Standard snapshot & 20GB disk"),
]


def _find_by_prefix(items: Any, prefix: str) -> dict[str, Any] | None:
    if isinstance(items, list):
        for item in items:
            if isinstance(item, dict) and str(item.get("name", "")).startswith(prefix):
                return item
    return None


def run_live_checks(project_id: str, region: str, zone: str, secondary_region: str, tf_outputs: dict[str, Any]) -> list[CheckResult]:
    results: list[CheckResult] = []
    fw_resp = run_gcloud(["compute", "firewall-rules", "list"], project=project_id)
    hc_fw = _find_by_prefix(fw_resp.parsed_json, str(tf_outputs.get("health_check_firewall_name") or "ace-lab-03-allow-hc-"))
    if not hc_fw:
        results.append(CheckResult("hc-firewall", "Health-check firewall rule", False, "Missing"))
    else:
        src_set = set(hc_fw.get("sourceRanges", []) or [])
        results.append(CheckResult("hc-firewall", "Health-check firewall CIDRs", REQUIRED_HC_CIDRS.issubset(src_set) and not hc_fw.get("disabled", False), str(sorted(src_set))))

    bs_resp = run_gcloud(["compute", "backend-services", "list", "--global"], project=project_id)
    backend = _find_by_prefix(bs_resp.parsed_json, str(tf_outputs.get("backend_service_name") or "ace-lab-03-backend-"))
    if not backend:
        results.append(CheckResult("backend-health", "Backend health", False, "Missing"))
    else:
        bh_resp = run_gcloud(["compute", "backend-services", "get-health", str(backend["name"]), "--global"], project=project_id)
        states = [
            str(hs.get("healthState", ""))
            for entry in (bh_resp.parsed_json or [])
            if isinstance(entry, dict)
            for hs in (entry.get("status", {}).get("healthStatus", []) or [])
            if isinstance(hs, dict)
        ]
        results.append(CheckResult("backend-health", "Backends HEALTHY", sum(1 for s in states if s == "HEALTHY") >= 2, str(states)))

    mig_resp = run_gcloud(["compute", "instance-groups", "managed", "list", f"--regions={region}"], project=project_id)
    mig = _find_by_prefix(mig_resp.parsed_json, str(tf_outputs.get("mig_name") or "ace-lab-03-mig-"))
    if not mig:
        results.append(CheckResult("mig-rolling-v2", "MIG on v2", False, "Missing"))
    else:
        tpl_links = [str(v.get("instanceTemplate", "")) for v in (mig.get("versions") or []) if isinstance(v, dict)]
        results.append(CheckResult("mig-rolling-v2", "MIG on v2", any("ace-lab-03-tpl-v2-" in t for t in tpl_links) and bool(mig.get("status", {}).get("isStable", True)), str(tpl_links)))

    lb_ip = str(tf_outputs.get("lb_ip_address", ""))
    if not lb_ip:
        addr_resp = run_gcloud(["compute", "addresses", "list", "--global"], project=project_id)
        addr = _find_by_prefix(addr_resp.parsed_json, "ace-lab-03-lb-ip-")
        if addr:
            lb_ip = str(addr.get("address", ""))

    if not lb_ip:
        results.append(CheckResult("lb-http-probe", "LB HTTP 200", False, "Missing"))
    else:
        seen_v: set[str] = set()
        last_code = 0
        for _ in range(4):
            code, body, _ = http_probe(f"http://{lb_ip}/", timeout=10)
            last_code = code
            if code == 200:
                try:
                    seen_v.add(str(json.loads(body).get("version", "")))
                except json.JSONDecodeError:
                    pass
        results.append(CheckResult("lb-http-probe", "LB HTTP 200 v2", last_code == 200 and "v2" in seen_v, str(seen_v)))

    disk_resp = run_gcloud(["compute", "disks", "list", f"--zones={zone}"], project=project_id)
    data_disk = _find_by_prefix(disk_resp.parsed_json, str(tf_outputs.get("data_disk_name") or "ace-lab-03-data-"))
    results.append(CheckResult("disk-resized", "Disk >= 20GB", int((data_disk or {}).get("sizeGb", 0)) >= 20, "Checked"))

    snap_resp = run_gcloud(["compute", "snapshots", "list"], project=project_id)
    lab_snaps = [
        s for s in (snap_resp.parsed_json or [])
        if isinstance(s, dict) and (str(s.get("name", "")).startswith("ace-lab-03-") or "ace-lab-03-data-" in str(s.get("sourceDisk", ""))) and s.get("status") == "READY"
    ]
    results.append(CheckResult("disk-snapshot", "Snapshot created", len(lab_snaps) >= 1, "Checked"))
    return results


def run_destroy_checks(project_id: str, region: str, zone: str, secondary_region: str) -> list[CheckResult]:
    mig_resp = run_gcloud(["compute", "instance-groups", "managed", "list", f"--regions={region}"], project=project_id)
    migs = [m.get("name") for m in (mig_resp.parsed_json or []) if isinstance(m, dict) and str(m.get("name", "")).startswith("ace-lab-03-")]
    fwd_resp = run_gcloud(["compute", "forwarding-rules", "list"], project=project_id)
    fwds = [f.get("name") for f in (fwd_resp.parsed_json or []) if isinstance(f, dict) and str(f.get("name", "")).startswith("ace-lab-03-")]
    snap_resp = run_gcloud(["compute", "snapshots", "list"], project=project_id)
    snaps = [s.get("name") for s in (snap_resp.parsed_json or []) if isinstance(s, dict) and (str(s.get("name", "")).startswith("ace-lab-03-") or "ace-lab-03-data-" in str(s.get("sourceDisk", "")))]
    return [
        CheckResult("destroy-mig", "MIG deleted", len(migs) == 0, str(migs)),
        CheckResult("destroy-lb", "Forwarding rule deleted", len(fwds) == 0, str(fwds)),
        CheckResult("destroy-snapshots", "Snapshots deleted", len(snaps) == 0, str(snaps)),
    ]


if __name__ == "__main__":
    raise SystemExit(execute_lab_verification(lab_dir=LAB_DIR, lab_id=LAB_ID, lab_title=LAB_TITLE, run_live_checks=run_live_checks, run_destroy_checks=run_destroy_checks, screenshots=SCREENSHOTS))
