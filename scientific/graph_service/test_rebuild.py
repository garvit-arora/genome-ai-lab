"""Fixture-only replay check against a disposable real Relate database."""

import unittest
from pathlib import Path
from tempfile import TemporaryDirectory

from scientific.graph_service.rebuild import rebuild
from scientific.graph_service.store import GraphStore


class _Cursor(list):
    def sort(self, _keys):
        return self

    def batch_size(self, _size):
        return self


class _Collection:
    def __init__(self, records):
        self.records = records

    def find(self, filter_, _projection):
        return _Cursor(record for record in self.records
                       if all(record.get(key) == value for key, value in filter_.items()))


class _Database:
    def __init__(self):
        self.publication_observations = _Collection([
            {"tenant_id": "t1", "version_id": "v1", "publication_id": "p1",
             "title": "TEST FIXTURE", "canonical_url": "https://example.org/p1",
             "source_slug": "source", "source_url": "https://example.org/feed",
             "content_hash": "a" * 64, "observed_at": "2026-12-05T00:00:00Z"},
            {"tenant_id": "t2", "version_id": "v2", "publication_id": "p2",
             "title": "OTHER FIXTURE", "canonical_url": "https://example.org/p2",
             "source_slug": "source", "source_url": "https://example.org/feed",
             "content_hash": "b" * 64, "observed_at": "2026-12-05T00:00:00Z"},
        ])
        self.document_observation_links = _Collection([])


class RebuildTest(unittest.TestCase):
    def test_tenant_scoped_replay_into_disposable_graph(self):
        with TemporaryDirectory() as temp:
            path = Path(temp) / "fixture.rl"
            db = _Database()
            self.assertEqual(rebuild(db, path, "t1"), (1, 0))
            self.assertEqual(rebuild(db, path, "t1"), (1, 0))
            graph = GraphStore.open(str(path))
            self.assertEqual(graph.count_versions("t1"), 1)
            self.assertEqual(graph.count_versions("t2"), 0)
