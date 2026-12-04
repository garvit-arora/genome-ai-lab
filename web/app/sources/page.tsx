import type { Metadata } from "next";
import { observationDate, readList, type Source } from "../workbench/data";

export const metadata: Metadata = { title: "Research sources", robots: { index: false, follow: false } };
export const dynamic = "force-dynamic";

export default async function PublicSources() {
  const sources = await readList<Source>("/v1/sources");
  return <main className="workbench shell" id="content">
    <p className="eyebrow">Genome AI Labs / literature</p><h1>Sources</h1>
    <p className="workbench-intro">Configured research feeds and their latest successful polls.</p>
    <section aria-labelledby="source-heading"><h2 id="source-heading">Source health</h2>
      {sources === null ? <p className="state-message">Source health unavailable. Check the local Go API.</p> : sources.length === 0 ? <p className="state-message">No sources registered.</p> : <ul className="record-list">{sources.map(source => <li key={source.id}><strong>{source.name}</strong><span className={`record-meta${source.consecutive_failures ? " attention" : ""}`}>{!source.enabled ? "Adapter pending" : source.consecutive_failures ? `${source.consecutive_failures} consecutive poll failures` : source.last_success_at ? `Last successful poll · ${observationDate(source.last_success_at)} UTC` : "Awaiting first poll"}</span></li>)}</ul>}
    </section>
  </main>;
}
