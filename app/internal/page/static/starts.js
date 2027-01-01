// The page Starts by itself: the programs that start with the computer, and the extensions of the editors.
"use strict";

pages.starts = () => {
  const v = view, on = tabNow.starts;
  count("editors", v.extensions.length);
  $("tab-unread").hidden = !v.unread.length;
  if (on === "unread" && !v.unread.length) return openTab("starts", "programs");
  heads("starts", { programs: ["Name", "Started by", "Status", "Signed"], editors: ["Name", "Editor", "Where it came from"], unread: ["Place"] }[on]);
  const last = v.lookedAt ? " The last look was at " + v.lookedAt + "." : "";
  const lead = { programs: v.starting.text + "." + last, editors: v.editors.length ? "Extensions can read your code and your files." : "", unread: "Mostly, this needs an administrator. So nobody knows what starts there." }[on];
  part("starts-lead", lead, () => ($("starts-lead").textContent = lead));
  answer("starts");
  if (on === "programs") return startRows(v);
  if (on === "unread") return table("starts", v.unread.map((place) => ({ key: place, sign: "ask", name: place, cells: [] })), { shows: () => details("starts", null) });
  table("starts", v.editors.map((e, n) => ({ key: "editor " + n, sign: e.mark, name: e.name, cells: [e.editor, e.says] })), {
    empty: "Oopsdex found no editor with extensions.",
    shows: () => details("starts", v.extensions.length ? v.extensions : null, () => [
      detailTitle("ask", v.extensions.length === 1 ? "1 extension came from a file" : v.extensions.length + " extensions came from a file"),
      make("p", "", v.extensions.map((e) => e.name.trim()).join(", ") + (v.extensions.length === 1 ? ". It didn't come from the store of the editor. Do you know it?" : ". They didn't come from the store of the editor. Do you know them?")),
      make("div", "acts", button(v.extensions.length === 1 ? "I know it" : "I know them", "main", () => ask("extensions"))),
    ]),
  });
};

const turnedOff = "Turned off in Windows";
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

const startDetails = (s) => [detailTitle(s.new ? "info" : "", s.name), facts([["Runs", s.script], ["Started by", s.from], ["Signed", signedSays[s.signed]], ["New since", s.new], ["File changed", s.changed], ["Status", s.off ? turnedOff + ". You can turn it on again in the Task Manager." : ""]]), make("code", "box", s.command)];
