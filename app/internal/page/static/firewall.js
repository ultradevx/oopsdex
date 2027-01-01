// The page Firewall: which programs may use the internet. The rules are in the firewall of Windows, and Oopsdex only knows
// a program by its number here.
"use strict";

let fire = null, fireAsked = 0, fireGot = 0;
let fireWants = null; // the program that somebody comes for from the page Connections

pages.firewall = async () => {
  saidBar("firewall");
  if (fire) drawFire(); // at once, and again if something is new
  const v = await controlled("firewall", (n) => (n ? (fireGot = n) : [++fireAsked, fireGot]));
  if (v) fire = v;
  if (v && fireWants) {
    // Only exactly this file: another program can have the same name.
    const { file, name } = fireWants, one = v.programs.find((p) => p.file.toLowerCase() === file.toLowerCase());
    if (one) picks.firewall = "program " + one.id;
    else words.firewall = $("firewall-find").value = name; // then only programs with this name are there, and somebody chooses
    calmUntil = performance.now() + calm; // the details come now, and a click was for something else
    fireWants = null;
  }
  if (fire && page === "firewall") drawFire();
};

// inFirewall opens this page for a program. Only a click there blocks something.
function inFirewall(file, name) {
  fireWants = { file, name };
  words.firewall = $("firewall-find").value = "";
  picks.firewall = null; // until the answer is there, no program is chosen, also not the last one
  setTab("firewall", "allowed");
  go("firewall");
}

const fireActions = {
  block: ["Block it", "block"],
  home: ["Only at home", "home"],
  allow: ["Allow it again", "allow"],
  again: ["Block it there too", ""],
};

function drawFire() {
  const v = fire, on = tabNow.firewall, busy = !!view.control.busy;
  part("firewall-state", [v.mark, v.title, v.says, v.off, v.locked], () => fill($("firewall-state"), [
    mark(v.mark), make("div", "", make("b", "", v.title), make("p", "", v.says), v.locked ? make("p", "note", v.locked) : null),
    v.off ? button("Show me how to turn it on", "", () => openGuide("guides/windows/firewall")) : null,
  ].filter(Boolean)));
  $("firewall-choose").hidden = busy || !!v.locked || v.other || on !== "allowed";
  part("firewall-heads", on, () => {
    const names = { allowed: ["Program", "Out to the internet", "In from outside", "Seen"], made: ["Program", "Rule", "Direction", "Where"], kinds: ["Network", "Firewall", "Who can begin", "Now"] }[on];
    [...$("firewall-table").querySelectorAll("th")].forEach((th, n) => headOf("firewall", th, n, names[n]));
  });
  if (on === "allowed") {
    return table("firewall", v.programs.map((p) => ({ key: "program " + p.id, sign: p.mark, name: p.name, cells: [p.out, p.in, p.seen ? many(p.seen, "address").replace("addresss", "addresses") : ""], program: p })), {
      empty: "No program has been online since " + v.since + ".",
      shows: (r) => details("firewall", r && [r.program, busy], () => fireDetails(r.program, busy)),
    });
  }
  if (on === "made") {
    return table("firewall", v.rules.map((r, n) => ({ key: "rule " + n, sign: "", name: r.program, cells: [r.does, r.side, r.where], rule: r })), {
      empty: "There are no rules for your programs.",
      shows: (r) => details("firewall", r && r.rule, () => [detailTitle("", r.rule.program), facts([["Name of the rule", r.rule.name], ["Place", r.rule.file]]), make("p", "q", r.rule.mine ? "Oopsdex made this rule. You change it on the tab Programs." : "Windows, or another program, made this rule. Oopsdex only shows it.")]),
    });
  }
  table("firewall", v.networks.map((n) => ({ key: n.name, sign: n.mark, name: n.name, cells: [n.does, n.in, n.now ? "Yes" : ""], network: n })), { shows: () => details("firewall", null) });
}

function fireDetails(p, busy) {
  const buttons = p.actions.map((a, n) => button(fireActions[a][0], n ? "" : a === "allow" ? "" : "main", () => ask(a === "again" ? "firewall/again?id=" + p.id : "firewall/set?id=" + p.id + "&to=" + fireActions[a][1])));
  return [detailTitle(p.mark, p.name), make("p", "", p.says), facts([["Place", p.file]]), busy || !buttons.length ? "" : make("div", "acts", ...buttons)].filter(Boolean);
}

$("firewall-choose").onclick = () => ask("firewall/choose");
