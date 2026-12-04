# Target architecture and migration

Architecture authority: SPEC.md, 2026-12-03 override. This document describes the target, not a claim that all services exist.

## Ownership and data flow

1. Next.js serves public research pages and an authenticated workbench. Browser calls reach typed Go REST endpoints; secrets stay server-side. SSE carries observable job events.
2. Go kernel owns authorized operations, experiment contract locks, research execution DAGs, budget reservations, leases, fencing, retry limits and the durable scheduler. MongoDB replica set is authoritative for all operational state and the transactional outbox.
3. Python/FastAPI owns parsing, scientific intelligence and the RelateDB graph service. The service consumes versioned outbox events idempotently. Relate owns persistent scientific relationships and provenance-rich retrieval, never operational budgets or authorization.
4. A storage interface hashes artifacts locally before durable upload. Google Drive API v3 is preferred archive; local content-addressed storage is the supported fallback. Mongo stores identifiers/checksums and Relate links evidence.
5. The model gateway uses LiteLLM and a custom intelligence router. Workers receive scoped jobs without Mongo, Relate, Drive or provider credentials. Untrusted CPU code runs only in configured disposable VMs.

## Migration from the current checkout

The current Go API, RSS ingestion, scheduled job and workbench are real but PostgreSQL-backed. Do not erase their source or existing local data before a checked migration. Mongo now contains the migrated observation catalog and one manually indexed real PDF with source spans; Go API reads have not been cut over. Build Relate projection from durable events; do not replace it with an in-memory graph. Existing scheduler task is only discovery polling and does not satisfy the custom research scheduler. Live MongoDB and limited-scope Google Drive slices have been verified; persistent Relate graph, LiteLLM gateway, VM runner and full provider integration have not.

## Required operational properties

Mongo transactions atomically commit state and outbox entries. A projector may deliver more than once; graph writes key by tenant, entity, version and event ID. Reconciliation checks lag and divergent hashes. Leases increment fencing tokens and reject stale completions. Budget reservation precedes dispatch and cannot be refunded by logical backtracking. Cross-database consistency is eventual and explicitly observable.

## Deployment

Docker Compose for trusted local components, self-hosted Mongo replica set option, optional Atlas, local artifact fallback, and explicit environment validation. Public connectivity is optional and separate from admin and worker controls. No paid calls or infrastructure without configured authorization and limits.
