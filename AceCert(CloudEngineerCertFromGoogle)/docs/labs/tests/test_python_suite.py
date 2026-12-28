"""Mocked unit tests for docs/labs/_shared/ and the 4 Python labs (01, 04, 06, 07)."""

from __future__ import annotations

import base64
from pathlib import Path
from typing import Any

from google.auth.exceptions import RefreshError
import pytest

from _shared import audit_orphans, verify_common
from _shared.verify_common import CheckResult, CommandResponse, ScreenshotPrompt
from tests.conftest import LABS_ROOT, load_module_from_path

lab01_probe = load_module_from_path("py_lab01_probe", LABS_ROOT / "lab-01-iam-sa-impersonation/app/iam_probe.py")
lab01_verify = load_module_from_path("py_lab01_verify", LABS_ROOT / "lab-01-iam-sa-impersonation/verify.py")
lab04_ingest = load_module_from_path("py_lab04_ingest", LABS_ROOT / "lab-04-cloud-run-eventarc-pubsub/app/ingest_api/main.py")
lab04_worker = load_module_from_path("py_lab04_worker", LABS_ROOT / "lab-04-cloud-run-eventarc-pubsub/app/event_worker/main.py")
lab04_verify = load_module_from_path("py_lab04_verify", LABS_ROOT / "lab-04-cloud-run-eventarc-pubsub/verify.py")
lab06_ops = load_module_from_path("py_lab06_ops", LABS_ROOT / "lab-06-storage-gcs-kms-lifecycle/app/gcs_ops.py")
lab06_verify = load_module_from_path("py_lab06_verify", LABS_ROOT / "lab-06-storage-gcs-kms-lifecycle/verify.py")
lab07_ops = load_module_from_path("py_lab07_ops", LABS_ROOT / "lab-07-databases-cloudsql-firestore-bigquery/app/data_ops.py")
lab07_verify = load_module_from_path("py_lab07_verify", LABS_ROOT / "lab-07-databases-cloudsql-firestore-bigquery/verify.py")


def test_shared_verify_and_orphan_auditor(tmp_path: Path, monkeypatch: pytest.MonkeyPatch) -> None:
    monkeypatch.setattr(verify_common, "load_terraform_outputs", lambda _: {})
    monkeypatch.setattr(
        audit_orphans,
        "audit_project",
        lambda project_id, regions: audit_orphans.AuditReport(project_id=project_id, categories_checked=14),
    )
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
    assert (
        verify_common.execute_lab_verification(
            lab_dir=tmp_path,
            lab_id="lab-py",
            lab_title="Python Suite Test",
            run_live_checks=lambda *a: [],
            run_destroy_checks=lambda *a: [CheckResult("d1", "clean", True, "clean")],
            argv=["--project", "p", "--destroy-check"],
        )
        == 0
    )


def test_python_labs_apps_and_verifiers(monkeypatch: pytest.MonkeyPatch) -> None:
    def fail_factory(sa: str) -> Any:
        raise RefreshError("denied")

    assert not all(
        o.passed
        for o in lab01_probe.run_probes(
            project_id="p",
            bucket_name="b",
            secret_id="s",
            reader_sa="r",
            writer_sa="w",
            session_factory=fail_factory,
        )
    )

    wc = lab04_worker.create_app().test_client()
    b64 = base64.b64encode(b'{"order_id":"1"}').decode("ascii")
    assert wc.post("/pubsub", json={"message": {"data": b64, "messageId": "1"}}).status_code == 200
    assert lab04_ingest is not None
    assert lab06_ops is not None

    with pytest.raises(ValueError):
        lab07_ops.seed_and_query_firestore(project_id="p", database_id="(default)")

    for mod in (lab01_verify, lab04_verify, lab06_verify, lab07_verify):
        monkeypatch.setattr(mod, "run_gcloud", lambda args, project=None, **kw: CommandResponse(0, "[]", "", []))
        assert all(c.passed for c in mod.run_destroy_checks("p", "us-central1", "us-central1-a", "us-east1"))
