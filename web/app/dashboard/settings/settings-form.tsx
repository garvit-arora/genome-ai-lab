"use client";

import { useEffect, useState, type FormEvent } from "react";
import { useToast } from "../../toast";

type ProfileFields = { name: string; college: string; field: string; website: string; bio: string };
const emptyProfile: ProfileFields = { name: "", college: "", field: "", website: "", bio: "" };

export default function SettingsForm() {
  const [profile, setProfile] = useState<ProfileFields>(emptyProfile);
  const [busy, setBusy] = useState(false);
  const [resumeUploaded, setResumeUploaded] = useState(false);
  const toast = useToast();

  useEffect(() => {
    let active = true;
    fetch("/api/profile", { cache: "no-store" })
      .then(async response => { if (!response.ok) throw new Error(); return response.json(); })
      .then(data => { if (active && data.profile) setProfile({ name: data.profile.name || "", college: data.profile.college || "", field: data.profile.field || "", website: data.profile.website || "", bio: data.profile.bio || "" }); })
      .catch(() => { if (active) toast("Profile could not be loaded.", "error"); });
    fetch("/api/profile/resume", { cache: "no-store" })
      .then(async response => { if (!response.ok) throw new Error(); return response.json(); })
      .then(data => { if (active) setResumeUploaded(data.uploaded === true); })
      .catch(() => { if (active) toast("Resume status could not be loaded.", "error"); });
    return () => { active = false; };
  }, [toast]);

  function change(field: keyof ProfileFields, value: string) { setProfile(current => ({ ...current, [field]: value })); }

  async function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setBusy(true);
    try {
      const response = await fetch("/api/profile", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(profile) });
      const data = await response.json();
      toast(response.ok ? "Profile saved." : data.error || "Profile could not be saved.", response.ok ? "success" : "error");
    } catch { toast("Profile could not be saved.", "error"); }
    finally { setBusy(false); }
  }

  async function uploadResume(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setBusy(true);
    const form = event.currentTarget;
    try {
      const response = await fetch("/api/profile/resume", { method: "POST", body: new FormData(form) });
      const data = await response.json();
      toast(response.ok ? "Resume stored privately." : data.error || "Resume upload failed.", response.ok ? "success" : "error");
      if (response.ok) { setResumeUploaded(true); form.reset(); }
    } catch { toast("Resume upload failed.", "error"); }
    finally { setBusy(false); }
  }

  async function deleteResume() {
    setBusy(true);
    try {
      const response = await fetch("/api/profile/resume", { method: "DELETE" });
      toast(response.ok ? "Resume removed." : "Resume could not be removed.", response.ok ? "success" : "error");
      if (response.ok) setResumeUploaded(false);
    } catch { toast("Resume could not be removed.", "error"); }
    finally { setBusy(false); }
  }

  return <>
    <form className="member-form" onSubmit={save}>
      <label>Name <input required maxLength={120} value={profile.name} onChange={event => change("name", event.target.value)} /></label>
      <label>College or institution <input maxLength={160} value={profile.college} onChange={event => change("college", event.target.value)} /></label>
      <label>Research field <input maxLength={160} value={profile.field} onChange={event => change("field", event.target.value)} /></label>
      <label>Website <input type="url" maxLength={240} value={profile.website} onChange={event => change("website", event.target.value)} placeholder="https://" /></label>
      <label>About your research <textarea maxLength={1000} rows={5} value={profile.bio} onChange={event => change("bio", event.target.value)} /></label>
      <button disabled={busy}>{busy ? "Saving…" : "Save profile"}</button>
    </form>
    <section className="member-section">
      <h2>Resume</h2>
      <p className="record-meta">Optional. A PDF under 2 MB is stored privately. Its intended use is to help reviewers understand your research background and submissions. We do not parse it automatically, train on it, or publish it. Delete it at any time.</p>
      {resumeUploaded ? <button className="member-secondary" type="button" disabled={busy} onClick={deleteResume}>Delete resume</button> : <form className="member-form" onSubmit={uploadResume}>
        <label>Resume PDF <input name="resume" required type="file" accept="application/pdf,.pdf" /></label>
        <label className="policy-check"><input name="consent" required type="checkbox" /><span>I agree to private storage of this resume for my profile and paper review. I can delete it later.</span></label>
        <button disabled={busy}>Upload resume</button>
      </form>}
    </section>
  </>;
}
