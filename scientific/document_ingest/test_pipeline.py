import tempfile
import unittest
from pathlib import Path

from pypdf import PdfReader, PdfWriter
from pypdf.generic import DecodedStreamObject, NameObject

from scientific.document_ingest.pipeline import DocumentRejected, prepare_pdf


class PipelineTests(unittest.TestCase):
    def test_labeled_pdf_has_reproducible_spans(self) -> None:
        result = prepare_pdf(Path("scientific/document_ingest/testdata/smoke.pdf"))
        self.assertEqual(result.page_count, 1)
        self.assertEqual(result.spans[0].page, 1)
        self.assertEqual(result.spans[0].start, 0)
        self.assertIn("storage test", result.spans[0].text)
        self.assertLessEqual(result.archive_bytes, result.original_bytes)
        self.assertEqual(result.compression_used, result.archive_sha256 != result.original_sha256)

    def test_rejects_non_pdf(self) -> None:
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / "not.pdf"
            path.write_bytes(b"not a pdf document")
            with self.assertRaisesRegex(DocumentRejected, "not a PDF"):
                prepare_pdf(path)

    def test_text_preserving_content_stream_compression(self) -> None:
        source = PdfReader("scientific/document_ingest/testdata/smoke.pdf")
        writer = PdfWriter()
        writer.append_pages_from_reader(source)
        page = writer.pages[0]
        stream = DecodedStreamObject()
        stream.set_data(page.get_contents().get_data() * 100)
        page[NameObject("/Contents")] = writer._add_object(stream)
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / "uncompressed.pdf"
            writer.write(path)
            result = prepare_pdf(path)
            self.assertTrue(result.compression_used)
            self.assertLess(result.archive_bytes, result.original_bytes)
            self.assertEqual(result.page_count, 1)


if __name__ == "__main__":
    unittest.main()
