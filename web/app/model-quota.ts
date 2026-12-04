import "server-only";
import { database } from "./chat-store";

const dailyGlobalLimit = 50;
const dailyOwnerLimit = 12;

/** Conservative Mongo-backed call-attempt admission. Reservations are never
 * refunded after a provider timeout or failure. The provider itself must also
 * reject paid models; this is an additional free-preview abuse bound. */
export async function reserveModelCall(owner: string): Promise<"allowed" | "limited" | "unavailable"> {
  if (!owner || owner.length > 170) return "unavailable";
  try {
    const db = await database();
    const now = new Date();
    const day = now.toISOString().slice(0, 10);
    const expires = new Date(now.getTime() + 3 * 24 * 60 * 60 * 1000);
    const quota = db.collection<{ _id: string; used: number; expires_at: Date }>("chat_model_quota");
    await quota.createIndex({ expires_at: 1 }, { expireAfterSeconds: 0 });
    for (const [key, limit] of [[`global:${day}`, dailyGlobalLimit], [`owner:${day}:${owner}`, dailyOwnerLimit]] as const) {
      try {
        const result = await quota.updateOne({ _id: key, used: { $lt: limit } },
          { $inc: { used: 1 }, $setOnInsert: { expires_at: expires } }, { upsert: true });
        if (!result.modifiedCount && !result.upsertedCount) return "limited";
      } catch (error) {
        if (typeof error === "object" && error !== null && "code" in error && error.code === 11000) return "limited";
        return "unavailable";
      }
    }
    return "allowed";
  } catch { return "unavailable"; }
}
