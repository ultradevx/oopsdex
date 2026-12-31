// A guide of the handbook on its own page: why, and the numbered steps. Go has the texts, see internal/help. The page
// only says which guide and which step it means, and never an address.
"use strict";

let guide = null; // the last answer
let from = "home"; // the page that somebody goes back to

// openGuide shows a guide by its ID, like "guides/windows/firewall".
async function openGuide(id) {
  if (!(await readGuide(id))) return;
  if (page !== "guide") from = page;
  go("guide");
}

async function readGuide(id) {
  let answer, ok;
  try {
    const r = await fetch("/api/guide?" + new URLSearchParams({ id }));
    [ok, answer] = [r.ok, await r.json()];
  } catch {
    return false; // the program is ending
  }
  if (!ok) {
    failed = answer;
    problem();
    return false;
  }
  guide = answer;
  return true;
}

pages.guide = async () => {
  drawGuide();
  if (guide.check && (await readGuide(guide.id)) && page === "guide") drawGuide(); // it says what the computer answered now
};

function drawGuide() {
  const g = guide, c = g.check;
  part("guide", [g.id, g.steps.length], () => {
    $("guide-title").textContent = g.title;
    $("guide-why").textContent = g.why;
    $("guide-version").textContent = g.version ? "These steps are for " + g.version + "." : "";
    fill($("guide-steps"), g.steps.map((s, n) => guideStep(g.id, s, n)));
  });
  part("guide-check", [g.id, c], () => {
    $("guide-check").hidden = !c;
    if (c) $("guide-check").replaceChildren(mark(marks[c.state]), make("span", "", make("b", "", c.name), ": " + c.text + "." + (c.reason ? " " + c.reason : "")));
  });
  part("guide-acts", [g.id, g.opens, !!c, from], () => {
    const acts = [];
    if (g.opens) acts.push(button("Open the settings", "main", () => ask("panel?" + new URLSearchParams({ id: g.id }))));
    if (c) acts.push(button("Check again", g.opens ? "" : "main", checkAgain));
    acts.push(button("Back", "", () => go(from)));
    fill($("guide-acts"), acts);
  });
}

function guideStep(id, s, n) {
  const which = () => new URLSearchParams({ id, n });
  const does = [];
  const texts = make("div", "", make("b", "", s.title), make("span", "q", ...text(s.text)));
  if (s.commands) {
    texts.append(make("code", "box", s.commands));
    does.push(copier("Copy", () => ask("commands?" + which())));
  }
  if (s.link) texts.append(button(s.link, "link", () => ask("step?" + which())));
  return make("li", "", make("span", "number", n + 1), texts, does.length ? make("span", "does", ...does) : null);
}

// checkAgain asks the computer. A screen reader hears the answer, also if it is the same as before.
async function checkAgain() {
  const say = $("guide-check");
  say.setAttribute("aria-busy", "true");
  await ask("protection");
  if (await readGuide(guide.id)) drawGuide();
  say.setAttribute("aria-busy", "false");
  $("heard-all").textContent = "";
  if (guide.check) $("heard-all").textContent = guide.check.name + ": " + guide.check.text;
}
