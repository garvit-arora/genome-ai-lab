import type { Metadata } from "next";
import { publishedPapers } from "../../member-store";
import ClaimsForm from "./claims-form";

export const metadata: Metadata = { title: "Research claims", robots: { index: false, follow: false } };
export const dynamic = "force-dynamic";
export default async function Claims() { let papers = null; try { papers = await publishedPapers(100); } catch { /* Explicit unavailable state. */ } return <><h1 className="visually-hidden">Research claims</h1><p className="dashboard-intro">Report suspected plagiarism or misattribution in a paper published here.</p>{papers === null ? <p className="state-message">Published paper catalog unavailable.</p> : papers.length ? <ClaimsForm papers={papers.map(p => ({ id: p.submission_id, title: p.title }))} /> : <p className="state-message">There are no published Genome AI Labs papers to select yet. Claims intake opens when publication review is operating.</p>}<p className="dashboard-empty">A submitted allegation is reviewed; it does not establish misconduct.</p></>; }
