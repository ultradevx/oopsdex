// The box for errors on the start page, and the copy buttons.
import { explain, prepare } from "./search.js";
import { pageLinks } from "./pages.js";
import { around, t } from "./texts.js";

const ADD = "https://github.com/ultradevx/oopsdex/issues/new/choose";

// node makes an element. Text from outside is always text here, never HTML.
function node(tag, props, ...children) {
  const el = Object.assign(document.createElement(tag), props);
  el.append(...children);
  return el;
}

// Examples of risky code have no button, so nobody copies one by accident.
for (const box of document.querySelectorAll(".code:not(.sample)")) {
  const button = node("button", { type: "button", className: "copy", textContent: t("Copy") });
  button.addEventListener("click", async () => {
    try {
      await navigator.clipboard.writeText(box.querySelector("code").textContent);
      button.textContent = t("Copied");
    } catch {
      button.textContent = t("Not allowed");
    }
    setTimeout(() => (button.textContent = t("Copy")), 2000);
  });
  box.append(button);
}

// A long command scrolls inside its box. With the Tab key, people can go to such a box, and then
// scroll with the arrow keys. A box where everything fits is no extra stop.
const boxes = [...document.querySelectorAll(".code pre, .clean, .lines")];
const watchSize = new ResizeObserver(() => {
  for (const box of boxes) {
    if (box.scrollWidth > box.clientWidth || box.scrollHeight > box.clientHeight) box.tabIndex = 0;
    else box.removeAttribute("tabindex");
  }
});
for (const box of boxes) {
  watchSize.observe(box);
  watchSize.observe(box.firstElementChild); // a page can put other text into it
}

// The system of this computer comes first. On a phone, own is empty.
const computer = navigator.userAgentData?.platform ?? navigator.platform;
const own = /^Win/.test(computer) ? "windows" : /^mac/i.test(computer) && navigator.maxTouchPoints < 2 ? "macos"
  : /^Linux (x86|aarch)|^Linux$/.test(computer) && !/Android/.test(navigator.userAgent) ? "linux" : "";

// The start page shows the buttons for this computer, and the list of files marks the one for it.
if (own) {
  for (const get of document.querySelectorAll(".get")) get.hidden = get.dataset.system !== own;
  const file = document.querySelector(`.files [data-system="${own}"]`);
  if (file) {
    document.querySelector(".files .own").classList.remove("own");
    file.classList.add("own");
  }
}

// An ARM chip needs other files. Firefox says it in the name of the system, and Chrome only when a page asks.
function forArm() {
  for (const file of document.querySelectorAll(".files [data-arm]")) {
    if (file.dataset.arm === "-") file.hidden = true;
    else file.querySelector(".button").href = file.dataset.arm;
  }
  const button = document.querySelector(`.get[data-system="${own}"] .button`);
  const file = document.querySelector(`.files [data-system="${own}"][data-arm]`);
  if (button && file && !button.hash) button.href = file.dataset.arm; // on Linux, it leads to the list
}
if (own === "linux" || own === "windows") {
  if (/aarch64|arm/i.test(navigator.platform)) forArm();
  else navigator.userAgentData?.getHighEntropyValues?.(["architecture"]).then(({ architecture }) => { if (architecture === "arm") forArm(); }, () => {});
}

// The install page shows one system. A link like install/#macos chooses it.
const systems = [...document.querySelectorAll(".choose input")];
function choose(name) {
  for (const input of systems) if (input.value === name) input.checked = true;
}
choose(own);
choose(location.hash.slice(1));
addEventListener("hashchange", () => choose(location.hash.slice(1)));

function canRead(pattern) {
  try {
    return Boolean(new RegExp(pattern.replace(/^\(\?i\)/, "")));
  } catch {
    return false;
  }
}

// loadSearch gets all errors and security checks, the first time that somebody searches.
let loading;
function loadSearch() {
  loading ??= (async () => {
    const response = await fetch(new URL("search.json", import.meta.url));
    if (!response.ok) throw new Error(`status ${response.status}`);
    const handbook = await response.json();
    // An older browser can't read every pattern. Without this, one of them would stop the whole search.
    for (const entry of [...handbook.errors, ...handbook.checks]) entry.match = entry.match.filter(canRead);
    const { errors, similar, similarInAll } = prepare(handbook);
    // The names of malware and the guides have a search of their own, so they never push an error away.
    const { similar: named } = prepare({ errors: handbook.malware, checks: [] });
    return {
      explain: (text) => explain(text, errors),
      entry: (id) => errors.find((entry) => entry.id === id),
      // A few words can also be about security. An error message is only about an error.
      similar: (text) => {
        const few = text.trim().split(/\s+/).length <= 4 && explain(text, []).unknown.length === 0;
        return few ? [...similarInAll(text), ...named(text)] : similar(text);
      },
    };
  })();
  loading.catch(() => { loading = undefined; }); // so that the next search tries again
  return loading;
}

