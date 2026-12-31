// The names on the thank-you list of our website. Somebody who bought a tea types a name on the
// page donate/, which sends it to /tea. Oopsie asks the owner of our Discord server in a direct
// message, and a click there starts the update of the website with this name.
//
// Nothing is saved here: the message itself holds the name, the coin, the network and the time, in
// its buttons. So Oopsie can also see later whether the website really took the name.
import { APP, SERVER, discord } from "./discord.js";
import { fits } from "./names.js";
import { say } from "./reply.js";
import { updateWebsite } from "./website.js";

const SITE = "https://oopsdex.ultradevx.dev";
const LARGEST = 1000; // bytes of a request
const MOST = 20; // names in an hour, so nobody can fill the messages of the owner
const HOUR = 60 * 60, DAY = 24 * HOUR; // seconds, like all times here
const OLDEST = 31 * DAY; // the page forgets after 30 days
const EARLIER = 10 * 60; // a payment can be a bit older than the copied address, if a clock is wrong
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

// receive answers a request to /tea.
export async function receive(request, env) {
  const answer = (status) => new Response(null, { status, headers: CORS });
  if (request.method === "OPTIONS") return answer(204);
  if (request.method !== "POST") return answer(405);
  if (request.headers.get("Origin") !== SITE) return answer(403);
  if (!env.DISCORD_BOT_TOKEN) return answer(503);
  // Only the settings of Cloudflare have this limit, so it is missing in the tests.
  if (env.TEA_LIMIT && !(await env.TEA_LIMIT.limit({ key: await sender(request, env.DISCORD_BOT_TOKEN) })).success) return answer(429);
  const text = await start(request);
  const tea = text && read(text, seconds(Date.now()));
  if (!tea) return answer(400);
  try {
    return answer(await tell(tea, env.DISCORD_BOT_TOKEN) ? 204 : 429);
  } catch (error) {
    // 403 means that the owner doesn't take messages from Oopsie. The name isn't in this error.
    console.error("A name didn't reach the owner:", error.message);
    return answer(502);
  }
}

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
  const sensible = Number.isInteger(since) && since > now - OLDEST && since < now + EARLIER;
  return known && sensible && fits(name) ? { coin, network, since, name } : null;
}

// The data of a button or a menu, like "tea-show:usdc:solana:1798718400:Sara". Discord allows 100
// characters, and no name has a colon.
const mark = (action, { coin, network, since, name }) => `tea-${action}:${coin}:${network}:${since}:${name}`;

function marked(id) {
  const [action, coin, network, since, name] = id.split(":");
  return { action: action.replace("tea-", ""), tea: { coin, network, since: Number(since), name } };
}

// The rules for a name leave only one sign that means something to Discord. The invisible ones keep a
// name from right to left in its place.
const bold = (name) => `**\u2068${name.replaceAll("_", "\\_")}\u2069**`;
const kind = ({ coin, network }) => `${coin.toUpperCase()} on ${NETWORKS[network]}`;
const much = (gift) => `${gift.amount} ${gift.coin.toUpperCase()}`;

const message = (content, ...rows) => ({
  content,
  components: rows.map((row) => ({ type: 1, components: row })),
  allowed_mentions: { parse: [] },
});
const change = (...parts) => ({ type: 7, data: message(...parts) });

const no = (tea) => ({ type: 2, style: 2, label: "No", custom_id: mark("no", tea) });

const question = (tea, before = "") => message(
  `${before}🍵 ${bold(tea.name)} wants to be on the thank-you list.\n${kind(tea)}, sent after <t:${tea.since}:f>.\n` +
    "-# Everybody can write this. Nobody can check that it's the same person who paid.",
  [{ type: 2, style: 3, label: "Show", custom_id: mark("show", tea) }, no(tea)],
);

const menu = (action, tea, list, more) => ({
  type: 3,
  custom_id: mark(action, tea),
  placeholder: "Choose the payment",
  options: list.map((gift) => ({
    label: much(gift),
    description: `${new Date(gift.time).toLocaleString("en-GB", { dateStyle: "medium", timeStyle: "short", timeZone: "UTC" })} UTC`,
    value: gift.id,
    ...more,
  })),
  ...(more && { disabled: true }),
});

// parts are the buttons and menus of a message from Oopsie.
const parts = (m) => (m.author.id === APP ? m.components ?? [] : []).flatMap((row) => row.components ?? []).filter((part) => part.custom_id?.startsWith("tea-"));

// waiting are the names that the owner said yes to, and that we haven't seen on the website yet.
const waiting = (messages) => messages.flatMap((m) => parts(m)
  .filter((part) => part.custom_id.startsWith("tea-wait:"))
  .map((part) => ({ message: m, payment: part.options[0].value, amount: part.options[0].label, tea: marked(part.custom_id).tea })));

