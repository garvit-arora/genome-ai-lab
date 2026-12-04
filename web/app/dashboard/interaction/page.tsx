import type { Metadata } from "next";
import Interaction from "./interaction";

export const metadata: Metadata = { title: "AI interaction", robots: { index: false, follow: false } };

export default function InteractionPage() {
  return <>
    <h1 className="visually-hidden">AI interaction</h1>
    <Interaction />
  </>;
}
