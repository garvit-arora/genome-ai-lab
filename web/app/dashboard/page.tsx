import type { Metadata } from "next";
import Link from "next/link";
import { observationDate, readList, readObject, safeSourceURL, type DiscoveryDay, type DiscoverySummary, type Publication, type Review, type Source } from "../workbench/data";

export const metadata: Metadata = { title: "Dashboard", robots: { index: false, follow: false } };
export const dynamic = "force-dynamic";

export default async function Dashboard() {
  const [summary, publications, reviews, sources, timeline] = await Promise.all([
    readObject<DiscoverySummary>("/v1/discovery/summary"),
    readList<Publication>("/v1/publications?limit=8&offset=0"),
    readList<Review>("/v1/discovery/reviews"),
    readList<Source>("/v1/sources"),
    readList<DiscoveryDay>("/v1/discovery/timeline"),
  ]);
  const maxIntake = Math.max(1, ...(timeline || []).map((item) => item.papers + item.articles));
  return <> 
      <h1 className="visually-hidden">Overview</h1><p className="dashboard-intro">Observed literature and recorded work. Counts come from the local research API.</p>
      {summary === null ? <p className="state-message">Dashboard data unavailable. Check the Go API.</p> : <>
        <dl className="metric-grid">
          <div><dt>Publications</dt><dd>{summary.publications.toLocaleString()}</dd></div>
          <div><dt>Papers</dt><dd>{summary.papers.toLocaleString()}</dd></div>
          <div><dt>Review items</dt><dd>{summary.review_items.toLocaleString()}</dd></div>
          <div><dt>Draft reports</dt><dd>{summary.draft_reports.toLocaleString()}</dd></div>
        </dl>
        <p className="dashboard-timestamp">{summary.latest_seen_at ? `Latest observation ${observationDate(summary.latest_seen_at)} UTC` : "No publication observations yet"} · {summary.versions.toLocaleString()} stored versions · {summary.runs} experimental runs</p>
      </>}
      <section className="dashboard-trend" aria-labelledby="trend-heading"><div className="section-line"><h2 id="trend-heading">Literature intake</h2><span>Past 14 days · UTC</span></div>
        {timeline === null ? <p className="state-message">Intake history unavailable.</p> : <div className="trend-bars" role="img" aria-label="Daily paper and article intake for the past 14 days">{timeline.map((day) => {
          const height = Math.round(100 * (day.papers + day.articles) / maxIntake);
          return <div className="trend-day" key={day.day} title={`${day.day}: ${day.papers} papers, ${day.articles} articles`}><div className="trend-track">{height > 0 && <div className="trend-bar" style={{ height: `${height}%` }} />}</div><span>{day.day.slice(5)}</span></div>;
        })}</div>}
        <p className="record-meta">Bars count first observations, not new scientific findings.</p>
      </section>
      <div className="dashboard-columns">
        <section aria-labelledby="recent-heading"><div className="section-line"><h2 id="recent-heading">Latest literature</h2><Link href="/dashboard/news">All news</Link></div>
          {publications === null ? <p className="state-message">Literature unavailable.</p> : publications.length === 0 ? <p className="state-message">No publications collected.</p> : <ul className="dashboard-list">{publications.map((item) => <li key={item.id}><span className="dashboard-kicker">{item.kind === "paper" ? "Paper" : "Article"} · {observationDate(item.first_seen_at)}</span>{safeSourceURL(item.canonical_url) ? <a href={item.canonical_url} rel="noreferrer">{item.title}</a> : <span>{item.title}</span>}</li>)}</ul>}
        </section>
        <section id="research" aria-labelledby="research-heading"><div className="section-line"><h2 id="research-heading">Research progress</h2><Link href="/dashboard/research">View progress</Link></div>
          <p className="dashboard-copy">The system has collected sources and queued review work. An observed paper is not a reproduced result.</p>
          {reviews === null ? <p className="state-message">Review state unavailable.</p> : <ul className="dashboard-list compact">{reviews.slice(0, 5).map((item) => <li key={item.publication_version_id}><span className="dashboard-kicker">{item.action === "review_paper_methodology" ? "Methodology review queued" : "Article triage queued"}</span><span>{item.title}</span></li>)}</ul>}
          {summary && summary.draft_reports === 0 && <p className="dashboard-empty">No draft research papers yet. No verified experiment or manuscript has been produced.</p>}
        </section>
      </div>
      <section id="sources" aria-labelledby="sources-heading" className="dashboard-sources"><div className="section-line"><h2 id="sources-heading">Sources</h2><Link href="/dashboard/sources">All sources</Link><span>{summary ? `${summary.source_errors} reporting errors` : "Status unavailable"}</span></div>
        {sources === null ? <p className="state-message">Source health unavailable.</p> : <ul className="source-grid">{sources.map((source) => <li key={source.id}><strong>{source.name}</strong><span>{source.consecutive_failures > 0 ? `${source.consecutive_failures} consecutive failures` : source.last_success_at ? `Last success ${observationDate(source.last_success_at)} UTC` : "Awaiting first poll"}</span></li>)}</ul>}
      </section>
  </>;
}
