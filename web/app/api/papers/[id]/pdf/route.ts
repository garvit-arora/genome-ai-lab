import { NextRequest, NextResponse } from "next/server";

const maxBytes = 24 * 1024 * 1024;

export async function GET(_request: NextRequest, { params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  if (!/^\d{4}\.\d{4,5}$/.test(id)) return new NextResponse("Invalid arXiv ID", { status: 400 });
  try {
    const upstream = await fetch(`https://arxiv.org/pdf/${id}`, {
      headers: { "User-Agent": "GenomeAILabs/0.1 (research paper reader)" },
      redirect: "error", cache: "no-store", signal: AbortSignal.timeout(20000),
    });
    if (!upstream.ok || !upstream.body) return new NextResponse("PDF unavailable", { status: 502 });
    const length = Number(upstream.headers.get("content-length") || 0);
    if (length > maxBytes) return new NextResponse("PDF exceeds reader limit", { status: 413 });
    const reader = upstream.body.getReader();
    const chunks: Uint8Array[] = [];
    let total = 0;
    while (true) {
      const { value, done } = await reader.read();
      if (done) break;
      total += value.byteLength;
      if (total > maxBytes) { await reader.cancel(); return new NextResponse("PDF exceeds reader limit", { status: 413 }); }
      chunks.push(value);
    }
    const bytes = new Uint8Array(total);
    let offset = 0;
    for (const chunk of chunks) { bytes.set(chunk, offset); offset += chunk.byteLength; }
    if (total < 5 || new TextDecoder().decode(bytes.subarray(0, 5)) !== "%PDF-") return new NextResponse("Invalid PDF response", { status: 502 });
    return new NextResponse(bytes.buffer, { headers: {
      "Content-Type": "application/pdf", "Content-Disposition": `inline; filename="${id}.pdf"`,
      "Cache-Control": "private, max-age=300", "X-Content-Type-Options": "nosniff",
    } });
  } catch { return new NextResponse("PDF unavailable", { status: 502 }); }
}
