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
    Object.assign(this, { tag, children: [], parent: null, hidden: false, className: "", id: "", style: {}, title: "", open: false, scrollTop: 0, clientWidth: 1000, values: {}, dataset: {}, value: "" });
    this.tabIndex = ["button", "input", "summary"].includes(tag) ? 0 : -1;
  }
  setAttribute(name, value) { this.values[name] = value; if (name === "class") this.className = value; }
  removeAttribute(name) { delete this.values[name]; }
  scrollIntoView() {}
  put(c) { if (c instanceof Element) c.parent = this; return c; }
  append(...all) { this.children.push(...all.map((c) => this.put(c instanceof Element ? c : String(c)))); }
  prepend(...all) { this.children.unshift(...all.map((c) => this.put(c))); }
  replaceChildren(...all) { for (const c of this.children) if (c instanceof Element) c.parent = null; this.children = []; this.append(...all); }
  get textContent() { return this.children.map((c) => (c instanceof Element ? c.textContent : c)).join(""); }
  set textContent(text) { this.replaceChildren(String(text)); }
  get all() { return this.children.flatMap((c) => (c instanceof Element ? [c, ...c.all] : [])); }
  // Only what page.js uses: "ul", "#id .class" and "button, input".
  querySelectorAll(what) {
    const is = (e, one) => (one[0] === "#" ? e.id === one.slice(1) : one[0] === "." ? e.className.split(" ").includes(one.slice(1)) : e.tag === one);
    const found = what.split(", ").flatMap((w) => w.split(" ").reduce((from, one) => from.flatMap((e) => e.all.filter((c) => is(c, one))), [this]));
    return this.all.filter((e) => found.includes(e)); // in the order of the page
  }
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
      if (name.startsWith("aria-")) e.values[name] = value;
    }
    at.append(e);
    if (!["meta", "link", "img", "input", "path", "rect", "circle"].includes(tag)) at = e;
  }
  const p = { asked: [], searched: [], gives: {}, now: 5000, view, fails: null, $: (id) => ids[id] };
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
    if (p.gives[name] && !how) {
      const found = p.gives[name](Object.fromEntries(new URLSearchParams(about)));
      return answer(!found.says, found);
    }
    p.asked.push(address.replace("/api/", ""));
    return p.fails ? answer(false, p.fails) : answer(true, null);
  };
  const context = vm.createContext({
    document, fetch, URLSearchParams, performance: { now: () => p.now }, addEventListener: (name, f) => (p.listen[name] = f), scrollTo() {}, Node: { DOCUMENT_POSITION_PRECEDING: 2 },
    setInterval() {}, clearTimeout() {}, setTimeout: (f) => (p.later = f), // a test calls p.later when the time is over
  });
  for (const [, file] of html.matchAll(/<script src="([a-z]+\.js)" defer>/g)) vm.runInContext(fs.readFileSync(path.join(__dirname, "static", file), "utf8"), context);
  p.open = async (id) => { vm.runInContext("openGuide", context)(id); await p.settle(); };
  p.settle = () => new Promise((done) => setTimeout(done, 5));
  p.show = async (next) => { p.view = next; p.$("closing").oncancel(); await p.settle(); p.asked.pop(); }; // any question brings the new view
  p.button = (text, where = document.body) => where.querySelectorAll("button").find((b) => b.textContent === text && b.checkVisibility());
  return p;
}

const views = (more) => ({
  top: "text", title: "Oopsdex is watching", text: "It looked.", note: "", ask: false, closing: false, startup: false, stopped: false, until: "", tray: true, items: [], news: [], extensions: [],
  programs: [], noProgram: "No program has an open connection.", hidden: "", unseen: [], onlyWarnings: false, look: "", colors: "", version: "1.2.3", looked: "1 program", lookedAt: "14:02", all: [], unread: [], known: [], protection: { looked: true, looking: false, about: "All of this is on.", checks: [] }, ...more,
});
const item = (id, name, more) => ({ id, name, says: "starts by itself with the computer", short: "in an unusual folder", why: "Why `" + name + "`.", do: "Do this:\n\n1. One\n2. Two", also: [], command: "/tmp/" + name, from: "a file", folder: true, gone: false, ...more });
const program = (name, count, more) => ({ name, file: "/opt/" + name, folder: "/opt", item: 0, short: "", addresses: Array.from({ length: count }, (_, n) => ({ address: "203.0.113." + n, port: 443, times: 1, near: false })), ...more });

