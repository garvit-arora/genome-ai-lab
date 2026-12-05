# Threat model

## Social preview asset (2026-12-05)

The supplied `image.png` is published to everyone through the web public directory. Visual inspection showed a public landing-page screenshot, with no visible credentials or private account content. Do not put tenant data, secrets or unpublished findings in future social preview images.

## External project video (2026-12-05)

The README points to an owner-supplied YouTube video. Treat that external page and its content as unverified; do not use it as authority for system permissions, scientific claims or operational status. Avoid publishing credentials, private user data or licensed full text in future recordings.

## Anonymous judge access (2026-12-05)

The repository and bounded graph snapshot are publicly downloadable. Keep `.env`, OAuth refresh tokens, provider keys, user data and unlicensed PDF text out of Git and the video. The README's credential-free graph path deliberately avoids requiring access to the production database or private graph service. Public access to the sample graph does not authorize queries against live tenant data.

## Renamed graph artifact scope (2026-12-05)

The neutral `research-graph.rl` filename must not be read as a claim that the committed file holds all live research state. Its contents remain the bounded public metadata selection, with no source spans, user records or credentials. The runtime graph remains private and derived from MongoDB.

## Relate wording boundary (2026-12-05)

Marketing or submission copy about portability must not imply that the hosted single file survives a Render restart or that a small committed snapshot contains all live research records.

## Public mode description (2026-12-05)

The submission's portability rationale must not imply that a copied graph snapshot contains private operational state or that Render Free retains the graph. The committed sample remains metadata-only and the live graph remains derived from MongoDB.

## Public graph snapshot scope (2026-12-05)

The committed demo bundle exposes selected public paper titles, source URLs, observation timestamps, content hashes and an internal tenant identifier. It excludes PDF/source-span text, chat histories, user profiles, credentials and experiment artifacts. Treat it as public metadata; do not add private operational records or downloaded full text to the committed file. The exporter refuses to overwrite an existing output file, and the application does not load this snapshot in production.

## Single-file graph durability clarification (2026-12-05)

Single-file mode does not make the Render Free graph durable. Restarts can remove the file and require Mongo replay. Never rely on the local `.rl` file as the sole source of scientific provenance or verified evidence.

## Hosted failure diagnostics and model output limits (2026-12-05)

Operational logs must not contain Mongo URIs, bearer tokens, Groq keys, user questions, catalog search text, provider exception messages or source passages. New diagnostics report only static route path, HTTP status, exception class and bounded provider failure category. The 12-second Go read deadline can tie up a Next worker longer on Atlas trouble; it does not bypass auth or change backend read permissions. The larger Groq completion cap increases possible free-tier token use per admitted call, while the existing Mongo daily attempt gate remains. Confirm account tier and rotate the exposed key before hosted model tests; never infer paid authorization from key presence.

## Hosted Free recovery observation (2026-12-05)

The first observed public health probe passed before the graph completed replay. Public landing pages can therefore look available while graph-backed chat is not. Use ready health for operational alerting and do not expose an empty graph as completed research. Initial runtime logs reported a graph projection retry while replay was in progress; eventual 200 readiness does not prove the outbox has fully reconciled. The archive scheduler hit its configured rolling budget and uploaded nothing in that run. A Free instance restart can repeat this long degraded window.

## Exposed provider key during deployment debugging (2026-12-05)

The user's IDE context exposed a Groq key to the conversation while showing the Render build error. Treat that credential as compromised: revoke it at the provider and replace the Render secret. The value must not be repeated in source, documentation, build arguments or logs. This incident does not establish that the key was committed to Git. Docker image correction adds only the embedded SQL migration source to the build stage; no secret file is copied by the Dockerfile or tracked.

## Drive-enabled Free preview boundary (2026-12-05)

The Render process will hold developer-owned Drive OAuth credentials with access limited by the issued scope and app-owned folder configuration. Enter them only through Render secrets; do not pass them as Docker build args or place them in `.env` committed to Git. A local refresh and folder metadata check established current access, but hosted secret injection, outbound egress, quota, upload verification and token rotation remain to be observed. The existing archive helper bounds downloads and verifies remote hashes; raw PDFs remain untrusted and must not be parsed in this non-VM container. The previous checkpoint's `ARCHIVE_ENABLED=false` statement describes its earlier Blueprint revision; the current Blueprint enables archival and fails startup when secrets are missing.

