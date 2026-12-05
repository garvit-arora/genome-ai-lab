# Architectural decisions

## ADR-0060 — Publish explicit social preview metadata (2026-12-05)

Status: accepted UI metadata change. Use the owner-supplied public screenshot at `/image.png` as the Open Graph and Twitter large-card preview, with the Render origin as `metadataBase`. Define these tags in the Next.js root layout so public routes inherit them. A favicon alone is insufficient for social link cards.

## ADR-0059 — Link the owner-supplied project video (2026-12-05)

Status: documentation update. Put the direct YouTube link near the top of the README so judges can find it alongside the clone-and-query path. Do not imply that duration or playback was verified when YouTube is inaccessible from the working environment.

## ADR-0058 — Make the committed graph independently inspectable (2026-12-05)

Status: accepted for submission readiness.

Put a clone-and-query path before secret-dependent setup in the README. The public graph snapshot and read-only CLI command must work without MongoDB, Firebase, Groq or Render access. Link the actual Relate store, API and rebuild code so the submission demonstrates an executable integration. A video script is preparation only; submission must use a real recording of the running system.

## ADR-0057 — Use a neutral name for the committed graph snapshot (2026-12-05)

Status: accepted; filename only.

Name the repository artifact `data/research-graph.rl` and its exporter `scripts/build_research_graph.py`. Keep the documented scope precise: it is a bounded metadata-only snapshot, separate from the runtime graph rebuilt from MongoDB. Renaming does not alter the single-file storage mode or production durability.

## ADR-0056 — Describe the storage choice by its operational role (2026-12-05)

Status: wording clarification.

Explain single-file mode through portability and inspection of provenance relationships. Keep the separate judging artifact's limited scope explicit where its contents are described; do not imply it is the full live graph or that Render storage is durable.

## ADR-0055 — State the single-file rationale without a durability claim (2026-12-05)

Status: documentation clarification of ADR-0053 and ADR-0054.

Single-file mode supports portable inspection of a bounded graph snapshot. It does not make Render Free storage durable; keep MongoDB as the authority and rebuild the hosted read model after cold starts. Use this distinction consistently in the submission and README.

## ADR-0054 — Ship a bounded metadata-only Relate artifact for judging (2026-12-05)

Status: accepted for project submission; not a production store.

Keep the authoritative Mongo-backed operational graph private and ignored. Commit a separate single-file Relate snapshot with a small sample of actual publication/source metadata, exact observed provenance and no source text or user data. The demo file gives judges a reproducible graph query without misrepresenting Render's ephemeral file as persistent. It must never serve as scientific evidence or replace startup replay.

## ADR-0053 — Describe the current Relate mode as a single file (2026-12-05)

Status: documentation clarification.

The observed local Relate store is one `graph.rl` file and the Render configuration points to the same file mode under `/app/.local`. Describe the implementation as single-file mode in project submissions and READMEs. This does not imply the Render file is persistent; MongoDB remains authoritative and the graph is rebuilt after cold starts.

## ADR-0052 — Bound slow hosted reads and expose safe provider failure categories (2026-12-05)

Status: implemented; hosted acceptance pending.

The bundled Free instance can be slow or rebuilding. Private Next-to-Go catalog reads have a 12-second deadline, rather than the former 3 seconds, and report only route path and safe status/class to server logs. Model dispatch remains bounded and free-tier gated; Groq GPT-OSS uses low reasoning effort and 2,048 maximum completion tokens to leave room for a visible answer. Do not log user prompts, source passages, keys or provider exception messages. A healthy readiness probe cannot establish model-key validity or successful inference.

## ADR-0051 — Keep documentation pushes from restarting the Free preview (2026-12-05)

Status: accepted for the deployment record only.

The Free service rebuilds its ephemeral Relate graph after each restart, and the first hosted cold start took several minutes before readiness passed. Use Render's documented `[skip render]` commit phrase for documentation-only status updates so the live process is not restarted needlessly. Code or configuration changes must still trigger normal build and deployment verification. This does not address Free sleep, data durability or scheduler reliability.

## ADR-0050 — Include embedded legacy migrations in the Render Go build context (2026-12-05)

Status: accepted; hosted image rebuild pending.

