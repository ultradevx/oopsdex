// The page Starts by itself: the programs that start with the computer, and the extensions of the editors and the browsers.
"use strict";

pages.starts = () => {
  const v = view, on = tabNow.starts;
  count("editors", v.extensions.length);
  count("browsers", v.browsers.filter((b) => b.id).length);
  $("tab-unread").hidden = !v.unread.length;
  if (on === "unread" && !v.unread.length) return openTab("starts", "programs");
  heads("starts", { programs: ["Name", "Started by", "Status", "Signed"], editors: ["Name", "Editor", "Where it came from"], browsers: ["Name", "Browser", "Where it came from", "May read"], unread: ["Place"] }[on]);
  const last = v.lookedAt ? " The last look was at " + v.lookedAt + "." : "";
  const lead = { programs: v.starting.text + "." + last, editors: v.editors.length ? "Extensions can read your code and your files." : "", browsers: "These didn't come from the store, or a policy installed them. Oopsdex looks at Chrome, Edge, Brave and Firefox." + (v.browsersClosed && v.browsers.length ? " It couldn't read all of them." : ""), unread: "Mostly, this needs an administrator. So nobody knows what is there." }[on];
  part("starts-lead", lead, () => ($("starts-lead").textContent = lead));
  $("starts-save").hidden = !v.lookedAt; // the file has every tab, so it doesn't matter which one is open
  answer("starts");
  if (on === "programs") return startRows(v);
  if (on === "unread") return table("starts", v.unread.map((place) => ({ key: place, sign: "ask", name: place, cells: [] })), { shows: () => details("starts", null) });
  if (on === "browsers") return browserRows(v);
  table("starts", v.editors.map((e, n) => ({ key: "editor " + n, sign: e.mark, name: e.name, cells: [e.editor, e.says] })), {
    empty: "Oopsdex found no editor with extensions.",
    shows: () => details("starts", v.extensions.length ? v.extensions : null, () => [
      detailTitle("ask", v.extensions.length === 1 ? "1 extension came from a file" : v.extensions.length + " extensions came from a file"),
      make("p", "", v.extensions.map((e) => e.name.trim()).join(", ") + (v.extensions.length === 1 ? ". It didn't come from the store of the editor. Do you know it?" : ". They didn't come from the store of the editor. Do you know them?")),
      make("div", "acts", button(v.extensions.length === 1 ? "I know it" : "I know them", "main", () => askAndSay("extensions", v.extensions.length === 1 ? "Oopsdex won't ask about this extension again." : "Oopsdex won't ask about these extensions again.", whatIsLeft, "known"))),
    ]),
  });
};

const turnedOff = "Turned off";
const signedSays = { yes: "Yes", no: "No", "": "Not known" };

function startRows(v) {
  const items = v.items.filter(isStart), seen = new Set();
  const rows = [];
  for (const i of items) {
    const s = v.starts.find((s) => s.item === i.id);
    rows.push({ key: "item " + i.id, sign: "bad", name: i.name, cells: [i.from, i.gone ? "Isn't there any more" : upper(i.short) + (i.off ? ", turned off" : ""), s ? signedSays[s.signed] : ""] });
  }
  for (const [n, s] of v.starts.entries()) {
    if (items.some((i) => i.id === s.item)) continue;
    let key = "start " + s.name + s.from;
    if (seen.has(key)) key += n;
    seen.add(key);
    rows.push({ key, sign: s.new ? "info" : "", name: s.name, cells: [s.from, s.off ? turnedOff : s.new ? "New since " + s.new : "No warning sign", signedSays[s.signed]], start: s });
  }
  const fresh = (r) => (r.sign === "bad" ? 0 : r.sign === "info" ? 1 : 2);
  rows.sort((a, b) => fresh(a) - fresh(b));
  table("starts", rows, {
    best: items.length ? "item " + items[0].id : null, empty: v.lookedAt ? "No program starts by itself." : "Oopsdex is looking.",
    shows: (r) => details("starts", r && [r, items], () => (r.start ? startDetails(r.start) : itemDetails(items.find((i) => "item " + i.id === r.key)))),
  });
}

