import { NextRequest, NextResponse } from "next/server";
import { randomUUID } from "node:crypto";
import { hasSession, sessionUserID } from "../../auth";
import { recentChatContext, saveTurn, type StoredAnswer } from "../../chat-store";
import { reserveModelCall } from "../../model-quota";
import { readList, readObject, safeSourceURL, type DiscoverySummary, type Publication } from "../../workbench/data";

type PaperSpan = { version_id: string; span_id: string; page: number; section: string; text: string; status: string };

const noStore = { "Cache-Control": "no-store" };
const words = new Set(["what", "which", "about", "papers", "paper", "research", "latest", "show", "find", "from", "with", "have", "many", "count", "explain", "learn"]);

function termsFor(text: string): string[] {
  return [...new Set(text.toLocaleLowerCase().match(/[\p{L}\p{N}]{3,}/gu) || [])].filter(word => !words.has(word));
}

function paperLink(paper: Publication): string | undefined {
  return paper.arxiv_id && /^\d{4}\.\d{4,5}$/.test(paper.arxiv_id)
    ? `/dashboard/reader/${paper.arxiv_id}` : undefined;
}

function markdownText(value: string): string {
  return value.replace(/[\\`*_{}\[\]()#+.!|>-]/g, "\\$&").replace(/\s+/g, " ").slice(0, 300);
}

async function observedSpans(publicationID: string): Promise<PaperSpan[] | null> {
  const graphURL = process.env.GRAPH_URL || "";
  const token = process.env.GRAPH_WRITE_TOKEN || "";
  const tenant = process.env.RESEARCH_TENANT_ID || "";
  if (graphURL !== "http://127.0.0.1:8090" || !token || !/^[0-9a-f-]{36}$/.test(tenant)) return null;
  try {
    const url = new URL(`/v1/graph/papers/${encodeURIComponent(publicationID)}/spans`, graphURL);
    url.searchParams.set("tenant_id", tenant);
    url.searchParams.set("limit", "8");
    const response = await fetch(url, { headers: { Authorization: `Bearer ${token}` }, cache: "no-store", redirect: "error", signal: AbortSignal.timeout(5000) });
    if (!response.ok) return null;
    const data: unknown = await response.json();
    return Array.isArray(data) ? data.filter((row): row is PaperSpan =>
      typeof row === "object" && row !== null && typeof row.text === "string" && row.text.length <= 1200 &&
      typeof row.page === "number" && row.status === "source_text_observed" && typeof row.span_id === "string"
    ).slice(0, 8) : null;
  } catch { return null; }
}

async function privateModelReply(path: "/v1/chat/paper" | "/v1/chat/catalog", payload: Record<string, unknown>, requestID: string): Promise<{ answer: string; scope?: string } | null> {
  const graphURL = process.env.GRAPH_URL || "";
  const token = process.env.GRAPH_WRITE_TOKEN || "";
  const tenant = process.env.RESEARCH_TENANT_ID || "";
  if (graphURL !== "http://127.0.0.1:8090" || !token || (path === "/v1/chat/paper" && !tenant)) return null;
  try {
    const response = await fetch(`${graphURL}${path}`, {
      method: "POST", redirect: "error", cache: "no-store", signal: AbortSignal.timeout(30000),
      headers: { Authorization: `Bearer ${token}`, "Content-Type": "application/json" },
      body: JSON.stringify({ ...payload, request_id: requestID, ...(path === "/v1/chat/paper" ? { tenant_id: tenant } : {}) }),
    });
    if (!response.ok) { console.warn("Graph chat unavailable", { path, status: response.status }); return null; }
    const data = await response.json() as { request_id?: unknown; answer?: unknown; scope?: unknown };
    if (data.request_id !== requestID) { console.warn("Graph chat unavailable", { path, reason: "reply_identity" }); return null; }
    const scope = typeof data.scope === "string" ? data.scope : undefined;
    if (typeof data.answer === "string" && data.answer.trim() && data.answer.length <= 5000) return { answer: data.answer.trim(), scope };
    if (path === "/v1/chat/paper" && data.answer === null && ["source_explanation", "abstract_explanation", "source_lookup"].includes(scope || "")) return { answer: "", scope };
    console.warn("Graph chat unavailable", { path, reason: "empty_or_invalid_answer" });
    return null;
  } catch (error) { console.warn("Graph chat unavailable", { path, reason: error instanceof Error ? error.name : "unknown" }); return null; }
}

export async function GET(request: NextRequest) {
  if (!(await hasSession())) return NextResponse.json({ error: "Unauthorized" }, { status: 401 });
  const query = (request.nextUrl.searchParams.get("query") || "").trim();
  const page = Number(request.nextUrl.searchParams.get("page") || "1");
  if (query.length > 100 || (query && query.length < 2) || !Number.isInteger(page) || page < 1 || page > 400) return NextResponse.json({ error: "Invalid paper search" }, { status: 400 });
  const offset = (page - 1) * 24;
  const papers = await readList<Publication>(query
    ? `/v1/publications?kind=paper&q=${encodeURIComponent(query)}&limit=25&offset=${offset}`
    : `/v1/publications?kind=paper&limit=25&offset=${offset}`);
  if (papers === null) return NextResponse.json({ error: "Catalog unavailable" }, { status: 503 });
  return NextResponse.json({ papers: papers.slice(0, 24).map(paper => ({ id: paper.id, title: paper.title, arxiv_id: paper.arxiv_id, reader_url: paperLink(paper) })), page, has_more: papers.length > 24 }, { headers: noStore });
}

export async function POST(request: NextRequest) {
  const owner = await sessionUserID();
  if (!owner) return NextResponse.json({ error: "Unauthorized" }, { status: 401 });
  const origin = request.headers.get("origin");
  let sameOrigin = false;
  try { const parsed = new URL(origin || ""); sameOrigin = parsed.host === request.headers.get("host") && (parsed.protocol === "https:" || (parsed.protocol === "http:" && ["localhost", "127.0.0.1", "[::1]"].includes(parsed.hostname))); } catch { /* Invalid Origin. */ }
  if (!sameOrigin) return NextResponse.json({ error: "Forbidden" }, { status: 403 });
  if (Number(request.headers.get("content-length") || 0) > 2048) return NextResponse.json({ error: "Request too large" }, { status: 413 });
  let body: unknown;
  try { const raw = await request.text(); if (Buffer.byteLength(raw) > 2048) return NextResponse.json({ error: "Request too large" }, { status: 413 }); body = JSON.parse(raw); } catch { return NextResponse.json({ error: "Invalid JSON" }, { status: 400 }); }
  const input = typeof body === "object" && body !== null ? body as { question?: unknown; paper_id?: unknown; request_id?: unknown; conversation_id?: unknown } : {};
  const question = input.question;
  const paperID = input.paper_id;
  if (typeof question !== "string" || question.trim().length < 2 || question.length > 500 || (paperID !== undefined && (typeof paperID !== "string" || !/^[a-f0-9-]{36}$/i.test(paperID))) || (input.request_id !== undefined && (typeof input.request_id !== "string" || !/^[a-f0-9-]{36}$/i.test(input.request_id))) || (input.conversation_id !== undefined && (typeof input.conversation_id !== "string" || !/^[a-f0-9-]{36}$/i.test(input.conversation_id)))) {
    return NextResponse.json({ error: "Invalid question or paper" }, { status: 400 });
  }
  const requestID = typeof input.request_id === "string" ? input.request_id : randomUUID();
  const conversationID = typeof input.conversation_id === "string" ? input.conversation_id : randomUUID();
  async function respond(answer: StoredAnswer, paperTitle?: string, selectedPaperID?: string) {
    try {
      const stored = await saveTurn(owner!, conversationID, requestID, question as string, paperTitle, answer, selectedPaperID);
      return NextResponse.json({ ...stored, conversation_id: conversationID }, { headers: noStore });
    } catch {
      return NextResponse.json({ error: "Chat storage unavailable; the answer was not saved" }, { status: 503, headers: noStore });
    }
  }
  const countOnly = /\b(how many|count|progress|status|experimental runs|draft reports)\b/i.test(question) && !paperID;
  let conversationContext: Awaited<ReturnType<typeof recentChatContext>> = [];
  if (!paperID && !countOnly) {
    try { conversationContext = await recentChatContext(owner, conversationID); }
    catch { return NextResponse.json({ error: "Chat context unavailable" }, { status: 503 }); }
  }
  const priorIDs = conversationContext.at(-1)?.paper_ids || [];
  const refersToPrior = priorIDs.length > 0 && /\b(first|second|third|those|these|them|that|it)\b/i.test(question);
  const ordinal = /\b(first|second|third)\b/i.exec(question)?.[1]?.toLowerCase();
  const oneIndex = ordinal === "first" ? 0 : ordinal === "second" ? 1 : ordinal === "third" ? 2 : -1;
  const referencedIDs = refersToPrior && oneIndex >= 0 ? priorIDs.slice(oneIndex, oneIndex + 1) : refersToPrior ? priorIDs : [];
  const wantsPapers = (/\b(paper|papers|article|articles|study|studies|research)\b/i.test(question) || referencedIDs.length > 0) && !countOnly && !paperID;
  const latestPapers = wantsPapers && /\b(latest|newest|recent|new|today|this week)\b/i.test(question);
  const [publications, summary, selectedPaper] = await Promise.all([
    referencedIDs.length ? Promise.all(referencedIDs.map(id => readObject<Publication>(`/v1/publications/${id}`))).then(rows => rows.filter((item): item is Publication => item !== null && item.kind === "paper")) : wantsPapers ? readList<Publication>(latestPapers ? "/v1/publications?kind=paper&sort=published&limit=5" : "/v1/publications?kind=paper&limit=200") : Promise.resolve([] as Publication[]),
    countOnly ? readObject<DiscoverySummary>("/v1/discovery/summary") : Promise.resolve(null),
    paperID ? readObject<Publication>(`/v1/publications/${paperID}`) : Promise.resolve(null),
  ]);
  if (publications === null) return NextResponse.json({ error: "Catalog unavailable" }, { status: 503 });

  if (paperID) {
    const paper = selectedPaper?.id === paperID && selectedPaper.kind === "paper" ? selectedPaper : null;
    if (!paper) return NextResponse.json({ error: "Paper not found" }, { status: 404 });
    const spans = await observedSpans(paper.id);
    const citations = (spans || []).map((span, index) => ({ number: index + 1, page: span.page, section: span.section, text: span.text, span_id: span.span_id }));
    let recentTurns: { question: string; answer: string }[];
    try { recentTurns = await recentChatContext(owner, conversationID, paper.id); }
    catch { return NextResponse.json({ error: "Chat context unavailable" }, { status: 503 }); }
    const admission = await reserveModelCall(owner);
    if (admission !== "allowed") return NextResponse.json({ error: admission === "limited" ? "Daily AI limit reached" : "AI quota unavailable" }, { status: admission === "limited" ? 429 : 503 });
    const explanation = await privateModelReply("/v1/chat/paper", {
      publication_id: paper.id, title: paper.title.slice(0, 300), abstract: (paper.abstract || "").slice(0, 4000),
      arxiv_id: paper.arxiv_id && /^\d{4}\.\d{4,5}$/.test(paper.arxiv_id) && paper.canonical_url === `https://arxiv.org/abs/${paper.arxiv_id}` ? paper.arxiv_id : "", question,
      recent_turns: recentTurns.map(({ question: priorQuestion, answer }) => ({ question: priorQuestion, answer })),
    }, requestID);
    const answer = explanation?.answer || (spans?.length
      ? "AI is unavailable right now. The indexed source passages are available below."
      : explanation?.scope === "abstract_explanation" ? "The publisher abstract was retrieved, but AI is unavailable right now. Please try again in a moment."
      : "This paper's abstract is unavailable right now, so I can't explain its specific methods from the title alone. Open the publisher page or try again later.");
    const mode = explanation?.answer && ["source_explanation", "abstract_explanation"].includes(explanation.scope || "") ? explanation.scope : "source_lookup";
    return respond({ request_id: requestID, answer, sources: [], citations, paper: { title: paper.title, reader_url: paperLink(paper), source_url: safeSourceURL(paper.canonical_url), indexed: !!spans?.length }, mode }, paper.title, paper.id);
  }

  if (countOnly) {
    const answer = summary ? `Current records: ${summary.publications} publications (${summary.papers} papers), ${summary.review_items} queued reviews, ${summary.runs} experimental runs, and ${summary.draft_reports} draft reports.` : "Research progress is unavailable right now.";
    return respond({ request_id: requestID, answer, sources: [], citations: [], mode: "catalog" });
  }
  const terms = termsFor(question);
  const matches = wantsPapers && !referencedIDs.length && terms.length ? publications.filter(item => terms.some(term => item.title.toLocaleLowerCase().includes(term))).slice(0, 5) : [];
  const candidates = wantsPapers ? (referencedIDs.length || latestPapers ? publications.slice(0, 5) : matches.length ? matches : publications.slice(0, 5)) : [];
  const sources = candidates.flatMap(item => { const url = safeSourceURL(item.canonical_url); return url ? [{ title: item.title, url, kind: item.kind, id: item.id, reader_url: paperLink(item) }] : []; });
  if (latestPapers) {
    const rows = candidates.map((item, index) => {
      const published = item.published_at && !Number.isNaN(Date.parse(item.published_at)) ? new Date(item.published_at).toISOString().slice(0, 10) : null;
      return `${index + 1}. **${markdownText(item.title)}**${item.arxiv_id ? ` (arXiv:${item.arxiv_id})` : ""} — ${published ? `released ${published}` : "release date unavailable"}`;
    });
    const answer = rows.length ? `Latest catalog papers by recorded release date:\n\n${rows.join("\n")}\n\nThese are publisher dates where available; catalog records do not establish the papers' findings.` : "No dated papers are available in the catalog right now.";
    return respond({ request_id: requestID, answer, sources, citations: [], mode: "catalog" });
  }
  const paperRecords = candidates.map(item => ({ id: item.id, title: item.title, published_at: item.published_at || "", observed_at: item.first_seen_at }));
  const admission = await reserveModelCall(owner);
  if (admission !== "allowed") return NextResponse.json({ error: admission === "limited" ? "Daily AI limit reached" : "AI quota unavailable" }, { status: admission === "limited" ? 429 : 503 });
  const modelAnswer = await privateModelReply("/v1/chat/catalog", { question, papers: paperRecords, recent_turns: conversationContext.map(({ question: priorQuestion, answer }) => ({ question: priorQuestion, answer })) }, requestID);
  const supported = !wantsPapers || !sources.length || !!modelAnswer?.answer.match(/\[[1-5]\]/);
  const fallback = sources.length ? "AI is unavailable right now. Related catalog papers are listed under Sources." : wantsPapers ? "No matching paper was found in the recent catalog window. Try a narrower topic or search Files." : "AI is unavailable right now. Please try again in a moment.";
  return respond({ request_id: requestID, answer: supported && modelAnswer?.answer ? modelAnswer.answer : fallback, sources, citations: [], mode: supported && modelAnswer?.answer ? "catalog_ai" : "catalog" });
}
