import type { Metadata } from "next";
import { redirect } from "next/navigation";
import { hasSession } from "../auth";
import FirebaseForm from "./firebase-form";

export const metadata: Metadata = { title: "Sign in", robots: { index: false, follow: false } };

export default async function Login() {
  if (await hasSession()) redirect("/dashboard");
  return <main className="login-page" id="content">
    <div className="login-panel">
      <p className="eyebrow">Genome AI Labs</p>
      <h1>Sign in</h1>
      <FirebaseForm />
    </div>
  </main>;
}
