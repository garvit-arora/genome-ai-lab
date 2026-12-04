import type { Metadata } from "next";
import Link from "next/link";
import NewsEdition from "../../news-edition";
import { observationDate, readList, safeSourceURL, type Publication } from "../../workbench/data";

export const metadata: Metadata = { title: "Dashboard news", robots: { index: false, follow: false } };
export const dynamic = "force-dynamic";
const PAGE_SIZE = 30;

export default async function DashboardNews({ searchParams }: { searchParams: Promise<{ page?: string; kind?: string; view?: string }> }) {
  const params = await searchParams;
  const kind = params.kind === "paper" || params.kind === "article" ? params.kind : "";
  const newspaper = params.view === "newspaper";
  const requested = params.page && /^\d+$/.test(params.page) ? Number(params.page) : 1;
  const page = Math.max(1, Math.min(334, requested));
  const offset = (page - 1) * PAGE_SIZE;
  const publications = await readList<Publication>(`/v1/publications?limit=${PAGE_SIZE + 1}&offset=${offset}&kind=${kind}`);
  const pageLink = (target: number) => `/dashboard/news?kind=${kind}&page=${target}${newspaper ? "&view=newspaper" : ""}`;
  const items = publications?.slice(0, PAGE_SIZE) || [];
  return <>
    <h1 className="visually-hidden">News</h1><p className="dashboard-intro">Latest papers and articles observed by approved feeds.</p>
    <div className="section-line"><h2>{newspaper ? "News edition" : "Latest observations"}</h2><nav className="news-tabs" aria-label="Dashboard publication type"><Link aria-current={!kind ? "page" : undefined} href={`/dashboard/news${newspaper ? "?view=newspaper" : ""}`}>All</Link><Link aria-current={kind === "paper" ? "page" : undefined} href={`/dashboard/news?kind=paper${newspaper ? "&view=newspaper" : ""}`}>Papers</Link><Link aria-current={kind === "article" ? "page" : undefined} href={`/dashboard/news?kind=article${newspaper ? "&view=newspaper" : ""}`}>Articles</Link></nav></div>
    <nav className="news-view-toggle" aria-label="News display"><Link aria-current={!newspaper ? "page" : undefined} href={`/dashboard/news?kind=${kind}&page=${page}`}>List</Link><Link aria-current={newspaper ? "page" : undefined} href={`/dashboard/news?kind=${kind}&page=${page}&view=newspaper`}>Newspaper</Link></nav>
    {publications === null ? <p className="state-message">Catalog unavailable. Check the Go API.</p> : publications.length === 0 ? <p className="state-message">No publications on this page.</p> : newspaper ? <NewsEdition items={items} page={page} /> : <ul className="dashboard-list">{items.map(item => <li key={item.id}>
      <span className="dashboard-kicker">{item.kind === "paper" ? "Paper" : "Article"} · Version {item.current_version} · {item.published_at ? `Released ${observationDate(item.published_at)} UTC` : `Observed ${observationDate(item.first_seen_at)} UTC`}</span>
      {safeSourceURL(item.canonical_url) ? <a href={item.canonical_url} rel="noreferrer">{item.title}</a> : <span>{item.title}</span>}
      {item.kind === "paper" && /^\d{4}\.\d{4,5}$/.test(item.arxiv_id || "") && <Link className="reader-link" href={`/dashboard/reader/${item.arxiv_id}`}>Read source PDF</Link>}
    </li>)}</ul>}
    <nav className="pager" aria-label="Dashboard news pages">{page > 1 && <Link href={pageLink(page - 1)}>Previous</Link>}<span>Page {page}</span>{publications && publications.length > PAGE_SIZE && offset < 10000 && <Link href={pageLink(page + 1)}>Next</Link>}</nav>
  </>;
}
