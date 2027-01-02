// The menu, the bar at the bottom, and the page Home. Go gives them everything as text, see View in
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

// copyOf is the small button Copy next to a text: a command, an address or a SHA-256. Go gave the text a number, and
// copies exactly what the page shows. So a password that the page hides stays hidden.
function copyOf(what, path) {
  const b = copier("Copy", () => ask(path), make("button", "small", "Copy"));
  b.setAttribute("aria-label", "Copy " + what);
  return b;
}

// mark is a small picture in front of a line. The words next to it say the same, so nobody has to see it.
// "ask" means that nobody knows it, which is never the same as "ok".
const shapes = { info: ["M10 2.8a7.2 7.2 0 1 1 0 14.4 7.2 7.2 0 0 1 0-14.4", "M10 9.2v4.4", "M10 6.4v.1"], ok: ["M4 10.5l4 4 8-9"], bad: ["M10 3L18 16.6H2z", "M10 8v4", "M10 14.2v.1"], ask: ["M7 7.2a3 3 0 1 1 4.6 2.6c-1.1.7-1.6 1.2-1.6 2.4", "M10 15.6v.1"], slow: ["M10 3a7 7 0 1 1 0 14 7 7 0 0 1 0-14", "M10 6v4.500l3 2"], now: ["M10 3a7 7 0 1 1-7 7"], wait: ["M10 10v.1"] };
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
  if (running.has(kind)) return "busy"; // the second half of a double click
  running.add(kind);
  done = null;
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

const mostPaste = 300000; // letters. The window can't send much more at once

// sendText sends what somebody pasted, and gives the answer. Without one, the page shows why.
async function sendText(what, pasted) {
  done = null;
  let answer = null, error = null;
  if (pasted.length > mostPaste) {
    error = { says: "This text is too long to paste. Open it as a file." };
  } else {
    try {
      const r = await fetch("/api/" + what, { method: "POST", body: pasted });
      const says = await r.json();
      if (r.ok) answer = says;
      else error = says;
    } catch {
      return null; // the program is ending
    }
  }
  failed = error;
  problem();
  return answer;
}

