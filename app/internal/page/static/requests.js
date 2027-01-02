// The page Requests: somebody chooses their web app, and sees each request to it with its body and its headers. Go has the
// recorder and the list, see internal/web. The page only knows the numbers of the requests.
"use strict";

let web = null, webAsked = 0, webTimer = 0;
let only = "all"; // which requests are in the table
let listed = []; // the requests in the table. New ones wait while somebody uses it
let overList = false; // the mouse is over the table
let one = null, oneAsked = 0; // all of the chosen request
const sideTab = { sent: "body", came: "body" };

pages.requests = async () => {
  const mine = ++webAsked;
  clearTimeout(webTimer);
  let v;
  try {
    v = await (await fetch("/api/requests?" + new URLSearchParams({ find: words.requests || "" }))).json();
  } catch {
    return; // the program is ending
  }
  if (mine !== webAsked) return;
  if (!web || web.state !== v.state || web.address !== v.address) forgetList();
  web = v;
  drawRequests();
  if (page === "requests" && !document.hidden) webTimer = setTimeout(pages.requests, v.state === "live" ? 700 : 4000);
};

function forgetList() {
  coverValues();
  listed = [];
  one = null;
  only = "all";
  delete picks.requests;
  delete words.requests;
  $("requests-find").value = "";
}

function drawRequests() {
  if (!web) return;
  const live = web.state === "live";
  $("requests-start").hidden = live;
  $("requests-live").hidden = !live;
  if (live) drawLive(web);
  else drawApps(web);
}

// ---- Which app? ----

function drawApps(v) {
  $("requests-none").hidden = v.apps.length > 0;
  $("requests-hidden").hidden = !v.hidden;
  $("requests-hidden").textContent = v.hidden;
  part("requests-apps", v.apps, () => fill($("requests-apps"), v.apps.map((a) => {
    const b = button("", "", () => listen(a.port));
    b.append(make("span", "", make("b", "", a.name), make("span", "q", a.about)), make("code", "", String(a.port)));
    b.setAttribute("aria-label", a.name + ", " + a.about + ", port " + a.port);
    return b;
  })));
}

async function listen(port) {
  await ask("requests/start?port=" + encodeURIComponent(port));
  if (failed) return;
  await pages.requests();
  heading().focus({ preventScroll: true });
}

// ---- The list ----

const picksRow = { all: () => true, failed: (r) => r.failed, slow: (r) => r.slow };
const signOf = (r) => (r.failed ? "bad" : !r.done ? "now" : r.slow ? "slow" : "ok");

// stays says whether somebody uses the table right now. Then nothing may move in it.
function stays() {
  const frame = $("requests-frame");
  return overList || frame.scrollTop > 0 || (document.hasFocus() && frame.contains(document.activeElement));
}

function drawLive(v, letIn = false) {
  const before = new Set(listed.map((r) => r.id)), fresh = v.rows.filter((r) => !before.has(r.id)).length;
  const waits = !letIn && listed.length && fresh && stays() ? fresh : 0;
  const now = new Map(v.rows.map((r) => [r.id, r]));
  listed = waits ? listed.map((r) => now.get(r.id) || r) : v.rows;

  part("requests-name", v.name, () => ($("requests-name").textContent = "Listening to " + v.name));
  part("requests-address", v.address, () => ($("requests-address").textContent = v.address));
  $("requests-open").className = v.rows.length ? "" : "main";
  for (const name of ["all", "failed", "slow"]) {
    const b = $("only-" + name), n = v.rows.filter(picksRow[name]).length;
    b.setAttribute("aria-pressed", String(only === name));
    part("only-" + name, n, () => (b.textContent = upper(name) + " " + n));
  }
  $("requests-new").hidden = !waits;
  part("requests-new", waits, () => ($("requests-new").textContent = waits === 1 ? "1 new request" : waits + " new requests"));

  const rows = listed.filter(picksRow[only]).map((r) => ({
    key: "request " + r.id, sign: signOf(r), tag: r.method, name: r.url, cells: [(r.status ? r.status + " " : "") + r.means, r.took, r.time],
    looks: [r.failed ? "red" : "", r.slow ? "amber" : ""], finds: r.method + (r.found ? " " + words.requests : ""), id: r.id,
  }));
  const empty = v.rows.length ? (only === "failed" ? "No request failed." : "No request took 1 second or longer.") : "Nothing yet. Open your app at " + v.address + ", and each request appears here.";
  table("requests", rows, { empty, still: true, shows: (r) => showOne(r && r.id) });
  const foot = (v.rows.length && !picks.requests ? "Click on a request to see all of it. " : "") + (v.rows.length >= v.most ? "These are the newest " + v.most + ". " : "") + (v.leftOut ? many(v.leftOut, "script") + ", styles and images are left out. They only appear if they fail." : "");
  part("requests-foot", foot, () => {
    $("requests-foot").hidden = !foot;
    $("requests-foot").textContent = foot;
  });
}