The Mongo backend imports ingestion code that still compiles the legacy PostgreSQL store, whose database package embeds the `migrations` module. The Render Go stage must copy that module even though the hosted backend does not open PostgreSQL. Remove it only after dependency separation is completed and tested. A successful local Go build does not prove the Docker build context contains every imported module.

## ADR-0049 — Enable bounded raw Drive archive in the Free preview (2026-12-05)

Status: configured; hosted verification pending.

The existing app-owned Drive OAuth configuration passed a local read-only refresh and writable-folder metadata check. Enable the bounded raw-PDF archive cycle in the single-service Blueprint and request all four values as Render secrets. The backend fails closed when any value is absent. Keep untrusted PDF extraction disabled without hardware VM isolation. Raw archival does not make a paper content-ready, produce research or guarantee retention; verify a hosted upload before claiming the archive works there.

## ADR-0047 — Bundle a recoverable preview within one Free Render instance (2026-12-05)

Status: preview implementation; hosted acceptance pending.

Render's shared Free-hour pool makes multiple continuously warmed Free services unsuitable for the owner's uptime-monitor plan. Bundle public Next.js with private loopback Go and Python services in one container. Mongo remains authoritative; Relate is a derived graph rebuilt idempotently from bounded Mongo batches on each cold start. Keep the graph service unavailable until the rebuild completes and report component readiness separately. This does not satisfy persistent graph backup/restore or an always-on scheduler guarantee. Leave Drive archival and untrusted-PDF indexing disabled in the preview until their own credentials/isolation gates pass. A Free plan and a public hostname are not proof of production readiness.

## ADR-0048 — Review tasks are version-linked Mongo operations (2026-12-05)

Status: accepted; live backfill verified.

Each newly accepted immutable observation creates one review task in the same Mongo transaction as its graph outbox event, keyed by the exact observation key. A separate idempotent bulk backfill covers earlier observations without altering them. The review API reads real tasks and the summary counts them; no model or feed metadata marks a scientific review complete. Existing Mongo observations do not contain a trustworthy ordinal version number, so the new API omits it and the UI does not display a guessed value.

## ADR-0046 — Gate the complete deployment, not the backend image (2026-12-05)

Status: accepted; release blocked.

An offline preflight checks source revision, service topology, scheduler liveness assumption, VM indexing configuration, public web host/bind, private graph route and Mongo API cutover. It is a necessary-condition gate, not a certification. Keep `render.yaml` labeled backend preview while it has only Free backend compute. Do not relax loopback access merely to make a deployment URL respond; establish production auth, quotas and a private persistent graph first. The Mongo timeline can be derived from immutable observed metadata, but review tasks must remain unavailable until their actual authoritative queue is migrated.

## ADR-0045 — Require a guest readiness handshake for serial PDF transfer

Date: 2026-12-05

Status: accepted; VM deployment unvalidated

Do not send an encoded PDF immediately after launching QEMU: guest boot may discard bytes, and a canonical TTY has a bounded line buffer. The reviewed protocol is guest raw-serial readiness marker, then four-byte big-endian length and bounded PDF bytes, then one framed result. The host owns teardown after the result or timeout. Keep exact catalog-version links separate from document hash deduplication; an existing PDF hash alone does not complete a new provenance link.

## ADR-0044 — Separate archived PDF retrieval from VM-isolated text extraction

Date: 2026-12-05

Status: accepted; live VM validation pending

The trusted controller may retrieve opaque PDF bytes from the app-owned Drive archive only by authoritative ID, SHA-256 and size. It must not parse those bytes. A separately configured, pinned QEMU/KVM guest receives bytes over serial with no network or host mount and returns bounded observed spans. The controller validates result structure and provenance, then commits Mongo document/spans/link/outbox in a transaction; leases and retries live in `paper_index_jobs`. `INDEX_ENABLED` defaults false and startup fails closed when the VM/image/helper is unavailable. A standard Render container and `local_vetted` mode are ineligible. This creates a real integration seam without weakening the existing isolation policy or counting raw archives toward 1,000 source readiness.

## ADR-0043 — Do not label intake or an unverified note as a new paper

Date: 2026-12-05

Status: reaffirmed

