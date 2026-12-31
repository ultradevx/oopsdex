// The thank-you list, right after an answer of the owner (tea.js). The build of the website keeps the names,
// in gifts.json, but a build takes some time. So Oopsie does two things at once:
//
//   - /teas is the list for the page donate/, with the names that no build has yet. Each build reads the names
//     there too, so that none is lost if gifts.json is.
//   - Every tea with an answer gets one thank-you in the public channel "donations". If the name changes
//     later, that message changes too.
//
// Both only have what everybody can see on the page anyway.
import handbook from "./handbook.json" with { type: "json" };
import { priceOf } from "./amount.js";
import { cupOf, much, stable } from "./cups.js";
import { APP, discord } from "./discord.js";
import { coins, decimalsOf, remember, remembered } from "./payments.js";
import { KNOWN, LISTED, queue } from "./queue.js";

export const DONATIONS = "1588328507518222396"; // the channel
const { explorers, drinks } = handbook.payments;
const LIVE = 30; // seconds in the cache of Cloudflare, and in a browser
const NO_PREVIEW = 4; // a flag of Discord

// The same as in website/donate.go. A test there compares them.
export const NETWORKS = {
  bitcoin: "Bitcoin", ethereum: "Ethereum", bnb: "BNB Chain", solana: "Solana",
  base: "Base", arbitrum: "Arbitrum", polygon: "Polygon", tron: "Tron",
};
const TEAS = { cup: "a small tea", tray: "four teas", mug: "a mug of tea", teapot: "a whole teapot" };

export const SITE = "https://oopsdex.com";
// Only our own website may ask. Other programs can pretend to be it, but no other website.
// The second address is our old one. It leads to the new one since January 2027, and can go away then.
export const OURS = [SITE, "https://oopsdex.ultradevx.dev"];
export const cors = (request, method) => ({
  "Access-Control-Allow-Origin": OURS.find((one) => one === request.headers.get("Origin")) ?? SITE,
  "Access-Control-Allow-Methods": method,
  "Access-Control-Allow-Headers": "Content-Type",
  "Access-Control-Max-Age": "86400",
  Vary: "Origin",
});

export const seconds = (time) => Math.floor(new Date(time).getTime() / 1000);
export const unit = (coin) => coin.toUpperCase();
// exactly cuts what comes after 9 decimals. Only an exchange sends such an amount.
export const exactly = (payment, most = 9) => coins(BigInt(payment.units), decimalsOf(payment.network, payment.coin), most);
// short is like Short in website/thanks.go.
export const short = (address = "") => (address.length < 12 ? address : `${address.slice(0, 5)}…${address.slice(-4)}`);

// bold writes a name so that nothing in it means something to Discord. The invisible signs keep a name from
// right to left in its place.
export const bold = (name) => `**\u2068${name.replace(/[\\*_~`|<>[\]()#:@]/g, "\\$&").replaceAll("@", "@\u200b")}\u2069**`;

// gifts reads what the last build knows: { checked, list }. checked is when it looked for payments, in seconds.
export async function gifts() {
  const response = await fetch(`${SITE}/gifts.json`, { signal: AbortSignal.timeout(10_000) });
  if (response.status === 404) return { checked: 0, list: [] }; // before the first one
  if (!response.ok) throw new Error(`The website said ${response.status}`);
  const { gifts: list, checked } = await response.json();
  return { checked: checked ? seconds(checked) : 0, list: list.map((gift) => ({ ...gift, named: gift.named ? seconds(gift.named) : 0 })) };
}

// serve answers GET /teas with { checked, teas, names }. teas has the newest one first, like
// { id, coin: "usdt", network: "solana", amount: "2.493172", from: "7xKXt…gAsU", time: 1798718400, name: "Sara" }.
// "fresh" says that no build has this tea or its name yet, or that it lost its name since the last one.
//
// names is for the build, see internal/gifts/names.go: { id, name, time }. An empty name was taken away.
export async function serve(request, env) {
  const headers = cors(request, "GET");
  if (request.method === "OPTIONS") return new Response(null, { status: 204, headers });
  if (request.method !== "GET") return new Response(null, { status: 405, headers });
  try {
    const now = seconds(Date.now());
    let live = await remembered("teas");
    if (!(live?.time > now - LIVE)) {
      live = { time: now, ...(await newest(env)) };
      await remember("teas", live, LIVE);
    }
    const { time, ...answer } = live;
    return Response.json(answer, { headers: { ...headers, "Cache-Control": `max-age=${LIVE}` } });
  } catch (error) {
    console.error("No live list of the teas:", error.message);
    return new Response(null, { status: 503, headers }); // the page keeps its own list
  }
}

