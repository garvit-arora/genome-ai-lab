"""Loopback graph projection API. Only a trusted controller may write."""

import hmac
import hashlib
import os
from pathlib import Path
from uuid import UUID

from fastapi import Depends, FastAPI, Header, HTTPException
from fastapi.concurrency import run_in_threadpool
from pydantic import BaseModel, Field

from .chat import answer_catalog, explain_paper, explain_paper_metadata, expand_search
from .arxiv_metadata import abstract_for
from .store import DocumentSpan, DocumentSpans, GraphStore, PublicationObservation


class ObservationBody(BaseModel):
    tenant_id: str = Field(min_length=1, max_length=128)
    version_id: str = Field(min_length=1, max_length=128)
    publication_id: str = Field(min_length=1, max_length=128)
    title: str = Field(min_length=1, max_length=2000)
    canonical_url: str = Field(pattern=r"^https://", max_length=4000)
    source_slug: str = Field(min_length=1, max_length=128)
    source_url: str = Field(pattern=r"^https://", max_length=4000)
    content_hash: str = Field(pattern=r"^[0-9a-f]{64}$")
    observed_at: str = Field(min_length=1, max_length=64)


class SourceSpanBody(BaseModel):
    span_id: str = Field(min_length=1, max_length=300)
    page: int = Field(ge=1, le=100)
    start: int = Field(ge=0, le=300_000)
    end: int = Field(gt=0, le=300_000)
    section: str = Field(min_length=1, max_length=80)
    text: str = Field(min_length=1, max_length=1_200)
    page_text_sha256: str = Field(pattern=r"^[0-9a-f]{64}$")
    span_sha256: str = Field(pattern=r"^[0-9a-f]{64}$")


class DocumentSpansBody(BaseModel):
    tenant_id: str = Field(min_length=1, max_length=128)
    observation_version_id: str = Field(min_length=1, max_length=128)
    publication_id: str = Field(min_length=1, max_length=128)
    document_sha256: str = Field(pattern=r"^[0-9a-f]{64}$")
    extractor_version: str = Field(min_length=1, max_length=128)
    spans: list[SourceSpanBody] = Field(min_length=1, max_length=300)


class SpanResolveBody(BaseModel):
    tenant_id: str = Field(min_length=1, max_length=128)
    span_ids: list[str] = Field(min_length=1, max_length=20)


class RecentTurnBody(BaseModel):
    question: str = Field(min_length=2, max_length=500)
    answer: str = Field(min_length=1, max_length=900)


class PaperQuestionBody(BaseModel):
    request_id: UUID
    tenant_id: str = Field(min_length=1, max_length=128)
    publication_id: str = Field(pattern=r"^[0-9a-fA-F-]{36}$")
    title: str = Field(min_length=1, max_length=300)
    abstract: str = Field(default="", max_length=4000)
    arxiv_id: str = Field(default="", pattern=r"^$|^[0-9]{4}\.[0-9]{4,5}$")
    question: str = Field(min_length=2, max_length=500)
    recent_turns: list[RecentTurnBody] = Field(default_factory=list, max_length=4)


class CatalogPaperBody(BaseModel):
    id: str = Field(min_length=1, max_length=128)
    title: str = Field(min_length=1, max_length=300)
    published_at: str = Field(default="", max_length=64)
    observed_at: str = Field(default="", max_length=64)


class CatalogQuestionBody(BaseModel):
    request_id: UUID
    question: str = Field(min_length=2, max_length=500)
    paper_titles: list[str] = Field(default_factory=list, max_length=5)
    papers: list[CatalogPaperBody] = Field(default_factory=list, max_length=5)
    recent_turns: list[RecentTurnBody] = Field(default_factory=list, max_length=4)


class SearchExpansionBody(BaseModel):
    request_id: UUID
    query: str = Field(min_length=2, max_length=100)