The owner's 1,000 distinct first-use, content-ready source rule remains in force. A catalog entry or raw archived PDF is not analyzed source content. An automatic cohort is only an intake reservation. A manuscript with original numerical findings requires an approved contract, actual isolated runs and independent evidence verification before a composer may state those findings. A short review or proposal may be drafted separately but must not be counted or displayed as a generated research paper.

## ADR-0042 — Treat archival budget as a deferral and pin changing RSS endpoints

Date: 2026-12-05

Status: accepted

The 64 MiB rolling archive cap remains a hard operator limit. A PDF downloaded just before the cap is checked can exceed the remaining allowance; do not upload it, classify it as a failed document, or spend a retry attempt. Release its fenced lease to a one-hour retry and expose `blocked_by_budget`. For feed health, persist only bounded error categories. Keep no-redirect fetch policy, update the exact PyTorch feed URL after live confirmation, and upgrade only BAIR's own-host article links from HTTP to HTTPS. Existing stored PyTorch URL receives a conditional migration, preserving other source state.

## ADR-0041 — Trigger literature intake at 1,000 content-ready articles or papers

Date: 2026-12-05

Status: accepted; refines ADR-0040

The requested automatic 1,000-source threshold counts distinct articles or research papers with archived, indexed, provenance-linked content, not only arXiv papers. A catalog identity, feed headline or raw PDF is insufficient to analyze a source. The Go backend checks immediately and hourly; deterministic IDs and transactional first-use claims let it create up to three literature-review cohorts without restart duplication. A cohort is a research intake stage with reserved sources, not a generated paper. Earlier used literature can be linked by explicit rationale but cannot be silently counted as first-use. No model call, experiment, publication or paid work follows merely from reaching the count. This corrects ADR-0040's paper-only wording while keeping its evidence gate.


## ADR-0040 — First-use literature is an eligibility gate, not a manuscript count

Date: 2026-12-05

Status: accepted for research intake

Honor the owner's requirement of 1,000 papers per new project by counting distinct publication IDs with an archived, indexed, provenance-linked source document. Metadata-only catalog observations, revisions and raw archives do not count. Reserve 1,000 previously unclaimed IDs in one Mongo transaction before a project enters `literature_reserved`. Reservation does not mark a paper read or used. Mark `used` only after an exact observed source-span reference and reviewer note; preserve the first-use ledger. A later project may link a used source with a specific rationale, but reuse never satisfies its first 1,000 fresh sources. This numerical intake rule is a policy gate, not evidence of novelty or quality; experiment contracts and independent verification still govern scientific claims. When the pool is short, fail without mutation or fabricated output.


## ADR-0039 — Attached paper explanations require source text or abstract

Date: 2026-12-05

Status: accepted

An attached paper's title is identification metadata, not a basis for a paper-specific study answer. Prefer tenant-scoped observed Relate spans, then an existing catalog abstract, then an exact-ID fixed-host arXiv Atom abstract. If all fail, give an explicit unavailable state and the source link instead of asking a model to infer the method from the title. Keep the arXiv lookup read-only and bounded; the response is publisher-supplied evidence scope, not independent verification. A model output stopped by its token limit is rejected rather than displayed as a partial answer. This supersedes the title-context allowance in ADR-0034; historical decisions remain recorded below.


## ADR-0038 — Activate Groq free chat route locally

Date: 2026-12-05

Status: operational configuration

Select `CHAT_PROVIDER=groq` in the ignored local environment after the owner supplied a Groq key and asserted the account is on the Free plan. Keep the explicit single-provider policy, approved model ID and no paid fallback. A successful live reply verifies connectivity but does not convert the manual tier assertion into billing proof or the model's text into scientific evidence.


## ADR-0037 — Explicit free chat provider selection

Date: 2026-12-05

Status: accepted for optional development integration

Keep one selected chat provider at a time. Preserve OpenRouter as default; add Tinker's documented free Inkling 2 Mini evaluation sampling through its fixed OpenAI-compatible endpoint and Groq through its fixed adapter with a Free-plan operator assertion. Do not infer paid authorization from possession of a key, select paid Tinker IDs, or silently fall back across providers. Disable Tinker evaluation sampling in production until its separate inference access and spending controls are established. Source-scoping and citation rules remain provider-independent.


