import { jwtVerify, type JWTVerifyGetKey } from "jose";

// Firebase ID token verification is independent of the browser SDK. The
// caller supplies Google's remote JWK set; no service-account key is needed.
export async function verifyFirebaseIdToken(token: string, keys: JWTVerifyGetKey, projectId: string): Promise<string> {
  const { payload } = await jwtVerify(token, keys, {
    algorithms: ["RS256"], audience: projectId,
    issuer: `https://securetoken.google.com/${projectId}`,
    clockTolerance: 5,
  });
  const now = Math.floor(Date.now() / 1000);
  if (!payload.sub || payload.sub.length > 128 || !payload.iat || payload.iat > now + 5 ||
      typeof payload.auth_time !== "number" || payload.auth_time > now + 5 ||
      typeof payload.email !== "string" || !payload.email.includes("@")) {
    throw new Error("invalid Firebase identity claims");
  }
  return payload.sub;
}
