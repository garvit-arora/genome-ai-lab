import type { Metadata } from "next";
import SettingsForm from "./settings-form";

export const metadata: Metadata = { title: "Account settings", robots: { index: false, follow: false } };
export default function Settings() { return <><h1 className="visually-hidden">Account settings</h1><p className="dashboard-intro">Your profile is private. Only your name is required.</p><SettingsForm /></>; }
