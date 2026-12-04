import type { ReactNode } from "react";
import { redirect } from "next/navigation";
import { hasSession } from "../auth";
import DashboardNav from "./nav";

export default async function DashboardLayout({ children }: { children: ReactNode }) {
  if (!(await hasSession())) redirect("/login");
  return <main className="dashboard" id="content">
    <DashboardNav />
    <div className="dashboard-main">
      <div className="dashboard-topline"><form action="/api/logout" method="post"><button type="submit">Sign out</button></form></div>
      {children}
    </div>
  </main>;
}
