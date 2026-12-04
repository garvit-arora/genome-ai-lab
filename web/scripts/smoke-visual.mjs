import { chromium } from "playwright-core";
import { readFileSync } from "node:fs";
import { createHmac } from "node:crypto";

const env = readFileSync(new URL("../.env.local", import.meta.url), "utf8").replace(/^\uFEFF/, "");
const secret = env.match(/^LAB_SESSION_SECRET=(.+)$/m)?.[1]?.trim();
const base = process.env.SMOKE_BASE_URL || "http://127.0.0.1:3000";
if (!secret) throw new Error("test session secret missing");
const browser = await chromium.launch({
  executablePath: "C:/Program Files (x86)/Microsoft/Edge/Application/msedge.exe",
  headless: true,
  args: ["--no-sandbox", "--disable-gpu"],
});
try {
  const page = await browser.newPage({ viewport: { width: 1440, height: 1000 } });
  await page.goto(`${base}/login`);
  await page.getByLabel("Email").waitFor();
  if (await page.locator(".site-footer").isVisible()) throw new Error("login footer is visible");
  if (await page.getByText("Local development access").count()) throw new Error("local login is visible");
  await page.screenshot({ path: "../.local/login-review.png", fullPage: true });
  const expires = String(Math.floor(Date.now() / 1000) + 60 * 60);
  const identity = Buffer.from("smoke-test").toString("base64url");
  const mac = createHmac("sha256", secret).update(`${expires}.${identity}`).digest("base64url");
  await page.context().addCookies([{ name: "genome_session_v2", value: `${expires}.${identity}.${mac}`, url: base, httpOnly: true, sameSite: "Strict" }]);
  await page.goto(`${base}/dashboard`);
  if (await page.locator(".site-header").count()) throw new Error("landing header present in dashboard");
  const totalText = await page.locator(".metric-grid dd").first().innerText();
  if (Number(totalText.replaceAll(",", "")) < 1) throw new Error("dashboard catalog count was empty");
  await page.screenshot({ path: "../.local/dashboard-review.png", fullPage: true });
  for (const [label, route, heading] of [
    ["Research pipeline", "/dashboard/pipeline", "Research pipeline"],
    ["AI interaction", "/dashboard/interaction", "AI interaction"],
    ["News", "/dashboard/news", "News"],
    ["Files", "/dashboard/files", "Files"],
    ["Research progress", "/dashboard/research", "Research progress"],
    ["Sources", "/dashboard/sources", "Sources"],
  ]) {
    await page.locator(".dashboard-nav").getByRole("link", { name: label, exact: true }).click();
    await page.waitForURL(`**${route}`);
    await page.getByRole("heading", { name: heading, exact: true, level: 1, hidden: true }).waitFor({ state: "attached" });
    if (await page.locator(".dashboard-nav").count() !== 1) throw new Error(`sidebar missing on ${route}`);
    if (await page.locator('.dashboard-nav [aria-current="page"]').innerText() !== label) throw new Error(`active sidebar item wrong on ${route}`);
    if (route === "/dashboard/interaction") {
      await page.getByLabel("Your question").fill("How many papers and experimental runs?");
      const responsePromise = page.waitForResponse(response => response.url().endsWith("/api/interaction"));
      await page.getByRole("button", { name: "Send" }).click();
      const response = await responsePromise;
      if (!response.ok()) throw new Error(`interaction API status=${response.status()} body=${await response.text()}`);
      try { await page.getByText(/Current records:/).waitFor({ timeout: 8000 }); }
      catch { throw new Error(`interaction response: ${await page.locator(".interaction-thread").innerText()}`); }
      await page.screenshot({ path: "../.local/interaction-review.png", fullPage: true });
    }
  }
  await page.screenshot({ path: "../.local/dashboard-sources-review.png", fullPage: true });
  if (await page.locator(".source-grid li").count() !== 27) throw new Error("registered source count is not 27");
  await page.locator(".dashboard-nav").getByRole("link", { name: "News" }).click();
  await page.waitForURL("**/dashboard/news");
  if (await page.locator(".dashboard-nav").count() !== 1) throw new Error("News left the dashboard shell");
  await page.goto(`${base}/files`);
  await page.waitForURL("**/dashboard/files");
  await page.goto(`${base}/news`);
  await page.getByRole("heading", { name: "News", exact: true, level: 1 }).waitFor();
  if (await page.locator(".dashboard-nav").count() !== 0) throw new Error("public news unexpectedly has dashboard sidebar");
  await page.getByRole("navigation", { name: "News display" }).getByRole("link", { name: "Newspaper" }).click();
  await page.locator(".research-newspaper .newspaper-grid article").first().waitFor();
  await page.screenshot({ path: "../.local/newspaper-public-review.png", fullPage: true });
  for (const route of ["research", "sources"]) {
    await page.goto(`${base}/${route}`);
    if (await page.locator(".dashboard-nav").count() !== 0) throw new Error(`public ${route} unexpectedly has dashboard sidebar`);
  }
  await page.goto(`${base}/reader/2612.03940`);
  await page.waitForURL("**/dashboard/reader/2612.03940");
  if (await page.locator(".dashboard-nav").count() !== 1) throw new Error("reader sidebar missing");
  await page.waitForFunction(() => {
    const text = document.body.innerText;
    return /1–2 \/ \d+/.test(text) || text.includes("could not be loaded");
  }, undefined, { timeout: 30000 });
  await page.locator('.book-page[data-rendered="true"]').nth(1).waitFor();
  const state = await page.locator(".reader-toolbar").innerText();
  await page.screenshot({ path: "../.local/reader-live-review.png", fullPage: true });
  await page.getByRole("button", { name: "Next spread" }).click();
  await page.getByText("3–4 / 6").waitFor();
  process.stdout.write(`dashboard=rendered dashboard_routes=6 public_routes=3 reader=${state.replace(/\s+/g, " ").trim()} next_spread=3-4\n`);
} finally {
  await browser.close();
}
