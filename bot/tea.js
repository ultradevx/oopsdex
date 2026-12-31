// The names on the thank-you list of our website. On the page donate/, somebody writes a name first, and
// gets an amount like 0.993172 USDT from here. Its last digits belong to this person only. So when a
// payment with exactly this amount arrives (payments.js), Oopsie knows whose it is, and asks the owner
// of our Discord server in a direct message. A click there starts the update of the website.
//
// Nothing about people is saved here. The page keeps a ticket with the name and the amount, which nobody can change,
// because it is signed. And the message to the owner holds the name and the payment, so Oopsie never
// asks twice for the same payment, and can see later whether the website really took the name.
import { amountFor, cents, isShort, tail, whole } from "./amount.js";
import { APP, SERVER, discord } from "./discord.js";
import { fits } from "./names.js";
import { coins, decimalsOf, payments } from "./payments.js";
import { say } from "./reply.js";
import { updateWebsite } from "./website.js";

const SITE = "https://oopsdex.ultradevx.dev";
const LARGEST = 2000; // bytes of a request
const HOUR = 60 * 60, DAY = 24 * HOUR; // seconds, like all times here
const VALID = 3 * DAY; // so long, a ticket finds its payment
const PATIENCE = 10 * 60; // so long, we only look for the exact amount
const CLOCK = 30; // so far can the time of a payment be wrong
const BLOCK = 30 * 60; // and with Bitcoin
const QUICK = 1200; // milliseconds, because Discord waits three seconds for an answer

