import { readFileSync } from "node:fs";
import { createHmac, randomUUID } from "node:crypto";

const env = readFileSync(new URL("../.env.local", import.meta.url), "utf8").replace(/^\uFEFF/, "");
const secret = env.match(/^LAB_SESSION_SECRET=(.+)$/m)?.[1]?.trim();
if (!secret) throw new Error("test session secret missing");
const base = "http://127.0.0.1:3000";
const expires = String(Math.floor(Date.now() / 1000) + 3600);
const identity = Buffer.from(`chat-metadata-smoke-${randomUUID()}`).toString("base64url");
const mac = createHmac("sha256", secret).update(`${expires}.${identity}`).digest("base64url");
const cookie = `genome_session_v2=${expires}.${identity}.${mac}`;
const headers = { Cookie: cookie, Origin: base, "Content-Type": "application/json" };
const chatID = randomUUID();

async function post(question, paperID) {
  const response = await fetch(`${base}/api/interaction`, {
    method: "POST", headers,
    body: JSON.stringify({ conversation_id: chatID, request_id: randomUUID(), question, ...(paperID ? { paper_id: paperID } : {}) }),
  });
  if (!response.ok) throw new Error(`chat status ${response.status}`);
  return response.json();
}

try {
  const general = await post("Hi");
  if (/I can explain a research concept|Please try your question again/i.test(general.answer)) throw new Error("canned generic fallback remains");
  const search = await fetch(`${base}/api/interaction?query=${encodeURIComponent("Asymmetric Nash Seeking")}&page=1`, { headers: { Cookie: cookie } });
  if (!search.ok) throw new Error(`paper search status ${search.status}`);
  const papers = (await search.json()).papers;
  const paper = papers.find(item => item.title.startsWith("Asymmetric Nash Seeking"));
  if (!paper) throw new Error("expected real catalog paper missing");
  const attached = await post("Explain this paper", paper.id);
  if (!attached.paper || attached.paper.title !== paper.title || /full text has not been indexed|Text indexing pending/i.test(attached.answer)) throw new Error("old attached-paper fallback remains");
  process.stdout.write(`general_mode=${general.mode} general_answer=${general.answer.slice(0, 100)} paper_mode=${attached.mode} paper_answer=${attached.answer.slice(0, 100)}\n`);
} finally {
  await fetch(`${base}/api/chat-history`, { method: "DELETE", headers }).catch(() => {});
}
