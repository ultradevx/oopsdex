// The tables of the pages, and their tabs. A row is {key, sign, name, cells, group}: the sign is one of the marks in
// page.js, and a row with a group is only a line between the others, like "Today". finds has words that only the search
// uses. tag is a short word in front of the name, and looks are the classes of the cells. Text from outside stays text.
"use strict";

const picks = {}; // the table → the key of the row that somebody chose
const words = {}; // the table → what somebody searches in it
const chosenRow = {}; // the table → the key of the row whose details are there

// table fills the table. shows draws the details of the row that is chosen, or of null. best is the key of the row that
// is chosen if somebody chose none. A table that is still doesn't move to the chosen row by itself.
function table(id, rows, { shows = () => {}, best = null, empty = "", still = false } = {}) {
  const word = (words[id] || "").toLowerCase();
  const seen = sorted(id, word ? rows.filter((r) => !r.group && [r.name, ...r.cells, r.finds || ""].join(" ").toLowerCase().includes(word)) : rows);
  const has = (key) => key !== null && key !== undefined && seen.some((r) => r.key === key);
  const now = has(picks[id]) ? picks[id] : has(best) ? best : null;
  // Another row came to its place by itself. Nobody has read it yet, so a click isn't an answer about it.
  if (chosenRow[id] && now !== chosenRow[id] && picks[id] !== now) calmUntil = performance.now() + calm;
  chosenRow[id] = now;
  const first = seen.find((r) => !r.group);
  part(id + "-rows", [seen, now], () => {
    const body = $(id + "-table").querySelector("tbody");
    const inside = body.contains(document.activeElement);
    body.replaceChildren(...seen.map((r) => (r.group ? make("tr", "group", wide(id, r.group)) : rowOf(id, r, r.key === now, now === null ? r === first : r.key === now))));
    if (inside) focusRow(id, still);
    else if (picks[id] === now && !still) showRow(id);
  });
  part(id + "-none", [!first, word ? "Nothing here fits your search." : empty], () => {
    $(id + "-empty").hidden = !!first;
    $(id + "-empty").replaceChildren(...(word ? ["Nothing here fits your search."] : [].concat(empty)));
  });
  $(id + "-table").onkeydown = (e) => arrows(id, seen.filter((r) => !r.group), e);
  shows(seen.find((r) => r.key === now) || null);
}

// heads changes the titles of the columns. A table without a title for a column doesn't show it.
function heads(id, names) {
  part(id + "-heads", names, () => {
    [...$(id + "-table").querySelectorAll("th")].forEach((th, n) => headOf(id, th, n, names[n] || ""));
    $(id + "-table").className = "wide" + names.length;
  });
}

// ---- The order of a table ----

// These tables have no groups and no times, so somebody can sort them. The first order is always the one of the page,
// because what somebody should look at is at the top there.
const sortable = ["starts", "net", "firewall", "code"];
const order = {}; // the table → {column, down}
const compare = new Intl.Collator("en", { numeric: true, sensitivity: "base" }).compare;

function headOf(id, th, n, name) {
  if (!sortable.includes(id) || !name) return (th.textContent = name);
  const b = make("button", "", name, make("span", "")); // the arrow is for the eyes. A screen reader gets aria-sort
  b.querySelector("span").setAttribute("aria-hidden", "true");
  b.onclick = () => {
    const now = order[id];
    if (!now || now.column !== n) order[id] = { column: n, down: false };
    else if (!now.down) now.down = true;
    else delete order[id];
    drawOrder(id);
    redraw(id);
    if (id === "code") allProblems(); // the page has only the first ones until somebody wants more
  };
  th.replaceChildren(b);
  drawOrder(id);
}

function drawOrder(id) {
  const now = order[id];
  [...$(id + "-table").querySelectorAll("th")].forEach((th, n) => {
    const arrow = th.querySelector("span");
    if (!arrow) return;
    const on = now && now.column === n;
    arrow.textContent = on ? (now.down ? " ↓" : " ↑") : "";
    if (on) th.setAttribute("aria-sort", now.down ? "descending" : "ascending");
    else th.removeAttribute("aria-sort");
  });
}

function sorted(id, rows) {
  const now = order[id];
  if (!now) return rows;
  const value = (r) => (now.column ? r.cells[now.column - 1] || "" : r.name).replace(/(\d),(?=\d{3})/g, "$1");
  return [...rows].sort((a, b) => {
    const one = value(a), other = value(b);
    if (!one || !other) return !one - !other; // an empty one is always at the end
    return now.down ? compare(other, one) : compare(one, other);
  });
}

for (const id of sortable) [...$(id + "-table").querySelectorAll("th")].forEach((th, n) => headOf(id, th, n, th.textContent));

function wide(id, text) {
  const cell = make("td", "", text);
  cell.setAttribute("colspan", String($(id + "-table").querySelectorAll("th").length));
  return cell;
}

