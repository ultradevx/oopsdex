// A tea on its way to us. Our bot (bot/tea.js) gives each name its own exact amount, like 0.993172
// USDT, and looks for a payment with that amount. Until it is there, this script asks again and
// again. donate.js shows all of it.
const BOT = "https://mcp.oopsdex.com/tea";
const DAYS = 3 * 24 * 60 * 60; // so long, our bot looks for a payment
const AGAIN = 20_000; // milliseconds until it asks again
const MOST = 45; // times, which is 15 minutes while somebody sees the page
const seconds = () => Math.floor(Date.now() / 1000);

// tea is what this browser keeps until the payment is there, like
// { name: "Sara", coin: "usdt", network: "solana", dollars: "1", amount: "0.993172", ticket: "…",
// since: 1798718400 }. "paid" says that somebody clicked on "I sent it". Only our bot can make a ticket.
export let tea = null;
try {
  const old = JSON.parse(localStorage.getItem("tea"));
  if (old?.ticket && old.since > seconds() - DAYS) tea = old;
  else localStorage.removeItem("tea");
} catch {} // some browsers keep nothing

function keep(part) {
  tea = part;
  try {
    if (tea) localStorage.setItem("tea", JSON.stringify(tea));
    else localStorage.removeItem("tea");
  } catch {} // then only until the page is closed
}

const ask = (path, body) => fetch(BOT + path, {
  method: "POST",
  headers: { "Content-Type": "application/json" },
  body: JSON.stringify(body),
  signal: AbortSignal.timeout(30_000),
});

let newest; // the last order, because an answer can come after somebody changed it

// order gets the exact amount for this name, and says whether it worked. If somebody changed the
// order in the meantime, it returns nothing.
export async function order(wish) {
  newest = wish;
  if (tea && Object.keys(wish).every((key) => wish[key] === tea[key])) return true;
  stop();
  keep(null);
  let gift;
  try {
    const response = await ask("", wish);
    if (response.status === 200) gift = await response.json();
  } catch {} // no internet
  if (newest !== wish) return;
  if (gift) keep({ ...wish, ...gift, since: seconds() });
  return Boolean(gift);
}

export function forget() {
  stop();
  newest = null;
  keep(null);
}

// also is for somebody who sent another amount: we look for that one too. Without an amount, it forgets
// the other one.
export function also(sent) {
  stop();
  keep({ ...tea, sent });
}

export function paid(yes) {
  if (tea) keep({ ...tea, paid: yes });
}

let round = null; // the questions that are running: { left, timer, late, tell }

function stop() {
  clearTimeout(round?.timer);
  round = null;
}

// watch looks for the payment until it is there. It calls tell with "waiting", and later with "here"
// and the payment, with "later" if it isn't there after 15 minutes, or with "old" if our bot doesn't
// look for it any more.
export function watch(tell) {
  if (round) return tell("waiting");
  round = { left: MOST, tell };
  tell("waiting");
  look(round);
}

async function look(mine) {
  mine.left--;
  let status = 0, gift;
  try {
    const response = await ask("/look", { ticket: tea.ticket, sent: tea.sent });
    if (response.status === 200) gift = await response.json();
    status = response.status;
  } catch {} // no internet
  if (mine !== round) return; // it is for another order now
  if (gift || status === 400 || status === 410) {
    const { name, network, since } = tea;
    forget();
    return mine.tell(gift ? "here" : "old", { name, network, since, ...gift });
  }
  // It isn't there yet (202), or something is busy, and then a later question can work.
  if (mine.left === 0) {
    stop();
    return mine.tell("later");
  }
  mine.timer = setTimeout(() => {
    if (document.hidden) mine.late = true;
    else look(mine);
  }, AGAIN);
}

// Most people pay with another app, so the page asks right away when they come back.
document.addEventListener("visibilitychange", () => {
  if (document.hidden || !round?.late) return;
  round.late = false;
  look(round);
});
