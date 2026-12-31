// The names on the thank-you list of our website. Somebody who bought a tea types a name on the
// page donate/, which sends it to /tea. First, Oopsie looks for the payment itself (payments.js), so
// nobody can write to the owner of our Discord server without one. When it is there, Oopsie asks the
// owner in a direct message, and a click there starts the update of the website with this name.
//
// Nothing is saved here: the message itself holds the name and the payment. So Oopsie never asks
// twice for the same payment, and can see later whether the website really took the name.
import { APP, SERVER, discord } from "./discord.js";
import { fits } from "./names.js";
import { payments } from "./payments.js";
import { say } from "./reply.js";
import { updateWebsite } from "./website.js";

const SITE = "https://oopsdex.ultradevx.dev";
const LARGEST = 1000; // bytes of a request
const HOUR = 60 * 60, DAY = 24 * HOUR; // seconds, like all times here
const OLDEST = 31 * DAY; // the page forgets after 30 days
const NEWEST = 3 * DAY; // an older payment gets no name any more
const CLOCK = 5 * 60; // so wrong can the clock of somebody be
const BLOCK = 2 * HOUR; // and so wrong the time of a payment with Bitcoin
const QUICK = 1200; // milliseconds, because Discord waits three seconds for an answer

// The same as in website/donate.go. A test there compares them.
const COINS = {
  btc: ["bitcoin"],
  eth: ["ethereum", "base", "arbitrum"],
  sol: ["solana"],
  usdt: ["tron", "ethereum", "bnb", "solana", "arbitrum", "polygon"],
  usdc: ["solana", "ethereum", "base", "arbitrum", "polygon", "bnb"],
};
const NETWORKS = {
  bitcoin: "Bitcoin", ethereum: "Ethereum", bnb: "BNB Chain", solana: "Solana",
  base: "Base", arbitrum: "Arbitrum", polygon: "Polygon", tron: "Tron",
};

// Only our own website may send names. Other programs can pretend to be it, but no other website.
const CORS = {
  "Access-Control-Allow-Origin": SITE,
  "Access-Control-Allow-Methods": "POST",
  "Access-Control-Allow-Headers": "Content-Type",
  "Access-Control-Max-Age": "86400",
};

const seconds = (time) => Math.floor(new Date(time).getTime() / 1000);

// receive answers a request to /tea:
//
//	200  the payment is there, like { "amount": "9", "coin": "usdt" }, and the owner got the name
//	202  it isn't there yet
//	429  this person asks too often
//	502  Discord or our website doesn't answer
//	503  the source of the payments is busy
//
// The page asks again after a while. The others mean that it doesn't have to: 400, 403 and 405.
export async function receive(request, env) {
  const answer = (status, body) => new Response(body && JSON.stringify(body), { status, headers: { ...CORS, ...(body && { "Content-Type": "application/json" }) } });
  if (request.method === "OPTIONS") return answer(204);
  if (request.method !== "POST") return answer(405);
  if (request.headers.get("Origin") !== SITE) return answer(403);
  if (!env.DISCORD_BOT_TOKEN) return answer(503);
  // Only the settings of Cloudflare have this limit, so it is missing in the tests.
  if (env.TEA_LIMIT && !(await env.TEA_LIMIT.limit({ key: await sender(request, env.DISCORD_BOT_TOKEN) })).success) return answer(429);
  const text = await start(request);
  const now = seconds(Date.now());
  const tea = text && read(text, now);
  if (!tea) return answer(400);

  const { list, done } = await payments(tea.coin, tea.network, earliest(tea, now), env);
  const fitting = list.filter((payment) => matches(payment, tea, now));
  try {
    const payment = fitting.length > 0 && await tell(tea, fitting, env.DISCORD_BOT_TOKEN);
    if (payment) return answer(200, { amount: payment.amount, coin: payment.coin });
    return answer(done ? 202 : 503);
  } catch (error) {
    // 403 means that the owner doesn't take messages from Oopsie. The name isn't in this error.
    console.error("A name didn't reach the owner:", error.message);
    return answer(502);
  }
}

