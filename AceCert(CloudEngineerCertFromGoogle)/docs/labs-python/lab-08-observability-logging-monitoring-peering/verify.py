#!/usr/bin/env python3
"""Automated verification and teardown checks for Lab 08 (Observability & VPC Peering)."""

from __future__ import annotations

from pathlib import Path
import sys
from typing import Any

LAB_DIR = Path(__file__).resolve().parent
LABS_ROOT = LAB_DIR.parent
if str(LABS_ROOT) not in sys.path:
    sys.path.insert(0, str(LABS_ROOT))

from _shared.verify_common import CheckResult, ScreenshotPrompt, execute_lab_verification, run_gcloud  # noqa: E402

LAB_ID = "lab-08-observability-logging-monitoring-peering"
LAB_TITLE = "VPC Network Peering, Ops Agent, Cloud Trace, Log Router Sinks, Log Metrics & Alerting"
SCREENSHOTS = [
    ScreenshotPrompt("01-cloud-trace-waterfall.png", "Trace -> Trace Explorer", "Waterfall child spans"),
    ScreenshotPrompt("02-monitoring-alert-and-vpc-peering.png", "Monitoring -> Alerting", "Checkout Error Spike policy"),
]


def _find_by_prefix(items: Any, prefix: str) -> dict[str, Any] | None:
    if isinstance(items, list):
        for item in items:
            if isinstance(item, dict):
                raw = str(item.get("name", "")) or str((item.get("metadata") or {}).get("name", ""))
                if raw.split("/")[-1].startswith(prefix):
                    return item
    return None


def run_live_checks(project_id: str, region: str, zone: str, secondary_region: str, tf_outputs: dict[str, Any]) -> list[CheckResult]:
    net_resp = run_gcloud(["compute", "networks", "list"], project=project_id)
    vpc_alpha = _find_by_prefix(net_resp.parsed_json, str(tf_outputs.get("vpc_alpha_name") or "ace-lab-08-alpha-"))
    vpc_beta = _find_by_prefix(net_resp.parsed_json, str(tf_outputs.get("vpc_beta_name") or "ace-lab-08-beta-"))
    if not vpc_alpha or not vpc_beta:
        return [CheckResult("vpc-peering-active", "Two-way VPC Peering ACTIVE", False, "Missing VPCs")]

    a_active = any(isinstance(p, dict) and p.get("state") == "ACTIVE" for p in (vpc_alpha.get("peerings") or []))
    b_active = any(isinstance(p, dict) and p.get("state") == "ACTIVE" for p in (vpc_beta.get("peerings") or []))

    vm_resp = run_gcloud(["compute", "instances", "list"], project=project_id)
    ops_vm = _find_by_prefix(vm_resp.parsed_json, str(tf_outputs.get("ops_vm_name") or "ace-lab-08-ops-vm-"))
    peer_vm = _find_by_prefix(vm_resp.parsed_json, str(tf_outputs.get("peer_vm_name") or "ace-lab-08-peer-vm-"))
    peer_ip = str(tf_outputs.get("peer_vm_internal_ip") or ((peer_vm or {}).get("networkInterfaces", [{}])[0].get("networkIP", "") if peer_vm else ""))

    probe_ok = False
    if ops_vm and peer_ip:
        ops_zone = str(ops_vm.get("zone", zone)).split("/")[-1]
        ssh_resp = run_gcloud(["compute", "ssh", str(ops_vm["name"]), f"--zone={ops_zone}", "--tunnel-through-iap", f"--command=systemctl is-active google-cloud-ops-agent && curl -fsS --max-time 8 http://{peer_ip}:8080/ping"], project=project_id, expect_json=False, timeout=45)
        lines = [ln.strip() for ln in ssh_resp.stdout.strip().splitlines() if ln.strip()]
        probe_ok = ssh_resp.returncode == 0 and len(lines) >= 1 and lines[0] == "active" and any("reachable" in ln for ln in lines)

    sink = _find_by_prefix(run_gcloud(["logging", "sinks", "list"], project=project_id).parsed_json, str(tf_outputs.get("log_sink_name") or "ace-lab-08-error-sink-"))
    metric = _find_by_prefix(run_gcloud(["logging", "metrics", "list"], project=project_id).parsed_json, str(tf_outputs.get("log_metric_name") or "ace_lab_08_checkout_errors_"))
    policies = run_gcloud(["alpha", "monitoring", "policies", "list"], project=project_id).parsed_json or []
    has_policy = any(isinstance(p, dict) and "ACE Lab 08 Checkout Error Spike" in str(p.get("displayName", "")) for p in policies)

    logs = run_gcloud(["logging", "read", 'resource.type="cloud_run_revision" AND jsonPayload.component="ace-lab-08-traced-api"', "--limit=15"], project=project_id).parsed_json or []
    traced_ok = any(isinstance(e, dict) and e.get("jsonPayload", {}).get("event") == "checkout_succeeded" and bool(e.get("trace")) for e in logs)
    err_cnt = sum(1 for e in logs if isinstance(e, dict) and e.get("jsonPayload", {}).get("event") == "injected_checkout_failure")

    return [
        CheckResult("vpc-peering-active", "Two-way VPC Peering ACTIVE", a_active and b_active, f"{a_active}/{b_active}"),
        CheckResult("cross-vpc-ops-probe", "Ops Agent + cross-VPC HTTP", probe_ok, str(probe_ok)),
        CheckResult("observability-plumbing", "Sink, Metric & Alert Policy", bool(sink) and bool(metric) and has_policy, "Checked"),
        CheckResult("traced-and-error-logs", "Traced INFO + >=3 ERROR logs", traced_ok and err_cnt >= 3, f"errors={err_cnt}"),
    ]


def run_destroy_checks(project_id: str, region: str, zone: str, secondary_region: str) -> list[CheckResult]:
    vms = [v for v in (run_gcloud(["compute", "instances", "list"], project=project_id).parsed_json or []) if isinstance(v, dict) and str(v.get("name", "")).startswith("ace-lab-08-")]
    nets = [n for n in (run_gcloud(["compute", "networks", "list"], project=project_id).parsed_json or []) if isinstance(n, dict) and str(n.get("name", "")).startswith("ace-lab-08-")]
    svcs = [s for s in (run_gcloud(["run", "services", "list", f"--region={region}", "--platform=managed"], project=project_id).parsed_json or []) if isinstance(s, dict) and str(s.get("metadata", {}).get("name") or s.get("name", "")).split("/")[-1].startswith("ace-lab-08-")]
    return [
        CheckResult("destroy-vms", "VMs deleted", len(vms) == 0, "Clean"),
        CheckResult("destroy-vpcs", "VPCs deleted", len(nets) == 0, "Clean"),
        CheckResult("destroy-run", "Cloud Run deleted", len(svcs) == 0, "Clean"),
    ]


if __name__ == "__main__":
    raise SystemExit(execute_lab_verification(lab_dir=LAB_DIR, lab_id=LAB_ID, lab_title=LAB_TITLE, run_live_checks=run_live_checks, run_destroy_checks=run_destroy_checks, screenshots=SCREENSHOTS))
