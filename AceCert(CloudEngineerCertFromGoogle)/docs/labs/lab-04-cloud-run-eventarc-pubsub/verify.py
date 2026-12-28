#!/usr/bin/env python3
"""Automated verification and teardown checks for Lab 04 (Cloud Run, Pub/Sub & Eventarc)."""

from __future__ import annotations

from pathlib import Path
import sys
from typing import Any

LAB_DIR = Path(__file__).resolve().parent
LABS_ROOT = LAB_DIR.parent
if str(LABS_ROOT) not in sys.path:
    sys.path.insert(0, str(LABS_ROOT))

from _shared.verify_common import CheckResult, ScreenshotPrompt, execute_lab_verification, run_gcloud  # noqa: E402

LAB_ID = "lab-04-cloud-run-eventarc-pubsub"
LAB_TITLE = "Cloud Run Revisions, 80/20 Traffic Splitting, Pub/Sub Push DLQ & Eventarc GCS Triggers"
SCREENSHOTS = [
    ScreenshotPrompt("01-cloud-run-revisions-traffic.png", "Cloud Run -> Revisions", "80/20 split or rollback"),
    ScreenshotPrompt("02-event-worker-structured-logs.png", "Logging -> Logs Explorer", "Structured JSON logs"),
]


def _find_by_prefix(items: Any, prefix: str) -> dict[str, Any] | None:
    if isinstance(items, list):
        for item in items:
            if isinstance(item, dict):
                raw = str(item.get("name", "")) or str((item.get("metadata") or {}).get("name", ""))
                if raw.rstrip("/").split("/")[-1].startswith(prefix):
                    return item
    return None


def _service_image(svc_json: Any) -> str:
    if isinstance(svc_json, dict):
        containers = svc_json.get("spec", {}).get("template", {}).get("spec", {}).get("containers") or svc_json.get("template", {}).get("containers") or []
        if isinstance(containers, list) and containers and isinstance(containers[0], dict):
            return str(containers[0].get("image", ""))
    return ""


