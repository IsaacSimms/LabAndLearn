#!/usr/bin/env python3
"""Zero-dependency HTTP status server deployed onto Lab 02 private backend VM."""

from __future__ import annotations

import argparse
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
import json
import socket
from typing import Sequence


def build_status_payload(client_ip: str, path: str = "/") -> dict[str, str]:
    hostname = socket.gethostname()
    try:
        local_ip = socket.gethostbyname(hostname)
    except OSError:
        local_ip = "unknown"
    return {
        "service": "ace-lab-02-private-api",
        "status": "ok",
        "hostname": hostname,
        "local_ip": local_ip,
        "client_ip": client_ip,
        "path": path,
    }


class StatusRequestHandler(BaseHTTPRequestHandler):
    def do_GET(self) -> None:  # noqa: N802
        if self.path not in ("/", "/healthz", "/status"):
            payload = {"error": "not_found", "path": self.path}
            raw = json.dumps(payload).encode("utf-8")
            self.send_response(404)
        else:
            payload = build_status_payload(self.client_address[0], self.path)
            raw = json.dumps(payload).encode("utf-8")
            self.send_response(200)

        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(raw)))
        self.end_headers()
        self.wfile.write(raw)

    def log_message(self, fmt: str, *args: object) -> None:
        return


def create_server(host: str = "0.0.0.0", port: int = 8080) -> ThreadingHTTPServer:
    return ThreadingHTTPServer((host, port), StatusRequestHandler)


def main(argv: Sequence[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description="ACE Lab 02 private HTTP status server")
    parser.add_argument("--host", default="0.0.0.0")
    parser.add_argument("--port", type=int, default=8080)
    args = parser.parse_args(argv)

    server = create_server(args.host, args.port)
    try:
        server.serve_forever()
    except KeyboardInterrupt:
        pass
    finally:
        server.server_close()
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
