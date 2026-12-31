// The page Rules: what Windows asks before somebody changes something important. Go reads and changes it, see
// internal/control. For each change, Windows itself asks somebody first.
"use strict";

let rules = null, draft = {}, rulesAsked = 0, rulesGot = 0;
let ruleNow = "asks"; // the one with its details below

pages.rules = async () => {
  saidBar("rules");
  if (rules) drawRules(); // at once, and again if something is new
  const v = await controlled("rules", (n) => (n ? (rulesGot = n) : [++rulesAsked, rulesGot]));
  if (v) rules = v;
  if (rules && page === "rules") drawRules();
};

// controlled asks Go for one of the pages about Windows. An older answer than the last one doesn't count.
async function controlled(what, count) {
  const [mine] = count(0);
  let answer, v;
  try {
    answer = await fetch("/api/" + what);
    v = await answer.json();
  } catch {
    return null; // the program is ending
  }
  if (mine < count(0)[1]) return null;
  count(mine);
  if (!answer.ok) {
    failed = v;
    problem();
    return null;
  }
  return v;
}

// saidBar says what Windows asks right now, or how the last change went. The three pages have the same line.
function saidBar(id) {
  const c = view.control;
  part(id + "-said", [c.busy, c.said], () => {
    const e = $(id + "-said");
    e.hidden = !c.busy && !c.said;
    e.replaceChildren(...(c.busy ? [mark("now"), make("span", "", c.busy)] : c.said ? [mark("ok"), make("span", "", c.said), button("OK", "", () => ask("rules/read"))] : []));
  });
}

const chosenFor = (l) => draft[l.id] ?? l.value;
const ruleChanges = () => rules.lines.filter((l) => chosenFor(l) !== l.value);

function drawRules() {
  const v = rules, busy = !!view.control.busy;
  for (const l of v.lines) if (draft[l.id] === l.value || l.fixed) delete draft[l.id];
  part("rules-locked", v.locked, () => {
    $("rules-locked").hidden = !v.locked;
    $("rules-locked").textContent = v.locked;
  });

  for (const level of ["normal", "strict", "locked"]) {
    const input = $("level-" + level);
    input.checked = levelNow() === level;
    input.disabled = busy || !!v.locked || (v.level === "locked" && level !== "locked") || !!v.lines.find((l) => l.id === "asks").fixed;
  }
  part("level-back", [v.level, v.locked], () => ($("level-back").hidden = v.level !== "locked" || !!v.locked));

  part("rules-lines", [v.lines, draft, busy], () => {
    const focus = document.activeElement?.id;
    $("rules-lines").replaceChildren(...v.lines.map((l) => ruleRow(l, busy)));
    if (focus?.startsWith("rule-")) $(focus)?.focus();
  });

  // Without making them again: an open list of answers would close.
  for (const row of $("rules-lines").children) row.classList.toggle("on", row.querySelector("select").id === "rule-" + ruleNow);

  const n = ruleChanges().length, asksPassword = draft.asks === "1", rights = ruleChanges().some((l) => l.id !== "path");
  $("rules-save").textContent = n === 1 ? "Save 1 change" : "Save " + n + " changes";
  $("rules-acts").hidden = !n || busy;
  part("rules-note", [asksPassword, rights, v.maker], () => {
    $("rules-note").textContent = !rights ? "" : (asksPassword
      ? "Windows asks two times: for a yes, and then for the password. If the password doesn't work, nothing changes."
      : "Windows asks if Oopsdex may do this.") + " " + v.maker;
  });
  drawLine(v.lines.find((l) => l.id === ruleNow) || v.lines[0], v, busy);
}

// levelNow is the level with the changes that somebody has chosen, but not saved.
function levelNow() {
  if (rules.level === "locked" || draft.asks === undefined) return rules.level;
  return draft.asks === "1" ? "strict" : "normal";
}

function ruleRow(l, busy) {
  const select = make("select", "", ...l.options.map((o) => {
    const e = make("option", "", o.text);
    e.value = o.value;
    return e;
  }));
  select.id = "rule-" + l.id;
  select.value = chosenFor(l);
  select.disabled = busy || !!l.fixed;
  select.setAttribute("aria-describedby", "rules-details");
  select.onchange = () => {
    draft[l.id] = select.value;
    ruleNow = l.id;
    drawRules();
  };
  const name = make("label", "", l.name);
  name.setAttribute("for", select.id);
  const row = make("li", chosenFor(l) !== l.value ? "new" : "", mark(l.mark), name, select);
  row.onclick = (e) => {
    if (e.target === select || ruleNow === l.id) return;
    ruleNow = l.id;
    drawRules();
  };
  select.onfocus = () => {
    if (ruleNow === l.id) return;
    ruleNow = l.id;
    drawRules();
  };
  return row;
}

