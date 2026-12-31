// The page History: what is in the quarantine, what somebody knows, and what happened on each day. Go has it from the files
// of the engine, see internal/scan. A file in the quarantine has an ID here, and never a path.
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
  drawHistory();
};

function drawHistory() {
  const v = past;
  part("week", v.week, () => ($("week").textContent = v.week));
  part("history-said", v.said, () => {
    $("history-said").hidden = !v.said;
    $("history-said").textContent = v.said;
  });
  part("history-problems", v.problems, () => {
    $("history-problems").hidden = !v.problems.length;
    $("history-problems").textContent = v.problems.join(" ");
  });
  list("kept", v.kept, (k) => [
    named(k.name), make("div", "q path", k.why + " " + k.when, make("small", "", k.where)),
    make("span", "does", button("Bring it back", "", () => bringBack(k)), button("Delete for good", "", () => deleteKept(k))),
  ]);
  list("broken", v.broken, (name) => [make("code", "", name)]);
  part("known-count", view.known.length, () => ($("known").querySelector("summary").textContent = "Show the list (" + view.known.length + ")"));
  list("known", view.known, (k) => [named(k.name, k.note), make("span", "q", k.note), button("Take back", "", () => ask("back?id=" + k.id))]);
  part("days", v.days, () => fill($("days"), v.days.map((d) => make("section", "", make("h2", "", d.name), make("ul", "", ...d.rows.map(happened))))));
  $("no-days").hidden = v.days.length > 0;
  $("days-more").hidden = !v.more;
  $("history-delete").hidden = !v.days.length;
}

function happened(r) {
  const text = make("div", "", r.text);
  if (r.more.length) text.append(more("Show what it found", r.more.map((m) => make("li", "", m))));
  return make("li", "", mark(r.mark), make("b", r.mark === "bad" ? "red" : "", r.time), text);
}

function bringBack(k) {
  const does = () => ask("kept/back?" + new URLSearchParams({ id: k.id, sure: k.ask }));
  if (!k.ask) return does();
  sure("Bring " + k.name + " back?", k.why + " If you bring it back, it can start again.", "Bring it back", does);
}

function deleteKept(k) {
  sure("Delete " + k.name + " for good?", "After that, nobody can bring it back.", "Delete for good", () => ask("kept/delete?" + new URLSearchParams({ id: k.id, sure: true })));
}

$("history-delete").onclick = () => sure("Delete the history?", "Oopsdex forgets its scans and what happened to your files. The files in the quarantine stay, and Oopsdex still knows the programs that you know.", "Delete the history", () => ask("history/delete?sure=true"));
$("days-more").onclick = () => {
  mostDays += stepDays;
  pages.history();
};
