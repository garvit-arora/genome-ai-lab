-- 0001_init.sql — authoritative scientific state.
-- PostgreSQL is the source of truth. All timestamps UTC. All money in micro-units.
create extension if not exists pgcrypto;

create or replace function touch_updated_at() returns trigger language plpgsql as $$
begin new.updated_at = now(); return new; end $$;

create or replace function forbid_mutation() returns trigger language plpgsql as $$
begin
  raise exception 'table % is append-only', tg_table_name;
end $$;

-- Tenancy -------------------------------------------------------------------
create table tenant (
  id uuid primary key default gen_random_uuid(),
  slug text not null unique,
  name text not null,
  created_at timestamptz not null default now()
);

create table actor (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenant(id),
  kind text not null check (kind in ('human','agent','system')),
  name text not null,
  role text not null check (role in ('owner','operator','viewer')),
  created_at timestamptz not null default now(),
  unique (tenant_id, name)
);

-- Research discovery --------------------------------------------------------
create table source (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenant(id),
  slug text not null,
  name text not null,
  organization text not null default '',
  kind text not null check (kind in ('rss','atom','api','html')),
  url text not null,
  enabled boolean not null default true,
  parser_version text not null default 'rss-v1',
  poll_interval_seconds integer not null default 3600 check (poll_interval_seconds >= 60),
  license_notes text not null default '',
  etag text,
  last_modified text,
  cursor text,
  last_success_at timestamptz,
  last_error_at timestamptz,
  last_error text,
  consecutive_failures integer not null default 0,
  next_poll_at timestamptz not null default now(),
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  unique (tenant_id, slug)
);
create trigger source_touch before update on source for each row execute function touch_updated_at();
create index source_due_idx on source (tenant_id, enabled, next_poll_at);

create table publication (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenant(id),
  kind text not null check (kind in ('paper','article','report','announcement')),
  status text not null default 'active' check (status in ('active','merged','withdrawn')),
  title text not null,
  abstract text not null default '',
  canonical_url text not null,
  doi text,
  arxiv_id text,
  venue text not null default '',
  license text not null default '',
  published_at timestamptz,
  first_seen_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  current_version integer not null default 1,
  content_hash text not null,
  search tsvector generated always as (
    setweight(to_tsvector('english', coalesce(title,'')), 'A') ||
    setweight(to_tsvector('english', coalesce(abstract,'')), 'B')
  ) stored,
  unique (tenant_id, canonical_url)
);
create trigger publication_touch before update on publication for each row execute function touch_updated_at();
create index publication_search_idx on publication using gin (search);
create index publication_arxiv_idx on publication (tenant_id, arxiv_id);
create index publication_doi_idx on publication (tenant_id, doi);

create table publication_version (
  id uuid primary key default gen_random_uuid(),
  publication_id uuid not null references publication(id),
  version integer not null,
  source_id uuid references source(id),
  title text not null,
  abstract text not null default '',
  authors jsonb not null default '[]'::jsonb,
  content_hash text not null,
  metadata jsonb not null default '{}'::jsonb,
  retrieved_at timestamptz not null default now(),
  unique (publication_id, version)
);

create table source_span (
  id uuid primary key default gen_random_uuid(),
  publication_version_id uuid not null references publication_version(id) on delete cascade,
  locator text not null,
  section text not null default '',
  char_start integer not null default 0 check (char_start >= 0),
  char_end integer not null default 0 check (char_end >= 0),
  text_hash text not null,
  text text not null,
  created_at timestamptz not null default now(),
  check (char_end >= char_start)
);
create index source_span_version_idx on source_span (publication_version_id);
create index source_span_search_idx on source_span using gin (to_tsvector('english', text));

-- Projects, claims, contracts -------------------------------------------------
create table project (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenant(id),
  name text not null,
  description text not null default '',
  status text not null default 'active' check (status in ('active','archived')),
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  unique (tenant_id, name)
);
create trigger project_touch before update on project for each row execute function touch_updated_at();

create table claim (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenant(id),
  project_id uuid references project(id),
  publication_id uuid references publication(id),
  origin text not null check (origin in ('paper','vetted_benchmark','human','hypothesis')),
  statement text not null,
  classification text not null default 'underspecified'
    check (classification in ('executable','underspecified','inaccessible','qualitative','out_of_scope')),
  status text not null default 'draft' check (status in ('draft','reviewed','locked','rejected')),
  created_by uuid references actor(id),
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);
create trigger claim_touch before update on claim for each row execute function touch_updated_at();
create index claim_tenant_idx on claim (tenant_id, status);

