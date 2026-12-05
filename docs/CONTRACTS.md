# Contracts and invariants

## Public social preview (2026-12-05)

The Next.js root metadata resolves `/image.png` against `https://genome-ai-lab.onrender.com`. The image is a public 1893×942 PNG, used for `og:image` and `twitter:image`; Twitter card is `summary_large_image`. Social preview availability requires the deployed `/image.png` to be publicly fetchable and may lag due to third-party caching.

## Project video reference (2026-12-05)

The README links the owner-supplied walkthrough at `https://youtu.be/UkeXwGhJWvw`. Link presence is distinct from verifying public playback and the 1–2-minute duration requirement.

## Judge reproduction path (2026-12-05)

An anonymous clone of `main` must contain `data/research-graph.rl` and a README command `relate query ... --database ./data/research-graph.rl --read-only --mode envelope`. The file requires Relate CLI v1.5.0 but no service secrets. README's “How it uses Relate” must describe single-file mode, portability, the real Python/FastAPI runtime path and MongoDB's authoritative role. The video must be an actual 1–2-minute recording before submission; the 90-second script alone is not evidence.

## Current repository Relate path (2026-12-05)

The committed, read-only graph artifact is now `data/research-graph.rl`; the former `data/demo-graph.rl` path no longer exists in the current tree. `scripts/build_research_graph.py` creates a new metadata-only snapshot at that path by default and refuses to overwrite an existing target. Earlier path references below document historical checkpoints.

## Public Relate rationale (2026-12-05)

The mode rationale may say a single `.rl` file makes graph relationships portable and inspectable. It must continue to say MongoDB is authoritative and the hosted file is rebuilt after a cold start.

## Submission wording for Relate mode (2026-12-05)

“Single file” refers to a `.rl` graph bundle, including the committed `data/demo-graph.rl`. The submission must not describe the hosted file as permanent or the demo snapshot as the full production graph.

## Committed Relate demo artifact (2026-12-05)

`data/demo-graph.rl` is a read-only judging artifact, not the runtime graph. It contains exactly 12 `PublicationVersion` and six `Source` nodes linked by `OBSERVED_IN`, with zero `SourceSpan` nodes. `scripts/build_demo_graph.py` reads an existing `.rl` source in read-only mode, selects at most two metadata-only versions per source, validates nonempty fields and HTTPS provenance, refuses an existing target, and verifies the new graph counts. The runtime continues to use ignored `graph.rl` or ephemeral `/app/.local/graph.rl` and authoritative MongoDB.

## Relate storage mode (2026-12-05)

`RELATE_PATH` names a single `.rl` file (`graph.rl` locally, `/app/.local/graph.rl` on Render). It is a derived read model; the Render filesystem is ephemeral, and startup replay from tenant-scoped Mongo records is required before graph readiness is reported.

## Hosted read and model diagnostic contract (2026-12-05)

`readObject` and `readList` enforce a 12-second private Go API deadline, return null on non-2xx/invalid response and log only the route path without query plus HTTP status or exception class. The client still receives a truthful unavailable state rather than fabricated catalog data. `/api/interaction` remains session and origin gated; its private graph chat call has a 30-second deadline and logs only path and safe failure category. Groq dispatch is allowed only for the configured free-tier account and approved GPT-OSS model IDs, with low reasoning effort and a 2,048-token completion cap. A provider failure yields no invented model answer.

## Hosted preview acceptance boundary (2026-12-05)

HTTP 200 from `/api/health/live` proves the public Next process responds. HTTP 200 from `/api/health/ready` with `backend=true` and `graph=true` proves the Go and Python health endpoints responded at probe time. Neither response proves Firebase sign-in, provider inference, Drive upload, exact hourly execution or scientific validity. An unauthenticated dashboard request must redirect to login; a real signed-in browser test remains a separate acceptance check.

## Render Go image input contract (2026-12-05)

The Go stage of `Dockerfile.render` must include `go.mod`, `go.sum`, `cmd`, `internal`, and `migrations` before compiling the backend and Drive helpers. `internal/db` embeds SQL from `migrations`; omitting the module fails at compile time even when the running Mongo backend never connects to PostgreSQL. The generated binaries are runtime artifacts, while `migrations` is only a build input for this preview.

## Render archive secret contract (2026-12-05)

`render.yaml` requires `MONGODB_URI`, `GROQ_API_KEY`, `GOOGLE_DRIVE_CLIENT_ID`, `GOOGLE_DRIVE_CLIENT_SECRET`, `GOOGLE_DRIVE_REFRESH_TOKEN`, and `GOOGLE_DRIVE_FOLDER_ID` as Render secret inputs. None are embedded in the image or Git. `ARCHIVE_ENABLED=true` invokes the existing bounded raw-PDF scheduler; if the four Drive values or the archive helper are absent, Go exits before serving. `INDEX_ENABLED=false` remains mandatory without VM isolation. This contract does not establish a hosted upload, PDF text indexing or manuscript generation.

## Free preview process and recovery contract (2026-12-05)

The Render web service uses one public Next.js listener on `$PORT`; Go listens only on `127.0.0.1:18084` and Python/Relate only on `127.0.0.1:8090`. The supervisor injects `RESEARCH_API_TOKEN` from the same server-only `BACKEND_READ_TOKEN` and never sends it to the browser. Public non-loopback requests pass only if the Host matches the exact HTTPS `PUBLIC_SITE_ORIGIN` or Render-assigned external hostname. `/api/health/live` reports the web process; `/api/health/ready` returns 200 only when both Mongo-backed Go and Relate graph are ready, otherwise 503 with per-component booleans. A cold start may serve the landing page before graph readiness.

