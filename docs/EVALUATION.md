# Evaluation protocol and record

## Social preview metadata check (2026-12-05)

The owner-provided PNG was visually inspected and measured at 1893×942 pixels and 136,202 bytes. `npm.cmd run typecheck` and `npm.cmd run build` both exited 0. The generated `.next/server/app/index.html` contains `og:image` and `twitter:image` with the absolute `/image.png` URL, dimensions and `summary_large_image`. The first live probe still saw old HTML and a 404 for `/image.png`; after Render updated, the public landing HTML contained `og:image` and `/image.png` returned HTTP 200, `image/png`, 136,202 bytes. Discord card rendering and cache refresh were not measured.

## Project video link (2026-12-05)

The owner supplied `https://youtu.be/UkeXwGhJWvw`, now linked in the README. A direct YouTube request could not connect from this environment, and the web fetch did not expose the video. Video duration and playback were not measured; they remain manual submission checks. No code test was needed for this Markdown link; `git diff --check` was run.

## Public submission audit (2026-12-05)

Unauthenticated requests to the GitHub repository, API and raw README returned 200; the API reported `private=false` and default branch `main`. The committed `.rl` downloaded anonymously with 57,344 bytes. Relate v1.5.0 returned bounded real paper/source rows from that file. `python -m unittest scientific.graph_service.test_store scientific.graph_service.test_app -v` passed three tests using real Relate, including projection replay and an authenticated FastAPI graph read. `git diff --check` passed. A clean anonymous clone of pushed commit `8e572cf` with credential prompting disabled succeeded; the exact README read-only query, run from that clone, exited 0 and returned ten real publication/source rows. A 90-second script was written, but no video was recorded or duration measured.

## Research graph artifact rename (2026-12-05)

The committed Relate snapshot and exporter were renamed without changing graph content. A read-only query at `data/research-graph.rl` returned 12 `OBSERVED_IN` relationships; SHA-256 matched the prior file (`AA732C5775F6B51C49E8FCD80703ED44AC5DDA988DEB52A77831BB731962D47F`). The old path is absent, Python exporter compilation and Git whitespace check passed. No graph writes, model calls, hosted deployment or scientific tests were involved.

## Relate rationale copy edit (2026-12-05)

The README mode rationale was changed to describe portability and inspection without “demo.” This was a documentation edit only; no Relate query, graph write, deployment or scientific test was run.

## README submission consistency (2026-12-05)

The README now has an explicit “How it uses Relate” section matching the single-file choice and the judge artifact path. This was a text consistency update only; no new graph, experiment or hosted runtime test was run.

## Judge graph artifact check (2026-12-05)

`relate --version` returned 1.5.0. A read-only ontology lookup returned null, so `db.schema.nodeTypeProperties()` and bounded label/source queries were used to inspect the local graph before export. `python -m scripts.build_demo_graph --source graph.rl --target data/demo-graph.rl` reported 12 publication versions, six sources and zero spans. A subsequent read-only CLI query of the saved file independently returned 12 `PublicationVersion` and six `Source` nodes, with real publication title/source rows. The file size is 57,344 bytes. The source operational graph was not modified. This establishes a queryable repository artifact, not production durability, paper-content indexing or scientific findings.

## Relate mode documentation check (2026-12-05)

`graph.rl` in the local workspace was inspected as a file, not a directory; `scripts/render_start.py` configures `/app/.local/graph.rl`. The READMEs now call this single-file mode and explicitly distinguish Render's ephemeral file from persistent graph storage. No graph mutation or runtime benchmark was performed for this documentation edit.

## Dashboard and AI availability correction (2026-12-05)

The live site readiness probe was first 503 (`backend=true`, `graph=false`) and later 200 (`backend=true`, `graph=true`) during the owner's reported dashboard/chat failures. A read-only Atlas handler test measured summary at 417 ms and returned 4,995 publications and 7,069 versions; it also passed 14-day timeline and 50-item review checks. This local timing does not prove the cause of Render's intermittent 3-second request failure. Targeted Go discovery tests and vet, 18 Python graph tests, Next typecheck and production build, and Firebase auth tests passed after raising the private read deadline and adding sanitized diagnostics. Groq tests assert low reasoning effort and a 2,048-token completion cap; they mock the provider and are not a live Groq answer. Revision `0f370ee` was pushed; readiness temporarily returned 503 during the graph rebuild, then 200 with both components true. The owner's “Hi” request during the degraded interval received an AI-unavailable fallback. No authenticated post-readiness AI reply or dashboard count has yet been observed.

## First hosted response (2026-12-05)

Owner-supplied Render logs showed successful image export and service deployment after the Dockerfile correction. Direct HTTP probes of the supplied hostname returned 200 for live health, landing, login, news, sources and research routes. Readiness first returned 503 with `backend=true, graph=false`; runtime logs showed Mongo-backed graph replay progress through 5,500 versions. A later readiness probe returned 200 with both backend and graph true. An unauthenticated `/dashboard` HEAD request redirected 307 to `/login`. Backend runtime logs showed one early graph projection cycle incomplete during replay and a bounded archive cycle with `archived=0`, `failed=0`, `blocked_by_budget=true`. These are hosted HTTP and log observations, not an authenticated workflow or scientific result. No hosted AI answer, Drive upload, exact hourly scheduler run, full graph version count, memory peak or cold-restart repeatability has been measured.

## First Render Docker build failure and local correction (2026-12-05)

