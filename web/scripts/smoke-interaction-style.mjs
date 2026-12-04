import { chromium } from "playwright-core";
import { readFileSync } from "node:fs";
import { createHmac } from "node:crypto";

const env = readFileSync(new URL("../.env.local", import.meta.url), "utf8").replace(/^\uFEFF/, "");
const secret = env.match(/^LAB_SESSION_SECRET=(.+)$/m)?.[1]?.trim();
if (!secret) throw new Error("test session secret missing");
const base = process.env.SMOKE_BASE_URL || "http://127.0.0.1:3000";
const expires = String(Math.floor(Date.now() / 1000) + 3600);
const identity = Buffer.from("interaction-style-smoke").toString("base64url");
const mac = createHmac("sha256", secret).update(`${expires}.${identity}`).digest("base64url");
const browser = await chromium.launch({ executablePath: "C:/Program Files (x86)/Microsoft/Edge/Application/msedge.exe", headless: true, args: ["--no-sandbox", "--disable-gpu"] });

try {
  for (const width of [1440, 390]) {
    const page = await browser.newPage({ viewport: { width, height: 844 } });
    await page.context().addCookies([{ name: "genome_session_v2", value: `${expires}.${identity}.${mac}`, url: base, httpOnly: true, sameSite: "Strict" }]);
    await page.route("**/api/interaction", async route => {
      if (route.request().method() !== "POST") return route.continue();
      const request = route.request().postDataJSON();
      await route.fulfill({ status: 200, contentType: "application/json", body: JSON.stringify({ request_id: request.request_id, conversation_id: request.conversation_id, answer: "Test reply", sources: [], citations: [], mode: "catalog_ai" }) });
    });
    await page.goto(`${base}/dashboard/interaction`);
    await page.getByLabel("Your question").fill("Test prompt aligned right");
    await page.getByRole("button", { name: "Send" }).click();
    await page.getByText("Test reply").waitFor();
    const layout = await page.evaluate(() => {
      const thread = document.querySelector(".interaction-thread").getBoundingClientRect();
      const user = document.querySelector(".interaction-message.user").getBoundingClientRect();
      const form = document.querySelector(".interaction-form");
      const textarea = form.querySelector("textarea");
      return { threadRight: thread.right, userRight: user.right, userLeft: user.left,
        background: getComputedStyle(textarea).backgroundColor, viewport: innerWidth,
        documentWidth: document.documentElement.scrollWidth };
    });
    if (Math.abs(layout.threadRight - layout.userRight) > 3) throw new Error(`user prompt not right aligned at ${width}px: ${JSON.stringify(layout)}`);
    if (layout.background !== "rgb(216, 216, 210)") throw new Error(`composer background incorrect: ${JSON.stringify(layout)}`);
    if (layout.documentWidth > layout.viewport + 1) throw new Error(`horizontal overflow: ${JSON.stringify(layout)}`);
    await page.screenshot({ path: `../.local/interaction-style-${width}.png`, fullPage: true });
    await page.close();
  }
  process.stdout.write("Chat composer contrast and right-aligned user messages passed at 1440px and 390px.\n");
} finally { await browser.close(); }
