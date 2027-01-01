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

function said(id) {
  const v = past;
  part(id + "-said", v.said, () => {
    $(id + "-said").hidden = !v.said;
    $(id + "-said").textContent = v.said;
  });
  part(id + "-problems", v.problems, () => {
    $(id + "-problems").hidden = !v.problems.length;
    $(id + "-problems").replaceChildren(mark("bad"), make("span", "", v.problems.join(" ")));
  });
}

function drawHistory() {
  if (!past) return;
  const v = past, knows = tabNow.history === "known";
  said("history");
  heads("history", knows ? ["Name", "What it is"] : ["Name", "What", "Result", "Time"]);
  const lead = knows ? "Oopsdex doesn't show these, except if their command or their file changes." : v.week;
  part("history-lead", lead, () => ($("history-lead").textContent = lead));
  $("days-more").hidden = knows || !v.more;
  $("history-delete").hidden = knows || !v.days.length;
  if (knows) {
    return table("history", view.known.map((k) => ({ key: "known " + k.id, sign: "ok", name: k.name, cells: [k.note || "A program"], known: k })), {
      empty: "You didn't say about any program that you know it.",
      shows: (r) => details("history", r, () => [detailTitle("ok", r.name), make("p", "", r.known.note), make("div", "acts", button("Take back", "", () => ask("back?id=" + r.known.id)))]),
    });
  }
  const rows = v.days.flatMap((d) => [{ group: d.name }, ...d.rows.map((r, n) => ({ key: d.name + " " + r.time + " " + r.name + " " + (d.rows.length - n), sign: r.mark, name: r.name, cells: [r.where, r.result, r.time], past: r }))]);
  table("history", rows, { empty: "The history is empty.", shows: (r) => details("history", r, () => pastDetails(r.past)) });
}

function pastDetails(r) {
  return [detailTitle(r.mark, r.name), make("p", "", r.text + "."), ...((r.more || []).length ? [make("h3", "", "What it found"), make("ul", "addresses", ...r.more.map((m) => make("li", "", m)))] : [])];
}

// ---- The quarantine ----

function drawQuarantine() {
  if (!past) return;
  const v = past;
  said("quarantine");
  const rows = [...v.kept.map((k) => ({ key: k.id, sign: "", name: k.name, cells: [k.where, k.why, k.time], kept: k })), ...v.broken.map((name) => ({ key: "broken " + name, sign: "ask", name, cells: ["", "Damaged, nobody can bring it back", ""] }))];
  table("quarantine", rows, {
    empty: "The quarantine is empty.",
    shows: (r) => details("quarantine", r && r.kept, () => [
      detailTitle("", r.name), make("p", "", r.kept.why + " " + r.kept.when), facts([["It was in", r.kept.where]]),
      make("div", "acts", button("Bring it back", "", () => bringBack(r.kept)), button("Delete for good", "", () => deleteKept(r.kept))),
    ]),
  });
}

function bringBack(k) {
  const does = () => ask("kept/back?" + new URLSearchParams({ id: k.id, sure: k.ask }));
  if (!k.ask) return does();
  sure("Bring " + k.name + " back?", k.why + " If you bring it back, it can start again.", "Bring it back", does);
}

function deleteKept(k) {
  sure("Delete " + k.name + " for good?", "After that, nobody can bring it back.", "Delete for good", () => ask("kept/delete?" + new URLSearchParams({ id: k.id, sure: true })));
}

$("history-delete").onclick = () => sure("Delete the history?", "Oopsdex forgets its scans, the checks of your code, and what happened to your files. The files in the quarantine stay, and Oopsdex still knows the programs that you know.", "Delete the history", () => ask("history/delete?sure=true"));
$("days-more").onclick = () => {
  mostDays += stepDays;
  pages.history();
};
