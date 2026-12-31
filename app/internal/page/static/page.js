// The menu, and the pages Home and Connections. Go gives them everything as text, see View in
// internal/watch. Text from outside, like the name of a program, only goes into the page with
// textContent. So it never becomes HTML.
"use strict";

const $ = (id) => document.getElementById(id);

// make creates an element. children are elements or text.
function make(tag, look, ...children) {
  const e = document.createElement(tag);
  if (look) e.className = look;
  e.append(...children.filter((c) => c !== null));
  return e;
}

function button(text, look, does) {
  const b = make("button", look, text);
  b.onclick = () => {
    if (performance.now() >= calmUntil) does();
  };
  return b;
}

// copier is a button that says for a moment that it copied something, but only if it did.
function copier(name, copies, b = make("button", "", name)) {
  b.onclick = async () => {
    await copies();
    if (failed) return;
    b.textContent = $("heard-all").textContent = "Copied";
    setTimeout(() => {
      b.textContent = name;
      $("heard-all").textContent = "";
    }, 3000);
  };
  return b;
}

// mark is a small picture in front of a line. The words next to it say the same, so nobody has to see it.
// "ask" means that nobody knows it, which is never the same as "ok".
const shapes = { ok: ["M4 10.5l4 4 8-9"], bad: ["M10 4v8", "M10 15.6v.1"], ask: ["M7 7.2a3 3 0 1 1 4.6 2.6c-1.1.7-1.6 1.2-1.6 2.4", "M10 15.6v.1"], now: ["M10 3a7 7 0 1 1-7 7"], wait: ["M10 10v.1"] };
function mark(name) {
  const svg = shape("svg", { viewBox: "0 0 20 20", "aria-hidden": "true" }, "mark " + name);
  svg.append(...shapes[name].map((d) => shape("path", { d })));
  return svg;
}
const marked = (sign, name, says, ...more) => make("li", "", mark(sign), make("b", sign === "bad" ? "red" : "", name), make("span", "q", says), ...more);
const marks = { on: "ok", off: "bad", old: "bad", unknown: "ask" }; // of a protection of the computer

// For a moment after another program comes to the top, the buttons do nothing. The second half of a
// double click would otherwise be an answer about a program that nobody has read about.
const calm = 1000;
let calmUntil = 0;

let view = null;
let chosen = 0; // the id of the item at the top
let open = new Set(); // the programs that show all their addresses

// refresh gets the newest view. Go calls it when something is new.
let asked = 0, got = 0;
async function refresh() {
  const mine = ++asked;
  let v;
  try {
    v = await (await fetch("/api/view")).json();
  } catch {
    return; // the program is ending
  }
  if (mine < got) return; // a newer one was faster
  got = mine;
  view = v;
  draw();
  firstStart();
}

// ask tells the program what somebody wants. The view comes again after that.
const running = new Set();
async function ask(what) {
  const kind = what.split("?")[0];
  if (running.has(kind)) return; // the second half of a double click
  running.add(kind);
  let error = null;
  try {
    const answer = await fetch("/api/" + what, { method: "POST" });
    if (!answer.ok) error = await answer.json();
  } catch {
    // The program is ending.
  }
  running.delete(kind);
  failed = error;
  await refresh();
  problem();
}

// ---- What doesn't work ----

let failed = null; // the last thing that somebody asked for
let read = ""; // what somebody has read already

function problem() {
  const p = failed || (JSON.stringify(view.problem) === read ? null : view.problem) || null;
  part("problem", p, () => {
    $("problem").hidden = !p;
    $("problem").querySelector("p").replaceChildren(...(p ? [p.says, p.detail ? make("small", "", p.detail) : null].filter(Boolean) : []));
  });
}

$("problem-ok").onclick = () => {
  if (!failed) read = JSON.stringify(view.problem);
  failed = null;
  problem();
};

// sure asks before something that nobody can take back. The keyboard starts at "Cancel".
function sure(title, text, yes, does) {
  $("sure-title").textContent = title;
  $("sure-text").textContent = text;
  $("sure-yes").textContent = yes;
  $("sure-yes").onclick = () => { $("sure").close(); does(); };
  $("sure").showModal();
  $("sure-no").focus();
}
$("sure-no").onclick = () => $("sure").close();

