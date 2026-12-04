import { notFound, redirect } from "next/navigation";

export default async function PaperReader({ params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  if (!/^\d{4}\.\d{4,5}$/.test(id)) notFound();
  redirect(`/dashboard/reader/${id}`);
}
