"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import SiteNav from "./site-nav";

export default function SiteChrome({ position }: { position: "header" | "footer" }) {
  const pathname = usePathname();
  if (pathname.startsWith("/dashboard")) return null;
  if (position === "header") return <header className="site-header"><SiteNav /></header>;
  if (pathname === "/login") return null;
  return <footer className="site-footer">
    <div className="footer-grid">
      <div><h2>Research</h2><Link href="/news">News</Link><Link href="/research">Progress</Link><Link href="/sources">Sources</Link><Link href="/dashboard">Dashboard</Link></div>
      <div><h2>Science</h2><Link href="/#approach">Evidence</Link><Link href="/#method">Research contracts</Link></div>
      <div><h2>Platform</h2><Link href="/#foundations">Foundations</Link><Link href="/#join">Explore the lab</Link></div>
      <div><h2>References</h2><a href="https://github.com/openags/auto-researcher">OpenAGS</a><a href="https://github.com/arnavbathla/ai-scientist">AI Scientist</a></div>
      <div><h2>Connect</h2><Link href="/news">Research feed</Link></div>
      <div className="footer-policy-links"><h2>Policies</h2><Link href="/terms">Terms</Link><Link href="/privacy">Privacy</Link></div>
    </div>
    <p className="footer-copyright">Genome AI Labs © {new Date().getFullYear()}</p>
  </footer>;
}