// ---- One request ----

// showOne asks for all of a request when somebody chooses it, and again until it is complete.
function showOne(id) {
  if (!one || one.id !== id) coverValues();
  if (!id) {
    one = null;
    oneAsked++;
    return details("requests", null);
  }
  if (!one || one.id !== id || !one.done) askOne(id);
  drawOne();
}

async function askOne(id) {
  const mine = ++oneAsked;
  let v;
  try {
    const r = await fetch("/api/requests/one?id=" + id);
    v = await r.json();
    if (!r.ok) v = { id, done: true, gone: v.says };
  } catch {
    return; // the program is ending
  }
  if (mine !== oneAsked) return;
  one = v;
  drawOne();
}

function drawOne() {
  details("requests", one && [one.id, one.done, one.status], () => (one.gone ? [make("p", "", one.gone)] : oneDetails(one)));
}

// Later, what the log of the app says during this request can come between the two sides and the buttons.
function oneDetails(r) {
  const about = [(r.status ? r.status + " " : "") + r.means, r.took, r.time].filter(Boolean).join(" · ");
  const known = r.known ? make("p", "", "The handbook knows this error: ", make("b", "whole", r.known)) : null;
  const why = r.title ? make("div", "why", make("div", "", make("b", "whole", r.title), make("p", "", r.text), known), r.known ? button("Explain the error", "", () => explainOne(r.id)) : null) : null;
  const gaps = make("p", "q", "");
  gaps.setAttribute("role", "status");
  const again = copier("Copy as curl", async () => {
    await ask("requests/curl?id=" + r.id);
    if (!failed) gaps.textContent = r.gaps || "This command sends the same request to your app again. Paste it into a terminal.";
  });
  return [
    make("h2", "", mark(signOf(r)), make("span", "tag", r.method), make("span", "", r.url), make("span", "q", about)),
    why, make("div", "sides", sideOf(r, "sent", "Sent", "what was sent"), sideOf(r, "came", "Came back", "what came back")),
    r.done ? make("div", "acts", again, gaps) : "",
  ].filter((e) => e !== null);
}

// sideOf is what one side sent: its body, or its headers.
function sideOf(r, which, title, about) {
  const m = r[which], side = make("div", "side");
  const draw = () => {
    const headers = sideTab[which] === "headers";
    const tabs = [["body", "Body"], ["headers", "Headers (" + m.headers.length + ")"]].map(([name, says]) => {
      const b = make("button", "", says), on = sideTab[which] === name;
      b.setAttribute("role", "tab");
      b.setAttribute("aria-selected", String(on));
      b.tabIndex = on ? 0 : -1;
      b.onclick = () => {
        sideTab[which] = name;
        draw();
      };
      b.onkeydown = (e) => {
        if (e.key !== "ArrowRight" && e.key !== "ArrowLeft") return;
        e.preventDefault();
        sideTab[which] = name === "body" ? "headers" : "body";
        draw();
        side.querySelectorAll("button").find((t) => t.getAttribute("aria-selected") === "true").focus();
      };
      return b;
    });
    const list = make("div", "tabs", ...tabs);
    list.setAttribute("role", "tablist");
    list.setAttribute("aria-label", title);
    const has = headers ? m.headers.length > 0 : m.body !== "";
    const copy = has ? copier("Copy", () => ask("requests/copy?id=" + r.id + "&part=" + which + (headers ? "-headers" : "")), make("button", "small", "Copy")) : "";
    if (has) copy.setAttribute("aria-label", "Copy " + (headers ? "the headers" : "the body") + " of " + about);
    const shown = headers
      ? [m.headers.length ? headersOf(r.id, m) : make("p", "q", r.done ? "There are none." : "They aren't complete yet.")]
      : [...(m.body ? bodyOf(m.body, m.kind, "The body of " + about, coversOf(r.id, m, -1)) : []), ...(m.note ? [make("p", "q", m.note)] : [])];
    if (headers ? m.headers.some((h, n) => unsure(m, n, h.value)) : unsure(m, -1, m.body)) shown.push(make("p", "q", "Oopsdex can't show a " + covered + " without a frame: it isn't certain which value was there."));
    fill(side, [make("div", "head", make("h3", "", title), list, make("span", "q", headers ? "" : [m.kind, m.size].filter(Boolean).join(" · ")), copy), ...shown]);
  };
  draw();
  return side;
}

