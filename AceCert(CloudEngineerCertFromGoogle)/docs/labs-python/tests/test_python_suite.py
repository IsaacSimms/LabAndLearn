"""Mocked unit tests for docs/labs-python/_shared/ and all 8 Python labs."""

from __future__ import annotations

import base64
import json
from pathlib import Path
import threading
from typing import Any
import urllib.error
import urllib.request

from google.api_core.exceptions import BadRequest, Forbidden
from google.auth.exceptions import RefreshError
import pytest

from _shared import audit_orphans, verify_common
from _shared.verify_common import CheckResult, CommandResponse, ScreenshotPrompt
from tests.conftest import LABS_ROOT, load_module_from_path

lab01_probe = load_module_from_path("py_lab01_probe", LABS_ROOT / "lab-01-iam-sa-impersonation/app/iam_probe.py")
lab01_verify = load_module_from_path("py_lab01_verify", LABS_ROOT / "lab-01-iam-sa-impersonation/verify.py")
lab02_server = load_module_from_path("py_lab02_server", LABS_ROOT / "lab-02-vpc-firewalls-nat-iap/app/server.py")
lab02_verify = load_module_from_path("py_lab02_verify", LABS_ROOT / "lab-02-vpc-firewalls-nat-iap/verify.py")
lab03_server = load_module_from_path("py_lab03_server", LABS_ROOT / "lab-03-compute-mig-lb-failover/app/status_server.py")
lab03_verify = load_module_from_path("py_lab03_verify", LABS_ROOT / "lab-03-compute-mig-lb-failover/verify.py")
lab04_ingest = load_module_from_path("py_lab04_ingest", LABS_ROOT / "lab-04-cloud-run-eventarc-pubsub/app/ingest_api/main.py")
lab04_worker = load_module_from_path("py_lab04_worker", LABS_ROOT / "lab-04-cloud-run-eventarc-pubsub/app/event_worker/main.py")
lab04_verify = load_module_from_path("py_lab04_verify", LABS_ROOT / "lab-04-cloud-run-eventarc-pubsub/verify.py")
lab05_reader = load_module_from_path("py_lab05_reader", LABS_ROOT / "lab-05-gke-kubectl-workload-identity/app/gcs_reader/main.py")
lab05_verify = load_module_from_path("py_lab05_verify", LABS_ROOT / "lab-05-gke-kubectl-workload-identity/verify.py")
lab06_ops = load_module_from_path("py_lab06_ops", LABS_ROOT / "lab-06-storage-gcs-kms-lifecycle/app/gcs_ops.py")
lab06_verify = load_module_from_path("py_lab06_verify", LABS_ROOT / "lab-06-storage-gcs-kms-lifecycle/verify.py")
lab07_ops = load_module_from_path("py_lab07_ops", LABS_ROOT / "lab-07-databases-cloudsql-firestore-bigquery/app/data_ops.py")
lab07_verify = load_module_from_path("py_lab07_verify", LABS_ROOT / "lab-07-databases-cloudsql-firestore-bigquery/verify.py")
lab08_traced = load_module_from_path("py_lab08_traced", LABS_ROOT / "lab-08-observability-logging-monitoring-peering/app/traced_api/main.py")
lab08_load = load_module_from_path("py_lab08_load", LABS_ROOT / "lab-08-observability-logging-monitoring-peering/app/load_gen.py")
lab08_verify = load_module_from_path("py_lab08_verify", LABS_ROOT / "lab-08-observability-logging-monitoring-peering/verify.py")


