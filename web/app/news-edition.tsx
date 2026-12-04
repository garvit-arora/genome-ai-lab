import Link from "next/link";
import { observationDate, safeSourceURL, type Publication } from "./workbench/data";

function sourceName(url: string): string {
  try { return new URL(url).hostname.replace(/^www\./, ""); }
  catch { return "Source record"; }
}

export default function NewsEdition({ items, page }: { items: Publication[]; page: number }) {
  if (!items.length) return null;
  return <div className="research-newspaper">
    <div className="newspaper-folio"><span>Genome AI Labs · Literature desk</span><span>Edition {page} · Observed {observationDate(items[0].first_seen_at)} UTC</span></div>
    <header className="newspaper-masthead"><strong>The Research Register</strong><p>Recorded papers and articles from approved sources</p></header>
    <div className="newspaper-banner"><span>Original sources linked</span><span>Publication dates shown when supplied by the feed</span><span>{items.length} records on this page</span></div>
    <div className="newspaper-grid">{items.map((item, index) => <article className={index === 0 ? "newspaper-lead" : ""} key={item.id}>
      <p className="newspaper-rubric">{item.kind === "paper" ? "RESEARCH PAPER" : "RESEARCH ARTICLE"} · {sourceName(item.canonical_url)}</p>
      <h3>{safeSourceURL(item.canonical_url) ? <a href={item.canonical_url} target="_blank" rel="noopener noreferrer">{item.title}</a> : item.title}</h3>
      <p className="newspaper-dateline">{item.published_at ? `Released ${observationDate(item.published_at)} UTC` : "Release date unavailable"} · Observed {observationDate(item.first_seen_at)} UTC</p>
      {item.kind === "paper" && /^\d{4}\.\d{4,5}$/.test(item.arxiv_id || "") && <Link href={`/dashboard/reader/${item.arxiv_id}`}>Read source PDF →</Link>}
    </article>)}</div>
    <footer className="newspaper-credit">This edition arranges source records; it does not invent article text or report verified findings. Layout reference: <a href="https://github.com/rotemweiss57/gpt-newspaper" target="_blank" rel="noopener noreferrer">GPT Newspaper</a> (MIT).</footer>
  </div>;
}
