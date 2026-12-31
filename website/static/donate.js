// The page donate/: shows the address of the coin and network that somebody chose, and copies it.
// Oopsie looks at the choice, and the glass of tea gets full. Every address is already in the page.
import { t } from "./texts.js";

const [scene, form, button, copied] = ["scene", "gift", "copy", "copied"].map((id) => document.getElementById(id));
const chosen = (name) => form.querySelector(`input[name="${name}"]:checked`);
let address, timer;

function show() {
  const coin = chosen("coin").value;
  for (const box of form.querySelectorAll("[data-coin]")) box.hidden = box.dataset.coin !== coin;
  const pays = [...form.querySelectorAll("[data-pay]")];
  const network = chosen(coin)?.value; // a coin with only one network has no choice
  const pay = pays.find((box) => box.dataset.pay === `${coin} ${network}`) ?? pays.find((box) => box.dataset.pay.startsWith(`${coin} `));
  for (const box of pays) box.hidden = box !== pay;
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
  scene.style.setProperty("--empty", target.name === "coin" ? "95px" : "65px");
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
  if (scene.getBoundingClientRect().top < 0) {
    scene.scrollIntoView({ behavior: matchMedia("(prefers-reduced-motion: reduce)").matches ? "auto" : "smooth" });
  }
  timer = setTimeout(() => { button.textContent = t("Copy address"); }, 4000);
});

show();
look(chosen("coin"));
