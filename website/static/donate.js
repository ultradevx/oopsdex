// The page donate/: shows the address of the coin and network that somebody chose, and copies it.
// Oopsie looks at the choice, and the glass of tea gets full. Every address is already in the page.
// tea.js asks for the name of somebody who sent a tea.
import { pageLinks } from "./pages.js";
import { askName, paying, seconds, tea } from "./tea.js";
import { t } from "./texts.js";

const [scene, form, button, copied] = ["scene", "gift", "copy", "copied"].map((id) => document.getElementById(id));
const chosen = (name) => form.querySelector(`input[name="${name}"]:checked`);
let address, timer;
let current; // like { coin: "usdc", network: "solana" }

function show() {
  const coin = chosen("coin").value;
  for (const box of form.querySelectorAll("[data-coin]")) box.hidden = box.dataset.coin !== coin;
  const pays = [...form.querySelectorAll("[data-pay]")];
  const network = chosen(coin)?.value; // a coin with only one network has no choice
  const pay = pays.find((box) => box.dataset.pay === `${coin} ${network}`) ?? pays.find((box) => box.dataset.pay.startsWith(`${coin} `));
  for (const box of pays) box.hidden = box !== pay;
  current = { coin, network: pay.dataset.pay.split(" ")[1] };
  for (const box of form.querySelectorAll("[data-address]")) {
    box.hidden = box.dataset.address !== pay.dataset.wallet;
    if (!box.hidden) address = box.querySelector("code").textContent;
  }
  clearTimeout(timer);
  button.textContent = t("Copy address");
  copied.textContent = "";
  scene.classList.remove("happy");
}

function look(input) {
  const [face, to] = [scene.querySelector(".oopsie"), input.parentElement].map((part) => part.getBoundingClientRect());
  const way = (to.left + to.width / 2 - face.left - face.width / 2) / 12;
  scene.style.setProperty("--look", `${Math.max(-19, Math.min(19, way))}px`);
}

form.addEventListener("change", ({ target }) => {
  show();
  look(target);
  scene.style.setProperty("--empty", target.name === "coin" ? "34px" : "22px");
});
form.addEventListener("submit", (event) => event.preventDefault());

button.addEventListener("click", async () => {
  clearTimeout(timer);
  try {
    await navigator.clipboard.writeText(address);
  } catch {
    copied.textContent = t("Your browser didn't allow it. Select the address and copy it.");
    return;
  }
  button.textContent = t("Copied. Thank you!");
  copied.textContent = t("Compare it after you paste it, because some malware changes a copied address.");
  scene.classList.add("happy");
  paying({ ...current, since: seconds() });
  if (scene.getBoundingClientRect().top < 0) {
    scene.scrollIntoView({ behavior: matchMedia("(prefers-reduced-motion: reduce)").matches ? "auto" : "smooth" });
  }
  timer = setTimeout(() => { button.textContent = t("Copy address"); }, 4000);
});

const opened = seconds();
document.getElementById("sent").addEventListener("click", () => {
  // Somebody who scanned the code can have paid before opening the page again.
  askName({ ...current, since: opened - 30 * 60 });
});

// Whoever comes back sees the coin and network from the last time.
for (const choice of form.querySelectorAll("input")) {
  if (choice.value === tea?.coin || (choice.name === tea?.coin && choice.value === tea.network)) choice.checked = true;
}
show();
look(chosen("coin"));

// The thank-you list, five at a time. Without this script, all of it is shown.
const pages = document.getElementById("pages");
if (pages) {
  const teas = [...document.querySelectorAll(".teas li")];
  const last = Math.ceil(teas.length / 5);
  const address = (number) => number > 1 ? `?page=${number}#thanks` : "?#thanks";
  const turn = () => {
    const page = Math.min(last, Math.max(1, parseInt(new URLSearchParams(location.search).get("page"), 10) || 1));
    teas.forEach((tea, i) => { tea.hidden = Math.floor(i / 5) + 1 !== page; });
    pages.hidden = last === 1;
    pages.replaceChildren(...pageLinks(page, last, address));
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
