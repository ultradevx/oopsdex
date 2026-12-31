// The queue for teas whose owner isn't sure. Somebody changes the amount, an exchange takes its fee from
// it, or a tea comes without a name: no payment is forgotten, and none gets a name only from a guess.
//
// It keeps two small tables, next to those of the counter (counter.js):
//
//   - wishes: who asked for an amount. We need the name for some days, because the page can be closed when
//     the payment arrives. A name goes away after four days, or as soon as the owner says yes to it.
//   - teas: the payments, with what everybody can see on their network, and which message of Oopsie asks
//     about them. Without a name and without the address of the sender.
import { isShort, tail, whole } from "./amount.js";
import { coins, decimalsOf } from "./payments.js";

const HOUR = 60 * 60, DAY = 24 * HOUR; // seconds, like all times here
export const VALID = 3 * DAY; // so long, a ticket finds its payment
const KEEP = 4 * DAY; // for a name: one day more, because the website finds a payment a bit later
const KNOWN = 30 * DAY; // for a payment with an answer. An open one stays until it has one
const MOST = 5000; // names at the same time, so that nobody can fill the storage
const WAIT = 2000; // milliseconds
export const OPEN = 0, SHOWN = 1, DONE = 2; // SHOWN: the owner said yes, and the website doesn't have it yet

const now = () => Math.floor(Date.now() / 1000);

// queue asks the storage. If it doesn't answer, that is an error, and the caller decides what it means.
export async function queue(env, what, value = null) {
  if (!env.COUNTER) throw new Error("the settings don't have it");
  let timer;
  try {
    const late = new Promise((_, reject) => { timer = setTimeout(() => reject(new Error("no answer in time")), WAIT); });
    const ask = async () => {
      const storage = env.COUNTER.get(env.COUNTER.idFromName("queue"));
      const response = await storage.fetch("https://counter/queue", { method: "POST", body: JSON.stringify([what, value]) });
      if (!response.ok) throw new Error(`the queue said ${response.status}`);
      return response.json();
    };
    return await Promise.race([ask(), late]);
  } finally {
    clearTimeout(timer);
  }
}

// Queue is the storage. Only this worker can reach it, through the class Counter.
export class Queue {
  constructor(sql) {
    this.rows = (query, ...values) => sql.exec(query, ...values).toArray();
    this.rows("CREATE TABLE IF NOT EXISTS wishes (id TEXT PRIMARY KEY, name TEXT NOT NULL, coin TEXT NOT NULL, network TEXT NOT NULL, dollars TEXT NOT NULL, amount TEXT NOT NULL, code TEXT, sent TEXT, paid TEXT, time INTEGER NOT NULL) WITHOUT ROWID");
    this.rows("CREATE TABLE IF NOT EXISTS teas (id TEXT PRIMARY KEY, coin TEXT NOT NULL, network TEXT NOT NULL, units TEXT NOT NULL, code TEXT, time INTEGER NOT NULL, message TEXT NOT NULL, asked INTEGER NOT NULL, state INTEGER NOT NULL) WITHOUT ROWID");
    this.rows("CREATE TABLE IF NOT EXISTS notes (id TEXT PRIMARY KEY, message TEXT NOT NULL, text TEXT NOT NULL, time INTEGER NOT NULL) WITHOUT ROWID");
  }

  async fetch(request) {
    const [what, value] = await request.json();
    const act = { wish: this.wish, wishes: this.wishes, sent: this.sent, paid: this.paid, forget: this.forget, fresh: this.fresh, tea: this.tea, state: this.state, open: this.open, note: this.note }[what];
    this.rows("DELETE FROM wishes WHERE time < ?", now() - KEEP);
    return Response.json(act.call(this, value) ?? null);
  }

  wish({ id, name, coin, network, dollars, amount, code = null, time }) {
    const [{ count }] = this.rows("SELECT COUNT(*) AS count FROM wishes");
    if (count < MOST) this.rows("INSERT OR IGNORE INTO wishes VALUES (?, ?, ?, ?, ?, ?, ?, NULL, NULL, ?)", id, name, coin, network, dollars, amount, code, time);
  }

  wishes() { return this.rows("SELECT * FROM wishes ORDER BY time"); }

  // sent is what somebody typed under "I sent another amount".
  sent({ id, sent }) { this.rows("UPDATE wishes SET sent = ? WHERE id = ?", sent, id); }

  // paid says that this payment is surely the one of this wish, so no other one is.
  paid({ id, payment }) { this.rows("UPDATE wishes SET paid = ? WHERE id = ?", payment, id); }

  forget({ name, amount, time }) { this.rows("DELETE FROM wishes WHERE name = ? AND amount = ? AND time = ?", name, amount, time); }

  // fresh gets the payments that are on the website, and returns those that nobody was asked about.
  fresh(list) {
    this.rows("DELETE FROM teas WHERE state = ? AND time < ?", DONE, now() - KNOWN);
    const known = new Set(this.rows("SELECT id FROM teas").map((row) => row.id));
    for (const { id, name } of list) if (name) this.rows("UPDATE teas SET state = ? WHERE id = ?", DONE, id);
    return list.filter(({ id, name, time }) => !name && !known.has(id) && time > now() - KNOWN);
  }

