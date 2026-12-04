import type { Metadata } from "next";
import { observationDate, readList, readObject, type DiscoverySummary, type Source } from "../../workbench/data";

export const metadata: Metadata = { title: "Research sources", robots: { index: false, follow: false } };
export const dynamic = "force-dynamic";

export default async function Sources() {
  const [sources, summary] = await Promise.all([
    readList<Source>("/v1/sources"),
    readObject<DiscoverySummary>("/v1/discovery/summary"),
  ]);
  return <>
    <h1 className="visually-hidden">Sources</h1><p className="dashboard-intro">Registered feeds and their most recent successful poll.</p>
    <div className="section-line"><h2>Source health</h2><span>{summary ? `${summary.sources} registered · ${summary.source_errors} reporting errors` : "Summary unavailable"}</span></div>
    {sources === null ? <p className="state-message">Source health unavailable. Check the Go API.</p> : sources.length === 0 ? <p className="state-message">No sources registered.</p> : <ul className="source-grid">{sources.map(source => <li key={source.id}><strong>{source.name}</strong><span>{!source.enabled ? "Adapter pending" : source.consecutive_failures > 0 ? `${source.consecutive_failures} consecutive poll failures` : source.last_success_at ? `Last success ${observationDate(source.last_success_at)} UTC` : "Awaiting first poll"}</span></li>)}</ul>}
    <p className="dashboard-empty">Feed cadence is controlled by each source's due time and retry policy. A five minute scheduler check does not guarantee new papers every five minutes.</p>
  </>;
}
