// The thank-you list. The build writes it into the page, and a new name would need a new build. So this
// script asks our bot (bot/thanks.js) for the newest one, and shows that. If the bot doesn't answer, or says
// something strange, the list of the build stays.
//
// The answer has texts from strangers: they only go into the page as text, and only an ID that looks like one
// gets into a link. Every word, picture and price comes from the page itself.
import { cupOf, much, stable } from "./cups.js";
import { fits } from "./names.js";
import { pageLinks } from "./pages.js";
import { t } from "./texts.js";

const BOT = "https://mcp.oopsdex.com/teas";
const MOST = 200; // like in internal/gifts
const ID = /^(0x)?[0-9A-Za-z]{64,88}$/; // like in website/thanks.go
const MONTHS = [
  (day) => t("{1} January", day), (day) => t("{1} February", day), (day) => t("{1} March", day), (day) => t("{1} April", day),
  (day) => t("{1} May", day), (day) => t("{1} June", day), (day) => t("{1} July", day), (day) => t("{1} August", day),
  (day) => t("{1} September", day), (day) => t("{1} October", day), (day) => t("{1} November", day), (day) => t("{1} December", day),
];

const TEAS = { "#cup": () => t("bought a small tea"), "#tray": () => t("bought 4 teas"), "#mug": () => t("bought a mug"), "#teapot": () => t("bought a teapot") };

const list = document.getElementById("teas"), pages = document.getElementById("pages");

// good says whether this is a tea like { id, coin, network, amount, time, name }.
const good = (tea) => tea !== null && typeof tea === "object" && [tea.id, tea.coin, tea.network, tea.amount].every((text) => typeof text === "string")
  && ID.test(tea.id) && /^\d{1,30}(\.\d{1,18})?$/.test(tea.amount)
  && Number.isSafeInteger(tea.time) && tea.time > 0 && tea.time < 1e11 && (tea.name === undefined || (typeof tea.name === "string" && fits(tea.name)));

const key = (tea) => `${tea.coin} ${tea.id}`;
const coinOf = ({ coin }) => [...document.querySelectorAll('[name="coin"]')].find((one) => one.value === coin);
// networksOf returns where this page takes the coin. Each one has its name, and the address of a public page.
const networksOf = ({ coin }) => [...document.querySelectorAll("[data-pay]")].filter((one) => one.dataset.pay.startsWith(`${coin} `));
const networkOf = (tea) => networksOf(tea).find((one) => one.dataset.pay === `${tea.coin} ${tea.network}`);

// row makes the same as donate.html for one tea.
function row(tea) {
  const { coin, amount } = tea, label = coinOf(tea).parentElement;
  const drinks = [...document.querySelectorAll('[name="teas"]')].map((choice) => ({ price: choice.value, cup: choice.parentElement.querySelector("use").getAttribute("href") }));
  const cup = cupOf(stable(coin) ? Number(amount) : 0, drinks);
  const at = new Date(tea.time * 1000), year = at.getUTCFullYear();
  const day = MONTHS[at.getUTCMonth()](at.getUTCDate()) + (year === new Date().getUTCFullYear() ? "" : ` ${year}`);
  const one = document.getElementById("tea").content.firstElementChild.cloneNode(true);
  const [name, what, when, sum] = one.querySelectorAll("b, span"), link = one.querySelector("a"), logo = one.querySelector("img");
  one.dataset.tea = key(tea);
  one.querySelector("use").setAttribute("href", cup);
  name.textContent = tea.name || t("Somebody");
  what.textContent = TEAS[cup]();
  when.textContent = networksOf(tea).length > 1 ? `${day}, ${networkOf(tea).dataset.name}` : day;
  logo.setAttribute("src", label.querySelector("img").getAttribute("src"));
  logo.after(`${much(coin, amount)} `);
  sum.querySelector("small").textContent = label.querySelector("span").textContent;
  link.href = networkOf(tea).dataset.explorer + tea.id;
  link.textContent = t("See the payment");
  return one;
}

