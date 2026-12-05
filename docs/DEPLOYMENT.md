# Deployment gate and service plan

The first Render build failed because its Go stage omitted the imported `migrations` package. `Dockerfile.render` now includes it; a later owner-supplied log showed successful image export and service launch at `https://genome-ai-lab.onrender.com`. Public live health and several pages returned 200. Readiness initially returned 503 during Relate replay, then returned 200 with `backend=true, graph=true` after several minutes. An unauthenticated dashboard request redirected to login. Authenticated login, AI answering, hosted Drive archive and sustained hourly scheduling still need live checks. Rotate the Groq key exposed in the owner's IDE context and replace the Render secret.

If the dashboard shows “Dashboard data unavailable,” check `/api/health/ready` first, then Render runtime logs for `Research API read failed`. The log contains only the route path and status or exception class. If chat says AI is unavailable, confirm graph readiness and inspect `Graph chat unavailable` or `chat model unavailable` categories; the latter reports configuration, completion limit or numeric provider status without logging credentials. A passing health endpoint alone does not prove a Groq reply. Rotate the exposed Groq key before retrying live inference.

Run `python scripts/release_preflight.py` from the repository root before a public release. It is an offline, read-only **necessary-condition** check; a pass is not a security review or a live deployment test. It never prints credentials or Git remote URLs. A nonzero exit means the full product must not be advertised as production ready.

## Free Render preview topology (prepared, not deployed)

`render.yaml` now describes one Free Docker web service using `Dockerfile.render`. `scripts/render_start.py` runs public Next.js and loopback-only Go and Python services in one container. The browser host must match Render's assigned hostname or an explicitly configured HTTPS `PUBLIC_SITE_ORIGIN`. Server-only Mongo, Go and graph tokens remain in the container. Firebase client identifiers in the Blueprint are public build-time values.

MongoDB remains authoritative. Relate lives in the container's ephemeral filesystem and is rebuilt from real tenant-scoped Mongo observations and indexed source spans on each cold start. The rebuild is idempotent, bounded to 100 observations per transaction and refuses conflicting graph versions. Until it completes, graph/chat readiness is unavailable; `/api/health/ready` reports the backend and graph separately. A real-data disposable rebuild of 7,063 versions and 50 spans took 158.7 seconds on the local host; a Free Render instance may take longer. This is a preview recovery path, not durable Relate storage or a verified backup/restore system.

The Go backend polls sources on startup and hourly while the process is running. The single service uses Render's shared Free hours more efficiently than multiple always-warm services, but Render can sleep or restart it. An external uptime monitor can ping `/api/health/live` every 10 minutes; it cannot guarantee the process will never restart, preserve the filesystem, or run hourly jobs exactly on time. Monitor `/api/health/ready` separately; it returns 503 until Mongo and Relate are ready. Do not point the uptime monitor at `/api/health/ready` to hide a genuine degradation.

`ARCHIVE_ENABLED=true` enables the bounded raw-PDF archive cycle once its four Drive secrets are entered. A local read-only OAuth refresh and writable-folder metadata check passed; hosted upload, storage quota and restart recovery remain unverified. Missing Drive secrets fail backend startup. `INDEX_ENABLED=false` because this container has no hardware VM isolation. No paper generation or independently verified science runs in this preview.

Render Free provides 750 instance hours per workspace per month, 512 MB RAM per instance, no persistent disk, and sleep after 15 idle minutes. Keeping multiple Free services continuously awake would exhaust the shared hours. A single bundled service may still exceed the memory limit; no Docker engine or Render build was available to validate the image in this session. [Render Free limits](https://render.com/docs/free) and [Docker build-variable behavior](https://render.com/docs/docker) should be checked before changing the plan.

## Required release work

- Sync the pushed `garvit-arora/genome-ai-lab` repository as a Render Blueprint. Git push succeeds through the local credential manager; this agent has no confirmed Render account connection. Do not put `.env` or secrets in Git.
- Mongo read API timeline and review queue now read real Atlas data. The 7,063-task backfill replay returned zero missing. Verify the same counts through the deployed API after the image is live.
- Add Firebase's assigned `*.onrender.com` hostname to its Authorized Domains before browser login. Test a real account login and logout on the hosted origin. Session revocation, per-user abuse limits, tenant roles and provider-budget controls still need a production gate.
- Give the Render service `MONGODB_URI`, `GROQ_API_KEY` and the four `GOOGLE_DRIVE_*` values through its secret UI. The Go/graph/session tokens are generated by the Blueprint. Do not copy root `.env` wholesale; it includes unrelated local values. Verify Atlas and Drive access from Render without exposing credentials in logs.
- For full production, move Relate to persistent private storage with tested backup/restore and independent reconciliation. The free bundle does not satisfy this durability gate.
- Choose and authorize an always-on scheduler plan and budget. Render's Free web instance is unsuitable for guaranteed hourly ingestion; Render cron jobs have a minimum monthly charge. Do not provision a paid resource until the owner approves a cap.
- Configure a VM-capable indexing host with a pinned guest image, resource caps and reviewed rights. Run one real archived-PDF-to-Mongo/Relate indexing smoke before enabling indexing. No general-purpose hosted web container is a substitute for VM isolation.
- Run production build/tests, dependency and secret scans, staging smoke, backup/restore and rollback drills, and a live post-deploy health/observability check. Record actual service URLs, revision IDs, timestamps, counts and failures in `docs/STATUS.md` without credentials.

## Deploy and verify the preview

After the source revision is pushed and the Render/GitHub connection is confirmed, create or sync a Blueprint from root `render.yaml`. Enter the six prompted secrets in Render: `MONGODB_URI`, `GROQ_API_KEY`, `GOOGLE_DRIVE_CLIENT_ID`, `GOOGLE_DRIVE_CLIENT_SECRET`, `GOOGLE_DRIVE_REFRESH_TOKEN`, and `GOOGLE_DRIVE_FOLDER_ID`. Confirm the service stays on the Free plan. Its assigned HTTPS URL should return 200 for `/api/health/live`; `/api/health/ready` must return 200 with both `backend` and `graph` true before calling the research catalog and AI chat healthy. Check `/login`, Firebase sign-in, `/dashboard`, `/dashboard/research`, a bounded AI question and one bounded Drive archive outcome. Record the deploy revision, timings and failures in `docs/STATUS.md`. No live Render URL has been verified yet.

## Operator inputs for the next deployment attempt

For a full scientific production release beyond the free preview: an always-on hosting budget, durable Relate storage and restore drill, server-only Drive credentials, a VM-capable indexing host, rate and abuse limits, and a verified experiment/manuscript pipeline. The present `.env` values should stay local.
