# Relate graph service

This service uses the official `relate-db==1.5.0` Python package in **single-file mode**. Local `graph.rl` is an ignored file. The Render preview uses `/app/.local/graph.rl`, which is ephemeral and rebuilt from MongoDB on cold start. The graph contains projected real Mongo observations and indexed source spans. Catalog observations remain `metadata_only`; source spans remain `source_text_observed`. Neither becomes verified evidence through projection.

For a repository-included, metadata-only example, see [`data/demo-graph.rl`](../../data/demo-graph.rl). It is a separate, bounded snapshot for judges and is not mounted into the Render service.

## Setup and tests (Windows)

```powershell
python -m venv .local\graph-venv
.local\graph-venv\Scripts\python.exe -m pip install -r scientific\graph_service\requirements-dev.txt
.local\graph-venv\Scripts\python.exe -m unittest discover -s scientific\graph_service -p 'test_*.py' -v
```

Configure a long random `GRAPH_WRITE_TOKEN` in ignored `.env` and bind the service to loopback:

```powershell
$env:RELATE_PATH='graph.rl'
$env:GRAPH_WRITE_TOKEN='<local-secret>'
.local\graph-venv\Scripts\python.exe -m uvicorn scientific.graph_service.app:app --host 127.0.0.1 --port 8090
```

`GET /health/ready` returns 503 while the graph is absent. Projection and graph read endpoints require a bearer token; they are not a public research API. `scripts/install-graph-projection.ps1` registers a current-user logon service task and five-minute bounded projector task. These are local development operations, not production supervision. See `docs/CONTRACTS.md` for endpoint bounds. Production authentication, complete outbox reconciliation and backup/restore remain open.

`GET /v1/graph/papers/{publication_id}/spans` reads at most 12 observed source spans for one tenant-scoped paper. `POST /v1/chat/paper` uses the first eight spans and the pinned LiteLLM SDK to call only a configured OpenRouter model ending in `:free`; the default chat model is `baidu/ernie-5.5-flash-preview:free`. If the primary fails, one request may use the pinned `nvidia/nemotron-3.5-lightning:free` backup; HTTP 429 stops further attempts. It requires the server-only `OPENROUTER_API_KEY` in ignored root `.env`. Indexed answers without a valid numbered source citation return `null`. When no spans exist, the endpoint accepts a bounded catalog title and abstract from the trusted web route and provides an explicitly limited metadata explanation with no fabricated excerpt citations. This is study help, not scientific verification. The service does not read arbitrary Drive PDFs.

Both `/v1/chat/paper` and `/v1/chat/catalog` require a UUID `request_id` and echo it. Catalog chat accepts at most five real typed paper records, including optional release and observation dates, plus four completed prior turns; paper chat accepts four prior turns that the Next.js server filters by exact paper ID. Titles, abstracts and prior answers are untrusted context and cannot establish verified methods or results. `/v1/chat/search-terms` returns at most three validated title-search phrases, or null when the selected provider is unavailable. `CHAT_PROVIDER` selects one explicit route: `openrouter` (default), `tinker` (free Inkling 2 Mini evaluation sampling, never `LAB_ENV=prod`), or `groq` (only with a Free-plan account confirmation). The model service uses four concurrent slots per process, a 25-second Tinker/Groq or 18-second primary plus 10-second OpenRouter backup timeout, no automatic SDK retries and at most 500 output tokens. Synchronous Relate span reads run in a thread pool. This isolates simultaneous local requests, but it is not a cross-replica quota or durable research-job scheduler. See `docs/CHAT_PROVIDERS.md` for setup and limits.
