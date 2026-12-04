"use client";

import { useState, type FormEvent } from "react";
import { useToast } from "../../toast";

export default function ClaimsForm({ papers }: { papers: { id: string; title: string }[] }) {
  const [busy, setBusy] = useState(false);
  const toast = useToast();

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setBusy(true);
    const form = event.currentTarget;
    const data = Object.fromEntries(new FormData(form).entries());
    try {
      const response = await fetch("/api/claims", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(data) });
      const result = await response.json();
      toast(response.ok ? `Claim received. Reference: ${result.claim_id}` : result.error || "Claim could not be sent.", response.ok ? "success" : "error");
      if (response.ok) form.reset();
    } catch { toast("Claim could not be sent.", "error"); }
    finally { setBusy(false); }
  }

  return <form className="member-form" onSubmit={submit}>
    <label>Paper <select name="paper_id" required defaultValue=""><option value="" disabled>Select a paper</option>{papers.map(paper => <option key={paper.id} value={paper.id}>{paper.title}</option>)}</select></label>
    <label>Your email <input name="email" type="email" required maxLength={254} /></label>
    <label>Phone (optional) <input name="phone" type="tel" maxLength={30} /></label>
    <label>What happened? Include links or other proof you can share. <textarea name="evidence" required minLength={30} maxLength={8000} rows={8} /></label>
    <button disabled={busy}>{busy ? "Sending…" : "Submit claim"}</button>
  </form>;
}
