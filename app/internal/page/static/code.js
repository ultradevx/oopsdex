// The page Your code: what the security checks of Oopsdex found in a project. Go does the work, see internal/code. This page
// only says which place it means by its number, and never a path.
"use strict";

const stepProblems = 20;
let code = null; // the last answer
let mostProblems = stepProblems;
let shownFixes = new Set(); // the problems that show how to fix them
let morePlaces = {}; // the number of a problem → the places that somebody asked for
let codeAsked = 0, codeGot = 0, codeTimer = 0;

pages.code = async () => {
  clearTimeout(codeTimer);
  const mine = ++codeAsked;
  let v;
  try {
    v = await (await fetch("/api/code?most=" + mostProblems)).json();
  } catch {
    return; // the program is ending
  }
  if (mine < codeGot) return;
  codeGot = mine;
  code = v;
  drawCode();
  if (v.state === "running" && page === "code" && !document.hidden) codeTimer = setTimeout(pages.code, scanPause);
};

// checkCode starts a new list.
async function checkCode() {
  await ask("code/again");
  if (failed) return;
  mostProblems = stepProblems;
  morePlaces = {};
  shownFixes = new Set();
  delete picks.code;
}
const chooseProject = () => ask("code/choose"); // Go opens the window of the system, and then this page

function drawCode() {
  drawDone("code");
  if (!code) return;
  const v = code, runs = v.state === "running";
  $("code-choose").hidden = runs;
  $("code-again").hidden = v.state !== "done";
  $("code-stop").hidden = !runs || v.stopping;
  part("code-result", [v.state, v.title, v.text, v.file, v.mark], () => {
    const sign = v.mark || (v.findings.length || v.packages.length ? "bad" : "");
    fill($("code-result"), [sign ? mark(sign) : "", make("div", "", make("b", "", v.title), make("p", runs ? "file" : "", v.state === "ready" ? v.text + " Oopsdex reads it, and looks for passwords in the code, SQL injection, open databases and more. This needs no internet." : v.file || v.text))]);
  });
  $("code-bar").hidden = !runs;
  if (runs) bar($("code-bar"), v.percent);
  const rows = [
    ...v.packages.map((p) => ({ key: "package " + p.id, sign: "bad", name: p.name, cells: ["Runs a strange command at the installation", ""], pack: p })),
    ...v.findings.map((f) => ({ key: "problem " + f.id, sign: "bad", name: f.title, cells: [f.count === 1 ? where(f.places[0]) : f.places[0].file + " and more", f.count.toLocaleString("en")], finding: f })),
    ...v.missed.map((m, n) => ({ key: "missed " + n, sign: "ask", name: "Not read: " + m.where, cells: [m.why, m.count], missed: m })),
    ...v.left.map((m, n) => ({ key: "left " + n, sign: "wait", name: "Left out on purpose: " + m.where, cells: [m.why, m.count], missed: m })),
  ];
  table("code", rows, {
    best: runs ? null : v.packages.length ? "package " + v.packages[0].id : v.findings.length ? "problem " + v.findings[0].id : null, empty: runs ? "Reading." : make("p", "drop", "You can also drop a project here."),
    shows: (r) => details("code", r && [r, morePlaces, r.finding && shownFixes.has(r.finding.id)], () => (r.pack ? packageOf(r.pack) : r.finding ? problemOf(r.finding) : [detailTitle(r.sign, r.name + ", " + r.missed.count), make("p", "", r.missed.why), filesOf(r.missed) || ""])),
  });
  $("code-more").hidden = !v.more;
  $("code-more").textContent = "Show " + many(Math.min(v.more, stepProblems), "more problem") + (v.more > stepProblems ? " of " + v.more : "");
}

// packageOf is an npm package that runs something strange. It ran already, when somebody installed it.
const packageOf = (p) => [
  detailTitle("bad", p.name),
  ...p.commands.flatMap((c) => [make("p", "", ...text(c.why)), make("code", "box", c.text), make("p", "q path", "The script " + c.when + " in " + p.file)]),
  acts(button("I know this package", "", () => askAndSay("code/know?id=" + p.id, "Oopsdex won't show " + p.name + " again.", "It only comes back if its command changes.", "known"))),
  make("h3", "", "What to do"), ...paragraphs(p.do),
];