## ADR-0036 — Respect exhausted free-model quota

Date: 2026-12-05

Status: operational confirmation; no implementation change

The current OpenRouter key is valid but its account-level daily free allowance is exhausted. Continue to fail closed with an explicit unavailable answer, without switching to paid models or repeatedly probing a zero-remaining key. Revisit provider routing only with an authorized budget or a configured local model.


## ADR-0035 — Distinct chat composer and right-aligned user turns

Date: 2026-12-05

Status: accepted

Keep the AI Interaction page's restrained monochrome design while giving the input a darker neutral surface, visible focus state and stronger shadow. Align user messages to the right edge with content-sized cards; keep assistant prose on the left. This is a CSS-only presentation decision and does not change chat data or answer authority.


## ADR-0034 — Model help for unindexed catalog papers

Date: 2026-12-04

Status: accepted

An attached paper without graph spans may still receive model-generated study help from the authoritative catalog abstract; with title only, give relevant technical background and explicitly withhold paper-specific methods and results. Preserve the cited excerpt path when spans are present. Keep the paper link and evidence-scope label visible. A provider failure is a direct unavailable state, never a generic chatbot answer or invented paper summary. Retry one pinned free endpoint only after a non-429 failure; an account rate limit stops immediately. This improves access to honest educational help without treating model prose as verified evidence.


## ADR-0033 — Transient action feedback uses a shared toast

Date: 2026-12-04

Status: accepted

Use one root-level, client-side toast provider for short action results so forms do not add status text at their bottom or shift layout. Keep page-specific empty and unavailable states inline, because these are persistent content, not transient notifications. Render only plain text from errors, cap visible notices, provide dismiss buttons and accessible live roles, and retain form values on failures. This changes presentation only, not authoritative operation results.


## ADR-0032 — Withdraw the decorative brain panel

Date: 2026-12-04

Status: accepted; supersedes ADR-0031's displayed UI choice

The owner requested removal of the Research brain panel after trying it. Delete the component and styles rather than leave an inactive visualization. Continue using the existing observed counts and lists on Overview; a future graph view requires a separate product decision and a real provenance-aware graph read contract.


## ADR-0030 — Private member submissions and truthful publication state

Date: 2026-12-04

Status: accepted for an intake slice; not a public publication system

Use Firebase signed identity for owner-scoped profile, consent, resume, paper submission, claim and like records in MongoDB. Record versioned policy consent before creating a new signed session, rotating the cookie name to invalidate older sessions. Accept bounded PDF bytes as private GridFS objects only, reserve a conservative free-tier storage budget, and never parse or compile them in Next.js. Submissions enter `under_review`; only a separately approved `published` state may appear in public rankings or claims selection. Claims are allegations, not scientific or misconduct findings. Firebase Analytics initialization is removed; the Privacy Notice accurately discloses Mongo chat history and external model routing rather than promising zero retention. Separate legal, moderation and deletion work is required before launch.

## ADR-0031 — Visual brain illustration is not a scientific graph projection

Date: 2026-12-04

Status: accepted as a dashboard visual trial

Use an original, reduced-motion-aware SVG dot brain inspired by the owner-supplied Cognee dashboard screenshot. Feed adjacent counts from the existing live summary and source registry. Label dot positions decorative and avoid displaying invented graph node/agent relationships. The upstream repository could not be cloned through the restricted network, so its component implementation was not copied. A later graph visualization must query the authorized Relate projection and preserve provenance, tenant scope and graph status.


## ADR-0029 — Separate release chronology and bounded conversational context

Date: 2026-12-04

Status: accepted

Preserve both publisher-supplied `published_at` and independent catalog `observed_at`; never substitute crawl time for release time. New observations store the publisher date with their immutable source identity. Legacy release dates use a separate immutable Mongo collection keyed by tenant and publication ID, with legacy PostgreSQL provenance, instead of rewriting previously saved observations. Sort latest-paper answers by known publisher release date and state that date uncertainty is metadata uncertainty. Use an indexed per-owner/per-conversation Mongo turn log as the durable FIFO store; provide a bounded four-turn read window to the model, filtered by exact paper ID for attached-paper study. Treat prior model replies as untrusted context, not evidence. Only paper-related requests receive catalog source records; keep generic answers source-free unless evidence is actually used. Use a constrained free-model query expander for Files title search, with a plainly labeled deterministic fallback. Do not represent title matching as full-text semantic retrieval.


