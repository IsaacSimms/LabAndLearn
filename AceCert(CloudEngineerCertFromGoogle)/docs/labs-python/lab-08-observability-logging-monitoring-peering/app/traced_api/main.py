"""Cloud Run service emitting correlated structured JSON logs and Cloud Trace v2 child spans."""

from __future__ import annotations

from datetime import datetime, timedelta, timezone
import json
import os
import secrets
import time
from typing import Any, Callable

from flask import Flask, Response, jsonify, request
import google.auth
from google.auth.transport.requests import AuthorizedSession

TRACE_SCOPE = ["https://www.googleapis.com/auth/trace.append", "https://www.googleapis.com/auth/cloud-platform"]


def parse_trace_header(header_val: str) -> tuple[str, str]:
    raw = (header_val or "").strip()
    if "/" in raw:
        trace_part, rest = raw.split("/", 1)
        span_dec = rest.split(";", 1)[0].strip()
        if len(trace_part) == 32:
            span_hex = f"{int(span_dec):016x}" if span_dec.isdigit() else secrets.token_hex(8)
            return trace_part, span_hex
    return secrets.token_hex(16), secrets.token_hex(8)


def _default_trace_writer(project_id: str, spans: list[dict[str, Any]]) -> bool:
    try:
        creds, _ = google.auth.default(scopes=TRACE_SCOPE)
        resp = AuthorizedSession(creds).post(f"https://cloudtrace.googleapis.com/v2/projects/{project_id}/traces:batchWrite", json={"spans": spans}, timeout=5)
        return resp.status_code == 200
    except Exception:
        return False


def build_child_span(*, project_id: str, trace_id: str, parent_span_id: str, display_name: str, start_dt: datetime, end_dt: datetime) -> dict[str, Any]:
    span_id = secrets.token_hex(8)
    return {
        "name": f"projects/{project_id}/traces/{trace_id}/spans/{span_id}",
        "spanId": span_id,
        "parentSpanId": parent_span_id,
        "displayName": {"value": display_name, "truncatedByteCount": 0},
        "startTime": start_dt.isoformat().replace("+00:00", "Z"),
        "endTime": end_dt.isoformat().replace("+00:00", "Z"),
    }


def emit_correlated_log(*, project_id: str, trace_id: str, span_id: str, severity: str, event: str, **fields: Any) -> None:
    print(json.dumps({
        "severity": severity,
        "component": "ace-lab-08-traced-api",
        "event": event,
        "logging.googleapis.com/trace": f"projects/{project_id}/traces/{trace_id}",
        "logging.googleapis.com/spanId": span_id,
        **fields,
    }), flush=True)


def create_app(trace_writer: Callable[[str, list[dict[str, Any]]], bool] = _default_trace_writer) -> Flask:
    app = Flask(__name__)

    @app.get("/")
    @app.get("/healthz")
    def health() -> tuple[Response, int]:
        return jsonify({"service": "ace-lab-08-traced-api", "status": "ok"}), 200

    @app.get("/checkout")
    @app.post("/checkout")
    def checkout() -> tuple[Response, int]:
        project_id = os.environ.get("PROJECT_ID", "local-project")
        trace_id, parent_span = parse_trace_header(request.headers.get("X-Cloud-Trace-Context", ""))
        delay_ms = min(max(int(request.args.get("delay_ms", "60") or 60), 0), 2000)
        inject_error = request.args.get("inject_error", "").lower() in ("1", "true", "yes")

        t0 = datetime.now(timezone.utc)
        if delay_ms > 0:
            time.sleep(delay_ms / 1000.0)
        t1 = datetime.now(timezone.utc)
        t_mid = t0 + timedelta(milliseconds=max(delay_ms // 2, 1))

        spans = [
            build_child_span(project_id=project_id, trace_id=trace_id, parent_span_id=parent_span, display_name="inventory_db_lookup", start_dt=t0, end_dt=t_mid),
            build_child_span(project_id=project_id, trace_id=trace_id, parent_span_id=parent_span, display_name="payment_gateway_authorize", start_dt=t_mid, end_dt=t1),
        ]
        exported = trace_writer(project_id, spans)

        if inject_error:
            emit_correlated_log(project_id=project_id, trace_id=trace_id, span_id=parent_span, severity="ERROR", event="injected_checkout_failure", delay_ms=delay_ms, trace_exported=exported)
            return jsonify({"status": "error", "event": "injected_checkout_failure", "trace_id": trace_id, "trace_exported": exported}), 500

        emit_correlated_log(project_id=project_id, trace_id=trace_id, span_id=parent_span, severity="INFO", event="checkout_succeeded", delay_ms=delay_ms, trace_exported=exported)
        return jsonify({"status": "ok", "event": "checkout_succeeded", "delay_ms": delay_ms, "trace_id": trace_id, "trace_exported": exported}), 200

    return app


app = create_app()

if __name__ == "__main__":
    app.run(host="0.0.0.0", port=int(os.environ.get("PORT", "8080")))