create table claim_version (
  id uuid primary key default gen_random_uuid(),
  claim_id uuid not null references claim(id),
  version integer not null,
  statement text not null,
  structured jsonb not null default '{}'::jsonb,
  source_span_id uuid references source_span(id),
  confidence numeric(4,3) check (confidence >= 0 and confidence <= 1),
  created_by uuid references actor(id),
  created_at timestamptz not null default now(),
  unique (claim_id, version)
);
create trigger claim_version_immutable before update or delete on claim_version
  for each row execute function forbid_mutation();

create table experiment_contract (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenant(id),
  project_id uuid not null references project(id),
  claim_id uuid references claim(id),
  version integer not null,
  status text not null default 'draft'
    check (status in ('draft','reviewed','approved','locked','superseded')),
  spec jsonb not null,
  spec_hash text not null,
  parent_contract_id uuid references experiment_contract(id),
  created_by uuid references actor(id),
  approved_by uuid references actor(id),
  approved_at timestamptz,
  created_at timestamptz not null default now(),
  unique (project_id, version)
);
create index contract_claim_idx on experiment_contract (claim_id);

create table approval (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenant(id),
  subject_type text not null,
  subject_id uuid not null,
  decision text not null check (decision in ('approved','rejected')),
  actor_id uuid not null references actor(id),
  note text not null default '',
  created_at timestamptz not null default now()
);
create trigger approval_immutable before update or delete on approval
  for each row execute function forbid_mutation();

create table experiment_branch (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenant(id),
  project_id uuid not null references project(id),
  contract_id uuid not null references experiment_contract(id),
  name text not null,
  parent_branch_id uuid references experiment_branch(id),
  state text not null default 'open' check (state in ('open','checkpointed','closed','abandoned')),
  checkpoint jsonb not null default '{}'::jsonb,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  unique (project_id, name)
);
create trigger branch_touch before update on experiment_branch for each row execute function touch_updated_at();

-- Execution graph -------------------------------------------------------------
create table plan (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenant(id),
  branch_id uuid not null references experiment_branch(id),
  version integer not null default 1,
  status text not null default 'draft' check (status in ('draft','approved','running','done','failed')),
  note text not null default '',
  created_by uuid references actor(id),
  created_at timestamptz not null default now(),
  unique (branch_id, version)
);

create table task (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenant(id),
  plan_id uuid not null references plan(id),
  task_key text not null,
  kind text not null,
  status text not null default 'pending'
    check (status in ('pending','ready','reserved','running','validating','succeeded','failed','blocked','cancelled')),
  contract_id uuid references experiment_contract(id),
  input jsonb not null default '{}'::jsonb,
  output jsonb not null default '{}'::jsonb,
  estimated jsonb not null default '{}'::jsonb,
  retry_policy jsonb not null default '{"max_attempts":2}'::jsonb,
  attempts integer not null default 0,
  priority integer not null default 0,
  idempotency_key text not null,
  fence bigint not null default 0,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  unique (plan_id, task_key),
  unique (idempotency_key)
);
create trigger task_touch before update on task for each row execute function touch_updated_at();
create index task_plan_idx on task (plan_id, status);

create table task_dependency (
  task_id uuid not null references task(id) on delete cascade,
  depends_on_task_id uuid not null references task(id) on delete cascade,
  primary key (task_id, depends_on_task_id),
  check (task_id <> depends_on_task_id)
);

create table worker (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenant(id),
  name text not null,
  kind text not null check (kind in ('local_vetted','azure_vm')),
  isolation_mode text not null check (isolation_mode in ('local_vetted','hardware')),
  state text not null default 'ready' check (state in ('requested','provisioning','ready','leased','running','collecting','destroying','destroyed','cleanup_failed','unavailable')),
  capabilities text[] not null default '{}',
  last_seen_at timestamptz not null default now(),
  created_at timestamptz not null default now(),
  unique (tenant_id, name)
);

create table worker_lease (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenant(id),
  worker_id uuid references worker(id),
  task_id uuid not null references task(id),
  fencing_token bigint not null,
  token_hash text not null,
  state text not null default 'active' check (state in ('active','released','expired','revoked')),
  expires_at timestamptz not null,
  heartbeat_at timestamptz not null default now(),
  created_at timestamptz not null default now(),
  unique (task_id, fencing_token)
);
create index lease_active_idx on worker_lease (state, expires_at);

-- Runs, metrics, evidence ------------------------------------------------------
create table artifact (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenant(id),
  sha256 text not null,
  size_bytes bigint not null check (size_bytes >= 0),
  media_type text not null,
  storage_key text not null,
  meta jsonb not null default '{}'::jsonb,
  created_at timestamptz not null default now(),
  unique (tenant_id, sha256)
);

