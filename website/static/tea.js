// The window for the name of somebody who sent a tea, and the box that opens it again. It doesn't
// need to know anything about the page around it: another script calls askName. Our bot (bot/tea.js)
// looks for the payment. Until it is there, this script asks again and again.
import { clean, fits } from "./names.js";
import { t } from "./texts.js";

const BOT = "https://oopsdex-mcp.ultradevx.dev/tea";
const DAY = 24 * 60 * 60;
const DAYS = 30 * DAY; // so long, this browser keeps what somebody wrote
const AGAIN = 20_000; // milliseconds until it asks again
const MOST = 45; // times, which is 15 minutes while somebody sees the page
export const seconds = () => Math.floor(Date.now() / 1000);

const [dialog, ask, input, count, wrong, waits, done, thanked, arrived, yours] =
  ["name", "ask", "nick", "count", "wrong", "waits", "done", "thanked", "arrived", "yours"].map((id) => document.getElementById(id));
const add = ask.querySelector("button:not([type])");
const [title, text, more] = ["h3", "p", "button"].map((tag) => yours.querySelector(tag));
const normal = title.textContent;
let sent = ""; // the tea that got its name since the page was opened
let round = null; // the questions that are running: { left, timer, late }

// tea is what this browser keeps until the payment and its name are there, like
// { coin: "usdc", network: "solana", since: 1798718400, name: "Sara", asked: true }.
export let tea = null;
try {
  const old = JSON.parse(localStorage.getItem("tea"));
  if (old?.since > seconds() - DAYS) tea = old;
  else localStorage.removeItem("tea");
} catch {} // some browsers keep nothing

function keep(part) {
  tea = part && { name: "", ...tea, ...part };
  try {
    if (tea) localStorage.setItem("tea", JSON.stringify(tea));
    else localStorage.removeItem("tea");
  } catch {} // then only until the page is closed
  showBox();
}

function showBox() {
  yours.hidden = !tea;
  more.hidden = false;
  title.textContent = normal;
  if (round) text.textContent = t("Waiting for your tea…");
  else text.textContent = tea?.name ? t("We kept what you wrote. You can do it today or later.") : t("You can do it today or later.");
}

// paying remembers a tea that somebody probably sends now. since is a time in seconds: the payment
// comes later than that. If there is a time already, it stays, because the first one is right.
export function paying({ coin, network, since }) {
  if (tea?.coin !== coin || tea.network !== network) stop();
  sent = "";
  keep({ coin, network, since: tea?.since ?? since });
}

// askName opens the window for this tea. If it just got its name, the window says thanks again.
export function askName({ coin, network, since }) {
  if (tea || sent !== `${coin} ${network}`) paying({ coin, network, since });
  open();
}

// forget is for somebody who wants no name on the list.
export function forget() {
  stop();
  keep(null);
}

function open() {
  ask.hidden = !tea;
  done.hidden = Boolean(tea);
  dialog.setAttribute("aria-labelledby", tea ? "asks" : "thanked");
  if (!dialog.open) dialog.showModal();
  if (!tea) return thanked.focus();
  input.value = tea.name;
  counted();
  if (!round) {
    say("");
    if (tea.asked) start(); // it wasn't there the last time
  }
  input.focus();
}

function say(problem) {
  wrong.textContent = problem;
  input.ariaInvalid = problem ? "true" : null;
  if (problem) input.focus();
}

function counted() {
  count.textContent = t("{1} of 30", [...input.value].length);
}

input.addEventListener("input", () => {
  stop();
  counted();
  say("");
  keep({ name: input.value, asked: false });
});

ask.addEventListener("submit", (event) => {
  event.preventDefault(); // it would close the window
  if (!round) start();
});

function start() {
  const name = clean(input.value);
  if (!name) return say(t("Please write a name, or close this."));
  if (!fits(name)) return say(t("Please use only letters, numbers and simple signs, and no link."));
  say("");
  round = { left: MOST };
  showWaiting(t("It can take some minutes. You can close this window, but keep the page open."));
  keep({ asked: true });
  look(round, name);
}

function stop(why = "") {
  clearTimeout(round?.timer);
  round = null;
  showWaiting(why);
  if (tea) showBox();
}

// showWaiting shows whether questions are running, with a text below the button.
function showWaiting(why) {
  add.textContent = round ? t("Waiting for your tea…") : t("Add my name");
  add.ariaDisabled = round ? "true" : null;
  waits.textContent = why;
}

// look asks our bot once whether the payment is there.
async function look(mine, name) {
  const { coin, network, since } = tea;
  const first = mine.left === MOST;
  mine.left--;
  let status = 0, gift;
  try {
    const response = await fetch(BOT, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ name, coin, network, since }),
      signal: AbortSignal.timeout(30_000),
    });
    if (response.status === 200) gift = await response.json();
    status = response.status;
  } catch {} // no internet
  if (mine !== round) return; // somebody changed the name or the coin
  if (gift) return thank(name, gift);

  // It isn't there yet (202), or something is busy (429 and 503). Later, also a short problem is no
  // reason to stop.
  const goOn = [202, 429, 503].includes(status) || (!first && [0, 502].includes(status));
  if (goOn && mine.left > 0) {
    mine.timer = setTimeout(() => {
      if (document.hidden) mine.late = () => look(mine, name);
      else look(mine, name);
    }, AGAIN);
    return;
  }
  if (status !== 202) {
    stop();
    say(t("That didn't work. Your name is still here, so try it again in a minute."));
  } else if (since < seconds() - 3 * DAY) {
    stop(t("We can only find a tea from the last 3 days. If yours is older, tell us on Discord."));
  } else {
    stop(t("It isn't here yet. Your name is still here, so come back later."));
  }
}

// Most people send it with another app, so the page asks right away when they come back.
document.addEventListener("visibilitychange", () => {
  if (document.hidden || !round?.late) return;
  const late = round.late;
  round.late = null;
  late();
});

// thank says it in the window, or in the box if the window is closed.
function thank(name, { amount, coin }) {
  sent = `${tea.coin} ${tea.network}`;
  stop();
  keep(null);
  // The invisible signs keep a name from right to left in its place.
  thanked.textContent = t("Thank you, {1}!", `\u2068${name}\u2069`);
  arrived.textContent = t("Your {1} arrived. Your name comes next to it on the list when we have looked at it. That can take some hours.", `\u2068${amount} ${coin.toUpperCase()}\u2069`);
  if (dialog.open) return open();
  yours.hidden = false;
  more.hidden = true;
  title.textContent = thanked.textContent;
  text.textContent = arrived.textContent;
}

dialog.querySelector(".close").addEventListener("click", () => dialog.close());
document.getElementById("without")?.addEventListener("click", () => {
  forget();
  dialog.close();
});
more.addEventListener("click", open);
dialog.addEventListener("close", () => {
  // The button in the box is gone after the payment arrived, so the keyboard goes on from its place.
  if (yours.hidden && !document.activeElement.checkVisibility()) yours.parentElement.focus({ preventScroll: true });
});
showBox();
