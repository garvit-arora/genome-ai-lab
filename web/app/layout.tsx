import type { Metadata } from "next";
import type { ReactNode } from "react";
import "./folder.css";
import "./site.css";
import SiteChrome from "./site-chrome";
import { ToastProvider } from "./toast";

export const metadata: Metadata = {
  metadataBase: new URL("https://genome-ai-lab.onrender.com"),
  title: { default: "Genome AI Labs — Autonomous scientific research", template: "%s | Genome AI Labs" },
  description: "A computational laboratory for discovering research and tracing scientific evidence.",
  icons: { icon: "/favicon.png" },
  openGraph: {
    type: "website",
    url: "https://genome-ai-lab.onrender.com",
    siteName: "Genome AI Labs",
    title: "Genome AI Labs — Autonomous scientific research",
    description: "A computational laboratory for discovering research and tracing scientific evidence.",
    images: [{ url: "/image.png", width: 1893, height: 942, alt: "Genome AI Labs research website" }],
  },
  twitter: {
    card: "summary_large_image",
    images: ["/image.png"],
  },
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
