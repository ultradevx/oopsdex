// The page donate/: somebody chooses a tea, and the window asks how to pay and for the name, and
// shows what to send. Every address is already in the page. tea.js gets the exact amount, and looks
// for the payment. After "I sent it", the last step shows how far the tea is. Oopsie looks at what
// somebody chooses, and is happy when the tea arrives.
import { clean, fits } from "./names.js";
import { also, forget, order, paid, tea, watch } from "./tea.js";
import { live } from "./teas.js"; // the thank-you list
import { t } from "./texts.js";

const [scene, form, dialog, method, own, dollars, odd, ask, nick, count, wrong, send, sum, exact, fee, copied, much, again, other, token, whole, roll, differs, real, unit, off, after, thanked, arrived, way, ready, discord, retry, yours] =
  ["scene", "gift", "pay", "method", "own", "dollars", "odd", "ask", "nick", "count", "wrong", "send", "sum", "exact", "fee", "copied", "much", "again", "other", "token", "whole", "roll", "differs", "real", "unit", "off", "after", "thanked", "arrived", "way", "ready", "discord", "retry", "yours"].map((id) => document.getElementById(id));
const steps = [method, ask, send, after, differs];
const chosen = (name) => document.querySelector(`input[name="${name}"]:checked`);
const { least } = dollars.dataset; // nobody can give less
const DIGITS = { btc: 2, eth: 3, sol: 4, usdt: 4, usdc: 4 }; // so many at the end are for one person, like in bot/amount.js
// The invisible signs keep a name or an amount in its place in a language from right to left.
const apart = (text) => `\u2068${text}\u2069`;
let address, timer, toCopy;
let name = ""; // for the list, or nothing
// The dollars somebody wants to give. Not from the field: Safari empties it when somebody comes back from another page.
let price = NaN;
let here = false, found = null; // the payment is there, and which one it was

// show puts the coin, its network and its address into the last step, and returns what somebody
// wants to send.
function show() {
  const coin = chosen("coin");
  const pays = [...send.querySelectorAll("[data-pay]")];
  const network = chosen(coin.value)?.value; // a coin with only one network has no choice
  const pay = pays.find((box) => box.dataset.pay === `${coin.value} ${network}`) ?? pays.find((box) => box.dataset.pay.startsWith(`${coin.value} `));
  for (const box of pays) box.hidden = box !== pay;
  for (const box of send.querySelectorAll("[data-coin]")) box.hidden = box.dataset.coin !== coin.value;
  for (const code of send.querySelectorAll("[data-qr]")) code.hidden = code.dataset.qr !== pay.dataset.wallet;
  for (const code of send.querySelectorAll("[data-address]")) {
    code.hidden = code.dataset.address !== pay.dataset.wallet;
    if (!code.hidden) address = code.textContent;
  }
  for (const part of send.querySelectorAll("[data-short]")) part.hidden = part.dataset.short !== pay.dataset.wallet;
  const short = coin.parentElement.querySelector("span").textContent;
  token.src = coin.parentElement.querySelector("img").src;
  fee.hidden = "low" in pay.dataset || price >= 5;
  fee.textContent = t("The fee for {1} can be higher than your tea. USDT on Solana costs less.", short);
  say(copied, "");
  scene.classList.remove("happy");
  return { short, price, pay, stable: "stable" in coin.dataset, wish: { name, coin: coin.value, network: pay.dataset.pay.split(" ")[1], dollars: String(price) } };
}

// drink shows the chosen tea in the last step. For another amount, it is the largest tea that fits. With
// "more", our bot had to ask for more dollars than that, because the coin can't be sent in such small parts.
function drink(short, price, network, more = false) {
  const box = send.querySelector("[data-coin]:not([hidden]) .buy");
  const teas = [...form.elements.teas], tea = teas.findLast((one) => Number(one.value) <= price) ?? teas[0];
  box.querySelector("use").setAttribute("href", tea.parentElement.querySelector("use").getAttribute("href"));
  box.querySelector("b").textContent = Number(tea.value) === price ? tea.parentElement.querySelector("b").textContent : t("Your tea");
  box.querySelector("small").textContent = more ? t("The smallest amount of {1} that works", short)
    : t("${1} in {2}, on {3}", money(price), short, network);
}