// problemOf is one kind of problem: where it is, why it is dangerous, and how to fix it.
function problemOf(f) {
  const one = f.count === 1 ? f.places[0] : null, open = shownFixes.has(f.id);
  const out = [detailTitle("bad", f.title), make("p", "", ...text(f.risk))];
  if (one) out.push(make("p", "q path", where(one)), ...line(one));
  const shows = button(open ? "Hide the fix" : "Show me the fix", "main", () => {
    if (!shownFixes.delete(f.id)) shownFixes.add(f.id);
    drawCode();
  });
  shows.setAttribute("aria-expanded", String(open));
  out.push(acts(shows, one ? showFile(one) : null, ...(one ? editorsOf(one) : [])));
  if (open) out.push(make("div", "fix", ...fixOf(f, one)));
  if (!one) {
    const places = [...f.places, ...(morePlaces[f.id] || [])], rest = f.count - places.length;
    out.push(make("ul", "places", ...places.map((p) => make("li", "", make("b", "path", where(p)), showFile(p), ...editorsOf(p), make("div", "", ...line(p))))));
    if (rest > 0) out.push(button("Show more places. " + rest.toLocaleString("en") + " are left", "link", () => showPlaces(f, places.length)));
  }
  out.push(make("p", "q", "Is this line fine? Write this comment on it, with your reason, and Oopsdex leaves it out: ", make("code", "", "oopsdex:ignore")));
  return out;
}

const where = (p) => p.file + ", line " + p.line;

function showFile(p) {
  const b = button("Show the file", "", () => ask("code/folder?id=" + p.id));
  b.setAttribute("aria-label", "Show the file " + where(p));
  return b;
}

// editorsOf are the buttons that open a place at its line, one for each editor that Go found on this computer. Go only
// gets the number of the place and of the editor.
const editorsOf = (p) =>
  (p.whole ? [] : code.editors).map((name, n) => {
    const b = button("Open in " + name, "", () => ask("code/edit?id=" + p.id + "&n=" + n));
    b.setAttribute("aria-label", "Open " + where(p) + " in " + name);
    return b;
  });

// line is the code of a place. Its number is a part of the box.
function line(p) {
  const out = [make("code", "box code", make("span", "at", p.line), p.text)];
  if (p.from) out.push(make("p", "q", "A visitor can choose the value. It comes from line " + p.from + "."));
  return out;
}

// blocksOf draws the parts of a text of the handbook: steps, lists and code.
function blocksOf(list) {
  const out = [];
  let step = null; // the texts of the step that is open
  let steps = null;
  for (const b of list) {
    const e = b.kind === "code" ? make("code", "box", b.text) : make(b.kind === "item" ? "div" : "p", b.kind === "item" ? "item" : b.kind === "label" ? "q" : "", ...text(b.text));
    if (b.kind === "step") {
      if (!steps) out.push((steps = make("ol", "do")));
      step = make("div", "", e);
      steps.append(make("li", "", make("span", "number", b.number), step));
    } else if (b.in && step) {
      step.append(e);
    } else {
      out.push(e);
      steps = step = null;
    }
  }
  return out;
}

function fixOf(f, one) {
  const out = [];
  if (one && one.fixed) out.push(make("p", "", "You can change this line to:"), make("code", "box", one.fixed));
  out.push(...blocksOf(f.fix));
  if (f.fine.length) out.push(make("p", "", "Code without this problem looks like this:"), ...f.fine.map((c) => make("code", "box", c)));
  out.push(make("p", "", "Did you change it? Then click on “Check again” above."));
  if (f.links.length) out.push(acts(...f.links.map((site, n) => button("Read more on " + site, "", () => ask("code/link?id=" + f.id + "&n=" + n)))));
  return out;
}

async function showPlaces(f, from) {
  let more;
  try {
    const r = await fetch("/api/code/places?" + new URLSearchParams({ id: f.id, from }));
    if (!r.ok) return pages.code(); // there is a newer check
    more = await r.json();
  } catch {
    return; // the program is ending
  }
  morePlaces = { ...morePlaces, [f.id]: [...(morePlaces[f.id] || []), ...more] };
  drawCode();
  focusOn("Show the file " + where(more[0]));
}

// focusOn lets the keyboard go on at the first new row.
function focusOn(label) {
  const next = [...$("code-details").querySelectorAll("button")].find((b) => b.getAttribute("aria-label") === label);
  if (next) next.focus({ preventScroll: true });
}

$("code-more").onclick = async () => {
  const next = code.findings.length;
  mostProblems += stepProblems;
  await pages.code();
  if (code.findings[next]) pick("code", "problem " + code.findings[next].id, true);
};
// allProblems is for somebody who sorts: otherwise the largest number could be one that isn't there.
function allProblems() {
  if (!code || !code.more) return;
  mostProblems = code.findings.length + code.more;
  pages.code();
}
$("code-choose").onclick = chooseProject;
$("code-again").onclick = checkCode;
$("code-stop").onclick = () => ask("code/stop");

// ---- Somebody dropped a project ----

function askWhich(c) {
  if (c.asks) $("which-title").textContent = c.asks + " is a project with code";
  if (c.asks && !$("which").open) $("which").showModal();
  if (!c.asks && $("which").open) $("which").close();
}

async function answerWhich(is, opens) {
  await ask("code/answer?is=" + is);
  if (!failed && opens) go(opens);
}
$("which-malware").onclick = () => answerWhich("malware", "files");
$("which-code").onclick = () => answerWhich("code", "code");
$("which-no").onclick = () => answerWhich("no");
$("which").oncancel = () => answerWhich("no"); // the Esc key
