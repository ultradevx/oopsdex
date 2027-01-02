// The pages History and Quarantine: what happened, what somebody knows, and the files that can't start any more. Go has it
// from the files of the engine, see internal/scan. A file in the quarantine has an ID here, and never a path.
"use strict";

const stepDays = 60; // lines
let past = null, mostDays = stepDays, pastAsked = 0, pastGot = 0;

pages.history = async () => {
  const mine = ++pastAsked;
  let v;
  try {
    v = await (await fetch("/api/history?most=" + mostDays)).json();
  } catch {
    return; // the program is ending
  }
  if (mine < pastGot) return;
  pastGot = mine;
  past = v;
  ({ home: drawToday, history: drawHistory, quarantine: drawQuarantine, scan: () => tabNow.scan === "downloads" && scan && downloadRows() })[page]?.();
};
pages.quarantine = pages.history;

function problems(id) {
  const v = past;
  part(id + "-problems", v.problems, () => {
    $(id + "-problems").hidden = !v.problems.length;
    $(id + "-problems").replaceChildren(mark("bad"), make("span", "", v.problems.join(" ")));
  });
}

function drawHistory() {
  if (!past) return;
  const v = past, knows = tabNow.history === "known";
  drawDone("history");
  part("history-said", v.said, () => {
    $("history-said").hidden = !v.said;
    $("history-said").textContent = v.said;
  });
  problems("history");
  heads("history", knows ? ["Name", "What it is"] : ["Name", "What", "Result", "Time"]);
  const lead = knows ? "Oopsdex doesn't show these, except if their command or their file changes." : v.week + " This is only a list, so you don't need to do anything here.";
  part("history-lead", lead, () => ($("history-lead").textContent = lead));
  $("days-more").hidden = knows || !v.more;
  $("history-delete").hidden = knows || !v.days.length;
  if (knows) {
    return table("history", view.known.map((k) => ({ key: "known " + k.id, sign: "ok", name: k.name, cells: [k.note || "A program"], known: k })), {
      empty: "Nothing is here. If you click on “I know it” somewhere, it comes here, and you can take it back.",
      shows: (r) => details("history", r, () => [detailTitle("ok", r.name), make("p", "", r.known.note), make("div", "acts", button("Take back", "", () => askAndSay("back?id=" + r.known.id, "You took back that you know " + r.name + ".", "If Oopsdex sees a warning sign there, it asks you again.")))]),
    });
  }
  const rows = v.days.flatMap((d) => [{ group: d.name }, ...d.rows.map((r, n) => ({ key: d.name + " " + r.time + " " + r.name + " " + (d.rows.length - n), sign: r.mark, name: r.name, cells: [r.where, r.result, r.time], past: r }))]);
  table("history", rows, { empty: "Nothing happened yet. After a scan or a new download, you find it here.", shows: (r) => details("history", r, () => pastDetails(r.past)) });
}

function pastDetails(r) {
  return [detailTitle(r.mark, r.name), make("p", "", r.text + "."), ...((r.more || []).length ? [make("h3", "", "What it found"), make("ul", "addresses", ...r.more.map((m) => make("li", "", m)))] : [])];
}

// ---- The quarantine ----

function drawQuarantine() {
  if (!past) return;
  const v = past;
  problems("quarantine");
  drawTold();
  const rows = [...v.kept.map((k) => ({ key: k.id, sign: "", name: k.name, cells: [k.where, k.why, k.time], kept: k })), ...v.broken.map((name) => ({ key: "broken " + name, sign: "ask", name, cells: ["", "Damaged, nobody can bring it back", ""] }))];
  table("quarantine", rows, {
    best: v.kept.length ? v.kept[0].id : null, // so that somebody sees at once what they can do
    empty: "The quarantine is empty, so there is nothing to do here. If a scan finds something bad, you can move it here.",
    shows: (r) => details("quarantine", r && r.kept, () => [
      detailTitle("", r.name), make("p", "", r.kept.why + " " + r.kept.when), facts([["It was in", r.kept.where]]),
      make("h3", "", "What do you want to do?"), keptChoices(r.kept),
      ...(r.kept.ask ? [make("p", "q", "Did you open this file before it came here? Then it could already do something."), make("div", "acts", button("I opened it, show me what to do", "", () => startHacked("file")))] : []),
    ]),
  });
}

// keptChoices are the three things that somebody can do with a file. The first one is what Oopsdex recommends.
function keptChoices(k) {
  const leave = choice(pathSigns.yes, "Leave it here", "I recommend it. It can't start here.", () => tell({ did: "left", says: k.name + " stays in the quarantine.", bad: k.ask }));
  leave.className = "best";
  return make("div", "choices", leave,
    choice("M8 5L4 9l4 4M4 9h8a4 4 0 0 1 0 8H9", "Bring it back", "Only if you know this file and need it. Then it can start again.", () => bringBack(k)),
    choice("M4 6h12M8 6V4h4v2M6 6l1 11h6l1-11", "Delete for good", "Nobody can bring it back after that.", () => deleteKept(k)));
}

// ---- What happened after a click, and what comes next ----

let told = null; // { did, says, bad } for the last click here, until somebody leaves the page

const afterKept = {
  left: "It can't start, and you don't need to do anything else.",
  deleted: "You don't need to do anything else.",
  back: "It can start again now. If you aren't sure about it any more, scan this computer.",
};

function tell(what) {
  told = what;
  calmUntil = performance.now() + calm; // another file can be at the same place now
  drawQuarantine();
  $("quarantine-answer").scrollIntoView({ block: "nearest" }); // in a low window, the choices are far below it
}

function drawTold() {
  part("quarantine-answer", told, () => {
    $("quarantine-answer").hidden = !told;
    if (!told) return;
    fill($("quarantine-answer"), [make("p", "", make("b", "", told.says + " "), told.bad && told.did !== "back" ? "It can't start any more. But if you opened it before, it could already do something." : afterKept[told.did]), told.bad && told.did !== "back" ? button("I opened it", "", () => startHacked("file")) : null, told.did === "back" ? button("Scan now", "", startQuick) : null, button("Back to Home", "", () => go("home"))].filter(Boolean));
  });
}

// doKept asks Go, and then says what happened. Go has the sentence, because it knows if everything is like before.
async function doKept(what, did, bad) {
  told = null;
  await ask(what);
  if (failed) return;
  await pages.quarantine();
  if (page === "quarantine") tell({ did, says: past.said, bad });
}

function bringBack(k) {
  const does = () => doKept("kept/back?" + new URLSearchParams({ id: k.id, sure: k.ask }), "back");
  if (!k.ask) return does();
  sure("Bring " + k.name + " back?", k.why + " If you bring it back, it can start again.", "Bring it back", does);
}

function deleteKept(k) {
  sure("Delete " + k.name + " for good?", "After that, nobody can bring it back.", "Delete for good", () => doKept("kept/delete?" + new URLSearchParams({ id: k.id, sure: true }), "deleted", k.ask));
}

$("history-delete").onclick = () => sure("Delete the history?", "Oopsdex forgets its scans, the checks of your code, and what happened to your files. The files in the quarantine stay, and Oopsdex still knows the programs that you know.", "Delete the history", () => ask("history/delete?sure=true"));
$("days-more").onclick = () => {
  mostDays += stepDays;
  pages.history();
};