// ---- Drawing ----

// Each part is only drawn again when it changes. Otherwise a button would lose the keyboard, and
// somebody couldn't mark a text.
const drawn = {};
function part(name, data, draws) {
  const now = JSON.stringify(data) || "";
  if (drawn[name] === now) return;
  drawn[name] = now;
  draws();
}

// fill puts other children into an element. If the keyboard was in there, it stays.
function fill(e, children) {
  const before = document.activeElement;
  const inside = before && before !== e && e.contains(before);
  e.replaceChildren(...children);
  if (!inside) return;
  const now = controls(e), next = now.find((c) => c.textContent === before.textContent) || now[0];
  if (next) next.focus({ preventScroll: true });
  else heading().focus({ preventScroll: true }); // the place on the page stays
}

// ---- The pages ----

// What a page draws itself, as long as somebody sees it. A new page needs its <main> in index.html, a
// button in the menu, and a line like "pages.scan = ..." if it draws something.
const pages = {};
let page = "home"; // the id of its <main>

function show(name) {
  page = name;
  $("menu").hidden = name === "first" || name === "tea" || name === "remove" || (name === "guide" && from === "first"); // back is on the page
  for (const main of document.querySelectorAll("main")) main.hidden = main.id !== name;
  for (const b of $("menu").querySelectorAll("button")) {
    if (b.id === "to-" + (name === "code" ? "scan" : name)) b.setAttribute("aria-current", "page");
    else b.removeAttribute("aria-current");
  }
  document.querySelector("#" + name + " .scroll").scrollTop = 0;
  scrollTo(0, 0); // in a very low window, everything scrolls
  drawPage();
}

function drawPage() {
  if (view && pages[page]) pages[page]();
}

const heading = () => document.querySelector("#" + page + " h1");

// go is for somebody who chose the page. The keyboard and a screen reader go on at its start.
function go(name) {
  show(name);
  heading().focus({ preventScroll: true });
}

for (const b of $("menu").querySelectorAll("button")) b.onclick = () => go(b.id.slice(3));

let homeTimer = 0;
function draw() {
  const v = view;
  if (!v.items.some((i) => i.id === chosen)) chosen = 0;
  const item = v.top === "item" ? v.items.find((i) => i.id === chosen) || v.items[0] : null;
  const others = v.items.filter((i) => i !== item);
  // What the scan found comes after what the watcher found: that one is on the computer already.
  const found = item || v.top === "answer" ? null : v.scan.first;
  const last = drawn.top;
  part("top", [v.top, item ? item.id : v.top === "answer" ? v.title : "", found && found.id], () => {
    if (last !== undefined) calmUntil = performance.now() + calm;
  });

  const title = found ? found.title : v.title;
  part("title", title, () => ($("title").textContent = title));
  part("note", v.note, () => {
    $("note").textContent = v.note;
    $("note").hidden = !v.note;
  });
  part("hero", [v.top, v.stopped, v.text, item, item && v.items.indexOf(item), v.items.length, found, v.scan], () => fill($("hero"), hero(v, item, found)));
  problem();
  const toLook = v.scan.first && !found ? [...others, { ...v.scan.first, short: v.scan.first.short + (v.scan.count > 1 ? ", and " + (v.scan.count - 1) + " more" : ""), scan: true }] : others;
  list("more", toLook, (i) => [named(i.name), make("span", "q", i.short), button("Look", "", () => (i.scan ? lookAt(i.id) : choose(i.id)))]);
  protection(v);
  list("news", v.news, (n) => [named(n.name), make("div", "q", n.says, n.command ? command(n) : null), make("span", "", n.at)]);
  online(v);
  list("extensions", v.extensions, (e) => [named(e.name), make("span", "q", e.editor)]);
  part("looked", [v.looked, v.lookedAt], () => ($("looked").querySelector("p").textContent = v.looked + "." + (v.lookedAt ? " The last look was at " + v.lookedAt + "." : "")));
  part("all", v.all, () => again($("all"), v.all.length ? [more("Show all of them (" + v.all.length + ")", v.all.map((l) => make("li", "", named(l.name), make("span", "q", l.from))))] : []));
  part("unread", v.unread, () => again($("unread"), v.unread.length ? [more("What it couldn't read (" + v.unread.length + "). Mostly, this needs an administrator", codes(v.unread))] : []));

  const count = v.items.length + v.scan.count;
  part("count", count, () => {
    $("count").hidden = !count;
    $("count").querySelector("span").textContent = count;
  });
  clearTimeout(homeTimer);
  if (v.scan.running && page === "home" && !document.hidden) homeTimer = setTimeout(refresh, 2000); // it says where the scan is
  part("colors", v.colors, () => (document.documentElement.dataset.colors = v.colors));
  $("stop").textContent = v.stopped ? "Watch again" : "Stop watching for 1 hour";
  $("quit").hidden = v.tray;
  $("closing-text").textContent = v.stopped ? "It is paused until " + v.until + ". After that, it watches again, also when this window is closed." : "It keeps watching when this window is closed.";
  if (v.scan.running) $("closing-text").textContent += " The scan goes on too.";
  $("closing-tray").hidden = !v.tray;
  $("closing-none").hidden = v.tray;
  if (v.closing && !$("closing").open) $("closing").showModal();
  if (!v.closing && $("closing").open) $("closing").close();
  askWhich(v.code);
  drawPage();
}

