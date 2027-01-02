// The body of a request or of an answer: with the numbers of the lines, calm colors for JSON, and parts that somebody can
// fold. All of it comes from a stranger, so it only goes into the page as text.
"use strict";

const firstLines = 300; // a larger body waits for a click, so that the page stays fast
const covered = "[hidden]"; // what Go wrote in place of a secret

// bodyOf draws a body. about says what it is, for a screen reader. covers gives what stands for each "[hidden]", see
// requests.js.
function bodyOf(text, kind, about, covers) {
  const lines = text.split("\n"), ends = kind === "JSON" ? folds(lines) : new Map(), closed = new Set(), rows = [];
  const box = make("div", "payload");
  box.tabIndex = 0; // so that the keyboard can move it
  box.setAttribute("role", "group");
  box.setAttribute("aria-label", about);

  const draw = (to) => {
    const from = rows.length;
    for (let n = from; n < Math.min(to, lines.length); n++) rows.push(lineOf(lines[n], n, kind, ends.has(n) ? foldOf(n) : null, covers));
    box.append(...rows.slice(from).map((r) => r.row));
    hide();
  };
  // A closed part shows its first line, and how it ends.
  const hide = () => {
    let until = -1;
    rows.forEach((r, n) => {
      r.row.hidden = n <= until;
      if (n > until && closed.has(n)) until = ends.get(n);
    });
  };
  const foldOf = (n) => {
    const b = make("button", "fold", ""), end = ends.get(n);
    b.tabIndex = rows.some((r) => r.fold) ? -1 : 0; // the Tab key goes on, and the arrows to the next one
    const says = () => {
      const is = closed.has(n);
      b.textContent = is ? "▸" : "▾";
      b.setAttribute("aria-expanded", String(!is));
      b.setAttribute("aria-label", "Lines " + (n + 1) + " to " + (end + 1));
      if (rows[n]) rows[n].rest.textContent = is ? " … " + lines[end].trim() : "";
    };
    says();
    b.onclick = () => {
      if (!closed.delete(n)) closed.add(n);
      says();
      hide();
    };
    b.onkeydown = (e) => {
      const way = { ArrowDown: 1, ArrowUp: -1 }[e.key];
      if (!way) return;
      e.preventDefault();
      const all = rows.filter((r) => r.fold && !r.row.hidden).map((r) => r.fold), next = all[all.indexOf(b) + way];
      if (!next) return;
      b.tabIndex = -1;
      next.tabIndex = 0;
      next.focus();
    };
    return b;
  };

  draw(firstLines);
  if (lines.length <= firstLines) return [box];
  const all = button("Show all " + lines.length.toLocaleString("en") + " lines", "", () => {
    draw(lines.length);
    all.hidden = true;
    box.focus();
  });
  return [box, all];
}

// folds finds the parts of JSON that have more than one line: the line where one begins → the line where it ends. Go wrote
// the lines, so a { or a [ at the end of a line always begins one.
function folds(lines) {
  const ends = new Map(), open = [];
  lines.forEach((line, n) => {
    if (/^\s*[}\]]/.test(line) && open.length) ends.set(open.pop(), n);
    if (/[{[]$/.test(line)) open.push(n);
  });
  for (const n of open) if (n < lines.length - 1) ends.set(n, lines.length - 1); // somebody cut the end
  return ends;
}

function lineOf(text, n, kind, fold, covers) {
  const rest = make("span", "q", "");
  const parts = kind === "JSON" ? colored(text) : kind === "Form" ? field(text) : [["", text]];
  const code = make("code", "", ...parts.flatMap(([look, says]) => {
    const inside = uncover(says, covers);
    return look ? [make("span", look, ...inside)] : inside;
  }), rest);
  // A long line goes on a bit further in than where it began.
  const indent = Math.min(text.length - text.trimStart().length, 40) + 2;
  code.style.paddingLeft = indent + "ch";
  code.style.textIndent = -indent + "ch";
  const number = make("span", "number", String(n + 1));
  number.setAttribute("aria-hidden", "true");
  return { row: make("div", "line", number, fold || make("span", "fold"), code), fold, rest };
}

// uncover puts in what stands for each "[hidden]" of a text, in their order.
function uncover(text, covers) {
  return text.split(covered).flatMap((part, n) => (n ? [covers(), part] : [part])).filter((c) => c !== "");
}

// colored finds the names, texts, numbers and words in a line of JSON, as [class, text]. The last text can be cut.
function colored(line) {
  const out = [];
  let at = 0;
  for (const m of line.matchAll(/("(?:[^"\\]|\\.)*"?)(\s*:)?|-?\d[\d.eE+-]*|\b(?:true|false|null)\b/g)) {
    if (m.index > at) out.push(["", line.slice(at, m.index)]);
    const look = m[1] === undefined ? (/^[tfn]/.test(m[0]) ? "word" : "digits") : m[2] !== undefined ? "key" : "string";
    out.push([look, m[1] === undefined ? m[0] : m[1]]);
    if (m[2]) out.push(["", m[2]]);
    at = m.index + m[0].length;
  }
  if (at < line.length) out.push(["", line.slice(at)]);
  return out;
}

function field(line) {
  const at = line.indexOf(" = ");
  return at < 0 ? [["", line]] : [["key", line.slice(0, at)], ["", line.slice(at)]];
}