The owner-provided Render log shows `go build` failed because `github.com/ailab/researchos/migrations` was absent from the Go build stage; other concurrent stages were canceled. After adding the missing copy directive, targeted Go command/ingestion tests passed and a local `GOOS=linux CGO_ENABLED=0 go build -trimpath -o .local/render-backend-linux ./cmd/backend` emitted a 15,677,649-byte binary. A Dockerfile/package-presence check passed. CI now builds the exact `go-build` Docker stage, but that job has not run yet. Fix commit `b9418c6` was pushed to `main`. The full Docker image was not built locally because the daemon is unavailable, and no later Render build result is yet known. A direct public `/api/health/live` probe timed out after 20 seconds; the web tool could not access the URL. No scientific outcome was measured.

## Git and Drive preview follow-up (2026-12-05)

The initial source commit `fac32b134c4bfa349904af652b7821a72aa5347b` was pushed to `main` and confirmed by remote head lookup. A local read-only `go run ./cmd/drive-check` refreshed the configured OAuth token and inspected the app-owned archive folder as writable; it did not upload a PDF. The Blueprint now requests the four Drive values as secrets and enables bounded raw archival. These observations supersede the preceding checkpoint's “no GitHub push” and `ARCHIVE_ENABLED=false` state. Render build, memory fit, hosted login/chat/archive and sustained scheduling have not been measured. No scientific paper or verified claim was produced.

## Free Render preparation and real review/graph integration (2026-12-05)

The local read-only Atlas test of the Mongo API returned 14 timeline days and 50 recent review tasks. Review migration dry-run found 7,063 missing tasks; first row-at-a-time write timed out after 3,572 durable inserts, bounded bulk retry inserted 3,491, and final dry-run found zero missing. Atlas `dbStats` before backfill showed 4.48 MiB storage plus 3.27 MiB indexes; no post-backfill storage total was measured. A disposable Relate replay from live read-only Mongo completed 7,063 catalog versions and 50 source spans in 158.7 seconds after switching to 100-version transactions. The prior per-record replay was interrupted after more than three minutes and is not a pass. The disposable store was removed by its temporary-directory context. These are engineering integration observations, not independent scientific evidence.

`go test -count=1 ./...`, `go vet ./...`, `go build ./cmd/...`, 18 graph-service unittests, Firebase token and upload-validation tests, two host-policy tests, Next build/typecheck, Python compileall, and YAML parse passed locally. The Docker engine was unavailable, so the image and 512 MB runtime fit are untested. No GitHub push, Render deployment, hosted authentication or hosted model response was observed at this checkpoint. No newly generated scientific paper, claim verification or benchmark result exists.

## Release audit and Mongo timeline check (2026-12-05)

The offline release preflight returned `ready=false` with nine blockers; this is an engineering audit, not a live hosted test. The new timeline handler compiled and passed full `go test -count=1 ./...`, `go vet ./...` and `go build ./cmd/...` with workspace-local Go cache. Frontend production build and sequential TypeScript check passed. Python preflight compilation passed. The optional live read-only Mongo timeline test could not reach the Atlas primary within the eight-second ping deadline and failed; no live timeline count or dashboard integration is claimed. The already-running local frontend, backend and graph health URLs returned 200, but the backend was not restarted with this code. Docker image construction was unavailable because the Docker daemon is absent. No scientific result, new paper, deployment or benchmark was produced.

## VM handoff regression (2026-12-05)

`python -m unittest discover -s scientific/document_ingest -p 'test_*.py' -q` passed 16 tests, including a trusted PDF fixture sent through the full ready/length/raw-bytes/result host/guest subprocess protocol, result tampering rejection, no-VM fail-closed and storage guard. `python -m compileall -q scientific/document_ingest` passed. Targeted `go test -count=1 ./internal/storage ./cmd/backend ./cmd/drive-get` and matching `go vet` passed. The real `index_scheduler --check` exited with `IsolationUnavailable`, so no live VM run, Mongo index mutation or new paper was measured. Earlier dry-run found two eligible archived records; this result was not remeasured after the protocol change because eligibility selection did not change.

## Archive-to-index integration seam (2026-12-05)

The live read-only index dry-run reported two eligible archived arXiv PDFs, zero indexed and zero failed. The new Drive retrieval helper fetched one previously archived 821,284-byte PDF and matched the stored SHA-256 and size; the bytes were not parsed. The local VM preflight failed with `IsolationUnavailable` as expected because QEMU and KVM are unavailable. Python document-ingest tests used the repository-owned `smoke.pdf` fixture to exercise guest serial framing, bounded host validation, tamper rejection, exact catalog matching and fail-closed no-VM behavior. Go storage tests cover verified retrieval, corrupt Drive bytes and a tampered local cache. No actual VM, end-to-end real PDF extraction, Mongo index transaction, Relate span projection, quality benchmark or new scientific paper was measured in this checkpoint.

Full checks passed: `go test -count=1 ./...`, `go vet ./...`, `go build ./cmd/...`, `python -m unittest discover -s scientific/document_ingest -p 'test_*.py' -q` (14 tests), `python -m compileall -q scientific/document_ingest`, and `npm.cmd run typecheck` plus `npm.cmd run build` in `web`. No disposable replica-set transaction or production VM test was run.

## Indexing path diagnosis (2026-12-05)

Read-only source inspection found no call from the backend scheduler to `prepare_pdf`, the document-ingest CLI, or a VM parser worker. The archive scheduler writes `paper_archives`, while manually invoked ingest writes `research_documents` and spans. `WORKER_ISOLATION=local_vetted` was observed in ignored local configuration; no hardware-isolated parser implementation was found in production code. This is a code-path diagnosis, not a live extraction test. Zero new papers were indexed or generated in this check.

## First-paper readiness audit (2026-12-05)

The default read-only `go run ./cmd/research-intake` reported 4,980 distinct catalog article/paper identities, 2,489 arXiv papers, one indexed distinct source, one unused indexed source, no reserved or used sources and zero startable 1,000-source projects. This is an operational count, not evidence of a new finding. No manuscript, experimental run, independent verification or model call was performed in this audit. The first-paper acceptance test remains unmet.

