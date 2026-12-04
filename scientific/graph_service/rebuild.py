"""Rebuild an ephemeral Relate read model from authoritative Mongo records.

Used by the single-container free preview after a Render restart. It never
changes Mongo state and never treats publication metadata as verified evidence.
"""

from __future__ import annotations

import os
from pathlib import Path

import relate
from pymongo import ASCENDING, MongoClient

from scientific.document_ingest.pipeline import EXTRACTOR_VERSION
from scientific.document_ingest.project_spans import _payload

from .store import DocumentSpan, DocumentSpans, GraphStore, PublicationObservation


def rebuild(db, path: Path, tenant_id: str) -> tuple[int, int]:
    if not tenant_id or not path.parent.is_dir():
        raise ValueError("graph rebuild configuration invalid")
    # Connect creates a new empty bundle if needed. An existing store is never
    # cleared; projection is idempotent and conflicts stop the rebuild.
    connection = relate.connect(str(path))
    connection.close()
    graph = GraphStore.open(str(path))
    versions = 0
    batch: list[PublicationObservation] = []
    for record in db.publication_observations.find(
        {"tenant_id": tenant_id},
        {"_id": 0, "tenant_id": 1, "version_id": 1, "publication_id": 1,
         "title": 1, "canonical_url": 1, "source_slug": 1,
         "source_url": 1, "content_hash": 1, "observed_at": 1},
    ).sort([("observed_at", ASCENDING), ("version_id", ASCENDING)]).batch_size(100):
        batch.append(PublicationObservation(**record))
        if len(batch) == 100:
            versions += graph.project_observations(tuple(batch))
            batch.clear()
            if versions % 500 == 0:
                print(f"graph rebuild progress versions={versions}", flush=True)
    if batch:
        versions += graph.project_observations(tuple(batch))
    if graph.count_versions(tenant_id) != versions:
        raise ValueError("graph/catalog version count mismatch")

    span_count = 0
    for link in db.document_observation_links.find(
        {"tenant_id": tenant_id, "extractor_version": EXTRACTOR_VERSION},
        {"_id": 1, "tenant_id": 1, "version_id": 1},
    ).batch_size(20):
        payload = _payload(db, link)  # verifies document and span hashes/counts
        document = DocumentSpans(
            tenant_id=payload["tenant_id"],
            observation_version_id=payload["observation_version_id"],
            publication_id=payload["publication_id"],
            document_sha256=payload["document_sha256"],
            extractor_version=payload["extractor_version"],
            spans=tuple(DocumentSpan(**item) for item in payload["spans"]),
        )
        span_count += graph.project_document_spans(document)
    return versions, span_count


def main() -> int:
    uri = os.environ.get("MONGODB_URI", "")
    tenant_id = os.environ.get("RESEARCH_TENANT_ID", "")
    database = os.environ.get("MONGODB_DATABASE", "researchos")
    path = Path(os.environ.get("RELATE_PATH", ""))
    if not uri or not tenant_id or not path.is_absolute() or not path.parent.is_dir():
        print("graph rebuild configuration incomplete", flush=True)
        return 2
    try:
        client = MongoClient(uri, serverSelectionTimeoutMS=8000)
        try:
            client.admin.command("ping")
            versions, spans = rebuild(client[database], path, tenant_id)
        finally:
            client.close()
    except Exception:
        # Driver errors can contain the URI; never print them to hosted logs.
        print("graph rebuild failed", flush=True)
        return 1
    print(f"graph rebuild complete versions={versions} spans={spans}", flush=True)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