// The same as in website/donate.go. A test there compares them.
const COINS = {
  btc: ["bitcoin"],
  eth: ["base", "arbitrum", "ethereum"],
  sol: ["solana"],
  usdt: ["solana", "tron", "bnb", "ethereum", "arbitrum", "polygon"],
  usdc: ["solana", "base", "bnb", "ethereum", "arbitrum", "polygon"],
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

// receive answers the page.
//
// /tea gets { name, coin, network, dollars } and answers 200 with { amount, ticket }.
//
// /tea/look gets { ticket }, and if somebody sent another amount also { sent }, like "5". It answers:
//
//	200  the payment is there, like { "amount": "0.993172", "coin": "usdt", "sure": true }, and the owner
//	     got the name. If the amount isn't exactly the one of the ticket, "sure" is false.
//	202  it isn't there yet
//	410  the ticket is too old
//
// Both can answer 400 for a wrong request, 403 for another website, 405, 429 if this person asks too
// often, and 503 if a source is busy. 502 means that Discord or our website doesn't answer.
export async function receive(request, env) {
  const answer = (status, body) => new Response(body && JSON.stringify(body), { status, headers: { ...CORS, ...(body && { "Content-Type": "application/json" }) } });
  if (request.method === "OPTIONS") return answer(204);
  if (request.method !== "POST") return answer(405);
  if (request.headers.get("Origin") !== SITE) return answer(403);
  const secret = env.DISCORD_BOT_TOKEN;
  if (!secret) return answer(503);
  // Only the settings of Cloudflare have this limit, so it is missing in the tests.
  if (env.TEA_LIMIT && !(await env.TEA_LIMIT.limit({ key: await sender(request, secret) })).success) return answer(429);
  let body;
  try {
    body = JSON.parse(await start(request));
  } catch {} // no JSON
  if (!body) return answer(400);

  if (new URL(request.url).pathname === "/tea") {
    const wish = wanted(body);
    if (!wish) return answer(400);
    const amount = await amountFor(wish, env);
    if (!amount) return answer(503);
    return answer(200, { amount, ticket: await sign({ ...wish, amount, time: seconds(Date.now()) }, secret) });
  }

  const ticket = await open(body.ticket, secret);
  if (!ticket) return answer(400);
  const sent = body.sent === undefined ? null : amountOf(body.sent, ticket);
  if (sent === undefined) return answer(400);
  if (seconds(Date.now()) - ticket.time > VALID) return answer(410);
  const { list, done } = await payments(ticket.coin, ticket.network, earliest(ticket), env);
  const after = list.filter((payment) => payment.time >= earliest(ticket));
  try {
    const found = after.length > 0 && await tell({ ...ticket, sent }, after, secret);
    if (found) return answer(200, { amount: exactly(found.payment), coin: ticket.coin, sure: found.sure });
    return answer(done ? 202 : 503);
  } catch (error) {
    // 403 means that the owner doesn't take messages from Oopsie. The name isn't in this error.
    console.error("A name didn't reach the owner:", error.message);
    return answer(502);
  }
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

function wanted({ coin, network, dollars, ...rest }) {
  const name = typeof rest.name === "string" ? rest.name.trim() : "";
  const known = typeof coin === "string" && Object.hasOwn(COINS, coin) && COINS[coin].includes(network);
  return known && cents(dollars) && fits(name) ? { name, coin, network, dollars } : null;
}

// amountOf reads what somebody says that they sent, in the same form as exactly(), or returns undefined.
function amountOf(sent, { coin, network }) {
  if (typeof sent !== "string" || !/^\d{1,9}(\.\d{1,9})?$/.test(sent)) return undefined;
  const decimals = decimalsOf(network, coin);
  const [before, part = ""] = sent.split(".");
  const units = part.replace(/0+$/, "").length <= decimals ? BigInt(before + part.slice(0, decimals).padEnd(decimals, "0")) : 0n;
  return units > 0n ? coins(units, decimals) : undefined;
}

// The token of the bot is the only secret that we need. The first word keeps the two uses apart.
const secretKey = (secret) => crypto.subtle.importKey("raw", encode(secret), { name: "HMAC", hash: "SHA-256" }, false, ["sign", "verify"]);
const encode = (text) => new TextEncoder().encode(text);
const base64 = (data) => btoa(String.fromCharCode(...new Uint8Array(data))).replaceAll("+", "-").replaceAll("/", "_").replaceAll("=", "");
const bytes = (text) => Uint8Array.from(atob(text.replaceAll("-", "+").replaceAll("_", "/")), (letter) => letter.charCodeAt(0));

// sender is a code for the IP address, so that not even the limit has the address itself.
const sender = async (request, secret) => base64(await crypto.subtle.sign("HMAC", await secretKey(secret), encode(`tea ${request.headers.get("CF-Connecting-IP")}`)));

// A ticket is what the page needs to ask for its payment. Everybody can read it, and nobody can change it.
async function sign(ticket, secret) {
  const text = base64(encode(JSON.stringify(ticket)));
  return `${text}.${base64(await crypto.subtle.sign("HMAC", await secretKey(secret), encode(`ticket ${text}`)))}`;
}

async function open(ticket, secret) {
  const [, text, code] = /^([\w-]+)\.([\w-]{43})$/.exec(typeof ticket === "string" ? ticket : "") ?? [];
  if (!text || !(await crypto.subtle.verify("HMAC", await secretKey(secret), bytes(code), encode(`ticket ${text}`)))) return null;
  return JSON.parse(new TextDecoder().decode(bytes(text)));
}

const earliest = (ticket) => ticket.time - (ticket.coin === "btc" ? BLOCK : CLOCK);

// compare says how a payment fits to a ticket: "exact", "said" if it's what the person says, "maybe", or
// not at all. An exchange can take its fee from the amount, and some people don't type the last digits.
function compare(payment, ticket, now) {
  const { coin, network, amount } = ticket;
  const decimals = decimalsOf(network, coin);
  const [came, asked] = [BigInt(payment.units), whole(amount, decimals)];
  if (came === asked) return "exact";
  // An amount with other last digits is the ticket of somebody else. With Bitcoin, every amount could be one.
  const [theirs, ours] = [came, asked].map((units) => tail(units, decimals, coin));
  if (coin !== "btc" && theirs && theirs !== ours) return "";
  if (exactly(payment) === ticket.sent) return "said";
  if (isShort(came, decimals, amount, coin)) return "maybe";
  return now - ticket.time >= PATIENCE && came * 2n >= asked && came <= asked * 2n ? "maybe" : "";
}

// exactly cuts what comes after 9 decimals. Only an exchange sends such an amount.
const exactly = (payment) => coins(BigInt(payment.units), decimalsOf(payment.network, payment.coin), 9);

// The rules for a name leave only one sign that means something to Discord. The invisible ones keep a
// name from right to left in its place.
const bold = (name) => `**\u2068${name.replaceAll("_", "\\_")}\u2069**`;
const unit = (coin) => coin.toUpperCase();

// Every message starts with something about the name. Then come these facts, which stay the same.
const facts = (payment, ticket) => `-# ${exactly(payment)} ${unit(payment.coin)} on ${NETWORKS[payment.network]}, <t:${payment.time}:f>\n` +
  `-# Payment \`${payment.id}\`\n-# ${asked(ticket)}`;

// This and the name say which ticket it was, when the page asks once more.
const asked = (ticket) => `We asked for ${ticket.amount} ${unit(ticket.coin)} <t:${ticket.time}:f>`;

// marked reads a message again. The name is in its buttons, after "tea-show:", "tea-no:" or "tea-wait:".
function marked({ content, components }) {
  const [, action, name] = /^tea-(\w+):(.*)$/.exec(buttons(components)[0]?.custom_id) ?? [];
  const [, rest, payment] = /\n(-# [^\n]+\n-# Payment `(\w+)`\n-# [^\n]+)$/.exec(content) ?? [];
  return name && payment ? { action, name, facts: rest, payment } : null;
}

const buttons = (components) => (components ?? []).flatMap((row) => row.components ?? []);

const message = (content, ...row) => ({
  content,
  components: row.length > 0 ? [{ type: 1, components: row }] : [],
  allowed_mentions: { parse: [] },
});

const question = (text, name) => message(text,
  { type: 2, style: 3, label: "Show", custom_id: `tea-show:${name}` },
  { type: 2, style: 2, label: "No", custom_id: `tea-no:${name}` },
);

const MAYBE = "🤔", NOT_THEIRS = "❌ This isn't the tea of";

function questionFor(payment, ticket, fit) {
  const [came, wish] = [exactly(payment), ticket.amount].map((amount) => `${amount} ${unit(ticket.coin)}`);
  const name = bold(ticket.name);
  const text = {
    exact: `🍵 ${name} sent ${came} on ${NETWORKS[ticket.network]}, exactly the amount we gave this name.`,
    said: `${MAYBE} ${name} says that they sent ${came}. We asked for ${wish}, and ${came} came.`,
    maybe: `${MAYBE} This is maybe the tea of ${name}. We asked for ${wish}, and ${came} came.`,
  }[fit];
  return question(`${text}\n${facts(payment, ticket)}`, ticket.name);
}

const ownerId = async (token, options) => (await discord(token, "GET", `/guilds/${SERVER}`, null, options)).owner_id;

// inbox is the newest messages from Oopsie to the owner.
async function inbox(token) {
  const { id } = await discord(token, "POST", "/users/@me/channels", { recipient_id: await ownerId(token) });
  const path = `/channels/${id}/messages`;
  return { path, messages: (await discord(token, "GET", `${path}?limit=100`)).filter((m) => m.author.id === APP) };
}

// tell asks the owner about the payment of this ticket, and returns it. Without one, it returns nothing.
async function tell(ticket, list, token) {
  const now = seconds(Date.now());
  const fitting = list.map((payment) => ({ payment, fit: compare(payment, ticket, now) })).filter(({ fit }) => fit);
  if (fitting.length === 0) return null;
  const [named, { path, messages }] = await Promise.all([gifts(), inbox(token)]);
  const about = (payment) => messages.find((m) => m.content.includes(`\`${payment.id}\``)); // the newest one
  const ours = (m) => m?.content.includes(bold(ticket.name)) && m.content.endsWith(asked(ticket));
  const free = ({ payment }) => !named.some((gift) => gift.id === payment.id && gift.name);
  const ask = async ({ payment, fit }, nonce = payment.id.slice(0, 25)) => {
    // If two people ask at the same moment, Discord writes only one message for this payment, and gives
    // both of them that one.
    const sent = await discord(token, "POST", path, { ...questionFor(payment, ticket, fit), nonce, enforce_nonce: true });
    return ours(sent) ? { payment, sure: fit === "exact" } : null;
  };

  for (const one of fitting.filter(({ fit }) => fit === "exact")) {
    const { payment } = one, old = about(payment);
    if (ours(old)) return { payment, sure: true }; // the page didn't get our answer, and asks again
    if (!free(one)) continue;
    if (!old) return ask(one);
    // Only a guess stands in the way: it was somebody else.
    if (old.content.startsWith(MAYBE) && marked(old)?.action === "show") {
      await discord(token, "PATCH", `${path}/${old.id}`, questionFor(payment, ticket, "exact"));
      return { payment, sure: true };
    }
    if (old.content.startsWith(NOT_THEIRS)) return ask(one, `${payment.id.slice(0, 24)}!`); // a new message, because nobody sees a change
  }
  // Without the exact amount, each ticket gets only one question, even if the page says another amount later.
  const before = list.find((payment) => ours(about(payment)));
  if (before) return { payment: before, sure: false };
  // What the person says is the most likely, and then the closest one.
  const wish = whole(ticket.amount, decimalsOf(ticket.network, ticket.coin));
  const far = ({ payment, fit }) => { const n = BigInt(payment.units) - wish; return fit === "said" ? -1n : n < 0n ? -n : n; };
  const [guess] = fitting.filter((one) => one.fit !== "exact" && free(one) && !about(one.payment)).sort((a, b) => (far(a) < far(b) ? -1 : 1));
  return guess ? ask(guess) : null;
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
  if (data.custom_id.startsWith("tea-no:")) {
    return change(`${old.content.startsWith(MAYBE) ? `${NOT_THEIRS} ${bold(tea.name)}.` : `❌ ${bold(tea.name)} doesn't get on the list.`}\n${tea.facts}`);
  }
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
      await edit(question(`⚠️ The website didn't take the name ${bold(name)} for a day. Look at its newest run on GitHub, and try it again.\n${about}`, name));
    } else {
      again.push({ payment, name });
    }
  }
  return again;
}
