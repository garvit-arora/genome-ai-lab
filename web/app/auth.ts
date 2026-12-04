import "server-only";
import { createHmac, timingSafeEqual } from "node:crypto";
import { cookies } from "next/headers";

const cookieName = "genome_session_v2";
const lifetimeSeconds = 60 * 60 * 8;

function secret() { return process.env.LAB_SESSION_SECRET || ""; }

function signature(payload: string, identity: string) {
  return createHmac("sha256", secret()).update(payload + "." + identity).digest("base64url");
}

export function newSession(uid: string) {
  if (!uid || uid.length > 160) throw new Error("invalid session identity");
  const payload = String(Math.floor(Date.now() / 1000) + lifetimeSeconds);
  const identity = Buffer.from(uid).toString("base64url");
  return `${payload}.${identity}.${signature(payload, identity)}`;
}

export async function sessionUserID(): Promise<string | null> {
  if (!secret()) return null;
  const value = (await cookies()).get(cookieName)?.value || "";
  const [payload, identity, mac, extra] = value.split(".");
  if (!payload || !identity || !mac || extra || !/^\d{10}$/.test(payload)) return null;
  const uid = Buffer.from(identity, "base64url").toString();
  if (!uid || uid.length > 160) return null;
  const expires = Number(payload);
  if (expires < Date.now() / 1000 || expires > Date.now() / 1000 + lifetimeSeconds) return null;
  const left = Buffer.from(mac);
  const right = Buffer.from(signature(payload, identity));
  return left.length === right.length && timingSafeEqual(left, right) ? uid : null;
}

export async function hasSession() { return (await sessionUserID()) !== null; }

export function sessionCookie() { return cookieName; }
export function sessionLifetime() { return lifetimeSeconds; }
