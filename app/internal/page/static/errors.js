// The page Errors: somebody pastes an error, and sees its cause and its fix. Go looks it up, see internal/lookup.
"use strict";

let known = null, knownAsked = 0, knownTimer = 0;

pages.errors = async () => {
  const mine = ++knownAsked;
  clearTimeout(knownTimer);
  let v;
  try {
    v = await (await fetch("/api/errors")).json();
  } catch {
    return; // the program is ending
  }
  if (mine !== knownAsked) return;
  known = v;
  drawErrors();
  if (v.state === "running" && page === "errors" && !document.hidden) knownTimer = setTimeout(pages.errors, 1000);
};

async function explain() {
  const mine = ++knownAsked;
  const v = await sendText("errors/look", $("errors-text").value);
  if (!v || mine !== knownAsked) return;
  known = v;
  delete picks.errors;
  drawErrors();
}

function drawErrors() {
  if (!known) return;
  const v = known, runs = v.state === "running";
  $("errors-stop").hidden = !runs;
  part("errors-result", [v.state, v.title, v.text], () => {
    $("errors-result").hidden = v.state === "ready";
    fill($("errors-result"), [v.state === "done" ? mark(v.findings.length ? "info" : "ask") : "", make("div", "", make("b", "", v.title), make("p", "", v.text))]);
  });
  const rows = [
    ...v.findings.map((f) => ({ key: "known " + f.id, sign: "bad", name: f.title, cells: [f.line ? String(f.line) : "", f.count > 1 ? f.count.toLocaleString("en") : ""], known: f })),
    ...v.similar.map((f) => ({ key: "similar " + f.id, sign: "ask", name: f.title, cells: ["Similar", ""], known: f })),
    ...v.others.map((o, n) => ({ key: "other " + n, sign: "ask", name: o.text, cells: [o.line ? String(o.line) : "", ""], other: o })),
  ];
  $("errors-frame").hidden = rows.length < 2; // one alone needs no list
  table("errors", rows, { best: rows.length === 1 || (rows.length && rows[0].known) ? rows[0].key : null, shows: (r) => details("errors", r, () => (r.known ? errorDetails(r.known, r.sign === "ask") : otherDetails(r.other))) });
}

function errorDetails(f, guess) {
  const again = f.count > 1 ? ", and " + many(f.count - 1, "more line") : "";
  return [
    detailTitle(guess ? "ask" : "", f.title),
    guess ? make("p", "q", "This is a guess. It can be something else.") : make("code", "box", f.text), f.line ? make("p", "q", "Line " + f.line.toLocaleString("en") + again) : "",
    make("h3", "", "Cause"), ...blocksOf(f.cause), make("h3", "", "Fix"), ...blocksOf(f.fix),
    f.links.length ? acts(...f.links.map((site, n) => button("Read more on " + site, "", () => ask("errors/link?id=" + f.id + "&n=" + n)))) : "",
  ];
}

const otherDetails = (o) => [
  detailTitle("ask", "Nobody knows this one yet"), make("code", "box", o.text),
  make("p", "", "It looks like an error, but it isn't in the handbook. Search for this line on the internet, without passwords and names."),
  make("p", "", "Did you solve it? Then you can add it, and help the next person. Take out passwords and names first."),
  acts(button("Add it on GitHub", "", () => ask("link?to=report"))),
];

$("errors-look").onclick = explain;
$("errors-open").onclick = () => ask("errors/open");
$("errors-stop").onclick = () => ask("errors/stop");
$("errors-text").onkeydown = (e) => sendsText(e, explain);
