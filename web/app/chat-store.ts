import "server-only";
import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import { MongoClient, type Collection, type Db } from "mongodb";

export type StoredAnswer = {
  request_id: string; answer: string; mode?: string;
  sources: { id: string; title: string; url: string; kind: string; reader_url?: string }[];
  citations?: { number: number; page: number; section: string; text: string; span_id: string }[];
  paper?: { title: string; reader_url?: string; source_url?: string; indexed: boolean };
};
type Chat = { owner_id: string; conversation_id: string; title: string; created_at: Date; updated_at: Date };
type Turn = { owner_id: string; conversation_id: string; request_id: string; question: string; paper_title?: string; paper_id?: string; answer: StoredAnswer; created_at: Date };

function localSetting(name: string): string {
  if (process.env[name]) return process.env[name]!;
  try {
    const line = readFileSync(resolve(process.cwd(), "..", ".env"), "utf8").split(/\r?\n/).find(row => row.startsWith(`${name}=`));
    const value = line?.slice(name.length + 1).trim() || "";
    return value.replace(/^(["'])(.*)\1$/, "$2");
  } catch { return ""; }
}

let databasePromise: Promise<Db> | undefined;
export async function database(): Promise<Db> {
  if (!databasePromise) databasePromise = (async () => {
    const uri = localSetting("MONGODB_URI");
    const name = localSetting("MONGODB_DATABASE");
    if (!/^mongodb(\+srv)?:\/\//.test(uri) || uri.includes("<") || !/^[A-Za-z0-9_-]{1,64}$/.test(name)) throw new Error("chat storage is not configured");
    const client = new MongoClient(uri, { serverSelectionTimeoutMS: 5000, maxPoolSize: 8, retryWrites: true });
    await client.connect();
    const db = client.db(name);
    await Promise.all([
      db.collection<Chat>("chat_conversations").createIndex({ owner_id: 1, conversation_id: 1 }, { unique: true }),
      db.collection<Chat>("chat_conversations").createIndex({ owner_id: 1, updated_at: -1 }),
      db.collection<Turn>("chat_turns").createIndex({ owner_id: 1, conversation_id: 1, request_id: 1 }, { unique: true }),
      db.collection<Turn>("chat_turns").createIndex({ owner_id: 1, conversation_id: 1, created_at: 1 }),
    ]);
    return db;
  })().catch(error => { databasePromise = undefined; throw error; });
  return databasePromise;
}

async function collections(): Promise<{ chats: Collection<Chat>; turns: Collection<Turn> }> {
  const db = await database();
  return { chats: db.collection<Chat>("chat_conversations"), turns: db.collection<Turn>("chat_turns") };
}

export async function saveTurn(owner: string, conversationID: string, requestID: string, question: string, paperTitle: string | undefined, answer: StoredAnswer, paperID?: string) {
  const { chats, turns } = await collections();
  const now = new Date();
  await chats.updateOne({ owner_id: owner, conversation_id: conversationID }, {
    $setOnInsert: { owner_id: owner, conversation_id: conversationID, created_at: now, title: question.slice(0, 80) },
    $set: { updated_at: now },
  }, { upsert: true });
  await turns.updateOne({ owner_id: owner, conversation_id: conversationID, request_id: requestID }, {
    $setOnInsert: { owner_id: owner, conversation_id: conversationID, request_id: requestID, question, ...(paperTitle ? { paper_title: paperTitle } : {}), ...(paperID ? { paper_id: paperID } : {}), answer, created_at: now },
  }, { upsert: true });
  const stored = await turns.findOne({ owner_id: owner, conversation_id: conversationID, request_id: requestID }, { projection: { _id: 0, answer: 1 } });
  if (!stored) throw new Error("chat turn write was not visible");
  return stored.answer;
}

export async function listChats(owner: string) {
  const { chats } = await collections();
  return chats.find({ owner_id: owner }, { projection: { _id: 0, conversation_id: 1, title: 1, updated_at: 1 } }).sort({ updated_at: -1 }).limit(40).toArray();
}

export async function loadChat(owner: string, conversationID: string) {
  const { chats, turns } = await collections();
  const chat = await chats.findOne({ owner_id: owner, conversation_id: conversationID }, { projection: { _id: 0 } });
  if (!chat) return null;
  const entries = await turns.find({ owner_id: owner, conversation_id: conversationID }, { projection: { _id: 0, request_id: 1, question: 1, paper_title: 1, answer: 1, created_at: 1 } }).sort({ created_at: 1, request_id: 1 }).limit(100).toArray();
  return { conversation_id: conversationID, title: chat.title, turns: entries };
}

export async function clearChats(owner: string) {
  const db = await database();
  const session = db.client.startSession();
  try { await session.withTransaction(async () => {
    await db.collection<Turn>("chat_turns").deleteMany({ owner_id: owner }, { session });
    await db.collection<Chat>("chat_conversations").deleteMany({ owner_id: owner }, { session });
  }); } finally { await session.endSession(); }
}

// A bounded per-conversation FIFO context window. Mongo is the durable queue;
// the model receives only the newest completed general turns, in order.
export async function recentChatContext(owner: string, conversationID: string, paperID?: string) {
  const { turns } = await collections();
  const paperFilter = paperID ? { paper_id: paperID } : { paper_id: { $exists: false }, paper_title: { $exists: false } };
  const recent = await turns.find({ owner_id: owner, conversation_id: conversationID, ...paperFilter }, {
    projection: { _id: 0, question: 1, "answer.answer": 1, "answer.sources.id": 1 },
  }).sort({ created_at: -1, request_id: -1 }).limit(4).toArray();
  return recent.reverse().map(turn => ({ question: turn.question.slice(0, 500), answer: turn.answer.answer.slice(0, 900), paper_ids: (turn.answer.sources || []).map(source => source.id).filter(id => /^[0-9a-f-]{36}$/i.test(id)).slice(0, 5) }));
}
