#!/usr/bin/env python3
"""Automated verification and teardown checks for Lab 02 (VPC, Firewalls, Cloud NAT & IAP)."""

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
    run_gcloud,
)

LAB_ID = "lab-02-vpc-firewalls-nat-iap"
LAB_TITLE = "Custom VPC, SA Firewalls, Cloud NAT, OS Login + IAP & Live Subnet Expansion"

SCREENSHOTS = [
    ScreenshotPrompt(
        filename="01-vpc-subnets-expanded.png",
        console_path="VPC network -> VPC networks -> ace-lab-02-vpc-* -> Subnets",
        what_to_capture="frontend subnet expanded in-place to 10.20.0.0/22 with Private Google Access ON and Flow logs ON.",
    ),
    ScreenshotPrompt(
        filename="02-vpc-flow-logs-explorer.png",
        console_path="Logging -> Logs Explorer (filter: resource.type=\"gce_subnetwork\")",
        what_to_capture="Sampled VPC Flow Log JSON entries showing private 10.20.x.x VM traffic.",
    ),
]


def _find_by_prefix(items: Any, prefix: str) -> dict[str, Any] | None:
    if not isinstance(items, list):
        return None
    for item in items:
        if isinstance(item, dict) and str(item.get("name", "")).startswith(prefix):
            return item
    return None


def _vm_has_external_ip(vm: dict[str, Any]) -> bool:
    for nic in vm.get("networkInterfaces", []) or []:
        if isinstance(nic, dict):
            for ac in nic.get("accessConfigs", []) or []:
                if isinstance(ac, dict) and ac.get("natIP"):
                    return True
    return False


def _vm_metadata_value(vm: dict[str, Any], key: str) -> str:
    meta = vm.get("metadata", {})
    for entry in (meta.get("items", []) if isinstance(meta, dict) else []):
        if isinstance(entry, dict) and str(entry.get("key", "")).lower() == key.lower():
            return str(entry.get("value", ""))
    return ""


def _firewall_allows_tcp_port(fw: dict[str, Any], port: str) -> bool:
    for rule in fw.get("allowed", []) or []:
        if isinstance(rule, dict) and str(rule.get("IPProtocol", "")).lower() == "tcp":
            ports = rule.get("ports")
            if not ports or port in [str(p) for p in ports]:
                return True
    return False


