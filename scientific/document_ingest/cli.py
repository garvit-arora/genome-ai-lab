"""Operator CLI for PDF archival, bounded source spans, and lexical retrieval."""

from __future__ import annotations

import argparse
import json
import os
import re
import subprocess
import sys
import urllib.parse
import urllib.request
from pathlib import Path

from pymongo import MongoClient

from .pipeline import DocumentRejected, prepare_pdf
from .repository import DocumentSource, ensure_indexes, save_document, search_spans, verify_catalog_observation

ROOT = Path(__file__).resolve().parents[2]


def _database():
    uri = os.environ.get("MONGODB_URI", "")
    name = os.environ.get("MONGODB_DATABASE", "")
    if not uri.startswith(("mongodb://", "mongodb+srv://")) or "<" in uri or not re.fullmatch(r"[A-Za-z0-9_-]{1,64}", name):
        raise ValueError("MongoDB is not configured")
    client = MongoClient(uri, serverSelectionTimeoutMS=10_000)
    client.admin.command("ping")
    return client, client[name]


def _prepared_file(sha: str, data: bytes) -> Path:
    folder = ROOT / ".local" / "prepared-pdfs"
    folder.mkdir(parents=True, exist_ok=True)
    target = folder / f"{sha}.pdf"
    if target.exists():
        if target.read_bytes() != data:
            raise ValueError("prepared PDF hash path conflict")
        return target
    temporary = folder / f"{sha}.{os.getpid()}.tmp"
    try:
        temporary.write_bytes(data)
        temporary.replace(target)
    finally:
        temporary.unlink(missing_ok=True)
    return target


def _archive(pdf: Path, expected_sha: str, expected_size: int) -> str:
    executable = os.environ.get("RESEARCHOS_DRIVE_PUT", "")
    command = ([executable, "-pdf", str(pdf)] if executable else
               ["go", "run", "./cmd/drive-put", "-pdf", str(pdf)])
    result = subprocess.run(
        command,
        cwd=ROOT, capture_output=True, text=True, timeout=600, check=False,
    )
    if result.returncode != 0:
        raise RuntimeError("Drive archive failed; Mongo import was not attempted")
    try:
        remote = json.loads(result.stdout)
        if remote["sha256"] != expected_sha or remote["size_bytes"] != expected_size:
            raise ValueError("archive identity differs from prepared PDF")
        return str(remote["id"])
    except (KeyError, TypeError, json.JSONDecodeError) as exc:
        raise ValueError("archive response invalid") from exc