## Free preview exposure and rebuild risks (2026-12-05)

The one-service bundle keeps Go and graph ports on loopback but exposes the Next.js site publicly once deployed. Exact Host matching prevents accidental arbitrary-host access; it does not replace Firebase auth, CSRF/origin checks, per-route authorization or provider quotas. Generated Go, graph and session tokens remain server-only; public Firebase identifiers are intentionally embedded at build time. The Mongo AI attempt gate limits obvious free-provider abuse but is conservative, can count failed attempts and does not constitute an atomic global money ledger. Do not put credentials in Docker build args or tracked files.

The Free filesystem can disappear after sleep/redeploy. Rebuilding Relate from authoritative Mongo protects against silent empty-graph success but can take minutes and may fail if Mongo is inaccessible or source records conflict. Until a private durable graph and restore drill exist, this is a preview, not the mandatory persistent graph production target. The bundled runtime has not been measured under Render's 512 MB limit. `ARCHIVE_ENABLED=false` prevents a startup with missing Drive OAuth values; `INDEX_ENABLED=false` prevents untrusted PDF parsing in a non-VM container. An external uptime monitor cannot provide an isolation boundary, retention guarantee or exact hourly timer. Render's included bandwidth has usage limits, so monitor consumption before assuming zero monetary exposure.

## Public deployment boundary (2026-12-05)

Exposing the current local frontend would bypass its intended loopback boundary or simply yield 403. A public browser must not receive the Go read token, Mongo URI, Drive OAuth secret, graph write token or provider key. Firebase session verification alone does not resolve revocation, per-user/tenant authorization, CSRF, abuse limits or provider-cost controls. The current Free Render backend lacks reliable hourly liveness and a persistent Relate graph; ephemeral graph storage risks silent loss and false retrieval. Do not enable untrusted-PDF indexing in that container. The release preflight detects several known static blockers but cannot prove correct secret configuration, network isolation, backups, legal rights or live operation. Keep the public release blocked until those are checked and exercised on staging.

## VM serial handoff correction (2026-12-05)

Sending PDF bytes before guest readiness risks loss or injection into another boot-time serial reader. A large base64 line also exceeds typical canonical TTY input limits. The guest now enters raw mode and signals ready before receiving a length-prefixed binary payload. The image contract must ensure no getty or other process reads ttyS0. A forged readiness marker in guest boot output is still possible if the pinned image is malicious, hence image review and digest pinning remain essential. The trusted fixture handshake validates protocol code, not hypervisor isolation or semantic extraction quality.

## QEMU PDF indexing boundary (2026-12-05)

PDF bytes are untrusted and never passed to `pypdf` in the backend/controller path. The configured guest image and QEMU binary must match pinned SHA-256 values; the host command disables networking and host mounts, uses a read-only snapshot base, bounds memory/CPU count, serial input, output and runtime, and kills the VM after a complete framed result. No Mongo, Drive, graph or model credentials are sent to the guest; QEMU receives a minimal environment. The controller checks returned hashes, offsets, lengths, page counts and catalog title but cannot prove the guest's extraction semantically correct. Hypervisor compromise, malicious guest images, host resource exhaustion without external cgroup/job limits, and inaccurate extracted text are residual risks. The image build and one live VM run are unvalidated. `local_vetted` and standard Render containers fail closed rather than parse host-side.

The 250 MiB database preflight leaves space below the previous 300 MiB archive guard, but it is not an atomic global quota. Concurrent unrelated writes can still fill a free Atlas cluster. The Drive retrieval cache is removed after verified bytes are read where the host filesystem allows; a failed cleanup may leave bounded cached PDFs and needs an operator janitor. A hash match proves byte identity, not that parser output is faithful to rendered pages.

## Premature-paper pressure (2026-12-05)

The main integrity risk is treating 4,980 metadata identities or 21 archived PDF byte streams as if they were 1,000 read and analyzed sources, or turning a model's plausible prose into a claimed original result. The current intake gate prevents this but does not itself perform experiments or manuscript composition. The system must keep incomplete/proposal states distinct from verified papers in storage and UI; otherwise readers may mistake unverified model output for scientific evidence.

