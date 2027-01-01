// The page Packages: which packages of a project have known security problems. Before the click on the button, it only shows
// what would be sent. Go does all of it, see internal/deps.
"use strict";

let bought = null, boughtAsked = 0, boughtTimer = 0;

pages.packages = async () => {
  const mine = ++boughtAsked;
  clearTimeout(boughtTimer);
  let v;
  try {
    v = await (await fetch("/api/packages")).json();
  } catch {
    return; // the program is ending
  }
  if (mine !== boughtAsked) return;
  bought = v;
  drawPackages();
  if (["reading", "asking"].includes(v.state) && page === "packages" && !document.hidden) boughtTimer = setTimeout(pages.packages, 1000);
};

function drawPackages() {
  if (!bought) return;
  const v = bought, busy = v.state === "reading" || v.state === "asking", results = v.packages.length > 0;
  $("packages-stop").hidden = !busy;
  $("packages-choose").hidden = busy;
  $("packages-choose").className = v.state === "ready" ? "main" : "";
  $("packages-ask").hidden = busy || !v.count;
  $("packages-ask").textContent = (v.state === "done" ? "Ask " + v.who + " again" : "Ask " + v.who);
  part("packages-result", [v.state, v.title, v.text, v.mark, v.notes], () => {
    const sign = v.mark || (results ? "bad" : "");
    fill($("packages-result"), [sign ? mark(sign) : "", make("div", "", make("b", "", v.title), make("p", "", v.text), ...v.notes.map((n) => make("p", "", n)))]);
  });
  heads("packages", results ? ["Package", "Problems", "How bad", "Fixed in"] : ["Package", "Version", "From"]);
  // Without a result, the table is what it sends. Nobody has to guess that.
  const rows = results
    ? v.packages.map((p, n) => ({ key: "problem " + n + p.name, sign: "bad", name: p.name, cells: [String(p.problems.length + p.more), p.how || "Nobody says", p.bad ? "Remove it" : p.fixed || "No fix yet"], pack: p }))
    : v.sends.map((p, n) => ({ key: "sends " + n + p.name, sign: "", name: p.name, cells: [p.version, p.from] }));
  table("packages", rows, {
    best: results ? rows[0].key : null,
    empty: v.state === "ready" ? "You see here which packages your project has, before anything is sent." : busy ? "Please wait." : "There is no package to ask about.",
    shows: (r) => details("packages", r && r.pack, () => packageDetails(r.pack)),
  });
  part("packages-more", [results, v.more], () => ($("packages-table").title = !results && v.more ? "And " + v.more.toLocaleString("en") + " more" : ""));
}

function packageDetails(p) {
  return [
    detailTitle("bad", p.name), p.files ? make("p", "q", "From " + p.files) : "",
    ...p.problems.flatMap((one) => [
      make("h3", "", one.title), make("p", "q", [one.how, one.name, one.use].filter(Boolean).join(", ")),
      one.id ? acts(button("Read more about " + one.name, "", () => ask("packages/link?id=" + one.id))) : "",
    ]),
    p.more ? make("p", "q", "And " + many(p.more, "more problem") + ".") : "",
    make("h3", "", "What to do"), ...p.todo.map((t) => make("p", p.bad ? "red" : "", t)), ...p.updates.map((c) => make("code", "box", c)), p.else ? make("p", "", p.else) : "",
  ];
}

$("packages-choose").onclick = () => ask("packages/choose");
$("packages-ask").onclick = () => ask("packages/ask?sure=true");
$("packages-stop").onclick = () => ask("packages/stop");