// Our own pages, with other words that people look for. The menu has their names in the language of this page.
const PAGES = {
  check: "scan code project github passwords", security: "risky code problems vulnerabilities checks", malware: "virus trojan stealer names", errors: "handbook list error",
  privacy: "data tracking cookies policy", install: "download setup app program windows macos linux terminal exe dmg deb", contribute: "help tasks github translate developers",
  news: "security cve packages updates", support: "sponsor star help donate", donate: "donation tea gift crypto bitcoin money pay coffee", guides: "guides protect protection firewall antivirus steps",
  share: "redact hide secrets log passwords", help: "help question problem bug contact discord answer",
};
const sameLetters = (text) => text.toLocaleLowerCase().normalize("NFKD").replace(/\p{M}/gu, "");
let pages;
function findPages(text) {
  pages ??= Object.entries(PAGES).map(([name, more]) => {
    const link = [...document.querySelectorAll(`:is(header, footer) .wide a:not(.download)[href$="${name}/"]`)].find((a) => a.href.endsWith(`/${name}/`));
    const title = name === "guides" ? t("Guides") : name === "share" ? t("Share a log without its secrets") : link?.textContent.trim();
    const start = name === "guides" ? HOME : document.querySelector(".brand").href;
    return { title, url: link?.href ?? new URL(`${name}/`, start).href, words: sameLetters(`${title} ${name} ${more}`).split(/\s+/) };
  }).filter(({ title }) => title); // donate/ is only there with an address
  const asked = sameLetters(text).trim().split(/\s+/);
  if (asked.length > 3 || asked.join("").length < 2) return [];
  const at = ({ words }) => words.findIndex((word) => word.startsWith(asked[0]));
  return pages.filter(({ words }) => asked.every((part) => words.some((word) => word.startsWith(part)))).sort((a, b) => at(a) - at(b)).slice(0, 4);
}

// results makes the list of what a search found. Most malware is only one line on the page of its kind, so its id has a #.
const HOME = new URL(".", import.meta.url);
const results = (entries) => entries.map((entry) => node("li", {}, entry.url ? node("a", { href: entry.url }, node("strong", {}, entry.title), " ", node("small", {}, t("Page"))) : node("a", { href: new URL(entry.id.includes("#") ? entry.id : `${entry.id}/`, HOME).href, lang: "en", dir: "ltr" },
  node("strong", {}, entry.title), " ", node("small", {}, entry.labels), ...entry.found.slice(0, 1).map((found) => node("code", {}, found)))));

// lookUp searches a text. It returns what to say, the entries, the only entry if it is a
// sure one, and the mood of Oopsie. While somebody types, it doesn't complain about half a
// message.
async function lookUp(text, typing) {
  const own = findPages(text);
  const result = await lookUpEntries(text, typing);
  if (!own.length || result.mood === "found") return result;
  const more = result.mood === "similar" ? result.entries : [];
  return { words: [t("Found it:")], entries: [...own, ...more], mood: "found" };
}

async function lookUpEntries(text, typing) {
  let search;
  try {
    search = await loadSearch();
  } catch {
    return { words: typing ? [] : [t("The errors couldn't be loaded. Check your connection and try again.")], entries: [] };
  }
  const known = search.explain(text).findings.map(({ entry }) => entry);
  if (known.length === 1) return { words: [t("Found it:")], entries: known, sure: known[0], mood: "found" };
  if (known.length) return { words: [t("Found {1} errors. Start with the first one:", known.length)], entries: known, mood: "found" };
  const similar = search.similar(text);
  if (similar.length) return { words: [similar.length === 1 ? t("This looks similar:") : t("These look similar:")], entries: similar, mood: "similar" };
  // One or two words are a search, and the rest can still become an error message.
  if (/^\S{3,}(\s+\S+)?$/.test(text.trim())) return { words: [t("Nothing found. Try another word, or paste the whole error.")], entries: [], mood: "unknown" };
  if (typing) return { words: [], entries: [] };
  return {
    words: around(t("Oopsdex doesn't know this error yet. Did you paste the whole message? If you solve it, please <1>tell us how</1>, so the next person finds it here."),
      node("a", { href: ADD })),
    entries: [],
    mood: "unknown",
  };
}