`scientific.graph_service.rebuild` reads only the configured tenant's immutable Mongo observations and current extractor links. It commits at most 100 publication versions per Relate transaction, checks exact version count, validates document/span identity and hashes through the existing payload validator, and never clears an existing graph. Conflict or Mongo failure prevents graph service startup and is retried later. The container graph file is ephemeral; replay is recovery of a derived read model, not a durable graph backup.

## Mongo review task and AI preview quota (2026-12-05)

An inserted observation creates exactly one `discovery_review_queue` record with the same `_id`, tenant, publication ID, version ID, title, canonical URL, source slug, action and UTC queue time in its Mongo transaction. Replays do not duplicate it. `cmd/backfill-reviews` is read-only by default; `-apply` inserts missing tasks idempotently in bounded bulk batches. `GET /v1/discovery/reviews` returns at most 50 tenant-scoped tasks; `summary.review_items` is the actual task count. There is no inferred version ordinal. Public preview AI model calls reserve at most 12 attempts per owner and 50 attempts globally per UTC day in Mongo before dispatch; failures are not refunded. This cap does not prove free-provider availability or reconcile actual costs.

## Mongo timeline and release gate (2026-12-05)

Authenticated `GET /v1/discovery/timeline` returns exactly 14 ascending UTC dates including zero-count days. A publication identity contributes once on its earliest normalized RFC3339 `observed_at`, irrespective of later versions; exact arXiv abstract URLs classify papers, other URLs classify articles. Mongo query and response are tenant scoped. Database/decoding failures return 503 `timeline_unavailable` and never a fabricated zero timeline. This is observed catalog activity, not paper release dates or scientific progress. `GET /v1/discovery/reviews` remains 503 until a real queue migration exists.

`python scripts/release_preflight.py [--json]` is read-only, emits blocker codes/details without environment values or remote URLs, and exits 1 while any checked full-release prerequisite is absent. A zero exit alone does not authorize deployment or certify runtime security.

## VM parser wire protocol and replay (2026-12-05)

The guest emits `RESEARCHOS_PDF_READY\n` only after setting raw serial mode. The host then sends a four-byte big-endian PDF byte count followed by exactly that many bytes (at most 16 MiB). The guest emits one `RESEARCHOS_PDF_RESULT:` JSON line; host output is capped at 4 MiB and elapsed time at 180 seconds. The host validates source hash, page/span bounds, text hashes, offsets, catalog title and extractor version before any Mongo commit. An exact `(tenant, version_id, original_sha256, extractor_version)` observation link is the completion test; a document with the same hash but no version link remains work to reconcile. A link already committed before job completion can mark an expired/retry job done without reparsing.

## Isolated indexing queue (2026-12-05)

`cmd/drive-get -file-id ID -sha256 HEX -size BYTES` accepts at most 16 MiB and returns a local CAS key only after Drive bytes and any existing CAS entry match the supplied authoritative digest/size. `index_scheduler --dry-run` reads tenant-scoped `paper_archives.status=done` records and exact `publication_observations` identities without a VM or writes. A real run requires `WORKER_ISOLATION=hardware`, `PDF_INDEX_QEMU`, `PDF_INDEX_QEMU_SHA256`, `PDF_INDEX_VM_IMAGE`, `PDF_INDEX_VM_IMAGE_SHA256`, `/dev/kvm`, and `RESEARCHOS_DRIVE_GET`. `paper_index_jobs` keys are archive ID plus extractor version; lease claims increment `fence` and `attempts`, successful completion records document hash/span count, failures retry with bounded exponential backoff, and stale completion is rejected. `save_document` atomically commits source text, exact catalog-version link and graph outbox; graph delivery is asynchronous. `INDEX_ENABLED=false` is the default, including Render. Neither a queue lease nor a raw archive qualifies as an indexed source.

Before each real index lease, the worker checks Mongo `storageSize + indexSize + 2 MiB <= 250 MiB`. This is a conservative free-tier stop, not an atomic reservation against unrelated writes or an Atlas quota guarantee. A source version is considered complete only when its exact `document_observation_links` record exists; a duplicate PDF hash without that link still needs provenance reconciliation. An expired or retry job with an already committed exact link is marked done without parsing again.

## Manuscript readiness invariant (2026-12-05)

`startable_projects` derives from `floor(unused distinct source_text_observed publication IDs / 1000)`. Neither `publication_observations` nor `paper_archives.status=done` contributes to this count. The current automatic trigger returns without creating a project when it is zero. There is no manuscript generator endpoint or completed-manuscript state in this implementation. Future generated manuscripts must cite exact source spans and accepted experimental numbers must resolve to immutable run, metric, units, configuration, protocol and evaluator provenance; publication remains a separate approval.

## Feed URL and archive budget behavior (2026-12-05)

`ingestion.Sources()` pins PyTorch Blog to `https://pytorch.org/blog/feed/`; `Poller.Register` conditionally updates only a tenant's existing `pytorch-blog` record with the former `/blog/feed.xml` URL and clears its HTTP validators. The parser accepts a BAIR `http://bair.berkeley.edu/...` item by rewriting that exact host to HTTPS before canonical identity and content hash calculation; all other HTTP item URLs and userinfo are rejected. `discovery_sources.last_error` now contains a fixed failure category such as `http_429`, `transport_error`, `invalid_feed`, `feed_limit`, `source_policy` or `feed_error`, never a raw upstream response or URL.

