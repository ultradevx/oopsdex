// The page Scan, with a tab for this computer, for chosen files and for new downloads. Go does the work, see
// internal/scan. This page only says which finding it means by its number, and never a path. While a scan runs, it asks for the news again and again.
"use strict";

let scan = null; // the last answer
let scanAsked = 0, scanGot = 0, scanTimer = 0;
const scanPause = 400; // milliseconds

pages.scan = async () => {
  clearTimeout(scanTimer);
  const mine = ++scanAsked;
  const tab = tabNow.scan;
  let v;
  try {
    v = await (await fetch("/api/scan?tab=" + tab)).json();
  } catch {
    return; // the program is ending
  }
  if (mine < scanGot || tab !== tabNow.scan) return;
  scanGot = mine;
  scan = v;
  drawScan();
  if ((v.state === "running" || v.busy) && page === "scan" && !document.hidden) scanTimer = setTimeout(pages.scan, scanPause);
};

// begin is for every button that starts a scan. Its result comes into a tab.
async function begin(what, tab = "computer") {
  await ask(what);
  if (failed) return;
  delete picks.scan;
  if (page !== "scan" || tabNow.scan !== tab) go(tab);
}
const startQuick = () => begin("scan/start");
const choosePlace = (what) => ask("scan/choose?what=" + what); // Go opens the window of the system, and then this page

// lookAt shows a finding.
function lookAt(f) {
  setTab("scan", f.tab);
  picks.scan = "found " + f.id;
  calmUntil = performance.now() + calm;
  go("scan");
}

// tellFound tells Go what somebody wants to do with a finding. It stays chosen after that.
function tellFound(f, what) {
  picks.scan = "found " + f.id;
  calmUntil = performance.now() + calm; // the next finding can take its place
  return ask("found/" + what + (what.includes("?") ? "&" : "?") + "id=" + f.id);
}

// knowFound takes a finding out of the list, so the page says where it is now.
function knowFound(f) {
  calmUntil = performance.now() + calm; // the next finding takes its place
  return askAndSay("found/know?id=" + f.id, "Oopsdex won't show " + f.name + " again.", (v) => "It only comes back if the file changes. " + whatIsLeft(v), "known");
}

const scanTabs = ["computer", "files", "downloads"];

function drawScan() {
  if (!scan) return;
  const v = scan, tab = tabNow.scan, runs = v.state === "running", busy = runs || !!v.busy;
  for (const name of scanTabs) count(name, v.tabs[name] || 0);
  $("scan-now").hidden = busy || tab !== "computer";
  $("scan-file").hidden = busy || tab === "downloads";
  $("scan-folder").hidden = busy || tab === "downloads";
  $("scan-file").className = tab === "files" ? "main" : "";
  $("scan-new").hidden = tab !== "downloads";
  $("scan-downloads").checked = view.downloads;

  drawDone("scan");
  part("scan-result", [tab, v.state, v.title, v.text, v.file, v.mark, v.guide, v.stopping, v.busy, v.known, v.when, busy], () => fill($("scan-result"), result(v, runs)));
  $("scan-bar").hidden = !runs;
  if (runs) bar($("scan-bar"), v.percent);

  if (tab === "downloads") {
    if (past) downloadRows();
    return pages.history();
  }
  const strong = v.findings.filter((f) => !f.weak && !f.moved), first = strong[0] || (runs ? null : v.findings.find((f) => f.moved && f.current));
  const rows = [...v.findings.map(findingRow), ...(runs ? [] : v.missed.map(missedRow)), ...v.extensions.map((e, n) => ({ key: "extension " + n, sign: "ask", name: e.name, cells: ["Editor extensions", "Came from a file", ""], extension: e })), ...v.parts.map((p, n) => ({ key: "part " + n, sign: p.mark, name: p.title, cells: ["", upper(p.text), runs ? "" : v.when.replace(/^today at /, "")], part: p })), ...v.left.map(leftRow)];
  table("scan", rows, { best: first && !runs ? "found " + first.id : null, empty: emptyScan(tab, !!v.busy), shows: scanDetails });
}

