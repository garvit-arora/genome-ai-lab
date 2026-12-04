import { NextRequest, NextResponse } from "next/server";
import { sessionUserID } from "../../auth";
import { clearChats, listChats, loadChat } from "../../chat-store";

export const runtime = "nodejs";
const headers = { "Cache-Control": "private, no-store" };

export async function GET(request: NextRequest) {
  const owner = await sessionUserID();
  if (!owner) return NextResponse.json({ error: "Unauthorized" }, { status: 401, headers });
  try {
    const id = request.nextUrl.searchParams.get("conversation_id");
    if (id !== null) {
      if (!/^[0-9a-f-]{36}$/i.test(id)) return NextResponse.json({ error: "Invalid conversation" }, { status: 400, headers });
      const chat = await loadChat(owner, id);
      return chat ? NextResponse.json(chat, { headers }) : NextResponse.json({ error: "Not found" }, { status: 404, headers });
    }
    return NextResponse.json({ chats: await listChats(owner) }, { headers });
  } catch {
    return NextResponse.json({ error: "Chat history unavailable" }, { status: 503, headers });
  }
}

export async function DELETE(request: NextRequest) {
  const owner = await sessionUserID();
  if (!owner) return NextResponse.json({ error: "Unauthorized" }, { status: 401, headers });
  let valid = false;
  try { const url = new URL(request.headers.get("origin") || ""); valid = url.host === request.headers.get("host") && (url.protocol === "https:" || (url.protocol === "http:" && ["localhost", "127.0.0.1", "[::1]"].includes(url.hostname))); } catch { /* Missing or invalid Origin. */ }
  if (!valid) return NextResponse.json({ error: "Forbidden" }, { status: 403, headers });
  try { await clearChats(owner); return NextResponse.json({ status: "cleared" }, { headers }); }
  catch { return NextResponse.json({ error: "Could not clear history" }, { status: 503, headers }); }
}