The archive scheduler retains its database, total-archive and rolling daily byte caps. A post-download cap rejection updates a fenced `paper_archives` lease to `retry` with `error_class=StorageBudget`, `error_code=storage_budget` and a one-hour next attempt; the newly incremented attempt is reversed. The cycle returns `blocked_by_budget=true`, without incrementing `failed` or marking the PDF archived. Downloaded cache bytes are still local untrusted bytes and do not satisfy indexed-source eligibility.

## Automatic 1,000-source trigger (2026-12-05)

The Go backend calls `researchintake.RunAutomatic` on startup and once per hour in an independent goroutine; `RESEARCH_AUTO_INTAKE_ENABLED=false` disables it, while the Render Blueprint sets it to true. The routine has three fixed literature workstream labels and deterministic tenant/ordinal UUIDs. For each missing cohort it reads the current tenant audit and calls transactional `Start` only when at least 1,000 unclaimed `research_documents` with `status=source_text_observed` and positive `span_count` are available. Distinct publication IDs count once whether the source is an article or paper. Existing matching cohort IDs are skipped; a topic conflict is an error. `Start` now returns `(created bool, error)` to distinguish replay from insertion. `cmd/research-intake -auto-check` runs the identical trigger once and reports created, waiting and unused counts. `CatalogSources` is all distinct observed article/paper IDs; `CatalogPapers` is the arXiv subset; `IndexedSources` and `UnusedIndexedSources` are content-ready counts. The trigger does not create a manuscript or mark any reserved source used.


## Research literature allocation (2026-12-05)

`cmd/research-intake` is read-only by default and accepts `-start -topic <text>` for a start attempt. `RESEARCH_TENANT_ID` and Mongo credentials are server-side. `ReadAudit` reports distinct arXiv catalog papers, distinct indexed papers, unused indexed papers, reserved/used first-use claims, required sources (1,000), and floor(unused/1,000) startable projects. `Start` requires a UUID project ID and a 1–200 character topic, then transactionally inserts one `research_projects` record with `status=literature_reserved`, `required_sources=1000`, `used_sources=0`, 1,000 `research_source_claims` with `state=reserved`, and an append-only `research_events` entry; unique `(tenant_id,publication_id)` prevents first-use double allocation. On shortage, it writes nothing and returns `ErrInsufficientSources`. Repeating an exact project ID/topic is idempotent; a changed topic conflicts. `ConfirmUse` moves a matching reservation to `used` only when an exact `source_text_observed` span, reviewer ID and 30–2,000 character review note are supplied; the project used count and a source-use event are committed in the same transaction. `LinkReuse` records a previously used source for another existing project with an exact observed span and reason in `research_source_reuses`, plus an append-only reuse event; it never increments first-use counts. None of these states establish a verified finding or allow manuscript publication.


## Attached arXiv abstract explanation (2026-12-05)

`POST /v1/chat/paper` accepts optional `arxiv_id` matching `^[0-9]{4}\.[0-9]{4,5}$` and returns `request_id`, nullable `answer`, and `scope` (`source_explanation`, `abstract_explanation`, or `source_lookup`). Next.js sends the ID only when the exact tenant catalog record has matching `https://arxiv.org/abs/{id}` canonical URL. The private service uses observed source spans first, catalog abstract second, and a bounded official arXiv Atom lookup third. A matching Atom entry summary is eligible for an abstract-scoped answer; no abstract means no title-only paper model call. The Atom lookup is fixed host, no redirect, max 100 KB, rejects DTD/entity declarations, spaces requests at least 3.1 seconds within one process, and caches success for 24 hours/failure for five minutes. Replies have at most 1,000 completion tokens; `length` finish or more than 5,000 characters is rejected, never clipped. `POST /api/interaction` keeps the publisher link and reports the scope returned by the private service only when an answer exists. This supersedes the title-only branch described in the older interaction contract below.


## Active local chat provider (2026-12-05)

Ignored root `.env` now selects `CHAT_PROVIDER=groq` with `GROQ_CHAT_MODEL=openai/gpt-oss-20b` and an owner-set `GROQ_ACCOUNT_TIER=free`. The graph service reads these at process startup; changing them requires a restart. The browser never receives the Groq key and continues to use the authenticated Next.js interaction route. All source-scope, citation, UUID and stored-chat contracts remain unchanged.


## Chat provider dispatch (2026-12-05)

`CHAT_PROVIDER` defaults to `openrouter`; accepted alternatives are `tinker` and `groq`. Selection is process-wide in the private Python graph service, with no cross-provider fallback. Tinker requires `TINKER_API_KEY`, the exact `thinkingmachines/Inkling-2-Mini:peft:65536:free` model ID and non-production `LAB_ENV`; the endpoint is pinned to the official evaluation sampling OpenAI-compatible URL. Groq requires `GROQ_API_KEY`, `GROQ_ACCOUNT_TIER=free`, and one of two allowlisted Free-plan model IDs (`openai/gpt-oss-20b`, `openai/gpt-oss-120b`). Both routes use LiteLLM, four process-local slots, at most 500 output tokens, a 25-second timeout and no SDK retries. Invalid, missing or unconfirmed configuration returns no answer before dispatch. API request/response schemas, tenant scoping and citation acceptance are unchanged.


## Free-provider quota observation (2026-12-05)

The current-key diagnostic is a read-only authenticated OpenRouter `/api/v1/key` request. It may report the free daily limit, used and remaining counts, but must not log the key or response fields containing account identity. Zero remaining quota does not authorize a paid-model fallback. The chat API continues to return its explicit unavailable state when the provider declines a free request. No product API schema changed.


