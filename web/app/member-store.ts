import "server-only";
import { GridFSBucket, ObjectId } from "mongodb";
import { database } from "./chat-store";

export const policyVersion = "2026-12-04";
export type Profile = { owner_id: string; name: string; college?: string; field?: string; website?: string; bio?: string; resume_file_id?: string; updated_at: Date };
export type Submission = { owner_id: string; submission_id: string; title: string; abstract: string; authors: string; file_id: string; sha256: string; status: "under_review" | "published" | "rejected"; consent_publication: boolean; created_at: Date; published_at?: Date; likes: number };
export type Claim = { owner_id: string; claim_id: string; paper_id: string; email: string; phone?: string; evidence: string; status: "received" | "reviewing" | "resolved"; created_at: Date };

export async function recordConsent(owner: string) {
  const db = await database();
  await db.collection("user_consents").createIndex({ owner_id: 1, policy_version: 1 }, { unique: true });
  await db.collection("user_consents").updateOne({ owner_id: owner, policy_version: policyVersion }, { $setOnInsert: { owner_id: owner, policy_version: policyVersion, accepted_at: new Date() } }, { upsert: true });
}

export async function hasConsent(owner: string) {
  const db = await database();
  return !!await db.collection("user_consents").findOne({ owner_id: owner, policy_version: policyVersion }, { projection: { _id: 1 } });
}

export async function getProfile(owner: string) {
  const db = await database();
  return db.collection<Profile>("user_profiles").findOne({ owner_id: owner }, { projection: { _id: 0, owner_id: 0, resume_file_id: 0 } });
}

export async function saveProfile(owner: string, fields: Pick<Profile, "name" | "college" | "field" | "website" | "bio">) {
  const db = await database();
  await db.collection<Profile>("user_profiles").createIndex({ owner_id: 1 }, { unique: true });
  await db.collection<Profile>("user_profiles").updateOne({ owner_id: owner }, { $set: { ...fields, owner_id: owner, updated_at: new Date() } }, { upsert: true });
}

export async function listSubmissions(owner: string) {
  const db = await database();
  return db.collection<Submission>("paper_submissions").find({ owner_id: owner }, { projection: { _id: 0, file_id: 0 } }).sort({ created_at: -1 }).limit(50).toArray();
}

export async function publishedPapers(limit = 50) {
  const db = await database();
  return db.collection<Submission>("paper_submissions").find({ status: "published" }, { projection: { _id: 0, file_id: 0, owner_id: 0, sha256: 0 } }).sort({ likes: -1, published_at: -1 }).limit(limit).toArray();
}

export async function likedPaperIDs(owner: string, paperIDs: string[]) {
  if (!paperIDs.length) return [];
  const db = await database();
  return (await db.collection<{ owner_id: string; paper_id: string }>("paper_likes").find({ owner_id: owner, paper_id: { $in: paperIDs.slice(0, 100) } }, { projection: { _id: 0, paper_id: 1 } }).toArray()).map(row => row.paper_id);
}

export async function savePDF(owner: string, bytes: Buffer, kind: "paper" | "resume") {
  const db = await database();
  const budgets = db.collection<{ _id: string; used: number }>("member_upload_budget");
  const global = "global", scoped = `owner:${owner}`;
  await budgets.updateOne({ _id: global }, { $setOnInsert: { used: 0 } }, { upsert: true });
  await budgets.updateOne({ _id: scoped }, { $setOnInsert: { used: 0 } }, { upsert: true });
  const reservedGlobal = await budgets.updateOne({ _id: global, used: { $lte: 32_000_000 - bytes.length } }, { $inc: { used: bytes.length } });
  if (!reservedGlobal.modifiedCount) throw new Error("global upload limit reached");
  const reservedOwner = await budgets.updateOne({ _id: scoped, used: { $lte: 10_000_000 - bytes.length } }, { $inc: { used: bytes.length } });
  if (!reservedOwner.modifiedCount) { await budgets.updateOne({ _id: global }, { $inc: { used: -bytes.length } }); throw new Error("owner upload limit reached"); }
  const bucket = new GridFSBucket(db, { bucketName: "member_files", chunkSizeBytes: 255 * 1024 });
  try {
    const stream = bucket.openUploadStream(`${kind}.pdf`, { metadata: { owner_id: owner, kind, uploaded_at: new Date() } });
    await new Promise<void>((resolve, reject) => { stream.on("error", reject); stream.on("finish", resolve); stream.end(bytes); });
    return stream.id.toString();
  } catch (error) {
    await Promise.all([budgets.updateOne({ _id: global }, { $inc: { used: -bytes.length } }), budgets.updateOne({ _id: scoped }, { $inc: { used: -bytes.length } })]);
    throw error;
  }
}

export async function deletePDF(owner: string, fileID: string) {
  const db = await database();
  const id = new ObjectId(fileID);
  const file = await db.collection<{ _id: ObjectId; length: number; metadata?: { owner_id?: string } }>("member_files.files").findOne({ _id: id, "metadata.owner_id": owner });
  if (!file) return;
  await new GridFSBucket(db, { bucketName: "member_files" }).delete(id);
  const budgets = db.collection<{ _id: string; used: number }>("member_upload_budget");
  await Promise.all([budgets.updateOne({ _id: "global" }, { $inc: { used: -file.length } }), budgets.updateOne({ _id: `owner:${owner}` }, { $inc: { used: -file.length } })]);
}

export async function replaceResume(owner: string, bytes: Buffer) {
  const db = await database();
  const profiles = db.collection<Profile>("user_profiles");
  const previous = await profiles.findOne({ owner_id: owner });
  if (!previous?.name) throw new Error("profile name required");
  const fileID = await savePDF(owner, bytes, "resume");
  try { await profiles.updateOne({ owner_id: owner }, { $set: { resume_file_id: fileID, updated_at: new Date() } }); }
  catch (error) { await deletePDF(owner, fileID); throw error; }
  if (previous.resume_file_id) await deletePDF(owner, previous.resume_file_id);
}

export async function removeResume(owner: string) {
  const db = await database();
  const profiles = db.collection<Profile>("user_profiles");
  const previous = await profiles.findOne({ owner_id: owner });
  if (!previous?.resume_file_id) return;
  await profiles.updateOne({ owner_id: owner }, { $unset: { resume_file_id: "" }, $set: { updated_at: new Date() } });
  await deletePDF(owner, previous.resume_file_id);
}

export async function hasResume(owner: string) {
  const db = await database();
  return !!(await db.collection<Profile>("user_profiles").findOne({ owner_id: owner }, { projection: { resume_file_id: 1 } }))?.resume_file_id;
}