// answered is for the moment after "I know this program". Until somebody goes on, the next program
// doesn't take its place.
function answered(v) {
  return [button("Undo", "main", () => ask("undo")), button(v.items.length ? "Show the next one" : "OK", "", () => ask("next"))];
}

// scanButtons are the ones of the page Home. look is "main" if nothing on the page is more important.
function scanButtons(v, look) {
  if (v.scan.running) return [button("Show the scan", look, () => go("scan"))];
  return [button("Scan now", look, startQuick), button("Check a file", "", () => choosePlace("file"))];
}

// hero is what the page Home says next to Oopsie.
function hero(v, item, found) {
  const runs = v.scan.running ? make("p", "note", "A scan is running. " + v.scan.now + ".") : null;
  if (found) {
    const says = [found.about || (found.reasons[0] ? found.reasons[0].why : ""), found.calls].filter(Boolean).join(" ");
    return [
      ...(v.scan.count > 1 ? [make("p", "note", "The scan found " + v.scan.count + " things to look at.")] : []), ...(runs ? [runs] : []), make("p", "", says),
      make("div", "acts", button("See what to do", "main", () => lookAt(found.id)), ...scanButtons(v, "")),
    ];
  }
  if (!item) {
    const acts = make("div", "acts");
    if (v.top === "answer") acts.append(...answered(v));
    else acts.append(...scanButtons(v, "main"), ...(v.stopped ? [button("Watch again", "", () => ask("start"))] : []));
    return [...(runs ? [runs] : v.top === "text" ? [make("p", "", v.scan.last)] : []), make("p", "", v.text), acts];
  }
  const count = v.items.length > 1 ? v.items.indexOf(item) + 1 + " of " + v.items.length + ": " : null;
  const out = [make("p", "", count, make("code", "", item.name), " " + item.says + ". ", ...text(item.why)), ...paragraphs(item.do)];
  if (item.also.length) out[0].append(" " + item.also.join(" "));
  const acts = make("div", "acts");
  if (item.folder) acts.append(button("Open its folder", "main", () => ask("folder?id=" + item.id)));
  acts.append(button("I know this program", "", () => ask("know?id=" + item.id)));
  if (item.gone) acts.append(button("OK, hide it", "", () => ask("hide?id=" + item.id)));
  out.push(command(item), acts);
  return out;
}

// command is the command of a program, for somebody who wants to see it.
function command(item) {
  const notes = [item.from && "Started by " + item.from + ".", item.when].filter(Boolean).join(" ");
  return make("details", "", make("summary", "", "Show the command"), make("code", "box", item.command), notes ? make("p", "", notes) : null);
}

