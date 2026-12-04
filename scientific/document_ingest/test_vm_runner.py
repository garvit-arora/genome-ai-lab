import hashlib
import json
import os
import subprocess
import sys
import unittest
from pathlib import Path
from unittest.mock import patch

from scientific.document_ingest.pipeline import EXTRACTOR_VERSION, prepare_pdf
from scientific.document_ingest.vm_runner import (
    ExtractionInvalid, IsolationUnavailable, RESULT_PREFIX, READY_PREFIX, decode_result,
    parse_in_vm, qemu_command,
)


class VMRunnerTests(unittest.TestCase):
    def test_guest_protocol_on_trusted_fixture(self) -> None:
        original = Path("scientific/document_ingest/testdata/smoke.pdf").read_bytes()
        request = len(original).to_bytes(4, "big") + original
        guest = subprocess.run([sys.executable, "-m", "scientific.document_ingest.vm_guest"],
                               input=request, capture_output=True, timeout=10)
        self.assertEqual(guest.returncode, 0)
        self.assertTrue(guest.stdout.startswith(READY_PREFIX + RESULT_PREFIX))
        title = prepare_pdf(Path("scientific/document_ingest/testdata/smoke.pdf")).spans[0].text.strip().splitlines()[0]
        self.assertGreater(len(decode_result(guest.stdout, original, title).spans), 0)

    def test_host_handshake_with_trusted_fixture_process(self) -> None:
        path = Path("scientific/document_ingest/testdata/smoke.pdf")
        original = path.read_bytes()
        title = prepare_pdf(path).spans[0].text.strip().splitlines()[0]
        with patch("scientific.document_ingest.vm_runner.qemu_command",
                   return_value=[sys.executable, "-m", "scientific.document_ingest.vm_guest"]):
            result = parse_in_vm(original, title)
        self.assertEqual(result.original_sha256, hashlib.sha256(original).hexdigest())

    def test_local_vetted_cannot_dispatch_untrusted_pdf(self) -> None:
        with patch.dict(os.environ, {"WORKER_ISOLATION": "local_vetted"}):
            with self.assertRaises(IsolationUnavailable):
                qemu_command()

    def test_guest_result_validated_without_parsing_host_pdf(self) -> None:
        path = Path("scientific/document_ingest/testdata/smoke.pdf")
        original = path.read_bytes()
        prepared = prepare_pdf(path)  # Trusted test fixture only.
        rows = [{"page": s.page, "start": s.start, "end": s.end,
                 "text": s.text, "section": s.section,
                 "page_text_sha256": s.page_text_sha256,
                 "span_sha256": s.span_sha256} for s in prepared.spans]
        payload = {"extractor_version": EXTRACTOR_VERSION,
                   "original_sha256": hashlib.sha256(original).hexdigest(),
                   "page_text_hashes": list(prepared.page_text_hashes), "spans": rows}
        title = prepared.spans[0].text.strip().splitlines()[0]
        framed = RESULT_PREFIX + json.dumps(payload).encode() + b"\n"
        result = decode_result(framed, original, title)
        self.assertEqual(result.original_sha256, payload["original_sha256"])
        self.assertEqual(len(result.spans), len(rows))
        self.assertFalse(result.compression_used)
        payload["spans"][0]["text"] = "tampered"
        with self.assertRaises(ExtractionInvalid):
            decode_result(RESULT_PREFIX + json.dumps(payload).encode() + b"\n", original, title)

    def test_unframed_or_wrong_document_rejected(self) -> None:
        original = Path("scientific/document_ingest/testdata/smoke.pdf").read_bytes()
        for output in (b"{}", RESULT_PREFIX + b"{}\n"):
            with self.assertRaises(ExtractionInvalid):
                decode_result(output, original, "Test")


if __name__ == "__main__":
    unittest.main()