## Feed and archive repair check (2026-12-05)

Read-only live Mongo audit: database `dataSize=8,065,223`, `storageSize=4,694,016`, `indexSize=3,493,888` bytes; 21 completed raw archives totaling 66,802,445 bytes within the preceding 24 hours; six retries. The configured daily archive cap is 67,108,864 bytes, leaving 306,419 bytes before another PDF. The old worker had recorded budget rejections as `RuntimeError` retries, so the new deferral path was verified by a unit test, not yet by a live post-cap cycle. Actual Go `ingestion.Fetch` before repair: Microsoft 10 items, PyTorch HTTP 301, BAIR invalid item link. After repair: all three returned 10 items. The replacement backend startup log showed one source, 10 processed, 10 inserted, zero failures, and health HTTP 200. These are feed metadata observations, not verified research outputs.

`go test -count=1 ./...`, `go vet ./...`, `go build -o .local/bin/research-backend-production-check.exe ./cmd/backend`, Python document-ingest unittest discovery (8 tests), graph-service unittest discovery (17 tests), `npm.cmd run typecheck`, `npm.cmd run build`, `npm.cmd run test:auth` and `npm.cmd run test:uploads` in `web` all passed. Tests include malicious BAIR HTTP host/userinfo rejection and budget deferral preserving attempt allowance. No hosted deployment, full feed sweep, Drive upload, 1,000-source Mongo transaction, rights-reviewed isolated PDF extraction, held-out answer-quality test, independent experimental measurement or manuscript generation was run in this checkpoint.

## Automatic intake trigger check (2026-12-05)

`go run ./cmd/research-intake -auto-check` against the live tenant reported 4,970 distinct catalog sources, including 2,489 arXiv papers; one indexed content-ready source, zero reserved/used, zero startable projects, zero created automatic cohorts and three waiting cohorts. After rebuilding and restarting the local Mongo backend, `/health/ready` returned HTTP 200 and its startup log recorded the same threshold state. No manuscript or research result was generated. Targeted and full `go test -count=1 ./...` and `go vet ./...` passed; frontend TypeScript typecheck and production build passed. This observes the no-write shortage branch only. The real 1,000-source transaction, repeated-start idempotence under concurrent replicas, source-content relevance, source-use review and manuscript quality have not been integration-evaluated.


## Research intake eligibility audit (2026-12-05)

A read-only tenant-scoped Mongo audit observed 7,043 publication observations, 2,489 distinct arXiv papers, 21 completed raw archives, two indexed document versions for one distinct paper and 99 source spans across those versions. The first `go run ./cmd/research-intake -start -topic 'Efficient AI inference and retrieval systems'` attempt returned a blocked exit status and reported one unused indexed paper, zero reservations, zero used papers and zero startable 1,000-paper projects. No source was marked used and no project or manuscript was created. Targeted and full `go test -count=1 ./...` plus `go vet ./...` passed; `web/npm.cmd run typecheck` passed. Unit tests verify exact quota, deduplication and invalid review input rejection; live transactional reservation, reviewer marking and reuse were not exercised because the real eligible pool is short and a disposable replica set is not configured. A thousand citations alone will not be treated as scientific quality; later acceptance needs relevance, source-span correctness, contract-bound experiments and independent results.


## WorldLifter attached-paper regression (2026-12-05)

The real catalog record `682d819b-b999-4107-8cae-3df4f29ed77f` has arXiv ID `2612.00969`, an exact arXiv canonical URL and zero catalog abstract characters. An official arXiv Atom request returned HTTP 200; the new client extracted a 1,525-character abstract. `.local/graph-venv/Scripts/python.exe -m unittest discover -s scientific/graph_service -p 'test_*.py' -q` passed 17 tests, including Atom ID/cache/rejection and missing-abstract API behavior. `npm.cmd run typecheck` and `npm.cmd run build` passed in `web`. After restarting the private service and starting the frontend, `node web/scripts/smoke-worldlifter.mjs` passed twice against the live local API and Free-plan Groq account: `abstract_explanation`, 3,338 then 2,788 answer characters, with explanations beginning with the data-collection problem and the latter ending in a complete sentence. The disposable test identities' chats were cleared. This is a small functional check; factual faithfulness, result attribution and cross-paper quality have not been systematically scored. Earlier title-only outputs remain in existing user chat history until deleted by that user.


## Groq local integration check (2026-12-05)

After adding `CHAT_PROVIDER=groq` to ignored `.env`, the private graph service was restarted and `/health/ready` returned HTTP 200. An authenticated private catalog request with a UUID returned HTTP 200, echoed the UUID and produced the Groq answer “Hello! How can I help you today?”. `node web/scripts/smoke-chat-metadata.mjs` passed: a general frontend question yielded `catalog_ai` and a real attached catalog paper yielded `title_context`; the temporary test identity's stored history was cleared. This is a live connectivity check with two short model paths, not a calibrated study-quality or cost benchmark. Groq billing tier was not independently read from the provider; no Tinker call was made.


## Tinker/Groq chat adapter check (2026-12-05)

The installed LiteLLM resolver recognized the pinned Groq and Tinker model strings. Targeted Python chat/API tests passed 13 cases, and `.local/graph-venv/Scripts/python.exe -m unittest discover -s scientific/graph_service -p 'test_*.py' -v` passed all 15 graph-service tests. New fixtures asserted Tinker's fixed free model, endpoint and 500-token bound; production and paid-model rejection; Groq Free-plan confirmation; and rejection of an unapproved model before provider dispatch. These use mocked provider calls. The graph service restart returned HTTP 200 at `/health/ready`. Neither provider has credentials in the local root `.env`; no live Tinker or Groq request, billable call, model-quality comparison or provider quota observation was performed. Live acceptance remains pending.


