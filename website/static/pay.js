// The page pay/: it opens in the browser of a wallet app, and asks the wallet for one payment. Its link says
// which one, like #polygon-usdt-0.248859. Everything else is in the page (pay.go), also where the money
// goes. Nothing happens before somebody presses the button.
import { t } from "./texts.js";
import { allowed, ask, LIMITS, okxLink } from "./wallet.js";

const [title, tea, price, to, form, button, problem, okx, sent, away] =
  ["title", "tea", "price", "to", "ask", "button", "problem", "okx", "sent", "away"].map((id) => document.getElementById(id));
// The invisible signs keep an amount in its place in a language from right to left.
const apart = (text) => `\u2068${text}\u2069`;

// After a question to the wallet, the link starts with "asked-" or "sent-". So the page knows it after it
// loads again, and nobody pays twice by accident. The page doesn't save it anywhere else.
const [, state = "", id, amount] = /^#(asked-|sent-)?([a-z]+-[a-z]+)-(\d[\d.]*)$/.exec(location.hash) ?? [];
let asked = state === "asked-"; // and maybe it was sent
let written;
function write(now) {
  written = now;
  history.replaceState(null, "", `#${now}${id}-${amount}`);
  for (const link of document.querySelectorAll(".languages a")) link.hash = location.hash; // the same tea in another language
}

const box = [...document.querySelectorAll("[data-pay]")].find((one) => one.dataset.pay === id);
const { coin, short, network, chain, token, decimals } = box?.dataset ?? {};
const units = box && allowed(coin, amount, Number(decimals));

if (!id) wrong(t("This link isn't complete, so there is nothing to pay."));
else if (!box) wrong(t("We don't take this coin on this network."));
else if (units === null) wrong(t("The amount must be a number from {1} to {2}.", ...LIMITS[coin].map((limit) => apart(`${limit}\u00a0${short}`))));
else {
  write(state);
  box.hidden = tea.hidden = false;
  const [number, unit] = price.children;
  [number.textContent, unit.textContent] = [amount, short];
  price.classList.toggle("long", amount.length > 9);
  price.classList.toggle("longer", amount.length > 14);
  if (state === "sent-") {
    done();
  } else {
    if (asked) tell(look());
    ready();
  }
}

function wrong(text) {
  tell(text);
  away.hidden = false;
}

function tell(text) {
  problem.textContent = text;
  problem.hidden = !text;
}

function look() {
  return t("Look in your wallet first. Only try again if the payment isn't there.");
}

// ready shows the button. It isn't yellow any more if the payment can be on its way.
function ready() {
  form.hidden = button.disabled = false;
  button.classList.toggle("again", asked);
  button.textContent = asked ? t("Try again") : t("Pay {1}", apart(`${amount} ${short}`));
}

function done() {
  form.remove(); // with its button
  tell("");
  title.textContent = t("Sent. Oopsie looks for your tea.");
  sent.hidden = false;
  document.querySelector(".face").dataset.mood = "found";
  title.focus();
}

button.addEventListener("click", async () => {
  if (button.disabled) return;
  const wallet = [window.okxwallet, window.ethereum].find((one) => typeof one?.request === "function");
  if (!wallet) {
    form.hidden = true;
    okx.href = okxLink(location.href);
    okx.hidden = false;
    return tell(t("This browser has no wallet. Open the page in the OKX app."));
  }
  button.disabled = true; // a second click does nothing
  tell(t("Look in your wallet, and say yes or no there."));
  // The address is the one that people see here.
  const answer = await ask(wallet, { chain, units, to: to.textContent, token: coin === "eth" ? null : token }, () => write("asked-"));
  if (answer === "sent") {
    write("sent-");
    return done();
  }
  // The other question that waits can be this same payment, from before the page loaded again.
  asked ||= answer === "unsure" || (answer === "waits" && written === "asked-");
  write(asked ? "asked-" : "");
  tell({
    no: asked ? look() : t("You said no, so nothing was sent."),
    waits: t("Your wallet has another question open. Answer that one first."),
    network: t("Your wallet isn't on {1}. Choose it there, and try again.", apart(network)),
    money: t("Your wallet doesn't have enough for the tea and the fee."),
    failed: asked ? look() : t("That didn't work, and nothing was sent. Try it again."),
    unsure: look(),
  }[answer]);
  ready();
  button.focus({ preventScroll: true });
});

// Another link can open in the same tab. "Skip to the content" is only a place on this page.
addEventListener("hashchange", () => {
  if (location.hash === "#main" && written !== undefined) write(written);
  else location.reload();
});