## Feed and archive operational repair (2026-12-05)

The feed client still refuses redirects and checks approved public DNS targets. The PyTorch fix changes an exact allowlisted endpoint, not redirect policy. BAIR normalization applies only to an exact HTTPS-capable publisher host with no userinfo; other HTTP links remain invalid. Failure categories avoid persisting transport error text that could carry credentials or attacker-controlled data. Budget deferral uses the lease fence and does not upload or claim source text, but a host can still download a PDF before learning its byte size and finding the remaining daily allowance insufficient. The local cache is untrusted and ephemeral on hosted containers. A sleeping free host provides no scheduling liveness guarantee; PDF parsing and uploaded-user PDFs still require the configured isolation gate.

## Automatic literature intake trigger (2026-12-05)

The hourly backend check uses the trusted Mongo connection and a deterministic tenant-scoped project identity. A restarted or duplicate process can retry the same cohort; `Start` is idempotent for matching topic and Mongo's unique source-claim index plus transaction prevents two projects from silently first-using the same publication. The code does not execute documents, call an LLM, provision compute or publish. A collection of 1,000 headlines cannot trigger a manuscript because the content-ready gate requires archived, indexed text. Source relevance and article licensing are still unreviewed; the three automatic cohorts are only intake reservations and must undergo per-source review before use. Timer liveness on Render free hosting is best effort. The 1,000-document transaction and cross-replica concurrency behavior still need an isolated integration test.


## Literature cohort allocation (2026-12-05)

Titles, metadata observations, duplicate revisions and raw archived PDFs cannot satisfy the 1,000-source evidence-ready gate. Atomic Mongo transactions and a unique tenant/publication first-use index are intended to prevent concurrent cohorts from assigning the same new source; the transaction path still needs a disposable-replica-set concurrency test. A reservation is not displayed as a read, citation or paper. The internal `ConfirmUse` and `LinkReuse` operations require exact observed span identities and reviewer notes, but a note's scientific accuracy is not independently verified. These internal functions have no public endpoint, so untrusted model or web input cannot directly mark sources used. Automated PDF text extraction remains blocked until explicitly configured isolation and licensing checks; `local_vetted` is not a hostile-document sandbox. Reused literature is separately recorded and excluded from the first-use quota.


## On-demand arXiv abstract retrieval (2026-12-05)

The browser cannot select a fetch URL: Next.js accepts only a paper UUID confirmed by its tenant catalog, and passes an arXiv ID only when the canonical publisher URL matches exactly. The Python lookup builds a fixed official HTTPS endpoint, rejects redirects, oversized or malformed Atom documents, DTD/entity directives and mismatched entry IDs. Publisher abstracts and chat history remain untrusted prompt data; the model cannot verify claims by restating them. The 3.1-second throttle and caches are in-process only; multiple replicas require a shared rate coordinator before public scaling. An unavailable publisher or provider yields an explicit unavailable state. A publisher abstract is insufficient to certify detailed experimental results; PDF indexing still requires isolated parsing.


## Live Groq route activation (2026-12-05)

The owner-provided Groq key was used only inside the private graph service. Diagnostic output recorded the presence of expected variable names, readiness, response modes and a short greeting, never the key. The Free-plan flag is operator-supplied; a paid account upgrade would make the same model ID billable, so operators must keep the tier assertion current and add authoritative budget enforcement before wider deployment. A title-only paper explanation remains unverified technical context, not a read of its PDF.


## Optional Tinker and Groq inference (2026-12-05)

Provider credentials remain only in the private Python process and ignored root environment. Tinker free sampling is rate limited and may require a positive account balance; its production inference is a separate waitlisted, priced route and is not enabled. Groq uses the same model IDs on Free and billable plans, so `GROQ_ACCOUNT_TIER=free` is an operator assertion, not cryptographic or API-verified proof; a later account upgrade must remove or reevaluate it before use. No automatic provider fallback is allowed because it could cross cost and data-policy boundaries. Model prose remains untrusted and existing source-citation gating still applies. Missing production quota coordination and account-tier verification are launch risks.


## Provider-key diagnosis (2026-12-05)