## OpenRouter quota check (2026-12-05)

The configured key returned HTTP 200 from OpenRouter's authenticated `/api/v1/key` endpoint. The response reported a daily free-model limit of 50, used 50 and remaining 0. No chat completion was attempted in this check, so no new live AI answer was measured. The local graph readiness endpoint returned HTTP 200. The cause of the present unavailable state is the exhausted free allowance; this does not establish when earlier requests were made or whether any specific answer was generated.


## Chat composer visual check (2026-12-05)

`web/npm.cmd run typecheck`, `web/npm.cmd run build` and `node web/scripts/smoke-interaction-style.mjs` passed. The browser check measured the input background as `rgb(216, 216, 210)`, user message right-edge alignment within 3px of the thread edge, and no horizontal overflow at 1440px and 390px. Desktop and mobile screenshots were visually inspected. The reply in this check was a clearly local test fixture; it does not establish live AI availability or answer quality.


## General and unindexed-paper chat check (2026-12-04)

`web/npm.cmd run typecheck` and `web/npm.cmd run build` passed. `.local/graph-venv/Scripts/python.exe -m unittest scientific.graph_service.test_chat scientific.graph_service.test_app -v` passed 11 tests after correcting the free-backup test spy; it covers generic model dispatch, indexed citation bounds, abstract/title metadata prompts, paid-model rejection, free backup, 429 stop, two-paper isolation and authenticated graph API behavior with fixture Relate data. `node web/scripts/smoke-new-ui.mjs` passed. `node web/scripts/smoke-chat-metadata.mjs` passed with a disposable signed local session: it found the real Asymmetric Nash Seeking catalog record and observed the new explicit unavailable response for both generic and attached questions, then cleared its disposable history. This validates route wiring and removal of canned replies, not model answer quality. A network-authorized live probe using the configured server-only key received HTTP 429 from both free endpoints, so a real generic or attached-paper AI reply was not demonstrated this session. The first sandboxed probe encountered WinError 10013 and is not a model failure. The private graph service was restarted and returned ready 200; the frontend `/login` returned 200. Future acceptance requires a successful live free or authorized local model reply for general, abstract-only and indexed-paper questions, plus a citation-faithfulness review.


## Action toast checks (2026-12-04)

`web/npm.cmd run typecheck`, `web/npm.cmd run build` and `web/npm.cmd run smoke:visual` and `node web/scripts/smoke-history.mjs` passed. `node web/scripts/smoke-new-ui.mjs` passed with mocked profile API responses: a 200 produced a fixed `role=status` toast, a 503 produced a dismissible `role=alert` toast, and no end-of-page status element remained. The desktop screenshot `.local/genome-toast.png` was visually inspected. Other form success/error paths use the same provider but were not each exercised against live APIs in this check.


## Overview panel removal check (2026-12-04)

`web/npm.cmd run typecheck` and `web/npm.cmd run build` passed. `node web/scripts/smoke-new-ui.mjs` passed and explicitly asserted that the Research brain heading is absent. This is a frontend regression check only.


## Genome UI and member intake engineering checks (2026-12-04)

`web/npm.cmd run typecheck`, `web/npm.cmd run build`, `web/npm.cmd run test:auth`, `web/npm.cmd run test:uploads`, and `web/npm.cmd run smoke:visual` passed. `node web/scripts/smoke-history.mjs` loaded saved owner-scoped turns and observed 404 for a cross-owner conversation read; it did not invoke the new clear operation. The upload gate unit test rejects wrong magic, truncation and oversized bytes; it does not establish that a PDF is harmless. `node web/scripts/smoke-new-ui.mjs` passed against the local running frontend: it observed the supplied landing art, policy pages, consent checkbox, dashboard logo and SVG brain, five new sidebar pages, and a 390-pixel mobile route with a closed sidebar and no measured horizontal overflow. The desktop and mobile PNG screenshots were inspected. Anonymous requests to the new member endpoints returned 401. Local frontend, legacy catalog API, Mongo backend and graph service each returned HTTP 200 on the checked endpoint. These checks establish rendering and anonymous rejection, not valid Firebase registration, Mongo member writes, PDF integrity, transaction replay, publication workflow or scientific validity.

No held-out search relevance evaluation or embedding index exists. No verified generated paper, TeX compilation, manuscript preview, moderated publication, real like or claims adjudication was measured. The black brain illustration has no relationship to scientific graph completeness. Next evaluation requires a disposable replica-set integration suite for consent, upload quota, duplicate submission, owner isolation, claim validation and concurrent likes; then retrieval recall/citation faithfulness and isolated TeX execution tests.


## Release-date and research UI checks (2026-12-04)

