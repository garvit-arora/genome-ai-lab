"""Bounded QEMU/KVM PDF parser boundary; never parses PDF bytes on the host.

The operator-supplied, pinned guest image must boot ``vm_guest.py`` on ttyS0.
QEMU receives the PDF over serial; it has no network or host filesystem mount.
This adapter is intentionally unavailable without a configured KVM host/image.
"""

from __future__ import annotations

import hashlib
import json
import os
import re
import subprocess
import threading
from pathlib import Path

from .pipeline import EXTRACTOR_VERSION, MAX_PAGES, MAX_PDF_BYTES, MAX_SPANS, MAX_TEXT_CHARS, SPAN_CHARS, PreparedDocument, Span

MAX_VM_OUTPUT = 4 << 20
VM_TIMEOUT_SECONDS = 180
RESULT_PREFIX = b"RESEARCHOS_PDF_RESULT:"
READY_PREFIX = b"RESEARCHOS_PDF_READY\n"
SHA = re.compile(r"^[0-9a-f]{64}$")


class IsolationUnavailable(RuntimeError):
    pass


class ExtractionInvalid(ValueError):
    pass


def qemu_command() -> list[str]:
    if os.environ.get("WORKER_ISOLATION") != "hardware":
        raise IsolationUnavailable("hardware VM isolation is not configured")
    executable = Path(os.environ.get("PDF_INDEX_QEMU", ""))
    image = Path(os.environ.get("PDF_INDEX_VM_IMAGE", ""))
    expected = os.environ.get("PDF_INDEX_VM_IMAGE_SHA256", "")
    expected_binary = os.environ.get("PDF_INDEX_QEMU_SHA256", "")
    if (executable.name != "qemu-system-x86_64" or not executable.is_absolute() or not executable.is_file()
        or not image.is_absolute() or not image.is_file()
        or not SHA.fullmatch(expected) or not SHA.fullmatch(expected_binary)
        or any(char in str(image) for char in ",\r\n")):
        raise IsolationUnavailable("pinned QEMU parser image is unavailable")
    with executable.open("rb") as binary:
        binary_digest = hashlib.file_digest(binary, "sha256").hexdigest()
    if binary_digest != expected_binary:
        raise IsolationUnavailable("QEMU binary hash mismatch")
    with image.open("rb") as source:
        digest = hashlib.file_digest(source, "sha256").hexdigest()
    if digest != expected:
        raise IsolationUnavailable("QEMU parser image hash mismatch")
    if os.name != "posix" or not Path("/dev/kvm").exists():
        raise IsolationUnavailable("QEMU/KVM host is unavailable")
    return [str(executable), "-no-user-config", "-nodefaults", "-machine", "q35,accel=kvm",
            "-m", "1024", "-smp", "1", "-nic", "none", "-display", "none",
            "-monitor", "none", "-serial", "stdio", "-no-reboot", "-snapshot",
            "-drive", f"file={image},format=qcow2,if=virtio,readonly=on"]


