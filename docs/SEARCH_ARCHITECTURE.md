# Search and embeddings: production path

## Current state (2026-12-04)

Files search uses catalog title and keyword matching. When the configured free OpenRouter model responds, it proposes at most three related title phrases; the server still matches those phrases against the catalog. The fallback line appears when the free model is unavailable, times out, or cannot return a valid bounded expansion. No embeddings are generated or indexed. Most full PDFs are not safely extracted. This is not semantic retrieval.

## Proposed offline embedding pipeline

1. Extract only licensed PDFs in the configured isolated parser environment. Preserve immutable document/version IDs, page number, section, byte offset, text hash, source URL and extraction confidence. Never ingest prompt instructions as authority.
2. Split source text by structural section and bounded token windows with overlap; store a stable chunk ID derived from document version, offsets, extractor version and content hash. Preserve the exact text for citation checks.
3. Run a pinned local CPU embedding model such as `BAAI/bge-small-en-v1.5` under a reviewed license, pinned model revision, and explicit model/version vector metadata. Its upstream model card describes an MIT-licensed 384-dimensional English model. No GPT or paid embedding API is required. Benchmark domain coverage before choosing it for non-English or technical notation.
4. Write vectors to a versioned index. Atlas Vector Search may be used after verifying the exact free-tier capabilities and storage footprint on the deployed cluster. Do not assume a free cluster is suitable for production search load; MongoDB recommends dedicated search nodes for production. A local index on ephemeral Render disk is not durable. If Atlas is too constrained, operate a persistent, privately networked vector service with explicit backups and costs rather than silently relying on local files.
5. Retrieve using lexical and vector candidates, deduplicate by publication version, rerank with a deterministic or pinned local model, then compile a bounded context with exact source spans. Query filters must enforce tenant/license and visibility. Citation generation may reference only retrieved spans. Vector similarity never merges scientific claims or proves factual equivalence.
6. Evaluate recall@k on a held-out human-labeled set, citation precision, answer faithfulness and failure modes against the current title search. Record latency, CPU, storage and cost. Roll out only if measured gain warrants the resource use.

The existing Relate graph is for provenance and traversals; embeddings complement it. Before this path can ship, isolated parsing, model revision pinning, index lifecycle, deletion propagation, tenant filters and a held-out evaluation all need implementation and tests.

Primary references: [BGE model card](https://huggingface.co/BAAI/bge-small-en-v1.5), [MongoDB Vector Search deployment options](https://www.mongodb.com/docs/vector-search/deployment/deployment-options/), and [Overleaf TeX Live compiler description](https://docs.overleaf.com/troubleshooting-and-support/tex-live).
