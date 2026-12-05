# Genome AI Labs — Autonomous Scientific Research OS

This repository implements part of the research operating system defined in [SPEC.md](SPEC.md). The 2026-12-03 architecture override sets MongoDB as authoritative operational storage, RelateDB as the mandatory scientific graph, and Google Drive as the preferred artifact archive. Relate runs in **single-file mode** at `graph.rl` locally and `/app/.local/graph.rl` in the Render container; the Render file is ephemeral and rebuilt from MongoDB after a cold start. The PostgreSQL bootstrap below is retained only as a legacy migration source; the deployed Go backend uses MongoDB. Model and worker output remains untrusted input. See [docs/STATUS.md](docs/STATUS.md) for exact capabilities and gaps.

## Project video

[Watch the project walkthrough](https://youtu.be/UkeXwGhJWvw).

## How it uses Relate

Relate stores publication versions, sources and provenance-linked source spans as a graph for bounded research context and read-only queries. We chose **single-file mode** because one `.rl` file keeps those relationships portable and easy to inspect; MongoDB remains authoritative, and the hosted graph is rebuilt from it after a cold start.

This is a running integration: the [Python graph store](scientific/graph_service/store.py) calls `relate.connect` for transactional projections and read-only queries; the [FastAPI service](scientific/graph_service/app.py) exposes those operations privately; and the [rebuild worker](scientific/graph_service/rebuild.py) replays real MongoDB observations into Relate. The Go backend sends bounded graph outbox events to the private service.

## Saved Relate graph

The repository includes [data/research-graph.rl](data/research-graph.rl), a **single-file Relate snapshot** with 12 real publication-version metadata nodes, six source nodes and their `OBSERVED_IN` relationships. It contains no PDF text, user records, credentials, verified scientific claims or experiment results. Query it without a running service:

Clone the public repository, install Relate if needed, and run the query from the repository root:

```sh
git clone https://github.com/garvit-arora/genome-ai-lab.git
cd genome-ai-lab
# macOS/Linux: curl -sSfL https://relatedb.ai/install.sh | bash
# Windows PowerShell: powershell -ExecutionPolicy Bypass -c "irm https://relatedb.ai/install.ps1 | iex"
relate --version
```

Open a new shell after installing on Windows if `relate` is not found. The saved file was verified with Relate v1.5.0. The following read-only query needs no MongoDB, Firebase account, model key, Docker service or paid infrastructure:

```sh
relate query "MATCH (p:PublicationVersion)-[:OBSERVED_IN]->(s:Source) RETURN p.title AS title, s.slug AS source ORDER BY title LIMIT 10" --database ./data/research-graph.rl --read-only --mode envelope
```

The production/local `graph.rl` is gitignored; the Render graph is ephemeral and rebuilt from authoritative MongoDB state. To create a **new** metadata-only snapshot from an existing local graph, run `python -m scripts.build_research_graph --source graph.rl --target data/new-research-graph.rl`. The exporter refuses to overwrite an existing target.

## Legacy discovery bootstrap (migration source)

Prerequisites: Go 1.26.x and Docker with Compose. No cloud or model credentials are required.

```powershell
if (-not (Test-Path .env)) { Copy-Item .env.example .env }
docker compose --env-file .env -f infra/compose/compose.yaml up -d --wait
$env:DATABASE_URL = 'postgres://lab:lab-local-only@127.0.0.1:55432/research?sslmode=disable'
go run ./cmd/api
```

Then query `http://127.0.0.1:8080/health/live` and `/health/ready`. The API applies embedded migrations before serving and exits if PostgreSQL is unavailable. Do not expose the development server publicly.

## Target integration bootstrap

The Relate CLI and Python graph service are documented in [scientific/graph_service/README.md](scientific/graph_service/README.md). MongoDB's official Go driver is pinned; `go run ./cmd/mongo-check` checks a configured `MONGODB_URI` and `MONGODB_DATABASE` without printing the URI. Live observation/outbox writes and bounded graph projection have been exercised. The deployed dashboard reads the Mongo-backed Go API.

Dot-source `scripts/load-local-env.ps1` to load your ignored `.env` into the current PowerShell process without printing its values. On Windows installations that disable scripts by default, start that local shell with `powershell -ExecutionPolicy Bypass`. `go run ./cmd/migrate-observations` validates the legacy catalog without writes; `-apply -limit N` writes real observations and matching MongoDB graph-outbox events. The Mongo backend below now dispatches bounded discovery, optional graph projection and optional raw PDF archiving from its own hourly cycle.

## Mongo backend and hourly intake

Configure `MONGODB_URI`, `MONGODB_DATABASE`, `RESEARCH_TENANT_ID` and a strong `BACKEND_READ_TOKEN` in the backend process environment. Run `go run ./cmd/backend` from the repository root. It serves `http://127.0.0.1:18084/health/ready` locally, polls due registered feeds on startup and once per hour while alive, and exposes bearer-protected `/v1/publications`, `/v1/sources` and `/v1/discovery/summary`. `go run ./cmd/backend -once -max-sources 1` runs a bounded manual cycle. No Windows ResearchOS scheduled tasks remain or need to be installed.

The same backend checks research intake immediately and hourly, independently of feed polling. Once 1,000 distinct article or paper records have archived, indexed source text and have not been reserved for first use, it atomically opens a literature-review cohort. Up to three cohorts use stable project IDs, so restarts do not duplicate them. `go run ./cmd/research-intake -auto-check` reports and runs this trigger once; `RESEARCH_AUTO_INTAKE_ENABLED=false` disables it. A cohort is a tracked intake state, not an AI-generated manuscript or verified research result. Raw catalog titles and Drive PDFs do not satisfy the content threshold. The Render Blueprint enables the trigger, but free instances may sleep, so hourly checks are best effort.

When `GRAPH_URL` and `GRAPH_WRITE_TOKEN` point to the private loopback Relate service, each cycle also projects up to 50 Mongo outbox events. To archive up to two raw cataloged arXiv PDFs per cycle, set `ARCHIVE_ENABLED=true`, `RESEARCHOS_DRIVE_PUT` to a built `cmd/drive-put` executable and all four `GOOGLE_DRIVE_*` variables. The Python runtime named by optional `ARCHIVE_PYTHON` must have `scientific/document_ingest/requirements.txt` installed. Raw archival does not parse untrusted PDFs or claim scientific verification. Missing required archive configuration fails startup.

`Dockerfile.render` and `render.yaml` package the Next.js site, Mongo-backed Go backend and private Python/Relate service in one **free** Render web service at [genome-ai-lab.onrender.com](https://genome-ai-lab.onrender.com). The Blueprint prompts for Mongo, Groq and developer-owned Drive secrets. The graph file is ephemeral and rebuilt from MongoDB; the Free instance can sleep, so the in-process hourly timer is best effort. A guaranteed hourly clock needs an authorized always-on scheduler. See [deployment status](docs/DEPLOYMENT.md) for measured readiness and unfinished production gates.

## ResearchOS frontend

With the Go API running locally and Node.js 20.9 or later installed, run these commands from the repository root:

```powershell
Set-Location web
npm.cmd ci --ignore-scripts
npm.cmd run dev
```

Open `http://127.0.0.1:3000/` for the landing page, `/news` for the publication catalog, `/login` for Firebase email/password, `/dashboard` for live research status, and `/files` for source-paper references. `/reader/{arxiv_id}` renders an arXiv source PDF with PDF.js and page-turn controls. `web/.env.local` is ignored and holds the loopback API origin, the Firebase Web App config and `LAB_SESSION_SECRET`. Firebase Email/Password must be enabled in the Firebase Console; any account in that project can use the shared dashboard. The deployed dashboard and news routes read the Mongo-backed Go API.

The authenticated `/dashboard/interaction` uses a bounded Mongo conversation history and exact-paper source excerpts where indexed; paper-related answers offer a Sources disclosure. `/dashboard/files?q=...` uses free-model title-query expansion when available and a keyword/title fallback otherwise. News has a source-linked vintage newspaper view. Publisher release dates and catalog observation dates are separate; latest-paper answers sort by known release date. This is not full-PDF semantic search or verified scientific reporting. Existing legacy paper release dates can be copied to Mongo without rewriting observations using dry-run `go run ./cmd/backfill-release-dates`, followed by `-apply` after reviewing the count.

## Poll research feeds

After the API has applied migrations, run these commands with the same `DATABASE_URL`:

```powershell
go run ./cmd/ingest
go run ./cmd/ingest -list
```

The first command polls due RSS sources in the local tenant. The second reads source health and persisted publication metadata. Source failures are stored with backoff.

### Legacy review path

`go run ./cmd/ingest -daily` and `-review` remain available for the local PostgreSQL migration source. Do not reinstall the retired Windows task scripts. The Mongo backend replaces their host scheduler for observed feed intake, and its review queue is Mongo-backed.

The loopback API also serves `GET /v1/sources` and `GET /v1/publications?limit=50&offset=0`. Pass a configured token in `Authorization: Bearer <token>`. If all token variables are unset, the development token is `local-dev-token`.

## Verification

```powershell
go test ./...
go vet ./...
go build -o .local/bin/research-api.exe ./cmd/api
```

On restricted hosts, set `GOCACHE` to `.local/gocache`. Tests do not execute downloaded research code or make paid calls.
Set `TEST_DATABASE_URL` to a dedicated PostgreSQL test database whose name ends in `_test` to run the integration suite. The suite creates and cleans up its own schema.

