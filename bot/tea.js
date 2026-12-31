// The names on the thank-you list of our website. On the page donate/, somebody writes a name first, and
// gets an amount like 0.993172 USDT from here. Its last digits belong to this person only. So when a
// payment with exactly this amount arrives (payments.js), Oopsie knows whose it is, and asks the owner
// of our Discord server in a channel that only the owner sees. If that channel doesn't work, it is a direct
// message. A click there starts the update of the website, and thanks.js shows the name at once.
//
// Not every payment has the exact amount, and not everybody writes a name. So Oopsie also looks at all
// payments on the website, and asks about each one that has no name (sweep). It says who fits and why
// (queue.js), and only the owner decides. Until then, the payment stays open, and Oopsie reminds of it.
//
// The page keeps a ticket with the name and the amount, which nobody can change, because it is signed.
// The queue has the name for some days too. And the message to the owner holds the name and the payment,
// so Oopsie never asks twice for the same payment, can see later whether the website really took the
// name, and can still change it after a long time.
import { amountFor, cents, isShort, priceOf, tail, whole } from "./amount.js";
import { APP, SERVER, discord } from "./discord.js";
import { clean, fits } from "./names.js";
import { coins, decimalsOf, payments } from "./payments.js";
import { DONE, ENOUGH, OPEN, SHOWN, VALID, likely, matches, queue, slack } from "./queue.js";
import { say } from "./reply.js";
import { NETWORKS, bold, cors, exactly, gifts, OURS, seconds, short, thank, unit } from "./thanks.js";
import { updateWebsite } from "./website.js";

const NAMES = "1588328508806139986"; // the private channel "donation-names"
const LARGEST = 2000; // bytes of a request
const HOUR = 60 * 60, DAY = 24 * HOUR; // seconds, like all times here
const PATIENCE = 10 * 60; // so long, we only look for the exact amount
const QUICK = 1200; // milliseconds, because Discord waits three seconds for an answer

// The same as in website/donate.go. A test there compares them.
const COINS = {
  btc: ["bitcoin"],
  eth: ["base", "arbitrum", "ethereum"],
  sol: ["solana"],
  usdt: ["solana", "tron", "bnb", "ethereum", "arbitrum", "polygon"],
  usdc: ["solana", "base", "bnb", "ethereum", "arbitrum", "polygon"],
};

