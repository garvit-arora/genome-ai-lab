"use client";

import { useState } from "react";
import { useToast } from "../../toast";

export default function LikeButton({ paperID, initialLiked, initialCount }: { paperID: string; initialLiked: boolean; initialCount: number }) {
  const [liked, setLiked] = useState(initialLiked);
  const [count, setCount] = useState(initialCount);
  const [busy, setBusy] = useState(false);
  const toast = useToast();

  async function toggle() {
    setBusy(true);
    try {
      const response = await fetch("/api/likes", { method: liked ? "DELETE" : "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ paper_id: paperID }) });
      if (!response.ok) throw new Error();
      const data = await response.json();
      setLiked(data.liked);
      setCount(data.likes);
      toast(data.liked ? "Paper liked." : "Like removed.", "success");
    } catch { toast("Could not update like.", "error"); }
    finally { setBusy(false); }
  }

  return <span className="like-control"><button type="button" disabled={busy} aria-pressed={liked} onClick={toggle}>{liked ? "♥ Liked" : "♡ Like"}</button><span>{count} likes</span></span>;
}