// paragraphs reads the small part of Markdown that the handbook uses: `code` and lists with numbers.
function paragraphs(markdown) {
  const out = [];
  for (const block of markdown.split(/\n\n+/)) {
    const steps = block.split(/^\d+\. +/m);
    if (steps.length > 1) {
      if (steps[0].trim()) out.push(make("p", "", ...text(steps[0])));
      out.push(make("ol", "", ...steps.slice(1).map((s) => make("li", "", ...text(s)))));
    } else {
      out.push(make("p", "", ...text(block)));
    }
  }
  return out;
}

function text(markdown) {
  return markdown.replace(/\s+/g, " ").trim().split("`").map((part, n) => (n % 2 ? make("code", "", part) : part));
}

function list(id, rows, row) {
  part(id, rows, () => {
    $(id).hidden = rows.length === 0;
    fill($(id).querySelector("ul"), rows.map((r) => make("li", "", ...row(r))));
  });
}

// named is a name in a list. If it is too long, the middle is missing and not the end, because the end
// can be the important part, like in "invoice.pdf.exe".
function named(name, title) {
  const letters = [...name];
  const b = make("b", "");
  b.title = title || name;
  if (letters.length < 18 || /[\u0590-\u08ff\ufb1d-\ufefc]/.test(name)) { // or from right to left
    b.append(name);
  } else {
    b.className = "long";
    b.append(make("span", "", letters.slice(0, -10).join("")), make("span", "", letters.slice(-10).join("")));
  }
  return b;
}

const mostOnline = 6;

function online(v) {
  part("online", [v.programs, v.noProgram, v.hidden], () => {
    const rows = v.programs.slice(0, mostOnline).map((p) => {
      const some = [...new Set(p.addresses.map((a) => a.address))];
      const rest = some.length > 3 ? some.length - 2 : 0;
      const addresses = make("span", "q", rest ? some.slice(0, 2).join(", ") + " and " + rest + " more" : some.join(", "));
      addresses.title = some.slice(0, 30).join("\n");
      const times = p.addresses.reduce((n, a) => n + a.times, 0);
      return make("li", "", named(p.name, p.file), addresses, p.item ? make("span", "red", p.short) : make("span", "", many(times, "connection")));
    });
    const rest = v.programs.length - rows.length;
    if (rest > 0) rows.push(make("li", "rest", "and " + many(rest, "more program")));
    for (const says of [v.noProgram, v.hidden]) if (says) rows.push(make("li", "rest", says));
    fill($("online").querySelector("ul"), rows);
  });
}

// protection is what this computer does to protect itself. A question mark means that nobody knows it: that isn't the
// same as off.
function protection(v) {
  part("protection", [v.protection, v.starting, v.scan.downloads], () => {
    const p = v.protection;
    $("protection-about").textContent = p.looked ? p.about : "Oopsdex is asking your computer.";
    const rows = protectionRows(p);
    rows.push(marked(v.scan.downloads.mark, "Downloads", v.scan.downloads.text, v.downloads ? null : button("Turn it on", "", () => ask("downloads?on=true"))));
    rows.push(marked(v.starting.mark, "Start of the computer", v.starting.text));
    fill($("protection").querySelector("ul"), rows);
  });
}

function protectionRows(p) {
  return p.checks.map((c) => marked(marks[c.state], c.name, c.text + (c.reason ? ". " + c.reason : ""), c.guide ? button("Show me how", "", () => openGuide(c.guide)) : null));
}

function many(n, what) {
  return n + " " + what + (n === 1 ? "" : "s");
}

// more is a list that somebody can open.
function more(title, rows) {
  return make("details", "", make("summary", "", title), make("ul", "", ...rows));
}

function codes(rows) {
  return rows.map((r) => make("li", "", make("code", "", r)));
}

// again is fill for such a list. It stays open.
function again(e, children) {
  const old = e.querySelector("details");
  if (old && old.open && children.length) children[0].open = true;
  fill(e, children);
}

