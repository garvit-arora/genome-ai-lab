import test from "node:test";
import assert from "node:assert/strict";
import { createLocalJWKSet, exportJWK, generateKeyPair, SignJWT } from "jose";
import { verifyFirebaseIdToken } from "../app/firebase-token.ts";

test("Firebase token verification checks signature, project and identity claims", async () => {
  const { publicKey, privateKey } = await generateKeyPair("RS256");
  const jwk = await exportJWK(publicKey);
  jwk.kid = "test-key";
  jwk.alg = "RS256";
  jwk.use = "sig";
  const keys = createLocalJWKSet({ keys: [jwk] });
  const now = Math.floor(Date.now() / 1000);
  async function token(claims = {}, audience = "test-project", signer = privateKey) {
    return new SignJWT({ email: "reader@example.org", auth_time: now - 5, ...claims })
      .setProtectedHeader({ alg: "RS256", kid: "test-key" })
      .setSubject("firebase-uid-1").setAudience(audience)
      .setIssuer("https://securetoken.google.com/test-project")
      .setIssuedAt(now - 5).setExpirationTime(now + 300).sign(signer);
  }
  assert.equal(await verifyFirebaseIdToken(await token(), keys, "test-project"), "firebase-uid-1");
  await assert.rejects(verifyFirebaseIdToken(await token({}, "other-project"), keys, "test-project"));
  await assert.rejects(verifyFirebaseIdToken(await token({ auth_time: undefined }), keys, "test-project"));
  const other = await generateKeyPair("RS256");
  await assert.rejects(verifyFirebaseIdToken(await token({}, "test-project", other.privateKey), keys, "test-project"));
});
