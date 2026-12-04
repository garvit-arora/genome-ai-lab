import assert from "node:assert/strict";
import test from "node:test";
import { allowedSiteHost } from "../app/host-policy.ts";

test("local hosts work without deployment configuration", () => {
  assert.equal(allowedSiteHost("127.0.0.1:3000"), true);
  assert.equal(allowedSiteHost("localhost"), true);
  assert.equal(allowedSiteHost("[::1]:3000"), true);
  assert.equal(allowedSiteHost("example.com"), false);
});

test("hosted access requires an exact HTTPS origin", () => {
  assert.equal(allowedSiteHost("genome-ai-lab.onrender.com", "https://genome-ai-lab.onrender.com"), true);
  assert.equal(allowedSiteHost("evil.genome-ai-lab.onrender.com", "https://genome-ai-lab.onrender.com"), false);
  assert.equal(allowedSiteHost("genome-ai-lab.onrender.com.evil.test", "https://genome-ai-lab.onrender.com"), false);
  assert.equal(allowedSiteHost("genome-ai-lab.onrender.com", "http://genome-ai-lab.onrender.com"), false);
  assert.equal(allowedSiteHost("genome-ai-lab.onrender.com", "https://user:pass@genome-ai-lab.onrender.com"), false);
  assert.equal(allowedSiteHost("genome-ai-lab.onrender.com", "https://genome-ai-lab.onrender.com/path"), false);
  assert.equal(allowedSiteHost("genome-ai-lab.onrender.com,evil.test", "https://genome-ai-lab.onrender.com"), false);
});