// earliest is the time of the oldest payment that this request can mean.
const earliest = (tea, now) => Math.max(tea.since - (tea.coin === "btc" ? BLOCK : CLOCK), now - NEWEST);

// matches says whether a payment can be the one of this request. Only this function decides that.
const matches = (payment, tea, now) => payment.coin === tea.coin && payment.network === tea.network && payment.time >= earliest(tea, now);

// sender is a code for the IP address, so that not even the limit has the address itself.
async function sender(request, secret) {
  const data = (text) => new TextEncoder().encode(text);
  const key = await crypto.subtle.importKey("raw", data(secret), { name: "HMAC", hash: "SHA-256" }, false, ["sign"]);
  const code = await crypto.subtle.sign("HMAC", key, data(`tea ${request.headers.get("CF-Connecting-IP")}`));
  return Array.from(new Uint8Array(code), (byte) => byte.toString(16).padStart(2, "0")).join("");
}

// start reads a small request, and stops when it gets too large.
async function start(request) {
  let text = "", size = 0;
  const decoder = new TextDecoder();
  for await (const part of request.body ?? []) {
    size += part.length;
    if (size > LARGEST) return null;
    text += decoder.decode(part, { stream: true });
  }
  return text;
}

function read(text, now) {
  let tea;
  try {
    tea = JSON.parse(text);
  } catch {
    return null;
  }
  const { coin, network, since } = tea ?? {};
  const name = typeof tea?.name === "string" ? tea.name.trim() : "";
  const known = typeof coin === "string" && Object.hasOwn(COINS, coin) && COINS[coin].includes(network);
  const sensible = Number.isInteger(since) && since > now - OLDEST && since < now + CLOCK;
  return known && sensible && fits(name) ? { coin, network, since, name } : null;
}

// The rules for a name leave only one sign that means something to Discord. The invisible ones keep a
// name from right to left in its place.
const bold = (name) => `**\u2068${name.replaceAll("_", "\\_")}\u2069**`;
const much = ({ amount, coin, network }) => `${amount} ${coin.toUpperCase()} on ${NETWORKS[network]}`;

// Every message is one line about the name, and then these facts, which stay the same. They also say
// what the page asked for, so that Oopsie knows the same request when it comes once more.
const facts = (payment, { since }, more) => `${much(payment)}, <t:${payment.time}:f>\n` +
  `-# Payment \`${payment.id}\`\n-# The page looked for one after <t:${since}:f>.${more > 0 ? ` ${more} more would fit, and this is the first one.` : ""}`;