// The search at the top works like the box on the start page.
const quick = document.querySelector(".quick");
if (quick) {
  const text = quick.querySelector("textarea");
  const hits = quick.querySelector(".hits");
  const [headline, list] = hits.children;
  let wait;
  const search = async (typing) => {
    const value = text.value;
    const { words, entries, sure } = value.trim() ? await lookUp(value, typing) : { words: [], entries: [] };
    if (text.value !== value) return; // somebody went on typing
    headline.replaceChildren(...words);
    list.replaceChildren(...results(entries));
    hits.hidden = words.length === 0;
    return sure;
  };
  text.addEventListener("focus", () => {
    loadSearch().catch(() => {});
    hits.hidden = headline.childNodes.length === 0;
  });
  text.addEventListener("input", () => {
    clearTimeout(wait);
    wait = setTimeout(() => search(true), 150);
  });
  quick.addEventListener("submit", async (event) => {
    event.preventDefault();
    clearTimeout(wait);
    const sure = await search(false);
    if (sure) location.href = new URL(`${sure.id}/`, HOME).href;
    else list.querySelector("a")?.focus();
  });
  quick.addEventListener("keydown", (event) => {
    if (event.key === "Enter" && event.target === text && !event.isComposing) {
      event.preventDefault();
      quick.requestSubmit();
    } else if (event.key === "Escape") {
      text.focus();
      hits.hidden = true;
    }
  });
  addEventListener("pointerdown", (event) => {
    if (quick.contains(event.target)) return;
    hits.hidden = true;
    text.blur(); // not every phone does it, and there the open field covers the row at the top
  });
  quick.addEventListener("focusout", (event) => {
    if (event.relatedTarget && !quick.contains(event.relatedTarget)) hits.hidden = true;
  });
}

// The languages and "More" close after a click next to them, and with Escape.
for (const list of document.querySelectorAll("header details")) {
  addEventListener("pointerdown", (event) => { if (!list.contains(event.target)) list.open = false; });
  list.addEventListener("keydown", (event) => {
    if (event.key !== "Escape" || !list.open) return;
    list.open = false;
    list.querySelector("summary").focus();
  });
}

// The chat with Oopsie opens in a small window, and the page stays. On a phone, it comes up from the bottom. It is the page oopsie/ in a
// frame, so this page itself still can't reach our server. Where the rule of the page has no frames, the button is a normal link.
const chatLink = document.querySelector(".ask[data-window]");
const besides = matchMedia("(min-width: 861px) and (min-height: 480px)"); // the window has place next to the text. style.css has the same numbers
let chatBox = null, chatShade = null;

// An old chat of oopsie.js goes away with the next visit, also if nobody opens the chat again.
try {
  const until = JSON.parse(localStorage.getItem("oopsie"))?.until;
  if (until !== undefined && !(until > Date.now())) localStorage.removeItem("oopsie");
} catch {} // this browser keeps nothing

// This tab remembers that the window is open, so that it opens again on the next page.
function chatStays(open) {
  try {
    if (open) sessionStorage.setItem("oopsie-open", "1");
    else sessionStorage.removeItem("oopsie-open");
  } catch {}
}

// The keyboard of a phone covers the bottom of the page, and with it the field of the chat. So the window moves above it.
function aboveKeyboard() {
  const seen = visualViewport, covered = seen.scale > 1.05 ? 0 : Math.max(0, innerHeight - seen.height - seen.offsetTop);
  chatBox.style.setProperty("--covered", `${Math.round(covered)}px`);
}

