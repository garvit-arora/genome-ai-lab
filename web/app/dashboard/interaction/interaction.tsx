"use client";

import { useEffect, useRef, useState, type FormEvent, type KeyboardEvent } from "react";
import ReactMarkdown from "react-markdown";
import remarkGfm from "remark-gfm";
import { useToast } from "../../toast";

type Paper = { id: string; title: string; arxiv_id?: string; reader_url?: string };
type Source = { id: string; title: string; url: string; kind: string; reader_url?: string };
type Citation = { number: number; page: number; section: string; text: string; span_id: string };
type Answer = { request_id: string; conversation_id?: string; answer: string; sources: Source[]; citations?: Citation[]; paper?: { title: string; reader_url?: string; source_url?: string; indexed: boolean }; mode?: string };
type Message = { id: string; role: "user" | "assistant"; text: string; result?: Answer; pending?: boolean; paperTitle?: string };
type ChatSummary = { conversation_id: string; title: string; updated_at: string };
type StoredTurn = { request_id: string; question: string; paper_title?: string; answer: Answer };

export default function Interaction() {
  const toast = useToast();
  const [question, setQuestion] = useState("");
  const [messages, setMessages] = useState<Message[]>([]);
  const [pickerOpen, setPickerOpen] = useState(false);
  const [paperQuery, setPaperQuery] = useState("");
  const [paperPage, setPaperPage] = useState(1);
  const [papers, setPapers] = useState<Paper[]>([]);
  const [paperHasMore, setPaperHasMore] = useState(false);
  const [paperLoading, setPaperLoading] = useState(false);
  const [paperError, setPaperError] = useState(false);
  const [attached, setAttached] = useState<Paper | null>(null);
  const [conversationID, setConversationID] = useState("");
  const [historyOpen, setHistoryOpen] = useState(false);
  const [history, setHistory] = useState<ChatSummary[]>([]);
  const [historyLoading, setHistoryLoading] = useState(false);
  const activeConversation = useRef("");
  const endRef = useRef<HTMLDivElement>(null);

  useEffect(() => { const id = crypto.randomUUID(); activeConversation.current = id; setConversationID(id); }, []);

  useEffect(() => { endRef.current?.scrollIntoView({ behavior: "instant", block: "end" }); }, [messages]);
  useEffect(() => {
    if (!pickerOpen) return;
    const previousOverflow = document.body.style.overflow;
    document.body.style.overflow = "hidden";
    const onEscape = (event: globalThis.KeyboardEvent) => { if (event.key === "Escape") setPickerOpen(false); };
    window.addEventListener("keydown", onEscape);
    return () => { document.body.style.overflow = previousOverflow; window.removeEventListener("keydown", onEscape); };
  }, [pickerOpen]);
  useEffect(() => {
    if (!pickerOpen) return;
    if (paperQuery.trim().length === 1) { setPapers([]); setPaperHasMore(false); setPaperLoading(false); return; }
    const controller = new AbortController();
    const timer = window.setTimeout(async () => {
      setPaperLoading(true);
      setPaperError(false);
      try {
        const response = await fetch(`/api/interaction?query=${encodeURIComponent(paperQuery.trim())}&page=${paperPage}`, { credentials: "same-origin", signal: controller.signal });
        if (!response.ok) throw new Error("catalog unavailable");
        const result = await response.json() as { papers: Paper[]; has_more: boolean };
        if (!controller.signal.aborted) { setPapers(result.papers); setPaperHasMore(result.has_more); }
      } catch { if (!controller.signal.aborted) { setPapers([]); setPaperHasMore(false); setPaperError(true); } }
      finally { if (!controller.signal.aborted) setPaperLoading(false); }
    }, 180);
    return () => { controller.abort(); window.clearTimeout(timer); };
  }, [pickerOpen, paperQuery, paperPage]);

  async function ask(text: string, paper: Paper | null = attached) {
    const prompt = text.trim();
    if (prompt.length < 2) return;
    const requestID = crypto.randomUUID();
    const chatID = activeConversation.current || crypto.randomUUID();
    if (!activeConversation.current) { activeConversation.current = chatID; setConversationID(chatID); }
    const paperSnapshot = paper;
    setMessages(current => [...current,
      { id: `${requestID}:user`, role: "user", text: prompt },
      { id: `${requestID}:assistant`, role: "assistant", text: "", pending: true, paperTitle: paperSnapshot?.title },
    ]);
    setQuestion("");
    try {
      const response = await fetch("/api/interaction", { method: "POST", credentials: "same-origin", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ request_id: requestID, conversation_id: chatID, question: prompt, ...(paperSnapshot ? { paper_id: paperSnapshot.id } : {}) }) });
      if (!response.ok) throw new Error("request failed");
      const result = await response.json() as Answer;
      if (result.request_id !== requestID || result.conversation_id !== chatID) throw new Error("reply identity mismatch");
      if (activeConversation.current !== chatID) return;
      setMessages(current => current.map(message => message.id === `${requestID}:assistant` ? { ...message, pending: false, text: result.answer, result } : message));
    } catch {
      if (activeConversation.current === chatID) setMessages(current => current.map(message => message.id === `${requestID}:assistant` ? { ...message, pending: false, text: "The research service or chat storage is unavailable right now. Please try again." } : message));
    }
  }

  function newChat() {
    const id = crypto.randomUUID();
    activeConversation.current = id;
    setConversationID(id);
    setMessages([]);
    setAttached(null);
    setQuestion("");
    setHistoryOpen(false);
  }

  async function openHistory() {
    if (historyOpen) { setHistoryOpen(false); return; }
    setHistoryOpen(true); setHistoryLoading(true);
    try {
      const response = await fetch("/api/chat-history", { credentials: "same-origin", cache: "no-store" });
      if (!response.ok) throw new Error("history unavailable");
      const data = await response.json() as { chats: ChatSummary[] };
      setHistory(data.chats);
    } catch { setHistoryOpen(false); toast("Chat history is unavailable.", "error"); }
    finally { setHistoryLoading(false); }
  }

  async function loadHistory(id: string) {
    setHistoryLoading(true);
    try {
      const response = await fetch(`/api/chat-history?conversation_id=${encodeURIComponent(id)}`, { credentials: "same-origin", cache: "no-store" });
      if (!response.ok) throw new Error("history unavailable");
      const data = await response.json() as { conversation_id: string; turns: StoredTurn[] };
      if (data.conversation_id !== id) throw new Error("history identity mismatch");
      activeConversation.current = id; setConversationID(id); setAttached(null);
      setMessages(data.turns.flatMap(turn => [
        { id: `${turn.request_id}:user`, role: "user" as const, text: turn.question },
        { id: `${turn.request_id}:assistant`, role: "assistant" as const, text: turn.answer.answer, result: turn.answer, paperTitle: turn.paper_title },
      ]));
      setHistoryOpen(false);
    } catch { toast("Could not load this conversation.", "error"); }
    finally { setHistoryLoading(false); }
  }

  async function clearHistory() {
    if (messages.some(message => message.pending)) { toast("Wait for the current answer before clearing history.", "info"); return; }
    if (!window.confirm("Delete all saved conversations from this account?")) return;
    setHistoryLoading(true);
    try {
      const response = await fetch("/api/chat-history", { method: "DELETE", credentials: "same-origin" });
      if (!response.ok) throw new Error("clear failed");
      setHistory([]);
      newChat();
      toast("Chat history cleared.", "success");
    } catch { toast("Could not clear chat history.", "error"); }
    finally { setHistoryLoading(false); }
  }

  function submit(event: FormEvent<HTMLFormElement>) { event.preventDefault(); void ask(question); }
  function onKeyDown(event: KeyboardEvent<HTMLTextAreaElement>) {
    if (event.key === "Enter" && !event.shiftKey) { event.preventDefault(); void ask(question); }
  }

  return <section className="interaction" aria-label="Research assistant">
    <div className="interaction-toolbar"><button type="button" onClick={newChat} aria-label="New chat">＋ <span>New chat</span></button><button className="history-icon-button" type="button" onClick={() => void openHistory()} aria-label="Chat history" title="Chat history" aria-expanded={historyOpen}><svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true"><path d="M3 11a9 9 0 1 1 2.6 6.4"/><path d="M3 4v7h7"/><path d="M12 7v5l3 2"/></svg></button></div>
    {historyOpen && <div className="interaction-history" role="dialog" aria-label="Chat history"><div className="interaction-history-head"><strong>History</strong><div>{history.length > 0 && <button className="history-clear" type="button" disabled={historyLoading} onClick={() => void clearHistory()}>Clear</button>}<button type="button" onClick={() => setHistoryOpen(false)} aria-label="Close history">×</button></div></div>{historyLoading ? <p>Loading…</p> : history.length ? history.map(chat => <button type="button" key={chat.conversation_id} aria-current={chat.conversation_id === conversationID ? "true" : undefined} onClick={() => void loadHistory(chat.conversation_id)}><span>{chat.title}</span><small>{new Date(chat.updated_at).toLocaleDateString()}</small></button>) : <p>No saved conversations yet.</p>}</div>}
    <div className="interaction-thread" role="log" aria-live="polite" aria-relevant="additions text">
      {messages.map(message => <article className={`interaction-message ${message.role}`} key={message.id}>
        {message.role === "user" && <span className="dashboard-kicker">You</span>}
        {message.pending ? <div className="interaction-thinking" role="status"><span className="thinking-dots" aria-hidden="true"><i /><i /><i /></span><span>{message.paperTitle ? `Reading ${message.paperTitle}` : "Preparing an answer"}</span></div> : message.role === "assistant" ? <div className="interaction-markdown"><ReactMarkdown remarkPlugins={[remarkGfm]} components={{ a: ({ href, children }) => { const allowed = !!href && (message.result?.sources.some(source => source.url === href || source.reader_url === href) || message.result?.paper?.source_url === href || message.result?.paper?.reader_url === href); return allowed ? <a href={href} target={href.startsWith("/") ? undefined : "_blank"} rel="noopener noreferrer">{children}</a> : <span>{children}</span>; } }}>{message.text}</ReactMarkdown></div> : <p>{message.text}</p>}
        {message.result?.paper && <div className="interaction-paper-result">
          <strong>{message.result.paper.title}</strong>
          <div className="interaction-paper-links">{message.result.paper.reader_url && <a href={message.result.paper.reader_url}>Read PDF</a>}{message.result.paper.source_url && <a href={message.result.paper.source_url} target="_blank" rel="noopener noreferrer">Publisher page</a>}</div>
          {message.result.mode === "source_explanation" && <small>Based on indexed excerpts; check the PDF for full context.</small>}
          {message.result.mode === "abstract_explanation" && <small>Based on the publisher abstract. Check the PDF for full methods and results.</small>}
          {message.result.mode === "title_context" && <small>Technical background from the title only. The paper's methods and results are not available here.</small>}
        </div>}
        {message.result?.sources && message.result.sources.length > 0 && <details className="interaction-sources"><summary>Sources ({message.result.sources.length})</summary><ul className="interaction-results">{message.result.sources.map(source => <li key={source.id}><div><a href={source.url} rel="noopener noreferrer" target="_blank">{source.title}</a><span>{source.kind}</span></div>{source.kind === "paper" && <button type="button" onClick={() => { const paper = { id: source.id, title: source.title, reader_url: source.reader_url }; setAttached(paper); void ask("Explain what is known about this paper from its indexed text.", paper); }}>Ask about paper</button>}</li>)}</ul></details>}
        {message.result?.citations && message.result.citations.length > 0 && <details className="interaction-citations" open={message.result.mode === "source_lookup"}><summary>Source passages ({message.result.citations.length})</summary><ol>{message.result.citations.map(citation => <li key={citation.span_id}><span>[{citation.number}] Page {citation.page} · {citation.section}</span><p>{citation.text}</p></li>)}</ol></details>}
      </article>)}
      <div ref={endRef} />
    </div>
    <div className="interaction-composer">
      {attached && <div className="attached-paper"><span>Paper · {attached.title}</span><button type="button" aria-label="Remove attached paper" onClick={() => setAttached(null)}>×</button></div>}
      {attached && <div className="study-prompts" aria-label="Paper study prompts"><button type="button" onClick={() => void ask("Summarize the paper's research question, approach, and supported evidence. Define important terms and cite the observed passages.")}>Overview</button><button type="button" onClick={() => void ask("Walk me through the paper's method step by step, using only the indexed source passages. Mark any missing details.")}>Method</button><button type="button" onClick={() => void ask("What limitations, assumptions, or open questions are supported by the indexed passages? Cite each one.")}>Limitations</button><button type="button" onClick={() => void ask("Give me five study questions about this paper, with short answers only where the indexed passages support them.")}>Study questions</button></div>}
      <form className="interaction-form" onSubmit={submit}><label className="visually-hidden" htmlFor="research-question">Your question</label><textarea id="research-question" value={question} onChange={event => setQuestion(event.target.value)} onKeyDown={onKeyDown} maxLength={500} rows={3} placeholder="Ask anything, or attach a paper to study it." required /><div className="interaction-actions"><div><button className="composer-attach" type="button" aria-expanded={pickerOpen} onClick={() => { setPaperPage(1); setPickerOpen(true); }}>＋ Papers</button></div><button className="composer-send" type="submit" disabled={question.trim().length < 2} aria-label="Send">Send <span aria-hidden="true">↗</span></button></div></form>
    </div>
    {pickerOpen && <div className="paper-dialog-backdrop" onMouseDown={event => { if (event.target === event.currentTarget) setPickerOpen(false); }}><section className="paper-dialog" role="dialog" aria-modal="true" aria-labelledby="paper-dialog-title"><div className="paper-picker-head"><div><h3 id="paper-dialog-title">Papers</h3><p>Browse the catalog or search by title or arXiv ID.</p></div><button type="button" onClick={() => setPickerOpen(false)} aria-label="Close paper search">×</button></div><label className="visually-hidden" htmlFor="paper-search">Search all papers</label><input id="paper-search" autoFocus value={paperQuery} onChange={event => { setPaperQuery(event.target.value); setPaperPage(1); }} placeholder="Search all papers" maxLength={100} /><div className="paper-picker-list">{paperLoading ? <p>Loading papers…</p> : paperError ? <p>Catalog unavailable. Try again.</p> : paperQuery.trim().length === 1 ? <p>Type one more character to search.</p> : papers.length ? papers.map(paper => <button type="button" key={paper.id} onClick={() => { setAttached(paper); setPickerOpen(false); setPaperQuery(""); setPaperPage(1); }}><span>{paper.title}</span><small>{paper.arxiv_id ? `arXiv:${paper.arxiv_id}` : "Catalog paper"}</small></button>) : <p>No papers matched this search.</p>}</div><div className="paper-picker-pages"><span>Page {paperPage}</span><div><button type="button" disabled={paperPage === 1 || paperLoading} onClick={() => setPaperPage(value => value - 1)}>Previous</button><button type="button" disabled={!paperHasMore || paperLoading} onClick={() => setPaperPage(value => value + 1)}>Next</button></div></div></section></div>}
  </section>;
}
