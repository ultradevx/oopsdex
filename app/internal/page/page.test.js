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
  // Only what page.js uses: "ul", "#id .class" and "button, input".
  querySelectorAll(what) {
    const is = (e, one) => (one[0] === "#" ? e.id === one.slice(1) : one[0] === "." ? e.className.split(" ").includes(one.slice(1)) : e.tag === one);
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
      if (name.startsWith("aria-")) e.values[name] = value;
    }
    at.append(e);
    if (!["meta", "link", "img", "input", "path", "rect", "circle"].includes(tag)) at = e;
  }
  const p = { asked: [], searched: [], gives: { history: () => history(), scan: () => scanned({ state: "ready", mark: "", when: "" }), code: () => checked({ state: "ready", title: "Check your code" }) }, now: 5000, view, fails: null, $: (id) => ids[id] };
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
  top: "text", title: "Oopsdex is watching", text: "It looked.", note: "", first: false, tea: false, closing: false, startup: false, stopped: false, until: "", tray: true, items: [], news: [], extensions: [],
  programs: [], noProgram: "No program has an open connection.", hidden: "", unseen: [], onlyWarnings: false, weekly: false, downloads: true, look: "", colors: "", version: "1.2.3", looked: "1 program", lookedAt: "14:02", all: [], unread: [], known: [], starting: { mark: "ok", text: "14 programs start by themselves, nothing new" }, protection: { looked: true, looking: false, about: "All of this is on.", checks: [] }, scan: { running: false, now: "", last: "The last scan was today at 14:10, and found nothing.", count: 0, first: null, downloads: { mark: "ok", text: "Each new program and archive is checked" } }, code: { asks: "", project: "", running: false }, ...more,
});
const item = (id, name, more) => ({ id, name, says: "starts by itself with the computer", short: "in an unusual folder", why: "Why `" + name + "`.", do: "Do this:\n\n1. One\n2. Two", also: [], command: "/tmp/" + name, from: "a file", folder: true, gone: false, ...more });
const program = (name, count, more) => ({ name, file: "/opt/" + name, folder: "/opt", item: 0, short: "", addresses: Array.from({ length: count }, (_, n) => ({ address: "203.0.113." + n, port: 443, times: 1, near: false })), ...more });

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
  p.$("to-history").onclick();
  await p.settle();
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
  assert.deepEqual(buttons.map((b) => b.id), p.document.querySelectorAll("main").map((m) => "to-" + m.id).filter((id) => !["to-guide", "to-first", "to-tea", "to-code", "to-remove"].includes(id))); // these open in another way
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
  for (const view of [views({ first: true }), views({ top: "item", items: [item(1, "alpha"), item(2, "beta")] }), views({ top: "answer", items: [item(2, "beta")] }), views({ stopped: true })]) {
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
const family = (id, name, more) => ({ id, name, kind: "steals passwords", kindId: "stealer", about: "Steals the passwords of `" + name + "`.", facts: "On Windows.", links: ["attack.mitre.org"], ...more });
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
  const p = page(views({ startup: true, onlyWarnings: true, weekly: true, look: "dark", colors: "dark" }));
  await p.settle();
  assert.equal(p.document.documentElement.dataset.colors, "dark");
  p.$("to-settings").onclick();
  const on = () => ["startup", "weekly", "notices-all", "notices-warnings", "look-same", "look-light", "look-dark"].filter((id) => p.$(id).checked);
  assert.deepEqual(on(), ["startup", "weekly", "notices-warnings", "look-dark"]);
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
  p.$("weekly").onchange({ target: { checked: true } });
  await p.settle();
  assert.deepEqual(p.asked, ["look?is=light", "look?is=", "notices?only=true", "startup?on=true", "weekly?on=true"]);
});

test("the settings have everything that somebody can choose, and what Oopsdex sends", async () => {
  const p = page(views());
  await p.settle();
  p.$("to-settings").onclick();
  const seen = p.$("settings").textContent;
  for (const says of ["Start with the computer", "Check new downloads", "NoticesAll new thingsOnly warnings", "LookLike the computerLightDark", "weekly summary as a notice", "What Oopsdex sends", "Nothing. It has no account", "Version1.2.3", "License", "Tell us what's wrong"]) assert.ok(seen.includes(says), says);
  const choices = p.$("settings").querySelectorAll("input");
  assert.deepEqual(choices.filter((c) => c.checked).map((c) => c.id), ["downloads", "notices-all", "look-same"]); // the summary is off at first
  for (const c of choices) assert.equal(c.parent.tag, "label", c.id); // so a click on the words works, and a screen reader says them
  for (const text of ["Read our privacy page", "Read it", "Report a problem"]) {
    p.button(text, p.$("settings")).onclick();
    await p.settle();
  }
  assert.deepEqual(p.asked, ["link?to=privacy", "link?to=license", "link?to=report"]);
});

