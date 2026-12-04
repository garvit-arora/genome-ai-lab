"""Relate projection of observed publication metadata.

This graph is a scientific read model. It never authorizes a claim or marks
metadata as verified evidence.
"""

from dataclasses import dataclass
from threading import Lock
from typing import Any

import relate


@dataclass(frozen=True)
class PublicationObservation:
    tenant_id: str
    version_id: str
    publication_id: str
    title: str
    canonical_url: str
    source_slug: str
    source_url: str
    content_hash: str
    observed_at: str

    def params(self) -> dict[str, str]:
        return self.__dict__.copy()


@dataclass(frozen=True)
class DocumentSpan:
    span_id: str
    page: int
    start: int
    end: int
    section: str
    text: str
    page_text_sha256: str
    span_sha256: str


@dataclass(frozen=True)
class DocumentSpans:
    tenant_id: str
    observation_version_id: str
    publication_id: str
    document_sha256: str
    extractor_version: str
    spans: tuple[DocumentSpan, ...]


class GraphStore:
    def __init__(self, path: str):
        self._path = path
        self._lock = Lock()

    @classmethod
    def open(cls, path: str) -> "GraphStore":
        return cls(path)

    def project_observation(self, observation: PublicationObservation) -> None:
        """Idempotently project one observed version in a local transaction."""
        self.project_observations((observation,))

    def project_observations(self, observations: tuple[PublicationObservation, ...]) -> int:
        """Atomically project at most 100 versions per Relate transaction."""
        if not 1 <= len(observations) <= 100:
            raise ValueError("graph projection batch outside bounds")
        with self._lock:
            db = relate.connect(self._path)
            db.autocommit = False
            try:
                for observation in observations:
                    self._project_observation_tx(db, observation)
                db.commit()
            except Exception:
                db.rollback()
                raise
            finally:
                db.close()
        return len(observations)

    @staticmethod
    def _project_observation_tx(db, observation: PublicationObservation) -> None:
        params = observation.params()
        existing = list(db.execute(
            """MATCH (p:PublicationVersion {tenant_id: $tenant_id, version_id: $version_id})
            RETURN p.publication_id AS publication_id, p.title AS title,
                   p.canonical_url AS canonical_url, p.content_hash AS content_hash,
                   p.observed_at AS observed_at LIMIT 1""",
            params,
        ))
        if existing:
            stored = existing[0].data()
            fields = ("publication_id", "title", "canonical_url", "content_hash", "observed_at")
            if any(stored[field] != params[field] for field in fields):
                raise ValueError("publication version conflicts with existing graph node")
        db.execute(
            """MERGE (s:Source {tenant_id: $tenant_id, slug: $source_slug})
            SET s.url = $source_url""",
            params,
        )
        db.execute(
            """MERGE (p:PublicationVersion {tenant_id: $tenant_id, version_id: $version_id})
            SET p.publication_id = $publication_id,
                p.title = $title,
                p.canonical_url = $canonical_url,
                p.content_hash = $content_hash,
                p.observed_at = $observed_at,
                p.status = 'metadata_only'""",
            params,
        )
        db.execute(
            """MATCH (p:PublicationVersion {tenant_id: $tenant_id, version_id: $version_id}),
                     (s:Source {tenant_id: $tenant_id, slug: $source_slug})
            MERGE (p)-[r:OBSERVED_IN]->(s)
            SET r.source_url = $source_url, r.observed_at = $observed_at""",
            params,
        )

    def publication(self, tenant_id: str, version_id: str) -> dict[str, Any] | None:
        with self._lock:
            db = relate.connect(self._path, read_only=True)
            try:
                rows = list(
                    db.execute(
                    """MATCH (p:PublicationVersion {tenant_id: $tenant_id, version_id: $version_id})
                    MATCH (p)-[r:OBSERVED_IN]->(s:Source)
                    RETURN p.version_id AS version_id, p.publication_id AS publication_id,
                           p.title AS title, p.canonical_url AS canonical_url,
                           p.content_hash AS content_hash, p.observed_at AS observed_at,
                           p.status AS status, s.slug AS source_slug,
                           r.source_url AS source_url LIMIT 1""",
                    {"tenant_id": tenant_id, "version_id": version_id},
                    )
                )
            finally:
                db.close()
        return rows[0].data() if rows else None

    def count_versions(self, tenant_id: str) -> int:
        with self._lock:
            db = relate.connect(self._path, read_only=True)
            try:
                row = db.execute(
                    "MATCH (p:PublicationVersion {tenant_id: $tenant_id}) RETURN count(p) AS n",
                    {"tenant_id": tenant_id},
                ).single()
            finally:
                db.close()
        return int(row["n"])

    def project_document_spans(self, document: DocumentSpans) -> int:
        """Project observed source text only when its catalog version exists."""
        if not 1 <= len(document.spans) <= 300:
            raise ValueError("span batch outside bounds")
        with self._lock:
            db = relate.connect(self._path)
            db.autocommit = False
            try:
                parent = list(db.execute(
                    """MATCH (p:PublicationVersion {tenant_id: $tenant_id, version_id: $version_id})
                    RETURN p.publication_id AS publication_id LIMIT 1""",
                    {"tenant_id": document.tenant_id,
                     "version_id": document.observation_version_id},
                ))
                if len(parent) != 1 or parent[0]["publication_id"] != document.publication_id:
                    raise ValueError("catalog publication version missing or mismatched")
                for span in document.spans:
                    params = {
                        "tenant_id": document.tenant_id,
                        "version_id": document.observation_version_id,
                        "span_id": span.span_id,
                        "page": span.page, "start": span.start, "end": span.end,
                        "section": span.section, "text": span.text,
                        "page_text_sha256": span.page_text_sha256,
                        "span_sha256": span.span_sha256,
                        "document_sha256": document.document_sha256,
                        "extractor_version": document.extractor_version,
                    }
                    existing = list(db.execute(
                        """MATCH (s:SourceSpan {tenant_id: $tenant_id, span_id: $span_id})
                        RETURN s.document_sha256 AS document_sha256,
                               s.span_sha256 AS span_sha256,
                               s.extractor_version AS extractor_version,
                               s.page AS page, s.start AS start, s.end AS end,
                               s.section AS section, s.page_text_sha256 AS page_text_sha256,
                               s.text AS text LIMIT 1""",
                        params,
                    ))
                    if existing:
                        stored = existing[0].data()
                        fields = ("document_sha256", "span_sha256", "extractor_version",
                                  "page", "start", "end", "section", "page_text_sha256", "text")
                        if any(stored[field] != params[field] for field in fields):
                            raise ValueError("source span conflicts with existing graph node")
                    db.execute(
                        """MERGE (s:SourceSpan {tenant_id: $tenant_id, span_id: $span_id})
                        SET s.document_sha256 = $document_sha256,
                            s.span_sha256 = $span_sha256,
                            s.page_text_sha256 = $page_text_sha256,
                            s.extractor_version = $extractor_version,
                            s.page = $page, s.start = $start, s.end = $end,
                            s.section = $section, s.text = $text,
                            s.status = 'source_text_observed'
                        WITH s
                        MATCH (p:PublicationVersion {tenant_id: $tenant_id, version_id: $version_id})
                        MERGE (p)-[r:HAS_SPAN]->(s)
                        SET r.document_sha256 = $document_sha256,
                            r.extractor_version = $extractor_version,
                            r.status = 'source_text_observed'""",
                        params,
                    )
                db.commit()
            except Exception:
                db.rollback()
                raise
            finally:
                db.close()
        return len(document.spans)

    def publication_spans(self, tenant_id: str, version_id: str, limit: int = 20) -> list[dict[str, Any]]:
        if not 1 <= limit <= 20:
            raise ValueError("span query outside bounds")
        with self._lock:
            db = relate.connect(self._path, read_only=True)
            try:
                rows = list(db.execute(
                    """MATCH (p:PublicationVersion {tenant_id: $tenant_id, version_id: $version_id})
                    -[r:HAS_SPAN]->(s:SourceSpan)
                    RETURN s.span_id AS span_id, s.document_sha256 AS document_sha256,
                           s.page AS page, s.start AS start, s.end AS end,
                           s.section AS section, s.text AS text,
                           s.span_sha256 AS span_sha256,
                           s.extractor_version AS extractor_version,
                           r.status AS status
                    ORDER BY s.page, s.start LIMIT $limit""",
                    {"tenant_id": tenant_id, "version_id": version_id, "limit": limit},
                ))
            finally:
                db.close()
        return [row.data() for row in rows]

    def paper_spans(self, tenant_id: str, publication_id: str, limit: int = 8) -> list[dict[str, Any]]:
        """Read observed text for one catalog paper; never infer a claim."""
        if not tenant_id or not publication_id or not 1 <= limit <= 12:
            raise ValueError("paper span query outside bounds")
        with self._lock:
            db = relate.connect(self._path, read_only=True)
            try:
                versions = list(db.execute(
                    """MATCH (p:PublicationVersion {tenant_id: $tenant_id, publication_id: $publication_id})
                    -[:HAS_SPAN]->(:SourceSpan)
                    RETURN p.version_id AS version_id, p.observed_at AS observed_at
                    ORDER BY observed_at DESC, version_id DESC LIMIT 1""",
                    {"tenant_id": tenant_id, "publication_id": publication_id},
                ))
                if not versions:
                    return []
                rows = list(db.execute(
                    """MATCH (p:PublicationVersion {tenant_id: $tenant_id, version_id: $version_id})
                    -[r:HAS_SPAN]->(s:SourceSpan)
                    WHERE r.status = 'source_text_observed' AND s.status = 'source_text_observed'
                    RETURN p.version_id AS version_id, p.title AS title,
                           p.canonical_url AS canonical_url, s.span_id AS span_id,
                           s.page AS page, s.section AS section, s.text AS text,
                           s.document_sha256 AS document_sha256,
                           s.span_sha256 AS span_sha256, r.status AS status
                    ORDER BY s.page, s.start LIMIT $limit""",
                    {"tenant_id": tenant_id, "version_id": versions[0]["version_id"], "limit": limit},
                ))
            finally:
                db.close()
        return [row.data() for row in rows]

    def resolve_spans(self, tenant_id: str, span_ids: list[str]) -> list[dict[str, Any]]:
        """Return bounded graph provenance for exact source-span IDs."""
        if not tenant_id or not 1 <= len(span_ids) <= 20 or any(not item for item in span_ids):
            raise ValueError("span resolve request outside bounds")
        with self._lock:
            db = relate.connect(self._path, read_only=True)
            try:
                rows = list(db.execute(
                    """MATCH (s:SourceSpan {tenant_id: $tenant_id})
                    WHERE s.span_id IN $span_ids
                    MATCH (p:PublicationVersion {tenant_id: $tenant_id})-[r:HAS_SPAN]->(s)
                    RETURN s.span_id AS span_id, s.document_sha256 AS document_sha256,
                           s.span_sha256 AS span_sha256,
                           s.extractor_version AS extractor_version,
                           s.status AS span_status, r.status AS link_status,
                           p.version_id AS version_id, p.status AS publication_status
                    ORDER BY span_id, version_id LIMIT 100""",
                    {"tenant_id": tenant_id, "span_ids": span_ids},
                ))
            finally:
                db.close()
        return [row.data() for row in rows]