def test_shared_verify_and_orphan_auditor(tmp_path: Path, monkeypatch: pytest.MonkeyPatch) -> None:
    monkeypatch.setattr(verify_common, "load_terraform_outputs", lambda _: {})
    monkeypatch.setattr(audit_orphans, "audit_project", lambda project_id, regions: audit_orphans.AuditReport(project_id=project_id, categories_checked=14))
    rc = verify_common.execute_lab_verification(
        lab_dir=tmp_path,
        lab_id="lab-py",
        lab_title="Python Suite Test",
        run_live_checks=lambda *a: [CheckResult("c1", "ok", True, "ok")],
        run_destroy_checks=lambda *a: [CheckResult("d1", "clean", True, "clean")],
        screenshots=[ScreenshotPrompt("s.png", "Console", "Capture")],
        argv=["--project", "p"],
    )
    assert rc == 0
    assert verify_common.execute_lab_verification(
        lab_dir=tmp_path,
        lab_id="lab-py",
        lab_title="Python Suite Test",
        run_live_checks=lambda *a: [],
        run_destroy_checks=lambda *a: [CheckResult("d1", "clean", True, "clean")],
        argv=["--project", "p", "--destroy-check"],
    ) == 0


def test_labs_01_to_04_apps_and_verifiers(monkeypatch: pytest.MonkeyPatch) -> None:
    def fail_factory(sa: str) -> Any:
        raise RefreshError("denied")

    assert not all(o.passed for o in lab01_probe.run_probes(project_id="p", bucket_name="b", secret_id="s", reader_sa="r", writer_sa="w", session_factory=fail_factory))

    s2 = lab02_server.create_server("127.0.0.1", 0)
    t2 = threading.Thread(target=s2.serve_forever, daemon=True)
    t2.start()
    try:
        with urllib.request.urlopen(f"http://127.0.0.1:{s2.server_address[1]}/healthz", timeout=5) as r:
            assert r.status == 200
    finally:
        s2.shutdown()
        s2.server_close()

    st3 = lab03_server.HealthState(initial_healthy=True, version="v2")
    s3, _ = lab03_server.create_server("127.0.0.1", 0, state=st3)
    t3 = threading.Thread(target=s3.serve_forever, daemon=True)
    t3.start()
    try:
        urllib.request.urlopen(urllib.request.Request(f"http://127.0.0.1:{s3.server_address[1]}/toggle-health", method="POST"), timeout=5)
        with pytest.raises(urllib.error.HTTPError):
            urllib.request.urlopen(f"http://127.0.0.1:{s3.server_address[1]}/healthz", timeout=5)
    finally:
        s3.shutdown()
        s3.server_close()

    wc = lab04_worker.create_app().test_client()
    b64 = base64.b64encode(b'{"order_id":"1"}').decode("ascii")
    assert wc.post("/pubsub", json={"message": {"data": b64, "messageId": "1"}}).status_code == 200

    for mod in (lab01_verify, lab02_verify, lab03_verify, lab04_verify):
        monkeypatch.setattr(mod, "run_gcloud", lambda args, project=None, **kw: CommandResponse(0, "[]", "", []))
        assert all(c.passed for c in mod.run_destroy_checks("p", "us-central1", "us-central1-a", "us-east1"))


def test_labs_05_to_08_apps_and_verifiers(monkeypatch: pytest.MonkeyPatch) -> None:
    class DenyClient:
        def bucket(self, name: str) -> Any:
            raise Forbidden("403")

    assert lab05_reader.probe_gcs_object("b", "o", DenyClient)["status_code"] == 403

    with pytest.raises(ValueError):
        lab07_ops.seed_and_query_firestore(project_id="p", database_id="(default)")

    tc = lab08_traced.create_app(trace_writer=lambda p, s: True).test_client()
    assert tc.get("/checkout?delay_ms=1&inject_error=true").status_code == 500
    summary = lab08_load.generate_traffic(base_url="https://x.run.app", id_token="tok", normal_count=1, error_count=1, send_fn=lambda u, h: (500, "{}") if "inject_error" in u else (200, "{}"))
    assert summary.ok_requests == 1 and summary.error_requests == 1

    for mod in (lab05_verify, lab06_verify, lab07_verify, lab08_verify):
        monkeypatch.setattr(mod, "run_gcloud", lambda args, project=None, **kw: CommandResponse(0, "[]", "", []))
        assert all(c.passed for c in mod.run_destroy_checks("p", "us-central1", "us-central1-a", "us-east1"))
