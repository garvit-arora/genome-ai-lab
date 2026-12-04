import io
import json
import unittest
from unittest.mock import patch

from scientific.document_ingest.cli import _graph_confirm


class GraphContextTests(unittest.TestCase):
    def test_only_matching_graph_provenance_is_eligible(self) -> None:
        rows = [
            {"span_id": "s1", "document_sha256": "a" * 64,
             "span_sha256": "b" * 64, "extractor_version": "v1",
             "observation_version_ids": ["pub-v1"]},
            {"span_id": "s2", "document_sha256": "a" * 64,
             "span_sha256": "c" * 64, "extractor_version": "v1",
             "observation_version_ids": ["pub-v1"]},
        ]
        links = [
            {"span_id": "s1", "document_sha256": "a" * 64,
             "span_sha256": "b" * 64, "extractor_version": "v1",
             "span_status": "source_text_observed", "link_status": "source_text_observed",
             "version_id": "pub-v1"},
            {"span_id": "s2", "document_sha256": "a" * 64,
             "span_sha256": "wrong", "extractor_version": "v1",
             "span_status": "source_text_observed", "link_status": "source_text_observed",
             "version_id": "pub-v1"},
        ]
        with patch.dict("os.environ", {"GRAPH_URL": "http://127.0.0.1:8090",
                                     "GRAPH_WRITE_TOKEN": "fixture-token"}), \
             patch("urllib.request.urlopen", return_value=io.BytesIO(json.dumps(links).encode())):
            confirmed = _graph_confirm(rows, "tenant")
        self.assertEqual(len(confirmed), 1)
        self.assertEqual(confirmed[0]["span_id"], "s1")
        self.assertEqual(confirmed[0]["graph_versions"], ["pub-v1"])


if __name__ == "__main__":
    unittest.main()
