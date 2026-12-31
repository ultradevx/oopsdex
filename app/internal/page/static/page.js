// The two pages. Go gives them everything as text, see View in internal/watch. Text from outside, like
// the name of a program, only goes into the page with textContent. So it never becomes HTML.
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
  b.onclick = does;
  return b;
}

let view = null;
let chosen = 0; // the id of the item at the top
let open = new Set(); // the programs that show all their addresses

// refresh gets the newest view. Go calls it when something is new.
async function refresh() {
  try {
    const answer = await fetch("/api/view");
    view = await answer.json();
  } catch {
    return; // the program is ending
  }
  draw();
}

// ask tells the program what somebody wants. The view comes again after that.
async function ask(what) {
  say(view.problem || ""); // the old error is over
  const answer = await fetch("/api/" + what, { method: "POST" });
  const error = answer.ok ? "" : await answer.text();
  await refresh();
  if (error) say(error);
}

function say(problem) {
  $("problem").textContent = problem;
  $("problem").hidden = !problem;
}

// Each part is only drawn again when it changes. Otherwise a button would lose the keyboard, and
// somebody couldn't mark a text.
const drawn = {};
function part(name, data, draws) {
  const now = JSON.stringify(data);
  if (drawn[name] === now) return;
  drawn[name] = now;
  draws();
}

function draw() {
  const v = view;
  if (!v.items.some((i) => i.id === chosen)) chosen = 0;
  const item = v.ask ? null : v.items.find((i) => i.id === chosen) || v.items[0] || null;
  const others = v.items.filter((i) => i !== item);

  part("title", [v.ask, v.title], () => ($("title").textContent = v.ask ? "Keep watching after a restart?" : v.title));
  part("hero", [v.ask, v.stopped, v.text, item], () => $("hero").replaceChildren(...hero(v, item)));
  part("problem", v.problem, () => say(v.problem || ""));
  list("more", others, (i) => [make("b", "", i.name), make("span", "q", i.short), button("Look", "", () => choose(i.id))]);
  list("news", v.news, (n) => {
    const row = [make("b", "", n.name), make("span", "q", n.says), make("span", "", n.at)];
    row[0].title = n.name;
    row[1].title = n.command + "\n" + n.from; // also shown when the mouse stays there
    return row;
  });
  online(v);
  list("extensions", v.extensions, (e) => [make("b", "", e.name), make("span", "q", e.editor)]);
  part("looked", [v.looked, v.unread], () => {
    $("looked").querySelector("p").textContent = v.looked + ".";
    $("looked").querySelector("div").replaceChildren(...more(v.unread, "It couldn't read this place, because it needs an administrator", "It couldn't read these places, because they need an administrator"));
  });

  $("startup").checked = v.startup;
  $("stop").textContent = v.stopped ? "Watch again" : "Stop watching for 1 hour";
  $("quit").hidden = v.tray;
  $("closing-tray").hidden = !v.tray;
  $("closing-none").hidden = v.tray;
  if (v.closing && !$("closing").open) $("closing").showModal();
  if (!$("net").hidden) net();
}

// hero is what the first page says next to Oopsie.
function hero(v, item) {
  if (v.ask) {
    return [
      make("p", "", "Oopsdex can start together with your computer. It then waits near the clock, and tells you when something is new. You can turn this off again at any time."),
      make("div", "acts", button("Yes, start with the computer", "main", () => ask("startup?on=true")), button("No", "", () => ask("startup?on=false"))),
    ];
  }
  if (!item) {
    const out = [make("p", "", v.text)];
    if (v.stopped) out.push(make("div", "acts", button("Watch again", "main", () => ask("start"))));
    return out;
  }
  const out = [make("p", "", make("code", "", item.name), " " + item.says + ". ", ...text(item.why)), ...paragraphs(item.do)];
  if (item.also.length) out[0].append(" " + item.also.join(" "));
  const command = make("details", "", make("summary", "", "Show the command"), make("code", "", item.command), make("p", "", [item.from && "Started by " + item.from + ".", item.when].filter(Boolean).join(" ")));
  const acts = make("div", "acts");
  if (item.folder) acts.append(button("Open its folder", "main", () => ask("folder?id=" + item.id)));
  acts.append(button("I know this program", "", () => ask("know?id=" + item.id)));
  out.push(command, acts);
  return out;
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
    $(id).querySelector("ul").replaceChildren(...rows.map((r) => make("li", "", ...row(r))));
  });
}

const mostOnline = 6;

function online(v) {
  part("online", [v.programs, v.stopped], () => {
    const rows = v.programs.slice(0, mostOnline).map((p) => {
      const name = make("b", "", p.name);
      name.title = p.file || p.name;
      const some = [...new Set(p.addresses.map((a) => a.address))];
      const rest = some.length > 3 ? some.length - 2 : 0;
      const addresses = rest ? some.slice(0, 2).join(", ") + " and " + rest + " more" : some.join(", ");
      const times = p.addresses.reduce((n, a) => n + a.times, 0);
      return make("li", "", name, make("span", "q", addresses), p.item ? make("span", "red", p.short) : make("span", "", many(times, "connection")));
    });
    const rest = v.programs.length - rows.length;
    if (rest > 0) rows.push(make("li", "rest", "and " + many(rest, "more program")));
    if (!v.programs.length) rows.push(make("li", "rest", v.stopped ? notNow(v) : "No program has an open connection."));
    $("online").querySelector("ul").replaceChildren(...rows);
  });
}

