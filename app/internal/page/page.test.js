// Tests of page.js without a window: "node --test internal/page/". The document here is only as good as
// page.js needs it. What the pages look like, somebody has to see in the app.
"use strict";

const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const test = require("node:test");
const vm = require("node:vm");

class Element {
  constructor(tag) {
    Object.assign(this, { tag, children: [], parent: null, hidden: false, className: "", id: "", style: {}, title: "", open: false, scrollTop: 0, clientWidth: 1000, values: {} });
  }
  setAttribute(name, value) { this.values[name] = value; if (name === "class") this.className = value; }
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

// page opens index.html and page.js. Go answers with what is in views, and remembers what it is asked.
function page(view) {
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
    }
    at.append(e);
    if (!["meta", "link", "img", "input", "path", "rect"].includes(tag)) at = e;
  }
  const p = { asked: [], now: 5000, view, fails: null, $: (id) => ids[id] };
  const document = {
    body: root.querySelector("body"), getElementById: (id) => ids[id] || null, createElement: (tag) => new Element(tag), createElementNS: (_, tag) => new Element(tag),
    querySelector: (what) => root.querySelector(what), addEventListener() {}, hidden: false,
  };
  document.activeElement = document.body;
  Element.prototype.document = document;
  p.document = document;
  p.listen = {};
  const answer = (ok, data) => ({ ok, json: async () => JSON.parse(JSON.stringify(data)) });
  const fetch = async (address) => {
    if (address === "/api/view") return answer(true, p.view);
    p.asked.push(address.replace("/api/", ""));
    return p.fails ? answer(false, p.fails) : answer(true, null);
  };
  vm.runInNewContext(fs.readFileSync(path.join(__dirname, "static/page.js"), "utf8"), { document, fetch, performance: { now: () => p.now }, addEventListener: (name, f) => (p.listen[name] = f), setInterval() {}, Node: { DOCUMENT_POSITION_PRECEDING: 2 } });
  p.settle = () => new Promise((done) => setTimeout(done, 5));
  p.show = async (next) => { p.view = next; p.$("closing").oncancel(); await p.settle(); p.asked.pop(); }; // any question brings the new view
  p.button = (text, where = document.body) => where.querySelectorAll("button").find((b) => b.textContent === text && b.checkVisibility());
  return p;
}

const views = (more) => ({
  top: "text", title: "Oopsdex is watching", text: "It looked.", note: "", ask: false, closing: false, startup: false, stopped: false, until: "", tray: true, items: [], news: [], extensions: [],
  programs: [], noProgram: "No program has an open connection.", hidden: "", unseen: [], looked: "1 program", lookedAt: "14:02", all: [], unread: [], known: [], ...more,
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

test("the second page has the same answer in the same place", async () => {
  const p = page(views({ top: "item", title: "One program", items: [item(1, "alpha")], programs: [program("alpha", 1, { item: 1 })], noProgram: "" }));
  await p.settle();
  p.$("to-net").onclick();
  p.view = views({ top: "answer", title: "Oopsdex won't show alpha again", text: "It comes back." });
  p.button("I know it", p.$("card")).onclick();
  await p.settle();
  assert.match(p.$("card").textContent, /^Oopsdex won't show alpha again.*UndoOK$/);
});

test("it says that it can't see everything, on both pages", async () => {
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

test("an error is a sentence above both pages, until somebody has read it", async () => {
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
  assert.equal(p.document.activeElement, p.$("to-net"));
  tab(true);
  assert.equal(p.document.activeElement, p.$("stop"));
  assert.equal(stopped, 2);
  p.$("startup").focus();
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
