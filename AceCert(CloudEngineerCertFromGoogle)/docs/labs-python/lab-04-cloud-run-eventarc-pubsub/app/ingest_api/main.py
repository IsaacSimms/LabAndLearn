"""Cloud Run HTTP ingest API publishing JSON events to Pub/Sub with structured logging."""

from __future__ import annotations

import json
import os
from typing import Any

from flask import Flask, Response, jsonify, request
from google.cloud import pubsub_v1


def emit_structured_log(severity: str, event: str, **fields: Any) -> None:
    record = {
        "severity": severity,
        "component": "ace-lab-04-ingest-api",
        "event": event,
        "revision": os.environ.get("K_REVISION", "local"),
        "release_channel": os.environ.get("RELEASE_CHANNEL", "stable-v1"),
        **fields,
    }
    print(json.dumps(record), flush=True)


def create_app(publisher_client: Any = None) -> Flask:
    app = Flask(__name__)

    def _get_publisher() -> Any:
        return publisher_client if publisher_client is not None else pubsub_v1.PublisherClient()

    @app.get("/")
    @app.get("/healthz")
    def health() -> tuple[Response, int]:
        return jsonify({
            "service": "ace-lab-04-ingest-api",
            "status": "ok",
            "release_channel": os.environ.get("RELEASE_CHANNEL", "stable-v1"),
            "revision": os.environ.get("K_REVISION", "local"),
        }), 200

    @app.post("/ingest")
    def ingest() -> tuple[Response, int]:
        payload = request.get_json(silent=True) or {}
        order_id = str(payload.get("order_id", "")).strip()
        if not order_id:
            emit_structured_log("WARNING", "invalid_ingest_payload", reason="missing order_id")
            return jsonify({"error": "order_id is required"}), 400

        project_id = os.environ.get("PROJECT_ID", "local-project")
        topic_name = os.environ.get("PUBSUB_TOPIC", "local-topic")
        publisher = _get_publisher()
        topic_path = publisher.topic_path(project_id, topic_name)

        encoded = json.dumps({
            "order_id": order_id,
            "amount": payload.get("amount", 0),
            "emitted_by": os.environ.get("RELEASE_CHANNEL", "stable-v1"),
        }).encode("utf-8")
        future = publisher.publish(topic_path, data=encoded, source="ingest-api")
        message_id = str(future.result(timeout=10))

        emit_structured_log("INFO", "message_published", order_id=order_id, message_id=message_id, topic=topic_name)
        return jsonify({
            "published": True,
            "order_id": order_id,
            "message_id": message_id,
            "release_channel": os.environ.get("RELEASE_CHANNEL", "stable-v1"),
            "revision": os.environ.get("K_REVISION", "local"),
        }), 202

    return app


app = create_app()

if __name__ == "__main__":
    app.run(host="0.0.0.0", port=int(os.environ.get("PORT", "8080")))
