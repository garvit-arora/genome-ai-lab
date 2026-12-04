"""Archive-to-index controller; PDF parsing occurs only in a pinned KVM VM."""

from __future__ import annotations

import argparse
import hashlib
import json
import os
import re
import subprocess
import sys
from datetime import datetime, timedelta, timezone
from pathlib import Path

from pymongo import ASCENDING, ReturnDocument
from pymongo.errors import DuplicateKeyError

from .archive_scheduler import arxiv_pdf_url
from .cli import ROOT, _database
from .pipeline import EXTRACTOR_VERSION, MAX_PDF_BYTES
from .repository import DocumentSource, ensure_indexes, save_document, verify_catalog_observation
from .vm_runner import ExtractionInvalid, qemu_command, parse_in_vm

MAX_PER_RUN = 2
MAX_ATTEMPTS = 5
MAX_DB_BYTES = 250 << 20
INDEX_HEADROOM_BYTES = 2 << 20
SHA = re.compile(r"^[0-9a-f]{64}$")
DRIVE_ID = re.compile(r"^[A-Za-z0-9_-]{10,}$")


def _storage_budget_ok(db) -> bool:
    stats = db.command("dbStats")
    used = int(stats.get("storageSize", 0)) + int(stats.get("indexSize", 0))
    return used + INDEX_HEADROOM_BYTES <= MAX_DB_BYTES


def _lease(db, archive: dict) -> dict | None:
    now = datetime.now(timezone.utc)
    key = archive["_id"] + ":" + EXTRACTOR_VERSION
    try:
        return db.paper_index_jobs.find_one_and_update(
            {"_id": key, "$or": [
                {"status": {"$exists": False}},
                {"status": "retry", "next_attempt_at": {"$lte": now}},
                {"status": "leased", "lease_until": {"$lte": now}},
            ]},
            {"$set": {"status": "leased", "lease_until": now + timedelta(minutes=10)},
             "$setOnInsert": {"tenant_id": archive["tenant_id"],
                              "archive_id": archive["_id"],
                              "publication_id": archive["publication_id"],
                              "version_id": archive["version_id"],
                              "extractor_version": EXTRACTOR_VERSION,
                              "created_at": now},
             "$inc": {"fence": 1, "attempts": 1}},
            upsert=True, return_document=ReturnDocument.AFTER,
        )
    except DuplicateKeyError:
        return None


def _finish(db, lease: dict, fields: dict) -> None:
    result = db.paper_index_jobs.update_one(
        {"_id": lease["_id"], "status": "leased", "fence": lease["fence"]},
        {"$set": fields, "$unset": {"lease_until": ""}},
    )
    if result.matched_count != 1:
        raise RuntimeError("index job lease lost")


def _verified_pdf(archive: dict) -> bytes:
    executable = os.environ.get("RESEARCHOS_DRIVE_GET", "")
    if not executable or not Path(executable).is_file():
        raise RuntimeError("verified Drive download helper unavailable")
    result = subprocess.run(
        [executable, "-file-id", archive["drive_file_id"],
         "-sha256", archive["sha256"], "-size", str(archive["bytes"])],
        cwd=ROOT, capture_output=True, timeout=180, check=False,
    )
    if result.returncode != 0 or len(result.stdout) > 4096:
        raise RuntimeError("verified Drive download failed")
    try:
        record = json.loads(result.stdout)
        if (record["sha256"] != archive["sha256"]
            or record["size_bytes"] != archive["bytes"]
            or record["storage_key"] != archive["sha256"][:2] + "/" + archive["sha256"]):
            raise ValueError("download identity mismatch")
    except (KeyError, TypeError, ValueError) as exc:
        raise RuntimeError("verified Drive download response invalid") from exc
    path = ROOT / ".local" / "index-inputs" / archive["sha256"][:2] / archive["sha256"]
    try:
        data = path.read_bytes()
    finally:
        # Indexing holds the verified bytes in memory; avoid a growing PDF
        # cache on a small host. A concurrent job can safely re-download.
        try:
            path.unlink(missing_ok=True)
        except OSError:
            pass  # Another reader can retain the CAS entry; a janitor is needed.
    if len(data) != archive["bytes"] or hashlib.sha256(data).hexdigest() != archive["sha256"]:
        raise RuntimeError("downloaded PDF hash mismatch")
    return data


