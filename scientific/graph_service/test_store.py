import unittest
from pathlib import Path
from tempfile import TemporaryDirectory

from scientific.graph_service.store import (
    DocumentSpan, DocumentSpans, GraphStore, PublicationObservation,
)


class GraphStoreTest(unittest.TestCase):
    def test_projection_replay_and_tenant_boundary(self):
        temp = TemporaryDirectory()
        graph = GraphStore.open(str(Path(temp.name) / "test.rl"))
        observation = PublicationObservation(
            tenant_id="test-tenant",
            version_id="test-version",
            publication_id="test-publication",
            title="TEST FIXTURE — no scientific claim",
            canonical_url="https://example.org/test",
            source_slug="test-source",
            source_url="https://example.org/feed",
            content_hash="a" * 64,
            observed_at="2026-12-03T00:00:00Z",
        )
        try:
            graph.project_observation(observation)
            graph.project_observation(observation)
            self.assertEqual(graph.count_versions("test-tenant"), 1)
            self.assertEqual(graph.count_versions("other-tenant"), 0)
            found = graph.publication("test-tenant", "test-version")
            self.assertEqual(found["status"], "metadata_only")
            self.assertEqual(found["source_slug"], "test-source")
            self.assertIsNone(graph.publication("other-tenant", "test-version"))
            with self.assertRaisesRegex(ValueError, "conflicts"):
                graph.project_observation(
                    PublicationObservation(**{**observation.params(), "title": "changed title"})
                )
            self.assertEqual(graph.publication("test-tenant", "test-version")["title"], observation.title)
        finally:
            temp.cleanup()

    def test_source_span_projection_replay_and_conflict(self):
        with TemporaryDirectory() as temp:
            graph = GraphStore.open(str(Path(temp) / "spans.rl"))
            observation = PublicationObservation(
                tenant_id="test-tenant", version_id="v1", publication_id="p1",
                title="Real fixture label", canonical_url="https://example.org/p1",
                source_slug="test-source", source_url="https://example.org/feed",
                content_hash="a" * 64, observed_at="2026-12-04T00:00:00Z",
            )
            graph.project_observation(observation)
            span = DocumentSpan("s1", 1, 0, 5, "abstract", "hello", "b" * 64, "c" * 64)
            document = DocumentSpans("test-tenant", "v1", "p1", "d" * 64, "parser-v1", (span,))
            self.assertEqual(graph.project_document_spans(document), 1)
            self.assertEqual(graph.project_document_spans(document), 1)
            found = graph.publication_spans("test-tenant", "v1")
            self.assertEqual(len(found), 1)
            self.assertEqual(found[0]["status"], "source_text_observed")
            self.assertEqual(graph.publication_spans("other-tenant", "v1"), [])
            with self.assertRaisesRegex(ValueError, "conflicts"):
                graph.project_document_spans(DocumentSpans(
                    "test-tenant", "v1", "p1", "d" * 64, "parser-v1",
                    (DocumentSpan("s1", 1, 0, 5, "abstract", "world", "b" * 64, "e" * 64),),
                ))
            self.assertEqual(graph.publication_spans("test-tenant", "v1")[0]["text"], "hello")
            resolved = graph.resolve_spans("test-tenant", ["s1"])
            self.assertEqual(len(resolved), 1)
            self.assertEqual(resolved[0]["version_id"], "v1")
            self.assertEqual(graph.resolve_spans("other-tenant", ["s1"]), [])
            self.assertEqual([row["span_id"] for row in graph.paper_spans("test-tenant", "p1")], ["s1"])
            graph.project_observation(PublicationObservation(**{
                **observation.params(), "version_id": "v2", "observed_at": "2026-12-05T00:00:00Z",
            }))
            graph.project_document_spans(DocumentSpans(
                "test-tenant", "v2", "p1", "e" * 64, "parser-v1",
                (DocumentSpan("s2", 2, 0, 5, "methods", "world", "b" * 64, "e" * 64),),
            ))
            self.assertEqual([row["span_id"] for row in graph.paper_spans("test-tenant", "p1")], ["s2"])
            self.assertEqual(graph.paper_spans("other-tenant", "p1"), [])


if __name__ == "__main__":
    unittest.main()
