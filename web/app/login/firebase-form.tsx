"use client";

import { createUserWithEmailAndPassword, inMemoryPersistence, setPersistence, signInWithEmailAndPassword, signOut } from "@firebase/auth";
import { useState, type FormEvent } from "react";
import Link from "next/link";
import { firebaseAuth } from "../firebase-client";
import { useToast } from "../toast";

function messageFor(error: unknown): string {
  const code = typeof error === "object" && error !== null && "code" in error ? String(error.code) : "";
  switch (code) {
    case "auth/operation-not-allowed": return "Email/Password sign-in is disabled. Enable it in Firebase Authentication → Sign-in method.";
    case "auth/unauthorized-domain": return "This website domain is not authorized in Firebase Authentication settings.";
    case "auth/email-already-in-use": return "An account already uses this email. Select Sign in instead.";
    case "auth/weak-password": return "Choose a stronger password and try again.";
    case "auth/invalid-email": return "Enter a valid email address.";
    case "auth/invalid-credential":
    case "auth/user-not-found":
    case "auth/wrong-password": return "Email or password is incorrect. Select Create account if you have not registered yet.";
    case "auth/too-many-requests": return "Too many attempts. Wait a while before trying again.";
    case "auth/network-request-failed": return "Could not reach Firebase. Check your connection and try again.";
    default: return error instanceof Error && error.message === "consent required" ? "Accept the current Terms and Privacy Notice to continue." : error instanceof Error && error.message === "session failed"
      ? "Firebase accepted your credentials, but the website could not create a session. Check the website server configuration."
      : "Sign-in could not be completed. Check your details and try again.";
  }
}

export default function FirebaseForm() {
  const [mode, setMode] = useState<"login" | "register">("login");
  const [busy, setBusy] = useState(false);
  const toast = useToast();

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (busy) return;
    setBusy(true);
    const data = new FormData(event.currentTarget);
    const email = String(data.get("email") || "").trim();
    const password = String(data.get("password") || "");
    const acceptedPolicies = data.get("policies") === "on";
    if (!acceptedPolicies) { toast("Accept the Terms and Privacy Notice to continue.", "error"); setBusy(false); return; }
    try {
      const auth = firebaseAuth();
      await setPersistence(auth, inMemoryPersistence);
      const credential = mode === "register" ? await createUserWithEmailAndPassword(auth, email, password) : await signInWithEmailAndPassword(auth, email, password);
      const token = await credential.user.getIdToken();
      const response = await fetch("/api/session/firebase", {
        method: "POST", credentials: "same-origin", redirect: "error",
        headers: { "Content-Type": "application/json" }, body: JSON.stringify({ idToken: token, acceptedPolicies }),
      });
      await signOut(auth);
      if (response.status === 428) throw new Error("consent required");
      if (!response.ok) throw new Error("session failed");
      window.location.assign("/dashboard");
    } catch (cause) {
      try { await signOut(firebaseAuth()); } catch { /* Firebase may be unconfigured. */ }
      toast(messageFor(cause), "error");
      setBusy(false);
    }
  }

  return <div className="firebase-login">
    <div className="login-switch"><button type="button" aria-pressed={mode === "login"} onClick={() => setMode("login")}>Sign in</button><button type="button" aria-pressed={mode === "register"} onClick={() => setMode("register")}>Create account</button></div>
    <form onSubmit={submit}>
      <label htmlFor="firebase-email">Email</label>
      <input id="firebase-email" name="email" type="email" autoComplete="email" required maxLength={254} />
      <label htmlFor="firebase-password">Password</label>
      <input id="firebase-password" name="password" type="password" autoComplete={mode === "login" ? "current-password" : "new-password"} required minLength={6} maxLength={256} />
      <label className="policy-check"><input name="policies" type="checkbox" required /> <span>I agree to the <Link href="/terms" target="_blank">Terms</Link> and <Link href="/privacy" target="_blank">Privacy Notice</Link>.</span></label>
      <button type="submit" disabled={busy}>{busy ? "Please wait…" : mode === "login" ? "Sign in with email" : "Create account"}</button>
    </form>
  </div>;
}
