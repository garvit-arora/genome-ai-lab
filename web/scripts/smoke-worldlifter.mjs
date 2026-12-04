import { readFileSync } from "node:fs";
import { createHmac, randomUUID } from "node:crypto";

const env = readFileSync(new URL("../.env.local", import.meta.url), "utf8").replace(/^\uFEFF/, "");
const secret = env.match(/^LAB_SESSION_SECRET=(.+)$/m)?.[1]?.trim();
if (!secret) throw new Error("test session secret missing");
const base = "http://127.0.0.1:3000";
const expires = String(Math.floor(Date.now() / 1000) + 3600);
const identity = Buffer.from(`worldlifter-smoke-${randomUUID()}`).toString("base64url");
const mac = createHmac("sha256", secret).update(`${expires}.${identity}`).digest("base64url");
const headers = { Cookie: `genome_session_v2=${expires}.${identity}.${mac}`, Origin: base, "Content-Type": "application/json" };
try {
  const search = await fetch(`${base}/api/interaction?query=WorldLifter&page=1`, { headers });
  if (!search.ok) throw new Error(`catalog search ${search.status}`);
  const paper = (await search.json()).papers.find(item => item.arxiv_id === "2612.00969");
  if (!paper) throw new Error("WorldLifter absent from live catalog");
  const result = await fetch(`${base}/api/interaction`, { method: "POST", headers,
    body: JSON.stringify({ conversation_id: randomUUID(), request_id: randomUUID(), question: "Tell me more about it", paper_id: paper.id }) });
  if (!result.ok) throw new Error(`paper chat ${result.status}`);
  const answer = await result.json();
  process.stdout.write(`mode=${answer.mode} answer_chars=${answer.answer?.length || 0} start=${JSON.stringify((answer.answer || "").slice(0, 280))} end=${JSON.stringify((answer.answer || "").slice(-100))}\n`);
  if (answer.mode !== "abstract_explanation" || !/robot|simulat|video/i.test(answer.answer)) throw new Error("real abstract explanation was not delivered");
} finally {
  await fetch(`${base}/api/chat-history`, { method: "DELETE", headers }).catch(() => {});
}
