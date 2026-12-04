"""Bounded, idempotent raw-PDF archival from cataloged arXiv observations.

This host task does not parse PDF internals or execute downloaded content.
Mongo leases fence overlapping scheduler runs; Drive upload is reconciled by
the existing hash-aware adapter on retry.
"""

from __future__ import annotations

import argparse
import hashlib
import json
import os
import re
import sys
import time
import urllib.parse
import urllib.request
from datetime import datetime, timedelta, timezone
from pathlib import Path

from pymongo import ASCENDING, ReturnDocument
from pymongo.errors import DuplicateKeyError

from .cli import ROOT, _archive, _database

ARXIV_ABS = re.compile(r"^https://arxiv\.org/abs/([0-9]{4}\.[0-9]{4,5}(?:v[0-9]+)?)$")
MAX_PDF_BYTES = 64 << 20
MAX_DB_BYTES = 300 << 20
MAX_ARCHIVE_BYTES = 2 << 30
MAX_DAILY_BYTES = 64 << 20
MAX_PER_RUN = 2
LEASE_MINUTES = 10
MAX_ATTEMPTS = 5


class PermanentArchiveError(Exception):
    pass


class ArxivOnlyRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, request, fp, code, msg, headers, newurl):
        parsed = urllib.parse.urlparse(newurl)
        if parsed.scheme != "https" or parsed.hostname not in {"arxiv.org", "export.arxiv.org"}:
            raise PermanentArchiveError("unsafe PDF redirect")
        return super().redirect_request(request, fp, code, msg, headers, newurl)


def arxiv_pdf_url(canonical_url: str) -> tuple[str, str] | None:
    match = ARXIV_ABS.fullmatch(canonical_url)
    if not match:
        return None
    return match.group(1), "https://arxiv.org/pdf/" + match.group(1)


def download_pdf(arxiv_id: str, pdf_url: str, folder: Path) -> Path:
    folder.mkdir(parents=True, exist_ok=True)
    target = folder / f"{arxiv_id}.pdf"
    if target.exists():
        with target.open("rb") as existing:
            if target.stat().st_size <= MAX_PDF_BYTES and existing.read(5) == b"%PDF-":
                return target
        raise PermanentArchiveError("cached PDF failed validation")
    request = urllib.request.Request(pdf_url, headers={"User-Agent": "ResearchOS-PaperArchive/0.1"})
    opener = urllib.request.build_opener(ArxivOnlyRedirect)
    temporary = folder / f"{arxiv_id}.{os.getpid()}.tmp"
    try:
        with opener.open(request, timeout=30) as response, temporary.open("wb") as out:
            if urllib.parse.urlparse(response.url).hostname not in {"arxiv.org", "export.arxiv.org"}:
                raise PermanentArchiveError("unexpected PDF host")
            total = 0
            while block := response.read(64 << 10):
                total += len(block)
                if total > MAX_PDF_BYTES:
                    raise PermanentArchiveError("PDF exceeds archive size limit")
                out.write(block)
        with temporary.open("rb") as check:
            if total < 8 or check.read(5) != b"%PDF-":
                raise PermanentArchiveError("response is not a PDF")
        temporary.replace(target)
        return target
    finally:
        temporary.unlink(missing_ok=True)


def storage_budget_ok(db, upcoming_bytes: int = 0) -> bool:
    stats = db.command("dbStats")
    used_db = sum(int(stats.get(field, 0)) for field in ("storageSize", "indexSize"))
    if used_db >= MAX_DB_BYTES:
        return False
    archived = list(db.paper_archives.aggregate([
        {"$match": {"status": "done"}},
        {"$group": {"_id": None, "bytes": {"$sum": "$bytes"}}},
    ]))
    if (archived[0]["bytes"] if archived else 0) + upcoming_bytes > MAX_ARCHIVE_BYTES:
        return False
    day_ago = datetime.now(timezone.utc) - timedelta(days=1)
    recent = list(db.paper_archives.aggregate([
        {"$match": {"status": "done", "archived_at": {"$gte": day_ago}}},
        {"$group": {"_id": None, "bytes": {"$sum": "$bytes"}}},
    ]))
    return (recent[0]["bytes"] if recent else 0) + upcoming_bytes <= MAX_DAILY_BYTES


def _lease(db, arxiv_id: str, observation: dict) -> dict | None:
    now = datetime.now(timezone.utc)
    tenant_id = observation["tenant_id"]
    key = f"{len(tenant_id)}:{tenant_id}:arxiv:{arxiv_id}"
    filter_ = {"_id": key, "$or": [
        {"status": {"$exists": False}},
        {"status": "retry", "next_attempt_at": {"$lte": now}},
        {"status": "leased", "lease_until": {"$lte": now}},
    ]}
    update = {"$set": {"status": "leased", "lease_until": now + timedelta(minutes=LEASE_MINUTES)},
              "$setOnInsert": {"arxiv_id": arxiv_id,
                               "tenant_id": observation["tenant_id"],
                               "publication_id": observation["publication_id"],
                               "version_id": observation["version_id"],
                               "canonical_url": observation["canonical_url"],
                               "created_at": now},
              "$inc": {"fence": 1, "attempts": 1}}
    try:
        return db.paper_archives.find_one_and_update(
            filter_, update, upsert=True, return_document=ReturnDocument.AFTER,
        )
    except DuplicateKeyError:
        return None


