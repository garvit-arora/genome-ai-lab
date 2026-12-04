"""Mongo operational records for indexed PDF source spans.

Drive holds PDF bytes. Mongo holds bounded text and immutable provenance; a
text hit is a source observation, not an accepted scientific claim.
"""

from __future__ import annotations

import re
from dataclasses import dataclass
from datetime import datetime, timezone
from urllib.parse import urlparse

from pymongo import ASCENDING, TEXT, MongoClient
from pymongo.database import Database

from .pipeline import EXTRACTOR_VERSION, PreparedDocument

_SHA = re.compile(r"^[0-9a-f]{64}$")
_DRIVE_ID = re.compile(r"^[A-Za-z0-9_-]{10,}$")


@dataclass(frozen=True)
class DocumentSource:
    tenant_id: str
    publication_id: str
    version_id: str
    title: str
    canonical_url: str

    def validate(self) -> None:
        parsed = urlparse(self.canonical_url)
        if (
            not self.tenant_id or len(self.tenant_id) > 80
            or not self.publication_id or len(self.publication_id) > 160
            or not self.version_id or len(self.version_id) > 160
            or not self.title or len(self.title) > 500
            or parsed.scheme != "https" or not parsed.hostname
            or parsed.username or parsed.password
        ):
            raise ValueError("invalid document source metadata")


def ensure_indexes(db: Database) -> None:
    db.document_spans.create_index([("tenant_id", ASCENDING), ("text", TEXT)])
    db.document_spans.create_index([("tenant_id", ASCENDING), ("document_sha256", ASCENDING), ("page", ASCENDING)])
    db.research_documents.create_index([("tenant_id", ASCENDING), ("publication_id", ASCENDING)])
    db.document_observation_links.create_index([("tenant_id", ASCENDING), ("original_sha256", ASCENDING)])


def verify_catalog_observation(db: Database, source: DocumentSource) -> None:
    """Reject a PDF identity that is not already present in the catalog."""
    source.validate()
    observed = db.publication_observations.find_one(
        {"tenant_id": source.tenant_id, "version_id": source.version_id},
        {"_id": 0, "publication_id": 1, "title": 1, "canonical_url": 1},
    )
    if observed is None or any(observed.get(field) != getattr(source, field) for field in ("publication_id", "title", "canonical_url")):
        raise ValueError("PDF identity does not match an existing publication observation")


def _key(tenant: str, sha: str) -> str:
    return f"{len(tenant)}:{tenant}:{sha}:{EXTRACTOR_VERSION}"