def _graph_confirm(rows: list[dict], tenant_id: str) -> list[dict]:
    base = os.environ.get("GRAPH_URL", "")
    token = os.environ.get("GRAPH_WRITE_TOKEN", "")
    parsed = urllib.parse.urlparse(base)
    if (parsed.scheme != "http" or parsed.hostname not in {"127.0.0.1", "::1"}
        or not parsed.port or parsed.path or parsed.query or not token):
        raise ValueError("private graph retrieval unavailable")
    request = urllib.request.Request(
        base + "/v1/graph/spans/resolve",
        data=json.dumps({"tenant_id": tenant_id,
                         "span_ids": [row["span_id"] for row in rows]}).encode("utf-8"),
        headers={"Authorization": "Bearer " + token,
                 "Content-Type": "application/json"},
        method="POST",
    )
    with urllib.request.urlopen(request, timeout=15) as response:
        links = json.load(response)
    by_span: dict[str, list[dict]] = {}
    for link in links:
        by_span.setdefault(link["span_id"], []).append(link)
    confirmed = []
    for row in rows:
        versions = sorted({
            link["version_id"] for link in by_span.get(row["span_id"], [])
            if link["document_sha256"] == row["document_sha256"]
            and link["span_sha256"] == row["span_sha256"]
            and link["extractor_version"] == row["extractor_version"]
            and link["span_status"] == "source_text_observed"
            and link["link_status"] == "source_text_observed"
            and link["version_id"] in row["observation_version_ids"]
        })
        if versions:
            row["graph_versions"] = versions
            row["retrieval_method"] = "mongo_text+relate_exact_span"
            confirmed.append(row)
    return confirmed


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    commands = parser.add_subparsers(dest="command", required=True)
    ingest = commands.add_parser("ingest")
    ingest.add_argument("--pdf", type=Path, required=True)
    ingest.add_argument("--tenant", required=True)
    ingest.add_argument("--publication-id", required=True)
    ingest.add_argument("--version-id", required=True)
    ingest.add_argument("--title", required=True)
    ingest.add_argument("--url", required=True)
    search = commands.add_parser("search")
    search.add_argument("--tenant", required=True)
    search.add_argument("--query", required=True)
    search.add_argument("--limit", type=int, default=8)
    context = commands.add_parser("context")
    context.add_argument("--tenant", required=True)
    context.add_argument("--query", required=True)
    context.add_argument("--budget", type=int, default=2_000)
    context.add_argument("--required-citation", action="append", default=[])
    context.add_argument("--lexical-only", action="store_true",
                         help="diagnostic mode without graph provenance confirmation")
    args = parser.parse_args()
    if args.command == "ingest":
        source = DocumentSource(args.tenant, args.publication_id, args.version_id, args.title, args.url)
        source.validate()
        prepared = prepare_pdf(args.pdf)
        client, db = _database()
        try:
            verify_catalog_observation(db, source)
            first_page = "".join(span.text for span in prepared.spans if span.page == 1)
            normalize = lambda text: "".join(char for char in text.casefold() if char.isalnum())
            if normalize(source.title) not in normalize(first_page):
                raise ValueError("PDF first page does not contain the catalog title")
            ensure_indexes(db)
            archive_path = _prepared_file(prepared.archive_sha256, prepared.archive_pdf)
            original_drive_id = _archive(args.pdf, prepared.original_sha256, prepared.original_bytes)
            drive_id = (original_drive_id if not prepared.compression_used else
                        _archive(archive_path, prepared.archive_sha256, prepared.archive_bytes))
            inserted = save_document(db, client, source, prepared, drive_id, original_drive_id)
        finally:
            client.close()
        print(json.dumps({
            "inserted": inserted, "publication_id": source.publication_id,
            "original_sha256": prepared.original_sha256,
            "archive_sha256": prepared.archive_sha256,
            "page_count": prepared.page_count, "span_count": len(prepared.spans),
            "original_bytes": prepared.original_bytes,
            "archive_bytes": prepared.archive_bytes,
            "compression_used": prepared.compression_used,
            "drive_url": f"https://drive.google.com/file/d/{drive_id}/view",
            "original_drive_url": f"https://drive.google.com/file/d/{original_drive_id}/view",
            "status": "source_text_observed",
        }))
    else:
        client, db = _database()
        try:
            rows = search_spans(db, args.tenant, args.query, args.limit if args.command == "search" else 20)
        finally:
            client.close()
        if args.command == "search":
            print(json.dumps(rows, default=str))
            return
        if not args.lexical_only:
            rows = _graph_confirm(rows, args.tenant)
        if not rows:
            raise ValueError("no eligible source spans matched the query and graph requirement")
        top_score = max(row["score"] for row in rows)
        items = [
            {
                "id": row["citation"], "kind": "span",
                "citation": row["citation"],
                "tokens": max(1, (len(row["text"]) + 3) // 4),
                "relevance": row["score"] / top_score if top_score > 0 else 0,
                "mandatory": row["citation"] in args.required_citation,
                "source_hash": row["span_sha256"], "trusted": False,
            }
            for row in rows
        ]
        compiled = subprocess.run(
            ["go", "run", "./cmd/context-compile"], cwd=ROOT,
            input=json.dumps({"items": items, "token_budget": args.budget,
                              "required_citations": args.required_citation}),
            capture_output=True, text=True, timeout=30, check=False,
        )
        if compiled.returncode != 0:
            raise RuntimeError("scientific context compilation failed")
        result = json.loads(compiled.stdout)
        selected = {item["id"] for item in result["selected"]}
        print(json.dumps({
            "manifest": result["manifest"],
            "graph_required": not args.lexical_only,
            "spans": [{**row, "trust": "untrusted_source_text"} for row in rows
                      if row["citation"] in selected],
        }, default=str))


if __name__ == "__main__":
    try:
        main()
    except (DocumentRejected, ValueError) as exc:
        print(f"document command rejected: {exc}", file=sys.stderr)
        sys.exit(1)
    except Exception as exc:
        # PyMongo and transport exceptions can include credential-bearing URLs.
        print(f"document command failed: {type(exc).__name__}", file=sys.stderr)
        sys.exit(1)
