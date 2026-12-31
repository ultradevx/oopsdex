// The page donate/: somebody chooses a coin, and the window asks for the amount and the name, and
// shows what to send. Every address is already in the page. tea.js gets the exact amount, and looks
// for the payment. Oopsie looks at the coin, and the glass of tea gets full when it arrives.
import { clean, fits } from "./names.js";
import { pageLinks } from "./pages.js";
import { payLink, qr } from "./qr.js";
import { also, forget, order, tea, watch } from "./tea.js";
import { around, t } from "./texts.js";
import { allowed, okxLink } from "./wallet.js";

const [scene, form, dialog, amount, dollars, odd, ask, nick, count, wrong, send, sum, exact, fee, waits, copied, much, again, other, filled, wallet, simple, app, hint, token, all, whole, tabs, okx, roll, differs, real, unit, off, done, thanked, arrived, yours, back, byhand, kinds, web3, exchange, pays, guide, mind, pick, whose, withdraw, unable] =
  ["scene", "gift", "pay", "amount", "dollars", "odd", "ask", "nick", "count", "wrong", "send", "sum", "exact", "fee", "waits", "copied", "much", "again", "other", "filled", "wallet", "simple", "app", "hint", "token", "all", "whole", "tabs", "okx", "roll", "differs", "real", "unit", "off", "done", "thanked", "arrived", "yours", "back", "byhand", "kinds", "web3", "exchange", "pays", "guide", "mind", "pick", "whose", "withdraw", "unable"].map((id) => document.getElementById(id));
const steps = [amount, ask, send, pick, differs, done];
const chosen = (name) => document.querySelector(`input[name="${name}"]:checked`);
const { least } = dollars.dataset; // nobody can give less
const DIGITS = { btc: 2, eth: 3, sol: 4, usdt: 4, usdc: 4 }; // so many at the end are for one person, like in bot/amount.js
// The invisible signs keep a name or an amount in its place in a language from right to left.
const apart = (text) => `\u2068${text}\u2069`;
const TAPS = ["solana", "bitcoin"]; // only these links also open a wallet on the same phone
// On an iPhone or iPad, Safari shows an error if no app knows the link, and the page can't ask before.
const apple = () => /iPhone|iPad|iPod/.test(navigator.userAgent) || (navigator.maxTouchPoints > 1 && /^Mac/.test(navigator.platform));
const heading = (one) => [...one.querySelectorAll("h2")].find((title) => !title.hidden);
const onPhone = () => matchMedia("(pointer: coarse)").matches; // nobody can scan their own phone
// OKX Wallet can't ask for a payment on Solana or Tron from our page, so its button goes to this network.
const forWallet = (coin) => send.querySelector(`input[name="${coin}"][value="polygon"]`);
if (onPhone()) { // so the button for OKX Wallet works at once
  for (const coin of ["usdt", "usdc"]) forWallet(coin).checked = true;
}
let address, timer, toCopy;
let name = ""; // for the list, or nothing
// How somebody wants to pay. The QR code of "any" has the amount if that is possible, and the one of "address"
// never has it. "okx" opens our page pay/ in OKX Wallet. "exchange" is for money in an account of the OKX
// exchange: no page can ask that for a payment, so it shows the steps by hand.
let way = "any";

// show puts the coin, its network and its address into the last step, and returns what somebody
// wants to send.
function show() {
  const coin = chosen("coin");
  const pays = [...send.querySelectorAll("[data-pay]")];
  const network = chosen(coin.value)?.value; // a coin with only one network has no choice
  const pay = pays.find((box) => box.dataset.pay === `${coin.value} ${network}`) ?? pays.find((box) => box.dataset.pay.startsWith(`${coin.value} `));
  for (const box of pays) box.hidden = box !== pay;
  for (const box of send.querySelectorAll("[data-coin]")) box.hidden = box.dataset.coin !== coin.value;
  for (const code of send.querySelectorAll("[data-address]")) {
    code.hidden = code.dataset.address !== pay.dataset.wallet;
    if (!code.hidden) address = code.textContent;
  }
  for (const part of send.querySelectorAll("[data-short]")) part.hidden = part.dataset.short !== pay.dataset.wallet;
  const short = coin.parentElement.textContent.trim();
  const price = read(dollars.value);
  token.src = coin.parentElement.querySelector("img").src;
  fee.hidden = "low" in pay.dataset || price >= 5;
  fee.textContent = t("The fee for {1} can be higher than your tea. USDT on Polygon costs less.", short);
  say(copied, "");
  explain(way === "exchange" && !tea?.sent, short, pay);
  scene.classList.remove("happy");
  return { short, price, pay, stable: "stable" in coin.dataset, wish: { name, coin: coin.value, network: pay.dataset.pay.split(" ")[1], dollars: String(price) } };
}

