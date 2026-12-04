# Scientific PDF retrieval substrate

This package ingests a local PDF tied to an existing publication observation. It extracts page and section spans with exact offsets in versioned normalized page text, hashes every page/span, archives the original PDF in Google Drive, optionally archives a smaller text-equivalent optimized derivative, and writes bounded records to MongoDB in a transaction. The original is always the source of record. A Mongo text index supplies candidate retrieval; `context` applies the Go Scientific Context Compiler to a bounded candidate set and returns an auditable manifest. Search scores are navigation aids, not evidence or claim verification.

## Operator use (PowerShell from repository root)

```powershell
. .\scripts\load-local-env.ps1
python -m scientific.document_ingest.cli ingest --pdf .local\paper.pdf --tenant <tenant-id> --publication-id <publication-id> --version-id <observation-version-id> --title "Paper title" --url https://arxiv.org/abs/<id>
python -m scientific.document_ingest.cli search --tenant <tenant-id> --query "retrieval terms" --limit 8
python -m scientific.document_ingest.cli context --tenant <tenant-id> --query "retrieval terms" --budget 2000
```

The command checks the supplied identity, title and URL against an existing Mongo catalog observation and checks that the PDF first page contains that title. It then enforces size, page and extractable-text bounds; creates Mongo indexes; archives and download-verifies bytes through `cmd/drive-put`; and commits document, spans and catalog-version link in one Mongo transaction. Replays reuse the Drive file by SHA-256 and leave existing Mongo records unchanged. If a previous external upload succeeded but the Mongo transaction failed, rerun the command to reconcile by hash. Output contains only IDs, hashes and counts; credentials remain in ignored root `.env`. A title match is a provenance guard, not proof that every page belongs to the claimed publication.

Bounds: 16 MiB PDF, 100 pages, 300,000 extracted characters, 300 spans, 1,200 characters per span, 20 search candidates, and 20,000 context tokens. Scanned pages need a separate OCR review path. PDF rewriting is accepted only when it saves bytes and page text remains identical; this does **not** prove visual, metadata, signature or annotation equivalence. The original PDF is archived independently whenever a derivative is selected.

Manual operator ingestion is the only PDF-to-span path exercised on a real PDF so far. Automatic raw archiving is described below; it does not itself create source spans. A scheduled graph projector projects indexed spans to Relate. `context` requires exact graph provenance by default; `--lexical-only` is a diagnostic escape hatch. The isolated parser adapter below has no live VM validation yet. A claim parser, embedding model, answer generation and independent scientific verification remain open. Do not present source text or context selection as a research finding.

## Isolated archive-to-index queue

`scientific.document_ingest.index_scheduler` now selects already completed, hash-verified arXiv archives and exact catalog versions. `--dry-run --limit 2` reports eligible records without a VM or database writes. A real run requires `WORKER_ISOLATION=hardware`, an operator-built SHA-256-pinned QEMU/KVM parser image, a pinned QEMU binary, `/dev/kvm`, and the `cmd/drive-get` helper. The backend checks this configuration at startup when `INDEX_ENABLED=true`, then runs one bounded job per hourly cycle. It never parses a downloaded PDF inside the trusted backend. The worker protocol and image requirements are in `infra/vm/pdf-index/README.md`.

One job downloads the original PDF from Drive with the authoritative archive ID, size and SHA-256, sends the bytes to the guest over serial with networking and host mounts disabled, validates returned span hashes and bounds, then transactionally commits `research_documents`, `document_spans`, the catalog-version link and graph outbox. `paper_index_jobs` tracks fenced leases, retries and failures. A stored source span remains an observed extract, not a verified scientific claim. The current Windows development machine and Render free web container have no configured VM image/KVM host, so `INDEX_ENABLED` remains false and no live automatic PDF has been indexed by this queue.

## Scheduled raw PDF archive

`scientific.document_ingest.archive_scheduler` is a separate, conservative raw-byte archiver. It selects only cataloged `https://arxiv.org/abs/<modern-id>` records, downloads at most two PDFs per run, verifies each Drive upload by downloading and hashing it, and records completion/retry/blocked state in Mongo `paper_archives`. It does **not** parse downloaded PDFs or create source spans automatically. Mongo leases fence overlapping runs; retries back off, and a hash-based Drive lookup reconciles a remote upload whose Mongo completion was interrupted. This is a host scheduling adapter, not the target Go research scheduler.

Install the current-user Windows task from the repo root with `powershell -ExecutionPolicy Bypass -File .\scripts\install-paper-archive.ps1`. It runs hourly while that Windows user is logged in. The action loads ignored root `.env`, uses a pinned local `drive-put.exe` build and writes sanitized summaries to `.local/logs/paper-archive.log`. Inspect it with `Get-ScheduledTaskInfo -TaskName ResearchOS-PaperArchive` and inspect queue states in Mongo. Rebuild `drive-put.exe` and update the task if code or limits change. A dry run is `python -m scientific.document_ingest.archive_scheduler --limit 2 --dry-run` after loading `.env`.

Hard limits: two PDFs per run, 64 MiB per raw PDF, 64 MiB of completed archive bytes per rolling day, 2 GiB total app archive bytes recorded by this queue, and 300 MiB of Mongo storage plus indexes. These are protective caps, not measured Google Drive quota. Existing manually archived files are not counted in the queue cap. Source-specific adapters and rights checks are required before adding other sites. A source PDF archive is not a scientific finding or a claim verification.
