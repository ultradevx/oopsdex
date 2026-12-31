// The page donate/: somebody chooses a coin, and the window asks how much, and shows the address.
// Oopsie looks at the coin, and the glass of tea gets full. Every address is already in the page.
// tea.js asks for the name of somebody who sent a tea.
import { pageLinks } from "./pages.js";
import { askName, paying, seconds, tea } from "./tea.js";
import { t } from "./texts.js";

const [scene, form, dialog, amount, dollars, odd, send, sum, fee, copy, copied] =
  ["scene", "gift", "pay", "amount", "dollars", "odd", "send", "sum", "fee", "copy", "copied"].map((id) => document.getElementById(id));
const chosen = (name) => document.querySelector(`input[name="${name}"]:checked`);
const opened = seconds();
const least = amount.elements.teas[0].value; // the price of one tea
let address, timer;
let current; // like { coin: "usdc", network: "solana" }

// show puts the coin, its network, its address and the amount into the second step.
function show() {
  const coin = chosen("coin");
  const pays = [...send.querySelectorAll("[data-pay]")];
  const network = chosen(coin.value)?.value; // a coin with only one network has no choice
  const pay = pays.find((box) => box.dataset.pay === `${coin.value} ${network}`) ?? pays.find((box) => box.dataset.pay.startsWith(`${coin.value} `));
  for (const box of pays) box.hidden = box !== pay;
  current = { coin: coin.value, network: pay.dataset.pay.split(" ")[1] };
  for (const box of send.querySelectorAll("[data-coin]")) box.hidden = box.dataset.coin !== coin.value;
  for (const box of send.querySelectorAll("[data-address]")) {
    box.hidden = box.dataset.address !== pay.dataset.wallet;
    if (!box.hidden) address = box.querySelector("code").textContent;
  }
  const picture = coin.parentElement.querySelector("img").cloneNode();
  const name = coin.parentElement.textContent.trim();
  const much = read(dollars.value);
  sum.replaceChildren(picture, "stable" in coin.dataset ? t("Send {1} {2}", much, name) : t("Send ${1} in {2}", much, name));
  fee.hidden = "low" in pay.dataset || much >= 5;
  fee.textContent = t("The fee for {1} can be higher than your tea. USDT on Solana costs less.", name);
  clearTimeout(timer);
  copy.textContent = t("Copy address");
  copied.textContent = "";
  scene.classList.remove("happy");
}

// read gives the number that somebody wrote, also with a comma or with Arabic numbers, or NaN.
function read(text) {
  const plain = text.replace(/[\u0660-\u0669\u06f0-\u06f9]/g, (digit) => digit.charCodeAt(0) & 15).replace(/[,\u066b]/, ".").replace(/[\s$]/g, "");
  return /^\d{1,6}(\.\d{0,2})?$/.test(plain) ? Number(plain) : NaN;
}

function look(input) {
  const [face, to] = [scene.querySelector(".oopsie"), input.parentElement].map((part) => part.getBoundingClientRect());
  const way = (to.left + to.width / 2 - face.left - face.width / 2) / 12;
  scene.style.setProperty("--look", `${Math.max(-19, Math.min(19, way))}px`);
}

form.addEventListener("change", ({ target }) => {
  show();
  look(target);
  scene.style.setProperty("--empty", "22px");
});
form.addEventListener("submit", (event) => {
  event.preventDefault();
  dialog.showModal(); // it still has the step from the last time
  (send.hidden ? chosen("teas") ?? dollars : sum).focus();
});

function step(next) {
  amount.hidden = next === send;
  send.hidden = next === amount;
  dialog.setAttribute("aria-labelledby", next === send ? "sum" : "how");
  if (dialog.open) next.querySelector("h2").focus();
  dialog.scrollTop = 0;
}

amount.addEventListener("change", ({ target }) => {
  if (target.name !== "teas") return;
  dollars.value = target.value;
  problem("");
});
dollars.addEventListener("input", () => {
  for (const choice of amount.elements.teas) choice.checked = Number(choice.value) === read(dollars.value);
  problem("");
});
amount.addEventListener("submit", (event) => {
  event.preventDefault();
  const much = read(dollars.value);
  if (Number.isNaN(much)) return problem(t("Please write only a number, like 10."));
  if (much < Number(least)) return problem(t("Please write at least {1}.", least));
  show();
  step(send);
});

function problem(text) {
  odd.textContent = text;
  dollars.ariaInvalid = text ? "true" : null;
  if (text) dollars.focus();
}

send.addEventListener("change", ({ target }) => {
  const [box, picked] = [target.closest("details"), target.parentElement];
  const line = box.querySelector("summary");
  line.querySelector("img").src = picked.querySelector("img").src;
  line.querySelector("b").textContent = picked.querySelector("b").firstChild.textContent;
  line.querySelector("small").hidden = !picked.querySelector(".low");
  show();
});
// The arrow keys go from one network to the next, so only a click or Enter closes the list.
send.addEventListener("click", ({ target, detail }) => {
  if (detail && target.type === "radio") target.closest("details").open = false;
});
send.addEventListener("keydown", (event) => {
  if (event.key !== "Enter" || event.target.type !== "radio") return;
  const box = event.target.closest("details");
  box.open = false;
  box.querySelector("summary").focus();
});

copy.addEventListener("click", async () => {
  clearTimeout(timer);
  paying({ ...current, since: seconds() });
  try {
    await navigator.clipboard.writeText(address);
  } catch {
    copied.textContent = t("Your browser didn't allow it. Select the address and copy it.");
    return;
  }
  copy.textContent = t("Copied");
  copied.textContent = t("Compare it after you paste it, because some malware changes a copied address.");
  scene.classList.add("happy");
  timer = setTimeout(() => { copy.textContent = t("Copy address"); }, 4000);
});
document.getElementById("back").addEventListener("click", () => step(amount));
dialog.querySelector(".close").addEventListener("click", () => dialog.close());

const last = document.getElementById("name");
document.getElementById("sent").addEventListener("click", () => {
  dialog.close();
  step(amount);
  last.classList.add("third");
  // Somebody who scanned the code can have paid before opening the page again.
  askName({ ...current, since: opened - 30 * 60 });
});
last.addEventListener("close", () => {
  last.classList.remove("third");
  // The button that opened it is in the other window, which is closed now.
  if (!document.activeElement?.closest("main, #thanks")) form.querySelector("button").focus({ preventScroll: true });
});

// Whoever comes back sees the coin and network from the last time.
for (const choice of document.querySelectorAll('[name="coin"], #send input')) {
  if (choice.value === tea?.coin || (choice.name === tea?.coin && choice.value === tea.network)) choice.click();
}
dollars.value ||= chosen("teas").value;
show();
look(chosen("coin"));

// The thank-you list, five at a time. Without this script, all of it is shown.
const pages = document.getElementById("pages");
if (pages) {
  const teas = [...document.querySelectorAll(".teas li")];
  const most = Math.ceil(teas.length / 5);
  const address = (number) => number > 1 ? `?page=${number}#thanks` : "?#thanks";
  const turn = () => {
    const page = Math.min(most, Math.max(1, parseInt(new URLSearchParams(location.search).get("page"), 10) || 1));
    teas.forEach((tea, i) => { tea.hidden = Math.floor(i / 5) + 1 !== page; });
    pages.hidden = most === 1;
    pages.replaceChildren(...pageLinks(page, most, address));
  };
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
}
