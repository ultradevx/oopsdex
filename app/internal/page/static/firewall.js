// The page Firewall: which programs may use the internet, and which websites nobody can open. The rules are in the firewall
// of Windows, and Oopsdex only knows a program by its number here. The websites are in its hosts file.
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
  const state = on === "sites" ? sitesState(v) : v;
  part("firewall-state", [state.mark, state.title, state.says, state.off, state.locked], () => fill($("firewall-state"), [
    mark(state.mark), make("div", "", make("b", "", state.title), make("p", "", state.says), state.locked ? make("p", "note", state.locked) : null),
    state.off ? button("Show me how to turn it on", "", () => openGuide("guides/windows/firewall")) : null,
  ].filter(Boolean)));
  $("firewall-choose").hidden = busy || !!v.locked || v.other || on !== "allowed";
  $("firewall-site").hidden = $("firewall-block").hidden = busy || !!v.noSites || on !== "sites";
  part("firewall-heads", on, () => {
    const names = { allowed: ["Program", "Out to the internet", "In from outside", "Seen"], sites: ["Website", "Rule", "For whom", "Names"], made: ["Program", "Rule", "Direction", "Where"], kinds: ["Network", "Firewall", "Who can begin", "Now"] }[on];
    [...$("firewall-table").querySelectorAll("th")].forEach((th, n) => headOf("firewall", th, n, names[n]));
    const find = on === "sites" ? "Search a website" : on === "kinds" ? "Search a network" : "Search a program";
    $("firewall-find").placeholder = find;
    $("firewall-find").setAttribute("aria-label", find);
  });
  if (on === "sites") {
    return table("firewall", v.sites.map((s) => ({ key: "site " + s.site, sign: s.mark, name: s.site, cells: [s.does, "Everybody", many(s.names.length, "name")], finds: s.names.join(" "), site: s })), {
      empty: v.noSites ? "" : "No website is blocked.",
      shows: (r) => details("firewall", r && [r.site, busy, v.noSites], () => siteDetails(r.site, busy || !!v.noSites)),
    });
  }
  if (on === "allowed") {
    return table("firewall", v.programs.map((p) => ({ key: "program " + p.id, sign: p.mark, name: p.name, cells: [p.out, p.in, p.seen ? many(p.seen, "address").replace("addresss", "addresses") : ""], program: p })), {
      empty: v.silent ? "" : "No program has been online since " + v.since + ".",
      shows: (r) => details("firewall", r && [r.program, busy], () => fireDetails(r.program, busy)),
    });
  }
  if (on === "made") {
    return table("firewall", v.rules.map((r, n) => ({ key: "rule " + n, sign: "", name: r.program, cells: [r.does, r.side, r.where], rule: r })), {
      empty: v.silent ? "" : "There are no rules for your programs.",
      shows: (r) => details("firewall", r && r.rule, () => [detailTitle("", r.rule.program), facts([["Name of the rule", r.rule.name], ["Place", r.rule.file]]), make("p", "q", r.rule.mine ? "Oopsdex made this rule. You change it on the tab Programs." : "Windows, or another program, made this rule. Oopsdex only shows it.")]),
    });
  }
  table("firewall", v.networks.map((n) => ({ key: n.name, sign: n.mark, name: n.name, cells: [n.does, n.in, n.now ? "Yes" : ""], network: n })), { shows: () => details("firewall", null) });
}

function fireDetails(p, busy) {
  const buttons = p.actions.map((a, n) => button(fireActions[a][0], n ? "" : a === "allow" ? "" : "main", () => ask(a === "again" ? "firewall/again?id=" + p.id : "firewall/set?id=" + p.id + "&to=" + fireActions[a][1])));
  return [detailTitle(p.mark, p.name), make("p", "", p.says), facts([["Place", p.file]]), busy || !buttons.length ? "" : make("div", "acts", ...buttons)].filter(Boolean);
}

// ---- Websites ----

function sitesState(v) {
  const n = v.sites.length;
  return {
    mark: v.sites.some((s) => s.again) ? "bad" : n ? "ok" : v.noSites ? "ask" : "wait", title: n ? many(n, "website") + (n === 1 ? " is blocked" : " are blocked") : v.noSites ? "You can't block a website here" : "Block a website",
    says: "Type its name, or paste its address. Then no browser on this computer opens it, for everybody who uses it. Windows asks you first, and you can undo it here.", off: false, locked: v.noSites,
  };
}

function siteDetails(s, still) {
  const allow = button("Allow it again", "", () => ask("firewall/open?site=" + encodeURIComponent(s.site)));
  const again = s.again ? button("Block it again", "main", () => ask("firewall/site?sites=" + encodeURIComponent(s.site))) : "";
  return [detailTitle(s.mark, s.site), make("p", "", s.says), facts([["Blocked names", s.names.join(", ")]]), still ? "" : make("div", "acts", ...[again, allow].filter(Boolean))].filter(Boolean);
}

async function blockSite() {
  const typed = $("firewall-site").value;
  await ask("firewall/site?sites=" + encodeURIComponent(typed));
  if (!failed && $("firewall-site").value === typed) $("firewall-site").value = ""; // after a mistake, somebody can repair it
}

$("firewall-block").onclick = blockSite;
$("firewall-site").onkeydown = (e) => {
  if (e.key === "Enter") e.preventDefault(), blockSite();
};
$("firewall-choose").onclick = () => ask("firewall/choose");