def run_live_checks(project_id: str, region: str, zone: str, secondary_region: str, tf_outputs: dict[str, Any]) -> list[CheckResult]:
    svc_list_resp = run_gcloud(["run", "services", "list", f"--region={region}", "--platform=managed"], project=project_id)
    ingest_item = _find_by_prefix(svc_list_resp.parsed_json, str(tf_outputs.get("ingest_service_name") or "ace-lab-04-ingest-"))
    worker_item = _find_by_prefix(svc_list_resp.parsed_json, str(tf_outputs.get("worker_service_name") or "ace-lab-04-worker-"))
    if not ingest_item or not worker_item:
        return [CheckResult("cloud-run-services", "Cloud Run services deployed", False, "Missing")]

    ingest_name = str(ingest_item.get("metadata", {}).get("name") or ingest_item.get("name")).split("/")[-1]
    worker_name = str(worker_item.get("metadata", {}).get("name") or worker_item.get("name")).split("/")[-1]
    ingest_desc = run_gcloud(["run", "services", "describe", ingest_name, f"--region={region}"], project=project_id)
    worker_desc = run_gcloud(["run", "services", "describe", worker_name, f"--region={region}"], project=project_id)
    in_img = _service_image(ingest_desc.parsed_json)
    wk_img = _service_image(worker_desc.parsed_json)
    ar_built = ("docker.pkg.dev" in in_img and "cloudrun/container/hello" not in in_img) and ("docker.pkg.dev" in wk_img and "cloudrun/container/hello" not in wk_img)

    trigger_sa = str(tf_outputs.get("trigger_sa_email", ""))
    iam_resp = run_gcloud(["run", "services", "get-iam-policy", worker_name, f"--region={region}"], project=project_id)
    has_invoker = any(
        isinstance(b, dict) and b.get("role") == "roles/run.invoker" and (
            (trigger_sa and f"serviceAccount:{trigger_sa}" in [str(m) for m in (b.get("members") or [])])
            or any("ace-lab-04-trig-" in str(m) for m in (b.get("members") or []))
        )
        for b in ((iam_resp.parsed_json or {}).get("bindings") or [])
    )

    trig_resp = run_gcloud(["eventarc", "triggers", "list", f"--location={region}"], project=project_id)
    trig = _find_by_prefix(trig_resp.parsed_json, "ace-lab-04-gcs-trig-")

    rev_resp = run_gcloud(["run", "revisions", "list", f"--service={ingest_name}", f"--region={region}"], project=project_id)
    revs = rev_resp.parsed_json if isinstance(rev_resp.parsed_json, list) else []
    svc_obj = ingest_desc.parsed_json if isinstance(ingest_desc.parsed_json, dict) else {}
    traffic = svc_obj.get("status", {}).get("traffic") or svc_obj.get("spec", {}).get("traffic") or svc_obj.get("traffic") or []
    percents = sorted([int(t.get("percent", 0)) for t in traffic if isinstance(t, dict) and int(t.get("percent", 0)) > 0])
    pinned = any(isinstance(t, dict) and bool(t.get("revisionName") or t.get("revision")) and not t.get("latestRevision", False) for t in traffic)
    canary = any(isinstance(t, dict) and str(t.get("tag", "")) == "canary" for t in traffic)

    log_resp = run_gcloud(["logging", "read", 'resource.type="cloud_run_revision" AND jsonPayload.component="ace-lab-04-event-worker" AND jsonPayload.event="event_processed"', "--limit=10"], project=project_id)
    sources = {str(e.get("jsonPayload", {}).get("source", "")) for e in (log_resp.parsed_json or []) if isinstance(e, dict) and isinstance(e.get("jsonPayload"), dict)}

    return [
        CheckResult("cloud-build-images", "Artifact Registry images", ar_built, in_img),
        CheckResult("worker-run-invoker", "Trigger SA roles/run.invoker", has_invoker, str(has_invoker)),
        CheckResult("eventarc-trigger", "Eventarc GCS trigger", trig is not None, "Checked"),
        CheckResult("revisions-and-traffic", "Revisions & traffic split/rollback", len(revs) >= 2 and (percents == [20, 80] or pinned or canary), str(percents)),
        CheckResult("structured-event-logs", "Both event sources logged", "pubsub" in sources and "eventarc-gcs" in sources, str(sorted(sources))),
    ]


def run_destroy_checks(project_id: str, region: str, zone: str, secondary_region: str) -> list[CheckResult]:
    svc_resp = run_gcloud(["run", "services", "list", f"--region={region}", "--platform=managed"], project=project_id)
    svcs = [s for s in (svc_resp.parsed_json or []) if isinstance(s, dict) and str(s.get("metadata", {}).get("name") or s.get("name", "")).split("/")[-1].startswith("ace-lab-04-")]
    ar_resp = run_gcloud(["artifacts", "repositories", "list", f"--location={region}"], project=project_id)
    repos = [r for r in (ar_resp.parsed_json or []) if isinstance(r, dict) and str(r.get("name", "")).split("/")[-1].startswith("ace-lab-04-")]
    b_resp = run_gcloud(["storage", "buckets", "list"], project=project_id)
    buckets = [b for b in (b_resp.parsed_json or []) if isinstance(b, dict) and "ace-lab-04-" in str(b.get("storage_url", b.get("name", "")))]
    return [
        CheckResult("destroy-run", "Cloud Run deleted", len(svcs) == 0, "Clean"),
        CheckResult("destroy-ar", "Artifact Registry deleted", len(repos) == 0, "Clean"),
        CheckResult("destroy-gcs", "GCS bucket deleted", len(buckets) == 0, "Clean"),
    ]


if __name__ == "__main__":
    raise SystemExit(execute_lab_verification(lab_dir=LAB_DIR, lab_id=LAB_ID, lab_title=LAB_TITLE, run_live_checks=run_live_checks, run_destroy_checks=run_destroy_checks, screenshots=SCREENSHOTS))