function notNow(v) {
  return "Oopsdex doesn't look until " + v.until + ".";
}

function many(n, what) {
  return n + " " + what + (n === 1 ? "" : "s");
}

// more is a list that somebody can open.
function more(rows, one, several) {
  if (!rows.length) return [];
  return [make("details", "", make("summary", "", rows.length === 1 ? one : several + " (" + rows.length + ")"), make("ul", "", ...rows.map((r) => make("li", "", make("code", "", r)))))];
}

function choose(id) {
  chosen = id;
  show("home");
  draw();
  document.querySelector("#home .scroll").scrollTop = 0;
}

function show(page) {
  $("home").hidden = page !== "home";
  $("net").hidden = page !== "net";
}

// ---- The page with the connections ----

const mostAddresses = 5;

function net() {
  const v = view;
  part("map", [v.programs, v.stopped, [...open], $("map").clientWidth], () => {
    if (!v.programs.length) {
      const empty = make("div", "net-empty", v.stopped ? notNow(v) : "No program has an open connection right now.");
      if (v.stopped) empty.append(button("Watch again", "", () => ask("start")));
      $("map").style.height = "";
      $("map").replaceChildren(empty);
      return;
    }
    $("map").replaceChildren(...map(v.programs, $("map").clientWidth));
  });
  part("unseen", v.unseen, () => $("unseen").replaceChildren(...more(v.unseen, "Oopsdex can't see the program behind one connection", "Oopsdex can't see the program behind some connections")));
  const item = v.items.find((i) => v.programs.some((p) => p.item === i.id)) || v.items[0];
  part("card", item, () => {
    $("card").hidden = !item;
    if (!item) return;
    const says = make("div", "", make("b", "", "Look at " + item.name), make("br"), make("span", "q", ...text(item.why)));
    $("card").replaceChildren(says, make("div", "acts", button("See what to do", "main", () => choose(item.id)), button("I know it", "", () => ask("know?id=" + item.id))));
  });
}

// map draws a line from each program to each of its addresses.
function map(programs, width) {
  const rows = [];
  for (const p of programs) {
    const all = open.has(p.name + p.file) || p.addresses.length <= mostAddresses;
    const shown = all ? p.addresses : p.addresses.slice(0, mostAddresses - 1);
    for (const a of shown) rows.push({ p, a });
    if (!all) rows.push({ p, rest: p.addresses.length - shown.length });
  }
  const height = Math.max(programs.length * 74, rows.length * 46);
  $("map").style.height = height + "px";
  const from = Math.round(width * 0.257), to = Math.round(width * 0.608);

  const svg = shape("svg", { "aria-hidden": "true" });
  const labels = [];
  programs.forEach((p, n) => {
    const y = ((n + 0.5) * height) / programs.length;
    const group = shape("g", {}, p.item ? "look" : "");
    const label = make("div", "program" + (p.item ? " look" : ""), make("b", "", p.name), make("span", "", p.item ? p.short : end(p.folder)));
    label.title = p.file || p.name;
    put(label, y, 14, from - 18 - 14);
    labels.push(label);
    rows.forEach((row, m) => {
      if (row.p !== p) return;
      const at = ((m + 0.5) * height) / rows.length;
      const half = (to - from) / 2;
      group.append(shape("path", { d: `M${from + 5} ${y} C${from + half * 0.9} ${y}, ${from + half * 1.15} ${at}, ${to - 5} ${at}` }));
      group.append(shape("circle", { cx: to, cy: at, r: 5 }, "ring"));
      const address = make("div", "address" + (p.item ? " look" : ""));
      if (row.rest) {
        address.append(button(row.rest + " more addresses", "link", () => { open.add(p.name + p.file); net(); }));
      } else {
        address.append(row.a.address);
        const notes = [row.a.port === 443 ? "" : "port " + row.a.port, row.a.near ? "in your network" : "", row.a.times > 1 ? row.a.times + " times" : ""].filter(Boolean);
        if (notes.length) address.append(make("span", "", "  " + notes.join(", ")));
      }
      put(address, at, to + 18, width - to - 18 - 14);
      labels.push(address);
    });
    group.append(shape("circle", { cx: from, cy: y, r: 5 }, "dot"));
    svg.append(group);
  });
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

$("to-net").onclick = () => { show("net"); net(); };
$("to-home").onclick = () => show("home");
$("startup").onchange = (e) => ask("startup?on=" + e.target.checked);
$("stop").onclick = () => ask(view.stopped ? "start" : "stop");
$("quit").onclick = $("closing-quit").onclick = () => ask("quit");
$("closing-close").onclick = () => ask("close");
$("closing").oncancel = () => ask("stay"); // the Esc key
addEventListener("resize", () => { if (view && !$("net").hidden) net(); });
document.addEventListener("visibilitychange", () => { if (!document.hidden) refresh(); });
// Without this, the window would open a file that somebody drops on it.
for (const drag of ["dragover", "drop"]) addEventListener(drag, (e) => e.preventDefault());
refresh();