const ownerId = async (token, options) => (await discord(token, "GET", `/guilds/${SERVER}`, null, options)).owner_id;

// inbox is the newest messages between Oopsie and the owner.
async function inbox(token) {
  const { id } = await discord(token, "POST", "/users/@me/channels", { recipient_id: await ownerId(token) });
  const path = `/channels/${id}/messages`;
  return { path, messages: await discord(token, "GET", `${path}?limit=100`) };
}

// tell asks the owner. If there were too many names in the last hour, it returns false.
async function tell(tea, token) {
  const { path, messages } = await inbox(token);
  const same = mark("", tea).slice(4);
  if (messages.some((m) => parts(m).some((part) => part.custom_id.endsWith(same)))) return true; // sent twice
  const now = seconds(Date.now());
  if (messages.filter((m) => m.author.id === APP && now - seconds(m.timestamp) < HOUR).length >= MOST) return false;
  await discord(token, "POST", path, question(tea));
  return true;
}

// gifts reads the payments that the website found, the newest first.
async function gifts(wait) {
  const response = await fetch(`${SITE}/gifts.json`, { signal: AbortSignal.timeout(wait) });
  if (response.status === 404) return []; // before the first one
  if (!response.ok) throw Object.assign(new Error(`The website said ${response.status}`), { status: response.status });
  return (await response.json()).gifts;
}

// decide answers a click of the owner.
export async function decide({ data, user, member, channel_id }, token, key) {
  const { action, tea } = marked(data.custom_id);
  if (!token || !key) return say("This doesn't work at the moment: `DISCORD_BOT_TOKEN` or `WEBSITE_KEY` is missing.");
  let owner, list, messages;
  try {
    [owner, list, messages] = await Promise.all([
      ownerId(token, { wait: QUICK }),
      action === "no" ? [] : gifts(QUICK),
      action === "no" ? [] : discord(token, "GET", `/channels/${channel_id}/messages?limit=100`, null, { wait: QUICK }),
    ]);
  } catch (error) {
    if (!error.status && error.name !== "TimeoutError") throw error;
    return say("Discord or our website didn't answer. Please try it again.");
  }
  if ((user ?? member?.user)?.id !== owner) return say("Only the owner of the server can do this.");
  if (action === "no") return change(`❌ ${bold(tea.name)} doesn't get on the list. (${kind(tea)})`);

  const taken = new Set(waiting(messages).map((one) => one.payment));
  const found = list
    .filter((gift) => gift.coin === tea.coin && gift.network === tea.network && !gift.name && !taken.has(gift.id) && seconds(gift.time) >= tea.since - EARLIER)
    .reverse(); // the first one after the copied address is the most likely
  if (action === "show" && found.length > 1) {
    return change(`🍵 Which payment is from ${bold(tea.name)}?\n${kind(tea)}, sent after <t:${tea.since}:f>.\n` +
      "-# More than one fits, and nobody can check who sent it.", [menu("pick", tea, found.slice(0, 25))], [no(tea)]);
  }
  const gift = action === "show" ? found[0] : found.find(({ id }) => id === data.values?.[0]);
  if (!gift) {
    return say(action === "show"
      ? "This payment hasn't arrived yet. The website looks for new ones every hour, so try it again later."
      : "This payment has a name already. Please choose another one.");
  }
  try {
    await updateWebsite(key, { payment: gift.id, name: tea.name }, QUICK);
  } catch (error) {
    console.error("Failed to start the website:", error.message);
    return say("GitHub didn't start the update. Please try it again. If it stays like this, `WEBSITE_KEY` is too old.");
  }
  return change(`⏳ The list will show ${bold(tea.name)} with ${much(gift)} on ${NETWORKS[tea.network]}. That takes some minutes.`,
    [menu("wait", tea, [gift], { default: true })]);
}

// lost looks whether the website has the names that the owner said yes to. GitHub drops an update
// that waits when a newer one comes, and an update can fail too. It returns what has to start again.
export async function lost(token) {
  const { path, messages } = await inbox(token);
  const names = waiting(messages).reverse(); // the oldest first
  if (names.length === 0) return [];
  const list = await gifts(10_000);
  const again = [];
  for (const { message: old, payment, amount, tea } of names) {
    const edit = (body) => discord(token, "PATCH", `${path}/${old.id}`, body);
    if (list.some((gift) => gift.id === payment && gift.name === tea.name)) {
      await edit(message(`✅ The list shows ${bold(tea.name)} now, with ${amount} on ${NETWORKS[tea.network]}.`));
    } else if (seconds(Date.now()) - seconds(old.edited_timestamp ?? old.timestamp) > DAY) {
      await edit(question(tea, "⚠️ The website didn't take this name for a day. Look at its newest run on GitHub, and try it again.\n"));
    } else {
      again.push({ payment, name: tea.name });
    }
  }
  return again;
}
