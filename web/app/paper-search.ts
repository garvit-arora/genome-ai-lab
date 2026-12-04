import "server-only";
import { randomUUID } from "node:crypto";
import { readList, type Publication } from "./workbench/data";

const stop = new Set(["about", "paper", "papers", "research", "find", "show", "with", "using", "recent", "latest", "the", "for", "and"]);

async function modelTerms(query: string): Promise<string[] | null> {
  const origin = process.env.GRAPH_URL || "";
  const token = process.env.GRAPH_WRITE_TOKEN || "";
  if (origin !== "http://127.0.0.1:8090" || !token) return null;
  const requestID = randomUUID();
  try {
    const response = await fetch(`${origin}/v1/chat/search-terms`, {
      method: "POST", cache: "no-store", redirect: "error", signal: AbortSignal.timeout(12000),
      headers: { Authorization: `Bearer ${token}`, "Content-Type": "application/json" },
      body: JSON.stringify({ request_id: requestID, query }),
    });
    if (!response.ok) return null;
    const result = await response.json() as { request_id?: unknown; terms?: unknown };
    if (result.request_id !== requestID || !Array.isArray(result.terms)) return null;
    const terms = result.terms.filter((value): value is string => typeof value === "string" && /^[\p{L}\p{N}\s-]{2,50}$/u.test(value));
    return terms.slice(0, 3);
  } catch { return null; }
}

export async function searchPapers(query: string) {
  const expanded = await modelTerms(query);
  const keywords = [...new Set((query.toLocaleLowerCase().match(/[\p{L}\p{N}]{3,}/gu) || []).filter(word => !stop.has(word)))].slice(0, 3);
  const terms = [...new Set([query, ...(expanded || []), ...keywords])].slice(0, 5);
  const batches = await Promise.all(terms.map(term => readList<Publication>(`/v1/publications?kind=paper&q=${encodeURIComponent(term)}&limit=50&offset=0`)));
  if (batches.every(batch => batch === null)) return { papers: null, aiAssisted: expanded !== null };
  const byID = new Map<string, { paper: Publication; score: number }>();
  batches.forEach((batch, index) => batch?.forEach(paper => {
    const score = (index === 0 ? 4 : expanded?.includes(terms[index]) ? 2 : 1) + (byID.get(paper.id)?.score || 0);
    byID.set(paper.id, { paper, score });
  }));
  const papers = [...byID.values()].sort((a, b) => b.score - a.score || Date.parse(b.paper.published_at || b.paper.first_seen_at) - Date.parse(a.paper.published_at || a.paper.first_seen_at) || a.paper.id.localeCompare(b.paper.id)).map(entry => entry.paper);
  return { papers, aiAssisted: expanded !== null };
}
