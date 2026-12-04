package store

import (
	"context"
	"time"
)

// DiscoverySummary reports persisted legacy catalog state, not scientific findings.
type DiscoverySummary struct {
	Publications int64      `json:"publications"`
	Papers       int64      `json:"papers"`
	Articles     int64      `json:"articles"`
	Versions     int64      `json:"versions"`
	ReviewItems  int64      `json:"review_items"`
	Sources      int64      `json:"sources"`
	SourceErrors int64      `json:"source_errors"`
	Runs         int64      `json:"runs"`
	DraftReports int64      `json:"draft_reports"`
	LatestSeen   *time.Time `json:"latest_seen_at"`
}

func (s *Store) DiscoverySummary(ctx context.Context, tenantID string) (DiscoverySummary, error) {
	var out DiscoverySummary
	err := s.Pool.QueryRow(ctx, `select
		(select count(*) from publication where tenant_id=$1),
		(select count(*) from publication where tenant_id=$1 and kind='paper'),
		(select count(*) from publication where tenant_id=$1 and kind='article'),
		(select count(*) from publication_version v join publication p on p.id=v.publication_id where p.tenant_id=$1),
		(select count(*) from discovery_review where tenant_id=$1),
		(select count(*) from source where tenant_id=$1 and enabled),
		(select count(*) from source where tenant_id=$1 and enabled and consecutive_failures>0),
		(select count(*) from run where tenant_id=$1),
		(select count(*) from report where tenant_id=$1 and status='draft'),
		(select max(first_seen_at) from publication where tenant_id=$1)`, tenantID).Scan(
		&out.Publications, &out.Papers, &out.Articles, &out.Versions,
		&out.ReviewItems, &out.Sources, &out.SourceErrors, &out.Runs,
		&out.DraftReports, &out.LatestSeen)
	return out, err
}
