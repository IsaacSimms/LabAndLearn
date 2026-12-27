#!/usr/bin/env python3
"""Generate traced latency traffic and injected HTTP 500 errors against Lab 08 traced-api."""

from __future__ import annotations

import argparse
from dataclasses import asdict, dataclass
import json
import secrets
import subprocess
from typing import Callable, Sequence
import urllib.error
import urllib.request


@dataclass
class LoadSummary:
    ok_requests: int
    error_requests: int
    trace_ids: list[str]


def _mint_identity_token() -> str:
    return subprocess.run(["gcloud", "auth", "print-identity-token"], capture_output=True, text=True, timeout=15, check=True).stdout.strip()


def _default_send(url: str, headers: dict[str, str]) -> tuple[int, str]:
    req = urllib.request.Request(url=url, headers=headers, method="GET")
    try:
        with urllib.request.urlopen(req, timeout=15) as resp:
            return resp.status, resp.read().decode("utf-8", errors="replace")
    except urllib.error.HTTPError as err:
        return err.code, (err.read().decode("utf-8", errors="replace") if err.fp else "")


def generate_traffic(*, base_url: str, id_token: str, normal_count: int = 4, error_count: int = 5, delay_ms: int = 200, send_fn: Callable[[str, dict[str, str]], tuple[int, str]] = _default_send) -> LoadSummary:
    clean_base = base_url.rstrip("/")
    ok_seen, err_seen = 0, 0
    traces: list[str] = []
    for i in range(normal_count):
        tid = secrets.token_hex(16)
        code, body = send_fn(f"{clean_base}/checkout?delay_ms={delay_ms}", {"Authorization": f"Bearer {id_token}", "X-Cloud-Trace-Context": f"{tid}/{i + 1};o=1"})
        if code == 200:
            ok_seen += 1
        try:
            traces.append(str(json.loads(body).get("trace_id", tid)))
        except json.JSONDecodeError:
            traces.append(tid)
    for j in range(error_count):
        tid = secrets.token_hex(16)
        code, body = send_fn(f"{clean_base}/checkout?delay_ms=80&inject_error=true", {"Authorization": f"Bearer {id_token}", "X-Cloud-Trace-Context": f"{tid}/{100 + j};o=1"})
        if code == 500:
            err_seen += 1
        try:
            traces.append(str(json.loads(body).get("trace_id", tid)))
        except json.JSONDecodeError:
            traces.append(tid)
    return LoadSummary(ok_requests=ok_seen, error_requests=err_seen, trace_ids=traces)


def main(argv: Sequence[str] | None = None) -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--url", required=True)
    parser.add_argument("--normal-count", type=int, default=4)
    parser.add_argument("--error-count", type=int, default=5)
    parser.add_argument("--delay-ms", type=int, default=200)
    parser.add_argument("--id-token")
    parser.add_argument("--json", action="store_true")
    args = parser.parse_args(argv)

    summary = generate_traffic(base_url=args.url, id_token=args.id_token or _mint_identity_token(), normal_count=args.normal_count, error_count=args.error_count, delay_ms=args.delay_ms)
    if args.json:
        print(json.dumps(asdict(summary), indent=2))
    else:
        print(f"200 OK={summary.ok_requests}, 500 ERROR={summary.error_requests}")
    return 0 if (summary.ok_requests == args.normal_count and summary.error_requests == args.error_count) else 1


if __name__ == "__main__":
    raise SystemExit(main())