// drink shows the chosen tea in the last step. For another amount, it is the largest tea that fits. With
// "more", our bot had to ask for more dollars than that, because the coin can't be sent in such small parts.
function drink(short, price, network, more = false) {
  const box = send.querySelector("[data-coin]:not([hidden]) .buy");
  const teas = [...amount.elements.teas], tea = teas.findLast((one) => Number(one.value) <= price) ?? teas[0];
  box.querySelector("use").setAttribute("href", tea.parentElement.querySelector("use").getAttribute("href"));
  box.querySelector("b").textContent = Number(tea.value) === price ? tea.parentElement.querySelector("b").textContent : t("Your tea");
  box.querySelector("small").textContent = more ? t("The smallest amount of {1} that works", short)
    : t("${1} in {2}, on {3}", Number.isInteger(price) ? price : price.toFixed(2), short, network);
}

// explain shows the steps for the OKX exchange, always for the coin and the network that are chosen now. The
// address and the amount are only once in the page, so the steps can't show other ones: they move into the steps.
function explain(on, short, pay) {
  const [first, second, third] = guide.children, [box, large] = [where.parentElement, sum.parentElement];
  if (guide.contains(box) !== on) {
    if (on) second.append(box), third.append(large), mind.before(fee); // the amount stays higher up
    else hint.before(large), hint.after(box), guide.before(fee);
  }
  guide.hidden = mind.hidden = !on;
  const phone = on && onPhone(); // there, no QR code and no tab says where somebody is
  byhand.hidden = !phone;
  send.querySelector(".scan").hidden = phone;
  back.title = back.ariaLabel = phone ? t("Back") : t("Change amount or name");
  if (!send.hidden) dialog.setAttribute("aria-labelledby", heading(send).id);
  if (!on) return;
  const { name, okx: called } = pay.dataset, [coin, network] = pay.dataset.pay.split(" ");
  const fill = (line, text, value) => {
    const strong = document.createElement("b");
    strong.dir = "ltr";
    strong.translate = false;
    line.replaceChildren(...around(text.replace("{1}", () => `<1>${value}</1>`), strong));
  };
  // The names of the buttons in OKX: https://www.okx.com/en-us/help/how-do-i-make-a-crypto-withdrawal-app
  fill(first.firstElementChild, t("In OKX: {1}", "{1}"), `Assets > Withdraw > ${short} > On-\u2060chain`);
  fill(second.firstElementChild, onPhone() ? t("Choose the network {1} and paste this address:", "{1}") : t("Choose the network {1}. Scan the code above, or paste this address:", "{1}"), name);
  second.querySelector("small").textContent = [
    called && t("OKX can call it “{1}”.", apart(called)),
    coin === "usdc" && ["arbitrum", "polygon"].includes(network) && t("“USDC.e” is another coin."), // OKX has both on Polygon
    chosen(coin) ? t("If OKX doesn't have this network, change it here first.") : t("If OKX doesn't have this network, don't send it."),
  ].filter(Boolean).join(" ");
  third.firstElementChild.textContent = t("After the fee, exactly this has to arrive:");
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

// picture shows the QR code. If there is a safe link with the amount (qr.js), it is the code of that
// link, and somebody can still choose the code with only the address. For networks like Ethereum, another
// code opens the page pay/ in OKX Wallet. That one asks the wallet for the amount, also for USDT. The code for
// an exchange has only the address, because it can't read a link.
function picture({ dataset: { pay, wallet: kind, chain, token, decimals } }, amount, code) {
  const link = amount ? payLink({ wallet: kind, address, amount, chain, token, code }) : null;
  const [coin, network] = pay.split(" ");
  const asks = amount && decimals && allowed(coin, amount, Number(decimals)) !== null;
  const page = asks ? okxLink(`${okx.dataset.page}/#${network}-${coin}-${amount}`) : null;
  const phone = onPhone();
  const other = !page && amount && network !== "polygon" && forWallet(coin) && allowed(coin, amount, 6) !== null;
  simple.hidden = !link;
  app.hidden = phone;
  tabs.hidden = simple.hidden && app.hidden;
  if ((way === "okx" && (phone || !page)) || (way === "address" && !link)) way = "any";
  [...tabs.children].forEach((tab) => { tab.ariaPressed = String(tab === app ? ["okx", "exchange"].includes(way) : (tab === simple ? "address" : "any") === way); });
  kinds.hidden = phone || app.ariaPressed === "false";
  web3.hidden = !(page || other);
  web3.ariaPressed = String(way === "okx");
  exchange.ariaPressed = String(way === "exchange");
  const opens = way === "okx";
  const whole = opens ? page : way === "any" ? link : null;
  for (const box of send.querySelectorAll("[data-qr]")) box.hidden = Boolean(whole) || box.dataset.qr !== kind;
  filled.hidden = !whole;
  if (whole) {
    const { size, path } = qr(whole);
    filled.ariaLabel = opens ? t("QR code that opens OKX") : t("QR code with the address and the amount");
    filled.firstElementChild.setAttribute("viewBox", `0 0 ${size} ${size}`);
    filled.querySelector("path").setAttribute("d", path);
  }
  // Somebody has to copy the amount if the code doesn't have it, or if an app doesn't read it.
  say(hint, !amount || way === "exchange" ? "" : opens ? t("The amount is there already. This pays from your OKX Wallet, not from the exchange.") : whole ? t("If your app doesn't fill it in, copy it.") : t("It isn't in the code, so copy it too."));
  pays.hidden = !phone;
  whose.textContent = t("Where is your {1}?", coin.toUpperCase());
  say(unable, page ? "" : t("We can't open your OKX Wallet (Web3) for this payment. Go back and copy the address for it."));
  // Without a wallet, a tap on the first link does nothing, and the other one shows where to get OKX.
  for (const [button, to] of [[wallet, TAPS.includes(kind) && !apple() && link], [okx, page]]) {
    button.hidden = !to || !phone;
    if (button.hidden) button.removeAttribute("href");
    else button.href = to;
  }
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
    else title(t("Send ${1} in {2}", price, short));
    say(exact, text);
    picture(pay, stable && String(price));
  };
  again.hidden = other.hidden = true;
  unit.textContent = short;
  send.classList.remove("sent");
  for (const line of [exact, waits, hint]) say(line, "");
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
    again.textContent = t("Try again");
    again.hidden = false;
    return;
  }
  if (tea.sent) {
    send.classList.add("sent");
    title(t("You sent {1} {2}", tea.sent, short));
    say(exact, t("You don't have to send anything again."));
  } else {
    explain(way === "exchange", short, pay);
    drink(short, price, pay.dataset.name, tea.least);
    title(t("Send {1} {2}", tea.amount, short), tea.amount, short, true);
    say(exact, t("The last digits are yours, {1}.", apart(name)));
    picture(pay, tea.amount, tea.code);
  }
  other.hidden = false;
  watch(tell);
}