// openChat shows the window. quiet means that nobody clicked now, so the keyboard stays where it is.
function openChat(quiet = false) {
  if (!chatBox) {
    const icon = (path) => {
      const svg = document.createElementNS("http://www.w3.org/2000/svg", "svg"), line = document.createElementNS("http://www.w3.org/2000/svg", "path");
      svg.setAttribute("viewBox", "0 0 24 24");
      svg.setAttribute("aria-hidden", "true");
      line.setAttribute("d", path);
      svg.append(line);
      return svg;
    };
    const large = node("a", { href: chatLink.href, target: "_blank", title: "Open the chat in a new tab", ariaLabel: "Open the chat in a new tab" }, icon("M14 4h6v6M20 4l-9 9M10 5H5v14h14v-5"));
    const close = node("button", { type: "button", title: "Close", ariaLabel: "Close the chat" }, icon("M6 6l12 12M18 6 6 18"));
    close.onclick = closeChat;
    // It is only in English, like the page oopsie/.
    chatBox = node("section", { className: "chatbox", lang: "en", dir: "ltr", ariaLabel: "Chat with Oopsie" },
      node("div", {}, node("img", { src: chatLink.querySelector("img").src, alt: "", width: 34, height: 34 }), node("strong", {}, "Oopsie"), large, close),
      node("iframe", { src: `${chatLink.href}?window${quiet || !besides.matches ? "#quiet" : ""}`, title: "Chat with Oopsie" }));
    chatShade = node("div", { className: "chatshade" });
    chatShade.onclick = closeChat;
    chatBox.addEventListener("keydown", (event) => { if (event.key === "Escape") closeChat(); });
    // The same key inside of the frame
    addEventListener("message", (event) => { if (event.data === "close" && event.source === chatBox.querySelector("iframe").contentWindow) closeChat(); });
    chatLink.after(chatShade, chatBox);
    globalThis.visualViewport?.addEventListener("resize", aboveKeyboard);
  }
  chatBox.classList.toggle("still", quiet);
  chatBox.hidden = chatShade.hidden = false;
  chatLink.hidden = true;
  chatStays(true);
  if (quiet) return;
  if (!besides.matches) return chatBox.querySelector("button").focus(); // the field would open the keyboard, over what Oopsie says
  const frame = chatBox.querySelector("iframe");
  frame.focus();
  frame.contentDocument?.getElementById("question")?.focus(); // the first time, it does that by itself
}

function closeChat() {
  chatBox.hidden = chatShade.hidden = true; // what somebody wrote is still there the next time
  chatStays(false);
  chatLink.hidden = false;
  chatLink.focus();
}

chatLink?.addEventListener("click", (event) => {
  if (event.ctrlKey || event.metaKey || event.shiftKey || event.altKey) return;
  event.preventDefault();
  openChat();
});

// On a phone, the window covers the page. So there it only comes back after a reload, and not over a page that somebody has just chosen.
if (chatLink) {
  let open = false;
  try {
    open = sessionStorage.getItem("oopsie-open") !== null;
  } catch {}
  if (open && (besides.matches || performance.getEntriesByType("navigation")[0]?.type === "reload")) openChat(true);
  else chatStays(false);
}

// The key / jumps into the search of every page.
addEventListener("keydown", (event) => {
  if (event.key !== "/" || event.ctrlKey || event.metaKey || event.altKey || event.target.closest?.("input, textarea")) return;
  event.preventDefault();
  document.querySelector("#quick, #find, #text")?.focus();
});

// The lists: the address says which language or framework is shown (#php, #php/laravel), or
// what is searched (?find=port), so links and the back button work.
const find = document.getElementById("find");
if (find) {
  const lists = document.querySelector(".lists");
  const parts = [...lists.querySelectorAll(".part")];
  const links = [...lists.querySelectorAll(".parts a")];
  const found = document.getElementById("found");

  // Hides what isn't found, and shows how many entries of a framework are.
  const count = () => {
    let sum = 0;
    for (const part of parts) {
      const hits = part.querySelectorAll("li:not([hidden])").length;
      part.hidden = hits === 0;
      part.querySelector("h2 b").textContent = hits;
      sum += hits;
    }
    for (const section of lists.querySelectorAll("section")) section.hidden = !section.querySelector(".part:not([hidden])");
    return sum;
  };

  const show = () => {
    const words = find.value.toLowerCase().split(/\s+/).filter(Boolean);
    lists.classList.toggle("searching", words.length > 0);
    for (const part of parts) {
      for (const item of part.querySelectorAll("li")) {
        const name = item.firstElementChild.getAttribute("href");
        const text = `${part.dataset.words} ${name} ${item.textContent}`.toLowerCase();
        item.hidden = !words.every((word) => text.includes(word));
      }
    }
    const sum = count();
    for (const link of links) {
      if (link.hash && link.hash === location.hash) link.setAttribute("aria-current", "true");
      else link.removeAttribute("aria-current");
    }
    // On a phone, the frameworks are one row. The chosen one must be in sight.
    const current = lists.querySelector(".parts [aria-current]");
    if (current) current.parentElement.scrollLeft = current.offsetLeft - current.parentElement.clientWidth / 3;
    if (!words.length) found.replaceChildren();
    else if (sum) found.replaceChildren(t("{1} found", sum));
    else {
      if (lists.dataset.nothing) return found.replaceChildren(lists.dataset.nothing); // a list without errors
      found.replaceChildren(...around(t("Nothing found. Try one word less, or <1>paste the whole error</1>."), node("a", { href: `${document.querySelector(".brand").href}#error` })), " ",
        ...around(t("You can also <1>tell us about it</1>."), node("a", { href: ADD })));
      showSimilar(find.value);
    }
  };

  // No entry has all the words, but maybe one looks similar.
  const showSimilar = async (value) => {
    const search = await loadSearch().catch(() => null);
    if (!search || find.value !== value) return; // somebody went on typing
    for (const entry of search.similar(value)) {
      const item = lists.querySelector(`a[href$="/${entry.id}/"]`)?.parentElement;
      if (item) item.hidden = false; // or it is in the other list
    }
    const sum = count();
    if (sum) found.replaceChildren(sum === 1 ? t("No exact match, but this looks similar:") : t("No exact match, but these look similar:"));
  };

  find.value = new URLSearchParams(location.search).get("find") ?? "";
  find.addEventListener("input", () => {
    const query = find.value.trim() ? `?${new URLSearchParams({ find: find.value.trim() })}` : "";
    history.replaceState(null, "", location.pathname + query + location.hash);
    show();
  });
  addEventListener("hashchange", show);
  find.parentElement.hidden = false;
  show();
}