def save_document(
    db: Database,
    client: MongoClient,
    source: DocumentSource,
    prepared: PreparedDocument,
    drive_file_id: str,
    original_drive_file_id: str,
) -> bool:
    """Commit the immutable document and spans atomically; return insertion status."""
    source.validate()
    if (not _SHA.fullmatch(prepared.original_sha256)
        or not _SHA.fullmatch(prepared.archive_sha256)
        or not _DRIVE_ID.fullmatch(drive_file_id)
        or not _DRIVE_ID.fullmatch(original_drive_file_id)):
        raise ValueError("invalid artifact identity")
    doc_id = _key(source.tenant_id, prepared.original_sha256)
    link_id = f"{len(source.tenant_id)}:{source.tenant_id}:{source.version_id}"
    now = datetime.now(timezone.utc)
    record = {
        "_id": doc_id, "tenant_id": source.tenant_id,
        "publication_id": source.publication_id, "title": source.title,
        "canonical_url": source.canonical_url,
        "original_sha256": prepared.original_sha256,
        "archive_sha256": prepared.archive_sha256,
        "original_bytes": prepared.original_bytes,
        "archive_bytes": prepared.archive_bytes,
        "drive_file_id": drive_file_id,
        "original_drive_file_id": original_drive_file_id,
        "page_count": prepared.page_count,
        "page_text_hashes": list(prepared.page_text_hashes),
        "span_count": len(prepared.spans),
        "extractor_version": EXTRACTOR_VERSION,
        "status": "source_text_observed", "created_at": now,
    }
    link = {
        "_id": link_id, "tenant_id": source.tenant_id,
        "version_id": source.version_id,
        "publication_id": source.publication_id,
        "original_sha256": prepared.original_sha256,
        "extractor_version": EXTRACTOR_VERSION,
        "canonical_url": source.canonical_url,
        "created_at": now,
    }
    span_records = [
        {
            "_id": f"{doc_id}:{span.page}:{span.start}",
            "tenant_id": source.tenant_id,
            "document_sha256": prepared.original_sha256,
            "publication_id": source.publication_id,
            "page": span.page, "start": span.start, "end": span.end,
            "section": span.section,
            "page_text_sha256": span.page_text_sha256,
            "span_sha256": span.span_sha256,
            "text": span.text, "extractor_version": EXTRACTOR_VERSION,
            "status": "source_text_observed",
        }
        for span in prepared.spans
    ]
    with client.start_session() as session:
        with session.start_transaction():
            outbox_record = {
                "_id": link_id, "tenant_id": source.tenant_id,
                "version_id": source.version_id,
                "extractor_version": EXTRACTOR_VERSION,
                "status": "pending", "attempts": 0, "fence": 0,
                "next_attempt_at": now, "created_at": now,
            }
            existing_link = db.document_observation_links.find_one({"_id": link_id}, session=session)
            if existing_link is not None:
                stable_link = ("tenant_id", "version_id", "publication_id", "original_sha256", "extractor_version", "canonical_url")
                if any(existing_link.get(field) != link[field] for field in stable_link):
                    raise ValueError("publication version conflicts with stored PDF identity")
            existing = db.research_documents.find_one({"_id": doc_id}, session=session)
            if existing is not None:
                stable = ("tenant_id", "publication_id", "title", "canonical_url", "original_sha256", "archive_sha256", "original_bytes", "archive_bytes", "drive_file_id", "page_count", "page_text_hashes", "span_count", "extractor_version", "status")
                if any(existing.get(field) != record[field] for field in stable):
                    raise ValueError("document identity conflicts with stored metadata")
                prior_original_id = existing.get("original_drive_file_id")
                if prior_original_id is None and existing["original_sha256"] == existing["archive_sha256"]:
                    prior_original_id = existing["drive_file_id"]
                if prior_original_id != original_drive_file_id:
                    raise ValueError("original PDF archive identity conflicts")
                if existing_link is None:
                    db.document_observation_links.insert_one(link, session=session)
                db.document_graph_outbox.update_one(
                    {"_id": link_id}, {"$setOnInsert": outbox_record},
                    upsert=True, session=session,
                )
                return False
            if span_records:
                db.document_spans.insert_many(span_records, ordered=True, session=session)
            db.research_documents.insert_one(record, session=session)
            if existing_link is None:
                db.document_observation_links.insert_one(link, session=session)
            db.document_graph_outbox.update_one(
                {"_id": link_id}, {"$setOnInsert": outbox_record},
                upsert=True, session=session,
            )
    return True


def search_spans(db: Database, tenant_id: str, query: str, limit: int = 8) -> list[dict]:
    """Bounded lexical candidate retrieval with exact source citations."""
    if not tenant_id or not query.strip() or len(query) > 128 or not 1 <= limit <= 20:
        raise ValueError("invalid search bounds")
    cursor = db.document_spans.find(
        {"tenant_id": tenant_id, "extractor_version": EXTRACTOR_VERSION,
         "$text": {"$search": query}},
        {"_id": 1, "document_sha256": 1, "publication_id": 1,
         "page": 1, "start": 1, "end": 1, "section": 1, "page_text_sha256": 1,
         "span_sha256": 1, "text": 1, "extractor_version": 1,
         "status": 1, "score": {"$meta": "textScore"}},
    ).sort([("score", {"$meta": "textScore"})]).limit(limit)
    rows = list(cursor)
    hashes = sorted({row["document_sha256"] for row in rows})
    links = db.document_observation_links.find(
        {"tenant_id": tenant_id, "original_sha256": {"$in": hashes},
         "extractor_version": EXTRACTOR_VERSION},
        {"_id": 0, "original_sha256": 1, "version_id": 1},
    ) if hashes else []
    versions: dict[str, set[str]] = {}
    for link in links:
        versions.setdefault(link["original_sha256"], set()).add(link["version_id"])
    for row in rows:
        row["span_id"] = row.pop("_id")
        row["citation"] = f"{row['document_sha256']}#page={row['page']}&chars={row['start']}-{row['end']}"
        row["observation_version_ids"] = sorted(versions.get(row["document_sha256"], set()))
    return rows
