export type Publication = {
  id: string;
  kind: string;
  title: string;
  abstract?: string;
  canonical_url: string;
  arxiv_id?: string;
  current_version: number;
  first_seen_at: string;
  published_at?: string;
  latest_seen_at?: string;
};

export type Source = {
  id: string;
  name: string;
  enabled: boolean;
  last_success_at?: string;
  consecutive_failures: number;
};

export type Review = {
  publication_version_id: string;
  title: string;
  url: string;
  source: string;
  version?: number;
  action: "review_paper_methodology" | "triage_article";
};

export type DiscoverySummary = {
  publications: number;
  papers: number;
  articles: number;
  versions: number;
  review_items: number;
  sources: number;
  source_errors: number;
  runs: number;
  draft_reports: number;
  latest_seen_at: string | null;
};

export type DiscoveryDay = { day: string; papers: number; articles: number };

function apiOrigin(): URL | null {
  const origin = new URL(process.env.RESEARCH_API_ORIGIN || "http://127.0.0.1:8080");
  const local = origin.protocol === "http:" && ["127.0.0.1", "[::1]"].includes(origin.hostname);
  const hosted = origin.protocol === "https:" && !!process.env.RESEARCH_API_TOKEN;
  if ((!local && !hosted) || origin.username || origin.password) return null;
  return origin;
}

export async function readObject<T>(route: `/v1/${string}`): Promise<T | null> {
  try {
    const origin = apiOrigin();
    if (!origin) return null;
    const response = await fetch(new URL(route, origin), {
      headers: { Authorization: `Bearer ${process.env.RESEARCH_API_TOKEN || "local-dev-token"}` },
      cache: "no-store", redirect: "error", signal: AbortSignal.timeout(3000),
    });
    return response.ok ? await response.json() as T : null;
  } catch { return null; }
}

export async function readList<T>(route: `/v1/${string}`): Promise<T[] | null> {
  try {
    const origin = apiOrigin();
    if (!origin) return null;
    const response = await fetch(new URL(route, origin), {
      headers: { Authorization: `Bearer ${process.env.RESEARCH_API_TOKEN || "local-dev-token"}` },
      cache: "no-store",
      redirect: "error",
      signal: AbortSignal.timeout(3000),
    });
    if (!response.ok) return null;
    const records: unknown = await response.json();
    return Array.isArray(records) ? records as T[] : null;
  } catch {
    return null;
  }
}

export function safeSourceURL(value: string): string | undefined {
  try {
    const url = new URL(value);
    if (url.protocol === "https:" && !url.username && !url.password) return url.href;
  } catch {
    // Invalid publisher URLs are rendered as plain text.
  }
}

export function observationDate(value: string): string {
  const date = new Date(value);
  return Number.isNaN(date.valueOf()) ? "Date unavailable" :
    new Intl.DateTimeFormat("en-IN", { dateStyle: "medium", timeZone: "UTC" }).format(date);
}
