# Graph-grounded research paper pipeline

## Automatic research intake threshold (2026-12-05)

The backend now checks immediately and hourly for each next cohort of 1,000 distinct first-use articles or research papers with archived/indexed source text. It opens up to three durable literature-review cohorts with stable IDs and reservations. The live catalog contains 4,970 distinct article/paper identities but only one indexed source, so no cohort has opened. This is intentionally separate from manuscript creation: 1,000 observed titles are not 1,000 analyzed sources, and 1,000 reservations are not 1,000 citations or verified new findings. After intake, each source needs relevance and provenance review; novel claims still require approved contracts, isolated experiments and an independent evaluator. Article full-text licensing and safe parser deployment remain gates.


## Owner's 1,000-paper first-use policy (2026-12-05)

Before each new manuscript project starts, the Go intake gate must reserve 1,000 distinct papers with indexed, archived source text and catalog-version provenance that have not been allocated for first use to another project. This is a minimum literature intake rule, not an instruction to cite 1,000 irrelevant works or assert their findings. A reservation is `reserved`; only an exact observed span plus reviewer note can change it to `used`. Previously used literature may be linked to a later project with a specific reason, but cannot fill its fresh-source quota. Live audit found only one eligible distinct paper among 2,489 arXiv identities; the first start attempt was blocked without mutation. Three disjoint cohorts need at least 3,000 distinct eligible papers, and the catalog is presently 511 distinct arXiv papers short even before indexing. This policy does not bypass experiment contracts, isolation, independent evaluation or human publication review.


## Current implementation boundary

Persistent `graph.rl` now holds a gradually growing projection of the real Mongo catalog; at the last measured snapshot it contained 101 publication versions. One manually indexed real arXiv PDF has 50 current page/section source spans and an exact catalog-version link in both Mongo and Relate; an earlier 49-span extractor version remains in Mongo for audit. The document context CLI requires graph confirmation of exact hashes and version links. Automatic raw PDF archiving does not yet parse papers into spans. There are no extracted or verified claims, isolated experimental runs, independently verified findings or generated manuscripts. The dashboard interaction page now supports tenant-scoped catalog search and a bounded educational explanation of one attached indexed paper through LiteLLM/OpenRouter free; it does not generate a research paper or verify the explanation.

## Can the system use the entire graph?

The full graph should be eligible for candidate discovery, citation/dependency traversal, contradiction checks and novelty searches. A model request must receive a bounded, task-specific context compiled from selected subgraphs, not an unbounded graph dump. Whole-graph scans can rank candidates and compute summaries offline. Retrieval returns stable node/edge IDs, source/version/status, exact source spans and query method; those references survive context compression. Summaries are navigational aids and never replace original evidence.

## Proposed authoritative flow

1. **Project and reconcile.** Create the persistent Relate store only after confirming the intended import; replay the Mongo outbox idempotently, compare source/version counts and hashes, and surface projection lag. A graph node cannot authorize work.
2. **Acquire evidence.** Fetch permitted full text and code through restricted parsers, record immutable hashes, license, source spans and version identity. Metadata-only observations cannot support scientific claims.
3. **Select a question.** Traverse the graph for related methods, assumptions, prior baselines, contradictory evidence and missing measurements. Rank tractable questions using deterministic feasibility and novelty proxies, with bounded graph search and explicit uncertainty. An LLM may propose a hypothesis but cannot mark it true.
4. **Compile context.** The Scientific Context Compiler resolves mandatory source spans and dependency closure, chooses a budgeted connected subgraph, and emits a provenance manifest. Any omitted critical premise blocks the task. Cache keys include publication and graph versions; cache reuse is never independent replication.
5. **Lock a contract.** A human-reviewed experiment contract fixes baseline, datasets, code revisions, environment, metrics, units, seeds, stopping rule, statistical analysis, limits and evaluator. Material changes create a new version and lineage.
6. **Execute and verify.** The Go kernel reserves resources and dispatches only to an explicitly configured isolated VM runner. Record success, failure, interruption and actual spend. A separate evaluator checks raw artifacts and metric definitions, preserves contradictory results, and issues scope-limited verification status.
7. **Assemble a manuscript.** Generate a structured draft from verified evidence links and explicit limitations. Each numerical statement must resolve to run ID, metric, units, protocol and artifact hash. Label untested hypotheses and literature summaries separately. Human review gates publication.
8. **Archive.** Store manuscript source, rendered PDF, evidence manifest and artifact hashes through the local content-addressed provider; optionally upload verified bytes to a configured Google Drive folder with resumable upload and remote ID reconciliation. Never claim a Drive folder exists from an OAuth client ID alone.

## Next implementation slice

Reconcile the remaining publication projection backlog with counts and identity checks. Add an isolated parser path for archived PDFs, then graph claim/evidence versions and contract-bound retrieval. Do not turn on automatic paper generation before contract locking, isolation and independent verification are operational.