def _finish(db, lease: dict, fields: dict) -> None:
    result = db.paper_archives.update_one(
        {"_id": lease["_id"], "status": "leased", "fence": lease["fence"]},
        {"$set": fields, "$unset": {"lease_until": ""}},
    )
    if result.matched_count != 1:
        raise RuntimeError("archive lease lost before completion")


def _defer_for_budget(db, lease: dict) -> None:
    """Release a lease without treating an operator budget as a PDF failure."""
    result = db.paper_archives.update_one(
        {"_id": lease["_id"], "status": "leased", "fence": lease["fence"]},
        {"$set": {"status": "retry", "next_attempt_at": datetime.now(timezone.utc) + timedelta(hours=1),
                  "error_class": "StorageBudget", "error_code": "storage_budget"},
         "$unset": {"lease_until": ""}, "$inc": {"attempts": -1}},
    )
    if result.matched_count != 1:
        raise RuntimeError("archive lease lost before budget deferral")


def run_once(limit: int = MAX_PER_RUN, dry_run: bool = False) -> dict:
    if not 1 <= limit <= MAX_PER_RUN:
        raise ValueError("archive batch limit outside bounds")
    client, db = _database()
    summary = {"eligible_examined": 0, "archived": 0, "failed": 0,
               "dry_run": dry_run,
               "blocked_by_budget": False, "scope": "cataloged_arxiv_pdfs_only"}
    try:
        db.paper_archives.create_index([("status", ASCENDING), ("next_attempt_at", ASCENDING)])
        if not storage_budget_ok(db):
            summary["blocked_by_budget"] = True
            return summary
        observations = db.publication_observations.find(
            {"canonical_url": {"$regex": r"^https://arxiv\.org/abs/"}},
            {"_id": 0, "tenant_id": 1, "publication_id": 1,
             "version_id": 1, "canonical_url": 1},
        ).sort("observed_at", ASCENDING).limit(10_000)
        for observation in observations:
            parsed = arxiv_pdf_url(observation.get("canonical_url", ""))
            if parsed is None:
                continue
            arxiv_id, pdf_url = parsed
            summary["eligible_examined"] += 1
            if dry_run:
                existing = db.paper_archives.find_one(
                    {"_id": f"{len(observation['tenant_id'])}:{observation['tenant_id']}:arxiv:{arxiv_id}"},
                    {"_id": 0, "status": 1},
                )
                if existing is None:
                    summary["would_attempt"] = summary.get("would_attempt", 0) + 1
                    if summary["would_attempt"] >= limit:
                        break
                continue
            lease = _lease(db, arxiv_id, observation)
            if lease is None:
                continue
            try:
                path = download_pdf(arxiv_id, pdf_url, ROOT / ".local" / "paper-downloads")
                size = path.stat().st_size
                if not storage_budget_ok(db, size):
                    summary["blocked_by_budget"] = True
                    _defer_for_budget(db, lease)
                    break
                with path.open("rb") as source:
                    sha = hashlib.file_digest(source, "sha256").hexdigest()
                remote_id = _archive(path, sha, size)
                _finish(db, lease, {"status": "done", "pdf_url": pdf_url,
                                    "sha256": sha, "bytes": size,
                                    "drive_file_id": remote_id,
                                    "archived_at": datetime.now(timezone.utc)})
                summary["archived"] += 1
            except Exception as exc:
                permanent = isinstance(exc, PermanentArchiveError) or lease["attempts"] >= MAX_ATTEMPTS
                delay = min(2 ** min(lease["attempts"], 5), 24)
                _finish(db, lease, {"status": "blocked" if permanent else "retry",
                                    "error_class": type(exc).__name__,
                                    "error_code": str(exc) if isinstance(exc, PermanentArchiveError) else type(exc).__name__,
                                    "next_attempt_at": datetime.now(timezone.utc) + timedelta(hours=delay)})
                summary["failed"] += 1
            if summary["archived"] + summary["failed"] >= limit:
                break
            time.sleep(3)
    finally:
        client.close()
    return summary


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--limit", type=int, default=MAX_PER_RUN)
    parser.add_argument("--dry-run", action="store_true")
    args = parser.parse_args()
    try:
        print(json.dumps(run_once(args.limit, args.dry_run)))
    except Exception as exc:
        # Database and HTTP errors may include credential-bearing URLs.
        print(f"paper archive failed: {type(exc).__name__}", file=sys.stderr)
        sys.exit(1)


if __name__ == "__main__":
    main()
