import { createHash, randomUUID } from "node:crypto";
import { NextRequest, NextResponse } from "next/server";
import { sessionUserID } from "../../auth";
import { database } from "../../chat-store";
import { deletePDF, listSubmissions, savePDF, type Submission } from "../../member-store";
import { validatePrivatePDF } from "../../upload-validation";

export const runtime = "nodejs";
const headers = { "Cache-Control": "private, no-store" };
function sameOrigin(request: NextRequest) { try { const url = new URL(request.headers.get("origin") || ""); return url.host === request.headers.get("host") && (url.protocol === "https:" || (url.protocol === "http:" && ["localhost", "127.0.0.1", "[::1]"].includes(url.hostname))); } catch { return false; } }
export async function GET() { const owner = await sessionUserID(); if (!owner) return NextResponse.json({ error: "Unauthorized" }, { status: 401, headers }); try { return NextResponse.json({ submissions: await listSubmissions(owner) }, { headers }); } catch { return NextResponse.json({ error: "Submissions unavailable" }, { status: 503, headers }); } }
export async function POST(request: NextRequest) {
  const owner = await sessionUserID();
  if (!owner) return NextResponse.json({ error: "Unauthorized" }, { status: 401, headers });
  if (!sameOrigin(request)) return NextResponse.json({ error: "Forbidden" }, { status: 403, headers });
  if (Number(request.headers.get("content-length") || 0) > 2_300_000) return NextResponse.json({ error: "PDF must be under 2 MB" }, { status: 413, headers });
  try {
    const form = await request.formData();
    const title = String(form.get("title") || "").trim();
    const abstract = String(form.get("abstract") || "").trim();
    const authors = String(form.get("authors") || "").trim();
    const file = form.get("paper");
    if (!title || title.length > 240 || !abstract || abstract.length > 4000 || !authors || authors.length > 500 || form.get("rights") !== "on" || !(file instanceof File)) return NextResponse.json({ error: "Complete title, authors, abstract, PDF and rights confirmation" }, { status: 400, headers });
    if (file.size < 100 || file.size > 2_000_000 || file.type !== "application/pdf") return NextResponse.json({ error: "Use a PDF under 2 MB" }, { status: 400, headers });
    const bytes = Buffer.from(await file.arrayBuffer());
    if (!validatePrivatePDF(bytes)) return NextResponse.json({ error: "Invalid PDF" }, { status: 400, headers });
    const sha256 = createHash("sha256").update(bytes).digest("hex");
    const db = await database();
    const collection = db.collection<Submission>("paper_submissions");
    await collection.createIndex({ submission_id: 1 }, { unique: true });
    await collection.createIndex({ owner_id: 1, sha256: 1 }, { unique: true });
    await collection.createIndex({ status: 1, likes: -1, published_at: -1 });
    const existing = await collection.findOne({ owner_id: owner, sha256 }, { projection: { submission_id: 1 } });
    if (existing) return NextResponse.json({ submission_id: existing.submission_id, status: "already_submitted" }, { headers });
    const fileID = await savePDF(owner, bytes, "paper");
    const submissionID = randomUUID();
    try { await collection.insertOne({ owner_id: owner, submission_id: submissionID, title, abstract, authors, file_id: fileID, sha256, status: "under_review", consent_publication: false, created_at: new Date(), likes: 0 }); }
    catch (error) { await deletePDF(owner, fileID); throw error; }
    return NextResponse.json({ submission_id: submissionID, status: "under_review" }, { status: 201, headers });
  } catch { return NextResponse.json({ error: "Submission could not be stored" }, { status: 503, headers }); }
}
