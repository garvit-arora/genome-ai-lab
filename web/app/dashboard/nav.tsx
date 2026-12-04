"use client";

import Link from "next/link";
import Image from "next/image";
import { usePathname } from "next/navigation";
import { useEffect, useState } from "react";

const items = [
  ["Overview", "/dashboard"],
  ["Research pipeline", "/dashboard/pipeline"],
  ["AI interaction", "/dashboard/interaction"],
  ["News", "/dashboard/news"],
  ["Files", "/dashboard/files"],
  ["Research progress", "/dashboard/research"],
  ["Sources", "/dashboard/sources"],
  ["Our papers", "/dashboard/papers"],
  ["Submit a paper", "/dashboard/submit"],
  ["Leaderboard", "/dashboard/leaderboard"],
  ["Claims", "/dashboard/claims"],
  ["Account settings", "/dashboard/settings"],
] as const;

export default function DashboardNav() {
  const pathname = usePathname();
  const [open, setOpen] = useState(false);
  useEffect(() => { setOpen(false); }, [pathname]);
  useEffect(() => {
    if (!open) return;
    const close = (event: KeyboardEvent) => { if (event.key === "Escape") setOpen(false); };
    window.addEventListener("keydown", close);
    return () => window.removeEventListener("keydown", close);
  }, [open]);
  return <>
    <button className="dashboard-menu-toggle" type="button" aria-label={open ? "Close menu" : "Open menu"} aria-expanded={open} aria-controls="dashboard-sidebar" onClick={() => setOpen(value => !value)}><span /><span /><span /></button>
    {open && <button className="dashboard-menu-backdrop" type="button" aria-label="Close menu" onClick={() => setOpen(false)} />}
    <aside id="dashboard-sidebar" className={`dashboard-nav${open ? " is-open" : ""}`} aria-label="Dashboard navigation">
      <Link className="dashboard-brand" href="/dashboard" aria-label="Genome AI Labs overview"><Image src="/logo.png" alt="Genome AI Labs" width={220} height={220} priority /></Link>
      <nav>{items.map(([label, href]) => <Link key={href} href={href} onClick={() => setOpen(false)} aria-current={pathname === href || (href === "/dashboard/files" && pathname.startsWith("/dashboard/reader/")) ? "page" : undefined}>{label}</Link>)}</nav>
      <span className="dashboard-nav-note">Research workspace</span>
    </aside>
  </>;
}
