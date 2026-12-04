"""Bounded PDF extraction and text-checked archive preparation.

Extracted spans are observations of document text, never verified claims.
Offsets refer to the versioned normalized page text reproduced by this parser.
"""

from __future__ import annotations

import hashlib
import io
import re
from dataclasses import dataclass
from pathlib import Path

from pypdf import PdfReader, PdfWriter

EXTRACTOR_VERSION = "pypdf-6.21.1/plain-section-spans-v2"
MAX_PDF_BYTES = 16 << 20
MAX_PAGES = 100
MAX_TEXT_CHARS = 300_000
MAX_SPANS = 300
SPAN_CHARS = 1_200
HEADING = re.compile(
    r"(?im)^[ \t]*(?:(?:\d+(?:\.\d+)*\.?|[IVXLCDM]+\.)[ \t]+)?"
    r"(abstract|introduction|background|preliminaries|related work|"
    r"problem setup|methods?|methodology|approach|experimental setup|"
    r"experiments?|evaluation|results?|discussion|limitations?|"
    r"conclusions?|references)(?=[ \t]*(?:$|[—:]))"
)


class DocumentRejected(ValueError):
    """The PDF exceeds policy bounds or cannot be safely indexed."""


@dataclass(frozen=True)
class Span:
    page: int
    start: int
    end: int
    text: str
    section: str
    page_text_sha256: str
    span_sha256: str


@dataclass(frozen=True)
class PreparedDocument:
    original_sha256: str
    archive_sha256: str
    original_bytes: int
    archive_bytes: int
    page_count: int
    spans: tuple[Span, ...]
    page_text_hashes: tuple[str, ...]
    archive_pdf: bytes
    compression_used: bool


def _page_text(page: object) -> str:
    # pypdf's extracted text has no stable bounding boxes; page and character
    # offsets are the honest citation precision for this parser version.
    raw = page.extract_text(extraction_mode="plain") or ""
    raw = raw.replace("\r\n", "\n").replace("\r", "\n")
    return "\n".join(re.sub(r"[ \t]+", " ", line).strip() for line in raw.split("\n")).strip()


def _sha(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def prepare_pdf(path: Path) -> PreparedDocument:
    size = path.stat().st_size
    if size < 8 or size > MAX_PDF_BYTES:
        raise DocumentRejected("PDF size outside ingestion bounds")
    original = path.read_bytes()
    if not original.startswith(b"%PDF-"):
        raise DocumentRejected("not a PDF")
    try:
        reader = PdfReader(io.BytesIO(original), strict=True)
        if reader.is_encrypted or not 1 <= len(reader.pages) <= MAX_PAGES:
            raise DocumentRejected("encrypted, empty, or too many pages")
        page_texts = [_page_text(page) for page in reader.pages]
        if sum(map(len, page_texts)) > MAX_TEXT_CHARS:
            raise DocumentRejected("extracted text exceeds bound")
        if not any(page_texts):
            raise DocumentRejected("PDF has no extractable text; OCR review required")
        # Rewriting a PDF may alter metadata, signatures, forms or visuals.
        # This check proves only that extracted page text remains identical.
        writer = PdfWriter()
        writer.append_pages_from_reader(reader)
        for page in writer.pages:
            page.compress_content_streams()
        candidate_buf = io.BytesIO()
        writer.write(candidate_buf)
        candidate = candidate_buf.getvalue()
        if len(candidate) < len(original):
            check = PdfReader(io.BytesIO(candidate), strict=True)
            if len(check.pages) == len(reader.pages) and [_page_text(p) for p in check.pages] == page_texts:
                archive = candidate
            else:
                archive = original
        else:
            archive = original
    except DocumentRejected:
        raise
    except Exception as exc:
        raise DocumentRejected("PDF parsing or compression failed") from exc

    spans: list[Span] = []
    hashes: list[str] = []
    section = "unknown"
    for page_number, text in enumerate(page_texts, 1):
        page_hash = _sha(text.encode("utf-8"))
        hashes.append(page_hash)
        headings = list(HEADING.finditer(text))
        boundaries = [0] + [match.start() for match in headings] + [len(text)]
        for segment_index in range(len(boundaries) - 1):
            if segment_index > 0:
                section = headings[segment_index - 1].group(1).lower()
            segment_start, segment_end = boundaries[segment_index:segment_index + 2]
            start = segment_start
            while start < segment_end:
                end = min(start + SPAN_CHARS, segment_end)
                if end < segment_end:
                    window = text[start:end]
                    boundary = max(window.rfind("\n"), window.rfind(" "))
                    if boundary >= SPAN_CHARS * 3 // 4:
                        end = start + boundary + 1
                body = text[start:end]
                if not body.strip():
                    start = end
                    continue
                spans.append(Span(page_number, start, end, body, section, page_hash, _sha(body.encode("utf-8"))))
                if len(spans) > MAX_SPANS:
                    raise DocumentRejected("too many source spans")
                start = end
    return PreparedDocument(
        original_sha256=_sha(original),
        archive_sha256=_sha(archive),
        original_bytes=len(original),
        archive_bytes=len(archive),
        page_count=len(page_texts),
        spans=tuple(spans),
        page_text_hashes=tuple(hashes),
        archive_pdf=archive,
        compression_used=archive != original,
    )
