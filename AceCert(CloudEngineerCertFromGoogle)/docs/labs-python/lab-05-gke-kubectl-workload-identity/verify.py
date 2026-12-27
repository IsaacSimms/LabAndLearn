#!/usr/bin/env python3
"""Automated verification and teardown checks for Lab 05 (GKE Standard & Workload Identity)."""

from __future__ import annotations

import json
from pathlib import Path
import sys
from typing import Any

LAB_DIR = Path(__file__).resolve().parent
LABS_ROOT = LAB_DIR.parent
if str(LABS_ROOT) not in sys.path:
    sys.path.insert(0, str(LABS_ROOT))

from _shared.verify_common import CheckResult, ScreenshotPrompt, execute_lab_verification, run_cli, run_gcloud  # noqa: E402

LAB_ID = "lab-05-gke-kubectl-workload-identity"
LAB_TITLE = "GKE Standard, Two-Way Workload Identity Federation Handshake, HPA & kubectl Ops"
SCREENSHOTS = [
    ScreenshotPrompt("01-gke-workload-identity-cluster.png", "Kubernetes Engine -> Clusters", "Workload Identity enabled"),
    ScreenshotPrompt("02-gke-workloads-and-hpa.png", "Kubernetes Engine -> Workloads", "Running Pods & HPA"),
]


def _find_by_prefix(items: Any, prefix: str) -> dict[str, Any] | None:
    if isinstance(items, list):
        for item in items:
            if isinstance(item, dict) and str(item.get("name", "")).split("/")[-1].startswith(prefix):
                return item
    return None


def run_live_checks(project_id: str, region: str, zone: str, secondary_region: str, tf_outputs: dict[str, Any]) -> list[CheckResult]:
    cl_resp = run_gcloud(["container", "clusters", "list"], project=project_id)
    cluster = _find_by_prefix(cl_resp.parsed_json, str(tf_outputs.get("cluster_name") or "ace-lab-05-gke-"))
    if not cluster:
        return [CheckResult("gke-cluster", "GKE Standard cluster", False, "Missing")]

    wp = str(cluster.get("workloadIdentityConfig", {}).get("workloadPool", ""))
    gke_meta = any(isinstance(p, dict) and p.get("config", {}).get("workloadMetadataConfig", {}).get("mode") == "GKE_METADATA" for p in (cluster.get("nodePools") or []))

    app_gsa = str(tf_outputs.get("app_gsa_email", ""))
    if not app_gsa:
        sa_resp = run_gcloud(["iam", "service-accounts", "list"], project=project_id)
        for sa in (sa_resp.parsed_json or []):
            if isinstance(sa, dict) and str(sa.get("email", "")).startswith("ace-lab-05-app-"):
                app_gsa = str(sa["email"])
                break

    expected_wif = f"serviceAccount:{project_id}.svc.id.goog[lab-app/app-ksa]"
    gsa_pol = run_gcloud(["iam", "service-accounts", "get-iam-policy", app_gsa], project=project_id) if app_gsa else None
    iam_half = any(
        isinstance(b, dict) and b.get("role") == "roles/iam.workloadIdentityUser" and expected_wif in [str(m) for m in (b.get("members") or [])]
        for b in (((gsa_pol.parsed_json if gsa_pol else {}) or {}).get("bindings") or [])
    )

    ksa_resp = run_cli(["kubectl", "get", "serviceaccount", "app-ksa", "-n", "lab-app", "-o", "json"], expect_json=True, timeout=25)
    ann_gsa = str((((ksa_resp.parsed_json or {}).get("metadata") or {}).get("annotations") or {}).get("iam.gke.io/gcp-service-account", ""))

    sec_resp = run_cli(["kubectl", "get", "secrets", "-n", "lab-app", "-o", "json"], expect_json=True, timeout=20)
    opaque = [s for s in ((sec_resp.parsed_json or {}).get("items") or []) if isinstance(s, dict) and str(s.get("type", "")) == "Opaque"]

    dep_resp = run_cli(["kubectl", "get", "deployment", "gcs-reader", "-n", "lab-app", "-o", "json"], expect_json=True, timeout=25)
    ready = int(((dep_resp.parsed_json or {}).get("status") or {}).get("readyReplicas", 0) or 0)
    hpa_resp = run_cli(["kubectl", "get", "hpa", "-n", "lab-app", "-o", "json"], expect_json=True, timeout=20)
    hpas = ((hpa_resp.parsed_json or {}).get("items") or [])
    svc_resp = run_cli(["kubectl", "get", "service", "gcs-reader-svc", "-n", "lab-app", "-o", "json"], expect_json=True, timeout=20)

    logs_resp = run_cli(["kubectl", "logs", "-n", "lab-app", "-l", "app=gcs-reader", "--tail=30"], expect_json=False, timeout=25)
    wif_ok = False
    for line in logs_resp.stdout.splitlines():
        line = line.strip()
        if line.startswith("{"):
            try:
                entry = json.loads(line)
                if entry.get("event") == "wif_gcs_read_ok" and entry.get("gcs_access") is True:
                    wif_ok = True
                    break
            except json.JSONDecodeError:
                pass

    return [
        CheckResult("gke-cluster", "Workload Identity cluster", wp == f"{project_id}.svc.id.goog" and gke_meta, wp),
        CheckResult("wif-iam-binding", "WIF Half #1 IAM", iam_half, str(iam_half)),
        CheckResult("wif-ksa-annotation", "WIF Half #2 KSA", ksa_resp.returncode == 0 and bool(app_gsa) and ann_gsa == app_gsa, ann_gsa),
        CheckResult("zero-k8s-json-keys", "Zero Opaque Secrets", sec_resp.returncode == 0 and len(opaque) == 0, str(len(opaque))),
        CheckResult("kubectl-scaling-hpa-svc", "Scaled >=2 + HPA + Service", ready >= 2 and len(hpas) >= 1 and svc_resp.returncode == 0, f"ready={ready}"),
        CheckResult("pod-gcs-read-200", "Pod GCS 200 read", wif_ok, str(wif_ok)),
    ]


def run_destroy_checks(project_id: str, region: str, zone: str, secondary_region: str) -> list[CheckResult]:
    cl_resp = run_gcloud(["container", "clusters", "list"], project=project_id)
    clusters = [c for c in (cl_resp.parsed_json or []) if isinstance(c, dict) and str(c.get("name", "")).startswith("ace-lab-05-")]
    ar_resp = run_gcloud(["artifacts", "repositories", "list", f"--location={region}"], project=project_id)
    repos = [r for r in (ar_resp.parsed_json or []) if isinstance(r, dict) and str(r.get("name", "")).split("/")[-1].startswith("ace-lab-05-")]
    b_resp = run_gcloud(["storage", "buckets", "list"], project=project_id)
    buckets = [b for b in (b_resp.parsed_json or []) if isinstance(b, dict) and "ace-lab-05-" in str(b.get("storage_url", b.get("name", "")))]
    return [
        CheckResult("destroy-gke", "GKE deleted", len(clusters) == 0, "Clean"),
        CheckResult("destroy-ar", "AR deleted", len(repos) == 0, "Clean"),
        CheckResult("destroy-gcs", "GCS deleted", len(buckets) == 0, "Clean"),
    ]


if __name__ == "__main__":
    raise SystemExit(execute_lab_verification(lab_dir=LAB_DIR, lab_id=LAB_ID, lab_title=LAB_TITLE, run_live_checks=run_live_checks, run_destroy_checks=run_destroy_checks, screenshots=SCREENSHOTS))
