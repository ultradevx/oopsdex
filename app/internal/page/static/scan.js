// The page Scan. Go does the work, see internal/scan. This page only says which finding it means by its number, and
// never a path. While a scan runs, it asks for the news again and again.
"use strict";

let scan = null; // the last answer
let picked = 0; // the finding that somebody chose
let scanAsked = 0, scanGot = 0, scanTimer = 0;
const scanPause = 400; // milliseconds

pages.scan = async () => {
  clearTimeout(scanTimer);
  const mine = ++scanAsked;
  let v;
  try {
    v = await (await fetch("/api/scan")).json();
  } catch {
    return; // the program is ending
  }
  if (mine < scanGot) return;
  scanGot = mine;
  scan = v;
  drawScan();
  if (v.state === "running" && page === "scan" && !document.hidden) scanTimer = setTimeout(pages.scan, scanPause);
};

// begin is for every button that starts a scan.
async function begin(what) {
  picked = 0;
  await ask(what);
  if (!failed && page !== "scan") go("scan");
}
const startQuick = () => begin("scan/start");
const choosePlace = (what) => ask("scan/choose?what=" + what); // Go opens the window of the system, and then this page

// lookAt shows a finding.
function lookAt(id) {
  picked = id;
  if (page === "scan" && scan) drawScan();
  go("scan");
}

// found tells Go what somebody wants to do with a finding. It stays at the top after that.
function tellFound(f, what) {
  picked = f.id;
  return ask("found/" + what + (what.includes("?") ? "&" : "?") + "id=" + f.id);
}

function drawScan() {
  const v = scan, runs = v.state === "running";
  if (!v.findings.some((f) => f.id === picked)) picked = 0;
  const f = v.findings.find((f) => f.id === picked) || (runs ? null : v.findings.find((f) => !f.weak && (f.current || v.state === "ready"))) || null;
  const others = v.findings.filter((o) => o !== f);
  const strong = v.findings.filter((o) => !o.weak && !o.moved);
  const title = f ? f.title : v.title;

  const last = drawn["scan-top"];
  part("scan-top", f ? f.id : 0, () => {
    if (f && last !== undefined) calmUntil = performance.now() + calm; // see calm in page.js
  });
  part("scan-title", title, () => ($("scan-title").textContent = title));
  part("scan-hero", f ? [f, strong.indexOf(f), strong.length, runs] : [v.state, v.text, v.file, v.mark, v.guide, v.stopping], () => {
    fill($("scan-hero"), f ? foundHero(f, strong, runs) : scanHero(v));
  });
  $("scan-bar").hidden = !runs || !!f;
  if (runs && !f) bar($("scan-bar"), v.percent);

  part("scan-why", f && [f.reasons, f.result], () => {
    const rest = f ? f.reasons.slice(f.result === "look" ? 1 : 0) : [];
    $("scan-why").hidden = !rest.length;
    fill($("scan-why").querySelector("ul"), rest.map(reason));
  });
  part("scan-steps", f && [f.id, f.steps, f.busy, f.result], () => {
    $("scan-steps").hidden = !f || !f.steps.length;
    if (!f) return;
    $("scan-steps").querySelector("h2").textContent = f.result === "malware" ? "Do this now, step by step" : "What to do";
    fill($("scan-do"), f.steps.map((s, n) => scanStep(f, s, n)));
  });
  part("scan-facts", f && [f.id, f.facts], () => {
    $("scan-facts").hidden = !f || !f.facts.length;
    if (f) again($("scan-facts"), [more("More about this file", f.facts.map((one) => make("li", "", make("b", "", one.name), make("span", "q path", one.text))))]);
  });

  const row = (o) => [named(o.name), make("span", "q", o.short), button("Look", "", () => lookAt(o.id))];
  list("scan-also", others.filter((o) => !o.weak), row);
  list("scan-weak", others.filter((o) => o.weak), row);
  // What nobody looked at is as important as what the scan found, so it comes before the rest.
  list("scan-missed", runs ? [] : v.missed, missed);
  part("scan-parts", [v.parts, v.when, v.known, runs], () => {
    $("scan-parts").hidden = !v.parts.length;
    $("scan-parts").querySelector("h2").textContent = runs ? "The scan" : "What the scan looked at";
    $("scan-known").textContent = [v.when ? "It ended " + v.when + "." : "", v.known].filter(Boolean).join(" ");
    fill($("scan-parts").querySelector("ul"), v.parts.map((p) => make("li", "", mark(p.mark), make("b", "", p.title), make("span", "q", p.text))));
  });
  list("scan-extensions", v.extensions, (e) => [named(e.name), make("span", "q", e.editor)]);
  part("code-last", [view.code.running, view.code.project], () => {
    $("code-last").hidden = !view.code.project;
    $("code-last").textContent = (view.code.running ? "Show the check of " : "Show the result of ") + view.code.project;
  });
  part("scan-left", v.left, () => again($("scan-left"), leftOut(v.left)));
}

const leftOut = (left) => (left.length ? [more("What it left out on purpose (" + left.length + ")", left.map((m) => make("li", "", ...missed(m))))] : []);