def _candidate_source(db, tenant: str, archive: dict) -> DocumentSource | None:
    if (archive.get("tenant_id") != tenant or archive.get("status") != "done"
        or not isinstance(archive.get("bytes"), int) or not 8 <= archive["bytes"] <= MAX_PDF_BYTES
        or not isinstance(archive.get("sha256"), str) or not SHA.fullmatch(archive["sha256"])
        or not isinstance(archive.get("drive_file_id"), str) or not DRIVE_ID.fullmatch(archive["drive_file_id"])
        or not isinstance(archive.get("canonical_url"), str)
        or arxiv_pdf_url(archive["canonical_url"]) is None
        or archive.get("arxiv_id") != arxiv_pdf_url(archive["canonical_url"])[0]):
        return None
    observation = db.publication_observations.find_one(
        {"tenant_id": tenant, "version_id": archive["version_id"],
         "publication_id": archive["publication_id"],
         "canonical_url": archive["canonical_url"]},
        {"_id": 0, "title": 1},
    )
    if not observation or not isinstance(observation.get("title"), str):
        return None
    return DocumentSource(tenant, archive["publication_id"], archive["version_id"],
                          observation["title"], archive["canonical_url"])


def run_once(limit: int = 1, dry_run: bool = False) -> dict:
    if not 1 <= limit <= MAX_PER_RUN:
        raise ValueError("index batch limit outside bounds")
    tenant = os.environ.get("RESEARCH_TENANT_ID", "")
    if not tenant or len(tenant) > 80:
        raise ValueError("research tenant is not configured")
    if not dry_run:
        qemu_command()  # Fail before taking a lease or opening Mongo.
        if not Path(os.environ.get("RESEARCHOS_DRIVE_GET", "")).is_file():
            raise ValueError("verified Drive helper is not configured")
    client, db = _database()
    summary = {"examined": 0, "eligible": 0, "indexed": 0, "failed": 0,
               "dry_run": dry_run, "blocked_by_budget": False,
               "scope": "archived_arxiv_pdf"}
    try:
        if not dry_run:
            db.paper_index_jobs.create_index([("tenant_id", ASCENDING), ("status", ASCENDING), ("next_attempt_at", ASCENDING)])
            ensure_indexes(db)
        archives = db.paper_archives.find(
            {"tenant_id": tenant, "status": "done"},
        ).sort("archived_at", ASCENDING).limit(10_000)
        for archive in archives:
            summary["examined"] += 1
            source = _candidate_source(db, tenant, archive)
            if source is None:
                continue
            link_id = f"{len(tenant)}:{tenant}:{source.version_id}"
            if db.document_observation_links.find_one(
                {"_id": link_id, "tenant_id": tenant,
                 "original_sha256": archive["sha256"],
                 "extractor_version": EXTRACTOR_VERSION}, {"_id": 1}):
                if not dry_run:
                    now = datetime.now(timezone.utc)
                    db.paper_index_jobs.update_one(
                        {"_id": archive["_id"] + ":" + EXTRACTOR_VERSION,
                         "tenant_id": tenant,
                         "$or": [{"status": "retry"},
                                 {"status": "leased", "lease_until": {"$lte": now}}]},
                        {"$set": {"status": "done", "indexed_at": now,
                                  "document_sha256": archive["sha256"]},
                         "$unset": {"lease_until": ""}},
                    )
                continue
            summary["eligible"] += 1
            if dry_run:
                if summary["eligible"] >= limit:
                    break
                continue
            if not _storage_budget_ok(db):
                summary["blocked_by_budget"] = True
                break
            lease = _lease(db, archive)
            if lease is None:
                continue
            try:
                verify_catalog_observation(db, source)
                original = _verified_pdf(archive)
                prepared = parse_in_vm(original, source.title)
                inserted = save_document(db, client, source, prepared,
                                         archive["drive_file_id"], archive["drive_file_id"])
                _finish(db, lease, {"status": "done", "indexed_at": datetime.now(timezone.utc),
                                    "document_sha256": prepared.original_sha256,
                                    "span_count": len(prepared.spans)})
                summary["indexed"] += int(inserted)
            except Exception as exc:
                attempts = lease["attempts"]
                _finish(db, lease, {"status": "blocked" if attempts >= MAX_ATTEMPTS else "retry",
                                    "error_class": type(exc).__name__,
                                    "next_attempt_at": datetime.now(timezone.utc) + timedelta(hours=min(2 ** attempts, 24))})
                summary["failed"] += 1
            if summary["indexed"] + summary["failed"] >= limit:
                break
        return summary
    finally:
        client.close()


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--limit", type=int, default=1)
    parser.add_argument("--dry-run", action="store_true")
    parser.add_argument("--check", action="store_true", help="validate configured VM without indexing")
    args = parser.parse_args()
    try:
        if args.check:
            qemu_command()
            if not Path(os.environ.get("RESEARCHOS_DRIVE_GET", "")).is_file():
                raise ValueError("verified Drive helper is not configured")
            print(json.dumps({"vm_indexer_ready": True}))
        else:
            print(json.dumps(run_once(args.limit, args.dry_run)))
    except Exception as exc:
        # Driver and subprocess errors can contain credentials or host paths.
        print(f"paper indexing unavailable: {type(exc).__name__}", file=sys.stderr)
        sys.exit(1)


if __name__ == "__main__":
    main()
