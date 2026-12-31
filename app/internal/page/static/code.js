// "Check your code": what the security checks of Oopsdex found in a project. Go does the work, see internal/code. This page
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

// checkAgain starts a new list.
async function checkCode() {
  await ask("code/again");
  if (failed) return;
  mostProblems = stepProblems;
  morePlaces = {};
  shownFixes = new Set();
  document.querySelector("#code .scroll").scrollTop = 0;
}
const chooseProject = () => ask("code/choose"); // Go opens the window of the system, and then this page

function drawCode() {
  const v = code, runs = v.state === "running";
  part("code-title", v.title, () => ($("code-title").textContent = v.title));
  part("code-hero", [v.state, v.text, v.file, v.mark, v.stopping], () => fill($("code-hero"), codeHero(v)));
  $("code-bar").hidden = !runs;
  $("code-drop").hidden = runs;
  if (runs) bar($("code-bar"), v.percent);
  list("code-missed", v.missed, missed);
  part("code-found", [v.findings, morePlaces], () => {
    $("code-found").hidden = !v.findings.length;
    fill($("code-found").querySelector("ul"), v.findings.map(problemOf));
  });
  $("code-more").hidden = !v.more;
  $("code-more").textContent = "Show " + many(Math.min(v.more, stepProblems), "more problem") + (v.more > stepProblems ? " of " + v.more : "");
  part("code-left", v.left, () => again($("code-left"), leftOut(v.left)));
}

function codeHero(v) {
  if (v.state === "running") return [make("p", "file", v.file || v.text), acts(v.stopping ? make("span", "note", "Stopping") : button("Stop", "", () => ask("code/stop")))];
  if (v.state === "ready") return [make("p", "", v.text), acts(button("Choose a project", "main", chooseProject))];
  const says = v.mark ? make("p", "state", mark(v.mark), make("span", "", v.text)) : make("p", "", v.text);
  return [says, acts(button("Check again", "main", checkCode), button("Another project", "", chooseProject))];
}

// problemOf is one kind of problem. If it is only in one place, the place is next to its title.
function problemOf(f) {
  const one = f.count === 1 ? f.places[0] : null;
  const row = make("li", "", make("h3", "", f.title + " ", make("span", "q path", one ? where(one) : f.count.toLocaleString("en") + " places")));
  if (one) row.append(...line(one));
  row.append(make("p", "", ...text(f.risk)));
  const fix = make("div", "fix", ...fixOf(f, one));
  const shows = button("", "main", () => {
    if (!shownFixes.delete(f.id)) shownFixes.add(f.id);
    show();
  });
  const show = () => {
    const open = shownFixes.has(f.id);
    fix.hidden = !open;
    shows.textContent = open ? "Hide the fix" : "Show me the fix";
    shows.setAttribute("aria-expanded", String(open));
  };
  show();
  row.append(acts(shows, one ? showFile(one) : null), fix);
  if (one) return row;

  const places = [...f.places, ...(morePlaces[f.id] || [])];
  row.append(make("ul", "places", ...places.map((p) => make("li", "", make("b", "path", where(p)), showFile(p), make("div", "", ...line(p))))));
  const rest = f.count - places.length;
  if (rest > 0) row.append(button("Show more places. " + rest.toLocaleString("en") + " are left", "link", () => showPlaces(f, places.length)));
  return row;
}

const where = (p) => p.file + ", line " + p.line;

function showFile(p) {
  const b = button("Show the file", "", () => ask("code/folder?id=" + p.id));
  b.setAttribute("aria-label", "Show the file " + where(p));
  return b;
}

// line is the code of a place. Its number is a part of the box.
function line(p) {
  const out = [make("code", "box code", make("span", "at", p.line), p.text)];
  if (p.from) out.push(make("p", "q", "A visitor can choose the value. It comes from line " + p.from + "."));
  return out;
}

function fixOf(f, one) {
  const out = [];
  if (one && one.fixed) out.push(make("p", "", "You can change this line to:"), make("code", "box", one.fixed));
  let step = null; // the texts of the step that is open
  let steps = null;
  for (const b of f.fix) {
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
  if (f.fine.length) out.push(make("p", "", "Code without this problem looks like this:"), ...f.fine.map((c) => make("code", "box", c)));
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
  const next = [...$("code-found").querySelectorAll("button")].find((b) => b.getAttribute("aria-label") === label);
  if (next) next.focus({ preventScroll: true });
}

$("code-more").onclick = async () => {
  const from = code.findings.length;
  mostProblems += stepProblems;
  await pages.code();
  const next = [...$("code-found").querySelector("ul").children][from];
  if (next) next.querySelector("button").focus({ preventScroll: true });
};
$("code-choose").onclick = chooseProject;
$("code-last").onclick = () => go("code");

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
$("which-malware").onclick = () => answerWhich("malware", "scan");
$("which-code").onclick = () => answerWhich("code", "code");
$("which-no").onclick = () => answerWhich("no");
$("which").oncancel = () => answerWhich("no"); // the Esc key