`gofmt`, targeted `go test ./internal/mongostore ./internal/discoverymongo ./internal/api ./internal/store ./internal/ingestion`, targeted vet, then full `go test ./...` and `go vet ./...` passed. `cmd/backfill-release-dates -limit 5000` reported 2,423 dated legacy papers without writes; `-apply` inserted 2,423 into Mongo, and `-apply -limit 5` reported inserted 0/replayed 5. The legacy API `GET /v1/publications?kind=paper&sort=published&limit=3` returned three dated paper IDs in release-date order. After a hidden backend restart, the Mongo equivalent returned three dated IDs from the joined backfill. `.local/graph-venv/Scripts/python.exe -m unittest scientific.graph_service.test_chat scientific.graph_service.test_app -v` passed seven tests including title-query expansion validation. `web/npm.cmd run typecheck` and final `web/npm.cmd run build` passed. `node web/scripts/smoke-chat.mjs` passed with two live `catalog_ai` replies, an eight-citation paper fallback and mobile viewport checks. `node web/scripts/smoke-research-search.mjs` initially failed because the new script did not strip a UTF-8 BOM from `.env.local`; after fixing that reader, it passed with 39 Files results, an AI-assisted expansion mode, a dated latest-paper answer, a paper Sources disclosure, no disclosure for a generic answer and a 1,111px chat pane. A later rerun passed with the keyword fallback active, exactly one prior paper source on “What about the first one?”, and no source disclosure on a general concept answer. The vintage broadsheet screenshot was visually inspected. Final HTTP health checks returned 200 for frontend, legacy API, Mongo backend and private graph; Windows task enumeration returned zero. The backend's first cycle processed 927 feed entries, inserted 848 observations, projected 50 graph events, and reported raw PDF archiving blocked by its free-tier budget (`archived=0`, `failed=2`, `blocked_by_budget=true`). No release-date accuracy audit against publishers, search-recall benchmark, answer-faithfulness metric or multi-replica context test was run.


## Firebase sign-in error diagnosis checks (2026-12-04)

`web/npm.cmd run test:auth` passed one token-verification test; `web/npm.cmd run typecheck` and `web/npm.cmd run build` passed. A local no-credential POST using `Origin: https://127.0.0.1:3000` and `Host: 127.0.0.1:3000` returned HTTP 400 (invalid body), proving it passed the updated HTTPS origin gate; previously this path returned 403. This is a route smoke test, not a live Firebase login. The local Web App project ID and auth domain matched the intended Firebase project, but provider enablement, authorized-domain configuration and user credentials were not inspected in the Firebase Console.


## Backend scheduler local checks (2026-12-04)

Five repository-targeting Windows scheduled tasks were unregistered; follow-up enumeration returned `remaining_researchos_tasks=0`. A real Mongo `research-backend.exe -once -max-sources 1` run reported one source, 792 processed entries, 777 inserted observations and zero failures. A second network-authorized bounded run reported one source, 27 processed/inserted observations, 50 graph projections and two Drive PDF archives with zero archive failures. Its initial sandboxed attempt failed on Mongo connectivity; it made no claim of success. The new read API returned 27 registered sources, a bounded two-item publication page and a live summary of 3,537 distinct publications including 1,985 arXiv papers; an unauthenticated request returned 401. `go test ./...`, `go vet ./...`, backend build, `web/npm.cmd run typecheck` and `web/npm.cmd run build` passed. After the feed cap/timeout adjustment, targeted `go test ./internal/discoverymongo ./cmd/backend`, matching vet and backend build passed. HTTP readiness checks returned 200 for the local frontend `:3000`, legacy API `:18082`, Mongo backend `:18084` and private graph service `:8090`. After the first backend restart, its background discovery cycle reported two source failures and zero entries, then 50 graph projections and two PDF archives; the later bounded-feed fix has not yet been observed on a due feed. The final backend restart (PID 28920) returned ready 200, found zero due sources, projected 50 outbox observations and archived two PDFs. The final four-service health check returned 200 each. Docker build was attempted but first hit an unreadable user Docker config, then a missing Docker daemon even with repo-local config; no image was built. Render was not deployed. These checks do not measure scheduler uptime, source coverage, archive parity, chat quality or scientific findings.


## Saved chat, folder and newspaper acceptance (2026-12-04)

Frontend `npm.cmd run build` and a subsequent sequential `npm.cmd run typecheck` passed. `npm.cmd run test:auth` passed its Firebase token verification test. `npm.cmd run smoke:visual` passed after restarting the local catalog PostgreSQL instance and Go API; it also opened the public newspaper view. `node scripts/smoke-history.mjs` loaded three real Mongo turns, rendered six message rows and measured HTTP 404 when a second signed user requested the first user's conversation. `node scripts/smoke-chat.mjs` passed with two concurrent general replies, two `catalog_ai` responses, one attached-paper result with eight observed passages, a rendered source folder, a mobile composer within the viewport and the dashboard newspaper view. The attached-paper free model returned `source_lookup` fallback during the final run, so this run does not prove a fresh model explanation. The graph-service unit suite passed eight tests. Desktop and mobile screenshots were inspected. A parallel typecheck initially failed because Next build changed generated type files, and browser checks initially failed when the separate repository-local PostgreSQL catalog process was stopped; those environmental failures were resolved before final checks. No news article generation, source-content validation, answer-quality metric or scientific verification is claimed.

## Concurrent chat and viewport acceptance (2026-12-04)

With `GOCACHE=D:\\ai-lab\\.local\\gocache`, `go test ./...` and `go vet ./...` passed. The configured `.local/graph-venv/Scripts/python.exe -m unittest discover -s scientific/graph_service -p 'test_*.py' -v` passed eight tests, including out-of-order distinct-paper answers and one provider failure isolated from another request. `npm.cmd run typecheck`, `npm.cmd run build` and `npm.cmd run smoke:visual` passed. `node scripts/smoke-chat.mjs` sent two questions without waiting for the first, observed distinct UUIDs and two live `catalog_ai` responses, browsed the paginated picker, selected a real indexed paper beyond the newest page, observed one `source_explanation` and eight observed source citations, and checked mobile composer bounds and document overflow at 390px. `.local/paper-dialog-desktop-review.png` and `.local/paper-dialog-mobile-review.png` were inspected. The three local service health checks returned 200. Initial generic Go/Python test attempts failed due host cache permission and wrong Python environment, then passed in the repository-local configured environments. This checks request isolation and UI behavior in one local service topology; no multi-replica benchmark, scientific answer-quality score, provider cost accounting or claim verification is inferred.

