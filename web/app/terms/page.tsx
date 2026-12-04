import type { Metadata } from "next";

export const metadata: Metadata = { title: "Terms of Use" };

export default function Terms() {
  return <main id="content" className="policy-page shell"><h1>Terms of Use</h1><p>Effective 4 December 2026. Genome AI Labs is a research platform under active development. These terms describe the service currently available and should be reviewed by legal counsel before public launch.</p>
    <h2>Research content</h2><p>Collected papers remain the work of their authors and publishers. Catalog records and AI explanations are not independently verified findings. Do not treat generated answers as scientific evidence without checking the cited primary source and experimental record.</p>
    <h2>Uploads and publication</h2><p>Upload only work you have permission to submit. Do not upload confidential third-party materials or executable content. A submitted paper is held for review; submission does not grant us permission to publish it, and publication is not automatic. You retain ownership of your work. A separate publication agreement and moderation process are required before public release.</p>
    <h2>Claims and conduct</h2><p>You may report suspected plagiarism or misattribution with supporting evidence. A claim is an allegation for review, not a finding of misconduct. Do not submit false reports or private information unrelated to a claim. We may restrict abusive use while preserving audit records needed to investigate it.</p>
    <h2>Availability</h2><p>The service can be interrupted, and free model providers may be unavailable. No research output, storage uptime, or publication timeline is guaranteed. Contact and governing jurisdiction details must be supplied before a public production launch.</p>
  </main>;
}