function choose(id) {
  chosen = id;
  draw();
  go("home");
}

// ---- The page with the connections ----

pages.net = net;

const mostAddresses = 5;
const rowHeight = 38; // of one address
const least = 74; // for a program with its folder

function net() {
  const v = view;
  part("map", [v.programs, v.noProgram, v.hidden, v.stopped, [...open], $("map").clientWidth], () => {
    if (v.programs.length) {
      fill($("map"), map(v.programs, $("map").clientWidth));
      return;
    }
    const empty = make("div", "net-empty", v.noProgram || v.hidden);
    if (v.stopped) empty.append(button("Watch again", "", () => ask("start")));
    $("map").style.height = "";
    fill($("map"), [empty]);
  });
  // Without a program, the sentence is above already.
  part("unseen", [v.unseen, v.hidden, !v.programs.length && !v.noProgram], () => {
    const says = v.hidden && (v.programs.length || v.noProgram) ? make("p", "", v.hidden) : null;
    again($("unseen"), v.unseen.length ? [more("Show the details (" + v.unseen.length + ")", codes(v.unseen))] : []);
    if (says) $("unseen").prepend(says);
  });
  const item = v.items.find((i) => v.programs.some((p) => p.item === i.id)) || v.items[0];
  part("card", v.top === "answer" ? [v.title, v.text, v.items.length] : item, () => {
    $("card").hidden = !item && v.top !== "answer";
    if (v.top === "answer") {
      fill($("card"), [says(v.title, [v.text]), make("div", "acts", ...answered(v))]);
    } else if (item) {
      fill($("card"), [says("Look at " + item.name, text(item.why)), make("div", "acts", button("See what to do", "main", () => choose(item.id)), button("I know it", "", () => ask("know?id=" + item.id)))]);
    }
  });
}

function says(title, sentences) {
  return make("div", "", make("b", "", title), make("p", "q", ...sentences));
}

// map draws a line from each program to each of its addresses. Each program is next to its own ones.
function map(programs, width) {
  const narrow = width < 640; // then the names need the place more than the lines
  const from = Math.round(width * (narrow ? 0.37 : 0.257)), to = Math.round(width * (narrow ? 0.5 : 0.608));
  const svg = shape("svg", { "aria-hidden": "true" });
  const labels = [];
  let top = 0;
  for (const p of programs) {
    const key = p.name + p.file;
    const long = p.addresses.length > mostAddresses;
    const rows = !long || open.has(key) ? [...p.addresses] : p.addresses.slice(0, mostAddresses - 1);
    const rest = p.addresses.length - rows.length;
    if (long) rows.push(null); // the button
    const height = Math.max(least, rows.length * rowHeight + 20);
    const at = (n) => top + height / 2 + (n - (rows.length - 1) / 2) * rowHeight;
    // In the middle of its addresses. In a very long list, nobody would see it there.
    const y = rows.length <= mostAddresses ? top + height / 2 : at(2);

    const group = shape("g", {}, p.item ? "look" : "");
    const label = make("div", "program" + (p.item ? " look" : ""), named(p.name, p.file), make("span", "", p.item ? p.short : end(p.folder)));
    label.title = p.file || p.name;
    put(label, y, 14, from - 18 - 14);
    labels.push(label);
    rows.forEach((a, n) => {
      const half = (to - from) / 2;
      group.append(shape("path", { d: `M${from + 5} ${y} C${from + half * 0.9} ${y}, ${from + half * 1.15} ${at(n)}, ${to - 5} ${at(n)}` }));
      group.append(shape("circle", { cx: to, cy: at(n), r: 5 }, "ring"));
      const address = make("div", "address" + (p.item ? " look" : ""));
      if (a) {
        const notes = [a.port === 443 ? "" : "port " + a.port, a.near ? "in your network" : "", a.times > 1 ? a.times + " times" : ""].filter(Boolean).join(", ");
        address.append(a.address, ...(notes ? [make("span", "", "  " + notes)] : []));
        address.title = a.address + (notes ? ", " + notes : "");
      } else {
        address.append(button(!rest ? "Show less" : rest === 1 ? "1 more address" : rest + " more addresses", "link", () => {
          const scroll = document.querySelector("#net .scroll"), at = scroll.scrollTop;
          const less = open.delete(key);
          if (!less) open.add(key);
          net();
          if (!less) scroll.scrollTop = at; // not to the button at the end of the list
        }));
      }
      put(address, at(n), to + 18, width - to - 18 - 14);
      labels.push(address);
    });
    group.append(shape("circle", { cx: from, cy: y, r: 5 }, "dot"));
    svg.append(group);
    top += height;
  }
  $("map").style.height = top + "px";
  return [svg, ...labels];
}

