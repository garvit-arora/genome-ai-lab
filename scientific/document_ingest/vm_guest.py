"""Guest-only serial agent for a pinned disposable QEMU parser image.

The image boots this module on ttyS0 with no credentials or network. The guest
signals ready, then reads a four-byte big-endian length and bounded PDF bytes.
It emits one framed JSON result.
"""

from __future__ import annotations

import json
import sys
import tempfile
from pathlib import Path

try:
    import termios
    import tty
except ImportError:  # Windows test fixture only; production guest is Linux.
    termios = None
    tty = None

from .pipeline import EXTRACTOR_VERSION, MAX_PDF_BYTES, prepare_pdf
from .vm_runner import RESULT_PREFIX

READY_PREFIX = b"RESEARCHOS_PDF_READY\n"


def _read_exact(length: int) -> bytes:
    data = bytearray()
    while len(data) < length:
        chunk = sys.stdin.buffer.read(length - len(data))
        if not chunk:
            raise ValueError("guest input truncated")
        data.extend(chunk)
    return bytes(data)


def main() -> None:
    if termios is not None:
        try:
            before = termios.tcgetattr(sys.stdin.fileno())
        except termios.error:
            before = None  # Trusted pipe fixture only.
    else:
        before = None
    if before is not None and tty is not None:
        tty.setraw(sys.stdin.fileno())
    sys.stdout.buffer.write(READY_PREFIX)
    sys.stdout.buffer.flush()
    length = int.from_bytes(_read_exact(4), "big")
    if not 8 <= length <= MAX_PDF_BYTES:
        raise ValueError("guest PDF size outside bounds")
    pdf = _read_exact(length)
    with tempfile.TemporaryDirectory(prefix="researchos-pdf-") as directory:
        path = Path(directory) / "input.pdf"
        path.write_bytes(pdf)
        prepared = prepare_pdf(path)
    result = {
        "extractor_version": EXTRACTOR_VERSION,
        "original_sha256": prepared.original_sha256,
        "page_text_hashes": prepared.page_text_hashes,
        "spans": [{"page": span.page, "start": span.start, "end": span.end,
                   "text": span.text, "section": span.section,
                   "page_text_sha256": span.page_text_sha256,
                   "span_sha256": span.span_sha256} for span in prepared.spans],
    }
    sys.stdout.buffer.write(RESULT_PREFIX + json.dumps(result, ensure_ascii=True,
                             separators=(",", ":")).encode() + b"\n")
    sys.stdout.buffer.flush()


if __name__ == "__main__":
    try:
        main()
    except Exception:
        # Do not send untrusted PDF text or implementation details on error.
        sys.exit(1)