// marked reads a message again. The name is in its buttons, after "tea-show:", "tea-no:" or "tea-wait:".
function marked({ content, components }) {
  const [, action, name] = /^tea-(\w+):(.*)$/.exec(buttons(components)[0]?.custom_id) ?? [];
  const [, rest, payment] = /\n([^\n]+\n-# Payment `(\w+)`\n[^\n]+)/.exec(content) ?? [];
  return name && payment ? { action, name, facts: rest, payment } : null;
}

const buttons = (components) => (components ?? []).flatMap((row) => row.components ?? []);

const message = (content, ...row) => ({
  content,
  components: row.length > 0 ? [{ type: 1, components: row }] : [],
  allowed_mentions: { parse: [] },
});

const question = (name, about, before = "") => message(
  `${before}🍵 ${bold(name)} wants to be on the thank-you list.\n${about}\n` +
    "-# The payment is real. But nobody can check that this is the person who sent it.",
  { type: 2, style: 3, label: "Show", custom_id: `tea-show:${name}` },
  { type: 2, style: 2, label: "No", custom_id: `tea-no:${name}` },
);

const ownerId = async (token, options) => (await discord(token, "GET", `/guilds/${SERVER}`, null, options)).owner_id;

// inbox is the newest messages from Oopsie to the owner.
async function inbox(token) {
  const { id } = await discord(token, "POST", "/users/@me/channels", { recipient_id: await ownerId(token) });
  const path = `/channels/${id}/messages`;
  return { path, messages: (await discord(token, "GET", `${path}?limit=100`)).filter((m) => m.author.id === APP) };
}

// tell asks the owner about the first payment that has no name yet, and returns it. Without one, it
// returns nothing.
async function tell(tea, fitting, token) {
  const [list, { path, messages }] = await Promise.all([gifts(), inbox(token)]);
  const about = (payment) => messages.find((m) => m.content.includes(`\`${payment.id}\``));
  const same = (m) => m.content.includes(bold(tea.name)) && m.content.includes(`<t:${tea.since}:f>`);
  // The page didn't get our answer, and asks again.
  const before = fitting.find((payment) => about(payment) && same(about(payment)));
  if (before) return before;

  const free = fitting.filter((payment) => !about(payment) && !list.some((gift) => gift.id === payment.id && gift.name));
  const [payment] = free;
  if (!payment) return null;
  // If two people ask at the same moment, Discord writes only one message for this payment, and
  // gives both of them that one.
  const sent = await discord(token, "POST", path, {
    ...question(tea.name, facts(payment, tea, free.length - 1)), nonce: payment.id.slice(0, 25), enforce_nonce: true,
  });
  return same(sent) ? payment : null;
}

// gifts reads the payments that are on the website, with their names.
async function gifts() {
  const response = await fetch(`${SITE}/gifts.json`, { signal: AbortSignal.timeout(10_000) });
  if (response.status === 404) return []; // before the first one
  if (!response.ok) throw new Error(`The website said ${response.status}`);
  return (await response.json()).gifts;
}

// decide answers a click of the owner.
export async function decide({ data, user, member, message: old }, token, key) {
  if (!token || !key) return say("This doesn't work at the moment: `DISCORD_BOT_TOKEN` or `WEBSITE_KEY` is missing.");
  let owner;
  try {
    owner = await ownerId(token, { wait: QUICK });
  } catch (error) {
    if (!error.status && error.name !== "TimeoutError") throw error;
    return say("Discord didn't answer. Please try it again.");
  }
  if ((user ?? member?.user)?.id !== owner) return say("Only the owner of the server can do this.");
  const tea = marked(old);
  if (!tea) return say("I can't read this message any more.");
  const change = (...parts) => ({ type: 7, data: message(...parts) });
  if (data.custom_id.startsWith("tea-no:")) return change(`❌ ${bold(tea.name)} doesn't get on the list.\n${tea.facts}`);
  try {
    await updateWebsite(key, { payment: tea.payment, name: tea.name }, QUICK);
  } catch (error) {
    console.error("Failed to start the website:", error.message);
    return say("GitHub didn't start the update. Please try it again. If it stays like this, `WEBSITE_KEY` is too old.");
  }
  return change(`⏳ The list will show ${bold(tea.name)}. That takes some minutes.\n${tea.facts}`,
    { type: 2, style: 3, label: "Show", custom_id: `tea-wait:${tea.name}`, disabled: true });
}

// lost looks whether the website has the names that the owner said yes to. GitHub drops an update
// that waits when a newer one comes, and an update can fail too. It returns what has to start again.
export async function lost(token) {
  const { path, messages } = await inbox(token);
  const waiting = messages.map((old) => ({ old, ...marked(old) })).filter((one) => one.action === "wait").reverse(); // the oldest first
  if (waiting.length === 0) return [];
  const list = await gifts();
  const again = [];
  for (const { old, payment, name, facts: about } of waiting) {
    const edit = (body) => discord(token, "PATCH", `${path}/${old.id}`, body);
    if (list.some((gift) => gift.id === payment && gift.name === name)) {
      await edit(message(`✅ The list shows ${bold(name)} now.\n${about}`));
    } else if (seconds(Date.now()) - seconds(old.edited_timestamp ?? old.timestamp) > DAY) {
      await edit(question(name, about, "⚠️ The website didn't take this name for a day. Look at its newest run on GitHub, and try it again.\n"));
    } else {
      again.push({ payment, name });
    }
  }
  return again;
}