const startDetails = (s) => [detailTitle(s.new ? "info" : "", s.name), s.off ? "" : make("p", "", s.new ? "It is new since " + s.new + ". If you just installed something, this is normal." : "Oopsdex sees no warning sign here, so you don't need to do anything."), facts([["Runs", s.script], ["Started by", s.from], ["Signed", signedSays[s.signed]], ["New since", s.new], ["File changed", s.changed], ["Status", s.off ? turnedOff : ""]]), make("code", "box", s.command), ...(s.copy ? [copyOf("the command", "copy/text?id=" + s.copy)] : []), ...turner(s)];

// turner is the switch of the system for a program that starts by itself. Most of its programs have none.
function turner(s, main = "") {
  if (s.turns === "admin") return [make("p", "q", "It is for all users of this computer. Only an administrator can turn it " + (s.off ? "on again" : "off") + ", in the Task Manager under Startup apps.")];
  if (!s.turn) return [];
  return [
    make("div", "acts", button(s.off ? "Turn it on again" : "Turn it off", main, () => {
      if (s.off) return turnNow(s);
      sure("Turn off " + s.name + "?", "Then it doesn't start with the computer any more. If you need it, for example for a backup, it's missing after the next start. You can turn it on again here. It starts with: " + s.command, "Turn it off", () => turnNow(s));
    })),
    make("p", "q", s.off ? "It doesn't start with the computer now." : "Then it doesn't start with the computer any more. What runs right now goes on. You can turn it on again here."),
  ];
}

async function turnNow(s) {
  calmUntil = performance.now() + calm;
  await askAndSay("turn?off=" + !s.off + "&id=" + s.turn, s.off ? s.name + " starts with the computer again." : s.name + " doesn't start with the computer any more.", s.off ? "That begins with the next start." : "What runs right now goes on. If you miss something after the next start, turn it on again here.");
  calmUntil = performance.now() + calm; // the other button is at the same place now, and somebody can click twice
}

function browserRows(v) {
  const rows = v.browsers.map((b, n) => ({ key: b.id ? "browser " + b.id : "known " + n + b.name, sign: b.id ? "ask" : "", name: b.name, cells: [b.browser, b.says + (b.id ? "" : ", and you know it"), b.all ? "All websites" : "Some"], browser: b }));
  rows.sort((a, b) => (a.browser.id ? 0 : 1) - (b.browser.id ? 0 : 1));
  table("starts", rows, {
    best: rows.length && rows[0].browser.id ? rows[0].key : null,
    empty: !v.browsersLooked ? "Oopsdex is looking." : v.browsersClosed ? "Oopsdex couldn't read all of your browsers, so nobody knows. The tab Not readable has the files." : "Oopsdex found none that came from outside the store.",
    shows: (r) => details("starts", r && r.browser, () => browserDetails(r.browser)),
  });
}

const browserDetails = (b) => [
  detailTitle(b.id ? "ask" : "", b.name), make("p", "", b.why),
  facts([["Browser", b.browser], ["Profile", b.profiles], ["Folder", b.folder], ["May read", b.all ? "All websites. So it sees your emails there, and what you type" : "Only some websites"]]),
  b.id ? make("div", "acts", button("I know it", "main", () => askAndSay("browser?id=" + b.id, "Oopsdex won't ask about " + b.name + " again.", whatIsLeft, "known"))) : null,
  make("h3", "", "If you don't know it"), make("p", "", "Type ", make("code", "", b.page), " into the address bar of " + b.browser + (b.fixed ? ". There you can see it, but only who made the policy can remove it. If this is your own computer, scan it with your antivirus program." : ". There you can turn it off or remove it.") + " Oopsdex never changes your browser."),
];

$("starts-save").onclick = () => ask("starts/save");
