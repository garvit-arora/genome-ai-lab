"use client";

import { useState, type FormEvent } from "react";
import { useToast } from "../../toast";

export default function SubmitForm() {
  const [busy, setBusy] = useState(false);
  const toast = useToast();

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setBusy(true);
    const form = event.currentTarget;
    try {
      const response = await fetch("/api/submissions", { method: "POST", body: new FormData(form) });
      const data = await response.json();
      if (!response.ok) toast(data.error || "Upload failed.", "error");
      else {
        toast(data.status === "already_submitted" ? "This PDF is already in your submissions." : `Paper received for review. ID: ${data.submission_id}`, "success");
        form.reset();
      }
    } catch { toast("Upload failed.", "error"); }
    finally { setBusy(false); }
  }

  return <form className="member-form" onSubmit={submit}>
    <label>Paper title <input name="title" required maxLength={240} /></label>
    <label>Authors <input name="authors" required maxLength={500} /></label>
    <label>Abstract <textarea name="abstract" required maxLength={4000} rows={7} /></label>
    <label>PDF, up to 2 MB <input name="paper" required type="file" accept="application/pdf,.pdf" /></label>
    <label className="policy-check"><input name="rights" required type="checkbox" /><span>I have the right to submit this paper for private review. I understand it will not be published automatically.</span></label>
    <button disabled={busy}>{busy ? "Uploading…" : "Submit for review"}</button>
    <p className="record-meta">PDF bytes stay in private application storage. The system does not run code from submissions. This is not a journal submission or a public publication.</p>
  </form>;
}