// The most of a file that is read. New errors are at the end of a log.
const MAX_FILE = 5 * 1024 * 1024;
// A log up to this size is read from its start, to find its first error.
const MAX_LONG = 50 * 1024 * 1024;
// With so many lines, a pasted log doesn't go into the box.
const HUGE = 5000;

// readLog returns the text of a file, and whether it is only the end of a huge one. The text
// is empty for a picture or another file that nobody can read.
async function readLog(file) {
  let start = Math.max(0, file.size - MAX_FILE);
  start -= start % 2; // so no UTF-16 character is cut in half
  // Two marker bytes at the start say that a file is UTF-16. ">" writes that in Windows PowerShell.
  const [first, second] = new Uint8Array(await file.slice(0, 2).arrayBuffer());
  const encoding = first === 0xff && second === 0xfe ? "utf-16le" : first === 0xfe && second === 0xff ? "utf-16be" : "utf-8";
  const text = new TextDecoder(encoding).decode(await file.slice(start).arrayBuffer());
  const sample = text.slice(0, 65536);
  const strange = sample.match(/[\0-\x08\x0e-\x1a\x1c-\x1f\ufffd]/g)?.length ?? 0;
  return { text: strange > sample.length / 10 ? "" : text, cut: start > 0 };
}

const form = document.getElementById("search");
if (form) {
  const text = document.getElementById("text");
  const result = document.getElementById("result");
  const [headline, lines, then, list] = result.children;

  // Oopsie looks at the mouse, at the text while somebody types, and at the result.
  const face = document.querySelector(".face");
  const look = (x, y) => {
    face.style.setProperty("--x", x);
    face.style.setProperty("--y", y);
  };
  const eyes = { found: [0, 0.62], similar: [0.6, 0.5], unknown: [0, 0.2] };

  // near are the lines around the first error of a long log, and more is what to say after them.
  const show = (words, entries = [], mood = "", { near = [], main, more = [] } = {}) => {
    if (mood && mood !== face.dataset.mood) look(...eyes[mood]);
    face.dataset.mood = mood;
    headline.replaceChildren(...words);
    const numbers = near.map((line) => line.number.toLocaleString("en"));
    lines.firstElementChild.replaceChildren(...near.map((line, i) => node("span", { className: line.number === main ? "main" : "" },
      node("b", {}, numbers[i].padStart(numbers.at(-1).length)), line.text)));
    lines.hidden = near.length === 0;
    then.replaceChildren(...more);
    then.hidden = more.length === 0;
    list.replaceChildren(...results(entries));
    result.hidden = words.length === 0;
  };

  // A long log has many errors, and most of them are only the result of the first one. log.js finds it.
  const long = import("./check/log.js").catch(() => ({ isLong: () => false }));

  // showLong returns false if the log couldn't be read. Then the page searches in it as in a short text.
  // It returns null if a newer log came.
  const showLong = async (log, value, still, note = "", healthy = []) => {
    if (still()) show([t("Looking for the first error…")]);
    try {
      const search = await loadSearch();
      const found = await (await long).readLong(log, value, search, node("a", { href: ADD }));
      if (!found || !still()) return null;
      show([note, ...found.words], found.entries, found.mood, { more: found.entries.length ? [] : healthy, ...found });
      result.scrollIntoView({ block: "nearest" });
      return true;
    } catch {
      return false;
    }
  };

  let shown = ""; // the long log in the box, if the page shows its first error
  const search = async (typing) => {
    const value = text.value;
    const still = () => text.value === value; // or somebody went on typing
    const isLog = (await long).isLong(value);
    form.classList.toggle("log", isLog);
    if (isLog) {
      if (shown === value) return;
      const done = await showLong(value, value, still);
      if (done) shown = value;
      if (done !== false) return;
    }
    const { words, entries, sure, mood } = await lookUp(value, typing);
    if (!still()) return;
    shown = "";
    show(words, entries, mood);
    return sure;
  };

  // The page asks whether your code is safe, so people also drop their code here. "No error" isn't an answer to that.
  const onlyErrors = () => around(t("This box only explains errors. To look for security problems, <1>check your project</1>."), node("a", { href: "check/" }));

  // openFile looks for errors in a log file. Like the text in the box, it stays in the browser.
  let wait;
  let opened = 0;
  const openFile = async (file, note = "") => {
    const mine = ++opened;
    const say = (words, entries, mood, more) => {
      if (mine !== opened) return; // somebody went on with something else
      show(words, entries, mood, { more });
      result.scrollIntoView({ block: "nearest" }); // a file can be dropped anywhere on the page
    };
    clearTimeout(wait);
    const name = file.name;
    let log, search;
    try {
      log = await readLog(file);
    } catch {
      return say([note + t("{1} couldn't be read. You can also paste the error into the box.", name)], [], "", onlyErrors()); // also for most folders
    }
    if (!file.size) return say([note + t("{1} is empty, or it is a folder. Open a log file.", name)], [], "", onlyErrors());
    if (!log.text) return say([note + t("{1} doesn't look like text. Open a log file, or paste the error into the box.", name)], [], "", onlyErrors());
    shown = "";
    if (file.size <= MAX_LONG && (await long).isLong(log.text) && await showLong(file, log.text, () => mine === opened, `${note}${name}: `, onlyErrors()) !== false) {
      if (mine === opened) list.querySelector("a")?.focus();
      return;
    }
    try {
      search = await loadSearch();
    } catch {
      return say([t("The errors couldn't be loaded. Check your connection and try again.")]);
    }
    if (log.cut) note += `${t("Only the last {1} MB of this file were read.", MAX_FILE >> 20)} `;
    const known = search.explain(log.text).findings.map(({ entry }) => entry);
    const similar = known.length ? [] : search.similar(log.text);
    if (known.length === 1) say([note + t("Found it in {1}:", name)], known, "found");
    else if (known.length) say([note + t("Found {1} errors in {2}. Start with the first one:", known.length, name)], known, "found");
    else if (similar.length) say([note, ...onlyErrors(), " ", similar.length === 1 ? t("Found no known error in {1}, but this looks similar:", name) : t("Found no known error in {1}, but these look similar:", name)], similar, "similar");
    else {
      say([note, ...around(t("Found no known error in {1}. If it has one and you solve it, please <1>tell us how</1>, so the next person finds it here.", name),
        node("a", { href: ADD }))], [], "unknown", onlyErrors());
    }
    if (mine === opened) list.querySelector("a")?.focus();
  };

  // A browser needs seconds to put a very long log into the box, and the page would freeze. So such a
  // log is read like a file, and the box stays empty.
  let isLong = () => false;
  long.then((log) => { isLong = log.isLong; });
  text.addEventListener("paste", async (event) => {
    const log = event.clipboardData?.getData("text/plain") ?? "";
    if (text.value.trim() || !isLong(log, HUGE)) return;
    event.preventDefault();
    const mine = ++opened;
    clearTimeout(wait);
    shown = "";
    if (await showLong(log, log, () => mine === opened) !== false || mine !== opened) return;
    text.value = log;
    search(true);
  });

  // The button is for people without a mouse and on phones.
  const file = document.getElementById("file");
  const open = document.getElementById("open");
  open.addEventListener("click", () => file.click());
  file.addEventListener("change", () => {
    if (file.files[0]) openFile(file.files[0]);
    file.value = ""; // so that the same file can be opened again
  });
  open.hidden = false;

  // A file can be dropped anywhere on the page. Otherwise the browser would show the file
  // itself when somebody misses the box. Text that is dragged goes into the box as always.
  const hasFile = (event) => event.dataTransfer?.types.includes("Files");
  let inside = 0; // these two events come for every element under the mouse
  addEventListener("dragenter", (event) => {
    if (!hasFile(event)) return;
    form.classList.toggle("over", ++inside > 0);
    if (inside === 1) form.scrollIntoView({ block: "nearest" }); // so people see where the file goes
  });
  addEventListener("dragleave", (event) => {
    if (hasFile(event)) form.classList.toggle("over", --inside > 0);
  });
  addEventListener("dragover", (event) => {
    if (hasFile(event)) event.preventDefault(); // allows the drop
  });
  addEventListener("drop", (event) => {
    if (!hasFile(event)) return;
    event.preventDefault();
    inside = 0;
    form.classList.remove("over");
    const files = event.dataTransfer.files;
    if (files[0]) openFile(files[0], files.length > 1 ? `${t("Only the first file was read.")} ` : "");
  });

  text.addEventListener("focus", () => loadSearch().catch(() => {}));
  // Who comes through a link to #error wants to paste. The heading above the box stays in sight.
  const toBox = () => {
    if (location.hash === "#error") text.focus({ preventScroll: true });
  };
  document.querySelector('.home a[href="#error"]').addEventListener("click", (event) => {
    if (event.ctrlKey || event.metaKey || event.shiftKey) return; // a new tab
    event.preventDefault(); // the browser would take the focus away again
    location.hash = "error";
    form.closest("section").scrollIntoView(); // the second click doesn't change the address, so nothing would scroll
    toBox();
  });
  addEventListener("load", toBox); // not before, for the same reason
  text.addEventListener("input", () => {
    opened++; // what the file says is old now
    clearTimeout(wait);
    wait = setTimeout(() => search(true), 150);
  });
  form.addEventListener("submit", async (event) => {
    event.preventDefault();
    clearTimeout(wait);
    if (!text.value.trim()) {
      text.focus();
      return;
    }
    const sure = await search(false);
    if (sure) location.href = new URL(`${sure.id}/`, HOME).href;
    else list.querySelector("a")?.focus();
  });

  const limit = (value, least, most) => Math.max(least, Math.min(most, value));
  addEventListener("pointermove", (event) => {
    if (event.pointerType !== "mouse") return;
    const box = face.getBoundingClientRect();
    look(limit((event.clientX - box.left - box.width / 2) / 420, -1, 1), limit((event.clientY - box.bottom) / 260, -1, 0.25));
  });
  text.addEventListener("input", () => {
    const length = text.selectionStart - text.value.lastIndexOf("\n", text.selectionStart - 1) - 1;
    look(Math.min(length, 70) / 35 - 1, 0.25);
  });

  // Enter searches, like in a search box. Shift+Enter makes a new line.
  text.addEventListener("keydown", (event) => {
    if (event.key === "Enter" && !event.shiftKey && !event.isComposing) {
      event.preventDefault();
      form.requestSubmit();
    }
  });
}