## Interaction presentation contract (2026-12-05)

The AI composer has a visible neutral background, readable placeholder and focused border. User messages align with the chat pane's right edge; assistant messages remain left aligned. The responsive layout must fit a 390px viewport without horizontal scrolling. No API, storage or model contract changed.


## Interaction metadata explanation contract (2026-12-04)

`POST /api/interaction` with a validated tenant catalog `paper_id` always attempts the private `/v1/chat/paper` call. The request carries a UUID `request_id`, 1–300 character title, at most 4,000 characters of catalog abstract, question and at most four completed turns for that exact paper. The graph service re-reads at most eight tenant-scoped spans. If spans exist, only an in-range cited source-text answer is accepted; if none exist, model output is scoped to abstract or title metadata and gets no invented excerpt citations. The UI mode is `source_explanation`, `abstract_explanation`, `title_context` or `source_lookup`; the paper link remains available. A null model response yields a plain unavailable message. General chat may call `/v1/chat/catalog` with no paper and no tenant field. The model gateway permits only `:free` IDs, uses four local slots, an 18-second primary and 10-second pinned free backup timeout, and stops after HTTP 429.


## Action notification presentation (2026-12-04)

The web toast provider accepts a message and `success|error|info` kind, shows at most three concurrent notices, and auto-dismisses success/info after five seconds and errors after eight seconds. Form callers decide kind from the real HTTP result; a toast never converts a failed operation into success. No API payload, schema or state-transition contract changed.


## Overview display after panel removal (2026-12-04)

Overview no longer renders a decorative brain visualization. Its publication, paper, review, run, timeline and source values continue to come from the existing authenticated research API. No API or schema contract changed.


## Member web API and storage (2026-12-04)

- `DELETE /api/chat-history` requires the owner session and same Origin/Host, then deletes only that owner's turns and conversations in a Mongo transaction. The UI blocks clearing while a reply is pending and asks for confirmation.

- `POST /api/session/firebase` verifies Firebase ID token and same-host Origin before accepting `acceptedPolicies=true`. `user_consents` has unique `(owner_id, policy_version)` and `accepted_at`; a missing current-version record returns 428 and no session. A Mongo outage returns 503 after token verification. New `genome_session_v2` cookies replace the prior cookie name; older cookies are no longer accepted.
- `GET/POST /api/profile` and `GET/POST/DELETE /api/profile/resume` require the signed session; writes require same Origin/Host and HTTPS or loopback HTTP. Profile fields are bounded; name is required. Resume is optional PDF, under 2 MB, with separate checkbox and deletion. The profile API never returns the GridFS file ID. Uploaded bytes are private, not parsed or executed.
- `GET/POST /api/submissions` is owner-scoped. POST requires title, authors, abstract, rights confirmation and a PDF under 2 MB with basic PDF markers. It hashes bytes and rejects duplicate owner/hash submissions through a unique index. `paper_submissions` stores submission UUID, owner, SHA-256, private GridFS ID, `under_review` status, `consent_publication=false`, UTC time and initial likes=0. `GET /api/submissions/{uuid}/pdf` checks the owner on both submission and GridFS metadata, caps the read and returns an attachment with no-store/nosniff headers. A paper is not made public by these endpoints. There is currently no operator publish transition.
- `POST /api/claims` requires a valid published submission UUID, contact email and 30–8,000 character evidence; phone is optional. Claims are owner-scoped and start `received`. `POST/DELETE /api/likes` require an existing published submission and use unique `(owner_id,paper_id)` plus a Mongo transaction to update the counter idempotently. Published-paper reads include only `status=published`.
- `member_upload_budget` reserves bytes before GridFS writes with a 32 MB global and 10 MB per-owner cap. File deletion releases recorded bytes. A crash between reservation/write/delete may leave conservative quota or orphan chunks; reconciliation and disposable-replica-set failure tests remain required. This is a free-tier guard, not a durability or malware-scan guarantee.


## Release dates, contextual chat and AI-assisted file search (2026-12-04)

RSS `pubDate` is parsed as an optional RFC3339 UTC `published_at` on a new `publication_observations` record. `observed_at` is always the system observation time; `published_at` is publisher metadata and may be absent. `cmd/backfill-release-dates` is dry-run by default, caps reads at 5,000, and with `-apply` inserts `(tenant_id, publication_id, published_at, provenance=legacy_postgresql_publication)` into `publication_release_dates` using `$setOnInsert`; a conflicting replay fails. Existing immutable observations are not modified. The Mongo `GET /v1/publications` and legacy API accept `sort=published|observed`; `published` orders known dates descending and leaves unknown dates last. The Mongo API joins backfilled dates by tenant/publication ID and exposes optional `published_at` on list and exact-ID reads.

Mongo `chat_turns` remains append-only by owner/conversation/request ID. Before a model call, the Next.js server fetches at most four completed turns, orders them chronologically, truncates each prior question to 500 characters and answer to 900, and sends only exact-paper turns for attached-paper chat; general chat excludes paper turns. A bounded ordinal follow-up resolves the last completed turn's stored paper IDs through exact catalog reads before use; absent IDs do not authorize a model to invent a paper. The private `/v1/chat/catalog` accepts at most five typed catalog records and four typed recent turns; `/v1/chat/paper` accepts four recent turns. The service enforces a free-model suffix, four local slots, 25-second timeout, 500 output tokens and numbered citation bounds for source explanations. `POST /v1/chat/search-terms` accepts a 2–100 character query and returns at most three validated title-search phrases or null. Files combines original, expanded and local keyword queries with bounded catalog reads and deduplication. If expansion fails, it uses keyword/title search and labels the mode. React Markdown renders only URLs matching returned source/attached-paper links. The UI shows Sources only when actual source records are returned.


