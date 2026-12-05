"""Export bounded public catalog metadata to a standalone Relate demo file.

The production graph remains ignored. This deliberately excludes SourceSpan
text, user state, and all operational credentials.
"""

from __future__ import annotations

import argparse
from pathlib import Path
from urllib.parse import urlparse

import relate

from scientific.graph_service.store import GraphStore, PublicationObservation


def build(source: Path, target: Path) -> tuple[int, int]:
    if not source.is_file() or source.resolve() == target.resolve() or target.exists():
        raise ValueError("source must exist and demo target must be new")
    if target.suffix != ".rl" or not target.parent.is_dir():
        raise ValueError("demo target must be a .rl file in an existing directory")

    selected: list[PublicationObservation] = []
    source_db = relate.connect(str(source), read_only=True)
    try:
        slugs = [row["slug"] for row in source_db.execute(
            "MATCH (s:Source) RETURN s.slug AS slug ORDER BY slug LIMIT 20"
        )]
        for slug in slugs:
            rows = source_db.execute(
                """MATCH (p:PublicationVersion)-[r:OBSERVED_IN]->(s:Source {slug: $slug})
                RETURN p.tenant_id AS tenant_id, p.version_id AS version_id,
                       p.publication_id AS publication_id, p.title AS title,
                       p.canonical_url AS canonical_url, s.slug AS source_slug,
                       r.source_url AS source_url, p.content_hash AS content_hash,
                       p.observed_at AS observed_at, p.status AS status
                ORDER BY observed_at DESC, version_id DESC LIMIT $limit""",
                {"slug": slug, "limit": 2},
            )
            for row in rows:
                record = row.data()
                if record.pop("status") != "metadata_only":
                    raise ValueError("demo export found a non-metadata node")
                if any(not isinstance(value, str) or not value for value in record.values()):
                    raise ValueError("demo export found incomplete metadata")
                if any(urlparse(record[key]).scheme != "https" for key in ("canonical_url", "source_url")):
                    raise ValueError("demo export found non-HTTPS provenance")
                selected.append(PublicationObservation(**record))
    finally:
        source_db.close()
    if not selected:
        raise ValueError("source graph has no observed publication metadata")

    graph = GraphStore.open(str(target))
    for item in selected:
        graph.project_observation(item)
    tenant = selected[0].tenant_id
    if any(item.tenant_id != tenant for item in selected) or graph.count_versions(tenant) != len(selected):
        raise ValueError("demo graph verification failed")
    check = relate.connect(str(target), read_only=True)
    try:
        source_count = int(check.execute("MATCH (s:Source) RETURN count(s) AS n").single()["n"])
        span_count = int(check.execute("MATCH (s:SourceSpan) RETURN count(s) AS n").single()["n"])
    finally:
        check.close()
    if source_count != len(slugs) or span_count != 0:
        raise ValueError("demo graph contains unexpected nodes")
    return len(selected), source_count


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source", type=Path, default=Path("graph.rl"))
    parser.add_argument("--target", type=Path, default=Path("data/demo-graph.rl"))
    args = parser.parse_args()
    versions, sources = build(args.source, args.target)
    print(f"demo graph verified versions={versions} sources={sources} spans=0")


if __name__ == "__main__":
    main()