## Paper chat and mobile shell acceptance (2026-12-04)

Full `go test -count=1 ./...` and `go vet ./...` passed; graph-service unittest discovery ran five tests including free-only dispatch and citation rejection; document-ingest unit selection ran seven tests, all passed. `npm.cmd run typecheck`, `npm.cmd run build` and `npm.cmd run smoke:visual` passed against the updated local API/frontend. `node scripts/smoke-chat.mjs` used a signed test-only cookie in headless Edge, searched the full catalog for a real indexed paper beyond the newest 200, attached its exact ID, observed the answering state, received eight real graph source passages and a successful LiteLLM/OpenRouter free-model explanation, and verified the landing header was absent from dashboard routes. At 390px, the hamburger drawer opened/closed and every dashboard route had no horizontal overflow. Screenshots `.local/chat-desktop-review.png`, `.local/chat-mobile-review.png` and `.local/chat-mobile-menu-review.png` were inspected. One earlier free-model response fell back to source lookup, showing the rejection path is live. No correctness benchmark, citation faithfulness score, arbitrary Drive-paper understanding or scientific finding was measured.

## Relate graph vertical-slice check (2026-12-04)

`python -m unittest discover -s scientific/graph_service -p 'test_*.py' -q` ran three tests; `python -m unittest scientific.document_ingest.test_graph_context scientific.document_ingest.test_pipeline scientific.document_ingest.test_archive_scheduler -q` ran seven tests; both passed. Full `go test -count=1 ./...` and `go vet ./...` passed; no database integration pass is inferred from tests guarded by unset `TEST_DATABASE_URL`. Frontend `npm.cmd run typecheck` and `npm.cmd run build` passed. Live Mongo observations were delivered through the authenticated API into persistent `graph.rl`; one real indexed paper yielded 50 linked spans. After restart and timed projection, read-only Relate CLI counted 101 publication versions and 50 spans. A live `context` query for “bipartite edge recovery” selected three graph-confirmed untrusted spans within 431 estimated tokens of a 500-token budget. This proves a narrow provenance-preserving retrieval path, not full corpus parity, scientific validity, answer quality or paper generation.

## Hourly raw-paper archive acceptance (2026-12-04)

Six Python unit tests passed with `python -m unittest scientific.document_ingest.test_archive_scheduler scientific.document_ingest.test_pipeline -v`, including hostile URL/redirect and invalid cached PDF rejection. `go test -count=1 ./internal/storage ./cmd/drive-put` and `go vet ./internal/storage ./cmd/drive-put` passed after increasing the raw archive limit. Live read-only dry run found two eligible arXiv IDs. First live job timed out and entered `retry`; another live job archived an 821,284-byte PDF. The registered Windows task ran immediately (one archived, one size blocked) and at its next hourly trigger (two archived), both with Scheduler result 0. The blocked 34,814,013-byte PDF was requeued after raising the raw limit to 64 MiB and archived with Drive file ID `1l4IhnvVxOkclEQSN1ppxoijyrLSw6A1u` and SHA-256 `8b6f7e51ebac889270b9157d178312c73f84f88499bef2d73d6d28fde408ae88`. Final Mongo snapshot: five done, one retry, zero blocked among 1,209 distinct eligible arXiv IDs. This verifies gradual raw archival, not automatic RAG, all-source coverage, persistent operation while logged out or eventual completion of the backlog.

## Real PDF-to-index vertical slice (2026-12-04)