test("a link is only a name", async () => {
  const p = page(views());
  await p.settle();
  p.$("to-settings").onclick();
  for (const id of ["privacy", "license", "report", "star", "tasks", "donate"]) {
    p.$(id).onclick();
    await p.settle();
  }
  assert.deepEqual(p.asked, ["link?to=privacy", "link?to=license", "link?to=report", "link?to=star", "link?to=tasks", "link?to=donate"]);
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

// ---- A scan ----

const scanned = (more) => ({ state: "done", title: "Nothing found", text: "It looked at 2 files.", mark: "nothing found", percent: -1, file: "", stopping: false, when: "today at 14:10", parts: [], findings: [], extensions: [], missed: [], left: [], known: "", guide: "", ...more });
const finding = (id, more) => ({ id, result: "look", current: true, weak: false, title: "a.pdf.exe: two endings", name: "a.pdf.exe", short: "two endings", about: "", calls: "", note: "", reasons: [{ title: "Two endings", why: "The real one is the last one.", code: "", from: "" }], steps: [{ title: "Did you expect this file?", text: "If not, delete it.", done: false, does: "", guide: "" }], facts: [{ name: "SHA-256", text: "abab" }], moved: false, move: true, know: true, hide: true, again: false, folder: true, busy: false, ...more });
const malware = (id, more) => finding(id, {
  result: "malware", title: "Lumma Stealer is in your downloads", name: "invoice.pdf.exe", short: "malware", about: "It steals passwords.", calls: "Microsoft Defender calls it Trojan:Win32/LummaStealer.", reasons: [], move: false, know: false, hide: false, again: true,
  steps: [{ title: "Don't open it.", text: "Move it.", done: false, does: "move", guide: "" }, { title: "Did you open it already?", text: "There is more to do.", done: false, does: "opened", guide: "guides/opened/stealer" }, { title: "Let Windows look at the whole computer.", text: "Open it.", done: false, does: "panel", guide: "guides/windows/antivirus" }],
  ...more,
});

// scanPage opens the page Scan with this answer of Go. p.scan can change it.
async function scanPage(answer) {
  const p = page(views());
  p.scan = answer;
  p.gives.scan = () => p.scan;
  p.gives.guide = ({ id }) => guideOf(id, { check: null });
  await p.settle();
  p.$("to-scan").onclick();
  await p.settle();
  p.now += 2000;
  p.next = async (answer) => { p.scan = answer; await p.show(p.view); await p.settle(); p.now += 2000; };
  p.click = async (text) => { p.button(text).onclick(); await p.settle(); p.now += 2000; };
  p.sign = () => { const m = p.$("scan-hero").querySelector("svg"); return m && m.className; };
  p.buttons = () => p.$("scan").querySelectorAll("button").filter((b) => b.checkVisibility() && !p.$("scan-code").contains(b)).map((b) => b.textContent);
  return p;
}

test("each result of a scan looks different, and nobody looked is never a tick", async () => {
  const p = await scanPage(scanned({ state: "ready", title: "Scan this computer", mark: "", when: "" }));
  assert.equal(p.sign(), null);
  assert.match(p.$("scan-hero").textContent, /The last scan was today at 14:10/);
  assert.deepEqual(p.buttons(), ["Scan this computer", "Check a file", "Check a folder"]);
  await p.next(scanned());
  assert.equal(p.$("scan-title").textContent, "Nothing found");
  assert.equal(p.sign(), "mark ok");
  assert.equal(p.$("scan-missed").hidden, true);

  await p.next(scanned({ title: "Nobody looked at your files", mark: "not scanned", guide: "guides/debian/antivirus", parts: [{ title: "Downloads", text: "3 files, 3 not scanned", mark: "ask" }], missed: [{ where: "Downloads", count: "3 files", why: "No antivirus program is installed.", files: ["/a", "/b"], more: 1 }] }));
  assert.equal(p.$("scan-title").textContent, "Nobody looked at your files");
  assert.equal(p.sign(), "mark ask");
  assert.equal(p.$("scan-parts").querySelector("svg").className, "mark ask");
  assert.equal(p.$("scan-missed").textContent, "Nobody knows whether there is malware hereDownloads: 3 filesNo antivirus program is installed.Show them/a/band 1 more");
  await p.click("Show me how to get an antivirus");
  assert.deepEqual(visible(p), ["guide"]);

  p.$("to-scan").onclick();
  await p.next(scanned({ title: "There was nothing to scan", mark: "nothing to scan" }));
  assert.equal(p.sign(), "mark wait");
  await p.next(scanned({ title: "The scan was stopped", mark: "not scanned" }));
  assert.equal(p.sign(), "mark ask");
  await p.next(scanned({ title: "x", mark: "malware", findings: [malware(1)] }));
  assert.equal(p.$("scan-title").textContent, "Lumma Stealer is in your downloads");
  await p.next(scanned({ title: "x", mark: "unwanted", findings: [malware(1, { result: "unwanted", title: "An unwanted program is in your downloads" })] }));
  assert.equal(p.$("scan-title").textContent, "An unwanted program is in your downloads");
  assert.equal(p.$("scan-steps").querySelector("h2").textContent, "What to do");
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
  assert.deepEqual(p.$("scan-parts").querySelectorAll("svg").map((m) => m.className), ["mark ok", "mark now"]);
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

test("malware: move it away, undo, and what to do if somebody opened it", async () => {
  const p = await scanPage(scanned({ title: "x", mark: "malware", findings: [malware(7)] }));
  assert.equal(p.$("scan-hero").querySelector("p").textContent, "It steals passwords. It's in invoice.pdf.exe. Microsoft Defender calls it Trojan:Win32/LummaStealer.");
  assert.deepEqual(p.buttons(), ["Look at it again", "Move it away", "Yes, I did", "No", "Open the settings"]);
  assert.ok(!p.buttons().some((b) => /run|start|open it|folder/i.test(b)), "a button could start it");
  const move = p.button("Move it away");
  move.focus();
  p.scan = scanned({ title: "x", mark: "malware", findings: [malware(7, { moved: true, hide: true, again: false, title: "invoice.pdf.exe is in the quarantine", steps: [{ title: "Move the file away.", text: "It's in the quarantine now.", done: true, does: "undo", guide: "" }, malware(7).steps[1]] })] });
  await p.click("Move it away");
  assert.deepEqual(p.asked, ["found/move?id=7"]);
  assert.equal(p.document.activeElement.textContent, "Undo"); // the keyboard goes on where it was
  assert.equal(p.$("scan-do").querySelector("svg").className, "mark ok");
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

test("a warning sign says why, and has no button that starts the file", async () => {
  const p = await scanPage(scanned({ title: "x", mark: "look", findings: [finding(3)] }));
  assert.equal(p.$("scan-hero").querySelector("p").textContent, "The real one is the last one.");
  assert.deepEqual(p.buttons(), ["Show the folder", "I know it", "Move it away"]);
  for (const b of ["Show the folder", "I know it", "Move it away"]) await p.click(b);
  assert.deepEqual(p.asked, ["found/folder?id=3", "found/know?id=3", "found/move?id=3"]);
});

test("a double click on I know it is an answer about one file only", async () => {
  const p = await scanPage(scanned({ title: "x", mark: "look", findings: [finding(3), finding(4, { name: "b.exe", title: "b.exe: two endings" })] }));
  assert.match(p.$("scan-hero").textContent, /^1 of 2The/);
  p.scan = scanned({ title: "x", mark: "look", findings: [finding(4, { name: "b.exe", title: "b.exe: two endings" })] });
  p.button("I know it").onclick();
  await p.settle();
  p.button("I know it").onclick();
  await p.settle();
  assert.deepEqual(p.asked, ["found/know?id=3"]);
  assert.equal(p.$("scan-title").textContent, "b.exe: two endings");
});

test("files that nobody signed don't come to the top, but somebody can look at them", async () => {
  const p = await scanPage(scanned({ title: "Nobody signed 1 file", mark: "look", findings: [finding(5, { weak: true, name: "tool.exe", title: "tool.exe: nobody signed it" })] }));
  assert.equal(p.$("scan-title").textContent, "Nobody signed 1 file");
  assert.equal(p.$("scan-weak").hidden, false);
  await p.click("Look");
  assert.equal(p.$("scan-title").textContent, "tool.exe: nobody signed it");
});

test("a new scan and a chosen file", async () => {
  const p = await scanPage(scanned());
  for (const b of ["Scan this computer", "Check a file", "Check a folder"]) await p.click(b);
  assert.deepEqual(p.asked, ["scan/start", "scan/choose?what=file", "scan/choose?what=folder"]);
});

// ---- Check your code ----

const checked = (more) => ({ state: "done", title: "2 possible problems in your code", text: "Oopsdex read 9 files of shop.", mark: "", percent: -1, file: "", stopping: false, findings: [], more: 0, missed: [], left: [], ...more });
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
  p.$("to-scan").onclick();
  await p.settle();
  p.now += 2000;
  p.click = async (text, where) => { p.button(text, where).onclick(); await p.settle(); };
  await p.click("Show the result of shop");
  return p;
}

test("the page Scan leads to the code, and the menu stays at Scan", async () => {
  const p = await codePage(checked({ findings: [risky(1, [place(4)])] }));
  assert.deepEqual(visible(p), ["code"]);
  assert.equal(p.$("to-scan").values["aria-current"], "page");
  assert.equal(p.document.activeElement, p.$("code-title"));
  p.$("to-scan").onclick();
  await p.settle();
  assert.match(p.$("scan-code").textContent, /For developers/);
  await p.click("Choose a project");
  assert.deepEqual(p.asked, ["code/choose"]);
});

test("a problem shows its line, its risk and its fix, and only says which place it means", async () => {
  const p = await codePage(checked({ findings: [risky(1, [place(4, { from: 2, fixed: "db.query(q, [id])" })])] }));
  const row = p.$("code-found").querySelector("li");
  assert.match(row.textContent, /^SQL injection api\/orders\.js, line 4/);
  assert.match(row.textContent, /4db\.query\("SELECT " \+ id\)A visitor can choose the value\. It comes from line 2\.Somebody can read users\./);
  const fix = row.querySelector(".fix");
  assert.equal(fix.checkVisibility(), false);
  const shows = p.button("Show me the fix");
  assert.equal(shows.values["aria-expanded"], "false");
  shows.onclick();
  assert.equal(fix.checkVisibility(), true);
  assert.deepEqual([shows.textContent, shows.values["aria-expanded"]], ["Hide the fix", "true"]);
  assert.equal(fix.textContent, 'You can change this line to:db.query(q, [id])First.1Use ?.a\n  bA list2Test it.Code without this problem looks like this:db.query("SELECT ?", [id])Read more on owasp.org');
  await p.click("Show the file");
  await p.click("Read more on owasp.org");
  assert.deepEqual(p.asked, ["code/folder?id=4", "code/link?id=1&n=0"]);
  assert.equal(p.button("Show the file").values["aria-label"], "Show the file api/orders.js, line 4");
  assert.equal(p.$("code-found").querySelector(".fix").checkVisibility(), true); // it stays open
});

test("code from outside never becomes a part of the page", async () => {
  const p = await codePage(checked({ findings: [risky(1, [place(4, { text: "<img src=x onerror=alert(1)>", file: "<b>.js" })])] }));
  assert.equal(p.$("code-found").querySelectorAll("img").length, 0);
  assert.match(p.$("code-found").textContent, /<b>\.js, line 4.*<img src=x onerror=alert\(1\)>/);
});

test("many places and many problems come in parts", async () => {
  const p = await codePage(checked({ more: 30, findings: [risky(1, [place(1), place(2), place(3)], { count: 60 })] }));
  p.gives["code/places"] = ({ id, from }) => (id === "1" ? Array.from({ length: Math.min(50, 60 - from) }, (_, n) => place(Number(from) + n + 1)) : { says: "gone" });
  const places = () => p.$("code-found").querySelectorAll(".places li").length;
  assert.equal(places(), 3);
  await p.click("Show more places. 57 are left");
  assert.equal(places(), 53);
  assert.equal(p.document.activeElement.values["aria-label"], "Show the file api/orders.js, line 4"); // the first new one
  await p.click("Show more places. 7 are left");
  assert.equal(places(), 60);
  assert.doesNotMatch(p.$("code-found").textContent, /are left/);
  assert.equal(p.most, "20");
  await p.click("Show 20 more problems of 30");
  assert.equal(p.most, "40");
});

test("while it reads, it shows where it is, and somebody can stop it", async () => {
  const p = await codePage(checked({ state: "running", title: "Reading shop", percent: 40, file: "api/orders.js" }));
  assert.equal(p.$("code-bar").checkVisibility(), true);
  assert.equal(p.$("code-bar").values["aria-valuenow"], 40);
  assert.match(p.$("code-hero").textContent, /api\/orders\.js/);
  await p.click("Stop");
  assert.deepEqual(p.asked, ["code/stop"]);
  p.answer = checked({ title: "No known problem in what Oopsdex could read", mark: "ask", missed: [{ where: "Large files", count: "1 file", why: "Too big.", files: ["huge.js"], more: 0 }], left: [{ where: "Tests", count: "2 files", why: "On purpose.", files: ["a", "b"], more: 0 }] });
  p.later();
  await p.settle();
  assert.equal(p.$("code-bar").hidden, true);
  assert.equal(p.$("code-hero").querySelector("svg").className, "mark ask"); // no tick with a gap
  assert.match(p.$("code-missed").textContent, /couldn't read.*Large files.*1 file.*Too big/);
  assert.match(p.$("code-left").textContent, /left out on purpose \(1\).*Tests/);
  await p.click("Check again");
  await p.click("Another project");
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

const summary = (more) => ({ running: false, now: "", last: "The last scan was today at 14:10, and found nothing.", count: 0, first: null, downloads: { mark: "ok", text: "Each new program and archive is checked" }, ...more });

test("Home has the last scan and one yellow button, also when somebody stopped the looks", async () => {
  for (const [more, buttons] of [[{}, ["Scan now", "Check a file"]], [{ stopped: true, title: "Paused until 15:00" }, ["Scan now", "Check a file", "Watch again"]]]) {
    const p = page(views(more));
    await p.settle();
    assert.match(p.$("hero").textContent, /^The last scan was today at 14:10/);
    assert.deepEqual(p.$("hero").querySelectorAll("button").map((b) => b.textContent), buttons);
    assert.deepEqual(p.$("home").querySelectorAll(".main").filter((b) => b.checkVisibility()).map((b) => b.textContent), ["Scan now"]);
    p.button("Check a file").onclick();
    await p.settle();
    p.button("Scan now").onclick();
    await p.settle();
    assert.deepEqual(p.asked, ["scan/choose?what=file", "scan/start"]);
    assert.deepEqual(visible(p), ["scan"]);
  }
});

test("Home shows a scan that runs, and then what it found", async () => {
  const p = page(views({ scan: summary({ running: true, now: "Looking at your downloads" }) }));
  await p.settle();
  assert.match(p.$("hero").textContent, /^A scan is running\. Looking at your downloads\./);
  assert.ok(p.button("Show the scan") && !p.button("Scan now"));
  await p.show(views({ scan: summary({ count: 2, first: malware(7) }) }));
  p.now += 2000;
  assert.equal(p.$("title").textContent, "Lumma Stealer is in your downloads");
  assert.equal(p.$("count").querySelector("span").textContent, "2");
  p.gives.scan = () => scanned({ title: "x", mark: "malware", findings: [finding(3), malware(7)] });
  p.button("See what to do").onclick();
  await p.settle();
  assert.deepEqual(visible(p), ["scan"]);
  assert.equal(p.$("scan-title").textContent, "Lumma Stealer is in your downloads"); // not the first of its list
});

test("what the watcher found stays the first thing", async () => {
  const p = page(views({ top: "item", title: "One program", items: [item(1, "alpha")], scan: summary({ count: 1, first: malware(7) }) }));
  await p.settle();
  assert.equal(p.$("title").textContent, "One program");
  assert.match(p.$("more").textContent, /invoice\.pdf\.exemalwareLook$/);
  assert.equal(p.$("count").querySelector("span").textContent, "2");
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

// ---- History ----

const history = (more) => ({ week: "There was no scan in the last seven days.", said: "", kept: [], broken: [], days: [], more: 0, problems: [], ...more });
const inQuarantine = (id, more) => ({ id, name: id + ".exe", why: "Microsoft Defender warns about it.", where: "/home/sara/" + id + ".exe", when: "Moved today at 11:42.", ask: true, ...more });

test("nothing is deleted or brought back without a clear yes", async () => {
  const p = page(views({ known: [{ id: 4, name: "shop.exe", note: "" }] }));
  const v = history({ kept: [inQuarantine("bad"), inQuarantine("odd", { ask: false })], days: [{ name: "Today", rows: [{ time: "14:10", mark: "ok", text: "Scan of this computer: nothing found", more: [] }, { time: "11:42", mark: "bad", text: "Scan of this computer: it found 1 thing to look at", more: ["Lumma Stealer is in your downloads: /a"] }] }] });
  p.gives.history = () => v;
  await p.settle();
  p.$("to-history").onclick();
  await p.settle();
  assert.deepEqual(p.$("days").querySelectorAll("svg").map((m) => m.className), ["mark ok", "mark bad"]);
  assert.match(p.$("days").textContent, /^Today14:10Scan of this computer: nothing found11:42/);
  const click = async (b) => { b.onclick(); await p.settle(); };

  for (const [text, asks] of [["Bring it back", "kept/back?id=bad&sure=true"], ["Delete for good", "kept/delete?id=bad&sure=true"], ["Delete the history", "history/delete?sure=true"]]) {
    await click(p.button(text));
    assert.equal(p.$("sure").open, true);
    assert.equal(p.document.activeElement, p.$("sure-no"));
    assert.deepEqual(p.asked, []);
    await click(p.$("sure-no"));
    assert.equal(p.$("sure").open, false);
    assert.deepEqual(p.asked, []);
    await click(p.button(text));
    await click(p.$("sure-yes"));
    assert.deepEqual(p.asked, [asks]);
    p.asked.length = 0;
  }
  await click(p.$("kept").querySelectorAll("button")[2]); // nobody warns about this one
  assert.equal(p.$("sure").open, false);
  p.$("known").querySelector("details").open = true;
  await click(p.button("Take back"));
  assert.deepEqual(p.asked, ["kept/back?id=odd&sure=false", "back?id=4"]);
});

test("a long history comes in parts", async () => {
  const p = page(views()), asked = [];
  p.gives.history = ({ most }) => { asked.push(most); return history({ more: 10, problems: ["Oopsdex couldn't read the quarantine."] }); };
  await p.settle();
  p.$("to-history").onclick();
  await p.settle();
  assert.equal(p.$("no-days").hidden, false);
  assert.equal(p.$("history-delete").hidden, true);
  assert.equal(p.$("history-problems").hidden, false);
  p.$("days-more").onclick();
  await p.settle();
  assert.deepEqual(asked, ["60", "120"]);
});

test("new downloads have a switch, and Home says when it is off", async () => {
  const p = page(views({ downloads: false, scan: summary({ downloads: { mark: "wait", text: "Off. Oopsdex doesn't look at new ones" } }) }));
  await p.settle();
  assert.match(p.$("protection").textContent, /DownloadsOff\. Oopsdex doesn't look at new onesTurn it on/);
  p.button("Turn it on").onclick();
  await p.settle();
  p.$("to-settings").onclick();
  await p.settle();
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
  p.click = async (text) => { p.now += 2000; p.button(text).onclick(); await p.settle(); };
  p.step = () => p.$("first-steps").querySelectorAll("li").findIndex((li) => li.values["aria-current"] === "step") + 1;
  return p;
};

test("the first start has four steps without a menu, and ends with the scan", async () => {
  const p = await firstPage({ protection: { looked: true, looking: false, about: "", checks: [{ id: "antivirus", name: "Defender", state: "on", text: "on", reason: "", guide: "" }, { id: "updates", name: "Updates", state: "old", text: "47 days old", reason: "", guide: "guides/windows/updates" }] } });
  assert.deepEqual(visible(p), ["first"]);
  assert.equal(p.$("menu").hidden, true);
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
    p.$("to-settings").onclick();
    await p.settle();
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
  p.click = async (text) => { p.now += 2000; p.button(text).onclick(); await p.settle(); };
  p.$("to-settings").onclick();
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
    p.$("to-settings").onclick();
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
    p.$("to-settings").onclick(); // also not with the steps again
    await p.settle();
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
  assert.equal(p.$("scan-title").textContent, "Lumma Stealer is in your downloads");
  assert.equal(p.$("tea").checkVisibility(), false);
});
