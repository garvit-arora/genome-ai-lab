// Package store is the authoritative PostgreSQL persistence layer. It contains
// no policy decisions; the kernel enforces authorization and state transitions.
package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/ailab/researchos/internal/db"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct{ Pool *pgxpool.Pool }

func New(pool *pgxpool.Pool) *Store { return &Store{Pool: pool} }

// LocalTenantID resolves the fixed tenant used by the development discovery command.
func (s *Store) LocalTenantID(ctx context.Context) (string, error) {
	var id string
	err := s.Pool.QueryRow(ctx, `select id from tenant where slug='local'`).Scan(&id)
	return id, err
}

func (s *Store) WithTx(ctx context.Context, fn func(pgx.Tx) error) error {
	return db.WithTx(ctx, s.Pool, fn)
}

type Tenant struct {
	ID   string
	Slug string
	Name string
}

type Actor struct {
	ID       string
	TenantID string
	Name     string
	Role     string
	Kind     string
}

// EnsureTenant creates the default tenant and actor identities idempotently.
func (s *Store) EnsureTenant(ctx context.Context, slug, name string, actors map[string]string) (Tenant, map[string]Actor, error) {
	var t Tenant
	err := s.WithTx(ctx, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `insert into tenant(slug,name) values($1,$2)
			on conflict (slug) do update set name=excluded.name
			returning id,slug,name`, slug, name).Scan(&t.ID, &t.Slug, &t.Name)
		if err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return t, nil, err
	}
	out := map[string]Actor{}
	for actorName, role := range actors {
		a, err := s.EnsureActor(ctx, t.ID, actorName, role, "human")
		if err != nil {
			return t, nil, err
		}
		out[role] = a
	}
	return t, out, nil
}

func (s *Store) EnsureActor(ctx context.Context, tenantID, name, role, kind string) (Actor, error) {
	var a Actor
	err := s.Pool.QueryRow(ctx, `insert into actor(tenant_id,name,role,kind) values($1,$2,$3,$4)
		on conflict (tenant_id,name) do update set role=excluded.role, kind=excluded.kind
		returning id,tenant_id,name,role,kind`, tenantID, name, role, kind).
		Scan(&a.ID, &a.TenantID, &a.Name, &a.Role, &a.Kind)
	return a, err
}

// Event is an append-only audit record.
type Event struct {
	Seq           int64           `json:"seq"`
	AggregateType string          `json:"aggregate_type"`
	AggregateID   string          `json:"aggregate_id"`
	Type          string          `json:"type"`
	ActorID       *string         `json:"actor_id,omitempty"`
	ActorName     string          `json:"actor_name,omitempty"`
	CorrelationID string          `json:"correlation_id"`
	Payload       json.RawMessage `json:"payload"`
	CreatedAt     time.Time       `json:"created_at"`
}

// AppendEvent adds an immutable audit event and a transactional outbox row.
func AppendEvent(ctx context.Context, tx pgx.Tx, tenantID, aggregateType, aggregateID, eventType, actorID, correlationID string, payload any) error {
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	var actor *string
	if actorID != "" {
		actor = &actorID
	}
	if _, err := tx.Exec(ctx, `insert into event(tenant_id,aggregate_type,aggregate_id,type,actor_id,correlation_id,payload)
		values($1,$2,$3,$4,$5,$6,$7)`, tenantID, aggregateType, aggregateID, eventType, actor, correlationID, raw); err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `insert into outbox(tenant_id,topic,payload) values($1,$2,$3)`,
		tenantID, aggregateType+"."+eventType, raw)
	return err
}

