import type { Metadata } from "next";
import type { ReactNode } from "react";
import "./folder.css";
import "./site.css";
import SiteChrome from "./site-chrome";
import { ToastProvider } from "./toast";

export const metadata: Metadata = {
  title: { default: "Genome AI Labs — Autonomous scientific research", template: "%s | Genome AI Labs" },
  description: "A computational laboratory for discovering research and tracing scientific evidence.",
  icons: { icon: "/favicon.png" },
};

export default function Layout({ children }: { children: ReactNode }) {
  return (
    <html lang="en">
      <body>
        <ToastProvider>
          <a className="skip" href="#content">Skip to content</a>
          <SiteChrome position="header" />
          {children}
          <SiteChrome position="footer" />
        </ToastProvider>
      </body>
    </html>
  );
}
