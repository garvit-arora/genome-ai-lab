import type { Metadata } from "next";
import { readList, readObject, type DiscoverySummary, type Review } from "../workbench/data";

export const metadata: Metadata = { title: "Research progress", robots: { index: false, follow: false } };
export const dynamic = "force-dynamic";

export default async function PublicResearch() {
  const [summary, reviews] = await Promise.all([
    readObject<DiscoverySummary>("/v1/discovery/summary"),
    readList<Review>("/v1/discovery/reviews"),
  ]);
  return <main className="workbench shell" id="content">
    <p className="eyebrow">Genome AI Labs / activity</p><h1>Research progress</h1>
    <p className="workbench-intro">The public activity record distinguishes collected literature from experimental and verified output.</p>
    <div className="workspace-grid"><section aria-labelledby="progress-heading"><h2 id="progress-heading">Recorded work</h2>
      {summary === null ? <p className="state-message">Research summary unavailable.</p> : <ul className="record-list"><li>Publications observed <strong>{summary.publications.toLocaleString()}</strong></li><li>Review items queued <strong>{summary.review_items.toLocaleString()}</strong></li><li>Experimental runs <strong>{summary.runs.toLocaleString()}</strong></li><li>Draft reports <strong>{summary.draft_reports.toLocaleString()}</strong></li></ul>}
      <p className="workbench-intro">A collected paper or queued review is not a verified finding. Experimental execution and manuscript generation are still under development.</p>
    </section><aside aria-labelledby="queue-heading"><h2 id="queue-heading">Latest review items</h2>
      {reviews === null ? <p className="state-message">Review queue unavailable.</p> : reviews.length === 0 ? <p className="state-message">No review items queued.</p> : <ul className="record-list">{reviews.slice(0, 8).map(item => <li key={item.publication_version_id}><span className="record-title">{item.title}</span><span className="record-meta">{item.action === "review_paper_methodology" ? "Methodology review" : "Article triage"} · {item.source}</span></li>)}</ul>}
    </aside></div>
  </main>;
}