function drawLine(l, v, busy) {
  part("rules-details", [l, v.path, busy], () => {
    if (l.id === "path" && v.path) return fill($("rules-details"), [...pathNews(v.path), make("p", "q", l.about)]);
    fill($("rules-details"), [
      detailTitle("", l.name), make("p", "", l.about), l.fixed ? make("p", "note", l.fixed) : "",
      l.undo && !busy ? make("div", "acts", button("Undo", "", () => ask("rules/undo?line=" + l.id)), make("span", "q", "Before Oopsdex changed it: " + l.undo)) : "",
    ].filter(Boolean));
  });
}

function pathNews(p) {
  const list = (title, folders) => (folders.length ? [make("h3", "", title), make("ul", "addresses", ...folders.map((f) => make("li", "", make("code", "", f))))] : []);
  return [
    detailTitle("bad", "Your PATH changed"),
    ...list("New", p.added), ...list("Not there any more", p.gone),
    p.reordered ? make("p", "", "The folders are the same, but in another order. Windows takes the first program that it finds.") : "",
    make("p", "q", "Did you just install something? Then this is probably normal."),
    make("div", "acts stay", button("Bring the old one back", "main", () => ask("path/back")), button("Keep the new one", "", () => ask("path/keep"))),
  ].filter(Boolean);
}

// ---- The levels ----

function chooseRule(id, value, only) {
  const l = rules.lines.find((one) => one.id === id);
  if (!l.fixed && (!only || l.value === only)) draft[id] = value;
}

$("level-normal").onchange = () => {
  draft = {};
  ruleNow = "asks"; // the details are about the level then
  chooseRule("asks", "5");
  chooseRule("path", "off");
  chooseRule("lock", "0");
  drawRules();
};
$("level-strict").onchange = () => {
  draft = {};
  ruleNow = "asks";
  chooseRule("asks", "1");
  chooseRule("path", "on");
  chooseRule("lock", "600", "0"); // what somebody has chosen already can stay
  chooseRule("tries", "10", "0");
  chooseRule("remote", "1", "0");
  drawRules();
};
$("level-locked").onchange = () => {
  drawRules(); // the point only goes there when it is so
  const others = rules.others.length > 0;
  $("lock-yes").hidden = $("lock-who").hidden = !others;
  $("lock-users").hidden = others;
  $("lock-text").textContent = others
    ? "You work as a normal user then. Before something important changes, Windows asks for the password of another administrator. Bad programs can't change these things with your rights any more."
    : "For this level, somebody else has to be an administrator, with a password. Then you can work as a normal user. Add a user in Windows, make them an administrator on the page Users, set a password, and come back.";
  $("lock-other").replaceChildren(...rules.others.map((o) => {
    const e = make("option", "", o.name);
    e.value = o.id;
    return e;
  }));
  fill($("lock-steps"), others ? [
    make("li", "", "Windows asks if Oopsdex may do this. Say yes."),
    make("li", "", "Windows asks for a password. Choose the other administrator there, maybe under “More choices”, and type their password. If that doesn't work, everything stays like it is."),
    make("li", "", "Sign out, and in again."),
  ] : []);
  $("lock-back").textContent = others ? rules.back : "";
  $("lock").showModal();
};
$("lock-yes").onclick = () => {
  $("lock").close();
  draft = {};
  ask("rules/lock?by=" + $("lock-other").value);
};
$("lock-users").onclick = () => {
  $("lock").close();
  go("users");
};
$("lock-no").onclick = () => $("lock").close();
$("level-back-users").onclick = () => go("users");

$("rules-save").onclick = () => {
  const all = new URLSearchParams(ruleChanges().map((l) => [l.id, draft[l.id]]));
  draft = {};
  ask("rules/save?" + all);
};
$("rules-cancel").onclick = () => {
  draft = {};
  drawRules();
};
$("unknown").onclick = () => ask("rules/unknown");
