import { NextResponse } from "next/server";

export function GET() {
  return NextResponse.json({ status: "live", component: "web" },
    { headers: { "Cache-Control": "no-store" } });
}