// The demo videos play while they are on the screen, unless the device asks for less motion.
// Then they keep showing their picture. A button stops them, and they stay like that.
const demos = document.querySelectorAll(".demo video");
if (demos.length && "IntersectionObserver" in window) {
  const still = matchMedia("(prefers-reduced-motion: reduce)").matches;
  // A phone hides the videos, so it never loads their pictures either.
  const near = new IntersectionObserver((changes) => {
    for (const { isIntersecting, target } of changes) {
      if (!isIntersecting) continue;
      target.poster = target.dataset.poster;
      near.unobserve(target);
    }
  }, { rootMargin: "600px" });
  const seen = new IntersectionObserver((changes) => {
    for (const { isIntersecting, target } of changes) {
      if (!isIntersecting) target.pause();
      else if (!target.stopped) target.play().catch(() => {});
    }
  }, { threshold: 0.4 });
  for (const video of demos) {
    video.stopped = still;
    const button = document.createElement("button");
    button.type = "button";
    button.className = "stop";
    button.innerHTML = '<svg viewBox="0 0 24 24" aria-hidden="true"><path class="pause" d="M8 5v14M16 5v14"/><path class="play" d="M7 4.5v15l12.5-7.5z"/></svg>';
    const say = () => {
      button.ariaLabel = button.title = video.stopped ? t("Play the video") : t("Pause the video");
      button.classList.toggle("stopped", video.stopped);
    };
    button.addEventListener("click", () => {
      video.stopped = !video.stopped;
      if (video.stopped) video.pause();
      else video.play().catch(() => {});
      say();
    });
    say();
    video.after(button);
    near.observe(video);
    seen.observe(video);
  }
}