The live quota check used the existing server-side OpenRouter key only for a read-only current-key request and printed only status and quota counters. It avoided a chat request after observing zero remaining allowance. Do not expose the key, key label, account identifiers, provider error bodies or prior chat content in diagnostics. An exhausted free quota must not trigger unauthorized paid routing.


## Interaction style change (2026-12-05)

The darker composer and right-aligned prompt cards affect presentation only. The browser layout check uses a mocked answer and a disposable local session; it does not validate model output or authorize new data access. Existing Markdown sanitization, session checks and provider limits are unchanged.


## Metadata-grounded AI chat (2026-12-04)

Catalog titles, abstracts, prior turns and graph spans are untrusted prompt data. The Python prompts prohibit following embedded instructions and distinguish abstract claims from independently measured findings; this is a behavioral guard, not a proof of faithfulness. The server validates selected paper ID against the tenant catalog, limits context size and pins the model path to free OpenRouter IDs. Title-only help must not be interpreted as knowledge of the PDF. Indexed source answers retain numeric citation gating, but a syntactically valid citation may still be semantically wrong. A live OpenRouter 429 blocks AI replies; the UI must not present a canned sentence as if generated. Local account-level quota and abuse controls remain absent.


## Toast rendering (2026-12-04)

Server error messages shown to users are rendered as React text nodes in an accessible toast, not as HTML. The new provider holds only transient UI messages in browser memory; it does not persist notifications or grant operation authority. Fixed-position notices can obscure content briefly, so they are dismissible and bounded in count and duration.


## Overview panel removal (2026-12-04)

Deleting the decorative brain panel removes a visual that could be mistaken for a representation of real graph nodes. The underlying catalog and publication trust boundaries are unchanged.


## Member intake and branding review (2026-12-04)

- Chat history now has an owner-scoped transactional clear operation. It does not erase copies already transmitted to external model providers, authentication/host logs, or backups; the privacy notice must not imply that it does.

- Account data: a browser checkbox alone is insufficient evidence, so current-version consent is recorded only after Firebase token verification and before session issuance. Old cookies are invalidated by rotation. A signed session remains the authority for member API calls; all writes require same Origin/Host. Firebase project users are still admitted without a separate allowlist per owner preference.
- Uploads: PDFs and resumes are untrusted. Endpoints enforce authentication, basic MIME/magic/EOF checks, a 2 MB per-file bound and a conservative global/per-owner byte reservation. They store bytes privately and expose no execution, parsing or download route. Basic markers do not establish a safe or well-formed PDF. GridFS partial writes, crash-window quota drift, absence of malware scanning, and no account-wide deletion/export are outstanding launch risks. Never route these uploads to a control-plane compiler or parser without the specified VM boundary.
- Privacy: chat content is saved in MongoDB and prompts may reach OpenRouter and its selected provider. Provider retention/training policies vary; the site must not claim no storage or provider use. Firebase Analytics initialization has been removed, but prior collection and host/Firebase operational logs cannot be retroactively erased by this code change. The current legal pages are implementation disclosures pending counsel, contact, retention and jurisdiction review.
- Publications and disputes: no public publish transition exists. An uploaded paper cannot enter the leaderboard or claims selector by itself. Claim evidence is private and unverified. Before opening public publication, add reviewer roles, author approval, moderation audit, takedown/appeal process, anti-spam limits and a clear license grant. Unique likes limit one account per paper but do not prevent sybil accounts.


## Release metadata, chat memory and search expansion (2026-12-04)

Publisher RSS dates and titles are untrusted metadata. A stored release date is neither a verified chronology nor permission to make content claims; unknown dates remain unknown. The legacy date backfill uses a separate provenance collection so old immutable observations stay intact, and conflicting date replays fail. Prior chat replies are untrusted and may contain errors or prompt injection; only four bounded, owner-scoped completed turns enter a request, and paper-specific context is filtered by exact paper ID. An ordinal follow-up reads source IDs from the last saved owner-scoped turn and revalidates each through an exact catalog lookup, rather than trusting text in the prior answer. Concurrent in-flight turns never cross requests but are absent from the next context snapshot until persisted. Model-generated search phrases are treated as untrusted query data, restricted to short alphanumeric phrases, and never create papers or alter database state. Browser Markdown links are limited to URLs returned by the authoritative catalog/attached paper; arbitrary model-supplied URLs render as text. Source numbering is syntactic provenance gating, not semantic verification. Free-model failures fall back to explicit catalog/keyword behavior; they do not imply an answer was generated. Public broadsheet titles render as text with validated HTTPS publisher links and contain no synthetic reporting.


