// The window for the name of somebody who sent a tea, and the box that opens it again. It doesn't
// need to know anything about the page around it: another script calls askName. Our bot gets the name
// (bot/tea.js), and finds the payment and its amount itself.
import { clean, fits } from "./names.js";
import { t } from "./texts.js";

const BOT = "https://oopsdex-mcp.ultradevx.dev/tea";
const DAYS = 30 * 24 * 60 * 60; // so long, this browser keeps what somebody wrote
export const seconds = () => Math.floor(Date.now() / 1000);

const [dialog, ask, input, count, wrong, done, thanked, yours] =
  ["name", "ask", "nick", "count", "wrong", "done", "thanked", "yours"].map((id) => document.getElementById(id));
const add = ask.querySelector("button:not([type])");
let busy = false;
let sent = ""; // the tea that got its name since the page was opened

// tea is what this browser keeps until the name was sent, like
// { coin: "usdc", network: "solana", since: 1798718400, name: "Sara" }.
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
  yours.querySelector("p").textContent = tea?.name ? t("We kept what you wrote. You can do it today or later.") : t("You can do it today or later.");
}

// paying remembers a tea that somebody probably sends now. since is a time in seconds: the payment
// comes later than that. If there is a time already, it stays, because the first one is right.
export function paying({ coin, network, since }) {
  sent = "";
  keep({ coin, network, since: tea?.since ?? since });
}

// askName opens the window for this tea. If it just got its name, the window says thanks again.
export function askName({ coin, network, since }) {
  if (tea || sent !== `${coin} ${network}`) paying({ coin, network, since });
  open();
}

function open() {
  ask.hidden = !tea;
  done.hidden = Boolean(tea);
  dialog.setAttribute("aria-labelledby", tea ? "asks" : "thanked");
  if (!dialog.open) dialog.showModal();
  if (!tea) return thanked.focus();
  input.value = tea.name;
  counted();
  if (!busy) say("");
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
  counted();
  say("");
  keep({ name: input.value });
});

ask.addEventListener("submit", async (event) => {
  event.preventDefault(); // it would close the window
  if (busy) return;
  const name = clean(input.value);
  if (!name) return say(t("Please write a name, or close this."));
  if (!fits(name)) return say(t("Please use only letters, numbers and simple signs, and no link."));
  say("");
  busy = true;
  add.textContent = t("Sending…");
  const { coin, network, since } = tea;
  try {
    const response = await fetch(BOT, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ name, coin, network, since }),
      signal: AbortSignal.timeout(20_000),
    });
    if (!response.ok) throw new Error(response.status);
    sent = `${coin} ${network}`;
    keep(null);
    // The invisible signs keep a name from right to left in its place.
    thanked.textContent = t("Thank you, {1}!", `\u2068${name}\u2069`);
    if (dialog.open) open();
  } catch {
    say(t("That didn't work. Your name is still here, so try it again in a minute."));
  }
  busy = false;
  add.textContent = t("Add my name");
});

document.getElementById("without").addEventListener("click", () => {
  keep(null);
  dialog.close();
});
dialog.querySelector(".close").addEventListener("click", () => dialog.close());
yours.querySelector("button").addEventListener("click", open);
dialog.addEventListener("close", () => {
  // The button in the box is gone after the name was sent, so the keyboard goes on from its place.
  if (yours.hidden && !document.activeElement.checkVisibility()) yours.parentElement.focus({ preventScroll: true });
});
showBox();
