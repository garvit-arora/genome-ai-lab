import { chromium } from "playwright-core";
import { readFileSync } from "node:fs";
import { createHmac } from "node:crypto";

const env = readFileSync(new URL("../.env.local", import.meta.url), "utf8").replace(/^\uFEFF/, "");
const secret = env.match(/^LAB_SESSION_SECRET=(.+)$/m)?.[1]?.trim();
if (!secret) throw new Error("test session secret missing");
const base = process.env.SMOKE_BASE_URL || "http://127.0.0.1:3000";
const browser = await chromium.launch({ executablePath: "C:/Program Files (x86)/Microsoft/Edge/Application/msedge.exe", headless: true, args: ["--no-sandbox", "--disable-gpu"] });
try {
  const expires = String(Math.floor(Date.now() / 1000) + 3600);
  const identity = Buffer.from("chat-smoke").toString("base64url");
  const mac = createHmac("sha256", secret).update(`${expires}.${identity}`).digest("base64url");
  const cookie = { name: "genome_session_v2", value: `${expires}.${identity}.${mac}`, url: base, httpOnly: true, sameSite: "Strict" };
  const desktop = await browser.newPage({ viewport: { width: 1440, height: 900 } });
  const pageErrors = [];
  desktop.on("pageerror", error => pageErrors.push(error.message));
  await desktop.context().addCookies([cookie]);
  const responses = [];
  desktop.on("response", response => {
    if (response.url().endsWith("/api/interaction") && response.request().method() === "POST" && response.ok()) {
      void response.json().then(result => responses.push(result)).catch(() => {});
    }
  });
  await desktop.goto(`${base}/dashboard/interaction`);
  await desktop.getByRole("button", { name: "New chat" }).waitFor();
  if (await desktop.getByText("Enter a paper topic or title to search the recent catalog.").count()) throw new Error("old chat heading remains");
  if (await desktop.locator(".site-header").count()) throw new Error("landing header present in dashboard");
  if (await desktop.locator(".dashboard-brand").innerText() !== "ResearchOS") throw new Error("dashboard brand missing");

  await desktop.getByLabel("Your question").fill("hi");
  await desktop.getByRole("button", { name: "Send" }).click();
  await desktop.getByLabel("Your question").fill("Tell me about any research paper");
  await desktop.getByRole("button", { name: "Send" }).click();
  await desktop.waitForFunction(() => document.querySelectorAll(".interaction-message.assistant").length === 2 && !document.querySelector(".interaction-message .interaction-thinking"), undefined, { timeout: 40000 });
  for (let retry = 0; responses.length < 2 && retry < 20; retry++) await new Promise(resolve => setTimeout(resolve, 25));
  if (responses.length !== 2 || responses[0].request_id === responses[1].request_id) throw new Error("concurrent chat request identities crossed");
  const paperResponse = responses.find(item => item.sources?.length > 0);
  if (!paperResponse) throw new Error("general paper question returned no real catalog entries");
  const assistantRows = desktop.locator(".interaction-message.assistant");
  if (await assistantRows.nth(0).locator(".interaction-results").count() !== 0 || await assistantRows.nth(1).locator(".interaction-results li").count() < 1) throw new Error("concurrent replies attached to the wrong question");
  await desktop.getByRole("button", { name: "Chat history" }).click();
  await desktop.locator(".interaction-history > button").first().waitFor();
  await desktop.getByRole("button", { name: "Close history" }).click();

  await desktop.getByRole("button", { name: /Papers/ }).click();
  const dialog = desktop.getByRole("dialog", { name: "Papers" });
  await dialog.waitFor();
  await dialog.locator(".paper-picker-list > button").first().waitFor();
  if (await dialog.locator(".paper-picker-list > button").count() !== 24) throw new Error("first catalog page is not 24 papers");
  await desktop.screenshot({ path: "../.local/paper-dialog-desktop-review.png", fullPage: true });
  await dialog.getByRole("button", { name: "Next" }).click();
  await dialog.getByText("Page 2").waitFor();
  await dialog.getByLabel("Search all papers").fill("Bipartite Edge Recovery");
  await dialog.getByRole("button", { name: /Bipartite Edge Recovery in Formalized Mathematics/ }).waitFor();
  await dialog.getByRole("button", { name: /Bipartite Edge Recovery in Formalized Mathematics/ }).click();
  await desktop.getByLabel("Your question").fill("Explain the paper's objective using its source text.");
  const responsePromise = desktop.waitForResponse(response => response.url().endsWith("/api/interaction") && response.request().method() === "POST", { timeout: 35000 });
  await desktop.getByRole("button", { name: "Send" }).click();
  await desktop.getByRole("status").waitFor();
  const response = await responsePromise;
  if (!response.ok()) throw new Error(`paper API status ${response.status()}`);
  const result = await response.json();
  if (!result.paper?.indexed || result.citations?.length < 1) throw new Error("indexed paper provenance missing");
  await desktop.getByText(`Source passages (${result.citations.length})`).waitFor();
  await desktop.locator(".interaction-paper-links a").first().waitFor();
  if (await desktop.locator(".source-folder").count()) throw new Error("removed folder UI is still present");
  await desktop.screenshot({ path: "../.local/chat-desktop-review.png", fullPage: true });
  await desktop.getByRole("button", { name: "New chat" }).click();
  if (await desktop.locator(".interaction-message").count()) throw new Error("new chat did not clear thread");
  await desktop.getByRole("button", { name: "Chat history" }).click();
  const chatsRead = await (await desktop.request.get(`${base}/api/chat-history`)).json();
  const firstChatRead = chatsRead.chats?.[0]?.conversation_id ? await (await desktop.request.get(`${base}/api/chat-history?conversation_id=${chatsRead.chats[0].conversation_id}`)).json() : null;
  await desktop.locator(".interaction-history > button").first().click();
  await desktop.waitForTimeout(1200);
  if (await desktop.locator(".interaction-message.assistant").count() === 0) throw new Error(`stored chat not restored: api turns=${firstChatRead?.turns?.length} ui=${await desktop.locator(".interaction-thread").innerText()}`);
  if (await desktop.locator(".interaction-message.assistant").count() !== 3) throw new Error("stored chat not restored");

  const mobile = await browser.newPage({ viewport: { width: 390, height: 844 }, isMobile: true, deviceScaleFactor: 1 });
  await mobile.context().addCookies([cookie]);
  await mobile.goto(`${base}/dashboard/interaction`);
  if (await mobile.locator(".site-header").count()) throw new Error("landing header present on mobile dashboard");
  await mobile.getByRole("button", { name: "Open menu" }).click();
  if (await mobile.locator(".dashboard-nav.is-open").count() !== 1) throw new Error("mobile sidebar did not open");
  await mobile.waitForTimeout(300);
  await mobile.screenshot({ path: "../.local/chat-mobile-menu-review.png", fullPage: true });
  await mobile.getByRole("button", { name: "Close menu" }).first().click();
  if (await mobile.locator(".dashboard-nav.is-open").count()) throw new Error("mobile sidebar did not close");
  await mobile.waitForTimeout(300);
  await mobile.getByLabel("Your question").fill("A long question ".repeat(30));
  const chatSize = await mobile.evaluate(() => ({ viewport: innerHeight, page: document.documentElement.scrollHeight, composer: document.querySelector(".interaction-form").getBoundingClientRect().bottom }));
  if (chatSize.page > chatSize.viewport + 2 || chatSize.composer > chatSize.viewport + 1) throw new Error(`chat composer escaped viewport: ${JSON.stringify(chatSize)}`);
  await mobile.screenshot({ path: "../.local/chat-mobile-review.png", fullPage: true });
  await mobile.getByRole("button", { name: /Papers/ }).click();
  await mobile.getByRole("dialog", { name: "Papers" }).locator(".paper-picker-list > button").first().waitFor();
  await mobile.screenshot({ path: "../.local/paper-dialog-mobile-review.png", fullPage: true });
  await mobile.getByRole("button", { name: "Close paper search" }).click();
  for (const route of ["", "/pipeline", "/news", "/files", "/research", "/sources", "/interaction"]) {
    await mobile.goto(`${base}/dashboard${route}`);
    const sizes = await mobile.evaluate(() => ({ viewport: innerWidth, document: document.documentElement.scrollWidth }));
    if (sizes.document > sizes.viewport + 1) throw new Error(`horizontal overflow on mobile ${route}: ${JSON.stringify(sizes)}`);
    if (await mobile.locator(".site-header").count()) throw new Error(`landing header on mobile dashboard ${route}`);
    if (route === "/pipeline" && await mobile.locator(".pipeline-architecture").count() !== 1) throw new Error("workflow architecture missing");
  }
  await mobile.goto(`${base}/dashboard/news?view=newspaper`);
  await mobile.locator(".research-newspaper .newspaper-grid article").first().waitFor();
  await mobile.screenshot({ path: "../.local/newspaper-mobile-review.png", fullPage: true });
  if (pageErrors.length) throw new Error(`browser errors: ${pageErrors.join(" | ")}`);
  process.stdout.write(`general_requests=2 general_ai=${responses.filter(item => item.mode === "catalog_ai").length} paper_mode=${result.mode} citations=${result.citations.length} mobile_layout=ok\n`);
} finally { await browser.close(); }
