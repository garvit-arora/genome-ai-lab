import { chromium } from "playwright-core";
import { readFileSync } from "node:fs";
import { createHmac } from "node:crypto";

const env = readFileSync(new URL("../.env.local", import.meta.url), "utf8").replace(/^\uFEFF/, "");
const secret = env.match(/^LAB_SESSION_SECRET=(.+)$/m)?.[1]?.trim();
if (!secret) throw new Error("Local smoke session secret missing");
const base = "http://127.0.0.1:3000";
const browser = await chromium.launch({ executablePath: "C:/Program Files (x86)/Microsoft/Edge/Application/msedge.exe", headless: true, args: ["--no-sandbox", "--disable-gpu"] });
try {
  const page = await browser.newPage({ viewport: { width: 1440, height: 900 } });
  await page.goto(base);
  if (await page.locator(".home-masthead-image img").count() !== 1) throw new Error("Landing art missing");
  await page.screenshot({ path: "../.local/genome-landing.png", fullPage: false });
  for (const route of ["terms", "privacy"]) { await page.goto(`${base}/${route}`); await page.locator(".policy-page h1").waitFor(); }
  await page.goto(`${base}/login`);
  await page.getByRole("button", { name: "Create account" }).click();
  if (!(await page.locator('input[name="policies"]').isVisible())) throw new Error("Policy consent missing");
  const expires = String(Math.floor(Date.now() / 1000) + 3600);
  const identity = Buffer.from("smoke-genome-ui").toString("base64url");
  const mac = createHmac("sha256", secret).update(`${expires}.${identity}`).digest("base64url");
  await page.context().addCookies([{ name: "genome_session_v2", value: `${expires}.${identity}.${mac}`, url: base, httpOnly: true, sameSite: "Strict" }]);
  await page.goto(`${base}/dashboard`);
  if (await page.getByRole("heading", { name: "Research brain" }).count()) throw new Error("Removed brain panel is visible");
  if (await page.locator(".dashboard-brand img").count() !== 1) throw new Error("Dashboard logo missing");
  await page.screenshot({ path: "../.local/genome-dashboard.png", fullPage: false });
  for (const route of ["papers", "leaderboard", "claims", "settings", "submit"]) {
    await page.goto(`${base}/dashboard/${route}`);
    await page.locator(".dashboard-nav").waitFor();
    if (await page.locator(".state-message, .member-form").count() < 1) throw new Error(`${route} has no usable state`);
  }
  await page.goto(`${base}/dashboard/settings`);
  await page.route("**/api/profile", async route => {
    if (route.request().method() === "POST") await route.fulfill({ status: 200, contentType: "application/json", body: '{"status":"saved"}' });
    else await route.continue();
  });
  await page.locator('.member-form input[required]').first().fill("Smoke Test");
  await page.getByRole("button", { name: "Save profile" }).click();
  await page.getByRole("status").filter({ hasText: "Profile saved." }).waitFor();
  if (await page.locator(".member-status").count()) throw new Error("Profile notification rendered at page bottom");
  const toastPosition = await page.locator(".site-toast").filter({ hasText: "Profile saved." }).evaluate(element => getComputedStyle(element.parentElement).position);
  if (toastPosition !== "fixed") throw new Error("Profile toast is not viewport-fixed");
  await page.screenshot({ path: "../.local/genome-toast.png", fullPage: false });
  await page.unroute("**/api/profile");
  await page.route("**/api/profile", async route => {
    if (route.request().method() === "POST") await route.fulfill({ status: 503, contentType: "application/json", body: '{"error":"Profile could not be saved."}' });
    else await route.continue();
  });
  await page.getByRole("button", { name: "Save profile" }).click();
  const errorToast = page.getByRole("alert").filter({ hasText: "Profile could not be saved." });
  await errorToast.waitFor();
  await errorToast.getByRole("button", { name: "Dismiss notification" }).click();
  if (await errorToast.count()) throw new Error("Dismissed toast remained visible");
  await page.unroute("**/api/profile");
  await page.setViewportSize({ width: 390, height: 844 });
  await page.goto(`${base}/dashboard`);
  await page.getByRole("button", { name: "Open menu" }).click();
  await page.getByRole("link", { name: "Our papers" }).click();
  await page.waitForURL("**/dashboard/papers");
  await page.waitForTimeout(300);
  if (await page.locator(".dashboard-nav.is-open").count()) throw new Error("Mobile menu stayed open after navigation");
  const overflow = await page.evaluate(() => document.documentElement.scrollWidth - innerWidth);
  if (overflow > 2) throw new Error(`Mobile page overflowed by ${overflow}px`);
  await page.screenshot({ path: "../.local/genome-mobile.png", fullPage: false });
  console.log("New UI smoke passed: artwork, policies, consent, overview, five account/paper pages, and fixed profile toast.");
} finally { await browser.close(); }
