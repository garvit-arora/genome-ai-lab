import type { Metadata } from "next";
import Link from "next/link";
import { publishedPapers, listSubmissions } from "../../member-store";
import { sessionUserID } from "../../auth";
import { readObject, type DiscoverySummary } from "../../workbench/data";

export const metadata: Metadata = { title: "Our papers", robots: { index: false, follow: false } };
export const dynamic = "force-dynamic";
export default async function Papers() {
  const owner = await sessionUserID();
  let publicPapers = null, ownPapers = null;
  const summary = await readObject<DiscoverySummary>("/v1/discovery/summary");
  try { [publicPapers, ownPapers] = await Promise.all([publishedPapers(), owner ? listSubmissions(owner) : []]); } catch { /* Explicit unavailable states below. */ }
  return <><h1 className="visually-hidden">Our papers</h1><p className="dashboard-intro">Manuscripts created or published through Genome AI Labs.</p>
    <section className="member-section"><h2>Autonomous manuscripts</h2>{summary === null ? <p className="state-message">Research output state unavailable.</p> : summary.draft_reports === 0 ? <p className="state-message">The research system has produced no draft manuscripts yet. Collected literature is not a generated paper.</p> : <p className="state-message">The research API records {summary.draft_reports} draft report(s), but this page cannot safely list or call them verified until a report read contract is available.</p>}</section>
    <section className="member-section"><h2>Published papers</h2>{publicPapers === null ? <p className="state-message">Publication records unavailable.</p> : publicPapers.length ? <ul className="dashboard-list">{publicPapers.map(p => <li key={p.submission_id}><span className="dashboard-kicker">Published · {p.likes} likes</span><strong>{p.title}</strong><span>{p.authors}</span><p>{p.abstract}</p></li>)}</ul> : <p className="state-message">No papers have passed review and publication. Collected source papers appear in Files; they are not our research output.</p>}</section>
    <section className="member-section"><h2>Your submissions</h2>{ownPapers === null ? <p className="state-message">Submissions unavailable.</p> : ownPapers.length ? <ul className="dashboard-list">{ownPapers.map(p => <li key={p.submission_id}><span className="dashboard-kicker">{p.status.replace("_", " ")} · {p.submission_id}</span><strong>{p.title}</strong><span>{p.authors}</span><Link href={`/api/submissions/${p.submission_id}/pdf`}>Download submitted PDF</Link></li>)}</ul> : <p className="state-message">You have not submitted a paper.</p>}</section>
    <p className="dashboard-empty">This page does not count collected or uploaded papers as machine-generated findings. <Link href="/templates/research-manuscript.tex" download>Download the LaTeX manuscript template</Link> for trusted local TeX Live authoring. Server-side compilation is not enabled.</p>
  </>;
}
