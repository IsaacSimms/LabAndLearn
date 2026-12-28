"""Cloud Run event worker consuming Pub/Sub push envelopes and Eventarc GCS CloudEvents."""

from __future__ import annotations

import base64
import json
import os
from typing import Any

from flask import Flask, Response, jsonify, request


def emit_structured_log(severity: str, event: str, **fields: Any) -> None:
    print(json.dumps({"severity": severity, "component": "ace-lab-04-event-worker", "event": event, "revision": os.environ.get("K_REVISION", "local"), **fields}), flush=True)


def create_app() -> Flask:
    app = Flask(__name__)

    @app.get("/")
    @app.get("/healthz")
    def health() -> tuple[Response, int]:
        return jsonify({"service": "ace-lab-04-event-worker", "status": "ok"}), 200

    @app.post("/pubsub")
    def handle_pubsub_push() -> tuple[Response, int]:
        envelope = request.get_json(silent=True) or {}
        message = envelope.get("message")
        if not isinstance(message, dict):
            return jsonify({"error": "invalid Pub/Sub envelope"}), 400
        raw_b64 = str(message.get("data", ""))
        decoded_str = base64.b64decode(raw_b64).decode("utf-8", errors="replace") if raw_b64 else "{}"
        try:
            body = json.loads(decoded_str)
        except json.JSONDecodeError:
            body = {"raw": decoded_str}
        msg_id = str(message.get("messageId", "unknown"))
        emit_structured_log("INFO", "event_processed", source="pubsub", message_id=msg_id, payload=body)
        return jsonify({"processed": True, "source": "pubsub", "message_id": msg_id}), 200

    @app.post("/cloudevent")
    def handle_eventarc_cloudevent() -> tuple[Response, int]:
        ce_type = request.headers.get("ce-type", "")
        ce_subject = request.headers.get("ce-subject", "")
        body = request.get_json(silent=True) or {}
        bucket = str(body.get("bucket", ""))
        obj_name = str(body.get("name", ""))
        if not ce_type and not bucket:
            return jsonify({"error": "missing CloudEvent headers/body"}), 400
        emit_structured_log("INFO", "event_processed", source="eventarc-gcs", ce_type=ce_type, ce_subject=ce_subject, bucket=bucket, object_name=obj_name)
        return jsonify({"processed": True, "source": "eventarc-gcs", "bucket": bucket, "object": obj_name}), 200

    return app


app = create_app()

if __name__ == "__main__":
    app.run(host="0.0.0.0", port=int(os.environ.get("PORT", "8080")))