create table run (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenant(id),
  task_id uuid not null references task(id),
  branch_id uuid not null references experiment_branch(id),
  attempt integer not null,
  status text not null default 'running'
    check (status in ('running','succeeded','failed','cancelled','uncertain','invalid')),
  worker_id uuid references worker(id),
  lease_id uuid references worker_lease(id),
  fence bigint not null default 0,
  code_hash text not null default '',
  environment jsonb not null default '{}'::jsonb,
  hardware jsonb not null default '{}'::jsonb,
  protocol_version text not null default '',
  command text not null default '',
  exit_code integer,
  stdout_artifact_id uuid references artifact(id),
  stderr_artifact_id uuid references artifact(id),
  result_artifact_id uuid references artifact(id),
  error text not null default '',
  started_at timestamptz not null default now(),
  finished_at timestamptz,
  unique (task_id, attempt)
);
create index run_task_idx on run (task_id);

create table metric_definition (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenant(id),
  key text not null,
  unit text not null,
  direction text not null check (direction in ('lower','higher','neutral')),
  version text not null default '1',
  description text not null default '',
  unique (tenant_id, key, version)
);

create table metric_observation (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenant(id),
  run_id uuid not null references run(id),
  metric_key text not null,
  metric_version text not null default '1',
  value double precision not null,
  unit text not null,
  aggregation text not null default 'point',
  trial integer,
  provenance jsonb not null default '{}'::jsonb,
  created_at timestamptz not null default now(),
  check (value = value)
);
create trigger metric_observation_immutable before update or delete on metric_observation
  for each row execute function forbid_mutation();
create index metric_obs_run_idx on metric_observation (run_id);

create table evidence (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenant(id),
  claim_id uuid not null references claim(id),
  contract_id uuid not null references experiment_contract(id),
  branch_id uuid not null references experiment_branch(id),
  run_ids uuid[] not null,
  verdict text not null check (verdict in ('supported','contradicted','inconclusive','scaled','invalid_protocol','blocked')),
  scope jsonb not null,
  summary jsonb not null,
  evaluator_version text not null,
  artifact_id uuid references artifact(id),
  created_at timestamptz not null default now()
);
create trigger evidence_immutable before update or delete on evidence
  for each row execute function forbid_mutation();
create index evidence_claim_idx on evidence (claim_id);

create table verification (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenant(id),
  evidence_id uuid not null references evidence(id),
  method text not null,
  status text not null check (status in ('passed','failed','warning')),
  details jsonb not null default '{}'::jsonb,
  created_at timestamptz not null default now()
);
create trigger verification_immutable before update or delete on verification
  for each row execute function forbid_mutation();

create table failure_record (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenant(id),
  project_id uuid references project(id),
  run_id uuid references run(id),
  signature text not null,
  category text not null check (category in ('scientific_negative','implementation','resource','invalid_protocol','uncertainty')),
  cause text not null default '',
  cause_status text not null default 'hypothesized' check (cause_status in ('confirmed','hypothesized')),
  conditions jsonb not null default '{}'::jsonb,
  attempted_fix text not null default '',
  outcome text not null default 'open' check (outcome in ('open','resolved','workaround','not_reproducible')),
  workaround text not null default '',
  confidence numeric(4,3) check (confidence >= 0 and confidence <= 1),
  created_at timestamptz not null default now()
);
create index failure_sig_idx on failure_record (tenant_id, signature);

-- Context, router, memory -----------------------------------------------------
create table context_manifest (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenant(id),
  task_id uuid references task(id),
  policy_version text not null,
  token_budget integer not null,
  tokens_used integer not null,
  hash text not null,
  manifest jsonb not null,
  created_at timestamptz not null default now()
);
create trigger context_manifest_immutable before update or delete on context_manifest
  for each row execute function forbid_mutation();

create table model_profile (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenant(id),
  provider text not null,
  model_id text not null,
  task_bucket text not null,
  alpha integer not null default 1 check (alpha > 0),
  beta integer not null default 1 check (beta > 0),
  invocations integer not null default 0,
  verified_success integer not null default 0,
  cost_micros bigint not null default 0,
  latency_ms bigint not null default 0,
  profile_version integer not null default 1,
  updated_at timestamptz not null default now(),
  unique (tenant_id, provider, model_id, task_bucket)
);

