"""Deliver versioned Mongo source spans to the private Relate graph API."""

from __future__ import annotations

import hashlib
import json
import os
import sys
import urllib.parse
import urllib.request
from datetime import datetime, timedelta, timezone

from pymongo import ASCENDING, ReturnDocument

from .cli import _database
from .pipeline import EXTRACTOR_VERSION

MAX_ATTEMPTS = 8


def _graph_endpoint() -> tuple[str, str]:
    base = os.environ.get("GRAPH_URL", "")
    token = os.environ.get("GRAPH_WRITE_TOKEN", "")
    parsed = urllib.parse.urlparse(base)
    if (parsed.scheme != "http" or parsed.hostname not in {"127.0.0.1", "::1"}
        or not parsed.port or parsed.path or parsed.query or not token):
        raise ValueError("private graph API is not configured")
    return base + "/v1/projections/document-spans", token


def bootstrap_outbox(db) -> int:
    """Backfill links created before the document outbox existed."""
    now = datetime.now(timezone.utc)
    inserted = 0
    for link in db.document_observation_links.find(
        {"extractor_version": EXTRACTOR_VERSION},
        {"_id": 1, "tenant_id": 1, "version_id": 1, "extractor_version": 1},
    ):
        result = db.document_graph_outbox.update_one(
            {"_id": link["_id"]},
            {"$setOnInsert": {
                "_id": link["_id"], "tenant_id": link["tenant_id"],
                "version_id": link["version_id"],
                "extractor_version": EXTRACTOR_VERSION,
                "status": "pending", "attempts": 0, "fence": 0,
                "next_attempt_at": now, "created_at": now,
            }},
            upsert=True,
        )
        inserted += int(result.upserted_id is not None)
    return inserted


def _payload(db, lease: dict) -> dict:
    link = db.document_observation_links.find_one({"_id": lease["_id"]})
    if not link or link["tenant_id"] != lease["tenant_id"] or link["version_id"] != lease["version_id"]:
        raise ValueError("document graph link missing")
    document = db.research_documents.find_one({
        "tenant_id": link["tenant_id"],
        "original_sha256": link["original_sha256"],
        "extractor_version": EXTRACTOR_VERSION,
    })
    if not document:
        raise ValueError("indexed document missing")
    rows = list(db.document_spans.find({
        "tenant_id": link["tenant_id"],
        "document_sha256": link["original_sha256"],
        "extractor_version": EXTRACTOR_VERSION,
    }).sort([("page", ASCENDING), ("start", ASCENDING)]).limit(301))
    if not rows or len(rows) != document["span_count"] or len(rows) > 300:
        raise ValueError("indexed span count mismatch")
    spans = []
    for row in rows:
        text = row["text"]
        if (hashlib.sha256(text.encode("utf-8")).hexdigest() != row["span_sha256"]
            or len(text) != row["end"] - row["start"]):
            raise ValueError("indexed source span hash or offsets mismatch")
        spans.append({
            "span_id": row["_id"], "page": row["page"],
            "start": row["start"], "end": row["end"],
            "section": row["section"], "text": text,
            "page_text_sha256": row["page_text_sha256"],
            "span_sha256": row["span_sha256"],
        })
    return {
        "tenant_id": link["tenant_id"],
        "observation_version_id": link["version_id"],
        "publication_id": link["publication_id"],
        "document_sha256": link["original_sha256"],
        "extractor_version": EXTRACTOR_VERSION,
        "spans": spans,
    }


def run_one() -> dict:
    endpoint, token = _graph_endpoint()
    client, db = _database()
    try:
        db.document_graph_outbox.create_index([("status", ASCENDING), ("next_attempt_at", ASCENDING)])
        bootstrapped = bootstrap_outbox(db)
        now = datetime.now(timezone.utc)
        lease = db.document_graph_outbox.find_one_and_update(
            {"attempts": {"$lt": MAX_ATTEMPTS}, "$or": [
                {"status": "pending", "next_attempt_at": {"$lte": now}},
                {"status": "leased", "lease_until": {"$lte": now}},
            ]},
            {"$set": {"status": "leased", "lease_until": now + timedelta(minutes=2)},
             "$inc": {"fence": 1, "attempts": 1}},
            sort=[("next_attempt_at", ASCENDING)],
            return_document=ReturnDocument.AFTER,
        )
        if not lease:
            return {"bootstrapped": bootstrapped, "projected": 0, "failed": 0}
        try:
            payload = _payload(db, lease)
            request = urllib.request.Request(
                endpoint, data=json.dumps(payload).encode("utf-8"),
                headers={"Authorization": "Bearer " + token,
                         "Content-Type": "application/json"},
                method="POST",
            )
            with urllib.request.urlopen(request, timeout=60) as response:
                result = json.load(response)
            if (result.get("status") != "projected"
                or result.get("span_count") != len(payload["spans"])
                or result.get("observation_version_id") != lease["version_id"]):
                raise ValueError("graph projection response mismatch")
            update = {"status": "delivered", "delivered_at": datetime.now(timezone.utc),
                      "span_count": len(payload["spans"])}
            failed = 0
        except Exception as exc:
            failed = 1
            delay = min(2 ** min(lease["attempts"], 6), 60)
            update = {"status": "dead" if lease["attempts"] >= MAX_ATTEMPTS else "pending",
                      "next_attempt_at": datetime.now(timezone.utc) + timedelta(minutes=delay),
                      "error_class": type(exc).__name__}
        changed = db.document_graph_outbox.update_one(
            {"_id": lease["_id"], "status": "leased", "fence": lease["fence"]},
            {"$set": update, "$unset": {"lease_until": ""}},
        )
        if changed.matched_count != 1:
            raise RuntimeError("document graph projection lease lost")
        return {"bootstrapped": bootstrapped, "projected": 1 - failed,
                "failed": failed, "span_count": update.get("span_count", 0)}
    finally:
        client.close()


if __name__ == "__main__":
    try:
        print(json.dumps(run_one()))
    except Exception as exc:
        print(f"document graph projection failed: {type(exc).__name__}", file=sys.stderr)
        sys.exit(1)
