create table discovery_review (
  tenant_id uuid not null references tenant(id),
  publication_version_id uuid not null references publication_version(id),
  queued_at timestamptz not null default now(),
  action text not null check (action in ('review_paper_methodology','triage_article')),
  primary key (tenant_id, publication_version_id)
);

create index discovery_review_latest_idx
  on discovery_review (tenant_id, queued_at desc, publication_version_id desc);

create trigger discovery_review_immutable before update or delete on discovery_review
  for each row execute function forbid_mutation();