// tell shows how the search for the payment goes, in the window and in the box on the page.
function tell(state, gift) {
  again.hidden = state !== "later";
  if (state === "waiting") say(waits, tea.sent ? t("Looking for {1}…", apart(`${tea.sent} ${tea.coin.toUpperCase()}`)) : t("Waiting for your tea"));
  if (state === "later") {
    say(waits, t("It isn't here yet. You can close this page, because we look for it for 3 days."));
    again.textContent = t("Look again");
  }
  waits.classList.toggle("now", state === "waiting");
  if (state === "old") step(amount);
  if (state === "here") {
    thanked.textContent = t("Thank you, {1}!", apart(gift.name));
    const what = apart(`${gift.amount} ${gift.coin.toUpperCase()}`);
    arrived.textContent = gift.sure
      ? t("Your {1} arrived. Your name comes next to it on the list when we have looked at it. That can take some hours.", what)
      : t("{1} arrived. That isn't the exact amount, so we look at it ourselves before your name comes on the list.", what);
    scene.classList.add("happy");
    dialog.classList.add("happy");
    step(done);
  }
  showBox(state === "here" && !dialog.open);
}

// showBox is for a tea that isn't there yet, when the window is closed. Or it says thanks.
function showBox(thanks = false) {
  const [head, text, button] = yours.children;
  yours.hidden = !tea && !thanks;
  button.hidden = thanks;
  if (thanks) [head.textContent, text.textContent] = [thanked.textContent, arrived.textContent];
  else if (tea) [head.textContent, text.textContent] = [t("Your tea, {1}", apart(tea.name)), t("We look for {1}.", apart(`${tea.sent ?? tea.amount} ${tea.coin.toUpperCase()}`))];
}

