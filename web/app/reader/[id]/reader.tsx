"use client";

import { useEffect, useRef, useState } from "react";
import type { PDFDocumentProxy, PDFDocumentLoadingTask, RenderTask } from "pdfjs-dist";

function Sheet({ document, number, zoom }: { document: PDFDocumentProxy; number: number; zoom: number }) {
  const canvas = useRef<HTMLCanvasElement>(null);
  const [error, setError] = useState(false);
  const [ready, setReady] = useState(false);
  useEffect(() => {
    setReady(false);
    let cancelled = false;
    let render: RenderTask | undefined;
    (async () => {
      try {
        const pdfPage = await document.getPage(number);
        if (cancelled || !canvas.current) return;
        const viewport = pdfPage.getViewport({ scale: Math.min(2, Math.max(.65, zoom)) * 1.4 });
        const context = canvas.current.getContext("2d");
        if (!context) return;
        canvas.current.width = viewport.width;
        canvas.current.height = viewport.height;
        render = pdfPage.render({ canvas: canvas.current, canvasContext: context, viewport });
        await render.promise;
        if (!cancelled) { setError(false); setReady(true); }
      } catch { if (!cancelled) setError(true); }
    })();
    return () => { cancelled = true; render?.cancel(); };
  }, [document, number, zoom]);
  return <div className="book-page" data-rendered={ready}>{error ? <p role="status">Page {number} could not be rendered.</p> : <canvas ref={canvas} aria-label={`Page ${number} of source PDF`} />}</div>;
}

export default function FlipReader({ id }: { id: string }) {
  const taskRef = useRef<PDFDocumentLoadingTask | null>(null);
  const [document, setDocument] = useState<PDFDocumentProxy | null>(null);
  const [first, setFirst] = useState(1);
  const [pages, setPages] = useState(0);
  const [zoom, setZoom] = useState(1);
  const [state, setState] = useState("Loading PDF…");
  const [turn, setTurn] = useState<"next" | "previous" | null>(null);

  useEffect(() => {
    let active = true;
    (async () => {
      try {
        const pdfjs = await import("pdfjs-dist");
        pdfjs.GlobalWorkerOptions.workerSrc = new URL("pdfjs-dist/build/pdf.worker.min.mjs", import.meta.url).toString();
        const task = pdfjs.getDocument({ url: `/api/papers/${id}/pdf`, withCredentials: false });
        taskRef.current = task;
        const loaded = await task.promise;
        if (!active) return;
        setDocument(loaded);
        setPages(loaded.numPages);
        setFirst(1);
        setState("");
      } catch { if (active) setState("The PDF could not be loaded. Open the original arXiv record."); }
    })();
    return () => { active = false; void taskRef.current?.destroy(); taskRef.current = null; };
  }, [id]);

  function flip(direction: "next" | "previous") {
    if (turn || (direction === "previous" && first <= 1) || (direction === "next" && first + 2 > pages)) return;
    setTurn(direction);
    window.setTimeout(() => { setFirst(current => current + (direction === "next" ? 2 : -2)); setTurn(null); }, 350);
  }

  return <div className="reader-body">
    <div className="reader-toolbar">
      <button onClick={() => flip("previous")} disabled={first <= 1 || !!turn} aria-label="Previous spread">← Previous</button>
      <span aria-live="polite">{pages ? `${first}${first + 1 <= pages ? `–${first + 1}` : ""} / ${pages}` : "—"}</span>
      <button onClick={() => flip("next")} disabled={!pages || first + 2 > pages || !!turn} aria-label="Next spread">Next →</button>
      <div className="reader-zoom"><button onClick={() => setZoom(Math.max(.65, zoom - .15))} aria-label="Zoom out">−</button><span>{Math.round(zoom * 100)}%</span><button onClick={() => setZoom(Math.min(2, zoom + .15))} aria-label="Zoom in">+</button></div>
    </div>
    {state && <p className="reader-state" role="status">{state}</p>}
    <div className={`book-stage${turn ? ` flip-${turn}` : ""}`}>
      <div className="book-spread">
        {document && <Sheet document={document} number={first} zoom={zoom} />}
        {document && (first + 1 <= pages ? <Sheet document={document} number={first + 1} zoom={zoom} /> : <div className="book-page book-blank" aria-hidden="true" />)}
      </div>
    </div>
  </div>;
}