## Firebase session origin and error contract (2026-12-04)

`POST /api/session/firebase` accepts a matching Origin/Host pair over HTTPS, or over HTTP only for loopback `localhost`, `127.0.0.1` and `::1`. Missing, mismatched or other cleartext origins return 403. Token verification still requires the configured Firebase project's signed ID token and valid identity claims; malformed input returns 400 and invalid tokens return 401. A successful HTTPS Origin yields an HTTP-only Secure session cookie. The client maps named Firebase Auth codes to bounded guidance and reports a first-party session failure separately; it never shows the raw token or SDK exception text.


## Mongo backend discovery and read contract (2026-12-04)

`cmd/backend` requires `MONGODB_URI`, `RESEARCH_TENANT_ID` and `BACKEND_READ_TOKEN`; `MONGODB_DATABASE` defaults to `researchos`. It listens on `BACKEND_ADDR`, Render `PORT`, or local `127.0.0.1:18084`. `GET /health/live` is process liveness, while `/health/ready` pings the Mongo primary. Every `/v1/` read requires the bearer token; reads are scoped to the configured tenant. `/v1/publications` supports bounded `limit` (1–200), `offset` (0–10000), `kind` and literal title or exact arXiv-ID `q`; `/v1/publications/{uuid}`, `/v1/sources` and `/v1/discovery/summary` expose stored observations. The review and timeline endpoints return `503` because they have not been migrated. Counts are observed catalog records, never verified scientific claims.

The hourly cycle is serial per process; each source is claimed with an expiring Mongo lease and due time. A publication version is keyed by tenant, source, canonical URL and source content hash; replay is idempotent. Feed body, per-feed items, cycle source count, HTTP timeout and SSRF targets are bounded. Source failures advance a backoff but do not erase prior observations. Graph projection uses the fenced Mongo outbox, at most 50 per cycle, only if both `GRAPH_URL` and `GRAPH_WRITE_TOKEN` configure a loopback service. `ARCHIVE_ENABLED=true` requires Python, `RESEARCHOS_DRIVE_PUT` and all owner Google Drive OAuth/folder variables; at most two cataloged arXiv raw PDFs are attempted per cycle. Archive failures are reported as counts and retained for retry, not converted into success. A process restart may repeat an externally attempted action; Drive hash reconciliation and Mongo fencing reduce duplication but do not guarantee exactly-once external effects.


## Saved study chat and news edition (2026-12-04)

`POST /api/interaction` may receive `conversation_id` and `request_id` UUIDs. It requires a verified signed session and same-origin bounded body, validates an attached publication by exact tenant-scoped lookup, then persists the completed turn to Mongo before HTTP 200. The result includes the conversation UUID. `chat_conversations` has unique `(owner_id, conversation_id)` and updated-at index; `chat_turns` has unique `(owner_id, conversation_id, request_id)` and ordered-turn index. A duplicate persisted request returns the stored answer. Storage errors return HTTP 503 without claiming the answer was saved; duplicate simultaneous provider dispatch is still possible. `GET /api/chat-history` requires the same session; it returns at most 40 owned conversation summaries, or at most 100 turns for one valid `conversation_id`, and returns 404 for another owner's ID. Answers are unverified Markdown and source-paper links remain bounded by retrieved catalog/graph records. The React Bits folder displays at most six paper links; absent sources are stated explicitly. `/dashboard/news?view=newspaper` and `/news?view=newspaper` rearrange the same 30 observed feed records into an editorial layout, preserving `kind` and page controls. No generated story or verified finding is implied by the view.

## Concurrent interaction and paper picker (2026-12-04)

The current contract extends the earlier eight-result chat picker. `GET /api/interaction?query=<optional 2..100 chars>&page=<1..400>` requires a signed session and returns up to 24 tenant catalog papers, page number and `has_more`; empty query browses by observation order. Go `GET /v1/publications?kind=paper&q=...&limit=<1..50>&offset=<0..10000>` uses literal case-insensitive title substring or exact arXiv ID for search, ordered by observation and ID, and keeps the configured tenant boundary. `POST /api/interaction` accepts an optional UUID `request_id` and echoes it with `answer`, `mode`, `sources`, `citations` and optional selected-paper metadata. The UI allocates a distinct pending message per ID; paper selection is captured at submission time. The private bearer-authenticated `POST /v1/chat/catalog` accepts UUID `request_id`, a 2–500-character question and at most five real catalog titles; `/v1/chat/paper` requires the same UUID plus tenant and exact paper ID. Both echo the UUID. Next.js rejects a mismatched echo. Model requests have at most four concurrent slots per Python process, a 25-second provider timeout, 500 output tokens and no retries. Catalog model answers cannot be scientific findings; attached-paper explanation still requires in-range citations from at most eight exact observed spans. These calls do not modify the research graph, workflow, or experiment state. Cross-replica reservations and durable job execution are outside this slice.

## Research chat and responsive shell (2026-12-04)