// title says in the last step what to send. An exact amount is large, with a button that copies it.
function title(text, amount, short, own = false) {
  toCopy = amount;
  much.hidden = !amount;
  sum.ariaLabel = amount ? text : null;
  if (!amount) return sum.replaceChildren(text);
  // The line below the last digits shows which ones are only for this person.
  const mine = amount.length - (own ? DIGITS[short.toLowerCase()] : 0);
  const [number, digits] = [document.createElement("b"), document.createElement("em")];
  digits.textContent = amount.slice(mine);
  number.append(amount.slice(0, mine), ...(own ? [digits] : []));
  number.classList.toggle("long", amount.length > 9);
  sum.replaceChildren(number);
}

function say(line, text) {
  line.textContent = text;
  line.hidden = !text;
}

// prepare fills the last step. A name needs an exact amount from our bot, which can take a moment.
async function prepare() {
  const { short, price, pay, stable, wish } = show();
  drink(short, price, pay.dataset.name);
  // Without a name, a dollar is one coin, or our page doesn't know how much it is.
  const round = (text = "") => {
    if (stable) title(t("Send {1} {2}", price, short), String(price), short);
    else title(t("Send ${1} in {2}", money(price), short));
    say(exact, text);
  };
  again.hidden = true;
  unit.textContent = short;
  say(exact, "");
  if (!name) {
    forget();
    showBox();
    return round();
  }
  // After a change, the old amount and its code must not stay next to the new address.
  const answer = order(wish);
  if (!tea) title(t("One moment…"));
  send.classList.toggle("busy", !tea);
  const works = await answer;
  if (works === undefined) return;
  send.classList.remove("busy");
  showBox();
  if (!works) {
    round(t("We can't give {1} an exact amount right now. Try it again, or send it without a name.", apart(name)));
    again.hidden = false;
    return;
  }
  drink(short, price, pay.dataset.name, tea.least);
  title(t("Send {1} {2}", tea.amount, short), tea.amount, short, true);
  say(exact, t("The last digits are yours, {1}.", apart(name)));
  watch(tell);
}

// tell hears from tea.js how the search for the payment goes.
function tell(state, gift) {
  if (state === "old") step(method);
  else progress(state);
  if (state === "here") {
    scene.classList.add("happy");
    dialog.classList.add("happy");
    if (after.hidden) step(after);
    found = gift;
    listed(gift);
  }
  showBox(state === "here" && !dialog.open);
}

// progress fills the last step: "waiting" and "later" while our bot looks for the payment, "alone" if it can't,
// "here" when it found it, and "listed" when the name is on the list. It never says more than we know.
function progress(state) {
  here = state === "here" || state === "listed";
  const [, second, third] = way.children;
  const line = (one, kind, text, more) => {
    one.className = kind;
    if (kind === "now") one.ariaCurrent = "step";
    else one.removeAttribute("aria-current");
    const small = document.createElement("small");
    small.textContent = more ?? "";
    one.lastElementChild.replaceChildren(text, ...(more ? [small] : []));
  };
  retry.hidden = state !== "later";
  other.hidden = here || !tea;
  document.getElementById("address").hidden = here;
  ready.textContent = here ? t("Show me the list") : t("Done");
  discord.textContent = here ? t("See it on Discord") : t("Open our Discord");
  const list = t("It's on the list, and on our Discord");
  if (here) {
    thanked.textContent = t("Your tea is here!");
    arrived.textContent = state === "listed" ? t("Thank you! Your name is on the list now.") : t("Thank you! It's on the list in a moment.");
    line(second, "ok", t("We found your payment"));
    if (state === "listed") line(third, "ok", list);
    else line(third, "ok", t("It's on its way to the list"), t("We look at the name before it's there and on our Discord."));
    return;
  }
  thanked.textContent = name ? t("Thank you, {1}!", apart(name)) : t("Thank you!");
  if (state === "alone") {
    arrived.textContent = name ? t("We don't know yet that this tea is from {1}. Tell us on Discord, and we add the name.", apart(name)) : t("You don't need this page any more.");
    line(second, "", t("We look for your payment"), t("Without an exact amount, this page can't see it."));
    line(third, "", list, t("Usually within some hours"));
    return;
  }
  arrived.textContent = tea.sent ? t("We look for {1}.", apart(`${tea.sent} ${tea.coin.toUpperCase()}`)) : t("Oopsie is waiting for your tea now.");
  if (state === "later") line(second, "", t("We look for your payment"), t("It isn't here yet. You can close this page, because we look for it for 3 days."));
  else line(second, "now", t("We look for your payment"), t("An exchange can take some minutes"));
  line(third, "", list, t("Usually within 20 minutes"));
}

