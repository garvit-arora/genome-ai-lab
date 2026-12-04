import type { Metadata } from "next";
import { notFound } from "next/navigation";
import FlipReader from "../../../reader/[id]/reader";

export const metadata: Metadata = { title: "Paper reader", robots: { index: false, follow: false } };

export default async function DashboardReader({ params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  if (!/^\d{4}\.\d{4,5}$/.test(id)) notFound();
  return <section className="paper-reader dashboard-reader">
    <h1 className="visually-hidden">Paper reader</h1>
    <p className="dashboard-intro">Source preprint arXiv:{id}. This is not a verified Genome AI Labs finding. <a href={`https://arxiv.org/abs/${id}`} rel="noreferrer">Original arXiv record</a>.</p>
    <FlipReader id={id} />
  </section>;
}