function put(e, y, left, width) {
  e.style.top = y + "px";
  e.style.left = left + "px";
  e.style.width = width + "px";
}

function shape(tag, values, look) {
  const e = document.createElementNS("http://www.w3.org/2000/svg", tag);
  for (const [name, value] of Object.entries(values)) e.setAttribute(name, value);
  if (look) e.setAttribute("class", look);
  return e;
}

// end keeps the end of a long folder, because that says more than its start.
function end(folder) {
  return folder.length > 28 ? "…" + folder.slice(-27) : folder;
}

// ---- The keyboard ----

function controls(e) {
  return [...e.querySelectorAll("button, input, summary, li")].filter((c) => c.tabIndex >= 0 && c.checkVisibility());
}

// After the last button, WebKit on Linux would give the keyboard to nobody, and it wouldn't come back.
function tab(e) {
  const all = controls([$("closing"), $("sure"), $("which")].find((d) => d.open) || document.body);
  const now = document.activeElement;
  const at = all.indexOf(now);
  if (!all.length || (at >= 0 && all[at + (e.shiftKey ? -1 : 1)])) return; // the system does it
  let next = e.shiftKey ? all[all.length - 1] : all[0];
  if (at < 0 && now && now !== document.body) { // for example the title
    const before = (c) => now.compareDocumentPosition(c) & Node.DOCUMENT_POSITION_PRECEDING;
    next = (e.shiftKey ? all.filter(before).pop() : all.find((c) => !before(c))) || next;
  }
  e.preventDefault();
  next.focus();
}

// zoom changes the size of the text. The window does it, so that everything gets larger.
const zoom = (by) => fetch("/api/zoom?by=" + by, { method: "POST" }).catch(() => {});

addEventListener("keydown", (e) => {
  if (e.key === "Tab" && !e.ctrlKey && !e.altKey && !e.metaKey) return tab(e);
  if ((!e.ctrlKey && !e.metaKey) || e.altKey) return;
  const by = { "+": 1, "=": 1, "-": -1, "_": -1, 0: 0 }[e.key];
  if (by === undefined) return;
  e.preventDefault();
  zoom(by);
});

let lastWheel = 0;
addEventListener("wheel", (e) => {
  if (!e.ctrlKey) return;
  e.preventDefault();
  if (!e.deltaY || e.timeStamp - lastWheel < 150) return; // a touchpad sends many of them
  lastWheel = e.timeStamp;
  zoom(e.deltaY < 0 ? 1 : -1);
}, { passive: false });

$("online-net").onclick = () => go("net");
$("protection-again").onclick = () => ask("protection");
$("know-extensions").onclick = () => ask("extensions");
$("stop").onclick = () => ask(view.stopped ? "start" : "stop");
$("quit").onclick = $("closing-quit").onclick = () => ask("quit");
$("closing-close").onclick = () => ask("close");
$("closing-stay").onclick = () => { $("closing").close(); ask("stay"); };
$("closing").oncancel = () => ask("stay"); // the Esc key
addEventListener("resize", drawPage);
document.addEventListener("visibilitychange", () => { if (!document.hidden) refresh(); });
// Go only calls refresh when something is new. The time of the last look is always new.
setInterval(() => { if (!document.hidden) refresh(); }, 30000);
// Without this, the window would open a file that somebody drops on it.
for (const drag of ["dragover", "drop"]) addEventListener(drag, (e) => e.preventDefault());
refresh();
