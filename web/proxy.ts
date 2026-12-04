import { NextRequest, NextResponse } from "next/server";
import { allowedSiteHost } from "./app/host-policy";

export function proxy(request: NextRequest) {
  const host = request.headers.get("host") ?? "";
  const publicOrigin = process.env.PUBLIC_SITE_ORIGIN ||
    (process.env.RENDER_EXTERNAL_HOSTNAME ? `https://${process.env.RENDER_EXTERNAL_HOSTNAME}` : "");
  if (!allowedSiteHost(host, publicOrigin)) {
    return new NextResponse("Host is not configured.", { status: 403 });
  }
  return NextResponse.next();
}

export const config = { matcher: ["/workbench/:path*", "/news/:path*", "/research/:path*", "/sources/:path*", "/dashboard/:path*", "/files/:path*", "/login/:path*", "/reader/:path*", "/api/papers/:path*", "/api/interaction", "/api/session/firebase", "/api/logout"] };