// A long list with filters: the tasks of contribute/, and the security problems of news/.
// Without this script, all of the list is shown.
const board = document.querySelector(".board .board-list");
if (board) {
  const filters = document.querySelector(".filters");
  const tasks = [...board.children];
  // A button filters by its data-…, and a field by its name.
  const buttons = [...filters.querySelectorAll("button")];
  const fields = [...filters.querySelectorAll("input, select")];
  const keyOf = (button) => Object.keys(button.dataset)[0];
  const keys = [...new Set([...buttons.map(keyOf), ...fields.map((field) => field.name)])];
  const texts = new Map(tasks.map((task) => [task, task.textContent.toLowerCase()]));
  const ON_PAGE = matchMedia("(max-width: 480px)").matches ? 10 : 20;
  const fits = (task, wanted) => keys.every((key) => !wanted[key] || (key === "word"
    ? wanted.word.toLowerCase().split(/\s+/).every((word) => texts.get(task).includes(word))
    : task.dataset[key] === wanted[key]));
  const shown = document.getElementById("shown");
  const pages = document.querySelector(".board .pages");
  const empty = document.querySelector(".board .empty");
  const taken = document.getElementById("taken");
  let chosen, page;

  // The address has the filters and the page, so links and the back button work.
  function read() {
    const params = new URLSearchParams(location.search);
    chosen = Object.fromEntries(keys.map((key) => [key, params.get(key) ?? ""]));
    page = Math.max(1, parseInt(params.get("page"), 10) || 1);
    for (const field of fields) field.value = chosen[field.name];
  }
  const address = (number) => {
    const params = new URLSearchParams(keys.filter((key) => chosen[key]).map((key) => [key, chosen[key]]));
    if (number > 1) params.set("page", number);
    return location.pathname + (params.size ? `?${params}` : "");
  };

  function update() {
    // Each button says how many tasks it would show, with the other filters as they are.
    for (const button of buttons) {
      const key = keyOf(button);
      const value = button.dataset[key];
      const count = tasks.filter((task) => fits(task, { ...chosen, [key]: value })).length;
      button.setAttribute("aria-pressed", String(chosen[key] === value));
      button.disabled = count === 0 && chosen[key] !== value;
      button.hidden = button.disabled && !tasks.some((task) => fits(task, { [key]: value })); // no task at all has it
      let number = button.querySelector("b");
      if (!number) button.append(number = document.createElement("b"));
      number.textContent = count;
    }
    const matching = tasks.filter((task) => fits(task, chosen));
    const last = Math.max(1, Math.ceil(matching.length / ON_PAGE));
    page = Math.min(page, last);
    const from = (page - 1) * ON_PAGE;
    const now = new Set(matching.slice(from, from + ON_PAGE));
    for (const task of tasks) task.hidden = !now.has(task);
    const filtered = keys.some((key) => chosen[key]);
    // data-one and data-many are like "1 open task" and "{1} open tasks", in the language of the page.
    const number = matching.length === 1 ? board.dataset.one : board.dataset.many.replace("{1}", matching.length);
    const fit = matching.length === 1 ? t("{1} fits these filters", number) : t("{1} fit these filters", number);
    shown.textContent = (filtered ? fit : number) + (last > 1 ? t(", {1} to {2} here", from + 1, from + now.size) : "");
    if (taken) taken.hidden = filtered; // it counts all of them, not only the ones that fit
    empty.hidden = matching.length > 0;
    pages.hidden = last === 1;
    pages.replaceChildren(...pageLinks(page, last, address));
  }

  function choose(key, value) {
    chosen[key] = value;
    page = 1;
    update();
    history.replaceState(null, "", address(page));
  }
  filters.addEventListener("click", (event) => {
    const button = event.target.closest("button");
    if (!button) return;
    choose(keyOf(button), button.dataset[keyOf(button)]);
  });
  filters.addEventListener("input", (event) => choose(event.target.name, event.target.value.trim()));
  pages.addEventListener("click", (event) => {
    const link = event.target.closest("a");
    if (!link || event.ctrlKey || event.metaKey || event.shiftKey) return; // a new tab
    event.preventDefault();
    history.pushState(null, "", link.href);
    page = Number(link.dataset.page);
    update();
    // The next tasks start at the top of the list, also for the keyboard.
    shown.scrollIntoView();
    board.querySelector("li:not([hidden]) a")?.focus({ preventScroll: true });
  });
  addEventListener("popstate", () => {
    read();
    update();
  });
  read();
  filters.hidden = false;
  update();
}