  tea({ id, coin, network, units, code = null, time, message }) {
    this.rows("INSERT INTO teas VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?) ON CONFLICT (id) DO UPDATE SET message = excluded.message, state = excluded.state",
      id, coin, network, units, code, time, message, now(), OPEN);
  }

  state({ id, state }) { this.rows("UPDATE teas SET state = ? WHERE id = ?", state, id); }

  // open returns what isn't done, the oldest first.
  open() { return this.rows("SELECT * FROM teas WHERE state != ? ORDER BY time", DONE); }

  // note remembers the message with the list of the open teas. Without a value, it only returns it.
  note(value) {
    if (value) this.rows("INSERT OR REPLACE INTO notes VALUES ('list', ?, ?, ?)", value.message, value.text, value.time);
    return this.rows("SELECT message, text, time FROM notes WHERE id = 'list'")[0];
  }
}

const CLOCK = 30; // so far can the time of a payment be wrong
const BLOCK = 30 * 60; // and with Bitcoin
export const slack = (network) => (network === "bitcoin" ? BLOCK : CLOCK);

const stable = (coin) => coin === "usdt" || coin === "usdc";
const LIKELY = 6; // points
export const ENOUGH = 3;

// matches compares a payment with everybody who asked for an amount before it, and says why each one
// fits. worth is the payment in dollars, or 0 if we don't know the price. The best one comes first.
//
// { sure: true } means the exact amount, or our QR code. Then the others don't count. Without that, it's
// always a guess, and points only decide the order and whether somebody fits at all.
export function matches(payment, wishes, worth) {
  const came = BigInt(payment.units), decimals = decimalsOf(payment.network, payment.coin);
  const amount = coins(came, decimals, 9);
  const list = wishes.filter((wish) => (!wish.paid || wish.paid === payment.id)
    && wish.time <= payment.time + slack(payment.network) && payment.time - wish.time <= VALID);

  const sure = list.filter((wish) => (wish.code && wish.code === payment.code)
    || (wish.coin === payment.coin && wish.network === payment.network && whole(wish.amount, decimals) === came));
  if (sure.length > 0) return once(sure.map((wish) => ({ wish, sure: true, points: 9, why: [] })));

  const found = list.flatMap((wish) => {
    const [points, why] = amountPoints(wish, payment, came, decimals, amount, worth);
    if (points === 0) return [];
    const late = Math.max(0, payment.time - wish.time);
    const all = points + (late <= HOUR / 2 ? 2 : late <= 6 * HOUR ? 1 : 0);
    return all >= ENOUGH ? [{ wish, sure: false, points: all, why: [why, after(late)] }] : [];
  }).sort((a, b) => b.points - a.points || b.wish.time - a.wish.time);
  return once(found);
}

// One name is one answer, also if it asked twice. Discord doesn't take two buttons that are the same.
const once = (all) => all.filter(({ wish }, i) => all.findIndex((one) => one.wish.name === wish.name) === i);

export const likely = ({ points }) => points >= LIKELY;

function amountPoints(wish, { coin, network }, came, decimals, amount, worth) {
  const here = wish.coin === coin && wish.network === network;
  if (wish.sent === amount) return [here ? 7 : 6, "says that they sent exactly this"];
  // One USDT and one USDC are the same money, but one ETH and one SOL aren't.
  if (wish.coin === coin || (stable(wish.coin) && stable(coin))) {
    const asked = whole(wish.amount, decimals);
    const [theirs, ours] = [came, asked].map((units) => tail(units, decimals, coin));
    const less = coins(came < asked ? asked - came : came - asked, decimals, 9);
    if (came === asked) return [7, `exactly our amount, but ${wish.coin === coin ? "on another network" : "with another coin"}`];
    if (isShort(came, decimals, wish.amount, coin)) return [here ? 6 : 4, "our amount without its last digits"];
    // With Bitcoin, an amount has too few digits for that.
    if (coin !== "btc" && theirs !== null && theirs === ours && came < asked) return [here ? 6 : 5, `the same last digits, and exactly ${less} less, like after a fee`];
    // These last digits belong to somebody else.
    if (coin !== "btc" && theirs !== null && theirs !== ours) return here ? [1, "the same coin and network, but another amount"] : [0];
    if (came < asked && came * 2n >= asked) return [here ? 3 : 1, `${less} less than our amount, maybe a fee`];
    if (here) return [1, "the same coin and network, but another amount"];
  }
  const dollars = Number(wish.dollars);
  if (worth > 0 && Math.abs(worth - dollars) <= dollars * 0.05) return [3, `worth $${wish.dollars}, like the tea of this name`];
  return [0];
}

function after(late) {
  const [n, unit] = late < HOUR ? [Math.round(late / 60), "minute"] : late < 2 * DAY ? [Math.round(late / HOUR), "hour"] : [Math.round(late / DAY), "day"];
  return n === 0 ? "right after we gave the amount" : `${n} ${unit}${n === 1 ? "" : "s"} after we gave the amount`;
}