## ADR-0028 — Distinguish Firebase provider errors from session-establishment failures

Date: 2026-12-04

Status: accepted

Map a bounded allowlist of Firebase Auth error codes to user-facing recovery guidance without exposing raw SDK messages or credentials. Treat a successful Firebase sign-in followed by failed first-party session creation as a distinct server problem. Require matching Origin and Host; allow HTTPS for deployed hosts and HTTP only for loopback development. Mark the session cookie Secure according to the validated Origin, supporting a TLS-terminating reverse proxy.


## ADR-0027 — Backend-owned best-effort hourly discovery and optional archival

Date: 2026-12-04

Status: accepted for the local and free-Render deployment slice

Remove the five interactive Windows Task Scheduler triggers. Let the Mongo-backed Go backend perform a bounded discovery cycle immediately and every hour while running; claim sources atomically with expiring leases and persist observations with idempotent transactional outbox records. Run graph delivery from the same backend only when a private loopback graph endpoint is configured. Run the existing bounded raw-PDF archive runner only when explicitly enabled and all owner Drive credentials and its Python/Go binaries are configured. Package the Go backend, Drive uploader and Python archival dependencies in a Docker image for Render. A free Render web process is not a durable clock; do not claim guaranteed hourly execution or provision a paid Render cron without a budget. Keep the legacy PostgreSQL dashboard API until Mongo read parity is complete and verified.


Decisions are append-only. Superseded decisions remain for traceability.

## ADR-0026 — Owner-scoped Mongo chat history and feed-backed newspaper

Date: 2026-12-04

Status: accepted for local UI integration

Store each completed chat turn in MongoDB under the server-verified session identity, a client conversation UUID and request UUID. Use unique compound indexes, immutable turn payloads and bounded reads; save before reporting a successful answer. Fail closed on unavailable chat storage rather than showing an answer as saved. Keep the owner's supplied React Bits Folder component for up to six cited papers and show direct links for accessibility. Render AI Markdown without raw HTML or arbitrary link schemes. Use the MIT GPT Newspaper project for editorial layout reference, while sourcing edition contents only from the current observed feed catalog. Its external Tavily and model-led reporting pipeline is not silently enabled because its required search key, content-rights review, verification and budget controls are absent.

## ADR-0025 — Request-scoped chat isolation with bounded free-model dispatch

Date: 2026-12-04

Status: accepted for the local interaction slice

Give every chat submission a UUID, capture its paper selection at submission time, and update only the matching pending message when a response returns. Echo and verify the ID across Next.js and the private Python model service. Keep model calls stateless: each attached-paper prompt contains only that paper's bounded observed spans, and catalog prompts contain only up to five real titles. Limit free-model calls with a process-local semaphore and timeout, and offload synchronous Relate reads from the async event loop. This prevents one in-flight chat response or graph read from overwriting another in the current service layout. It does not provide a cross-process distributed quota or durable research-job scheduling; those require separately persisted reservations, leases and reconciliation. Search the catalog through bounded Go pagination rather than a browser-loaded full corpus.

## ADR-0024 — Attached-paper explanation through the scientific service

Date: 2026-12-04

Status: accepted for the local research chat slice

Keep paper selection in the authenticated Next.js UI and validate it against an exact tenant-scoped catalog read. Retrieve only observed spans from the private Relate service. The Python scientific service owns the LiteLLM call and OpenRouter key; the browser and Next.js route receive neither key nor unrestricted provider access. Permit only a named `:free` chat model, bound the input to eight spans and output to 500 tokens, require in-range source-span citations, and fall back to retrieved passages when generation is unavailable or rejected. A source-backed explanation remains unverified. Whole-Drive browsing and automatic parsing require separate restricted workers and cannot be inferred from archive metadata.

## ADR-0023 — Bounded local graph projection and exact-span context gate

Date: 2026-12-04

Status: accepted for the local integration

