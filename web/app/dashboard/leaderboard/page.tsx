import type { Metadata } from "next";
import { likedPaperIDs, publishedPapers } from "../../member-store";
import { sessionUserID } from "../../auth";
import LikeButton from "./like-button";

export const metadata: Metadata = { title: "Leaderboard", robots: { index: false, follow: false } };
export const dynamic = "force-dynamic";
export default async function Leaderboard() {
  let papers = null, liked: string[] = [];
  try { papers = await publishedPapers(); const owner = await sessionUserID(); if (owner) liked = await likedPaperIDs(owner, papers.map(p => p.submission_id)); } catch { /* Explicit unavailable state. */ }
  return <><h1 className="visually-hidden">Leaderboard</h1><p className="dashboard-intro">Most liked published papers.</p>{papers === null ? <p className="state-message">Leaderboard unavailable.</p> : papers.length ? <ol className="leaderboard">{papers.map((paper, index) => <li key={paper.submission_id}><span>{String(index + 1).padStart(2, "0")}</span><div><strong>{paper.title}</strong><small>{paper.authors}</small></div><LikeButton paperID={paper.submission_id} initialLiked={liked.includes(paper.submission_id)} initialCount={paper.likes} /></li>)}</ol> : <p className="state-message">No reviewed papers have been published, so there is no ranking yet.</p>}<p className="dashboard-empty">Public publication requires separate moderation and author approval. The leaderboard lists published records only.</p></>;
}