type Project struct {
	ID          string    `json:"id"`
	TenantID    string    `json:"tenant_id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

func (s *Store) CreateProject(ctx context.Context, tenantID, name, description string) (Project, error) {
	var p Project
	err := s.Pool.QueryRow(ctx, `insert into project(tenant_id,name,description) values($1,$2,$3)
		returning id,tenant_id,name,description,status,created_at`, tenantID, name, description).
		Scan(&p.ID, &p.TenantID, &p.Name, &p.Description, &p.Status, &p.CreatedAt)
	return p, err
}

func (s *Store) ListProjects(ctx context.Context, tenantID string) ([]Project, error) {
	rows, err := s.Pool.Query(ctx, `select id,tenant_id,name,description,status,created_at from project where tenant_id=$1 order by created_at desc`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Project{}
	for rows.Next() {
		var p Project
		if err := rows.Scan(&p.ID, &p.TenantID, &p.Name, &p.Description, &p.Status, &p.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) GetProject(ctx context.Context, tenantID, id string) (Project, error) {
	var p Project
	err := s.Pool.QueryRow(ctx, `select id,tenant_id,name,description,status,created_at from project where tenant_id=$1 and id=$2`, tenantID, id).
		Scan(&p.ID, &p.TenantID, &p.Name, &p.Description, &p.Status, &p.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, db.ErrNotFound
	}
	return p, err
}

// Source is an editable discovery source with health state.
type Source struct {
	ID                 string     `json:"id"`
	TenantID           string     `json:"tenant_id"`
	Slug               string     `json:"slug"`
	Name               string     `json:"name"`
	Organization       string     `json:"organization"`
	Kind               string     `json:"kind"`
	URL                string     `json:"url"`
	Enabled            bool       `json:"enabled"`
	ParserVersion      string     `json:"parser_version"`
	PollIntervalSecond int        `json:"poll_interval_seconds"`
	LicenseNotes       string     `json:"license_notes"`
	ETag               string     `json:"etag,omitempty"`
	LastModified       string     `json:"last_modified,omitempty"`
	LastSuccessAt      *time.Time `json:"last_success_at,omitempty"`
	LastErrorAt        *time.Time `json:"last_error_at,omitempty"`
	LastError          string     `json:"last_error,omitempty"`
	ConsecutiveFailure int        `json:"consecutive_failures"`
	NextPollAt         time.Time  `json:"next_poll_at"`
}

func (s *Store) UpsertSource(ctx context.Context, tenantID string, in Source) (Source, error) {
	var o Source
	err := s.Pool.QueryRow(ctx, `insert into source(tenant_id,slug,name,organization,kind,url,enabled,parser_version,poll_interval_seconds,license_notes)
		values($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
		on conflict (tenant_id,slug) do update set name=excluded.name, organization=excluded.organization,
		  kind=excluded.kind, url=excluded.url, enabled=excluded.enabled, parser_version=excluded.parser_version,
		  poll_interval_seconds=excluded.poll_interval_seconds, license_notes=excluded.license_notes
		returning id,tenant_id,slug,name,organization,kind,url,enabled,parser_version,poll_interval_seconds,
		  license_notes,coalesce(etag,''),coalesce(last_modified,''),last_success_at,last_error_at,
		  coalesce(last_error,''),consecutive_failures,next_poll_at`,
		tenantID, in.Slug, in.Name, in.Organization, in.Kind, in.URL, in.Enabled, in.ParserVersion, in.PollIntervalSecond, in.LicenseNotes).
		Scan(&o.ID, &o.TenantID, &o.Slug, &o.Name, &o.Organization, &o.Kind, &o.URL, &o.Enabled, &o.ParserVersion,
			&o.PollIntervalSecond, &o.LicenseNotes, &o.ETag, &o.LastModified, &o.LastSuccessAt, &o.LastErrorAt,
			&o.LastError, &o.ConsecutiveFailure, &o.NextPollAt)
	return o, err
}

func scanSource(row pgx.Row) (Source, error) {
	var o Source
	err := row.Scan(&o.ID, &o.TenantID, &o.Slug, &o.Name, &o.Organization, &o.Kind, &o.URL, &o.Enabled,
		&o.ParserVersion, &o.PollIntervalSecond, &o.LicenseNotes, &o.ETag, &o.LastModified,
		&o.LastSuccessAt, &o.LastErrorAt, &o.LastError, &o.ConsecutiveFailure, &o.NextPollAt)
	return o, err
}

const sourceCols = `id,tenant_id,slug,name,organization,kind,url,enabled,parser_version,poll_interval_seconds,
license_notes,coalesce(etag,''),coalesce(last_modified,''),last_success_at,last_error_at,coalesce(last_error,''),
consecutive_failures,next_poll_at`

func (s *Store) ListSources(ctx context.Context, tenantID string) ([]Source, error) {
	rows, err := s.Pool.Query(ctx, `select `+sourceCols+` from source where tenant_id=$1 order by name`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Source{}
	for rows.Next() {
		o, err := scanSource(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

func (s *Store) GetSource(ctx context.Context, tenantID, id string) (Source, error) {
	o, err := scanSource(s.Pool.QueryRow(ctx, `select `+sourceCols+` from source where tenant_id=$1 and id=$2`, tenantID, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return o, db.ErrNotFound
	}
	return o, err
}

func (s *Store) DueSources(ctx context.Context, tenantID string, limit int) ([]Source, error) {
	rows, err := s.Pool.Query(ctx, `select `+sourceCols+` from source
		where tenant_id=$1 and enabled and next_poll_at <= now() order by next_poll_at limit $2`, tenantID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Source{}
	for rows.Next() {
		o, err := scanSource(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

// MarkSourceSuccess records a healthy poll and schedules the next one.
func (s *Store) MarkSourceSuccess(ctx context.Context, id string, etag, lastModified string, intervalSeconds int) error {
	_, err := s.Pool.Exec(ctx, `update source set etag=nullif($2,''), last_modified=nullif($3,''),
		last_success_at=now(), last_error=null, consecutive_failures=0,
		next_poll_at=now() + make_interval(secs => $4 * (1 + random()*0.2)) where id=$1`,
		id, etag, lastModified, intervalSeconds)
	return err
}

// MarkSourceFailure backs off exponentially with a cap.
func (s *Store) MarkSourceFailure(ctx context.Context, id, message string, intervalSeconds int) error {
	_, err := s.Pool.Exec(ctx, `update source set last_error_at=now(), last_error=$2,
		consecutive_failures=consecutive_failures+1,
		next_poll_at=now() + make_interval(secs => least(86400, $3 * power(2, least(consecutive_failures,6)))) where id=$1`,
		id, message, intervalSeconds)
	return err
}

// Publication is a deduplicated research item; versions are separate.
type Publication struct {
	ID             string     `json:"id"`
	TenantID       string     `json:"tenant_id"`
	Kind           string     `json:"kind"`
	Status         string     `json:"status"`
	Title          string     `json:"title"`
	Abstract       string     `json:"abstract"`
	CanonicalURL   string     `json:"canonical_url"`
	DOI            string     `json:"doi,omitempty"`
	ArxivID        string     `json:"arxiv_id,omitempty"`
	Venue          string     `json:"venue"`
	License        string     `json:"license"`
	PublishedAt    *time.Time `json:"published_at,omitempty"`
	FirstSeenAt    time.Time  `json:"first_seen_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	CurrentVersion int        `json:"current_version"`
	ContentHash    string     `json:"content_hash"`
}

type PublicationInput struct {
	Kind         string
	Title        string
	Abstract     string
	CanonicalURL string
	DOI          string
	ArxivID      string
	Venue        string
	License      string
	PublishedAt  *time.Time
	Authors      []string
	SourceID     string
	ContentHash  string
	Metadata     map[string]any
}

type InsertResult struct {
	PublicationID string `json:"publication_id"`
	Version       int    `json:"version"`
	Created       bool   `json:"created"`
	NewVersion    bool   `json:"new_version"`
}

// UpsertPublication deduplicates by arXiv ID then canonical URL, preserving
// every content revision. The same content hash is a no-op.
func (s *Store) UpsertPublication(ctx context.Context, tenantID string, in PublicationInput) (InsertResult, error) {
	var res InsertResult
	err := s.WithTx(ctx, func(tx pgx.Tx) error {
		var pubID string
		var currentVersion int
		var currentHash string
		q := `select id,current_version,content_hash from publication where tenant_id=$1 and `
		args := []any{tenantID}
		if in.ArxivID != "" {
			q += `arxiv_id=$2 for update`
			args = append(args, in.ArxivID)
		} else {
			q += `canonical_url=$2 for update`
			args = append(args, in.CanonicalURL)
		}
		err := tx.QueryRow(ctx, q, args...).Scan(&pubID, &currentVersion, &currentHash)
		if errors.Is(err, pgx.ErrNoRows) {
			var published any
			if in.PublishedAt != nil {
				published = *in.PublishedAt
			}
			err = tx.QueryRow(ctx, `insert into publication(tenant_id,kind,title,abstract,canonical_url,doi,arxiv_id,venue,license,published_at,content_hash)
				values($1,$2,$3,$4,$5,nullif($6,''),nullif($7,''),$8,$9,$10,$11) returning id`,
				tenantID, in.Kind, in.Title, in.Abstract, in.CanonicalURL, in.DOI, in.ArxivID, in.Venue, in.License, published, in.ContentHash).Scan(&pubID)
			if err != nil {
				return err
			}
			currentVersion = 1
			res.Created = true
		} else if err != nil {
			return err
		}
		if currentHash == in.ContentHash {
			res.PublicationID = pubID
			res.Version = currentVersion
			return nil
		}
		nextVersion := currentVersion + 1
		if res.Created {
			nextVersion = 1
		}
		authors, _ := json.Marshal(in.Authors)
		meta, _ := json.Marshal(in.Metadata)
		if _, err := tx.Exec(ctx, `insert into publication_version(publication_id,version,source_id,title,abstract,authors,content_hash,metadata)
			values($1,$2,nullif($3,'')::uuid,$4,$5,$6,$7,$8)`,
			pubID, nextVersion, in.SourceID, in.Title, in.Abstract, authors, in.ContentHash, meta); err != nil {
			return err
		}
		if !res.Created {
			if _, err := tx.Exec(ctx, `update publication set title=$2,abstract=$3,content_hash=$4,current_version=$5,
				doi=coalesce(nullif($6,''),doi), arxiv_id=coalesce(nullif($7,''),arxiv_id), venue=$8, license=$9,
				published_at=coalesce($10,published_at) where id=$1`,
				pubID, in.Title, in.Abstract, in.ContentHash, nextVersion, in.DOI, in.ArxivID, in.Venue, in.License, in.PublishedAt); err != nil {
				return err
			}
			res.NewVersion = true
		}
		res.PublicationID = pubID
		res.Version = nextVersion
		return nil
	})
	return res, err
}

func scanPublication(row pgx.Row) (Publication, error) {
	var p Publication
	err := row.Scan(&p.ID, &p.TenantID, &p.Kind, &p.Status, &p.Title, &p.Abstract, &p.CanonicalURL,
		&p.DOI, &p.ArxivID, &p.Venue, &p.License, &p.PublishedAt, &p.FirstSeenAt, &p.UpdatedAt, &p.CurrentVersion, &p.ContentHash)
	return p, err
}

const pubCols = `id,tenant_id,kind,status,title,abstract,canonical_url,coalesce(doi,''),coalesce(arxiv_id,''),
venue,license,published_at,first_seen_at,updated_at,current_version,content_hash`

func (s *Store) ListPublications(ctx context.Context, tenantID string, limit, offset int) ([]Publication, error) {
	return s.ListPublicationsKind(ctx, tenantID, "", limit, offset)
}

func (s *Store) ListPublicationsKind(ctx context.Context, tenantID, kind string, limit, offset int) ([]Publication, error) {
	return s.ListPublicationsSorted(ctx, tenantID, kind, "observed", limit, offset)
}

func (s *Store) ListPublicationsSorted(ctx context.Context, tenantID, kind, sortBy string, limit, offset int) ([]Publication, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	order := "first_seen_at desc, id desc"
	if sortBy == "published" {
		order = "published_at desc nulls last, first_seen_at desc, id desc"
	}
	rows, err := s.Pool.Query(ctx, `select `+pubCols+` from publication where tenant_id=$1 and ($2='' or kind=$2) order by `+order+` limit $3 offset $4`, tenantID, kind, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Publication{}
	for rows.Next() {
		p, err := scanPublication(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// SearchPublications searches the tenant's complete catalog without accepting
// SQL wildcard syntax from a user. It is bounded for interactive selection.
func (s *Store) SearchPublications(ctx context.Context, tenantID, kind, query string, limit, offset int) ([]Publication, error) {
	if limit <= 0 || limit > 50 {
		limit = 25
	}
	rows, err := s.Pool.Query(ctx, `select `+pubCols+` from publication
		where tenant_id=$1 and ($2='' or kind=$2)
		and (position(lower($3) in lower(title)) > 0 or lower(coalesce(arxiv_id,''))=lower($3))
		order by first_seen_at desc, id desc limit $4 offset $5`, tenantID, kind, query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Publication{}
	for rows.Next() {
		p, err := scanPublication(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) GetPublication(ctx context.Context, tenantID, id string) (Publication, error) {
	p, err := scanPublication(s.Pool.QueryRow(ctx, `select `+pubCols+` from publication where tenant_id=$1 and id=$2`, tenantID, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return p, db.ErrNotFound
	}
	return p, err
}

// Span is a stored source span.
type Span struct {
	ID        string `json:"id"`
	Locator   string `json:"locator"`
	Section   string `json:"section"`
	CharStart int    `json:"char_start"`
	CharEnd   int    `json:"char_end"`
	Text      string `json:"text"`
	TextHash  string `json:"text_hash"`
}

// InsertSpans stores spans for the current publication version idempotently.
func (s *Store) InsertSpans(ctx context.Context, versionID string, spans []Span) ([]Span, error) {
	out := make([]Span, 0, len(spans))
	err := s.WithTx(ctx, func(tx pgx.Tx) error {
		for _, sp := range spans {
			var got Span
			err := tx.QueryRow(ctx, `insert into source_span(publication_version_id,locator,section,char_start,char_end,text_hash,text)
				values($1,$2,$3,$4,$5,$6,$7)
				on conflict do nothing returning id,locator,section,char_start,char_end,text_hash,text`,
				versionID, sp.Locator, sp.Section, sp.CharStart, sp.CharEnd, sp.TextHash, sp.Text).
				Scan(&got.ID, &got.Locator, &got.Section, &got.CharStart, &got.CharEnd, &got.TextHash, &got.Text)
			if errors.Is(err, pgx.ErrNoRows) {
				err = tx.QueryRow(ctx, `select id,locator,section,char_start,char_end,text_hash,text from source_span
					where publication_version_id=$1 and locator=$2 and text_hash=$3`, versionID, sp.Locator, sp.TextHash).
					Scan(&got.ID, &got.Locator, &got.Section, &got.CharStart, &got.CharEnd, &got.TextHash, &got.Text)
			}
			if err != nil {
				return err
			}
			out = append(out, got)
		}
		return nil
	})
	return out, err
}

func (s *Store) ListSpans(ctx context.Context, versionID string) ([]Span, error) {
	rows, err := s.Pool.Query(ctx, `select id,locator,section,char_start,char_end,text_hash,text from source_span
		where publication_version_id=$1 order by char_start`, versionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Span{}
	for rows.Next() {
		var sp Span
		if err := rows.Scan(&sp.ID, &sp.Locator, &sp.Section, &sp.CharStart, &sp.CharEnd, &sp.TextHash, &sp.Text); err != nil {
			return nil, err
		}
		out = append(out, sp)
	}
	return out, rows.Err()
}

func (s *Store) CurrentVersionID(ctx context.Context, publicationID string, version int) (string, error) {
	var id string
	err := s.Pool.QueryRow(ctx, `select id from publication_version where publication_id=$1 and version=$2`, publicationID, version).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", db.ErrNotFound
	}
	return id, err
}

// Counts is the real operational overview exposed to the UI.
type Counts struct {
	Sources          int64 `json:"sources"`
	Publications     int64 `json:"publications"`
	Claims           int64 `json:"claims"`
	Contracts        int64 `json:"contracts"`
	Tasks            int64 `json:"tasks"`
	TasksReady       int64 `json:"tasks_ready"`
	TasksRunning     int64 `json:"tasks_running"`
	Runs             int64 `json:"runs"`
	Evidence         int64 `json:"evidence"`
	Failures         int64 `json:"failures"`
	Reports          int64 `json:"reports"`
	ModelInvocations int64 `json:"model_invocations"`
	SourcesFailing   int64 `json:"sources_failing"`
}

func (s *Store) Counts(ctx context.Context, tenantID string) (Counts, error) {
	var c Counts
	err := s.Pool.QueryRow(ctx, `select
		(select count(*) from source where tenant_id=$1),
		(select count(*) from publication where tenant_id=$1),
		(select count(*) from claim where tenant_id=$1),
		(select count(*) from experiment_contract where tenant_id=$1),
		(select count(*) from task where tenant_id=$1),
		(select count(*) from task where tenant_id=$1 and status='ready'),
		(select count(*) from task where tenant_id=$1 and status='running'),
		(select count(*) from run where tenant_id=$1),
		(select count(*) from evidence where tenant_id=$1),
		(select count(*) from failure_record where tenant_id=$1),
		(select count(*) from report where tenant_id=$1),
		(select count(*) from model_invocation where tenant_id=$1),
		(select count(*) from source where tenant_id=$1 and consecutive_failures > 0)`, tenantID).
		Scan(&c.Sources, &c.Publications, &c.Claims, &c.Contracts, &c.Tasks, &c.TasksReady, &c.TasksRunning,
			&c.Runs, &c.Evidence, &c.Failures, &c.Reports, &c.ModelInvocations, &c.SourcesFailing)
	return c, err
}

func (s *Store) ListEvents(ctx context.Context, tenantID string, after int64, limit int) ([]Event, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	rows, err := s.Pool.Query(ctx, `select e.seq,e.aggregate_type,e.aggregate_id,e.type,e.actor_id,
		coalesce(a.name,''),e.correlation_id,e.payload,e.created_at
		from event e left join actor a on a.id=e.actor_id
		where e.tenant_id=$1 and e.seq > $2 order by e.seq limit $3`, tenantID, after, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Event{}
	for rows.Next() {
		var e Event
		if err := rows.Scan(&e.Seq, &e.AggregateType, &e.AggregateID, &e.Type, &e.ActorID, &e.ActorName,
			&e.CorrelationID, &e.Payload, &e.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (s *Store) RecentEventCounts(ctx context.Context, tenantID string) (map[string]int64, error) {
	rows, err := s.Pool.Query(ctx, `select type,count(*) from event where tenant_id=$1 and created_at > now() - interval '24 hours' group by type`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int64{}
	for rows.Next() {
		var k string
		var v int64
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		out[k] = v
	}
	return out, rows.Err()
}

func scopeTenant(ctx context.Context, tx pgx.Tx, table, id, tenantID string) error {
	var exists bool
	q := fmt.Sprintf(`select exists(select 1 from %s where id=$1 and tenant_id=$2)`, table)
	if err := tx.QueryRow(ctx, q, id, tenantID).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return db.ErrNotFound
	}
	return nil
}