// listed looks for the tea on the list, until it is there with its name. Then we have said yes to it.
async function listed(gift, left = 30) {
  const same = (one) => one.name === gift.name && one.coin === gift.coin && one.network === gift.network
    && Math.abs(gift.amount - one.amount) < 1e-6 && one.time > gift.since - 60 * 60;
  if (!document.hidden && (await live())?.some(same)) {
    if (!here || found !== gift) return; // it was the last one, and now there is another
    progress("listed");
    if (!yours.hidden && !tea) showBox(true);
  } else if (left > 0) setTimeout(() => listed(gift, left - 1), 30_000);
}

// showBox is for a tea that isn't there yet, when the window is closed. Or it says thanks.
function showBox(thanks = false) {
  const [head, text, button] = yours.children;
  yours.hidden = !tea && !thanks;
  button.hidden = thanks;
  if (thanks) [head.textContent, text.textContent] = [thanked.textContent, arrived.textContent];
  else if (tea) [head.textContent, text.textContent] = [t("Your tea, {1}", apart(tea.name)), t("We look for {1}.", apart(`${tea.sent ?? tea.amount} ${tea.coin.toUpperCase()}`))];
}

// read gives the dollars that somebody wrote, also with a comma or with Arabic numbers, or NaN. "99,000" is
// 99000, because no amount of dollars has three digits behind the comma. "99.000" could be a mistake.
function read(text) {
  const number = plain(text.replace(/^([\s$]*\p{Nd}{1,2})[,\u066c](?=\p{Nd}{3}(?!\p{Nd}))/u, "$1"));
  return /^\d{1,5}(\.\d{0,2})?$/.test(number) ? Number(number) : NaN;
}

// money is like 5, 2.50 or 99,000. The large number that somebody copies stays without a comma, for the wallet.
function money(price) {
  return (Number.isInteger(price) ? String(price) : price.toFixed(2)).replace(/^\d{1,2}(?=\d{3}(\.|$))/, "$&,");
}

function plain(text) {
  return text.replace(/[\u0660-\u0669\u06f0-\u06f9]/g, (digit) => digit.charCodeAt(0) & 15).replace(/[,\u066b]/, ".").replace(/[\s$]/g, "");
}

function look(input) {
  const [face, to] = [scene.querySelector(".oopsie"), input.parentElement].map((part) => part.getBoundingClientRect());
  const way = (to.left + to.width / 2 - face.left - face.width / 2) / 12;
  scene.style.setProperty("--look", `${Math.max(-19, Math.min(19, way))}px`);
}

form.addEventListener("change", ({ target }) => {
  if (target.name !== "teas") return;
  scene.classList.remove("happy");
  look(target);
  dollars.value = target.value;
  problem("");
});
form.addEventListener("submit", (event) => {
  event.preventDefault();
  const wanted = read(dollars.value);
  if (Number.isNaN(wanted)) return problem(t("Please write only a number, like 10."));
  if (wanted < Number(least)) return problem(t("Please write at least {1}.", least));
  price = wanted;
  open();
});

// open shows the step from the last time. The coin can be another one now. If we don't wait for a tea any
// more, the next one starts.
function open() {
  if (!after.hidden && !tea) step(method);
  dialog.showModal();
  if (!send.hidden) prepare();
  if (!after.hidden) watch(tell);
  start();
}

function step(next) {
  for (const one of steps) one.hidden = one !== next;
  if (next !== after || !here) dialog.classList.remove("happy");
  dialog.setAttribute("aria-labelledby", next.querySelector("h2").id);
  roll.scrollTop = 0;
  if (dialog.open) start();
}

// start puts the keyboard where this step begins.
function start() {
  if (!method.hidden) chosen("coin").focus();
  else if (!ask.hidden) nick.focus();
  else if (!differs.hidden) real.focus();
  else steps.find((one) => !one.hidden).querySelector("h2").focus();
}

dollars.addEventListener("input", () => {
  for (const choice of form.elements.teas) choice.checked = Number(choice.value) === read(dollars.value);
  problem("");
});

function problem(text) {
  odd.textContent = text;
  dollars.ariaInvalid = text ? "true" : null;
  if (!text) return;
  own.open = true;
  dollars.focus();
}

method.addEventListener("submit", (event) => {
  event.preventDefault();
  step(ask);
});
document.getElementById("change").addEventListener("click", () => step(method));