function bar(b, percent) {
  b.className = percent < 0 ? "progress unknown" : "progress";
  b.firstElementChild.style.width = percent < 0 ? "" : percent + "%";
  if (percent < 0) b.removeAttribute("aria-valuenow");
  else b.setAttribute("aria-valuenow", percent);
}

// scanHero is the top of the page when there is no finding to look at. The mark says at once whether somebody looked at
// the files: a question mark is never a tick.
const resultMarks = { "nothing found": "ok", "not scanned": "ask", "nothing to scan": "wait" };
function scanHero(v) {
  if (v.state === "running") {
    return [make("p", "file", v.file || v.text), acts(button("Stop", "", () => ask("scan/stop")))];
  }
  const other = [button("Check a file", "", () => choosePlace("file")), button("Check a folder", "", () => choosePlace("folder"))];
  if (v.state === "ready") return [make("p", "", v.text), make("p", "", view.scan.last), acts(button("Scan this computer", "main", startQuick), ...other)];
  const sign = resultMarks[v.mark];
  const says = make("p", "state", sign ? mark(sign) : null, make("span", "", v.text));
  if (v.guide) return [says, acts(button("Show me how to get an antivirus", "main", () => openGuide(v.guide)), button("Scan again", "", startQuick), ...other)];
  return [says, acts(button("Scan this computer", "main", startQuick), ...other)];
}

const acts = (...buttons) => make("div", "acts", ...buttons);

// foundHero is the top of the page for one finding.
function foundHero(f, strong, runs) {
  const out = [], buttons = [];
  if (strong.length > 1 && strong.includes(f)) out.push(make("p", "note", strong.indexOf(f) + 1 + " of " + strong.length));
  const first = f.reasons[0];
  if (runs) out.push(make("p", "note", "A scan is running."));
  if (f.result === "look") {
    out.push(make("p", "", first ? first.why : f.short + "."));
    if (first && first.code) out.push(command({ command: first.code, from: first.from }));
  } else {
    out.push(make("p", "", f.about ? f.about + " " : null, f.moved ? null : make("span", "", "It's in ", make("strong", "", f.name), ". "), f.calls));
  }
  if (f.note) out.push(make("p", "", f.note));
  if (f.busy) return [...out, make("p", "note", "One moment.")];

  if (runs) buttons.push(button("Show the scan", "", () => { picked = 0; drawScan(); heading().focus({ preventScroll: true }); }));
  if (f.folder && f.result === "look") buttons.push(button("Show the folder", "main", () => tellFound(f, "folder")));
  if (f.know) buttons.push(button("I know it", "", () => tellFound(f, "know")));
  if (f.move) buttons.push(button("Move it away", "", () => tellFound(f, "move")));
  if (f.again && !runs) buttons.push(button("Look at it again", "", () => begin("found/again?id=" + f.id)));
  if (f.hide && (f.moved || f.result !== "look")) buttons.push(button(strong.some((o) => o !== f) ? "Finished, show the next one" : "I'm finished", "", () => ask("found/hide?id=" + f.id)));
  return [...out, acts(...buttons)];
}

function reason(r) {
  const about = make("div", "q", r.why);
  if (r.code) about.append(command({ command: r.code, from: r.from }));
  return make("li", "", make("b", "whole", r.title), about);
}

function scanStep(f, s, n) {
  const does = [];
  if (f.busy) {
    if (s.does === "move" || s.does === "undo") does.push(make("span", "q", "One moment"));
  } else {
    does.push(...stepButtons(f, s));
  }
  const number = s.done ? make("span", "number ok", mark("ok"), make("span", "only-heard", "Done: ")) : make("span", "number", n + 1);
  return make("li", "", number, make("div", "", make("b", "", ...text(s.title)), make("span", "q", ...text(s.text))), does.length ? make("span", "does", ...does) : null);
}

function stepButtons(f, s) {
  switch (s.does) {
    case "move":
      return [button("Move it away", "main first", () => tellFound(f, "move"))];
    case "undo":
      return [button("Undo", "", () => tellFound(f, "undo"))];
    case "opened":
      return [
        button("Yes, I did", "main", async () => {
          await tellFound(f, "opened?yes=true");
          if (!failed) openGuide(s.guide);
        }),
        s.done ? null : button("No", "", () => tellFound(f, "opened?yes=false")),
      ].filter(Boolean);
    case "guide":
      return [button("Show the steps", "main", () => openGuide(s.guide))];
    case "panel":
      return [button("Open the settings", "", () => ask("panel?" + new URLSearchParams({ id: s.guide })))];
    case "all":
      return [button("Start", "", () => begin("scan/all"))];
  }
  return [];
}

function missed(m) {
  const about = make("div", "q", m.why);
  if (m.files.length) {
    about.append(more(m.files.length + m.more > 1 ? "Show them" : "Show it", [...codes(m.files), ...(m.more ? [make("li", "", "and " + m.more + " more")] : [])]));
  }
  return [make("b", "whole", m.where + ": " + m.count), about];
}
