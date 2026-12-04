import { NextRequest, NextResponse } from "next/server";
import { sessionUserID } from "../../../auth";
import { hasResume, removeResume, replaceResume } from "../../../member-store";
import { validatePrivatePDF } from "../../../upload-validation";

export const runtime = "nodejs";
function sameOrigin(request: NextRequest) { try { const url = new URL(request.headers.get("origin") || ""); return url.host === request.headers.get("host") && (url.protocol === "https:" || (url.protocol === "http:" && ["localhost", "127.0.0.1", "[::1]"].includes(url.hostname))); } catch { return false; } }
export async function GET() { const owner = await sessionUserID(); if (!owner) return NextResponse.json({ error: "Unauthorized" }, { status: 401 }); try { return NextResponse.json({ uploaded: await hasResume(owner) }, { headers: { "Cache-Control": "private, no-store" } }); } catch { return NextResponse.json({ error: "Resume status unavailable" }, { status: 503 }); } }
export async function POST(request: NextRequest) {
  const owner = await sessionUserID();
  if (!owner) return NextResponse.json({ error: "Unauthorized" }, { status: 401 });
  if (!sameOrigin(request)) return NextResponse.json({ error: "Forbidden" }, { status: 403 });
  if (Number(request.headers.get("content-length") || 0) > 2_200_000) return NextResponse.json({ error: "PDF must be under 2 MB" }, { status: 413 });
  try {
    const form = await request.formData();
    const file = form.get("resume");
    if (form.get("consent") !== "on" || !(file instanceof File) || file.type !== "application/pdf" || file.size < 100 || file.size > 2_000_000) return NextResponse.json({ error: "Select a PDF and consent to private resume storage" }, { status: 400 });
    const bytes = Buffer.from(await file.arrayBuffer());
    if (!validatePrivatePDF(bytes)) return NextResponse.json({ error: "Invalid PDF" }, { status: 400 });
    await replaceResume(owner, bytes);
    return NextResponse.json({ uploaded: true });
  } catch { return NextResponse.json({ error: "Resume could not be stored. Save your profile name first." }, { status: 503 }); }
}
export async function DELETE(request: NextRequest) {
  const owner = await sessionUserID();
  if (!owner) return NextResponse.json({ error: "Unauthorized" }, { status: 401 });
  if (!sameOrigin(request)) return NextResponse.json({ error: "Forbidden" }, { status: 403 });
  try { await removeResume(owner); return NextResponse.json({ uploaded: false }); } catch { return NextResponse.json({ error: "Resume could not be removed" }, { status: 503 }); }
}
