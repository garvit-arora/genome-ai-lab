import os
import unittest
from unittest.mock import Mock, patch

from scientific.document_ingest.index_scheduler import (
    INDEX_HEADROOM_BYTES, MAX_DB_BYTES, _candidate_source, _storage_budget_ok, run_once,
)
from scientific.document_ingest.vm_runner import IsolationUnavailable


class IndexSchedulerTests(unittest.TestCase):
    def test_free_tier_storage_guard(self) -> None:
        db = Mock()
        db.command.return_value = {"storageSize": MAX_DB_BYTES - INDEX_HEADROOM_BYTES,
                                   "indexSize": 0}
        self.assertTrue(_storage_budget_ok(db))
        db.command.return_value["indexSize"] = 1
        self.assertFalse(_storage_budget_ok(db))

    def test_no_database_or_pdf_access_without_vm(self) -> None:
        with patch.dict(os.environ, {"RESEARCH_TENANT_ID": "test-tenant", "WORKER_ISOLATION": "local_vetted"}), \
             patch("scientific.document_ingest.index_scheduler._database") as database:
            with self.assertRaises(IsolationUnavailable):
                run_once(1)
            database.assert_not_called()

    def test_candidate_requires_exact_catalog_and_verified_archive(self) -> None:
        db = Mock()
        db.publication_observations.find_one.return_value = {"title": "Real paper"}
        archive = {"tenant_id": "tenant", "status": "done", "bytes": 1024,
                   "sha256": "a" * 64, "drive_file_id": "file123456789",
                   "version_id": "version", "publication_id": "paper",
                   "canonical_url": "https://arxiv.org/abs/2501.12345",
                   "arxiv_id": "2501.12345"}
        source = _candidate_source(db, "tenant", archive)
        self.assertEqual(source.title, "Real paper")
        self.assertEqual(db.publication_observations.find_one.call_args.args[0]["version_id"], "version")
        for change in ({"status": "retry"}, {"bytes": 17 << 20},
                       {"sha256": "wrong"}, {"drive_file_id": "bad"},
                       {"arxiv_id": "other"}):
            self.assertIsNone(_candidate_source(db, "tenant", {**archive, **change}))
        self.assertIsNone(_candidate_source(db, "other-tenant", archive))


if __name__ == "__main__":
    unittest.main()