The real [arXiv 2612.02458 PDF](https://arxiv.org/pdf/2612.02458) was downloaded (590,243 bytes), parsed (10 pages), and the current extractor emitted 50 spans. The text-preserving compression candidate was not smaller, so original and archive SHA-256 both equal `c6c3f56f53fbcc9bdbf989b5f760cd836cb718e3ea96de266767c8d4f5725f71`; compression was not claimed for this paper. The original was uploaded to Drive file `1MncRuzfyTt8abk6WUb1sI2kDti8XfA9G` and downloaded for hash verification. Mongo contained one current-extractor document, 50 current spans and one immutable catalog-version link; a replay returned `inserted=false`. A live text search returned a page 1 abstract span with exact offsets and observation version. A 500-token context compilation selected three untrusted source spans, using 431 estimated tokens. An earlier 49-span v1 record remains in Mongo and is excluded from current search. A deliberately wrong observation version was rejected before Drive upload. `go test -count=1 ./internal/context ./cmd/context-compile ./internal/storage ./cmd/drive-put`, matching `go vet`, and `python -m unittest scientific.document_ingest.test_pipeline` passed. The fixture compression test selected a smaller PDF derivative with matching extracted text. No graph retrieval, claim verification or model answer was tested.

## Live app-owned Drive archive smoke (2026-12-04)

`go test -count=1 ./internal/storage ./cmd/drive-setup` passed; `go vet ./internal/storage ./cmd/drive-setup` passed. `python scripts/create-drive-smoke-pdf.py` generated a 689-byte PDF; `pypdf.PdfReader` read one page and extracted the explicit storage-test label. Live `go run ./cmd/drive-setup -smoke-pdf .local/drive-smoke.pdf` created/verified the app-owned folder, uploaded the test PDF and downloaded it for SHA-256/size verification (`3385e3e3b19f93819c0fdd6b1fc2d17517009f2f049edf269e320e9867f60c4f`, 689 bytes). After `.env` was updated, live `go run ./cmd/drive-check` passed. This measures a single small real Drive transfer; it does not establish retry, interrupted-session recovery, quota handling or research-workflow archival.

## Owner-supplied folder URL check (2026-12-04)

The owner-supplied Drive folder URL ID matched the configured ID exactly. The same read-only Drive metadata request returned HTTP 404 with the refreshed token. Therefore the prior failure was not caused by a different ID in `.env`; folder access is still unverified. No upload was attempted.

## Drive folder access check (2026-12-04)

The owner's latest token refreshed successfully. The read-only folder metadata request returned HTTP 404; no write was made. Token introspection reported only `https://www.googleapis.com/auth/drive.file` among Drive scopes. Folder access and archival remain unverified.

## Drive credential recheck (2026-12-04)

The owner updated `.env`; the read-only `go run ./cmd/drive-check` was repeated with network access and still returned `unauthorized_client` (HTTP 401). Basic local value shape and whitespace checks passed without displaying secrets. `go test -count=1 ./internal/storage ./cmd/drive-check` and `go vet ./internal/storage ./cmd/drive-check` passed. No folder access or live upload was verified.

## Drive archive engineering check (2026-12-04)

`go test -count=1 ./internal/storage` and `go vet ./internal/storage` passed. Tests used disposable HTTP servers for OAuth failure redaction, successful resumable-session upload followed by byte-for-byte remote hash verification, dedup reuse, and rejection of corrupt remote data. A real read-only OAuth token refresh returned `401 unauthorized_client`; `go run ./cmd/drive-check` reproduced that result without printing credentials. Folder capability and actual Drive upload were therefore not verified. No scientific artifact was archived.

## Compact dashboard and spread reader checks (2026-12-04)

`npm.cmd run build`, `npm.cmd run typecheck`, `npm.cmd run smoke:visual`, targeted `go test -count=1 ./internal/ingestion ./cmd/ingest` and `go vet ./internal/ingestion ./cmd/ingest` passed. The ingestion test covers unique registry entries, disabled HTML candidates and a safe RSS GUID permalink fallback. The browser checked all dashboard sidebar routes, 27 rendered source rows, the header News link preserving the dashboard shell, `/files` redirect, a real arXiv PDF with two rendered canvases on pages 1–2 and navigation to 3–4. The screenshot `.local/reader-live-review.png` was visually inspected. A full `go test -count=1 ./...` run failed at dependency setup because the default Go module cache was inaccessible and the Mongo driver was not in the writable cache; no full-suite pass is claimed. Live HTTP/parse health for new feed endpoints was not verified because shell requests returned no response in this sandbox. Registration alone was not counted as ingestion.

## Interaction and login engineering checks (2026-12-04)

After the interaction/login change, final `npm.cmd run build`, `npm.cmd run typecheck` and `npm.cmd run smoke:visual` passed. The first browser interaction request returned 403 because its Origin was compared with Next's rewritten URL; matching the browser Origin to the Host header resolved it. The final browser smoke showed the Firebase email form without a footer or local password form, six dashboard routes with the sidebar, a real summary response without irrelevant title matches, three public routes without the sidebar, and a real arXiv reader page advance. Anonymous interaction returned 401 and the removed password endpoint returned 404. `.local/login-review.png` and `.local/interaction-review.png` were inspected. No Firebase account sign-in, graph answer, model response, paper generation or Drive upload was measured.

## Dashboard navigation engineering checks (2026-12-04)

`npm.cmd run build` and `npm.cmd run typecheck` passed after the route split. Edge/Playwright `npm.cmd run smoke:visual` used the local login, visited all five new dashboard sidebar pages, checked each route retained one sidebar and the correct active item, checked public News/progress/sources had none, then rendered a real arXiv source PDF and advanced to page two. HTTP checks returned 200 for `/news`, `/research` and `/sources`; anonymous `HEAD /dashboard/sources` returned 307 to `/login`. The screenshot `.local/dashboard-sources-review.png` was inspected. These are route/UI checks, not research execution or scientific evaluation.

## Firebase login engineering checks (2026-12-04)

`npm.cmd run test:auth` passed a generated RSA/JWK unit test covering a valid project token and rejection for wrong audience, missing auth time and invalid signature. `npm.cmd run build`, `npm.cmd run typecheck`, and `npm.cmd run smoke:visual` passed. HTTP checks returned 401 for a forged same-origin Firebase token and 403 for an off-origin request. A failed sign-in probe with a nonexistent address returned Firebase `INVALID_LOGIN_CREDENTIALS`, confirming endpoint reachability but not a successful user login. Playwright visually inspected the email form in `.local/login-review.png` and verified the local-password fallback/dashboard flow. The initial umbrella Firebase package audit had four high findings in unused Firestore/grpc dependencies; replacing it with modular App/Auth/Analytics packages gave zero audit vulnerabilities. No real Firebase account was created or authenticated in these tests.

## Five minute discovery and UI acceptance (2026-12-04)

One manually run live `go run ./cmd/ingest -daily` cycle completed with seven feeds reporting no errors and five newly queued review items. The feed item processed counts were 10 Microsoft, 1,444 OpenAI, 100 DeepMind and zero arXiv across four configured arXiv feeds; these are not counts of unique new papers. A subsequent Windows scheduled invocation reported `LastTaskResult=0` and `PT5M` repetition. Local API summary counted 2,761 publications, 1,209 papers, 2,764 versions and review items, zero runs and zero draft reports. MongoDB M0 transaction/fencing integration passed in a disposable database; ten real observations were inserted and a replay inserted zero and reused ten. The full migration returned 2,754 further inserts and ten replays. Read-only reconciliation matched 2,764 legacy versions, 2,764 Mongo observations and 2,764 graph-outbox events; all outbox events were pending graph projection.

The full `go test -count=1 ./...`, `go vet ./...`, `go build ./cmd/...`, `npm.cmd run build`, `npm.cmd run typecheck`, and `npm.cmd run smoke:visual` passed after the timeline endpoint was added. HTTP checks covered anonymous redirects, valid/invalid login, 400 on invalid PDF ID and a 200/1,701,273-byte real arXiv PDF. The 14-day UTC timeline endpoint returned fourteen days and 2,761 first observations on the latest day. Playwright with Edge rendered the dashboard and PDF.js first page and advanced to page two of six. These are engineering checks only; no generated scientific paper, verified claim, experiment or model benchmark exists.

## Local service smoke (2026-12-04)

`GET /health/ready` on `127.0.0.1:18080` returned `ready`; authenticated `GET /v1/publications?limit=1&offset=0` returned one real legacy catalog entry. Next.js at `127.0.0.1:3000` returned HTTP 200 for `/` and `/workbench`; workbench HTML contained the same `Flint-interactive` publication title. This verifies local service connectivity and a catalog render, not MongoDB authority, research automation or scientific evidence.

## Checkpoint 7 engineering evidence

Configured Atlas primary ping succeeded read-only; tier and cost cap are unknown, so no write was run. Real legacy snapshot dry run reported 2,759 total and 2,759 validated publication versions. Targeted Mongo/outbox, projector and free-role unit tests passed. The real Mongo transaction/fencing integration test explicitly skipped without `TEST_MONGODB_URI`. `cmd/project-graph` correctly refused to run without `GRAPH_WRITE_TOKEN`. The full `go test -count=1 ./...`, `go vet ./...`, `go build ./cmd/...`, Python graph service tests (2), and frontend production build passed on 2026-12-04. A concurrent frontend typecheck initially failed because the build regenerated `.next/types`; a sequential rerun passed. The legacy Go API answered `/health/ready` and an authenticated real publication read on `127.0.0.1:18080`. No persistent Relate graph, provider call, scientific evidence or benchmark result was produced.

## Integration checks (2026-12-03)

Relate CLI v1.5.0 was installed via the official Windows installer after its signature and SHA-256 verification, and the official Codex skill was installed. Official `relate-db==1.5.0` and FastAPI were installed in a workspace-local virtual environment. Two Python tests passed against disposable real Relate stores: projection replay/tenant boundary and authenticated FastAPI read. The first attempt failed because the Python client rejects `BEGIN` as a query; corrected implementation uses `autocommit=False`, `commit()` and `rollback()`. This is engineering integration evidence, not scientific evidence. The graph store `graph.rl` remains absent pending selection of real import data. MongoDB Go driver v2.10.1 compiled and its missing/placeholder URI test passed; a later read-only Atlas primary ping authenticated successfully. No OpenRouter or Google Drive call was made.

## Override acceptance record

The 2026-12-03 architecture migration has no measured integration result yet for MongoDB, RelateDB, Google Drive, LiteLLM or isolated local VMs. The previous PostgreSQL discovery counts remain valid historical observations of that legacy implementation and cannot establish new-stack acceptance. The revised homepage passed `npm.cmd run build` and `npm.cmd run typecheck`; a 1905×1053 Chrome headless screenshot of the production build was inspected for desktop composition. Mobile device-emulation comparison remains open. Relate hackathon comparison remains unrun. No scientific result or benchmark win is claimed.

Last updated: 2026-12-03

## Current evidence status

No scientific reproduction, provider comparison, benchmark, token-saving result, cache-saving result, boundary map, or competitor comparison has been run. The target improvements in SPEC.md remain unmeasured hypotheses. Unit tests are engineering evidence only and must not be reported as scientific evidence.

## Engineering checks currently available

- DAG topological ordering and cycle rejection.
- Exact small 0/1 knapsack behavior and Pareto filtering.
- Memo-key sensitivity and transitive invalidation.
- Graph provenance/invalidation behavior.
- Context mandatory inclusion and token-budget rejection.
- Router eligibility, seeded reproducibility, and posterior adaptation.
- HTTP liveness/readiness failure behavior and secret-error suppression.

The PostgreSQL 18.4 verification passed migration replay, append-only event rejection, RSS duplicate/revision handling and conditional requests. The RSS integration test used controlled HTTP responses and real PostgreSQL writes. A separate live feed pull processed 758 arXiv and 100 Google DeepMind entries. These checks establish ingestion behavior and provide no scientific measurements. PostgreSQL concurrency, restart and crash/replay remain unmeasured.

## Required benchmark discipline

Frontend smoke verified populated publication, source, and review states against the local PostgreSQL-backed API, second-page navigation, loopback host enforcement, and unavailable copy after API shutdown. Browser rendering remains unverified in this environment.

The daily live smoke processed seven feeds and queued 2,759 publication versions. Immediate replay enqueued zero additional versions. This measures catalog and queue behavior. It does not measure research quality or verify claims.

Each future evaluation record must include task/source/license, calibration-vs-held-out designation, immutable contract/protocol version, code/data/environment/hardware hashes, seeds and stopping rule, model/provider exact versions, evaluator version, all resource usage and costs, failures/interruption, raw artifact hashes, metric definitions/units, uncertainty, and limitations. Baselines receive equal budgets and equivalent context/tool access. Reuse is excluded from independent-replication counts.

Initial comparisons proceed in order: single-model tool user, conventional RAG, fixed-model multi-agent, then ablations for DAG, compiled context, hybrid retrieval, memoization, routing, optimizer, and verification. No superiority claim is allowed without comparable measured runs.

## Next evaluation gates

1. Verify the discovery workbench against persisted research feeds and add live tests for redirect and rate-limit behavior where permitted.
2. Property-test budget conservation and compare optimizer results to brute force over bounded random instances.
3. Define a vetted CPU-only benchmark with a source-backed claim and independent evaluator before any end-to-end success assertion.

