#!/usr/bin/env python3
"""Automated verification and teardown checks for Lab 07 (Cloud SQL, Firestore & BigQuery)."""

from __future__ import annotations

from pathlib import Path
import sys
from typing import Any

LAB_DIR = Path(__file__).resolve().parent
LABS_ROOT = LAB_DIR.parent
if str(LABS_ROOT) not in sys.path:
    sys.path.insert(0, str(LABS_ROOT))

from _shared.verify_common import CheckResult, ScreenshotPrompt, execute_lab_verification, run_cli, run_gcloud  # noqa: E402

LAB_ID = "lab-07-databases-cloudsql-firestore-bigquery"
LAB_TITLE = "Cloud SQL PostgreSQL Backup/Restore, Named Firestore Native DB & BigQuery Dry-Run Cost Control"
SCREENSHOTS = [
    ScreenshotPrompt("01-cloudsql-on-demand-backup.png", "SQL -> Backups", "ON_DEMAND backup"),
    ScreenshotPrompt("02-bigquery-partitioned-dryrun.png", "BigQuery -> SQL workspace", "Dry-run bytes validator"),
]


def _find_by_prefix(items: Any, prefix: str) -> dict[str, Any] | None:
    if isinstance(items, list):
        for item in items:
            if isinstance(item, dict) and str(item.get("name", "")).split("/")[-1].startswith(prefix):
                return item
    return None


def run_live_checks(project_id: str, region: str, zone: str, secondary_region: str, tf_outputs: dict[str, Any]) -> list[CheckResult]:
    sql_resp = run_gcloud(["sql", "instances", "list"], project=project_id)
    sql_inst = _find_by_prefix(sql_resp.parsed_json, str(tf_outputs.get("sql_instance_name") or "ace-lab-07-pg-"))
    if not sql_inst:
        return [CheckResult("cloudsql-instance", "Cloud SQL RUNNABLE", False, "Missing")]

    sql_name = str(sql_inst["name"])
    bkp_resp = run_gcloud(["sql", "backups", "list", f"--instance={sql_name}"], project=project_id)
    ondemand_ok = any(isinstance(b, dict) and b.get("status") == "SUCCESSFUL" and b.get("type") == "ON_DEMAND" for b in (bkp_resp.parsed_json or []))

    fs_resp = run_gcloud(["firestore", "databases", "list"], project=project_id)
    fs_db = _find_by_prefix(fs_resp.parsed_json, str(tf_outputs.get("firestore_database_id") or "ace-lab-07-fs-"))
    fs_short = str(fs_db.get("name", "")).split("/")[-1] if isinstance(fs_db, dict) else ""

    ds_id = str(tf_outputs.get("bigquery_dataset_id", ""))
    tbl_show = run_cli(["bq", "show", "--format=prettyjson", f"{project_id}:{ds_id}.orders_partitioned"], expect_json=True) if ds_id else None
    tbl_meta = tbl_show.parsed_json if (tbl_show and isinstance(tbl_show.parsed_json, dict)) else {}
    num_rows = int(tbl_meta.get("numRows", 0) or 0)
    part_field = str((tbl_meta.get("timePartitioning") or {}).get("field", ""))
    clusters = (tbl_meta.get("clustering") or {}).get("fields") or []
    dry_resp = run_cli(["bq", "query", "--dry_run", "--use_legacy_sql=false", f"--project_id={project_id}", f"SELECT region, SUM(amount) FROM `{project_id}.{ds_id}.orders_partitioned` WHERE event_date >= '2026-11-01' GROUP BY region"]) if ds_id else None

    return [
        CheckResult("cloudsql-instance", "Cloud SQL RUNNABLE", sql_inst.get("state") == "RUNNABLE", sql_name),
        CheckResult("cloudsql-on-demand-backup", "On-demand backup SUCCESSFUL", ondemand_ok, str(ondemand_ok)),
        CheckResult("firestore-named-native", "Named Firestore Native DB", bool(fs_db) and fs_short != "(default)" and fs_db.get("type") == "FIRESTORE_NATIVE", fs_short),
        CheckResult("bigquery-partitioned-loaded", "BigQuery partitioned + dry-run", num_rows > 0 and part_field == "event_date" and len(clusters) >= 2 and bool(dry_resp and dry_resp.returncode == 0), f"rows={num_rows}"),
    ]


def run_destroy_checks(project_id: str, region: str, zone: str, secondary_region: str) -> list[CheckResult]:
    sql_resp = run_gcloud(["sql", "instances", "list"], project=project_id)
    sqls = [s for s in (sql_resp.parsed_json or []) if isinstance(s, dict) and str(s.get("name", "")).startswith("ace-lab-07-")]
    fs_resp = run_gcloud(["firestore", "databases", "list"], project=project_id)
    fss = [f for f in (fs_resp.parsed_json or []) if isinstance(f, dict) and str(f.get("name", "")).split("/")[-1].startswith("ace-lab-07-")]
    b_resp = run_gcloud(["storage", "buckets", "list"], project=project_id)
    buckets = [b for b in (b_resp.parsed_json or []) if isinstance(b, dict) and "ace-lab-07-" in str(b.get("storage_url", b.get("name", "")))]
    return [
        CheckResult("destroy-cloudsql", "Cloud SQL deleted", len(sqls) == 0, "Clean"),
        CheckResult("destroy-firestore", "Firestore deleted", len(fss) == 0, "Clean"),
        CheckResult("destroy-staging-bucket", "Staging bucket deleted", len(buckets) == 0, "Clean"),
    ]


if __name__ == "__main__":
    raise SystemExit(execute_lab_verification(lab_dir=LAB_DIR, lab_id=LAB_ID, lab_title=LAB_TITLE, run_live_checks=run_live_checks, run_destroy_checks=run_destroy_checks, screenshots=SCREENSHOTS))
