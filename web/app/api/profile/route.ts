import { NextRequest, NextResponse } from "next/server";
import { sessionUserID } from "../../auth";
import { getProfile, saveProfile } from "../../member-store";

export const runtime = "nodejs";
const headers = { "Cache-Control": "private, no-store" };
function sameOrigin(request: NextRequest) { try { const url = new URL(request.headers.get("origin") || ""); return url.host === request.headers.get("host") && (url.protocol === "https:" || (url.protocol === "http:" && ["localhost", "127.0.0.1", "[::1]"].includes(url.hostname))); } catch { return false; } }
export async function GET() { const owner = await sessionUserID(); if (!owner) return NextResponse.json({ error: "Unauthorized" }, { status: 401, headers }); try { return NextResponse.json({ profile: await getProfile(owner) }, { headers }); } catch { return NextResponse.json({ error: "Profile unavailable" }, { status: 503, headers }); } }
export async function POST(request: NextRequest) {
  const owner = await sessionUserID();
  if (!owner) return NextResponse.json({ error: "Unauthorized" }, { status: 401, headers });
  if (!sameOrigin(request)) return NextResponse.json({ error: "Forbidden" }, { status: 403, headers });
  if (Number(request.headers.get("content-length") || 0) > 4096) return NextResponse.json({ error: "Too large" }, { status: 413, headers });
  try {
    const raw = await request.text();
    if (Buffer.byteLength(raw) > 4096) return NextResponse.json({ error: "Too large" }, { status: 413, headers });
    const input = JSON.parse(raw) as Record<string, unknown>;
    const field = (key: string, max: number) => typeof input[key] === "string" ? input[key].trim().slice(0, max) : "";
    const name = field("name", 120);
    if (name.length < 1 || name.length > 120 || (typeof input.name === "string" && input.name.trim().length > 120)) return NextResponse.json({ error: "Enter your name (up to 120 characters)" }, { status: 400, headers });
    const website = field("website", 240);
    if (website && (!/^https:\/\//.test(website) || !URL.canParse(website))) return NextResponse.json({ error: "Use an HTTPS website URL" }, { status: 400, headers });
    await saveProfile(owner, { name, college: field("college", 160), field: field("field", 160), website, bio: field("bio", 1000) });
    return NextResponse.json({ status: "saved" }, { headers });
  } catch { return NextResponse.json({ error: "Profile could not be saved" }, { status: 503, headers }); }
}
