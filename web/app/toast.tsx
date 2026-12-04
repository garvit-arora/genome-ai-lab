"use client";

import { createContext, useCallback, useContext, useEffect, useRef, useState, type ReactNode } from "react";

type ToastKind = "success" | "error" | "info";
type Toast = { id: number; message: string; kind: ToastKind };
type ToastContextValue = { showToast: (message: string, kind?: ToastKind) => void };

const ToastContext = createContext<ToastContextValue | null>(null);

export function ToastProvider({ children }: { children: ReactNode }) {
  const [toasts, setToasts] = useState<Toast[]>([]);
  const nextID = useRef(0);
  const timers = useRef(new Set<ReturnType<typeof setTimeout>>());
  const dismiss = useCallback((id: number) => setToasts(current => current.filter(item => item.id !== id)), []);

  const showToast = useCallback((message: string, kind: ToastKind = "info") => {
    const id = ++nextID.current;
    setToasts(current => [...current.slice(-2), { id, message, kind }]);
    const timer = setTimeout(() => { dismiss(id); timers.current.delete(timer); }, kind === "error" ? 8000 : 5000);
    timers.current.add(timer);
  }, [dismiss]);

  useEffect(() => () => { for (const timer of timers.current) clearTimeout(timer); timers.current.clear(); }, []);

  return <ToastContext.Provider value={{ showToast }}>
    {children}
    <div className="toast-stack" aria-label="Notifications">
      {toasts.map(toast => <div key={toast.id} className={`site-toast ${toast.kind}`} role={toast.kind === "error" ? "alert" : "status"}>
        <span>{toast.message}</span>
        <button type="button" onClick={() => dismiss(toast.id)} aria-label="Dismiss notification">×</button>
      </div>)}
    </div>
  </ToastContext.Provider>;
}

export function useToast() {
  const context = useContext(ToastContext);
  if (!context) throw new Error("ToastProvider is missing");
  return context.showToast;
}
