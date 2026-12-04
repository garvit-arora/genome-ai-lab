import { randomUUID } from "node:crypto";
import { NextRequest, NextResponse } from "next/server";
import { sessionUserID } from "../../auth";
import { database } from "../../chat-store";
import { publishedPapers, type Claim } from "../../member-store";

export const runtime = "nodejs";
function sameOrigin(request: NextRequest) { try { const url = new URL(request.headers.get("origin") || ""); return url.host === request.headers.get("host") && (url.protocol === "https:" || (url.protocol === "http:" && ["localhost", "127.0.0.1", "[::1]"].includes(url.hostname))); } catch { return false; } }
export async function POST(request: NextRequest) {
  const owner = await sessionUserID();
  if (!owner) return NextResponse.json({ error: "Unauthorized" }, { status: 401 });
  if (!sameOrigin(request)) return NextResponse.json({ error: "Forbidden" }, { status: 403 });
  if (Number(request.headers.get("content-length") || 0) > 12_000) return NextResponse.json({ error: "Too large" }, { status: 413 });
  try {
    const raw = await request.text();
    if (Buffer.byteLength(raw) > 12_000) return NextResponse.json({ error: "Too large" }, { status: 413 });
    const input = JSON.parse(raw) as Record<string, unknown>;
    const paperID = typeof input.paper_id === "string" ? input.paper_id : "";
    const email = typeof input.email === "string" ? input.email.trim() : "";
    const phone = typeof input.phone === "string" ? input.phone.trim() : "";
    const evidence = typeof input.evidence === "string" ? input.evidence.trim() : "";
    if (!/^[0-9a-f-]{36}$/i.test(paperID) || !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email) || email.length > 254 || (phone && (phone.length > 30 || !/^[+\d ()-]+$/.test(phone))) || evidence.length < 30 || evidence.length > 8000) return NextResponse.json({ error: "Select a paper and provide contact email and detailed evidence" }, { status: 400 });
    const published = await publishedPapers(100);
    if (!published.some(p => p.submission_id === paperID)) return NextResponse.json({ error: "Paper is not in the published catalog" }, { status: 400 });
    const claimID = randomUUID();
    const db = await database();
    await db.collection<Claim>("paper_claims").createIndex({ claim_id: 1 }, { unique: true });
    await db.collection<Claim>("paper_claims").createIndex({ owner_id: 1, created_at: -1 });
    await db.collection<Claim>("paper_claims").insertOne({ owner_id: owner, claim_id: claimID, paper_id: paperID, email, ...(phone ? { phone } : {}), evidence, status: "received", created_at: new Date() });
    return NextResponse.json({ claim_id: claimID, status: "received" }, { status: 201 });
  } catch { return NextResponse.json({ error: "Claim could not be stored" }, { status: 503 }); }
}