// read gives the number that somebody wrote, also with a comma or with Arabic numbers, or NaN.
function read(text) {
  const number = plain(text);
  return /^\d{1,5}(\.\d{0,2})?$/.test(number) ? Number(number) : NaN;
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
  scene.classList.remove("happy");
  look(target);
  scene.style.setProperty("--empty", "22px");
});
form.addEventListener("submit", (event) => {
  event.preventDefault();
  open();
});

// open shows the step from the last time. The coin can be another one now.
function open() {
  if (!done.hidden) step(amount);
  dialog.showModal();
  if (!send.hidden) prepare();
  start();
}

function step(next) {
  for (const one of steps) one.hidden = one !== next;
  if (next !== done) dialog.classList.remove("happy");
  dialog.setAttribute("aria-labelledby", heading(next).id);
  roll.scrollTop = 0;
  if (dialog.open) start();
}

// start puts the keyboard where this step begins.
function start() {
  if (!amount.hidden) (chosen("teas") ?? dollars).focus();
  else if (!ask.hidden) nick.focus();
  else if (!differs.hidden) real.focus();
  else heading(steps.find((one) => !one.hidden)).focus();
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
  const price = read(dollars.value);
  if (Number.isNaN(price)) return problem(t("Please write only a number, like 10."));
  if (price < Number(least)) return problem(t("Please write at least {1}.", least));
  step(ask);
});

function problem(text) {
  odd.textContent = text;
  dollars.ariaInvalid = text ? "true" : null;
  if (text) dollars.focus();
}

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
    if (button === where && whole.hidden) all.click(); // nobody can select the short one
    copied.classList.remove("unseen");
    return say(copied, t("Your browser didn't allow it. Select it and copy it."));
  }
  if (button === where) where.textContent = t("Copied");
  else much.classList.add("done");
  say(copied, hint);
  copied.classList.toggle("unseen", button === much); // the button says it, and this is for a screen reader
  timer = setTimeout(reset, 4000);
}
function reset() {
  where.textContent = t("Copy address");
  much.classList.remove("done");
}
where.addEventListener("click", () => copy(where, address, t("Compare it after you paste it, because some malware changes a copied address.")));
much.addEventListener("click", () => copy(much, toCopy, t("The amount is copied.")));
// The whole address stays open for the next network.
all.addEventListener("click", () => {
  whole.hidden = !whole.hidden;
  all.ariaExpanded = String(!whole.hidden);
  all.textContent = whole.hidden ? t("Show all") : t("Show less");
});
tabs.addEventListener("click", ({ target }) => {
  if (target === tabs) return;
  // The wallet comes first, but only where it works: the network never changes just because of this tab.
  way = target === app ? (unable.hidden ? "okx" : "exchange") : target === simple ? "address" : "any";
  prepare();
});
web3.addEventListener("click", () => {
  way = "okx";
  const [coin] = send.querySelector("[data-pay]:not([hidden])").dataset.pay.split(" ");
  if (!unable.hidden) forWallet(coin).checked = true;
  prepare();
});
exchange.addEventListener("click", () => {
  way = "exchange";
  prepare();
});
// On a phone, the two ways of OKX have their own step.
pays.addEventListener("click", () => step(pick));
for (const [button, next] of [[withdraw, "exchange"], [document.getElementById("unpick"), "any"]]) {
  button.addEventListener("click", () => {
    way = next;
    prepare();
    step(send);
  });
}
wallet.addEventListener("click", () => {
  setTimeout(() => {
    copied.classList.remove("unseen");
    if (!document.hidden) say(copied, t("If no wallet opened, copy the address and the amount."));
  }, 1500);
});
again.addEventListener("click", prepare);
other.addEventListener("click", () => step(differs));
differs.addEventListener("submit", (event) => {
  event.preventDefault();
  const sent = plain(real.value).replace(/\.$/, "");
  if (!/^\d{1,9}(\.\d{1,9})?$/.test(sent) || !Number(sent)) return missed(t("Please write only a number, like 10."));
  also(sent);
  prepare();
  step(send);
});
real.addEventListener("input", () => missed(""));

function missed(text) {
  off.textContent = text;
  real.ariaInvalid = text ? "true" : null;
  if (text) real.focus();
}
document.getElementById("return").addEventListener("click", () => step(send));
back.addEventListener("click", () => {
  if (!byhand.hidden) return step(pick);
  if (tea?.sent) also(); // maybe it was a mistake, and the exact amount is needed again
  step(amount);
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
  for (const choice of amount.elements.teas) choice.checked = choice.value === tea.dollars;
  step(send);
  prepare();
}
dollars.value ||= chosen("teas").value;
counted();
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
