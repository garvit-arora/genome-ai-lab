import { NextRequest, NextResponse } from "next/server";
import { sessionUserID } from "../../auth";
import { database, } from "../../chat-store";
import type { Submission } from "../../member-store";

export const runtime = "nodejs";
function sameOrigin(request: NextRequest) { try { const url = new URL(request.headers.get("origin") || ""); return url.host === request.headers.get("host") && (url.protocol === "https:" || (url.protocol === "http:" && ["localhost", "127.0.0.1", "[::1]"].includes(url.hostname))); } catch { return false; } }
async function change(request: NextRequest, liked: boolean) {
  const owner = await sessionUserID();
  if (!owner) return NextResponse.json({ error: "Unauthorized" }, { status: 401 });
  if (!sameOrigin(request)) return NextResponse.json({ error: "Forbidden" }, { status: 403 });
  if (Number(request.headers.get("content-length") || 0) > 256) return NextResponse.json({ error: "Invalid request" }, { status: 400 });
  try {
    const input = await request.json() as { paper_id?: unknown };
    const paperID = input.paper_id;
    if (typeof paperID !== "string" || !/^[0-9a-f-]{36}$/i.test(paperID)) return NextResponse.json({ error: "Invalid paper" }, { status: 400 });
    const db = await database();
    const likes = db.collection<{ owner_id: string; paper_id: string; created_at: Date }>("paper_likes");
    const papers = db.collection<Submission>("paper_submissions");
    await likes.createIndex({ owner_id: 1, paper_id: 1 }, { unique: true });
    const session = db.client.startSession();
    let count = 0;
    try { await session.withTransaction(async () => {
      const paper = await papers.findOne({ submission_id: paperID, status: "published" }, { session });
      if (!paper) throw new Error("paper unavailable");
      if (liked) {
        const insert = await likes.updateOne({ owner_id: owner, paper_id: paperID }, { $setOnInsert: { owner_id: owner, paper_id: paperID, created_at: new Date() } }, { upsert: true, session });
        if (insert.upsertedCount) await papers.updateOne({ submission_id: paperID, status: "published" }, { $inc: { likes: 1 } }, { session });
      } else {
        const removed = await likes.deleteOne({ owner_id: owner, paper_id: paperID }, { session });
        if (removed.deletedCount) await papers.updateOne({ submission_id: paperID, status: "published" }, { $inc: { likes: -1 } }, { session });
      }
      count = (await papers.findOne({ submission_id: paperID }, { projection: { likes: 1 }, session }))?.likes ?? 0;
    }); } finally { await session.endSession(); }
    return NextResponse.json({ liked, likes: count }, { headers: { "Cache-Control": "private, no-store" } });
  } catch { return NextResponse.json({ error: "Like could not be updated" }, { status: 503 }); }
}
export async function POST(request: NextRequest) { return change(request, true); }
export async function DELETE(request: NextRequest) { return change(request, false); }