create table model_invocation (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenant(id),
  task_id uuid references task(id),
  provider text not null,
  model_id text not null,
  task_bucket text not null default '',
  status text not null check (status in ('succeeded','failed','rate_limited','timeout')),
  input_tokens integer not null default 0,
  output_tokens integer not null default 0,
  cost_micros bigint not null default 0,
  latency_ms integer not null default 0,
  request_hash text not null default '',
  response_hash text not null default '',
  error text not null default '',
  created_at timestamptz not null default now()
);
create trigger model_invocation_immutable before update or delete on model_invocation
  for each row execute function forbid_mutation();

create table memo_entry (
  cache_key text primary key,
  tenant_id uuid not null references tenant(id),
  code_hash text not null,
  dataset_hash text not null,
  env_hash text not null,
  hardware_hash text not null,
  params_hash text not null,
  metric_version text not null,
  protocol_version text not null,
  determinism text not null check (determinism in ('deterministic','stochastic')),
  run_id uuid references run(id),
  artifact_id uuid references artifact(id),
  created_at timestamptz not null default now()
);

-- Budget ----------------------------------------------------------------------
create table budget_account (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenant(id),
  project_id uuid not null references project(id),
  currency text not null default 'USD',
  hard_cap_micros bigint not null check (hard_cap_micros >= 0),
  reserved_micros bigint not null default 0 check (reserved_micros >= 0),
  spent_micros bigint not null default 0 check (spent_micros >= 0),
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  unique (project_id, currency),
  check (reserved_micros + spent_micros <= hard_cap_micros)
);
create trigger budget_account_touch before update on budget_account for each row execute function touch_updated_at();

create table budget_reservation (
  id uuid primary key default gen_random_uuid(),
  account_id uuid not null references budget_account(id),
  task_id uuid references task(id),
  amount_micros bigint not null check (amount_micros >= 0),
  state text not null default 'held' check (state in ('held','committed','released','uncertain')),
  idempotency_key text not null unique,
  expires_at timestamptz,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);
create trigger reservation_touch before update on budget_reservation for each row execute function touch_updated_at();

create table budget_ledger (
  id bigserial primary key,
  tenant_id uuid not null references tenant(id),
  account_id uuid not null references budget_account(id),
  reservation_id uuid references budget_reservation(id),
  kind text not null check (kind in ('reserve','commit','release','reconcile','uncertain')),
  amount_micros bigint not null,
  balance_after_micros bigint not null,
  reserved_after_micros bigint not null,
  idempotency_key text not null unique,
  note text not null default '',
  created_at timestamptz not null default now()
);
create trigger ledger_immutable before update or delete on budget_ledger
  for each row execute function forbid_mutation();

-- Events, outbox, reports -----------------------------------------------------
create table event (
  seq bigserial primary key,
  tenant_id uuid not null references tenant(id),
  aggregate_type text not null,
  aggregate_id uuid not null,
  type text not null,
  actor_id uuid references actor(id),
  correlation_id text not null default '',
  payload jsonb not null default '{}'::jsonb,
  created_at timestamptz not null default now()
);
create trigger event_immutable before update or delete on event
  for each row execute function forbid_mutation();
create index event_tenant_seq_idx on event (tenant_id, seq);

create table outbox (
  id bigserial primary key,
  tenant_id uuid not null references tenant(id),
  topic text not null,
  payload jsonb not null,
  created_at timestamptz not null default now(),
  published_at timestamptz,
  attempts integer not null default 0
);
create index outbox_pending_idx on outbox (published_at, id);

create table report (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenant(id),
  project_id uuid not null references project(id),
  status text not null default 'draft' check (status in ('draft','published')),
  title text not null,
  body_md text not null,
  evidence_ids uuid[] not null default '{}',
  limitations text not null default '',
  created_at timestamptz not null default now()
);

create table research_graph_edge (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenant(id),
  src_type text not null,
  src_id uuid not null,
  rel text not null check (rel in ('ASSERTS','CITES','DEPENDS_ON','IMPLEMENTS','TESTS','SUPPORTS','CONTRADICTS','USES_DATASET','PRODUCES','FAILED_UNDER','REUSES','DERIVED_FROM')),
  dst_type text not null,
  dst_id uuid not null,
  status text not null default 'asserted' check (status in ('asserted','reviewed','retracted')),
  confidence numeric(4,3),
  provenance jsonb not null default '{}'::jsonb,
  version integer not null default 1,
  created_at timestamptz not null default now(),
  unique (src_type, src_id, rel, dst_type, dst_id, version)
);
create index graph_src_idx on research_graph_edge (tenant_id, src_type, src_id);
create index graph_dst_idx on research_graph_edge (tenant_id, dst_type, dst_id);
