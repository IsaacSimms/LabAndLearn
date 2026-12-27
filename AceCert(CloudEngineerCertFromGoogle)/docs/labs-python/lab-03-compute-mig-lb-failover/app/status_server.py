#!/usr/bin/env python3
"""Regional MIG HTTP server reporting instance name, zone, version, and health toggle."""

from __future__ import annotations

import argparse
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
import json
import os
import socket
from typing import Any, Sequence
import urllib.error
import urllib.request

METADATA_BASE = "http://metadata.google.internal/computeMetadata/v1/instance"
METADATA_HEADERS = {"Metadata-Flavor": "Google"}


def fetch_instance_identity(timeout: float = 0.5) -> tuple[str, str]:
    name = socket.gethostname()
    zone = os.environ.get("FALLBACK_ZONE", "local-zone")
    for attr in ("name", "zone"):
        req = urllib.request.Request(f"{METADATA_BASE}/{attr}", headers=METADATA_HEADERS)
        try:
            with urllib.request.urlopen(req, timeout=timeout) as resp:
                val = resp.read().decode("utf-8", errors="replace").strip()
                if val:
                    if attr == "name":
                        name = val
                    else:
                        zone = val.split("/")[-1]
        except (urllib.error.URLError, TimeoutError, OSError):
            continue
    return name, zone


class HealthState:
    def __init__(self, initial_healthy: bool = True, version: str | None = None) -> None:
        self.healthy = initial_healthy
        self.version = version or os.environ.get("APP_VERSION", "v1")
        self.instance_name, self.zone = fetch_instance_identity()

    def snapshot(self) -> dict[str, Any]:
        return {
            "service": "ace-lab-03-mig",
            "version": self.version,
            "instance": self.instance_name,
            "zone": self.zone,
            "healthy": self.healthy,
        }


def make_handler(state: HealthState) -> type[BaseHTTPRequestHandler]:
    class MIGStatusHandler(BaseHTTPRequestHandler):
        def _send_json(self, code: int, payload: dict[str, Any]) -> None:
            raw = json.dumps(payload).encode("utf-8")
            self.send_response(code)
            self.send_header("Content-Type", "application/json")
            self.send_header("Content-Length", str(len(raw)))
            self.end_headers()
            self.wfile.write(raw)

        def do_GET(self) -> None:  # noqa: N802
            if self.path == "/healthz":
                self._send_json(200 if state.healthy else 500, state.snapshot())
                return
            if self.path in ("/", "/status"):
                self._send_json(200, state.snapshot())
                return
            self._send_json(404, {"error": "not_found", "path": self.path})

        def do_POST(self) -> None:  # noqa: N802
            if self.path == "/toggle-health":
                state.healthy = not state.healthy
                self._send_json(200, state.snapshot())
                return
            self._send_json(404, {"error": "not_found", "path": self.path})

        def log_message(self, fmt: str, *args: object) -> None:
            return

    return MIGStatusHandler


def create_server(host: str = "0.0.0.0", port: int = 8080, state: HealthState | None = None) -> tuple[ThreadingHTTPServer, HealthState]:
    active_state = state or HealthState()
    return ThreadingHTTPServer((host, port), make_handler(active_state)), active_state


def main(argv: Sequence[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description="ACE Lab 03 MIG HTTP server")
    parser.add_argument("--host", default="0.0.0.0")
    parser.add_argument("--port", type=int, default=8080)
    args = parser.parse_args(argv)

    server, _ = create_server(args.host, args.port)
    try:
        server.serve_forever()
    except KeyboardInterrupt:
        pass
    finally:
        server.server_close()
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