function rowOf(id, r, on, reach) {
  const sign = r.sign ? make("span", "sign", mark(r.sign), make("span", "only-heard", signs[r.sign] + ": ")) : null;
  const row = make("tr", on ? "on" : "", make("td", "", make("div", "name", sign, r.tag ? make("span", "tag", r.tag) : null, named(r.name))), ...r.cells.map((text, n) => {
    const cell = make("td", (r.looks && r.looks[n]) || "", text);
    cell.title = text;
    return cell;
  }));
  row.setAttribute("aria-selected", String(on));
  row.tabIndex = reach ? 0 : -1; // the Tab key goes on to the details, and the arrows to the next row
  row.onclick = () => pick(id, r.key, true);
  return row;
}

const signs = { ok: "Fine", bad: "Look at it", ask: "Nobody knows", slow: "Slow", now: "Running", wait: "Nothing to do", info: "New" };

function focusRow(id, still) {
  const rows = $(id + "-table").querySelectorAll("tr");
  const row = [...rows].find((r) => r.tabIndex === 0) || null;
  if (row) {
    row.focus({ preventScroll: true });
    if (!still) row.scrollIntoView({ block: "nearest" });
  }
}

// showRow moves the table to the row that somebody chose, for example when it has another place now.
function showRow(id) {
  const row = $(id + "-table").querySelector("tbody").querySelector("tr.on"), frame = $(id + "-table").parentElement;
  if (!row || !frame.clientHeight) return;
  const head = $(id + "-table").querySelector("thead").offsetHeight, top = row.offsetTop - head, end = row.offsetTop + row.offsetHeight - frame.clientHeight;
  if (frame.scrollTop > top) frame.scrollTop = top;
  else if (frame.scrollTop < end) frame.scrollTop = end;
}

// redraw doesn't ask Go again: only what somebody chose or searches is new.
function redraw(id) {
  ({ scan: drawScan, history: drawHistory, quarantine: drawQuarantine, code: drawCode, malware: drawFound, errors: drawErrors, packages: drawPackages, requests: drawRequests }[id] || drawPage)();
}

function pick(id, key, focus) {
  picks[id] = key;
  redraw(id);
  if (focus) focusRow(id);
}

function arrows(id, rows, e) {
  if (e.ctrlKey || e.altKey || e.metaKey || !rows.length) return;
  const at = rows.findIndex((r) => r.key === chosenRow[id]);
  const to = { ArrowDown: at + 1, ArrowUp: Math.max(at - 1, 0), Home: 0, End: rows.length - 1, PageDown: at + 10, PageUp: Math.max(at - 10, 0) }[e.key];
  if (to === undefined) return;
  e.preventDefault();
  pick(id, rows[Math.min(to, rows.length - 1)].key, true);
}

// details fills the part under a table. Without children, it isn't there.
function details(id, data, draws) {
  part(id + "-details", data, () => {
    const children = data ? draws() : [];
    $(id + "-details").hidden = !children.length;
    fill($(id + "-details"), children);
    $(id + "-details").scrollTop = 0;
  });
}

const detailTitle = (sign, title, ...more) => make("h2", "", sign ? mark(sign) : null, make("span", "", title), ...more);

// facts are lines like "Place  /home/sara".
function facts(rows) {
  return make("dl", "", ...rows.filter((r) => r[1]).flatMap(([name, says]) => [make("dt", "", name), make("dd", "", says)]));
}

// searches lets a field search in a table.
function searches(id) {
  $(id + "-find").oninput = (e) => {
    words[id] = e.target.value.trim();
    if (view) redraw(id);
  };
}
for (const id of ["scan", "starts", "net", "history", "code", "users", "firewall", "ports", "packages"]) searches(id);

// ---- The tabs of a page ----

const tabNow = { scan: "computer", starts: "programs", net: "list", history: "happened", settings: "general", firewall: "allowed" };

// setTab is for a page that opens after that, and openTab for the one that somebody sees.
function setTab(on, name) {
  if (tabNow[on] !== name) {
    delete picks[on], delete chosenRow[on];
    if (order[on]) delete order[on], drawOrder(on); // the other tab has other columns
  }
  tabNow[on] = name;
  drawTabs(on);
}

function openTab(on, name) {
  done = null;
  setTab(on, name);
  drawPage();
}

function drawTabs(on) {
  for (const b of $(on + "-tabs").querySelectorAll("button")) {
    const now = b.id === "tab-" + tabNow[on];
    b.setAttribute("aria-selected", String(now));
    b.tabIndex = now ? 0 : -1;
  }
}

for (const on of Object.keys(tabNow)) {
  const all = [...$(on + "-tabs").querySelectorAll("button")];
  for (const b of all) b.onclick = () => openTab(on, b.id.slice(4));
  $(on + "-tabs").onkeydown = (e) => {
    const at = all.findIndex((b) => b.id === "tab-" + tabNow[on]);
    const to = { ArrowRight: at + 1, ArrowLeft: at - 1, Home: 0, End: all.length - 1 }[e.key];
    if (to === undefined || e.ctrlKey || e.altKey || e.metaKey) return;
    e.preventDefault();
    const next = all[(to + all.length) % all.length];
    openTab(on, next.id.slice(4));
    next.focus();
  };
  drawTabs(on);
}

// count is the red number in the menu or on a tab.
function count(id, n) {
  part("count-" + id, n, () => {
    $("count-" + id).hidden = !n;
    $("count-" + id).querySelector("span").textContent = n;
  });
}