def decode_result(raw: bytes, original: bytes, title: str) -> PreparedDocument:
    if len(raw) > MAX_VM_OUTPUT or not original.startswith(b"%PDF-") or len(original) > MAX_PDF_BYTES:
        raise ExtractionInvalid("VM result or input outside bounds")
    lines = [line[len(RESULT_PREFIX):] for line in raw.splitlines() if line.startswith(RESULT_PREFIX)]
    if len(lines) != 1:
        raise ExtractionInvalid("VM returned no unique framed result")
    try:
        result = json.loads(lines[0])
        if result["extractor_version"] != EXTRACTOR_VERSION:
            raise ExtractionInvalid("extractor version mismatch")
        if result["original_sha256"] != hashlib.sha256(original).hexdigest():
            raise ExtractionInvalid("PDF hash mismatch")
        pages = result["page_text_hashes"]
        rows = result["spans"]
        if (not isinstance(pages, list) or not 1 <= len(pages) <= MAX_PAGES
            or not isinstance(rows, list) or not 1 <= len(rows) <= MAX_SPANS
            or any(not isinstance(item, str) or not SHA.fullmatch(item) for item in pages)):
            raise ExtractionInvalid("VM page or span count invalid")
        spans = []
        total = 0
        prior_end: dict[int, int] = {}
        for row in rows:
            page, start, end = row["page"], row["start"], row["end"]
            body, section = row["text"], row["section"]
            if (type(page) is not int or type(start) is not int or type(end) is not int
                or not 1 <= page <= len(pages) or start < 0 or end <= start
                or end - start > SPAN_CHARS or start < prior_end.get(page, 0)
                or not isinstance(body, str) or len(body) != end - start
                or not isinstance(section, str) or len(section) > 64
                or row["page_text_sha256"] != pages[page - 1]
                or row["span_sha256"] != hashlib.sha256(body.encode()).hexdigest()):
                raise ExtractionInvalid("VM source span invalid")
            total += len(body)
            prior_end[page] = end
            spans.append(Span(page, start, end, body, section, pages[page - 1], row["span_sha256"]))
        if total > MAX_TEXT_CHARS:
            raise ExtractionInvalid("VM source text exceeds bound")
        normalize = lambda value: "".join(char for char in value.casefold() if char.isalnum())
        first_page = "".join(span.text for span in spans if span.page == 1)
        if not normalize(title) or normalize(title) not in normalize(first_page):
            raise ExtractionInvalid("PDF first page does not contain catalog title")
        digest = hashlib.sha256(original).hexdigest()
        return PreparedDocument(digest, digest, len(original), len(original), len(pages),
                                tuple(spans), tuple(pages), original, False)
    except (KeyError, TypeError, ValueError, UnicodeError) as exc:
        if isinstance(exc, ExtractionInvalid):
            raise
        raise ExtractionInvalid("VM result schema invalid") from exc


def parse_in_vm(original: bytes, title: str) -> PreparedDocument:
    command = qemu_command()
    if not 8 <= len(original) <= MAX_PDF_BYTES:
        raise ExtractionInvalid("PDF size outside parser bounds")
    payload = len(original).to_bytes(4, "big") + original
    process = subprocess.Popen(command, stdin=subprocess.PIPE, stdout=subprocess.PIPE,
                               stderr=subprocess.DEVNULL, bufsize=0,
                               env={"PATH": "/usr/bin:/bin", "LANG": "C"})
    timed_out = False
    def stop() -> None:
        nonlocal timed_out
        timed_out = True
        if process.poll() is None:
            process.kill()
    timer = threading.Timer(VM_TIMEOUT_SECONDS, stop)
    timer.start()
    writer: threading.Thread | None = None
    output = bytearray()
    try:
        assert process.stdout is not None
        framed = False
        while chunk := process.stdout.read(4096):
            output.extend(chunk)
            if len(output) > MAX_VM_OUTPUT:
                process.kill()
                raise ExtractionInvalid("VM output exceeds bound")
            if writer is None and READY_PREFIX in output:
                def send() -> None:
                    try:
                        assert process.stdin is not None
                        process.stdin.write(payload)
                        process.stdin.close()
                    except (BrokenPipeError, OSError):
                        pass
                writer = threading.Thread(target=send, daemon=True)
                writer.start()
            prefix_at = output.find(RESULT_PREFIX)
            if prefix_at >= 0 and b"\n" in output[prefix_at:]:
                framed = True
                break
        if framed and process.poll() is None:
            process.kill()  # Teardown is host-owned, even if guest stays up.
        process.wait(timeout=5)
        if writer is not None:
            writer.join(timeout=1)
        if timed_out or not framed:
            raise ExtractionInvalid("VM parser failed or timed out")
        return decode_result(bytes(output), original, title)
    finally:
        timer.cancel()
        if process.poll() is None:
            process.kill()
            process.wait(timeout=5)
        if process.stdout is not None:
            process.stdout.close()
        if process.stdin is not None and not process.stdin.closed:
            process.stdin.close()