// receive answers the page.
//
// /tea gets { name, coin, network, dollars } and answers 200 with { amount, ticket }. With Solana, there is
// also a code for the QR code, see codeOf in internal/gifts/solana.go. If the amount is worth more than
// these dollars, because less can't be sent, it also has { least: true }.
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
  const headers = cors(request, "POST");
  const answer = (status, body) => new Response(body && JSON.stringify(body), { status, headers: { ...headers, ...(body && { "Content-Type": "application/json" }) } });
  if (request.method === "OPTIONS") return answer(204);
  if (request.method !== "POST") return answer(405);
  if (!OURS.includes(request.headers.get("Origin"))) return answer(403);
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
    const found = await amountFor(wish, env);
    if (!found) return answer(503);
    const { amount, least } = found;
    const time = seconds(Date.now());
    const ticket = await sign({ ...wish, amount, time }, secret);
    const code = await codeFor(ticket, wish, secret);
    await keep(env, "wish", { ...wish, amount, time, code, id: idOf(ticket) });
    return answer(200, { amount, least, ticket, code });
  }

  const ticket = await open(body.ticket, secret);
  if (!ticket) return answer(400);
  const sent = body.sent === undefined ? null : amountOf(body.sent);
  if (sent === undefined) return answer(400);
  if (seconds(Date.now()) - ticket.time > VALID) return answer(410);
  const { list, done } = await payments(ticket.coin, ticket.network, earliest(ticket), env);
  const after = list.filter((payment) => payment.time >= earliest(ticket));
  try {
    const id = idOf(body.ticket);
    if (sent) await keep(env, "sent", { id, sent });
    const found = after.length > 0 && await tell({ ...ticket, id, sent, code: await codeFor(body.ticket, ticket, secret) }, after, env);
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
function amountOf(sent) {
  if (typeof sent !== "string" || !/^\d{1,9}(\.\d{1,9})?$/.test(sent) || !/[1-9]/.test(sent)) return undefined;
  const [before, part = ""] = sent.split(".");
  return coins(BigInt(before + part.padEnd(9, "0")), 9);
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

const idOf = (ticket) => ticket.slice(-22); // the end of the signature

// codeFor makes 43 letters like an address of Solana, which only this ticket has.
const LETTERS = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz";
async function codeFor(ticket, { network }, secret) {
  if (network !== "solana") return undefined;
  const text = `code ${ticket.split(".")[0]}`;
  let n = new Uint8Array(await crypto.subtle.sign("HMAC", await secretKey(secret), encode(text))).reduce((all, byte) => all * 256n + BigInt(byte), 0n);
  let code = "tea";
  for (; code.length < 43; n /= 58n) code += LETTERS[Number(n % 58n)];
  return code;
}

// keep tells the queue something. The tea still works without that, only not every guess.
async function keep(env, what, value) {
  try {
    return await queue(env, what, value);
  } catch (error) {
    console.error(`The queue for teas doesn't work (${what}):`, error.message);
    return null;
  }
}

const earliest = (ticket) => ticket.time - slack(ticket.network);

// compare says how a payment fits to a ticket: "exact", "said" if it's what the person says, "maybe", or
// not at all. An exchange can take its fee from the amount, and some people don't type the last digits.
function compare(payment, ticket, now) {
  const { coin, network, amount } = ticket;
  const decimals = decimalsOf(network, coin);
  const [came, asked] = [BigInt(payment.units), whole(amount, decimals)];
  if (came === asked || (ticket.code && ticket.code === payment.code)) return "exact";
  // An amount with other last digits is the ticket of somebody else. With Bitcoin, every amount could be one.
  const [theirs, ours] = [came, asked].map((units) => tail(units, decimals, coin));
  if (coin !== "btc" && theirs && theirs !== ours) return "";
  if (exactly(payment) === ticket.sent) return "said";
  if (isShort(came, decimals, amount, coin)) return "maybe";
  return now - ticket.time >= PATIENCE && came * 2n >= asked && came <= asked * 2n ? "maybe" : "";
}

// Every message starts with something about the name. Then come these facts, which stay the same.
const facts = (payment, ticket) => `-# ${exactly(payment)} ${unit(payment.coin)} on ${NETWORKS[payment.network]}, <t:${payment.time}:f>\n` +
  `-# Payment \`${payment.id}\`${ticket ? `\n-# ${asked(ticket)}` : ""}`;

// This and the name say which ticket it was, when the page asks once more.
const asked = (ticket) => `We asked for ${ticket.amount} ${unit(ticket.coin)} <t:${ticket.time}:f>`;

const CALL = /\n<@\d+>$/; // the last line in the channel, see post

// marked reads a message again. The name is in its buttons, after "tea-show:", "tea-no:" or "tea-wait:".
// If several people fit, the button says which one it is.
function marked({ content, components }, clicked = buttons(components)[0]?.custom_id) {
  content = content.replace(CALL, "");
  const [, action, name = ""] = /^tea-(\w+)(?::(.*))?$/.exec(clicked) ?? [];
  const [, rest, payment] = /\n(-# [^\n]+\n-# Payment `(\w+)`)(?:\n-# [^\n]+)?$/.exec(content) ?? [];
  if (!action || !payment) return null;
  // What we asked this person for is in the line with the name, or in the last one.
  const lines = content.split("\n");
  const line = lines.find((one) => /^\d+\. /.test(one) && one.includes(bold(name))) ?? lines.at(-1);
  const [text, amount, coin, time] = /We asked for ([\d.]+) ([A-Z]+) <t:(\d+):f>/.exec(line) ?? [];
  return { action, name, payment, facts: text ? `${rest}\n-# ${text}` : rest, wish: text && { name, amount, coin: coin.toLowerCase(), time: Number(time) } };
}

const buttons = (components) => (components ?? []).flatMap((row) => row.components ?? []);

const message = (content, ...row) => ({
  content,
  // Discord allows five buttons in a row.
  components: Array.from({ length: Math.ceil(row.length / 5) }, (_, i) => ({ type: 1, components: row.slice(i * 5, i * 5 + 5) })),
  allowed_mentions: { parse: [] },
});

const button = (label, id, style = 2) => ({ type: 2, style, label, custom_id: `tea-${id}` });
const OTHERS = [button("Another name", "other"), button("All open teas", "list")];
const change = (name) => button("Change the name", name ? `other:${name}` : "other"); // stays below every answer
const question = (text, name, ...more) => message(text, button("Show", `show:${name}`, 3), button("No", `no:${name}`), ...more);

const SURE = "🍵", MAYBE = "🤔", NAMELESS = "🫖", NOT_THEIRS = "❌ This isn't the tea of", KEPT = "🫖 No name:";
const LINES = 6; // names with their reasons, because a message has at most 2000 letters

// questionFor asks the owner about a payment. all is from matches in queue.js.
function questionFor(payment, all) {
  const came = `${exactly(payment)} ${unit(payment.coin)}`;
  const wanted = (wish) => `${wish.amount} ${unit(wish.coin)}`;
  if (all.length === 0) {
    return message(`${NAMELESS} ${came} came without a name, and nobody who asked for an amount fits. The list thanks for it with the short address.\n${facts(payment)}`,
      button("Keep it without a name", "keep", 3), ...OTHERS);
  }
  const [{ wish, sure, why }] = all;
  const name = bold(wish.name);
  if (all.length > 1) {
    const lines = all.slice(0, LINES).map((one, i) => `${i + 1}. ${bold(one.wish.name)}: ${one.sure ? "exactly our amount" : one.why.join(", ")}. ${asked(one.wish)}`);
    if (all.length > LINES) lines.push(`And ${all.length - LINES} more, who fit less.`);
    return message(`${MAYBE} ${came} came, and ${all.length} names fit. The best one is first, but only you can say who it was.\n${lines.join("\n")}\n${facts(payment)}`,
      ...all.slice(0, LINES).map((one) => button(one.wish.name, `show:${one.wish.name}`, 3)), button("Nobody of them", "keep"), ...OTHERS);
  }
  if (sure) {
    const how = exactly(payment) === wish.amount && payment.coin === wish.coin
      ? "exactly the amount we gave this name" : `with the QR code we made for this name. We asked for ${wanted(wish)}`;
    return question(`${SURE} ${name} sent ${came} on ${NETWORKS[payment.network]}, ${how}.\n${facts(payment, wish)}`, wish.name);
  }
  const text = wish.sent === exactly(payment)
    ? `${name} says that they sent ${came}. We asked for ${wanted(wish)}, and ${came} came.\nEverybody can see this amount, so it's no proof. It came ${why.at(-1)}.`
    : `This is ${likely(all[0]) ? "probably" : "maybe"} the tea of ${name}. We asked for ${wanted(wish)}, and ${came} came.\nWhy: ${why.join(", ")}.`;
  return question(`${MAYBE} ${text}\n${facts(payment, wish)}`, wish.name, ...OTHERS);
}

const ownerId = async (token, options) => (await discord(token, "GET", `/guilds/${SERVER}`, null, options)).owner_id;

const closed = (error) => [403, 404].includes(error.status); // no permission, or deleted

// inbox is the newest messages from Oopsie to the owner, from both places, the newest one first. homes are the
// channels where a new one can go. Without the channel for the names, it is a direct message.
async function inbox(token) {
  const owner = await ownerId(token);
  const problems = [];
  const read = async (find) => {
    try {
      const id = await find();
      return { id, messages: (await discord(token, "GET", `/channels/${id}/messages?limit=100`)).filter((m) => m.author.id === APP) };
    } catch (error) {
      if (!closed(error)) throw error;
      problems.push(error);
      return null;
    }
  };
  const [names, direct] = await Promise.all([read(() => NAMES), read(async () => (await discord(token, "POST", "/users/@me/channels", { recipient_id: owner })).id)]);
  if (!names) console.error("The channel for the names doesn't work:", problems[0].message);
  const open = [names, direct].filter(Boolean);
  if (open.length === 0) throw problems[0];
  return {
    owner, direct: direct?.id, homes: open.map((one) => one.id), deleted: !names && problems.some((error) => error.status === 404),
    messages: open.flatMap((one) => one.messages).sort((a, b) => (BigInt(a.id) < BigInt(b.id) ? 1 : -1)),
  };
}

// post writes a new message. Most people only get a sound from a channel when somebody calls them, so
// there, the last line calls the owner.
async function post({ homes, owner }, body, token) {
  for (const channel of homes) {
    const call = channel === NAMES && { content: `${body.content}\n<@${owner}>`, allowed_mentions: { users: [owner] } };
    try {
      return await discord(token, "POST", `/channels/${channel}/messages`, { ...body, ...call });
    } catch (error) {
      if (!closed(error) || channel === homes.at(-1)) throw error;
      console.error("Oopsie can't write into the channel for the names:", error.message);
    }
  }
}

// The queue keeps "channel/message". Before 2027, it was only the message, and always a direct one.
const placeOf = (message) => `${message.channel_id}/${message.id}`;
const isAt = (message, place) => message.id === place.split("/").at(-1);
const pathOf = (place, direct) => { const [message, channel = direct] = place.split("/").reverse(); return `/channels/${channel}/messages/${message}`; };

// everybody returns all who asked for an amount, also the owner of this ticket.
async function everybody(env, ticket) {
  const wishes = await keep(env, "wishes") ?? [];
  return [...wishes.filter((one) => one.id !== ticket.id), { ...wishes.find((one) => one.id === ticket.id), ...ticket }];
}

// matching finds everybody who fits to a payment. We only need a price if somebody wanted to send another coin.
async function matching(payment, wishes, env) {
  let worth = Number(exactly(payment));
  if (payment.coin !== "usdt" && payment.coin !== "usdc") {
    worth *= wishes.some((one) => one.coin !== payment.coin) ? Number(await priceOf(payment.coin, env) ?? 0) : 0;
  }
  return matches(payment, wishes, worth);
}

// before returns who is in a question already. Nobody may get lost there, also when the queue has
// forgotten the name or doesn't answer.
const before = (old) => buttons(old.components).flatMap(({ custom_id: id }) => {
  const { action, name, wish } = marked(old, id) ?? {};
  if (action !== "show" || !wish) return [];
  const line = old.content.split("\n").find((one) => /^(\d+\. |Why: )/.test(one) && (one.startsWith("Why: ") || one.includes(bold(name))));
  const why = /^(?:\d+\. .+?\*\*: |Why: )(.+?)\.(?: We asked for .*)?$/.exec(line)?.[1] ?? "says that they sent exactly this";
  return [{ wish, sure: false, points: 0, why: [why] }];
});

// write asks about a payment, and puts it into the queue. old is a message that it changes instead.
async function write(payment, all, box, env, { nonce = payment.id.slice(0, 25), old } = {}) {
  if (old && !all[0]?.sure) all = [...all, ...before(old).filter(({ wish }) => !all.some((one) => one.wish.name === wish.name))];
  const body = questionFor(payment, all), token = env.DISCORD_BOT_TOKEN;
  const sent = old ? await discord(token, "PATCH", pathOf(placeOf(old)), body)
    // If two people ask at the same moment, Discord writes only one message for this payment, and gives
    // both of them that one.
    : await post(box, { ...body, nonce, enforce_nonce: true }, token);
  await keep(env, "tea", { ...payment, sender: payment.sender ?? short(payment.from), from: undefined, message: placeOf(sent) });
  if (all.length === 1 && all[0].sure) await keep(env, "paid", { id: all[0].wish.id, payment: payment.id });
  return sent;
}

const stateOf = (message) => {
  const has = (...ids) => buttons(message.components).some((one) => ids.some((id) => one.custom_id.startsWith(`tea-${id}`)));
  return has("wait:") ? SHOWN : has("show:", "keep") ? OPEN : DONE;
};
// nameIn is the name after an answer, or empty.
const nameIn = (message) => marked(message)?.name ?? "";
const changed = (message) => seconds(message.edited_timestamp ?? message.timestamp);
const starts = (message, ...all) => all.some((start) => message.content.startsWith(start));
const isGuess = (message) => stateOf(message) === OPEN && starts(message, MAYBE, NAMELESS);
const isNobodys = (message) => stateOf(message) === DONE && starts(message, NOT_THEIRS, KEPT);

// tell asks the owner about the payment of this ticket, and returns it. Without one, it returns nothing.
async function tell(ticket, list, env) {
  const now = seconds(Date.now());
  const fitting = list.map((payment) => ({ payment, fit: compare(payment, ticket, now) })).filter(({ fit }) => fit);
  if (fitting.length === 0) return null;
  const [{ list: named }, box, wishes] = await Promise.all([gifts(), inbox(env.DISCORD_BOT_TOKEN), everybody(env, ticket)]);
  const about = (payment) => box.messages.filter((m) => m.content.includes(`\`${payment.id}\``)); // the newest one first
  const ours = (m) => m?.content.includes(bold(ticket.name)) && m.content.includes(asked(ticket));
  const free = ({ payment }) => !named.some((gift) => gift.id === payment.id && (gift.name || gift.fixed || gift.ours));
  const us = (sure) => ({ wish: ticket, sure, points: ENOUGH, why: ["close to our amount"] });
  const ask = async (payment, all, sure, change) => (ours(await write(payment, all, box, env, change)) ? { payment, sure } : null);

  for (const one of fitting.filter(({ fit }) => fit === "exact")) {
    const { payment } = one, [old] = about(payment);
    if (ours(old) && !isGuess(old)) return { payment, sure: true }; // the page didn't get our answer, and asks again
    if (!free(one)) continue;
    if (!old) return ask(payment, [us(true)], true);
    // Only a guess stands in the way: now we know who it was.
    if (isGuess(old)) return ask(payment, [us(true)], true, { old });
    // A new message, because nobody sees a change of an old one.
    if (isNobodys(old)) return ask(payment, [us(true)], true, { nonce: `${payment.id.slice(0, 24)}!` });
  }
  // Without the exact amount, the page gets the same answer each time.
  const known = list.find((payment) => ours(about(payment)[0]));
  if (known) return { payment: known, sure: false };
  // What the person says is the most likely, and then the closest one.
  const wish = whole(ticket.amount, decimalsOf(ticket.network, ticket.coin));
  const far = ({ payment, fit }) => { const n = BigInt(payment.units) - wish; return fit === "said" ? -1n : n < 0n ? -n : n; };
  for (const one of fitting.filter((one) => one.fit !== "exact" && free(one)).sort((a, b) => (far(a) < far(b) ? -1 : 1))) {
    const { payment, fit } = one, [old, older] = about(payment);
    // Who asked for an amount before the payment is in its message already. Only what somebody says later
    // is new. After an answer of the owner, that can ask once more.
    if (old && (fit !== "said" || !(isGuess(old) || (isNobodys(old) && !older)))) continue;
    const all = await matching(payment, wishes, env);
    if (all[0]?.sure) { // it belongs to somebody else
      if (!old || isGuess(old)) await write(payment, all, box, env, { old });
      continue;
    }
    if (!all.some((match) => match.wish.name === ticket.name)) all.push(us(false));
    return ask(payment, all, false, old && (isGuess(old) ? { old } : { nonce: `${payment.id.slice(0, 24)}?` }));
  }
  return null;
}

// sweep looks at all payments on the website, and asks about those that have no name and no message yet.
// So nobody has to keep the page open, and a payment without a ticket is seen too.
const AT_ONCE = 5; // new payments, because a worker may only ask so many times
const THANKS = 3; // thank-yous, for the same reason
export async function sweep(env) {
  const { checked, list: all } = await gifts();
  const list = all.filter(({ coin, network }) => Object.hasOwn(COINS, coin) && COINS[coin].includes(network))
    .map(({ id, coin, network, amount, units, code, time, from, name, named, fixed, ours }) => ({ id, coin, network, code, name, named, fixed, ours, sender: short(from), time: seconds(time), units: units ?? String(whole(amount, decimalsOf(network, coin))) }));
  const fresh = (await queue(env, "fresh", { checked, list })).sort((a, b) => a.time - b.time).slice(0, AT_ONCE);
  const teas = await queue(env, "open");
  try {
    if (fresh.length > 0 || teas.length > 0 || (await queue(env, "note"))?.message) await look(fresh, teas, env); // mostly, there is nothing
  } finally {
    for (const { id } of (await queue(env, "due")).slice(0, THANKS)) await thank(env, id);
  }
}

async function look(fresh, teas, env) {
  const [box, wishes] = [await inbox(env.DISCORD_BOT_TOKEN), await queue(env, "wishes")];
  const before = new Map(teas.map((tea) => [tea.id, tea.state]));
  // Somebody can say later what they sent.
  for (const tea of teas) {
    const old = box.messages.find((m) => isAt(m, tea.message));
    if (!old || !isGuess(old)) continue;
    const all = await matching(tea, wishes, env);
    if (all.some(({ wish, sure }) => sure || (wish.sent && !old.content.includes(bold(wish.name))))) Object.assign(old, await write(tea, all, box, env, { old }));
  }
  for (const { name, named, fixed, ours, ...payment } of fresh) {
    const old = box.messages.find((m) => m.content.includes(`\`${payment.id}\``));
    if (old) await queue(env, "tea", { ...payment, message: placeOf(old) }); // the page was faster
    else box.messages.unshift(await write(payment, await matching(payment, wishes, env), box, env));
  }
  // If somebody deleted the channel, its open questions are gone, and come again as direct messages.
  const gone = box.deleted ? teas.filter((tea) => tea.state === OPEN && tea.message.startsWith(`${NAMES}/`)) : [];
  for (const tea of gone.slice(0, AT_ONCE - fresh.length)) {
    box.messages.unshift(await write(tea, await matching(tea, wishes, env), box, env, { nonce: `${tea.id.slice(0, 24)}*` }));
  }
  // Which questions have an answer? If one is too old to read, it stays like it was. If the owner answered
  // since we read the messages, the queue is right.
  teas = await queue(env, "open");
  for (const tea of teas) {
    const old = box.messages.find((m) => isAt(m, tea.message));
    if (!old || stateOf(old) === tea.state || (before.has(tea.id) && before.get(tea.id) !== tea.state)) continue;
    const was = tea.state;
    tea.state = stateOf(old);
    if (tea.state === OPEN) await queue(env, "state", { id: tea.id, state: OPEN, was });
    else await queue(env, "answer", { ...tea, name: nameIn(old), at: changed(old) });
  }
  await remind(teas.filter((tea) => tea.state === OPEN), box, env);
}

// remind keeps one message with all teas that are still open. The first one comes after a day. Then
// Oopsie writes it again every day, because nobody sees a change of an old message.
async function remind(teas, box, env) {
  const token = env.DISCORD_BOT_TOKEN, now = seconds(Date.now());
  const note = await queue(env, "note");
  // The old one can be gone, for example with its channel.
  const edit = (method, body) => discord(token, method, pathOf(note.message, box.direct), body).catch((error) => { if (!closed(error)) throw error; });
  if (teas.length === 0) {
    if (!note?.message) return;
    await edit("PATCH", message("✅ Every tea has your answer."));
    await queue(env, "note", { ...note, message: "" });
    return;
  }
  const text = openTeas(teas, box.direct);
  if (now - Math.max(note?.time ?? 0, Math.min(...teas.map((tea) => tea.asked))) < DAY) {
    if (!note?.message || text === note.text) return;
    await edit("PATCH", message(text));
    await queue(env, "note", { ...note, text });
    return;
  }
  const sent = await post(box, { ...message(text), nonce: `teas ${Math.floor(now / HOUR)}`, enforce_nonce: true }, token);
  await queue(env, "note", { message: placeOf(sent), text, time: now });
  if (note?.message) await edit("DELETE");
}

// openTeas links to each question. direct is the channel of the direct messages, if we know it.
function openTeas(teas, direct) {
  const link = (tea) => {
    const [message, channel = direct] = tea.message.split("/").reverse();
    const text = `${exactly(tea)} ${unit(tea.coin)} on ${NETWORKS[tea.network]}`;
    return channel ? `[${text}](https://discord.com/channels/${channel === NAMES ? SERVER : "@me"}/${channel}/${message})` : text;
  };
  const lines = teas.slice(0, 15).map((tea) => `- ${link(tea)}, <t:${tea.time}:R>`);
  if (teas.length > lines.length) lines.push(`- and ${teas.length - lines.length} more`);
  return `📋 ${teas.length === 1 ? "1 tea waits" : `${teas.length} teas wait`} for your answer:\n${lines.join("\n")}`;
}

const BUTTON = 3; // the type of a click

const MANAGERS = 1n << 3n | 1n << 5n; // Administrator and Manage Server

// mayDecide says whether this click counts. More people could get into the channel one day, so seeing the
// buttons isn't enough. In a server, Discord says which permissions somebody has. We have only one server.
async function mayDecide({ guild_id: server, member, user }, token) {
  if (server === SERVER && /^\d+$/.test(member?.permissions) && (BigInt(member.permissions) & MANAGERS) !== 0n) return true;
  const id = (member?.user ?? user)?.id;
  return Boolean(id) && id === await ownerId(token, { wait: QUICK });
}

// decide answers a click, or a name that somebody wrote. later gets what can wait until Discord has the
// answer.
export async function decide(interaction, env, later) {
  const { type, data, guild_id: server, message: old, channel_id: channel } = interaction;
  const { DISCORD_BOT_TOKEN: token, WEBSITE_KEY: key } = env;
  if (!token || !key) return say("This doesn't work at the moment: `DISCORD_BOT_TOKEN` or `WEBSITE_KEY` is missing.");
  try {
    if (!(await mayDecide(interaction, token))) return say("Only the owner of the server can do this, or somebody who manages it.");
  } catch (error) {
    if (!error.status && error.name !== "TimeoutError") throw error;
    return say("Discord didn't answer. Please try it again.");
  }
  if (data.custom_id === "tea-list") {
    const teas = (await keep(env, "open"))?.filter((tea) => tea.state === OPEN);
    return say(!teas ? "The queue doesn't answer. Please try it again." : teas.length > 0 ? openTeas(teas, server ? undefined : channel) : "Every tea has your answer.");
  }
  const tea = marked(old, data.custom_id);
  if (!tea) return say("I can't read this message any more.");
  let { action, name } = tea;
  if (action === "other") {
    if (type === BUTTON) return nameForm(name);
    const typed = data.components.map((one) => one.component?.value ?? "").join(" ");
    name = clean(typed);
    if (typed && !fits(name)) return say("The list can't show this name. Please use at most 30 letters, numbers and simple signs, and no link.");
  }
  if (action === "no" || action === "keep") name = "";
  const reply = (...parts) => ({ type: 7, data: message(...parts) }); // it changes the question
  const at = seconds(Date.now()); // the last answer wins, everywhere
  const answered = (state) => later(settle(env, { ...paymentOf(tea), message: placeOf({ channel_id: channel, ...old }), name, at, state }));
  // The first answer to a question can be that there is no name. Then the website is right already.
  if (!name && stateOf(old) === OPEN && !starts(old, FAILED)) {
    answered(DONE);
    if (action !== "no") return reply(`${KEPT} the list thanks for this tea with the short address.\n${tea.facts}`, change());
    const text = old.content.startsWith(MAYBE) ? `${NOT_THEIRS} ${bold(tea.name)}. The list shows it without a name.` : `❌ ${bold(tea.name)} doesn't get on the list.`;
    return reply(`${text}\n${tea.facts}`, change());
  }
  try {
    await updateWebsite(key, { payment: tea.payment, name, time: String(at) }, QUICK);
  } catch (error) {
    console.error("Failed to start the website:", error.message);
    return say("GitHub didn't start the update. Please try it again. If it stays like this, `WEBSITE_KEY` is too old.");
  }
  answered(SHOWN);
  if (name && tea.wish?.name === name) later(keep(env, "forget", tea.wish)); // the website has the name now
  return reply(`⏳ The list shows ${name ? bold(name) : "this tea without a name"} in about a minute. Then the next build of the website keeps it.\n${tea.facts}`,
    { ...button(name ? "Show" : "No name", `wait:${name}`, 3), disabled: true }, change(name));
}

// settle keeps an answer, and thanks for the tea. If one of them doesn't work, the sweep does it later.
async function settle(env, answer) {
  if (!(await keep(env, "answer", answer))) return;
  try {
    if (!(await gifts()).list.some((gift) => gift.id === answer.id && gift.ours)) await thank(env, answer.id);
  } catch (error) {
    console.error("No thank-you yet:", error.message);
  }
}

// paymentOf reads the payment from the facts of a message, for a question that the queue doesn't know.
function paymentOf({ payment: id, facts: text }) {
  const [, amount, coin, name, time] = /^-# ([\d.]+) ([A-Z]+) on ([^,]+), <t:(\d+):f>/.exec(text);
  const network = Object.keys(NETWORKS).find((one) => NETWORKS[one] === name);
  return { id, coin: coin.toLowerCase(), network, units: String(whole(amount, decimalsOf(network, coin.toLowerCase()))), time: Number(time) };
}

const nameForm = (name) => ({
  type: 9,
  data: {
    custom_id: "tea-other",
    title: "Whose tea is it?",
    components: [{
      type: 18, // a label with a text box
      label: "Name",
      description: "Only if this person told you so. Everybody can see it. Without a name, leave it empty.",
      component: { type: 4, custom_id: "text", style: 1, required: false, max_length: 30, ...(fits(name) && { value: name }) },
    }],
  },
});

const FAILED = "⚠️";

// lost looks whether the website has the names that the owner said yes to. GitHub drops an update
// that waits when a newer one comes, and an update can fail too. It returns what has to start again.
export async function lost(env) {
  const { messages } = await inbox(env.DISCORD_BOT_TOKEN);
  const waiting = messages.map((old) => ({ old, ...marked(old) })).filter((one) => one.action === "wait").reverse(); // the oldest first
  // The queue also knows those whose message is too old to read, or deleted.
  const more = (await keep(env, "open") ?? []).filter((tea) => tea.state === SHOWN && tea.name !== null && !messages.some((m) => isAt(m, tea.message)));
  const again = more.map((tea) => ({ payment: tea.id, name: tea.name, time: String(tea.named) }));
  if (waiting.length === 0) return again;
  const { list } = await gifts();
  for (const { old, payment, name, facts: about } of waiting) {
    const edit = (body) => discord(env.DISCORD_BOT_TOKEN, "PATCH", pathOf(placeOf(old)), body);
    const gift = list.find((one) => one.id === payment && (one.fixed || (one.name ?? "") === name));
    if (gift) {
      const shown = gift.fixed || gift.name;
      await edit(message(`✅ The list shows ${shown ? bold(shown) : "this tea without a name"} now.\n${about}`, change(name)));
    } else if (seconds(Date.now()) - changed(old) > DAY) {
      const text = name ? `didn't take the name ${bold(name)} for a day` : "still shows a name after a day";
      const body = `${FAILED} The website ${text}. Look at its newest run on GitHub, and try it again.\n${about}`;
      await edit(name ? question(body, name) : message(body, button("Take the name away", "show:", 3)));
    } else {
      again.push({ payment, name, time: String(changed(old)) });
    }
  }
  return again;
}