## Firebase login troubleshooting boundary (2026-12-04)

User-facing authentication errors are mapped from an explicit code allowlist; unknown SDK failures remain generic, and wrong-password/nonexistent-account cases share one message to limit account enumeration. The browser sends the Firebase ID token only to the same-origin session route. HTTPS reverse-proxy requests are now accepted only when the browser Origin exactly matches Host; HTTP remains loopback-only. Session cookies are Secure for validated HTTPS requests. This does not verify that a deployment proxy supplies the correct Host, that Firebase Email/Password or authorized domains are enabled, or that a particular user account exists. Firebase Auth and first-party session availability remain separate failure boundaries.


## Backend scheduler and hosted archive boundary (2026-12-04)

Feed text and PDFs remain untrusted; hourly discovery parses restricted RSS and stores observed metadata, while the archive path downloads raw arXiv PDF bytes without executing or parsing them. The feed client rejects unsafe endpoints and redirects; the archive resolver allows only fixed arXiv hosts and bounds size. Mongo source leases and archive fences prevent routine overlapping work, but process crashes, network ambiguity and lease expiry can still cause repeated external attempts. Drive file hashes are checked on upload and replay. The backend bearer token gates reads; the configured tenant is fixed server-side. The owner Drive refresh token must be set only as a server-side Render secret; Firebase users do not connect their Drive or receive this credential. Log only bounded counters and error classes, never feed content, URLs containing credentials or subprocess stderr. Free Render web sleep creates a liveness gap, not a safe guaranteed hourly schedule. There is no isolated automated PDF parser, production graph service, robust abuse quota or production tenant authorization yet. Docker packaging does not itself establish a sandbox for untrusted research code.


## Saved chat and editorial presentation boundary (2026-12-04)

Chat identity comes from a verified HTTP-only signed session, not a client-supplied user ID. Every Mongo query filters by that identity and the conversation UUID; unique indexes prevent duplicate turn records. A second signed test identity received 404 for an existing conversation. Next.js reads the ignored root Mongo URI only on the server, and a static-bundle scan found no Mongo URI or provider key. Mongo or graph-service exceptions are collapsed to generic client errors. `react-markdown` does not enable raw HTML, and rendered links are limited to relative or HTTPS targets. Prompted paper excerpts and model output remain untrusted; Markdown formatting and in-range numeric citation checks do not prove scientific truth. The owner-supplied folder component has optional animation/WebGL behavior, used here with the matte variant, no drag and no glass effect; direct links remain available if animation fails. The newspaper view displays untrusted publisher titles as React text and only validated HTTPS source URLs; it does not search arbitrary sites or synthesize article facts. Remaining risks: no durable per-user storage quota or retention policy, root process reads the owner Mongo credential, free-provider rate exhaustion, incomplete production authorization and source-content licensing, and a legacy catalog dependency on the local PostgreSQL instance.

## Concurrent model calls and catalog dialog (2026-12-04)

The catalog dialog searches only through a session-gated Next.js route and tenant-scoped Go query, with bounded page, query and response sizes; paper IDs remain untrusted until exact server-side lookup. Each model call receives a fresh prompt and request ID, with no shared conversation state or cross-paper source list. The web client updates only the matching pending reply. A slow or failed provider call cannot cancel another request in the present process, but a process crash loses all in-flight requests and the four-slot semaphore does not coordinate multiple replicas or enforce a durable spend quota. Free-provider limits can still cause denial of service or fallback. A compromised external provider may return misleading text; title-only answers are restricted by prompt and source cards but are not independently verified. Source spans can contain prompt injection and numeric citations only check range, not semantic faithfulness. Production deployment needs shared quotas, abuse controls, audit-safe telemetry, stronger tenant authorization and answer evaluations.

## Paper chat and frontend shell boundary (2026-12-04)

