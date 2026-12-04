"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";

export default function SiteNav() {
  const inDashboard = usePathname().startsWith("/dashboard");
  return <nav aria-label="Main navigation">
    <Link href="/#mission">Mission</Link>
    <Link href="/#approach">Approach</Link>
    <Link href="/#method">Method</Link>
    <Link href={inDashboard ? "/dashboard/news" : "/news"}>News</Link>
    <Link href="/dashboard">Dashboard</Link>
    <Link href="/login">Login</Link>
  </nav>;
}