test("the first start with something to look at shows it, and still asks", async () => {
  const p = page(views({ top: "item", title: "Look at these 2 programs", text: "", ask: true, items: [item(1, "alpha"), item(2, "beta")] }));
  await p.settle();
  assert.match(p.$("hero").textContent, /^1 of 2: alpha starts by itself with the computer\. Why alpha\.Do this:OneTwo/);
  assert.equal(p.$("ask").hidden, false);
  p.button("Look").onclick();
  assert.match(p.$("hero").textContent, /^2 of 2: beta/);
  p.now += 2000;
  p.button("Yes, start with the computer").onclick();
  await p.settle();
  assert.deepEqual(p.asked, ["startup?on=true"]);
});

test("the question is at the top when there is nothing to look at", async () => {
  const p = page(views({ top: "ask", title: "Keep watching after a restart?", text: "Oopsdex can start.", ask: true }));
  await p.settle();
  assert.equal(p.$("ask").hidden, true);
  assert.ok(p.button("Yes, start with the computer", p.$("hero")));
});

test("a double click is an answer about one program only", async () => {
  const p = page(views({ top: "item", title: "Look at these 2 programs", items: [item(1, "alpha"), item(2, "beta")] }));
  await p.settle();
  const know = p.button("I know this program");
  know.onclick();
  p.view = views({ top: "answer", title: "Oopsdex won't show alpha again", text: "It comes back.", items: [item(2, "beta")], known: [{ id: 1, name: "alpha", note: "" }] });
  know.onclick(); // before the page has changed
  await p.settle();
  p.now += 200;
  p.button("Undo").onclick(); // and after it
  p.button("Show the next one").onclick();
  await p.settle();
  assert.deepEqual(p.asked, ["know?id=1"]);
  assert.equal(p.$("title").textContent, "Oopsdex won't show alpha again");
  assert.doesNotMatch(p.$("hero").textContent, /beta/);
  p.now += 1000;
  p.button("Undo").onclick();
  await p.settle();
  assert.deepEqual(p.asked, ["know?id=1", "undo"]);
  assert.equal(p.$("known").hidden, false);
});