def create_app(store: GraphStore | None = None, write_token: str | None = None) -> FastAPI:
    app = FastAPI(title="ResearchOS scientific graph", docs_url=None, redoc_url=None)
    token = write_token if write_token is not None else os.environ.get("GRAPH_WRITE_TOKEN", "")
    graph_path = Path(os.environ.get("RELATE_PATH", "graph.rl"))
    owned_store = store

    def current_store() -> GraphStore:
        nonlocal owned_store
        if owned_store is None:
            if not graph_path.exists():
                raise HTTPException(503, "graph store is not initialized")
            try:
                owned_store = GraphStore.open(str(graph_path))
            except Exception:
                raise HTTPException(503, "graph store is unavailable") from None
        return owned_store

    def require_writer(authorization: str | None = Header(default=None)) -> None:
        if not token or not authorization or not hmac.compare_digest(
            authorization, "Bearer " + token
        ):
            raise HTTPException(401, "unauthorized")

    @app.get("/health/ready")
    def ready(graph: GraphStore = Depends(current_store)) -> dict[str, str]:
        graph.count_versions("__health__")
        return {"status": "ready", "component": "relate-graph"}

    @app.post("/v1/projections/publications", dependencies=[Depends(require_writer)])
    def project(body: ObservationBody, graph: GraphStore = Depends(current_store)) -> dict[str, str]:
        graph.project_observation(PublicationObservation(**body.model_dump()))
        return {"status": "projected", "version_id": body.version_id}

    @app.get("/v1/graph/publications/{version_id}", dependencies=[Depends(require_writer)])
    def publication(version_id: str, tenant_id: str, graph: GraphStore = Depends(current_store)):
        record = graph.publication(tenant_id, version_id)
        if record is None:
            raise HTTPException(404, "publication version not found")
        return record

    @app.post("/v1/projections/document-spans", dependencies=[Depends(require_writer)])
    def project_spans(body: DocumentSpansBody, graph: GraphStore = Depends(current_store)) -> dict:
        if any(span.end <= span.start or len(span.text) != span.end - span.start
               or hashlib.sha256(span.text.encode("utf-8")).hexdigest() != span.span_sha256
               for span in body.spans):
            raise HTTPException(422, "invalid source span offsets")
        document = DocumentSpans(
            tenant_id=body.tenant_id,
            observation_version_id=body.observation_version_id,
            publication_id=body.publication_id,
            document_sha256=body.document_sha256,
            extractor_version=body.extractor_version,
            spans=tuple(DocumentSpan(**span.model_dump()) for span in body.spans),
        )
        try:
            count = graph.project_document_spans(document)
        except ValueError as exc:
            raise HTTPException(409, str(exc)) from None
        return {"status": "projected", "span_count": count,
                "observation_version_id": body.observation_version_id}

    @app.get("/v1/graph/publications/{version_id}/spans", dependencies=[Depends(require_writer)])
    def spans(version_id: str, tenant_id: str, limit: int = 20,
              graph: GraphStore = Depends(current_store)) -> list[dict]:
        if not 1 <= limit <= 20:
            raise HTTPException(422, "invalid limit")
        return graph.publication_spans(tenant_id, version_id, limit)

    @app.get("/v1/graph/papers/{publication_id}/spans", dependencies=[Depends(require_writer)])
    def paper_spans(publication_id: str, tenant_id: str, limit: int = 8,
                    graph: GraphStore = Depends(current_store)) -> list[dict]:
        if not 1 <= limit <= 12 or len(publication_id) > 128:
            raise HTTPException(422, "invalid paper query")
        return graph.paper_spans(tenant_id, publication_id, limit)

    @app.post("/v1/graph/spans/resolve", dependencies=[Depends(require_writer)])
    def resolve_spans(body: SpanResolveBody, graph: GraphStore = Depends(current_store)) -> list[dict]:
        if len(set(body.span_ids)) != len(body.span_ids) or any(not item or len(item) > 300 for item in body.span_ids):
            raise HTTPException(422, "invalid span IDs")
        return graph.resolve_spans(body.tenant_id, body.span_ids)

    @app.post("/v1/chat/paper", dependencies=[Depends(require_writer)])
    async def chat_paper(body: PaperQuestionBody, graph: GraphStore = Depends(current_store)) -> dict:
        spans = await run_in_threadpool(graph.paper_spans, body.tenant_id, body.publication_id, 8)
        recent = [turn.model_dump() for turn in body.recent_turns]
        abstract = body.abstract.strip()
        if not spans and not abstract and body.arxiv_id:
            abstract = await abstract_for(body.arxiv_id) or ""
        answer = (await explain_paper(body.question, str(spans[0]["title"]), spans, recent)
                  if spans else await explain_paper_metadata(body.question, body.title, abstract, recent) if abstract else None)
        scope = "source_explanation" if spans else "abstract_explanation" if abstract else "source_lookup"
        return {"request_id": str(body.request_id), "answer": answer, "scope": scope}

    @app.post("/v1/chat/catalog", dependencies=[Depends(require_writer)])
    async def chat_catalog(body: CatalogQuestionBody) -> dict:
        if any(not title.strip() or len(title) > 300 for title in body.paper_titles):
            raise HTTPException(422, "invalid catalog titles")
        answer = await answer_catalog(body.question, [paper.model_dump() for paper in body.papers] or body.paper_titles, [turn.model_dump() for turn in body.recent_turns])
        return {"request_id": str(body.request_id), "answer": answer}

    @app.post("/v1/chat/search-terms", dependencies=[Depends(require_writer)])
    async def search_terms(body: SearchExpansionBody) -> dict:
        terms = await expand_search(body.query)
        return {"request_id": str(body.request_id), "terms": terms}

    return app


app = create_app()
