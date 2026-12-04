import type { Metadata } from "next";
import Link from "next/link";
import { observationDate, readList, type Publication } from "../../workbench/data";
import { searchPapers } from "../../paper-search";

export const metadata: Metadata = { title: "Dashboard files", robots: { index: false, follow: false } };
export const dynamic = "force-dynamic";

export default async function DashboardFiles({ searchParams }: { searchParams: Promise<{ page?: string; q?: string }> }) {
  const params = await searchParams;
  const requested = params.page;
  const page = requested && /^\d+$/.test(requested) ? Math.max(1, Math.min(201, Number(requested))) : 1;
  const query = (params.q || "").trim().slice(0, 100);
  const invalidQuery = query.length === 1;
  const search = query.length >= 2 ? await searchPapers(query) : null;
  const papers = search ? search.papers?.slice((page - 1) * 50, page * 50 + 1) ?? null : invalidQuery ? [] : await readList<Publication>(`/v1/publications?kind=paper&limit=51&offset=${(page - 1) * 50}`);
  const pageLink = (target: number) => `/dashboard/files?page=${target}${query ? `&q=${encodeURIComponent(query)}` : ""}`;
  return <>
    <h1 className="visually-hidden">Files</h1><p className="dashboard-intro">Source papers in the catalog. PDFs open from arXiv on demand.</p>
    <form className="file-search" action="/dashboard/files" method="get"><label htmlFor="file-query">Search papers</label><div><input id="file-query" name="q" type="search" defaultValue={query} minLength={2} maxLength={100} placeholder="A topic, method, or arXiv ID" /><button type="submit">Search</button></div></form>
    {query && <p className="file-search-note">{invalidQuery ? "Enter at least two characters." : search?.aiAssisted ? "Search expanded with the available AI model; results are matched against paper titles." : "Search matched paper titles and keywords. Semantic full-text search is not active."}</p>}
    <div className="file-table" role="table" aria-label="Dashboard source paper files">
      <div className="file-row file-head" role="row"><span role="columnheader">Paper</span><span role="columnheader">Released</span><span role="columnheader">Open</span></div>
      {papers === null ? <p className="state-message">Source library unavailable.</p> : papers.length === 0 ? <p className="state-message">No papers matched this search.</p> : papers.slice(0, 50).map(paper => <div className="file-row" role="row" key={paper.id}>
        <span role="cell"><strong>{paper.title}</strong><small>{paper.arxiv_id ? `arXiv:${paper.arxiv_id}` : "Source PDF unavailable"} · ID {paper.id} · Observed {observationDate(paper.first_seen_at)}</small></span>
        <span role="cell">{paper.published_at ? observationDate(paper.published_at) : "Unknown"}</span>
        <span role="cell">{paper.arxiv_id && /^\d{4}\.\d{4,5}$/.test(paper.arxiv_id) ? <Link href={`/dashboard/reader/${paper.arxiv_id}`}>Read PDF</Link> : "—"}</span>
      </div>)}
    </div>
    <nav className="pager" aria-label="Dashboard file pages">{page > 1 && <Link href={pageLink(page - 1)}>Previous</Link>}<span>Page {page}</span>{papers && papers.length > 50 && <Link href={pageLink(page + 1)}>Next</Link>}</nav>
  </>;
}