Project existing Mongo observation and document-link outboxes into a persistent Relate read model through a loopback bearer-authenticated service. Reject conflicting immutable identities and replay identical events transactionally. Use a current-user five-minute host trigger with a 25-observation and one-document batch while the durable Go scheduler remains incomplete. Search Mongo text for candidates, then require exact Relate span/version/hash confirmation before compiling context. This is provenance closure for observed source text, not scientific claim verification. Do not interpret task exit success as projection parity or service availability while logged out.

## ADR-0022 — Conservative host trigger for raw paper archive

Date: 2026-12-04

Status: accepted as a local scheduled integration slice

Use Windows Task Scheduler as a host trigger for a small, lease-fenced Mongo archive job while the custom Go research scheduler remains incomplete. Run at most two cataloged arXiv PDF downloads per hour; allow only fixed-host HTTPS redirects, verify PDF magic and bounded size, archive through the existing hash-verified Drive adapter, then record a fenced completion in Mongo. Keep parser execution out of this automatic raw-byte path. Cap raw PDF, daily bytes, recorded total and Mongo storage for the free tiers. Retries use backoff and an explicit blocked state; a task exit code of zero means the batch ran, not that every candidate succeeded. Only source-specific, rights-reviewed resolvers may expand beyond arXiv. This transitional task runs under the current interactive Windows account and is not a production service guarantee.

## ADR-0021 — Scientific source spans precede claims and model context

Date: 2026-12-04

Status: accepted for the manual PDF ingestion slice

Archive original PDF bytes as the source of record. An optional smaller PDF rewrite is a derivative only after matching page count and extracted page text; text equivalence does not prove visual or signature equivalence. Keep PDF bytes out of free-tier MongoDB; store bounded versioned source spans, hashes, page/offset citations, exact catalog-version links and Drive IDs there. Treat lexical retrieval as candidate discovery, then compile bounded model context with mandatory citation closure and explicit untrusted-source labels. Never promote a source span or search score to a verified claim. Parser changes create new immutable extractor versions; searches select the current version while old versions remain auditable. Relate graph projection and hybrid retrieval are subsequent acceptance gates, not inferred from this Mongo index.

## ADR-0020 — Owner-authorized app-owned Drive archive folder

Date: 2026-12-04

Status: accepted for the local integration

Use the existing narrow `drive.file` OAuth grant to create a dedicated `ResearchOS Archive` folder owned by the app's authorized Google account. Find it by an app property before creation so reruns reconcile uncertain outcomes; fail on ambiguous matches. Keep the prior manually created folder untouched. Configure the newly verified folder ID in ignored root `.env`. A labeled storage-test PDF may verify live upload and download hashing, but it cannot be represented as a scientific artifact. Regular Firebase users never connect their Drives; only the trusted server uses the owner's Drive credentials.

## ADR-0019 — Optional Drive archive requires download verification

Date: 2026-12-04

Status: accepted for integration development

Drive uploads operate on already hashed local artifacts. The archive adapter checks folder capability, performs hash-scoped deduplication, uses a resumable-upload session and accepts a remote file ID only after downloading and hashing the stored bytes. Failed or uncertain outcomes preserve the local object and require reconciliation. A read-only check command diagnoses OAuth/folder access without creating a Drive file. The current `unauthorized_client` response blocks live folder verification and uploads. Session resumption, quota monitoring and durable artifact metadata remain gates before production use.

## ADR-0018 — Authenticated reader spreads and explicit source registration

Date: 2026-12-04

Status: accepted for the local UI and discovery registry

Keep authenticated content in the dashboard shell, including the source PDF reader. Present two actual PDF pages per spread and advance by two, with a blank facing page only for an odd final page. Preserve a hidden semantic heading after removing visual page headlines. Register new source entries separately from polling so registration never implies successful ingestion. Enable only RSS candidates supported by the existing parser; Anthropic and Thinking Machines HTML research indexes remain disabled until a restricted adapter is built and verified. Grouped and individual arXiv feeds can overlap, so publication identity/version deduplication remains authoritative.

## ADR-0017 — Bounded graph context and truthful interaction

Date: 2026-12-04

Status: accepted