// newest returns the teas of an answer, or nothing if it is strange.
function newest({ teas, checked }) {
  if (!Number.isSafeInteger(checked) || !Array.isArray(teas) || teas.length > MOST || !teas.every(good)) return null;
  return teas.filter((tea) => coinOf(tea) && networkOf(tea)); // we could stop taking a coin one day
}

// rowsOf makes the new list. The page and the bot both say when a build looked for payments the last time. If the
// page is newer, only the names count that no build has yet: for everything else, the build is right.
function rowsOf(teas, checked) {
  if (checked >= Number(list.dataset.checked)) return teas.map(row);
  return [...list.children].map((old) => {
    const tea = teas.find((one) => one.fresh === true && key(one) === old.dataset.tea);
    return tea ? row(tea) : old;
  });
}

// fill adds the gifts that are newer than this page to the glass. Only a build knows the price of a coin like
// Bitcoin, so that one waits for it.
const goal = document.getElementById("goal");
const built = new Set([...list.children].map((one) => one.dataset.tea));
function fill(teas) {
  const added = teas.filter((tea) => stable(tea.coin) && !built.has(key(tea))).reduce((sum, { coin, amount }) => sum + Number(much(coin, amount)), 0);
  const most = Number(goal.dataset.goal), sum = Number(goal.dataset.raised) + added;
  goal.querySelector("h2").textContent = t("${1} of ${2}", Math.floor(sum + 0.005), most);
  const share = sum > 0 ? Math.min(1, Math.max(0.12, sum / most)) : 0; // like Level in website/thanks.go
  for (const tea of goal.querySelectorAll("rect")) tea.setAttribute("y", (108 - 84 * share).toFixed(1));
}

const plain = (one) => one.outerHTML.replace(/ hidden=""/, "").replace(/\s+/g, " ").replaceAll("> <", "><");

// live shows the newest list, and returns its teas, or nothing.
export async function live() {
  let teas, rows;
  try {
    const response = await fetch(BOT, { credentials: "omit", referrerPolicy: "no-referrer", signal: AbortSignal.timeout(10_000) });
    const answer = response.ok ? await response.json() : {};
    teas = newest(answer);
    rows = teas && rowsOf(teas, answer.checked);
    if (teas && answer.checked >= Number(list.dataset.checked)) fill(teas);
  } catch {} // no internet, or no JSON
  if (!rows || rows.map(plain).join() === [...list.children].map(plain).join()) return teas;
  const link = list.contains(document.activeElement) && document.activeElement.href;
  list.replaceChildren(...rows);
  document.getElementById("nobody").hidden = rows.length > 0;
  for (const part of document.querySelectorAll("#far, #teas, #unnamed")) part.hidden = rows.length === 0;
  turn();
  if (link) [...list.querySelectorAll("a")].find((one) => one.href === link)?.focus({ preventScroll: true });
  return teas;
}

// turn shows five at a time. Without this script, all of them are shown.
function turn() {
  const teas = [...list.children], most = Math.max(1, Math.ceil(teas.length / 5));
  const page = Math.min(most, Math.max(1, parseInt(new URLSearchParams(location.search).get("page"), 10) || 1));
  teas.forEach((tea, i) => { tea.hidden = Math.floor(i / 5) + 1 !== page; });
  pages.hidden = most === 1;
  pages.replaceChildren(...pageLinks(page, most, (number) => (number > 1 ? `?page=${number}#thanks` : "?#thanks")));
}

pages.addEventListener("click", (event) => {
  const link = event.target.closest("a");
  if (!link || event.ctrlKey || event.metaKey || event.shiftKey) return; // a new tab
  event.preventDefault();
  history.pushState(null, "", link.href);
  turn();
  pages.querySelector("[aria-current]").focus({ preventScroll: true });
  document.getElementById("thanks").scrollIntoView();
});
addEventListener("popstate", turn);
turn();
live();
