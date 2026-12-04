import unittest
import hashlib
from unittest.mock import AsyncMock, patch
from pathlib import Path
from tempfile import TemporaryDirectory

from fastapi.testclient import TestClient

from scientific.graph_service.app import create_app
from scientific.graph_service.store import GraphStore, PublicationObservation


class GraphAPITest(unittest.TestCase):
    def test_auth_and_real_relate_read(self):
        with TemporaryDirectory() as temp:
            graph = GraphStore.open(str(Path(temp) / "fixture.rl"))
            graph.project_observation(
                PublicationObservation(
                    tenant_id="fixture-tenant",
                    version_id="fixture-version",
                    publication_id="fixture-publication",
                    title="TEST FIXTURE — no scientific claim",
                    canonical_url="https://example.org/test",
                    source_slug="fixture-source",
                    source_url="https://example.org/feed",
                    content_hash="a" * 64,
                    observed_at="2026-12-03T00:00:00Z",
                )
            )
            client = TestClient(create_app(graph, "test-token"))
            path = "/v1/graph/publications/fixture-version?tenant_id=fixture-tenant"
            self.assertEqual(client.get(path).status_code, 401)
            self.assertEqual(
                client.get(path, headers={"Authorization": "Bearer wrong"}).status_code, 401
            )
            response = client.get(path, headers={"Authorization": "Bearer test-token"})
            self.assertEqual(response.status_code, 200)
            self.assertEqual(response.json()["status"], "metadata_only")
            self.assertEqual(
                client.get(
                    path.replace("fixture-tenant", "other-tenant"),
                    headers={"Authorization": "Bearer test-token"},
                ).status_code,
                404,
            )
            spans_path = "/v1/projections/document-spans"
            payload = {
                "tenant_id": "fixture-tenant",
                "observation_version_id": "fixture-version",
                "publication_id": "fixture-publication",
                "document_sha256": "d" * 64,
                "extractor_version": "test-parser-v1",
                "spans": [{
                    "span_id": "span-1", "page": 1, "start": 0, "end": 5,
                    "section": "abstract", "text": "hello",
                    "page_text_sha256": "b" * 64,
                    "span_sha256": hashlib.sha256(b"hello").hexdigest(),
                }],
            }
            self.assertEqual(client.post(spans_path, json=payload).status_code, 401)
            headers = {"Authorization": "Bearer test-token"}
            self.assertEqual(client.post(spans_path, json=payload, headers=headers).status_code, 200)
            self.assertEqual(client.post(spans_path, json=payload, headers=headers).status_code, 200)
            results = client.get(
                "/v1/graph/publications/fixture-version/spans?tenant_id=fixture-tenant&limit=2",
                headers=headers,
            )
            self.assertEqual(results.status_code, 200)
            self.assertEqual(len(results.json()), 1)
            self.assertEqual(results.json()[0]["status"], "source_text_observed")
            by_paper = client.get(
                "/v1/graph/papers/fixture-publication/spans?tenant_id=fixture-tenant",
                headers=headers,
            )
            self.assertEqual(by_paper.status_code, 200)
            self.assertEqual(by_paper.json()[0]["span_id"], "span-1")
            resolved = client.post(
                "/v1/graph/spans/resolve",
                json={"tenant_id": "fixture-tenant", "span_ids": ["span-1"]},
                headers=headers,
            )
            self.assertEqual(resolved.status_code, 200)
            self.assertEqual(resolved.json()[0]["version_id"], "fixture-version")
            payload["spans"][0]["span_sha256"] = "c" * 64
            self.assertEqual(client.post(spans_path, json=payload, headers=headers).status_code, 422)
            payload["spans"][0]["span_sha256"] = hashlib.sha256(b"hello").hexdigest()
            payload["spans"][0]["end"] = 6
            self.assertEqual(client.post(spans_path, json=payload, headers=headers).status_code, 422)
            chat_body = {"request_id": "00000000-0000-4000-8000-000000000001", "question": "hello research", "paper_titles": ["Fixture paper"]}
            self.assertEqual(client.post("/v1/chat/catalog", json=chat_body).status_code, 401)
            with patch("scientific.graph_service.app.answer_catalog", new_callable=AsyncMock, return_value="Hello"):
                reply = client.post("/v1/chat/catalog", json=chat_body, headers=headers)
            self.assertEqual(reply.status_code, 200)
            self.assertEqual(reply.json(), {"request_id": chat_body["request_id"], "answer": "Hello"})
            metadata_body = {
                "request_id": chat_body["request_id"], "tenant_id": "fixture-tenant",
                "publication_id": "00000000-0000-4000-8000-000000000002", "title": "Fixture paper",
                "abstract": "Fixture abstract", "question": "Explain this paper",
            }
            with patch("scientific.graph_service.app.explain_paper_metadata", new_callable=AsyncMock, return_value="Metadata explanation") as metadata:
                reply = client.post("/v1/chat/paper", json=metadata_body, headers=headers)
            self.assertEqual(reply.status_code, 200)
            self.assertEqual(reply.json()["answer"], "Metadata explanation")
            self.assertEqual(reply.json()["scope"], "abstract_explanation")
            metadata.assert_awaited_once()
            metadata_body["abstract"] = ""
            metadata_body["arxiv_id"] = "2612.00969"
            with patch("scientific.graph_service.app.abstract_for", new_callable=AsyncMock, return_value="Real abstract from arXiv") as lookup, patch("scientific.graph_service.app.explain_paper_metadata", new_callable=AsyncMock, return_value="Grounded answer") as metadata:
                reply = client.post("/v1/chat/paper", json=metadata_body, headers=headers)
            self.assertEqual(reply.json()["answer"], "Grounded answer")
            self.assertEqual(reply.json()["scope"], "abstract_explanation")
            lookup.assert_awaited_once_with("2612.00969")
            self.assertEqual(metadata.call_args.args[2], "Real abstract from arXiv")
            with patch("scientific.graph_service.app.abstract_for", new_callable=AsyncMock, return_value=None), patch("scientific.graph_service.app.explain_paper_metadata", new_callable=AsyncMock) as metadata:
                reply = client.post("/v1/chat/paper", json=metadata_body, headers=headers)
            self.assertIsNone(reply.json()["answer"])
            self.assertEqual(reply.json()["scope"], "source_lookup")
            metadata.assert_not_awaited()


if __name__ == "__main__":
    unittest.main()
