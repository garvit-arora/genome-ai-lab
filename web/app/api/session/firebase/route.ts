import { createRemoteJWKSet } from "jose";
import { NextRequest, NextResponse } from "next/server";
import { newSession, sessionCookie, sessionLifetime } from "../../../auth";
import { verifyFirebaseIdToken } from "../../../firebase-token";
import { hasConsent, recordConsent } from "../../../member-store";

export const runtime = "nodejs";
const projectId = "reachgpt-68833";
const publicKeys = createRemoteJWKSet(new URL("https://www.googleapis.com/service_accounts/v1/jwk/securetoken@system.gserviceaccount.com"));

export async function POST(request: NextRequest) {
  const origin = request.headers.get("origin");
  const host = request.headers.get("host");
  if (!origin || !host) return new NextResponse("Forbidden", { status: 403 });
  try {
    const parsed = new URL(origin);
    const local = parsed.hostname === "localhost" || parsed.hostname === "127.0.0.1" || parsed.hostname === "[::1]";
    if (parsed.host !== host || (parsed.protocol !== "https:" && !(parsed.protocol === "http:" && local))) {
      return new NextResponse("Forbidden", { status: 403 });
    }
  }
  catch { return new NextResponse("Forbidden", { status: 403 }); }
  if (Number(request.headers.get("content-length") || 0) > 12000) return new NextResponse("Invalid token", { status: 400 });
  let token: unknown;
  let accepted: unknown;
  try { const input = await request.json(); token = input.idToken; accepted = input.acceptedPolicies; }
  catch { return new NextResponse("Invalid token", { status: 400 }); }
  if (typeof token !== "string" || token.length < 100 || token.length > 10000) return new NextResponse("Invalid token", { status: 400 });
  let uid: string;
  try { uid = await verifyFirebaseIdToken(token, publicKeys, projectId); }
  catch { return new NextResponse("Invalid token", { status: 401 }); }
  try {
    const owner = `firebase:${uid}`;
    if (accepted === true) await recordConsent(owner);
    if (!(await hasConsent(owner))) return new NextResponse("Policy acceptance required", { status: 428 });
    const response = NextResponse.json({ status: "authenticated" });
    response.cookies.set(sessionCookie(), newSession(owner), {
      httpOnly: true, sameSite: "strict", secure: new URL(origin).protocol === "https:",
      path: "/", maxAge: sessionLifetime(),
    });
    return response;
  } catch { return new NextResponse("Session storage unavailable", { status: 503 }); }
}