def run_live_checks(project_id: str, region: str, zone: str, secondary_region: str, tf_outputs: dict[str, Any]) -> list[CheckResult]:
    results: list[CheckResult] = []
    vm_resp = run_gcloud(["compute", "instances", "list"], project=project_id)
    vms = vm_resp.parsed_json if isinstance(vm_resp.parsed_json, list) else []
    client_vm = _find_by_prefix(vms, str(tf_outputs.get("client_vm_name") or "ace-lab-02-client-"))
    api_vm = _find_by_prefix(vms, str(tf_outputs.get("api_vm_name") or "ace-lab-02-api-"))

    if not client_vm or not api_vm:
        return [CheckResult("private-vms", "Two zero-external-IP VMs running", False, "VMs not found.")]

    no_ext = (not _vm_has_external_ip(client_vm)) and (not _vm_has_external_ip(api_vm))
    running = client_vm.get("status") == "RUNNING" and api_vm.get("status") == "RUNNING"
    results.append(CheckResult("private-vms", "Two zero-external-IP VMs running", no_ext and running, "OK"))

    oslogin_val = _vm_metadata_value(client_vm, "enable-oslogin")
    results.append(CheckResult("oslogin-enabled", "OS Login enabled on client-vm", oslogin_val.strip().upper() == "TRUE", f"enable-oslogin={oslogin_val}"))

    fw_resp = run_gcloud(["compute", "firewall-rules", "list"], project=project_id)
    fws = fw_resp.parsed_json if isinstance(fw_resp.parsed_json, list) else []
    iap_fw = _find_by_prefix(fws, str(tf_outputs.get("iap_firewall_name") or "ace-lab-02-allow-iap-ssh-"))
    api_fw = _find_by_prefix(fws, str(tf_outputs.get("api_firewall_name") or "ace-lab-02-allow-api-"))

    if not iap_fw:
        results.append(CheckResult("iap-ssh-firewall", "IAP SSH rule", False, "Missing"))
    else:
        iap_ok = (not iap_fw.get("disabled", False)) and _firewall_allows_tcp_port(iap_fw, "22") and (iap_fw.get("sourceRanges") == ["35.235.240.0/20"])
        results.append(CheckResult("iap-ssh-firewall", "IAP SSH rule", iap_ok, str(iap_fw.get("sourceRanges"))))

    client_sa = str(tf_outputs.get("client_sa_email") or (client_vm.get("serviceAccounts", [{}])[0].get("email", "") if client_vm.get("serviceAccounts") else ""))
    api_sa = str(tf_outputs.get("api_sa_email") or (api_vm.get("serviceAccounts", [{}])[0].get("email", "") if api_vm.get("serviceAccounts") else ""))

    if not api_fw:
        results.append(CheckResult("sa-api-firewall", "SA inter-VM rule", False, "Missing"))
    else:
        sa_ok = (
            (not api_fw.get("disabled", False))
            and _firewall_allows_tcp_port(api_fw, "8080")
            and api_fw.get("sourceServiceAccounts") == [client_sa]
            and api_fw.get("targetServiceAccounts") == [api_sa]
            and not api_fw.get("sourceRanges")
            and not api_fw.get("targetTags")
        )
        results.append(CheckResult("sa-api-firewall", "SA inter-VM rule", sa_ok, "Checked"))

    rtr_resp = run_gcloud(["compute", "routers", "list"], project=project_id)
    lab_rtr = _find_by_prefix(rtr_resp.parsed_json, "ace-lab-02-router-")
    results.append(CheckResult("cloud-nat", "Cloud NAT active", bool(lab_rtr and lab_rtr.get("nats")), "Checked"))

    sub_resp = run_gcloud(["compute", "networks", "subnets", "list", f"--regions={region}"], project=project_id)
    fe_sub = _find_by_prefix(sub_resp.parsed_json, str(tf_outputs.get("frontend_subnet_name") or "ace-lab-02-frontend-"))
    if not fe_sub:
        results.append(CheckResult("subnet-expanded", "Subnet expanded", False, "Missing"))
    else:
        cidr = str(fe_sub.get("ipCidrRange", ""))
        plen = int(cidr.split("/")[1]) if "/" in cidr and cidr.split("/")[1].isdigit() else 32
        flow_on = bool(fe_sub.get("enableFlowLogs") or (isinstance(fe_sub.get("logConfig"), dict) and fe_sub["logConfig"].get("enable")))
        results.append(CheckResult("subnet-expanded", "Subnet expanded", plen <= 22 and flow_on and bool(fe_sub.get("privateIpGoogleAccess")), cidr))

    api_ip = str(tf_outputs.get("api_vm_internal_ip") or (api_vm.get("networkInterfaces", [{}])[0].get("networkIP", "") if api_vm.get("networkInterfaces") else ""))
    client_zone = str(client_vm.get("zone", zone)).split("/")[-1]
    ssh_resp = run_gcloud(
        ["compute", "ssh", str(client_vm["name"]), f"--zone={client_zone}", "--tunnel-through-iap", f"--command=curl -fsS --max-time 8 http://{api_ip}:8080/healthz"],
        project=project_id,
        expect_json=False,
        timeout=45,
    )
    e2e_ok = False
    if ssh_resp.returncode == 0:
        try:
            e2e_ok = json.loads(ssh_resp.stdout.strip()).get("status") == "ok"
        except json.JSONDecodeError:
            e2e_ok = False
    results.append(CheckResult("iap-e2e-probe", "Live IAP SSH probe", e2e_ok, "Checked"))
    return results


def run_destroy_checks(project_id: str, region: str, zone: str, secondary_region: str) -> list[CheckResult]:
    vm_resp = run_gcloud(["compute", "instances", "list"], project=project_id)
    vms = [v.get("name") for v in (vm_resp.parsed_json or []) if isinstance(v, dict) and str(v.get("name", "")).startswith("ace-lab-02-")]
    net_resp = run_gcloud(["compute", "networks", "list"], project=project_id)
    nets = [n.get("name") for n in (net_resp.parsed_json or []) if isinstance(n, dict) and str(n.get("name", "")).startswith("ace-lab-02-")]
    return [
        CheckResult("destroy-vms", "Lab 02 VMs deleted", len(vms) == 0, str(vms)),
        CheckResult("destroy-vpc", "Lab 02 VPC deleted", len(nets) == 0, str(nets)),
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
