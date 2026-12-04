import type { Metadata } from "next";
import Link from "next/link";
import { observationDate, readList, safeSourceURL, type Publication, type Review, type Source } from "../workbench/data";
import NewsEdition from "../news-edition";

export const metadata: Metadata = { title: "Research news", robots: { index: false, follow: false } };
const PAGE_SIZE = 30;
const MAX_OFFSET = 10000;

export default async function News({ searchParams }: { searchParams: Promise<{ page?: string | string[]; kind?: string | string[]; view?: string | string[] }> }) {
  const { page: requestedPage, kind: requestedKind, view } = await searchParams;
  const kind = requestedKind === "paper" || requestedKind === "article" ? requestedKind : "";
  const newspaper = view === "newspaper";
  const candidate = typeof requestedPage === "string" && /^\d+$/.test(requestedPage) ? Number(requestedPage) : 1;
  const page = Math.max(1, Math.min(Math.floor(MAX_OFFSET / PAGE_SIZE) + 1, candidate));
  const offset = (page - 1) * PAGE_SIZE;
  const [publications, sources, reviews] = await Promise.all([
    readList<Publication>(`/v1/publications?limit=${PAGE_SIZE + 1}&offset=${offset}&kind=${kind}`),
    readList<Source>("/v1/sources"),
    readList<Review>("/v1/discovery/reviews"),
  ]);
  return <main className="workbench shell" id="content">
    <p className="eyebrow">Genome AI Labs / literature</p>
    <h1>News</h1>
    <p className="workbench-intro">Papers and articles observed by approved feeds. New items appear when sources publish them; polling cannot guarantee a fixed number.</p>
    <div className="workspace-grid">
      <section aria-labelledby="publications-heading">
        <div className="filters"><h2 id="publications-heading">{newspaper ? "News edition" : "Latest observations"}</h2><nav className="news-tabs" aria-label="Publication type"><Link aria-current={!kind ? "page" : undefined} href={`/news${newspaper ? "?view=newspaper" : ""}`}>All</Link><Link aria-current={kind === "paper" ? "page" : undefined} href={`/news?kind=paper${newspaper ? "&view=newspaper" : ""}`}>Papers</Link><Link aria-current={kind === "article" ? "page" : undefined} href={`/news?kind=article${newspaper ? "&view=newspaper" : ""}`}>Articles</Link></nav></div>
        <nav className="news-view-toggle" aria-label="News display"><Link aria-current={!newspaper ? "page" : undefined} href={`/news?kind=${kind}&page=${page}`}>List</Link><Link aria-current={newspaper ? "page" : undefined} href={`/news?kind=${kind}&page=${page}&view=newspaper`}>Newspaper</Link></nav>
        {publications === null ? <p className="state-message">Catalog unavailable. Check the local Go API.</p> : publications.length === 0 ? <p className="state-message">No publications on this page.</p> :
          newspaper ? <NewsEdition items={publications.slice(0, PAGE_SIZE)} page={page} /> : <ul className="record-list">{publications.slice(0, PAGE_SIZE).map((item) => <li key={item.id}>
            {safeSourceURL(item.canonical_url) ? <a className="record-title" href={item.canonical_url} rel="noreferrer">{item.title}</a> : <span className="record-title">{item.title}</span>}
            <span className="record-meta">{item.kind === "paper" ? "Paper" : "Article"} · Version {item.current_version} · {item.published_at ? `Released ${observationDate(item.published_at)} UTC` : `Observed ${observationDate(item.first_seen_at)} UTC`}</span>
            {item.kind === "paper" && /^\d{4}\.\d{4,5}$/.test(item.arxiv_id || "") && <Link className="reader-link" href={`/dashboard/reader/${item.arxiv_id}`}>Read paper</Link>}
          </li>)}</ul>}
        <nav className="pager" aria-label="Publication pages">
          {page > 1 && <Link href={`/news?kind=${kind}&page=${page - 1}${newspaper ? "&view=newspaper" : ""}`}>Previous</Link>}
          <span>Page {page}</span>
          {publications && publications.length > PAGE_SIZE && offset < MAX_OFFSET && <Link href={`/news?kind=${kind}&page=${page + 1}${newspaper ? "&view=newspaper" : ""}`}>Next</Link>}
        </nav>
      </section>
      <aside aria-label="Discovery activity">
        <section aria-labelledby="sources-heading"><h2 id="sources-heading">Source health</h2>
          {sources === null ? <p className="state-message">Source health unavailable.</p> : !sources.length ? <p className="state-message">No sources registered.</p> : <ul className="record-list">{sources.map((source) => <li key={source.id}><strong>{source.name}</strong><span className={`record-meta${source.consecutive_failures ? " attention" : ""}`}>{!source.enabled ? "Adapter pending" : source.consecutive_failures ? `${source.consecutive_failures} consecutive poll failures` : source.last_success_at ? `Last successful poll · ${observationDate(source.last_success_at)} UTC` : "Awaiting first poll"}</span></li>)}</ul>}
        </section>
        <section aria-labelledby="reviews-heading"><h2 id="reviews-heading">Latest review items</h2>
          {reviews === null ? <p className="state-message">Review queue unavailable.</p> : !reviews.length ? <p className="state-message">No review work queued.</p> : <ul className="record-list">{reviews.slice(0, 6).map((item) => <li key={item.publication_version_id}><span className="record-title">{item.title}</span><span className="record-meta">{item.action === "review_paper_methodology" ? "Methodology review" : "Article triage"} · {item.source}{item.version ? ` · Version ${item.version}` : ""}</span></li>)}</ul>}
        </section>
      </aside>
    </div>
  </main>;
}
