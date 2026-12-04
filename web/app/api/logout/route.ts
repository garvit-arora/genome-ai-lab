import { NextRequest, NextResponse } from "next/server";
import { sessionCookie } from "../../auth";

export async function POST(request: NextRequest) {
  const origin = request.headers.get("origin");
  const host = request.headers.get("host");
  if (!origin || !host) return new NextResponse("Forbidden", { status: 403 });
  try {
    const parsed = new URL(origin);
    if (parsed.protocol !== "http:" || parsed.host !== host) return new NextResponse("Forbidden", { status: 403 });
  } catch { return new NextResponse("Forbidden", { status: 403 }); }
  const response = NextResponse.redirect(new URL("/", origin), 303);
  response.cookies.delete(sessionCookie());
  return response;
}