// sendsText is for Ctrl and Enter in a large field, or Cmd and Enter on a Mac.
function sendsText(e, sends) {
  if (e.key !== "Enter" || (!e.ctrlKey && !e.metaKey)) return;
  e.preventDefault();
  sends();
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
// rows are for the details, like what exactly ends. The second half of a double click is never the answer.
function sure(title, text, yes, does, rows = []) {
  const opened = performance.now();
  $("sure-title").textContent = title;
  $("sure-text").textContent = text;
  $("sure-facts").replaceChildren(...(rows.length ? [facts(rows)] : []));
  $("sure-yes").textContent = yes;
  $("sure-yes").onclick = () => {
    if (performance.now() - opened < 500) return;
    $("sure").close();
    does();
  };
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
  const label = before.getAttribute("aria-label"); // like "Copy 203.0.113.5": many buttons say only "Copy"
  const now = controls(e), next = (label && now.find((c) => c.getAttribute("aria-label") === label)) || now.find((c) => c.textContent === before.textContent) || now[0];
  if (next) next.focus({ preventScroll: true });
  else ($("oopsie").contains(e) ? $("oopsie-text") : heading()).focus({ preventScroll: true }); // the place on the page stays
}

// ---- The pages ----

// What a page draws itself, as long as somebody sees it. A new page needs its <main> in index.html, a
// button in the menu, and a line like "pages.scan = ..." if it draws something.
const pages = {};
let page = "home"; // the id of its <main>

const alone = (name) => ["first", "tea", "remove", "hacked", "scam", "checkup", "path"].includes(name) || (name === "guide" && from === "first"); // these have no menu, "Back" is on the page

function show(name) {
  if (name !== page) {
    told = done = null; // what happened after a click on the page before
    coverValues(); // see requests.js
  }
  page = name;
  if (alone(name)) closeChat(); // somebody does one step after the other there
  $("menu").hidden = $("status").hidden = alone(name);
  for (const main of document.querySelectorAll("main")) main.hidden = main.id !== name;
  for (const b of $("menu").querySelectorAll("button")) {
    if (b.id === "to-" + name) b.setAttribute("aria-current", "page");
    else b.removeAttribute("aria-current");
  }
  for (const part of $(name).querySelectorAll(".scroll")) part.scrollTop = 0;
  scrollTo(0, 0); // in a very low window, everything scrolls
  drawPage();
}

function drawPage() {
  if (view && pages[page]) pages[page]();
}

const heading = () => document.querySelector("#" + page + " h1");

// go is for somebody who chose the page. The keyboard and a screen reader go on at its start. Go also calls it, with the
// name of a page or of a tab of the page Scan.
function go(name) {
  if (name === "oopsie") return openChat(); // a window over the page, and no page
  if (name === "files" || name === "computer" || name === "downloads") {
    setTab("scan", name);
    name = "scan";
  }
  show(name);
  heading().focus({ preventScroll: true });
}

for (const b of $("menu").querySelectorAll("button")) b.onclick = () => go(b.id.slice(3));

let homeTimer = 0;
function draw() {
  const v = view;
  problem();
  count("scan", v.scan.count);
  count("starts", v.items.filter(isStart).length);
  count("net", v.items.filter((i) => !isStart(i)).length + v.hosts.filter((h) => h.id).length);
  part("control", v.control.has, () => { // only for Windows
    for (const id of ["control", "to-firewall", "to-users", "to-rules"]) $(id).hidden = !v.control.has;
  });
  count("rules", v.control.rules);
  count("firewall", v.control.fire);
  clearTimeout(homeTimer);
  if (v.scan.running && page !== "scan" && !document.hidden) homeTimer = setTimeout(refresh, 2000); // the bar at the bottom says where the scan is
  part("colors", v.colors, () => (document.documentElement.dataset.colors = v.colors));
  statusBar(v);
  $("closing-text").textContent = v.stopped ? "It is paused until " + v.until + ". After that, it watches again, also when this window is closed." : "It keeps watching when this window is closed.";
  if (v.scan.running) $("closing-text").textContent += " The scan goes on too.";
  $("closing-tray").hidden = !v.tray;
  $("closing-none").hidden = v.tray;
  if (v.closing && !$("closing").open) $("closing").showModal();
  if (!v.closing && $("closing").open) $("closing").close();
  askWhich(v.code);
  drawPage();
}

// statusBar is always at the bottom: does Oopsdex watch, when was the last scan, and is the antivirus program on?
function statusBar(v) {
  const c = v.protection.checks.find((c) => c.id === "antivirus");
  part("status", [v.stopped, v.until, v.scan, c], () => {
    $("status-watch").className = v.stopped ? "off" : "on";
    $("status-watch").textContent = v.stopped ? "Paused until " + v.until : "Watching";
    $("status-scan").textContent = v.scan.running ? v.scan.now : v.scan.when ? "Last scan: " + v.scan.when + ", " + many(v.scan.files, "file") : "No scan yet";
    $("status-antivirus").hidden = !c;
    if (c) $("status-antivirus").textContent = c.name + ": " + ({ on: "on", off: "off", old: "needs an update" }[c.state] || "nobody knows");
  });
  $("stop").textContent = v.stopped ? "Watch again" : "Pause for 1 hour";
  $("quit").hidden = v.tray;
  updateBar(v.update);
}

// ---- Home ----

const isStart = (i) => i.from !== ""; // otherwise it is a program that was online

let disksNow = null; // the questions about new disks on the page, or null before the first look

pages.home = () => {
  const v = view;
  const danger = v.copied.found; // nothing is more urgent: somebody can press Enter in the next second
  const item = !danger && v.top === "item" ? v.items[0] : null;
  // What the scan found comes after what the watcher found: that one is on the computer already.
  const found = danger || item || v.top === "answer" ? null : v.scan.first;
  const title = danger ? danger.title : found ? found.title : v.title;
  const hosts = v.hosts.filter((h) => h.id);
  part("title", title, () => ($("title").textContent = title));
  const note = danger ? "" : v.copied.said || v.note;
  part("note", note, () => {
    $("note").textContent = note;
    $("note").hidden = !note;
  });
  part("top", [v.top, item && item.id, found && found.id, danger && danger.command], () => {
    const calms = drawn.greeted; // not at the first look
    drawn.greeted = "yes";
    if (calms) calmUntil = performance.now() + calm;
  });
  part("hero", [v.top, v.stopped, v.text, item, v.items.length, found, v.scan, danger], () => {
    fill($("hero"), danger ? [make("p", "", danger.says + (danger.there ? "" : " It isn't in your clipboard any more."))] : hero(v, item, found));
    fill($("hero-acts"), danger ? dangerActs(danger) : heroActs(v, item, found));
  });
  part("danger", danger, () => {
    $("danger").hidden = !danger;
    fill($("danger"), danger ? [make("h2", "", "Why it is dangerous"), ...paragraphs(danger.why), make("h2", "", "What to do"), ...paragraphs(danger.do), make("h2", "", "The command"), make("code", "box", danger.command), make("div", "acts", button("I know this command", "", () => ask("copied/close?known=true")))] : []);
  });
  const also = v.items.filter((i) => i !== item).map((i) => [i.name, i.short, () => lookAtItem(i)]);
  if (hosts.length && (danger || found || v.top !== "hosts")) also.push(["Your hosts file", hosts[0].name + " leads somewhere else" + (hosts.length > 1 ? ", and " + (hosts.length - 1) + " more" : ""), lookAtHosts]);
  if (v.control.rules) also.push(["Your PATH", "changed", () => { ruleNow = "path"; go("rules"); }]);
  if (v.control.fire) also.push([v.control.fire === 1 ? "A blocked program" : v.control.fire + " blocked programs", "in another folder now, so the rule does nothing", () => { openTab("firewall", "allowed"); go("firewall"); }]);
  if (v.scan.first && !found) also.push([v.scan.first.name, v.scan.first.short + (v.scan.count > 1 ? ", and " + (v.scan.count - 1) + " more" : ""), () => lookAt(v.scan.first)]);
  // At the end, so that no other button moves. Here, a wrong click does something: so a click that began before doesn't count.
  for (const d of v.scan.disks) also.push([d.name, "is a new disk. Do you want to look for malware on it?", null, d.id]);
  if (v.copied.has && v.looksCopied === "" && !v.first) also.push(["Copied commands", "Some websites copy a dangerous command, and want you to paste it. May I look at what you copy, and warn you? I forget it at once.", null, null, true]);
  const disks = v.scan.disks.map((d) => d.id).join(" ");
  if (disksNow !== null && disksNow !== disks) calmUntil = performance.now() + calm;
  disksNow = disks;
  part("more", also, () => {
    $("more").hidden = !also.length;
    fill($("more").querySelector("ul"), also.map(([name, says, does, disk, copied]) => make("li", "", named(name), make("span", "q", says), copied ? make("div", "both", button("Yes, warn me", "main", () => ask("copied?on=true")), button("No", "", () => ask("copied?on=false"))) : disk ? make("div", "both", button("Scan it", "main", () => scanDisk(disk)), button("No", "", () => ask("scan/disk?yes=false&id=" + disk))) : button("Look", "", does))));
  });
  protection(v);
  homeHacked(v.hacked);
  updateHome(v.update);
  drawToday();
  pages.history(); // for the table of today
};

// dangerActs are the buttons for a dangerous command in the clipboard.
function dangerActs(d) {
  return [
    d.there ? button("Empty the clipboard", "main", () => ask("copied/empty")) : button("OK", "main", () => ask("copied/close")),
    button("I pasted it already", "", () => startHacked("command")),
  ];
}

function hero(v, item, found) {
  if (v.scan.running) return [make("p", "", "A scan is running. " + v.scan.now + ".")];
  if (found) {
    const says = [found.about || (found.reasons[0] ? found.reasons[0].why : ""), found.calls].filter(Boolean).join(" ");
    return [make("p", "", says), v.scan.count > 1 ? make("p", "", "The scan found " + v.scan.count + " things to look at.") : ""];
  }
  if (item) return [make("p", "", make("code", "", item.name), " " + item.says + ". ", ...text(item.why))];
  return [make("p", "", v.text)];
}

// heroActs are the buttons of the box. The first one is yellow, because nothing on the page is more important.
function heroActs(v, item, found) {
  if (v.top === "answer") return answered(v);
  if (item) return [button("Show me step by step", "main", startPath), button("See the details", "", () => lookAtItem(item))];
  if (found) return [button("Show me step by step", "main", startPath), button("See the details", "", () => lookAt(found))];
  if (v.top === "hosts") return [button("See what to do", "main", lookAtHosts)];
  if (v.scan.running) return [button("Show the scan", "main", () => go(v.scan.tab || "computer"))];
  return [button("Scan now", "main", startQuick), v.stopped ? button("Watch again", "", () => ask("start")) : button("Check a file", "", () => choosePlace("file"))];
}

async function scanDisk(id) {
  await ask("scan/disk?yes=true&id=" + id);
  if (!failed) go("files");
}

function lookAtHosts() {
  setTab("net", "hosts");
  calmUntil = performance.now() + calm;
  go("net");
}

// lookAtItem opens the page where a program is that the watcher found.
function lookAtItem(i) {
  const on = isStart(i) ? "starts" : "net";
  setTab(on, on === "starts" ? "programs" : "list");
  picks[on] = "item " + i.id;
  calmUntil = performance.now() + calm;
  go(on);
}

// answered is for the moment after "I know this program". Until somebody goes on, the next program
// doesn't take its place.
function answered(v) {
  return [button("Undo", "main", () => ask("undo")), button(v.items.length ? "Show the next one" : "OK", "", () => ask("next"))];
}

// whatIsLeft says what comes after an answer.
function whatIsLeft(v) {
  const left = v.items.length + v.hosts.filter((h) => h.id).length + v.scan.count;
  return left ? (left === 1 ? "1 more thing needs you." : left + " more things need you.") : "Nothing else needs you right now.";
}

// answer is the same on the other pages, in a line above the table.
function answer(id) {
  const v = view;
  if (v.top !== "answer") return drawDone(id);
  part(id + "-answer", [v.title, v.text, v.items.length, whatIsLeft(v)], () => {
    $(id + "-answer").hidden = false;
    calmUntil = performance.now() + calm;
    fill($(id + "-answer"), [make("p", "", make("b", "", v.title + ". "), v.text + " " + whatIsLeft(v)), ...answered(v)]);
  });
}

// done is what the last click did, for the line above a table, until somebody leaves the page or clicks on something else.
let done = null; // { on, says, next, goes }, and goes is "known" or "home" for a button

// askAndSay asks Go, and then says what happened and what comes next. next can depend on what is left after it.
async function askAndSay(what, says, next, goes = "") {
  const on = page;
  if (await ask(what) || failed || page !== on) return; // the first click of a double click says it
  done = { on, says, next: typeof next === "function" ? next(view) : next, goes };
  drawPage();
  $(on + "-answer").scrollIntoView({ block: "nearest" }); // in a low window, the button is far below it
}

function drawDone(id) {
  const now = done && done.on === id ? done : null;
  part(id + "-answer", now, () => {
    $(id + "-answer").hidden = !now;
    if (!now) return;
    fill($(id + "-answer"), [
      make("p", "", make("b", "", now.says + " "), now.next),
      now.goes === "known" ? button("See what you know", "", () => { setTab("history", "known"); go("history"); }) : now.goes === "home" ? button("Back to Home", "", () => go("home")) : null,
    ].filter(Boolean));
  });
}

// itemDetails are the details of a program that the watcher found: why, what to do, and the buttons.
function itemDetails(i) {
  const says = make("p", "", make("code", "", i.name), " " + i.says + ". ", ...text(i.why));
  if (i.also.length) says.append(" " + i.also.join(" "));
  if (i.off) says.append(" Somebody turned it off, so it doesn't start right now. Anybody can turn it on again.");
  return [
    detailTitle("bad", i.name), says, make("div", "acts",
      button("Show me step by step", "main", () => startPath(i.id)),
      i.folder ? button("Open its folder", "", () => ask("folder?id=" + i.id)) : null,
      button("I know this program", "", () => ask("know?id=" + i.id)),
      i.gone ? button("OK, hide it", "", () => ask("hide?id=" + i.id)) : null,
    ),
    make("h3", "", "What to do"), ...paragraphs(i.do), ...(i.gone ? [] : turner(i)), command(i),
  ];
}

// command is the command of a program, for somebody who wants to see it.
function command(item) {
  const notes = [item.script && "It runs " + item.script + ".", item.from && "Started by " + item.from + ".", item.changed && "Its file was changed on " + item.changed + ".", item.when].filter(Boolean).join(" ");
  return make("details", "", make("summary", "", "Show the command"), make("code", "box", item.command), item.copy ? copyOf("the command", "copy/text?id=" + item.copy) : null, notes ? make("p", "", notes) : null);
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

// today is the part of the history that is from today, and what is new since Oopsdex started.
function drawToday() {
  if (!past) return;
  const day = past.days[0] && past.days[0].name === "Today" ? past.days[0].rows : [];
  const news = view.news.map((n) => ({ time: n.at, mark: "info", name: n.name, where: "Starts by itself", result: "New", text: n.name + " " + n.says + "." }));
  const rows = [...news, ...day].slice(0, 12);
  table("today", rows.map((r, n) => ({ key: "today " + n, sign: r.mark, name: r.name, cells: [r.where, r.result, r.time] })), { empty: "Nothing happened yet." });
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

// protection is what this computer does to protect itself. A question mark means that nobody knows it: that isn't the
// same as off.
function protection(v) {
  part("protection", [v.protection, v.starting, v.scan.downloads, v.extensions.length, v.browsers.filter((b) => b.id).length], () => {
    const p = v.protection, n = v.extensions.length, m = v.browsers.filter((b) => b.id).length;
    $("protection-about").textContent = p.looked ? p.about : "Oopsdex is asking your computer.";
    const rows = protectionRows(p);
    rows.push(marked(v.scan.downloads.mark, "Downloads", v.scan.downloads.text, v.downloads ? null : button("Turn it on", "", () => ask("downloads?on=true"))));
    rows.push(marked(v.starting.mark, "Start of the computer", v.starting.text));
    if (n) rows.push(marked("ask", "Editor extensions", n === 1 ? "1 came from a file. Do you know it?" : n + " came from a file. Do you know them?", button("Look", "", () => { openTab("starts", "editors"); go("starts"); })));
    if (m) rows.push(marked("ask", "Browser extensions", m === 1 ? "1 didn't come in the normal way. Do you know it?" : m + " didn't come in the normal way. Do you know them?", button("Look", "", () => { openTab("starts", "browsers"); go("starts"); })));
    fill($("protection").querySelector("ul"), rows);
  });
}

function protectionRows(p) {
  // One program can be the antivirus program and the firewall.
  const name = (c) => c.name + (c.id === "firewall" && p.checks.some((o) => o !== c && o.name === c.name) ? " (firewall)" : "");
  return p.checks.map((c) => marked(marks[c.state], name(c), upper(c.text) + (c.reason ? ". " + c.reason : ""), c.guide ? button("Show me how", "", () => openGuide(c.guide)) : null));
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

// ---- The keyboard ----

function controls(e) {
  return [...e.querySelectorAll("button, input, summary, li, tr")].filter((c) => c.tabIndex >= 0 && c.checkVisibility());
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
  if (e.key === "f") {
    const field = $(page === "malware" ? "search" : page + "-find");
    if (field) {
      e.preventDefault();
      field.focus();
    }
    return;
  }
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

$("protection-again").onclick = () => ask("protection");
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
addEventListener("DOMContentLoaded", refresh); // when the other files are there too
