import test from "node:test";
import assert from "node:assert/strict";
import { validatePrivatePDF } from "../app/upload-validation.ts";

test("private PDF gate rejects non-PDF, truncation and oversized input", () => {
  const sample = Buffer.from(`%PDF-1.4\n${"x".repeat(100)}\n%%EOF`);
  assert.equal(validatePrivatePDF(sample), true);
  assert.equal(validatePrivatePDF(Buffer.from("not a pdf")), false);
  assert.equal(validatePrivatePDF(Buffer.from(`%PDF-1.4\n${"x".repeat(100)}`)), false);
  assert.equal(validatePrivatePDF(Buffer.concat([sample, Buffer.alloc(2_000_000)])), false);
  assert.equal(validatePrivatePDF(Buffer.from(`prefix\n${sample.toString()}`)), false);
});