const findingRow = (f) => ({ key: "found " + f.id, sign: f.moved ? "ok" : f.weak ? "ask" : f.result === "test file" ? "wait" : "bad", name: f.name, cells: [f.where, upper(f.short), f.time], finding: f });
const missedRow = (m, n) => ({ key: "missed " + n, sign: "ask", name: m.count, cells: [m.where, "Nobody looked", ""], missed: m });
const leftRow = (m, n) => ({ key: "left " + n, sign: "wait", name: m.count, cells: [m.where, "Left out on purpose", ""], missed: m });

function emptyScan(tab, busy) {
  if (busy) return "When that scan is over, you can start another one here.";
  if (tab === "files") return [make("p", "drop", "Drop a file, a folder or a project here.")];
  return "The result comes here. The first scan takes some minutes, and you can keep working.";
}

// downloadRows are the lines of the history about new downloads. What needs somebody is above them.
function downloadRows() {
  const found = scan.findings.map(findingRow), names = new Set(scan.findings.map((f) => f.name));
  const seen = past.days.flatMap((d) => d.rows.filter((r) => r.where === "New download" && !(r.mark === "bad" && names.has(r.name))).map((r, n) => ({ key: "download " + d.name + r.time + n, sign: r.mark, name: r.name, cells: ["Downloads", r.result, d.name === "Today" ? r.time : d.name.replace(/^\w+day, /, "")], past: r })));
  const first = scan.findings.find((f) => !f.weak && !f.moved);
  table("scan", [...found, ...seen], { best: first ? "found " + first.id : null, empty: view.downloads ? "No new download yet. Oopsdex looks at each new program and archive." : "This is off, so Oopsdex doesn't look at new downloads.", shows: scanDetails });
}

function bar(b, percent) {
  b.className = percent < 0 ? "progress unknown" : "progress";
  b.firstElementChild.style.width = percent < 0 ? "" : percent + "%";
  if (percent < 0) b.removeAttribute("aria-valuenow");
  else b.setAttribute("aria-valuenow", percent);
}

// result is the line above the table: how the scan went. The mark says at once whether somebody looked at the files: a
// question mark is never a tick.
const resultMarks = { "nothing found": "ok", "not scanned": "ask", "nothing to scan": "wait", malware: "bad", unwanted: "bad", look: "bad", "test file": "wait" };
function result(v, runs) {
  if (runs) return [make("div", "", make("b", "", v.title), make("p", "file", v.file || v.text)), v.stopping ? make("span", "q", "One moment") : button("Stop", "", () => ask("scan/stop"))];
  if (v.busy) return [mark("now"), make("div", "", make("b", "", "A scan is running"), make("p", "", v.busy + ".")), button("Show it", "", () => go(view.scan.tab || "computer"))];
  const ready = v.state === "ready", sign = resultMarks[v.mark];
  const says = [v.text, ready && tabNow.scan === "computer" ? view.scan.last : "", v.when ? "It ended " + v.when + "." : "", v.known].filter(Boolean).join(" ");
  return [sign ? mark(sign) : null, make("div", "", make("b", "", v.title), make("p", "", says)), v.guide ? button("Show me how to get an antivirus", "main", () => openGuide(v.guide)) : v.findings.some(needsSomebody) ? button("Show me step by step", "main", startPath) : null, v.state === "done" && tabNow.scan !== "downloads" ? button("Save as a file", "", () => ask("scan/save?tab=" + tabNow.scan)) : null].filter(Boolean);
}

// scanDetails are the details of the row that somebody chose.
function scanDetails(r) {
  if (!r) return details("scan", null);
  if (r.finding) return details("scan", [r.finding, scan.state === "running", showsSteps.has(r.finding.id)], () => foundDetails(r.finding, scan.state === "running"));
  if (r.missed) return details("scan", r, () => [detailTitle(r.sign, r.missed.where + ": " + r.missed.count), make("p", "", r.missed.why), filesOf(r.missed)].filter(Boolean));
  if (r.extension) return details("scan", r, () => [detailTitle("ask", r.name), make("p", "", "This extension of " + r.extension.editor + " didn't come from the store of the editor. Do you know it?")]);
  if (r.past) return details("scan", r, () => pastDetails(r.past));
  details("scan", null);
}