nick.addEventListener("input", () => {
  counted();
  unfit("");
});
ask.addEventListener("submit", (event) => {
  event.preventDefault();
  name = clean(nick.value);
  if (!name) return unfit(t("Please write a name, or choose “Without a name”."));
  if (!fits(name)) return unfit(t("Please use only letters, numbers and simple signs, and no link."));
  step(send);
  prepare();
});
document.getElementById("without").addEventListener("click", () => {
  name = "";
  step(send);
  prepare();
});

function counted() {
  count.textContent = t("{1} of 30", [...nick.value].length);
}

function unfit(text) {
  wrong.textContent = text;
  nick.ariaInvalid = text ? "true" : null;
  if (text) nick.focus();
}

send.addEventListener("change", () => {
  if (dialog.open) prepare();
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

// copy saves a text, and its button says so for some seconds.
const where = document.getElementById("copy");
async function copy(button, text, hint) {
  clearTimeout(timer);
  reset();
  try {
    await navigator.clipboard.writeText(text);
  } catch {
    if (button === where) whole.hidden = false; // nobody can select the short one
    copied.classList.remove("unseen");
    return say(copied, t("Your browser didn't allow it. Select it and copy it."));
  }
  if (button === where) where.firstElementChild.textContent = t("Copied");
  else much.classList.add("done");
  say(copied, hint);
  copied.classList.toggle("unseen", button === much); // the button says it, and this is for a screen reader
  timer = setTimeout(reset, 4000);
}
function reset() {
  where.firstElementChild.textContent = t("Copy address");
  much.classList.remove("done");
}
where.addEventListener("click", () => copy(where, address, t("Compare it after you paste it, because some malware changes a copied address.")));
much.addEventListener("click", () => copy(much, toCopy, t("The amount is copied.")));
again.addEventListener("click", prepare);
other.addEventListener("click", () => step(differs));
differs.addEventListener("submit", (event) => {
  event.preventDefault();
  const sent = plain(real.value).replace(/\.$/, "");
  if (!/^\d{1,9}(\.\d{1,9})?$/.test(sent) || !Number(sent)) return missed(t("Please write only a number, like 10."));
  also(sent);
  paid(true);
  step(after);
  watch(tell);
});
real.addEventListener("input", () => missed(""));

function missed(text) {
  off.textContent = text;
  real.ariaInvalid = text ? "true" : null;
  if (text) real.focus();
}
document.getElementById("return").addEventListener("click", () => step(after));
document.getElementById("back").addEventListener("click", () => step(ask));
document.getElementById("paid").addEventListener("click", () => {
  paid(true);
  if (!tea) progress("alone"); // or tell filled it already
  step(after);
});
// Maybe the click was a mistake, and the address or the exact amount is needed again.
document.getElementById("address").addEventListener("click", () => {
  paid(false);
  if (tea?.sent) also();
  step(send);
  prepare();
});
retry.addEventListener("click", () => {
  watch(tell);
  ready.focus(); // this button is gone now
});
ready.addEventListener("click", () => {
  const list = here;
  dialog.close();
  if (!list) return;
  const thanks = document.getElementById("thanks");
  thanks.scrollIntoView();
  thanks.focus({ preventScroll: true });
});
dialog.querySelector(".close").addEventListener("click", () => dialog.close());
yours.querySelector("button").addEventListener("click", open);
dialog.addEventListener("close", () => {
  // The button in the box can be gone now.
  if (!document.activeElement?.checkVisibility() || document.activeElement === document.body) form.querySelector("button").focus({ preventScroll: true });
});

// Whoever comes back sees the same tea again, and we look for it.
if (tea) {
  [name, nick.value, dollars.value] = [tea.name, tea.name, tea.dollars];
  for (const choice of document.querySelectorAll('[name="coin"], #send input')) {
    if (choice.value === tea.coin || (choice.name === tea.coin && choice.value === tea.network)) choice.click();
  }
  price = Number(tea.dollars);
  for (const choice of form.elements.teas) choice.checked = Number(choice.value) === price;
  own.open = !chosen("teas");
  if (tea.paid || tea.sent) {
    step(after);
    watch(tell);
  } else {
    step(send);
    prepare();
  }
}
const fill = () => { dollars.value ||= Number.isNaN(price) ? (chosen("teas") ?? form.elements.teas[0]).value : String(price); };
fill();
addEventListener("pageshow", ({ persisted }) => {
  if (persisted) fill();
});
counted();
look(chosen("teas") ?? form.elements.teas[0]);