`GET /v1/publications?kind=paper&q=<2..100 characters>` searches the complete legacy tenant catalog by literal case-insensitive title substring or exact arXiv ID and returns at most eight records. `GET /v1/publications/{uuid}` returns one tenant-scoped record after local API token authentication. `GET /api/interaction?query=...` requires a signed web session and returns at most eight paper picker entries. `POST /api/interaction` requires the session, same HTTP Origin/Host, at most 2048 request bytes and a 2–500 character question; optional `paper_id` must be a catalog UUID and is resolved server-side. Selected-paper answers use at most eight Relate spans from the latest indexed observation version, never mixed across versions, with `source_text_observed` node/edge status and return citation IDs, page, section and text. `POST /v1/chat/paper` on the loopback graph service requires its bearer token, tenant, exact publication ID and bounded question. It invokes pinned LiteLLM with an OpenRouter model ID ending `:free`, no tools, at most 500 output tokens and a 25-second timeout; responses without an in-range numeric source citation are rejected. Model errors, missing spans and unavailable services yield explicit fallbacks. The UI does not assert that a catalog paper is archived or indexed until the graph confirms source text. The mobile sidebar is an overlay below 650px, closes on route change/Escape/backdrop and preserves the same authenticated dashboard routes.

## Relate projection and context contract (2026-12-04)

`POST /v1/projections/publications` projects one Mongo observation as `metadata_only` and rejects conflicting version identity. `POST /v1/projections/document-spans` requires an existing exact tenant/publication version, 1–300 spans, valid offsets and SHA-256 of each span's UTF-8 text; conflicting source identity fails. `GET /v1/graph/publications/{version_id}/spans` returns at most 20 linked spans. `POST /v1/graph/spans/resolve` accepts 1–20 exact IDs, requires bearer authentication and returns at most 100 tenant-scoped version links with document/span hashes, extractor and observed statuses. The graph is a derived read model; Mongo retains authoritative document links and outbox state. `context` intersects Mongo lexical candidates with graph-confirmed exact hashes, extractor and observation versions before calling the Scientific Context Compiler. `--lexical-only` explicitly bypasses that gate for diagnostics. The five-minute local task attempts at most 25 metadata and one document event per run; replays are idempotent, but external side effects are not claimed exactly once.

## Scheduled raw arXiv archive (2026-12-04)

`archive_scheduler --limit N` accepts `1 <= N <= 2`; `--dry-run` makes no job/Drive write. Only strict modern arXiv abstract URLs resolve to same-ID HTTPS PDF URLs. Downloads accept redirects only to arxiv.org/export.arxiv.org, enforce 64 MiB and `%PDF-`, and are written atomically to ignored local storage. `paper_archives` has a per-tenant/arXiv-ID key, fenced lease, attempt count, retry time, status, safe error class, source observation identity, PDF URL, SHA-256, byte count, Drive ID and completion time. Upload success requires remote download/hash verification by `cmd/drive-put`. A stale lease cannot complete. The task runs hourly, max two per run, with 64 MiB rolling-day, 2 GiB recorded-total and 300 MiB Mongo storage/index caps. The raw archive does not create source spans, claims or graph nodes. The current job key does not yet distinguish later arXiv PDF revisions behind an unversioned abstract URL.

## Scientific document index (2026-12-04)

`python -m scientific.document_ingest.cli ingest` requires a local PDF and the exact existing tenant, publication and observation version IDs plus title and HTTPS canonical URL. It verifies those fields against `publication_observations` and checks the title in extracted first-page text before archive. `prepare_pdf` rejects oversized, encrypted, empty, textless or unparsable files; output spans carry original SHA-256, 1-based page, exact offsets in extractor-versioned normalized page text, section hint, page-text hash and span hash. The CLI archives the original via `cmd/drive-put`; if a smaller text-equivalent PDF derivative exists, it archives that separately. Mongo `research_documents`, `document_spans` and `document_observation_links` commit in one transaction after Drive download/hash verification. Replays of identical content/version are no-ops; identity conflicts fail. Search returns at most 20 current-extractor spans with citation and linked observation versions. `context` passes bounded candidates to `cmd/context-compile`, which enforces token budget and required citations and marks selected text untrusted. It is not an answer, graph projection or verified claim. The live current extractor is `pypdf-6.21.1/plain-section-spans-v2`.

## App-owned Drive setup (2026-12-04)

`Drive.EnsureArchiveFolder` searches the OAuth app's visible files for a folder tagged `researchos_archive=primary`, rejects ambiguous results, creates `ResearchOS Archive` only when none is found, and verifies `canAddChildren` before returning its ID. It does not mutate the configured folder ID in memory or `.env`; `cmd/drive-setup` prints the verified folder URL and optionally calls `PutVerified` for an explicitly supplied PDF. Operators update ignored `.env` only after success. The production archive folder is `1rJXBis5mloOXu6jFtPUikOPMBnTdD8JA`; the 689-byte PDF smoke was uploaded and downloaded with matching SHA-256. Regular users' Firebase sessions provide no Google Drive credential.

## Google Drive archive adapter (2026-12-04)

`storage.NewDrive` requires an OAuth client ID/secret, refresh token and syntactically valid folder ID. `CheckFolder` refreshes OAuth and requires the configured ID to resolve to a non-trashed folder with `canAddChildren`; it never writes. `PutVerified` requires an existing local SHA-256 artifact that passes `Store.Verify`, searches the selected folder by app property `researchos_sha256`, and only returns a remote ID after `files.get?alt=media` independently matches local hash and size. Duplicate matching objects fail for manual reconciliation. Redirects are disabled and upload session locations must stay on the configured upload origin. Errors omit credentials, bearer tokens, upstream response bodies and session URLs. The adapter is not yet invoked by the research workflow and lacks resumable-session continuation after interruption. The read-only command `go run ./cmd/drive-check` now passes against the app-owned folder.

## Reader, dashboard and source registry contract (2026-12-04)