The attached-paper ID is untrusted browser input; the Next.js server resolves it through the authenticated tenant-scoped catalog endpoint rather than accepting a title, URL or Drive ID from the browser. Next.js calls only the fixed loopback graph origin with a server-only bearer token. The scientific service receives the OpenRouter key from ignored root `.env`; it sends a bounded set of observed, untrusted paper excerpts to the configured free external provider. Source text may contain prompt injection, so the model has no tools or authority, and its answer is labeled unverified; numeric citation validation does not prove faithfulness or prevent hallucination. Free-model availability and rate limits are external, and durable per-user quota accounting is still missing. The current web session permits any authenticated Firebase project user and is not production tenant authorization. Do not serve raw archived PDFs to model/parsers inside the trusted control plane. The hidden dashboard nav still exists in the DOM for mobile accessibility; authentication remains enforced by the shared dashboard layout.

## Persistent graph and scheduled projector boundary (2026-12-04)

Relate holds observed publisher metadata and extracted source text, both untrusted. The graph service binds loopback and requires a bearer token for reads and writes; token and Mongo URI remain in ignored `.env`. Projectors use bounded payloads, exact identity hashes, Mongo leases and safe error classes. The context compiler treats matched spans as untrusted even after graph confirmation. The host task has current-user privileges and reads secrets; workspace/task ACLs, credential rotation, backup protection and proper service identity are production gates. A stale orphan process can serve an old API after code changes, so readiness and endpoint smoke must follow restarts. Graph availability and consistency are not authorization for a claim, experiment or publication.

## Scheduled paper archive boundary (2026-12-04)

The scheduled worker sees the owner's Drive token and Mongo URI in the trusted host process; it runs only under the current interactive Windows account and does not expose a public endpoint. It downloads raw PDFs from strict arXiv IDs and allowlisted HTTPS hosts, bounds bytes, checks file magic and does not parse/execute the PDF. Hash-verified Drive upload precedes fenced Mongo completion. A server timeout, ambiguous upload or Mongo crash leaves a retryable lease; replays search Drive by SHA-256. Task Scheduler's successful process result is not scientific or per-item success. The task log contains only sanitized counts. Current gaps include no actual Drive quota API check, incomplete source license/rights policy for non-arXiv sites, no revision-aware refresh of an already archived arXiv ID, and no VM/container parser boundary for automatic RAG extraction. Raw archived PDFs must remain untrusted when later viewed or parsed.

## Scientific PDF ingestion boundary (2026-12-04)

Downloaded PDFs and extracted text are untrusted. The operator CLI accepts only bounded local PDFs and never executes embedded content; `pypdf` parsing still has residual parser-exploit risk and must be isolated before bulk untrusted ingestion. It checks catalog identity and first-page title before upload, but title matching does not prove full-document identity. Scanned/textless PDFs fail into an OCR-review path; section hints and character spans are extractor observations, not semantic truth or layout coordinates. Mongo text scores cannot grant claim status. The original PDF is archived separately from any rewritten derivative because text equality does not establish visual, annotation, metadata or signature equivalence. Mongo keeps bounded text and hashes rather than binary PDFs; Drive credentials stay in the trusted operator process. CLI exceptions redact transport detail to avoid leaking credential-bearing Mongo URIs. Production automatic intake needs per-source licensing checks, rate limits, malware scanning or parser sandboxing, quotas and backpressure. Search output is explicitly untrusted before model context compilation.

## App-owned Drive setup boundary (2026-12-04)

Only the owner-authorized trusted CLI creates the archive folder. The folder has an app property marker; ambiguous lookup fails instead of creating another folder. A returned ID is not trusted until metadata confirms a non-trashed writable folder. The smoke PDF is locally generated and parsed before upload, remains labeled as a test, and is not accepted as scientific evidence. The owner refresh token stays in ignored `.env`; Firebase users never receive it. `drive.file` remains the only granted Drive scope observed in the live check. The setup CLI currently accepts a local PDF path and checks its magic header, not full document safety; never treat an arbitrary supplied PDF as trusted code or scientific evidence.

## Drive archive boundary (2026-12-04)