Permit whole-graph offline search and ranking, but compile each research task's model context from a bounded, provenance-preserving subgraph with required premise closure. Graph metadata alone cannot become a paper's finding; experiment contracts, isolated runs, independent evaluation and linked evidence precede manuscript claims. Until Relate projection and model gateway exist, the AI interaction UI exposes an authenticated deterministic catalog lookup with explicit scope and no model call. Remove the local password login surface now that Firebase email access is the intended entry point. Google Drive folder names or IDs must come from a real configured/verified upload, never an assumption.

## ADR-0016 — Public editorial routes and authenticated dashboard routes

Date: 2026-12-04

Status: accepted

Keep the supplied editorial format for public `/news`, `/research` and `/sources`. Put the authenticated dashboard navigation in one `/dashboard` layout so every dashboard child retains the sidebar, session gate and active-route indicator. Name the process page “Research pipeline” because it shows actual discover/review/run/report counts. Read-only pages may present legacy Go API state with clear unavailable and scientific-status labels during MongoDB migration. Do not infer completed research from queue length or observed publications.

## ADR-0015 — Firebase Auth for local email access

Date: 2026-12-04

Status: accepted for local development

Use the owner's Firebase Web App config for email/password login and registration. Permit any authenticated account in that Firebase project, as requested; do not introduce an invented allowlist. Send the client ID token to a same-origin Next.js endpoint and independently verify its RS256 signature and project claims against Google's public keys before issuing a short-lived signed local session cookie. Keep client Auth in memory and clear it after exchanging the token. Firebase Analytics is initialized from the site layout only in supported browsers. Install modular Firebase App/Auth/Analytics packages directly so unused Firestore dependencies and their high-severity audit findings are absent. This does not implement production identity, tenant isolation or Go API authorization.

## ADR-0013 — Five minute discovery checks retain source cadence

Date: 2026-12-04

Status: accepted

The Windows task checks discovery every five minutes while the user is signed in. Each source is fetched only when its stored due time and retry policy allow it. RSS publication rates are external; a fixed quota of ten genuinely new papers per cycle cannot be guaranteed or fabricated. Existing PostgreSQL publication identity (arXiv ID then canonical URL) and unique version/review constraints remain the functioning deduplication path until MongoDB cutover. The process loop is a portable alternative to the Windows task, not an additional scheduled production instance.

## ADR-0014 — Minimal local dashboard and source PDF reader

Date: 2026-12-04

Status: accepted for local development

The BuilderIO/agent-native MIT app shell/sidebar were inspected only as layout reference; no framework or copied component was installed. A shared local password and signed eight hour HTTP-only cookie protect dashboard and file views; this is not production authentication. Dashboard numbers and queued work come from actual Go API reads. PDF.js renders arXiv source PDFs fetched through a fixed-host, bounded proxy. The 3D page turn is presentation only; source PDFs are not research reports or archived artifacts. Future manuscript editing may use Lexical for structured text and a separate trusted compiler, but cannot be represented as scientific output without linked evidence and review.

## ADR-0011 — Free OpenRouter models are role candidates, not a universal gateway

Date: 2026-12-03

Status: accepted

Use pinned `:free` IDs for research text/vision, code, embeddings, reranking and structured decisions. Record the exact endpoint for each, especially `/api/alpha/decisions` for Decider. A suffix or static list alone cannot authorize a call: dispatch must check current catalog price/availability, provider key, task privacy, quota and budget, then record usage. No fallback may silently select a paid model. Current implementation is an allowlist only.

## ADR-0012 — Bounded legacy-to-Mongo observation migration

Date: 2026-12-03

Status: accepted

Read the legacy publication versions from one repeatable-read snapshot and validate every selected observation before any writes. The migration command is dry-run by default; `-apply` is explicit and bounded by `-limit`. A Mongo transaction pairs an immutable version with a pending graph-outbox event. A separate fenced projector delivers to Relate at least once and reconciles retries. Existing PostgreSQL data is retained for comparison. Full cutover requires checked counts, live transaction tests and API/ingestion migration.

## ADR-0009 — Embedded Relate and guarded projection boundary

Date: 2026-12-03

Status: accepted for the first graph integration

Use official relate-db v1.5.0 in the Python/FastAPI graph service and a persistent `graph.rl` store after the owner chooses the first real import. The service projects metadata-only publication versions idempotently, requires a bearer token for read/write graph operations, and never upgrades catalog metadata to a verified claim. One Relate connection is opened per request operation because the Python client is thread-affine. MongoDB remains the target authority; the graph is a projection and may lag. Current tests use disposable fixture graphs and do not prove production import or outbox delivery.