Authenticated `/dashboard/reader/{arxiv_id}` inherits the shared sidebar/session gate. `/reader/{arxiv_id}` redirects to it after strict ID validation. `/files` redirects to `/dashboard/files`. The PDF reader renders pages `first` and `first+1` when available, navigates by two, and keeps PDF fetching behind the existing fixed-host bounded proxy. Dashboard pages retain semantic hidden `h1` elements but show a small descriptive line rather than a large title; AI interaction uses the requested input placeholder. Public landing/News/progress/sources keep their editorial layout. `cmd/ingest -register` inserts approved source metadata without fetching or marking successful health. Registry size is 27; its two HTML entries are disabled and awaiting adapter work. An RSS item may use its GUID as a URL only when `isPermaLink="true"` and the URL passes the existing HTTPS check. Poll success must follow a real parse, and duplicates across overlapping feeds remain deduplicated by publication/version identity.

## Interaction and login contract (2026-12-04)

Historical local catalog-only contract; the Research chat contract above extends it for attached indexed papers.

`/dashboard/interaction` inherits the dashboard session layout. `POST /api/interaction` requires the signed session, same local Origin/Host, a bounded JSON body and a 2–500 character question; it reads at most 200 recent catalog entries and the discovery summary, and returns at most five HTTPS source links. It does not call a model, query Relate, mutate state or generate a manuscript. The exact retrieval scope is visible in replies. `/login` offers Firebase email sign-in/account creation only; the local password POST route was removed. Source-paper PDF reads remain on-demand from arXiv, separate from archival storage.

## Frontend route contract (2026-12-04)

`/dashboard` and all child routes require `hasSession()` in the shared dashboard server layout; anonymous requests redirect to `/login`. The sidebar routes are `/dashboard` (Overview), `/dashboard/pipeline` (Research pipeline), `/dashboard/news`, `/dashboard/files`, `/dashboard/research` (Research progress) and `/dashboard/sources`. Each renders inside the same sidebar/content shell; active navigation is derived from the pathname. `/dashboard/news` pages 30 observed publications with optional `kind=paper|article`, and `/dashboard/files` pages 50 paper references. Their API reads retain the loopback server-only bearer token. Public `/news`, `/research` and `/sources` have the editorial site layout and no dashboard sidebar. Public research/status data is descriptive only; it cannot mutate research state or establish verified findings. The source PDF reader remains `/reader/{arxiv_id}` and is outside the dashboard shell.

## Firebase local session contract (2026-12-04)

The Firebase client uses the configured `reachgpt-68833` Web App and Email/Password provider. Login or registration produces a Firebase ID token in client memory; `POST /api/session/firebase` accepts it only from the same local Origin/Host, enforces a bounded request size and verifies Google RS256 signing keys, project audience and issuer, expiration, issue/auth times, subject and email. Any valid project account is admitted by user request. A successful exchange issues a signed HTTP-only SameSite=Strict eight-hour cookie containing an identity marker; the browser SDK signs out and no ID token is persisted in browser storage. The local password route issues the same cookie format with a `local-dev` marker. `/dashboard` and `/files` validate this cookie. Firebase login does not authorize Go kernel mutations or isolate tenants. No successful real-account sign-in was observed yet.

## Discovery cadence, UI and reader contracts (2026-12-04)

`ResearchOS-LiveDiscovery` invokes `cmd/ingest -daily` every five minutes under the logged-in Windows user. The command obtains a PostgreSQL advisory lock, polls only due sources, preserves HTTP validators and failure backoff, and queues each observed version at most once. Ten newly published papers per interval is not a contractual outcome. `cmd/ingest -loop` offers the same five minute cycle as a foreground process and should not run alongside the task intentionally. The operational discovery path is still PostgreSQL; the Mongo migration is a separate reconciliation step.

`GET /v1/publications` accepts `kind=paper`, `kind=article`, or no kind; any other kind returns 400. `GET /v1/discovery/summary` returns tenant-scoped publication, paper, article, version, review, source-error, run and draft-report counts plus latest observation time. `GET /v1/discovery/timeline` returns fourteen UTC days (including zero days) of first-observed paper/article counts. All require the existing local bearer token. `/news` reads up to 30 entries per page and offers type filters. `/dashboard` and `/files` require a signed local cookie issued only after a configured password is matched; the login is for loopback development only. `/files` lists source paper references, not archived PDFs. `/api/papers/{arxiv_id}/pdf` accepts only modern numeric arXiv IDs, fetches fixed-host HTTPS without redirects, caps 24 MiB, verifies `%PDF-` and emits `application/pdf` for PDF.js; `/reader/{arxiv_id}` renders and flips pages. It does not evaluate scientific claims.

## Mongo observation and projection contracts (migration verified; graph delivery pending)

`SaveObservation` validates tenant/version/publication IDs, HTTPS URLs, SHA-256 hash and RFC3339 observation time. It uses a collision-resistant composite `_id` and a Mongo transaction to insert an immutable `publication_observations` document and a pending `graph_outbox` document. Exact replay is a no-op; changed content for the same version fails. The outbox lease increments a fencing number and attempts count; stale completion is rejected, expired leases can be reclaimed, and eight failed attempts go to `dead`. The projector sends one event to the loopback Relate API and marks delivery only after the graph returns matching `version_id` and `projected` status. The graph API itself remains `metadata_only`. No exactly-once external-effect claim is made.

