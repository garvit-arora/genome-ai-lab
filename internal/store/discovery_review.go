package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

type DiscoveryReview struct {
	PublicationID string    `json:"publication_id"`
	VersionID     string    `json:"publication_version_id"`
	Version       int       `json:"version"`
	Title         string    `json:"title"`
	URL           string    `json:"url"`
	Source        string    `json:"source"`
	Action        string    `json:"action"`
	QueuedAt      time.Time `json:"queued_at"`
}

// QueueDiscoveryReview creates evidence-free review tasks from observed feed
// versions, including backlog from missed runs. A retry cannot enqueue a version twice.
func (s *Store) QueueDiscoveryReview(ctx context.Context, tenantID string) (int64, error) {
	var count int64
	err := s.WithTx(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `insert into discovery_review(tenant_id, publication_version_id, action)
			select p.tenant_id, v.id, case when p.kind='paper' then 'review_paper_methodology' else 'triage_article' end
			from publication_version v join publication p on p.id=v.publication_id
			join source src on src.id=v.source_id and src.tenant_id=p.tenant_id
			where p.tenant_id=$1 and p.status='active'
			and not exists (select 1 from discovery_review r where r.tenant_id=p.tenant_id and r.publication_version_id=v.id)
			order by v.retrieved_at, v.id limit 5000
			on conflict do nothing`, tenantID)
		if err != nil {
			return err
		}
		count = tag.RowsAffected()
		if count == 0 {
			return nil
		}
		return AppendEvent(ctx, tx, tenantID, "discovery", tenantID, "ReviewQueued", "", "", map[string]int64{"versions": count})
	})
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (s *Store) ListDiscoveryReview(ctx context.Context, tenantID string) ([]DiscoveryReview, error) {
	rows, err := s.Pool.Query(ctx, `select p.id, v.id, v.version, v.title, p.canonical_url, src.name, r.action, r.queued_at
		from discovery_review r join publication_version v on v.id=r.publication_version_id
		join publication p on p.id=v.publication_id and p.tenant_id=r.tenant_id
		join source src on src.id=v.source_id and src.tenant_id=r.tenant_id
		where r.tenant_id=$1 order by r.queued_at desc, r.publication_version_id desc limit 50`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []DiscoveryReview{}
	for rows.Next() {
		var item DiscoveryReview
		if err := rows.Scan(&item.PublicationID, &item.VersionID, &item.Version, &item.Title, &item.URL, &item.Source, &item.Action, &item.QueuedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
