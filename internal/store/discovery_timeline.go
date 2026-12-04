package store

import (
	"context"
	"time"
)

type DiscoveryDay struct {
	Day      string `json:"day"`
	Papers   int64  `json:"papers"`
	Articles int64  `json:"articles"`
}

// DiscoveryTimeline returns UTC first-observation counts, including empty days.
func (s *Store) DiscoveryTimeline(ctx context.Context, tenantID string) ([]DiscoveryDay, error) {
	rows, err := s.Pool.Query(ctx, `with days as (
		select generate_series((now() at time zone 'UTC')::date - 13,
			(now() at time zone 'UTC')::date, interval '1 day')::date as day
	), counts as (
		select (first_seen_at at time zone 'UTC')::date as day,
			count(*) filter (where kind='paper') as papers,
			count(*) filter (where kind='article') as articles
		from publication where tenant_id=$1 and first_seen_at >= now() - interval '14 days'
		group by 1
	)
	select days.day, coalesce(counts.papers,0), coalesce(counts.articles,0)
	from days left join counts using(day) order by days.day`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]DiscoveryDay, 0, 14)
	for rows.Next() {
		var day time.Time
		var item DiscoveryDay
		if err := rows.Scan(&day, &item.Papers, &item.Articles); err != nil {
			return nil, err
		}
		item.Day = day.Format("2006-01-02")
		out = append(out, item)
	}
	return out, rows.Err()
}
