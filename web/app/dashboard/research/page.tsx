import type { Metadata } from "next";
import { readList, readObject, safeSourceURL, type DiscoverySummary, type Review } from "../../workbench/data";

export const metadata: Metadata = { title: "Research progress", robots: { index: false, follow: false } };
export const dynamic = "force-dynamic";

export default async function ResearchProgress() {
  const [summary, reviews] = await Promise.all([
    readObject<DiscoverySummary>("/v1/discovery/summary"),
    readList<Review>("/v1/discovery/reviews"),
  ]);
  return <>
    <h1 className="visually-hidden">Research progress</h1><p className="dashboard-intro">Queued review work and recorded scientific output.</p>
    {summary ? <dl className="metric-grid"><div><dt>Review items</dt><dd>{summary.review_items.toLocaleString()}</dd></div><div><dt>Experimental runs</dt><dd>{summary.runs.toLocaleString()}</dd></div><div><dt>Draft reports</dt><dd>{summary.draft_reports.toLocaleString()}</dd></div></dl> : <p className="state-message">Research summary unavailable.</p>}
    <p className="dashboard-empty">Observed publications and queued reviews do not establish scientific verification. There are no automatically generated findings to report unless a run and independent evaluation are recorded.</p>
    <section className="dashboard-sources" aria-labelledby="review-heading"><div className="section-line"><h2 id="review-heading">Latest review queue</h2><span>Up to 50 recent items</span></div>
      {reviews === null ? <p className="state-message">Review queue unavailable.</p> : reviews.length === 0 ? <p className="state-message">No review work queued.</p> : <ul className="dashboard-list">{reviews.map(item => <li key={item.publication_version_id}><span className="dashboard-kicker">{item.action === "review_paper_methodology" ? "Paper methodology review" : "Article triage"} · {item.source}{item.version ? ` · Version ${item.version}` : ""}</span>{safeSourceURL(item.url) ? <a href={item.url} rel="noreferrer">{item.title}</a> : <span>{item.title}</span>}</li>)}</ul>}
    </section>
  </>;
}