function headersOf(id, m) {
  const list = make("dl", "payload", ...m.headers.map((h, n) => make("div", "", make("dt", "", h.name), make("dd", "", ...uncover(h.value, coversOf(id, m, n))))));
  list.tabIndex = 0;
  return list;
}

async function explainOne(id) {
  await ask("requests/explain?id=" + id);
  if (failed) return;
  delete picks.errors;
  go("errors");
}

// ---- The hidden values ----

// Only a click brings a hidden value into the page, and only this one. It goes away with another click, after half a minute,
// and when somebody looks at something else. So nobody shows one by mistake when they share their screen.
const shownFor = 30000;
const shownValues = new Set(); // what covers each of them again

function coverValues() {
  for (const cover of [...shownValues]) cover();
}

// unsure says whether a "[hidden]" has no button.
const unsure = (m, header, text) => text.split(covered).length - 1 > m.secrets.filter((s) => s.header === header).length;

// coversOf gives what stands for each "[hidden]" in the body (-1) or in a header, in their order.
function coversOf(id, m, header) {
  const secrets = new Map(m.secrets.filter((s) => s.header === header).map((s) => [s.nth, s]));
  let n = 0;
  return () => {
    const s = secrets.get(n++);
    if (s) return valueOf(id, s);
    const stays = make("span", "stays", covered);
    stays.title = "Oopsdex can't show this one, because it isn't certain where it comes from.";
    return stays;
  };
}

function valueOf(id, s) {
  const b = make("button", "value", covered), name = s.name || "this field";
  let timer = 0;
  const cover = () => {
    clearTimeout(timer);
    shownValues.delete(cover);
    b.textContent = covered;
    b.className = "value";
    b.setAttribute("aria-label", "Show the value of " + name);
    b.title = "Show the value of " + name;
  };
  cover();
  let asks = false;
  b.onclick = async () => {
    if (shownValues.has(cover)) return cover();
    if (asks) return; // the second half of a double click
    asks = true;
    const v = await sendText("requests/value?id=" + id + "&n=" + s.n, "");
    asks = false;
    if (!v || !one || one.id !== id || page !== "requests" || document.hidden) return;
    b.textContent = v.value;
    b.className = "value shown";
    b.setAttribute("aria-label", "The value of " + name + " is " + v.value + ". Hide it again");
    b.title = "Hide it again";
    shownValues.add(cover);
    timer = setTimeout(cover, shownFor);
  };
  b.oncontextmenu = (e) => {
    e.preventDefault();
    if (!shownValues.has(cover)) b.onclick();
  };
  return b;
}

addEventListener("blur", coverValues); // another window is in front
document.addEventListener("visibilitychange", coverValues);

// ---- The buttons ----

for (const name of ["all", "failed", "slow"]) $("only-" + name).onclick = () => {
  only = name;
  drawRequests();
};
$("requests-listen").onclick = () => listen($("requests-port").value.trim());
$("requests-port").onkeydown = (e) => {
  if (e.key === "Enter") listen($("requests-port").value.trim());
};
$("requests-open").onclick = () => ask("requests/open");
copier("Copy", () => ask("requests/address"), $("requests-copy"));
$("requests-stop").onclick = async () => {
  coverValues();
  await ask("requests/stop");
  await pages.requests();
  heading().focus({ preventScroll: true });
};
$("requests-new").onclick = () => {
  $("requests-frame").scrollTop = 0;
  drawLive(web, true);
};
$("requests-find").oninput = (e) => {
  words.requests = e.target.value.trim();
  drawRequests();
  pages.requests(); // only Go knows what is in the bodies
};
$("requests-frame").onmouseenter = () => (overList = true);
$("requests-frame").onmouseleave = () => {
  overList = false;
  drawRequests();
};
