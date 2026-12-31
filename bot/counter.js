// Counts the endings of the amounts for a tea (amount.js), so that the same amount only comes again
// after all the others. It's a Durable Object: Cloudflare runs only one of it for each coin, and that one
// answers all people one after the other. Here, it saves nothing about them, only one number for each
// amount. The one with the name "queue" keeps the queue for teas instead (queue.js).
import { Queue } from "./queue.js";

const WAIT = 2000; // milliseconds
const DAY = 24 * 60 * 60 * 1000;
const KEEP = 7; // days without a new one, then the next start is random again. A ticket is valid for less.

// ending returns a number from 0 to below count, for amounts of this coin that begin with base. Without
// the counter it's a random one, because a tea must never fail because of that. It isn't a secret: the
// ticket is what nobody can guess (tea.js).
export async function ending(coin, base, count, env) {
  const start = Math.floor(Math.random() * count);
  let timer;
  try {
    if (!env.COUNTER) throw new Error("the settings don't have it");
    const late = new Promise((_, reject) => { timer = setTimeout(() => reject(new Error("no answer in time")), WAIT); });
    const next = async () => {
      const counter = env.COUNTER.get(env.COUNTER.idFromName(coin));
      const response = await counter.fetch(`https://counter/?${new URLSearchParams({ base, count, start })}`);
      const text = await response.text();
      if (!response.ok || !/^\d{1,9}$/.test(text) || Number(text) >= count) throw new Error("a strange answer");
      return Number(text);
    };
    return await Promise.race([next(), late]);
  } catch (error) {
    console.error(`No counter for ${coin}, so the amount is random:`, error.message);
    return start;
  } finally {
    clearTimeout(timer);
  }
}

// Only this worker can reach it. Its name is in wrangler.toml too.
export class Counter {
  constructor({ storage }) {
    this.sql = storage.sql;
    this.sql.exec("CREATE TABLE IF NOT EXISTS endings (base TEXT PRIMARY KEY, last INTEGER NOT NULL, day INTEGER NOT NULL) WITHOUT ROWID");
  }

  async fetch(request) {
    // A class of its own would need another entry in [[migrations]], and then nobody can go back to an older
    // version of this worker.
    if (request.method === "POST") return (this.queue ??= new Queue(this.sql)).fetch(request);
    const { searchParams } = new URL(request.url);
    const [count, start] = [Number(searchParams.get("count")), Number(searchParams.get("start"))];
    const today = Math.floor(Date.now() / DAY);
    if (this.cleaned !== today) {
      this.sql.exec("DELETE FROM endings WHERE day < ?", today - KEEP);
      this.cleaned = today;
    }
    const [{ last }] = this.sql.exec(
      "INSERT INTO endings VALUES (?, ?, ?) ON CONFLICT (base) DO UPDATE SET last = (last + 1) % ?, day = excluded.day RETURNING last",
      searchParams.get("base"), start, today, count,
    ).toArray();
    return new Response(String(last));
  }
}