// mover is the button that takes a file away. Its picture is the one of the quarantine in the menu.
function mover(f) {
  const b = button("Move to quarantine", "main", () => tellFound(f, "move")), box = shape("svg", { viewBox: "0 0 20 20", "aria-hidden": "true" }, "ic");
  box.append(shape("path", { d: "M3 6h14v11H3zM3 6l2-3h10l2 3M8 10h4" }));
  b.prepend(box);
  return b;
}

const filesOf = (m) => (m.files.length ? make("ul", "addresses", ...codes(m.files), ...(m.more ? [make("li", "q", "and " + m.more + " more")] : [])) : null);
const acts = (...buttons) => make("div", "acts", ...buttons.filter(Boolean));
const showsSteps = new Set(); // the findings whose steps somebody opened

// foundDetails is everything about one finding. For malware, the steps are always there.
function foundDetails(f, runs) {
  const first = f.reasons[0], look = f.result === "look", out = [detailTitle(findingRow(f).sign, look && !f.moved ? f.name : f.title)];
  if (look) {
    out.push(make("p", "", first ? first.why : upper(f.short) + "."));
    if (first && first.code) out.push(command({ command: first.code, script: first.script, from: first.from }));
  } else {
    out.push(make("p", "", f.about ? f.about + " " : null, f.calls));
  }
  if (f.note) out.push(make("p", "", f.note));
  if (f.busy) return [...out, make("p", "note", "One moment.")];
  const about = f.facts.filter((one) => one.name !== "SHA-256").map((one) => [one.name, one.name === "What it is" ? upper(one.text) : one.text]), sum = f.facts.filter((one) => one.name === "SHA-256").map((one) => [one.name, make("span", "", one.text, copyOf("the SHA-256", "found/copy?id=" + f.id))]);
  if (look && about.length) out.push(facts(about));

  const steps = !look || f.moved || showsSteps.has(f.id);
  const buttons = [
    f.move ? mover(f) : null,
    look && !f.moved && f.steps.length ? button(steps ? "Hide the steps" : "What should I do?", "", () => { if (!showsSteps.delete(f.id)) showsSteps.add(f.id); drawPage(); }) : null,
    f.know ? button("I know it", "", () => knowFound(f)) : null,
    f.folder && look ? button("Show the folder", "", () => tellFound(f, "folder")) : null,
    f.again && !runs ? button("Look at it again", "", () => begin("found/again?id=" + f.id, "files")) : null,
    f.hide && (f.moved || !look) ? button("I'm finished", "", () => askAndSay("found/hide?id=" + f.id, "You are finished with " + f.name + ".", whatIsLeft, "home")) : null,
  ];
  if (look) out.push(acts(...buttons));
  if (steps && f.steps.length) out.push(make("h3", "", f.result === "malware" ? "Do this now, step by step" : "What to do"), make("ol", "do", ...f.steps.map((s, n) => scanStep(f, s, n))));
  if (!look && buttons.some(Boolean)) out.push(acts(...buttons));
  const rest = f.reasons.slice(look ? 1 : 0);
  if (rest.length) out.push(make("h3", "", "More warning signs"), make("ul", "lines", ...rest.map(reason)));
  if (!look && about.length) out.push(make("h3", "", "About this file"), facts([...about, ...sum]));
  if (look && sum.length) out.push(facts(sum));
  return out;
}

function reason(r) {
  const about = make("div", "q", r.why);
  if (r.code) about.append(command({ command: r.code, script: r.script, from: r.from }));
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
      return [mover(f)];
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

$("scan-now").onclick = startQuick;
$("scan-file").onclick = () => choosePlace("file");
$("scan-folder").onclick = () => choosePlace("folder");
$("scan-downloads").onchange = (e) => ask("downloads?on=" + e.target.checked);
