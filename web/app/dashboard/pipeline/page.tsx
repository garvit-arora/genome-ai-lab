import type { Metadata } from "next";
import Link from "next/link";
import { readObject, type DiscoverySummary } from "../../workbench/data";

export const metadata: Metadata = { title: "Research pipeline", robots: { index: false, follow: false } };
export const dynamic = "force-dynamic";

export default async function Pipeline() {
  const summary = await readObject<DiscoverySummary>("/v1/discovery/summary");
  const stages = summary && [
    { name: "Discover", count: summary.publications, detail: "Distinct papers and articles observed by approved feeds", href: "/dashboard/news" },
    { name: "Review queue", count: summary.review_items, detail: "Version-linked items awaiting scientific review", href: "/dashboard/research" },
    { name: "Experiments", count: summary.runs, detail: "Recorded experimental runs", href: "/dashboard/research" },
    { name: "Draft reports", count: summary.draft_reports, detail: "Research manuscripts recorded by the system", href: "/dashboard/files" },
  ];
  return <>
    <h1 className="visually-hidden">Research pipeline</h1><p className="dashboard-intro">Recorded stages of the local research process.</p>
    {summary && <div className="pipeline-architecture" aria-label="Research workflow">
      <div><span>01 / Discover</span><strong>{summary.publications.toLocaleString()}</strong><small>Observed publications</small></div>
      <div><span>02 / Review</span><strong>{summary.review_items.toLocaleString()}</strong><small>Queued methodology reviews</small></div>
      <div><span>03 / Test</span><strong>{summary.runs.toLocaleString()}</strong><small>Recorded runs</small></div>
      <div><span>04 / Report</span><strong>{summary.draft_reports.toLocaleString()}</strong><small>Draft reports</small></div>
    </div>}
    {stages ? <ol className="pipeline-list">{stages.map((stage, index) => <li key={stage.name}><span className="dashboard-kicker">{String(index + 1).padStart(2, "0")} / {stage.name}</span><div><strong>{stage.count.toLocaleString()}</strong><span>{stage.detail}</span><Link href={stage.href}>View</Link></div></li>)}</ol> : <p className="state-message">Pipeline data unavailable. Check the Go API.</p>}
    <p className="dashboard-empty">A queued review is not a completed experiment. Automated claim extraction, isolated runs and verified report generation are not yet active.</p>
  </>;
}