## ADR-0010 — Provided Decider model is specialized

Date: 2026-12-03

Status: accepted

`perplexity/pplx-decider-v1.3:free` is a candidate structured routing/classification model, not a prose-generating research agent. OpenRouter's model description says it returns typed probabilistic decisions through its Decisions API. No model call was made.

## ADR-0007 — Final architecture override and migration authority

Date: 2026-12-03

Status: accepted; supersedes ADR-0001's PostgreSQL selection and any prior optional graph, Temporal, Azure or Blob choice.

MongoDB replica set becomes authoritative operational storage; RelateDB by Neo4j is mandatory scientific graph storage; Google Drive API v3 is preferred permanent artifact archive with local fallback. Go implements the custom durable scheduler, Python/FastAPI owns scientific intelligence and the graph service, LiteLLM is the gateway, and local VM isolation gates untrusted CPU code. Existing PostgreSQL implementation is preserved as migration source and remains functional only as legacy work. No integration is considered complete from this decision alone. See SPEC.md override and docs/ARCHITECTURE.md.

## ADR-0008 — Landing-page composition

Date: 2026-12-03

Status: accepted

The supplied screenshots determine the public homepage's spacing and visual hierarchy. The site uses ResearchOS-specific masthead and text, centered serif prose and a restrained footer. Functional discovery stays in the API-backed workbench. Build checks alone do not prove visual fidelity; browser review remains required.

## ADR-0001 — PostgreSQL is the authoritative state boundary

Date: 2026-12-03

Status: accepted

Use PostgreSQL transactions for research state, budget reservations, leases, audit events, and the outbox. Graph and workflow systems are projections/orchestrators and cannot independently establish scientific truth or mutate authority. This follows the root contract and makes authorization, tenant scoping, compare-and-swap transitions, and evidence lineage inspectable in one consistency boundary.

## ADR-0002 — Readiness fails closed; liveness remains independent

Date: 2026-12-03

Status: accepted

The control-plane process exits when its initial authoritative-store connection or migration fails. `/health/ready` returns 503 on a failed bounded database ping without returning the driver error; `/health/live` reports process liveness independently. This permits diagnosis without allowing work when authority is unavailable.

## ADR-0003 — No production auth fallback

Date: 2026-12-03

Status: accepted

Development may use an explicit loopback-only token configuration. `LAB_ENV=prod` refuses startup until an OIDC or secure session gateway is implemented. A convenient production bypass would violate server-side authorization and tenant-isolation requirements.

## ADR-0004 — Compose is trusted infrastructure, never a hostile-code sandbox

Date: 2026-12-03

Status: accepted

Docker Compose currently defines PostgreSQL for local development only. It must not execute downloaded or generated research code. Vetted deterministic fixtures may later use the opt-in local worker; arbitrary code remains blocked until hardware isolation is explicitly configured and validated.

## ADR-0005 — Start discovery with approved RSS metadata

Date: 2026-12-03

Status: accepted

Use an explicit two-feed registry for the first importer. It fetches RSS metadata only and leaves feed HTML and linked content untouched. A PostgreSQL transaction lock serializes the local poller. Source validators advance after successful imports so a failed request can be retried. The API uses a fixed local tenant and requires a configured development bearer token or the loopback development default.

## ADR-0006 — Windows daily discovery and version-linked review

Date: 2026-12-03

Use the Windows host scheduler for daily local discovery. The one-shot command stays portable and PostgreSQL remains authoritative for poll state and review work. Register the task under the interactive account so it needs no stored Windows password. The daily workflow queues unqueued feed versions in observation order and records a batch event in the same transaction. The schedule grants authority to ingest metadata and prepare draft review work.

## ADR-0007 — Repository-native frontend for local discovery

Date: 2026-12-03

Use the existing Next.js and Go split in the specification. The landing page builds statically and the workbench renders discovery data on demand through Go. OpenAGS informed the separation of an introduction from a research workbench, and AI Scientist informed the App Router workspace structure. Neither external repository is a runtime dependency. The local frontend keeps its Go viewer token server-side.

