#!/usr/bin/env python3
"""GKE Workload Identity probe container reading a private GCS object via ADC."""

from __future__ import annotations

from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
import json
import os
import threading
import time
from typing import Any, Callable

from google.api_core.exceptions import Forbidden, GoogleAPICallError
from google.cloud import storage


def probe_gcs_object(bucket_name: str, object_name: str, client_factory: Callable[[], Any] = storage.Client) -> dict[str, Any]:
    if not bucket_name:
        return {"gcs_access": False, "status_code": 400, "error": "BUCKET_NAME env unset"}
    try:
        client = client_factory()
        raw = client.bucket(bucket_name).blob(object_name).download_as_text(encoding="utf-8")
        try:
            parsed = json.loads(raw)
        except json.JSONDecodeError:
            parsed = {"raw": raw}
        return {"gcs_access": True, "status_code": 200, "bucket": bucket_name, "object": object_name, "content": parsed}
    except Forbidden as exc:
        return {"gcs_access": False, "status_code": 403, "bucket": bucket_name, "object": object_name, "error": f"403 Forbidden: {exc}"}
    except GoogleAPICallError as exc:
        return {"gcs_access": False, "status_code": int(getattr(exc, "code", 500) or 500), "bucket": bucket_name, "object": object_name, "error": str(exc)}
    except Exception as exc:  # pragma: no cover
        return {"gcs_access": False, "status_code": 500, "bucket": bucket_name, "object": object_name, "error": str(exc)}


def emit_probe_log(result: dict[str, Any]) -> None:
    severity = "INFO" if result.get("gcs_access") else "ERROR"
    event = "wif_gcs_read_ok" if result.get("gcs_access") else "wif_gcs_read_denied"
    print(json.dumps({"severity": severity, "component": "ace-lab-05-gcs-reader", "event": event, **result}), flush=True)


def create_server(host: str = "0.0.0.0", port: int = 8080, bucket_name: str | None = None, object_name: str | None = None, client_factory: Callable[[], Any] = storage.Client) -> ThreadingHTTPServer:
    target_bucket = bucket_name if bucket_name is not None else os.environ.get("BUCKET_NAME", "")
    target_object = object_name if object_name is not None else os.environ.get("OBJECT_NAME", "config/cluster-welcome.json")

    class Handler(BaseHTTPRequestHandler):
        def _send(self, code: int, payload: dict[str, Any]) -> None:
            raw = json.dumps(payload).encode("utf-8")
            self.send_response(code)
            self.send_header("Content-Type", "application/json")
            self.send_header("Content-Length", str(len(raw)))
            self.end_headers()
            self.wfile.write(raw)

        def do_GET(self) -> None:  # noqa: N802
            if self.path == "/healthz":
                self._send(200, {"alive": True, "service": "ace-lab-05-gcs-reader"})
                return
            if self.path in ("/", "/probe"):
                outcome = probe_gcs_object(target_bucket, target_object, client_factory=client_factory)
                emit_probe_log(outcome)
                self._send(200 if outcome.get("gcs_access") else 403, outcome)
                return
            self._send(404, {"error": "not_found"})

        def log_message(self, fmt: str, *args: object) -> None:
            return

    return ThreadingHTTPServer((host, port), Handler)


def _background_poller(bucket_name: str, object_name: str, interval: int) -> None:
    while True:
        emit_probe_log(probe_gcs_object(bucket_name, object_name))
        time.sleep(max(interval, 5))


def main() -> int:
    bucket = os.environ.get("BUCKET_NAME", "")
    obj = os.environ.get("OBJECT_NAME", "config/cluster-welcome.json")
    interval = int(os.environ.get("POLL_INTERVAL_SEC", "15"))
    threading.Thread(target=_background_poller, args=(bucket, obj, interval), daemon=True).start()
    server = create_server("0.0.0.0", int(os.environ.get("PORT", "8080")), bucket, obj)
    try:
        server.serve_forever()
    except KeyboardInterrupt:
        pass
    finally:
        server.server_close()
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