`cmd/migrate-observations` scans a repeatable-read legacy snapshot, reports total and validated counts, and never writes without `-apply`. `-limit` is 1–5000. The first full dry run validated 2,759 versions; a subsequent live migration validated and wrote/replayed 2,764 versions. `cmd/mongo-reconcile` checks legacy and Mongo observation/outbox counts without mutation and reported equality at 2,764. All 2,764 outbox events remain pending because the persistent Relate graph has not been created. The old API and scheduled ingestion still use PostgreSQL; new observations after this migration require another bounded replay until cutover.

## Relate publication projection (implemented and fixture-tested)

The Python graph service accepts a publication observation with tenant ID, publication/version IDs, source slug and URL, canonical URL, title, SHA-256 content hash and observation time. It `MERGE`s Source and PublicationVersion by tenant-scoped identity and creates an `OBSERVED_IN` edge in a Relate transaction. Replays retain one version node. Nodes carry `metadata_only` status; this endpoint never records a scientific claim. `GET /v1/graph/publications/{version_id}?tenant_id=...` returns source/version provenance. Both read and write endpoints require `GRAPH_WRITE_TOKEN`; an absent token denies access. The graph service refuses readiness when `graph.rl` is absent. No production graph has been created yet.

## MongoDB connection gate (implemented and unit-tested)

`internal/mongostore.Open` requires `MONGODB_URI` and `MONGODB_DATABASE`, rejects placeholder/non-Mongo URIs, pings a primary with a bounded timeout and redacts connection failures. `go run ./cmd/mongo-check` verifies reachability only. It does not migrate data, create collections or switch the existing API. Read-only Atlas primary authentication passed using the ignored local environment; collection writes and transaction behavior remain untested against Atlas.

## Target contracts after architecture override

The PostgreSQL contracts below document the functioning legacy path only. New operational writes and reads must migrate to a MongoDB replica set with tenant-scoped unique indexes, atomic versioned transitions, leases with fencing, budget reservations, immutable audit records and a transactional outbox. RelateDB graph projection consumes outbox events idempotently; it cannot authorize work, mutate budgets or supply unsupported verified claims. Artifact IDs are SHA-256 hashes; Google Drive and local providers implement verified put/get/stat semantics. See docs/ARCHITECTURE.md, GRAPH_SCHEMA.md and STORAGE.md. These target contracts are not yet implemented or verified.

Last updated: 2026-12-03

## HTTP health surface

- `GET /health/live` returns HTTP 200 with `{status, component, version, time}` while the process can serve HTTP. It does not assert database or worker readiness.
- `GET /health/ready` performs a two-second-bounded authoritative-store ping. It returns HTTP 200 only when PostgreSQL responds; otherwise HTTP 503 with a generic reason. Dependency URLs/errors are not exposed.
- Health responses are JSON, UTC-timestamped, `Cache-Control: no-store`, and `X-Content-Type-Options: nosniff`.

## Authoritative persistence

- PostgreSQL is authoritative. IDs are UUIDs except ordered event/outbox/ledger sequences.
- Migration files embedded under `migrations/*.sql` apply lexically, once, under advisory lock `724001`, each in its own transaction.
- `evidence`, `metric_observation`, `verification`, `approval`, `context_manifest`, `model_invocation`, `budget_ledger`, and `event` rows are append-only at the database trigger boundary.
- Mutating kernel workflows must append an audit event and outbox record in the same transaction as state changes. Store functions do not grant policy authority.
- Tenant ID must be present in every authoritative query path. Existing store code requires a dedicated cross-tenant audit before production use.

## Local discovery

- `GET /v1/sources` and `GET /v1/publications` require a local bearer token. The server resolves the tenant itself. Publication queries accept `limit` from 1 to 200 and `offset` from 0 to 10000. Results are ordered by first observation and then publication ID, descending.
- `cmd/ingest` polls due sources once. `cmd/ingest -list` reads persisted source health and the latest 50 publications. A source without cached validators must return an actual RSS response before it can report a successful conditional poll.
- Publications contain untrusted feed metadata. arXiv links are normalized to unversioned IDs while the observed URL is included in revision identity. The importer tracks changes to the title and observed URL. It does not interpret feed text as claims.
- `cmd/ingest -daily` migrates, attempts due feeds, and queues up to 5,000 previously unqueued observed versions, including backlog. One failed feed still allows results from healthy feeds to reach the queue. Any poll failure reports a nonzero command exit.
- Each review item is append-only, tenant-scoped and bound to a specific stored publication version. The batch audit event and outbox payload are committed with new items. `-review` reads the latest 50 items.
- `GET /v1/discovery/reviews` uses the existing local read authentication and returns the latest 50 queued items with version ID, title, source, action and queue timestamp.
- The frontend landing page is independent of the API. `/workbench` reads the three discovery endpoints on demand and shows a separate unavailable state for failed reads.

## Scientific contracts

- Extracted statements are candidates, not facts. Exact source-span identity and extractor version remain attached.
- Experiment IR validation requires objective, baseline, conditions, metric IDs/units/direction, threshold provenance, fixed protocol, evaluator, limits, and safety policy. Validation is not approval.
- Accepted evidence must bind claim, locked contract, branch, immutable run IDs, tested scope, evaluator version, metric observations, and artifact provenance. Missing lineage produces `invalid_protocol`, `inconclusive`, or `blocked`, never support.
- Reused memoized work is marked reuse and cannot count as an independent replication.

## Budget and execution

- Paid actions require known pricing, authorization, and an atomic reservation before dispatch. Unknown pricing fails closed.
- Logical rollback never refunds actual spend or deletes runs/evidence/events.
- Task DAGs must be acyclic; iteration creates a new version/lineage branch.
- A lease fencing token must match authoritative task/run state before a worker result can be committed. This invariant still needs integration tests.

