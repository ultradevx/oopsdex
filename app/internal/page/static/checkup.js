// "Check Oopsdex": for somebody who has the feeling that Oopsdex itself doesn't work. Go looks at it, see internal/checkup.
// Each line says what it means. If something is wrong, it says what to do, and has a button if Oopsdex can do it.
"use strict";

let checkup = null, checkupTimer = 0;

async function openCheckup() {
  checkup = null;
  go("checkup");
  await ask("checkup/look");
}

pages.checkup = async () => {
  clearTimeout(checkupTimer);
  let v;
  try {
    v = await (await fetch("/api/checkup")).json();
  } catch {
    return; // the program is ending
  }
  checkup = v;
  drawCheckup();
  if (v.looking && page === "checkup") checkupTimer = setTimeout(pages.checkup, 500);
};

function drawCheckup() {
  const v = checkup, first = v.checks.find((c) => c.state === "bad" && c.button) || v.checks.find((c) => c.button);
  part("checkup", v, () => {
    $("checkup-title").textContent = v.title;
    $("checkup-text").textContent = v.text;
    $("checkup-list").setAttribute("aria-busy", String(v.looking));
    fill($("checkup-list"), (v.looking ? [] : v.checks).map((c) => make("li", c.state, mark({ good: "ok", look: "info", bad: "bad" }[c.state]), make("div", "", make("b", "", c.title), make("span", "q", c.text)),
      c.button ? button(c.button, c === first ? "main" : "", () => repair(c.id)) : null)));
    $("checkup-wait").hidden = !v.looking;
    $("checkup-more").hidden = v.looking;
    fill($("checkup-foot"), v.looking ? [button("Back", "", () => go("settings"))]
      : [button("Check again", "", () => ask("checkup/look")), button("Save a report", "", () => ask("checkup/save")), button("Back", "", () => go("settings"))]);
  });
}

async function repair(id) {
  await ask("checkup/repair?id=" + id);
  if (!failed) pages.checkup();
}

$("checkup-open").onclick = openCheckup;