async function newest(env) {
  const [build, { teas: known, names }] = await Promise.all([gifts().catch((error) => error), queue(env, "live")]);
  if (build instanceof Error) { // the page keeps its own list, but the names are here for the next build
    console.error("The live list has only names:", build.message);
    return { names };
  }
  const { checked, list } = build, answers = new Map(names.map((one) => [one.id, one]));
  const teas = list.filter((gift) => !gift.ours).map(({ id, coin, network, amount, from, time, name, named, fixed }) => {
    const answer = answers.get(id);
    const fresh = !fixed && answer?.time > named && answer.name !== (name ?? "");
    return { id, coin, network, amount, from: short(from), time: seconds(time), name: fixed || (fresh ? answer.name : name) || undefined, fresh: fresh || undefined };
  });
  const built = new Set(list.map((gift) => gift.id));
  for (const tea of known.filter((one) => !built.has(one.id))) { // the next build finds them
    const { id, coin, network, time, sender, fixed, name } = tea;
    teas.push({ id, coin, network, amount: exactly(tea, 6), from: sender ?? "", time, name: fixed || name || undefined, fresh: true });
  }
  return { checked, teas: teas.sort((a, b) => b.time - a.time).slice(0, LISTED), names };
}

// thank writes the thank-you for a tea, or changes its name. The queue says whether there is something to do,
// and lets only one do it at the same time. So a tea never gets two.
export async function thank(env, id) {
  let tea = await queue(env, "thank", id);
  // The name can change again in the meantime.
  for (let i = 0; tea && i < 3; i++) tea = await queue(env, "thanked", { id, name: tea.name, ...(await write(tea, env)) });
}

async function write(tea, env) {
  const token = env.DISCORD_BOT_TOKEN, path = `/channels/${DONATIONS}/messages`;
  const cup = tea.cup ?? await cupFor(tea, env); // it stays the same, also when the price of a coin changes
  const body = { content: text(tea, cup), flags: NO_PREVIEW, allowed_mentions: { parse: [] } };
  // If the queue forgot the message, it is still in the channel.
  const message = tea.message || (await discord(token, "GET", `${path}?limit=100`)).find((one) => one.author.id === APP && one.content.includes(tea.id))?.id;
  if (!message) {
    if (tea.time < seconds(Date.now()) - KNOWN) return { cup, message: "" }; // maybe there is one that is too old to see
    // The nonce must be another one than for the question in tea.js, or Discord gives us that message.
    return { cup, message: (await discord(token, "POST", path, { ...body, nonce: `thanks ${tea.id.slice(0, 18)}`, enforce_nonce: true })).id };
  }
  try {
    await discord(token, "PATCH", `${path}/${message}`, body);
  } catch (error) {
    if (error.status !== 404) throw error; // somebody deleted it, and it doesn't come back
  }
  return { cup, message };
}

function text(tea, cup) {
  const { id, coin, network, name } = tea;
  return `🍵 ${name ? bold(name) : "Somebody"} bought Oopsie ${TEAS[cup] ?? "a tea"}. Thank you! 💛\n` +
    `-# ${much(coin, exactly(tea))} ${unit(coin)} on ${NETWORKS[network]} · [See the payment](<${explorers[network]}${id}>)`;
}

// cupFor returns nothing without a price. The price of a coin moves while somebody pays, so 5% less is fine.
async function cupFor(tea, env) {
  const amount = Number(exactly(tea));
  if (stable(tea.coin)) return cupOf(amount, drinks);
  const price = Number(await priceOf(tea.coin, env) ?? 0);
  return price > 0 ? cupOf(amount * price * 1.05, drinks) : "";
}