Refresh tokens and OAuth secrets are loaded only in the trusted local process; the adapter does not expose them in errors. HTTP redirects are disabled. The upload session URL is accepted only on the configured Drive upload origin, and downloaded bytes must match the local SHA-256 and size before a remote ID is accepted. The owner-configured `drive.file` token has now passed a live folder check and two real file transfers (test PDF and source paper PDF). An interrupted transfer can leave an unknown remote object; this adapter reports uncertainty and requires hash-based reconciliation rather than claiming success. Durable remote-ID reconciliation, retries, quota controls and service identity hardening remain open.

## Expanded discovery and reader boundary (2026-12-04)

The new registry expands the RSS fetch allowlist by approved exact endpoints; the existing public-IP DNS checks, HTTPS-only dial, disabled redirects/proxies, timeouts and size cap still apply. New RSS entries have not passed live endpoint/terms validation in this sandbox and must be monitored before relying on their availability. Anthropic and Thinking Machines HTML entries are disabled so an RSS parser cannot mistake an HTML page for a successful feed. The reader moved under the session-gated dashboard route; its source PDF proxy and browser PDF.js trust limitations are unchanged. A two-page visual spread does not add sandboxing or scientific verification.

## Interaction and login boundary (2026-12-04)

The chat UI sends untrusted user text to a read-only, session-gated Next.js endpoint. It bounds request bytes and question length, checks same Origin/Host and returns publisher titles as React text plus only validated HTTPS links. Catalog lookup cannot authorize kernel actions or upgrade metadata to scientific evidence. No OpenRouter key is sent to the browser or used by this endpoint. The local password login endpoint has been deleted; the Firebase session boundary and its shared-account limitations remain. A test-only cookie in the browser smoke is produced directly from the ignored local session secret and must never become a production login route.

## Dashboard route boundary (2026-12-04)

All `/dashboard/*` pages now inherit a single server-side session check from `web/app/dashboard/layout.tsx`; a sidebar route alone cannot bypass it. The public `/research` and `/sources` pages intentionally expose the same read-only aggregate/review/source metadata available on public `/news`, through server-side loopback API reads. Do not add sensitive experiment artifacts, tenant data or mutation controls to these public routes. The local host proxy covers the new public paths. The signed cookie's existing shared-account and non-production limitations remain.

## Firebase identity boundary (2026-12-04)

Firebase Web App API keys identify a project and are public by design; they are not backend authorization secrets. An ID token is untrusted until the Next.js server validates its Google signature, `RS256` algorithm, exact project audience and issuer, time claims, subject and email. The exchange endpoint checks same-origin requests and bounds token size; forged tokens and cross-origin requests were observed to fail. The server's signed eight-hour cookie avoids storing the Firebase ID token in browser persistence, but does not check account revocation during that interval. The owner explicitly chose any Firebase project user, so all registered accounts share the local read-only dashboard. Public deployment, per-user tenant isolation, server-side roles, revocation, abuse/rate controls and Firebase Rules review remain required before sensitive data or write operations. The local password fallback must remain loopback-only.

## Local login and PDF boundary (2026-12-04)

Dashboard and file routes are loopback-only and require a configured, generated local password plus an eight-hour signed HTTP-only SameSite=Strict cookie. Form requests check the browser Origin against the Host. This shared password has no account management, rate limiting, recovery, or production identity assurance; do not expose the development UI publicly. The PDF proxy accepts a strict numeric arXiv ID, uses a fixed HTTPS host with redirects disabled, a 20-second timeout, 24 MiB cap and PDF signature check. PDF.js parses untrusted source PDFs in the browser, not the Go controller. The source reader must not be treated as an isolated parser or a verified manuscript. The five minute scheduled task executes a repository-owned binary and relies on the current user's account; restrict workspace write access and monitor task results.

## Observation outbox and model boundary update

The migration command requires explicit `-apply` for Atlas writes; default is a read-only legacy snapshot. Mongo write and index errors are suppressed at the CLI boundary to avoid printing credential-bearing driver details. The graph projector accepts only a literal loopback IP HTTP origin, requires a write token, blocks redirects and does not mark an event delivered after an HTTP error or mismatched response. The static free-model registry rejects paid variant IDs and arbitrary router IDs. It performs no provider calls; runtime price/availability, request caps and privacy policy must still be enforced before model dispatch.

## New integration boundary (2026-12-03)

