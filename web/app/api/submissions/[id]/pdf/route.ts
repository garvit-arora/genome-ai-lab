import { GridFSBucket, ObjectId } from "mongodb";
import { createHash } from "node:crypto";
import { NextResponse } from "next/server";
import { sessionUserID } from "../../../../auth";
import { database } from "../../../../chat-store";
import type { Submission } from "../../../../member-store";

export const runtime = "nodejs";
export async function GET(_request: Request, { params }: { params: Promise<{ id: string }> }) {
  const owner = await sessionUserID();
  if (!owner) return new NextResponse("Unauthorized", { status: 401 });
  const { id } = await params;
  if (!/^[0-9a-f-]{36}$/i.test(id)) return new NextResponse("Not found", { status: 404 });
  try {
    const db = await database();
    const paper = await db.collection<Submission>("paper_submissions").findOne({ owner_id: owner, submission_id: id }, { projection: { file_id: 1, sha256: 1 } });
    if (!paper) return new NextResponse("Not found", { status: 404 });
    const objectID = new ObjectId(paper.file_id);
    const file = await db.collection<{ _id: ObjectId; length: number; metadata?: { owner_id?: string; kind?: string } }>("member_files.files").findOne({ _id: objectID, "metadata.owner_id": owner, "metadata.kind": "paper" });
    if (!file || file.length > 2_000_000) return new NextResponse("Not found", { status: 404 });
    const chunks: Buffer[] = [];
    let size = 0;
    for await (const chunk of new GridFSBucket(db, { bucketName: "member_files" }).openDownloadStream(objectID)) { size += chunk.length; if (size > 2_000_000) return new NextResponse("Unavailable", { status: 503 }); chunks.push(Buffer.from(chunk)); }
    if (size !== file.length) return new NextResponse("Unavailable", { status: 503 });
    const bytes = Buffer.concat(chunks);
    if (createHash("sha256").update(bytes).digest("hex") !== paper.sha256) return new NextResponse("Unavailable", { status: 503 });
    return new NextResponse(bytes, { headers: { "Content-Type": "application/pdf", "Content-Disposition": `attachment; filename="submission-${id}.pdf"`, "Cache-Control": "private, no-store", "X-Content-Type-Options": "nosniff" } });
  } catch { return new NextResponse("Unavailable", { status: 503 }); }
}
