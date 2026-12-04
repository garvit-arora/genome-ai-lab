import { NextResponse } from "next/server";

export async function GET() {
  const check = async (url: string) => {
    try {
      const response = await fetch(url, { cache: "no-store", redirect: "error", signal: AbortSignal.timeout(2000) });
      return response.ok;
    } catch { return false; }
  };
  const [backend, graph] = await Promise.all([
    check("http://127.0.0.1:18084/health/ready"),
    check("http://127.0.0.1:8090/health/ready"),
  ]);
  return NextResponse.json({ status: backend && graph ? "ready" : "degraded", backend, graph },
    { status: backend && graph ? 200 : 503, headers: { "Cache-Control": "no-store" } });
}