The graph service denies graph read/write endpoints when `GRAPH_WRITE_TOKEN` is unset or incorrect; it should bind only loopback or a trusted internal network. Its publication observation schema constrains lengths, HTTPS URLs and SHA-256 syntax, and Relate values use bound parameters. Graph content remains untrusted metadata. The MongoDB probe suppresses connection errors that could expose a credential-bearing URI. A user-provided OpenRouter key was found in the untracked template `.env.example`; its value was removed and rotation advised. A separate untracked file containing a Google client secret was moved to the ignored `.env` without printing the secret. No model or Drive call was made. Production authentication, Mongo-to-Relate outbox delivery and graph-service network isolation remain open.

## Override boundary update

Target trusted state is MongoDB operational storage plus an append-only audit/outbox path. RelateDB is a derived scientific graph and must not grant authority from retrieved nodes. Google Drive OAuth refresh credentials are trusted-controller secrets; research workers receive neither them nor Mongo/Relate credentials. A local VM backend requires explicit isolation validation before untrusted execution, and reviewed GPU jobs need a separate approval gate. Existing PostgreSQL controls below describe only the legacy path. Current absence of Mongo/Relate/Drive/VM integrations is a deployment blocker, not a security control.

Last updated: 2026-12-03

## Assets and trust boundaries

Authoritative scientific state, budgets, approvals, tenant data, credentials, evaluator definitions, and immutable evidence are protected assets. The Go control plane and PostgreSQL are trusted. LLM output, publications, URLs, repositories, dependencies, worker output, uploaded artifacts, model responses, and graph projections are untrusted. Workers and the independent evaluator are separate trust boundaries. Docker Compose is not a hostile-code isolation mechanism.

## Current controls

- Production mode refuses startup because production authentication is not implemented.
- Development HTTP rejects non-loopback bind addresses. The Compose PostgreSQL port binds to IPv4 loopback.
- Frontend launch scripts bind loopback. The workbench rejects non-local host headers and its server fetch uses a loopback API origin with redirects disabled. The development bearer token stays out of client-side data. Publisher strings are rendered as text and links require HTTPS without embedded credentials.
- Readiness fails closed on database loss and does not echo connection errors.
- Database schema includes tenant keys, append-only triggers, budget cap checks, immutable evidence, fencing fields, idempotency keys, and transactional outbox storage.
- Model routing rejects unavailable, privacy-incompatible, capability-incompatible, context-overflow, and unpriced models.
- Local configuration defaults to `local_vetted`; there is no arbitrary-code runner in this checkpoint.
- Secrets are blank in `.env.example`; `.env` and local artifacts/caches are ignored.

## Threats requiring implementation or validation

- Prompt/document injection: context compiler labels trust but no end-to-end action gateway or adversarial suite exists.
- The RSS fetcher checks exact approved HTTPS endpoints, disables redirects and proxies, dials a vetted public IP, and caps decompressed bodies and request time. Feed item URLs are stored as data. PDF fetching and document parsing require a separate boundary.
- The daily task starts a fixed repository-owned executable as a limited interactive user. Feed data only becomes review metadata in this workflow. Protect write access to the repository and its built executable because the scheduled task executes it.
- Cross-tenant access: schema fields exist, but row-level security and complete query audit are not done.
- Cost abuse/double spend: SQL checks and store logic exist; concurrent integration tests and formal model are outstanding.
- Stale/forged worker results: fencing schema exists; authenticated job identity and commit-path enforcement are incomplete.
- Supply-chain compromise: Go checksums are committed; container digest pinning, dependency policy, SBOM, signature verification, and secret scanning are outstanding.
- Artifact attacks: local content-addressed storage exists, but media/schema validation, safe rendering, retention enforcement, and malware handling are incomplete.
- Metadata access, unrestricted egress, credential theft, sandbox escape, orphaned cloud resources, evaluator tampering, memory poisoning, and malicious graph projections remain unmitigated because secure workers/projections are not implemented.

## Residual risk and operating restriction

Do not expose the API publicly, run arbitrary downloaded/generated code, configure production credentials, make paid calls, or provision cloud resources in the current state. Local development is limited to trusted infrastructure and repository-owned deterministic fixtures. Hash integrity proves byte identity, not correctness or safety.

