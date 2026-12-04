import type { Metadata } from "next";
import SubmitForm from "./submit-form";

export const metadata: Metadata = { title: "Submit a paper", robots: { index: false, follow: false } };
export default function SubmitPaper() { return <><h1 className="visually-hidden">Submit a paper</h1><p className="dashboard-intro">Upload your paper for private review. Submission does not publish it.</p><SubmitForm /></>; }