test("the page with the connections has the same answer in the same place", async () => {
  const p = page(views({ top: "item", title: "One program", items: [item(1, "alpha")], programs: [program("alpha", 1, { item: 1 })], noProgram: "" }));
  await p.settle();
  p.$("to-net").onclick();
  p.view = views({ top: "answer", title: "Oopsdex won't show alpha again", text: "It comes back." });
  p.button("I know it", p.$("card")).onclick();
  await p.settle();
  assert.match(p.$("card").textContent, /^Oopsdex won't show alpha again.*UndoOK$/);
});

test("it says that it can't see everything, on Home and on Connections", async () => {
  const hidden = "Your computer talks to 2 addresses, but Oopsdex can't see which programs do that.";
  const p = page(views({ noProgram: "", hidden, unseen: ["a", "b"] }));
  await p.settle();
  assert.ok(p.$("online").textContent.includes(hidden));
  p.$("to-net").onclick();
  assert.equal(p.$("map").textContent, hidden);
  assert.doesNotMatch(p.$("net").textContent, /No program/);
  await p.show(views({ noProgram: "", hidden, unseen: ["a", "b"], programs: [program("chat", 1)] }));
  assert.ok(p.$("unseen").textContent.startsWith(hidden));
  assert.ok(p.$("unseen").textContent.includes("Show the details (2)"));
});

test("a program is next to its own addresses", async () => {
  const p = page(views({ programs: [program("many", 60), program("one", 1)], noProgram: "" }));
  await p.settle();
  p.$("to-net").onclick();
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
  const p = page(views({ top: "item", title: "One program", items: [item(1, "alpha")] }));
  await p.settle();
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
  const p = page(views({ programs: [program("chat", 1)], noProgram: "" }));
  await p.settle();
  let stopped = 0;
  const tab = (shiftKey) => p.listen.keydown({ key: "Tab", shiftKey, preventDefault: () => stopped++ });
  p.$("stop").focus(); // the last one, because "Quit" is hidden
  tab(false);
  assert.equal(p.document.activeElement, p.$("to-home"));
  tab(true);
  assert.equal(p.document.activeElement, p.$("stop"));
  assert.equal(stopped, 2);
  p.$("online-net").focus();
  tab(false);
  assert.equal(stopped, 2); // the system does it
  await p.show(views({ closing: true }));
  p.$("closing-stay").focus();
  tab(false);
  assert.equal(p.document.activeElement, p.$("closing-close"));
});

test("the end of a long name stays", async () => {
  const p = page(views({ news: [{ name: "invoice from the company in march.pdf.exe", says: "starts by itself", command: "/tmp/x", from: "a file", at: "14:02" }] }));
  await p.settle();
  const name = p.$("news").querySelector("b");
  assert.deepEqual(name.children.map((c) => c.textContent), ["invoice from the company in mar", "ch.pdf.exe"]);
  assert.ok(p.$("news").textContent.includes("Show the command"));
});

test("the keys for the size of the text", async () => {
  const p = page(views());
  await p.settle();
  for (const key of ["+", "=", "-", "0", "a"]) p.listen.keydown({ key, ctrlKey: true, preventDefault() {} });
  p.listen.keydown({ key: "-", preventDefault() {} });
  assert.deepEqual(p.asked, ["zoom?by=1", "zoom?by=1", "zoom?by=-1", "zoom?by=0"]);
});

// ---- The menu ----

const visible = (p) => p.document.querySelectorAll("main").filter((m) => !m.hidden).map((m) => m.id);

test("the menu opens one page, and the keyboard goes to its heading", async () => {
  const p = page(views(), () => found([]));
  await p.settle();
  assert.deepEqual(visible(p), ["home"]);
  const buttons = p.$("menu").querySelectorAll("button");
  assert.deepEqual(buttons.map((b) => b.id), p.document.querySelectorAll("main").map((m) => "to-" + m.id).filter((id) => id !== "to-guide")); // other pages open it
  for (const b of [...buttons.slice(1), buttons[0]]) {
    b.onclick();
    await p.settle();
    const name = b.id.slice(3);
    assert.deepEqual(visible(p), [name]);
    assert.equal(p.document.activeElement, p.document.querySelector("#" + name + " h1"), name);
    assert.deepEqual(buttons.filter((o) => o.values["aria-current"] === "page"), [b]);
  }
});

test("every page has one main button at most in its top", async () => {
  for (const view of [views({ top: "ask", ask: true }), views({ top: "item", ask: true, items: [item(1, "alpha"), item(2, "beta")] }), views({ top: "answer", items: [item(2, "beta")] }), views({ stopped: true })]) {
    const p = page(view, () => found([]));
    await p.settle();
    for (const main of p.document.querySelectorAll("main")) assert.ok(main.querySelectorAll(".hero .main").length <= 1, main.id);
  }
});

test("the menu says on each page that there is something to look at", async () => {
  const p = page(views({ top: "item", items: [item(1, "alpha"), item(2, "beta")] }));
  await p.settle();
  p.$("to-settings").onclick();
  assert.match(p.$("to-home").textContent, /^Home ?2 ?to look at$/);
  assert.equal(p.$("count").checkVisibility(), true);
  await p.show(views());
  assert.equal(p.$("count").hidden, true);
});

test("Look on the page with the connections goes to the program on Home", async () => {
  const p = page(views({ top: "item", title: "Look at these 2 programs", items: [item(1, "alpha"), item(2, "beta")], programs: [program("beta", 1, { item: 2 })], noProgram: "" }));
  await p.settle();
  p.$("online-net").onclick();
  assert.deepEqual(visible(p), ["net"]);
  p.button("See what to do").onclick();
  assert.deepEqual(visible(p), ["home"]);
  assert.match(p.$("hero").textContent, /^2 of 2: beta/);
  assert.equal(p.document.activeElement, p.$("title"));
});

// ---- Malware ----

const kinds = [{ id: "stealer", title: "Steals passwords", count: 141 }, { id: "worm", title: "Spreads by itself", count: 2 }];
const family = (id, name, more) => ({ id, name, kind: "steals passwords", about: "Steals the passwords of `" + name + "`.", facts: "On Windows.", links: ["attack.mitre.org"], ...more });
const found = (families, more) => ({ all: 143, kinds, count: families.length, families, unsure: false, source: "The list.\n\nThe license.", ...more });
const families = (n, from = 1) => Array.from({ length: n }, (_, i) => family(from + i, "Name " + (from + i)));

async function typed(p, text) {
  p.$("search").value = text;
  p.$("search").oninput();
  p.later();
  await p.settle();
}

test("the page Malware asks for nothing before somebody opens it", async () => {
  const p = page(views(), () => found([]));
  await p.settle();
  assert.deepEqual(p.searched, []);
  p.$("to-malware").onclick();
  await p.settle();
  assert.equal(p.searched.length, 1);
  assert.deepEqual(p.$("kinds").querySelectorAll("button").map((b) => b.textContent), ["Steals passwords141", "Spreads by itself2"]);
  assert.equal(p.$("found").hidden, true);
});

test("a kind shows its malware, some at a time", async () => {
  const p = page(views(), ({ kind, most }) => found(kind ? families(Math.min(141, most)) : [], { count: kind ? 141 : 0 }));
  await p.settle();
  p.$("to-malware").onclick();
  await p.settle();
  p.button("Steals passwords141").onclick();
  await p.settle();
  assert.equal(p.$("kinds").hidden, true);
  assert.equal(p.$("found-title").textContent, "Steals passwords");
  assert.equal(p.document.activeElement, p.$("found-title"));
  assert.equal(p.$("families").children.length, 60);
  p.$("most").onclick();
  await p.settle();
  assert.equal(p.$("families").children.length, 120);
  p.$("most").onclick();
  await p.settle();
  assert.equal(p.$("families").children.length, 141);
  assert.equal(p.$("most").hidden, true);
  p.$("to-kinds").onclick();
  await p.settle();
  assert.equal(p.$("found").hidden, true);
  assert.equal(p.document.activeElement, p.button("Steals passwords141"));

  // A search is always in all kinds, and without a word, all kinds are there again.
  p.button("Steals passwords141").onclick();
  await p.settle();
  await typed(p, "lumma");
  assert.equal(p.searched.at(-1).kind, "");
  await typed(p, "");
  assert.equal(p.$("kinds").hidden, false);
});

test("a search shows the first one, and asks Go for the text as it is", async () => {
  const name = "Trojan:Win32/LummaStealer.A!MTB";
  const p = page(views(), ({ text }) => found(text === name ? [family(7, "Lumma Stealer", { links: ["attack.mitre.org", "blog.example.org"] })] : []));
  await p.settle();
  p.$("to-malware").onclick();
  await p.settle();
  await typed(p, name);
  assert.equal(p.searched.at(-1).text, name);
  assert.equal(p.$("found-title").textContent, "1 found");
  assert.equal(p.$("heard").textContent, "1 found");
  assert.match(p.$("family").textContent, /^Lumma StealerSteals the passwords of Lumma Stealer\.On Windows\./);
  p.button("Read more on blog.example.org").onclick();
  await p.settle();
  assert.deepEqual(p.asked, ["source?id=7&link=1"]);
  await typed(p, "");
  assert.equal(p.$("kinds").hidden, false);
});

test("a slow answer doesn't take the place of a newer one", async () => {
  const waits = {};
  const p = page(views(), ({ text }) => (text ? new Promise((done) => (waits[text] = () => done(found([family(1, text)])))) : found([])));
  await p.settle();
  p.$("to-malware").onclick();
  await p.settle();
  await typed(p, "lu");
  await typed(p, "lumma");
  waits.lumma();
  await p.settle();
  waits.lu();
  await p.settle();
  assert.match(p.$("family").textContent, /^lumma/);
});

test("without a result, the page doesn't calm anybody", async () => {
  const p = page(views(), () => found([]));
  await p.settle();
  p.$("to-malware").onclick();
  await p.settle();
  await typed(p, "Trojan:Win32/Wacatac.B!ml");
  assert.equal(p.$("found-title").textContent, "Nothing found");
  assert.equal(p.$("nothing").checkVisibility(), true);
  assert.equal(p.$("two").hidden, true);
  assert.match(p.$("nothing").textContent, /do what your antivirus program says/);
});

test("the arrows open the next malware, and Tab leaves the list", async () => {
  const p = page(views(), ({ text }) => found(text ? families(3) : []));
  await p.settle();
  p.$("to-malware").onclick();
  await p.settle();
  await typed(p, "name");
  const rows = p.$("families").querySelectorAll("li");
  const press = (key) => p.$("families").onkeydown({ key, preventDefault() {} });
  assert.deepEqual(rows.map((r) => r.tabIndex), [0, -1, -1]);
  press("ArrowUp");
  assert.equal(p.document.activeElement, rows[0]);
  press("ArrowDown");
  assert.equal(p.document.activeElement, rows[1]);
  assert.match(p.$("family").textContent, /^Name 2/);
  assert.deepEqual(rows.map((r) => r.values["aria-selected"]), ["false", "true", "false"]);
  press("End");
  press("ArrowDown");
  assert.match(p.$("family").textContent, /^Name 3/);
  assert.deepEqual(rows.map((r) => r.tabIndex), [-1, -1, 0]);
});

// ---- Settings ----

test("the settings show what is chosen, and only say what changes", async () => {
  const p = page(views({ startup: true, onlyWarnings: true, look: "dark", colors: "dark" }));
  await p.settle();
  assert.equal(p.document.documentElement.dataset.colors, "dark");
  p.$("to-settings").onclick();
  const on = () => ["startup", "notices-all", "notices-warnings", "look-same", "look-light", "look-dark"].filter((id) => p.$(id).checked);
  assert.deepEqual(on(), ["startup", "notices-warnings", "look-dark"]);
  assert.equal(p.$("version").textContent, "1.2.3");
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
  assert.deepEqual(p.asked, ["look?is=light", "look?is=", "notices?only=true", "startup?on=true"]);
});

test("a link is only a name", async () => {
  const p = page(views());
  await p.settle();
  p.$("to-settings").onclick();
  for (const id of ["privacy", "license", "report", "star", "tasks"]) {
    p.$(id).onclick();
    await p.settle();
  }
  assert.deepEqual(p.asked, ["link?to=privacy", "link?to=license", "link?to=report", "link?to=star", "link?to=tasks"]);
});

test("it says that it copied the link, but only if it did", async () => {
  const p = page(views());
  await p.settle();
  p.$("to-settings").onclick();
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

// ---- A guide ----

const step = (title, more) => ({ title, text: "Type `ufw` there.", commands: "", link: "", ...more });
const guideOf = (id, more) => ({ id, title: "Install the updates", why: "Updates close holes.", version: "Windows 11", opens: true, opened: false, check: { id: "updates", name: "Windows Update", state: "old", text: "47 days old", reason: "", guide: id }, steps: [step("Open it"), step("Type this", { commands: "sudo ufw enable", link: "Ubuntu: firewall" })], ...more });

test("a guide shows its steps, and only says which step it means", async () => {
  const p = page(views());
  p.gives.guide = ({ id }) => guideOf(id);
  await p.settle();
  p.$("to-settings").onclick();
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
  p.$("to-home").onclick();
  await p.open("x");
  assert.deepEqual(visible(p), ["home"]);
  assert.equal(p.$("problem").hidden, false);
});
