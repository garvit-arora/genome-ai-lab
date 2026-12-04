import tempfile
import unittest
from pathlib import Path

from scientific.document_ingest.archive_scheduler import (
    ArxivOnlyRedirect,
    PermanentArchiveError,
    arxiv_pdf_url,
    download_pdf,
    _defer_for_budget,
)


class ArchiveSchedulerTests(unittest.TestCase):
    def test_budget_deferral_preserves_retry_allowance(self) -> None:
        from unittest.mock import Mock

        db = Mock()
        db.paper_archives.update_one.return_value.matched_count = 1
        _defer_for_budget(db, {"_id": "archive-id", "fence": 3})
        filter_, update = db.paper_archives.update_one.call_args.args
        self.assertEqual(filter_, {"_id": "archive-id", "status": "leased", "fence": 3})
        self.assertEqual(update["$set"]["status"], "retry")
        self.assertEqual(update["$inc"], {"attempts": -1})

    def test_only_canonical_arxiv_ids_are_eligible(self) -> None:
        self.assertEqual(
            arxiv_pdf_url("https://arxiv.org/abs/2612.02458"),
            ("2612.02458", "https://arxiv.org/pdf/2612.02458"),
        )
        self.assertIsNone(arxiv_pdf_url("https://evil.example/pdf/2612.02458"))
        self.assertIsNone(arxiv_pdf_url("https://arxiv.org/abs/../../private"))

    def test_redirect_to_other_host_is_rejected(self) -> None:
        with self.assertRaises(PermanentArchiveError):
            ArxivOnlyRedirect().redirect_request(
                None, None, 302, "redirect", {}, "https://evil.example/pdf"
            )

    def test_invalid_cached_pdf_is_not_uploaded(self) -> None:
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / "2612.02458.pdf"
            path.write_bytes(b"not a pdf")
            with self.assertRaises(PermanentArchiveError):
                download_pdf("2612.02458", "https://arxiv.org/pdf/2612.02458", Path(directory))


if __name__ == "__main__":
    unittest.main()
