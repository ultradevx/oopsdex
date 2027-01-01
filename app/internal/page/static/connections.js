// The page Connections: which program talks to whom, as a table and as a map.
"use strict";

let open = new Set(); // the programs that show all their addresses on the map

pages.net = () => {
  const v = view, map = tabNow.net === "map";
  $("net-list").hidden = map;
  $("net-map").hidden = !map;
  count("hosts", v.hosts.filter((h) => h.id).length);
  if (map) return askNames(v), drawMap();
  if (tabNow.net === "ports") return portRows(looksAt("ports"));
  if (tabNow.net === "network") return networkRows(looksAt("network"));
  const onHosts = tabNow.net === "hosts";
  heads("net", onHosts ? ["Name", "Leads to", "Line", "Status"] : ["Program", "Talks to", "Status", "How many"]);
  if (onHosts) return hostRows(v);
  askNames(v);
  part("net-lead", ["list", v.hidden, v.stopped, v.until], () => ($("net-lead").textContent = v.stopped ? "Paused until " + v.until + "." : v.hidden || "Who your computer talks to right now."));
  answer("net");
  const online = v.programs.map((p) => {
    const some = [...new Set(p.addresses.map((a) => a.address))];
    return {
      key: p.item ? "item " + p.item : "program " + p.name + p.file, sign: p.item ? "bad" : "", name: p.name, program: p,
      finds: p.addresses.flatMap((a) => [a.address, ...namesOf(a.address)]).join(" "),
      cells: [some.length > 2 ? withName(some[0]) + " and " + (some.length - 1) + " more" : some.map(withName).join(", "), p.item ? upper(p.short) : "No warning sign", String(p.addresses.reduce((n, a) => n + a.times, 0))],
    };
  });
  // A program that somebody should look at stays in the list, also when it isn't online any more.
  const gone = v.items.filter((i) => !isStart(i) && !v.programs.some((p) => p.item === i.id));
  const rows = [...gone.map((i) => ({ key: "item " + i.id, sign: "bad", name: i.name, cells: ["Not online now", upper(i.short), "0"] })), ...online];
  const item = v.items.find((i) => !isStart(i));
  table("net", rows, {
    best: item ? "item " + item.id : null,
    empty: [v.noProgram || v.hidden, ...(v.stopped ? [" ", button("Watch again", "link", () => ask("start"))] : [])],
    shows: (r) => details("net", r && [r, r.program, v.items, names], () => netDetails(r)),
  });
};

function netDetails(r) {
  const p = r.program, item = r.key.startsWith("item ") ? view.items.find((i) => "item " + i.id === r.key) : null;
  const where = p ? [make("h3", "", "Talks to"), make("ul", "addresses", ...p.addresses.map((a) => make("li", "", make("code", "", a.address), make("span", "q", [namesOf(a.address).join(" or "), notesOf(a)].filter(Boolean).join(", ")))))] : [];
  if (item) return [...itemDetails(item), ...(p ? fireButton(p) : []), ...where];
  return [detailTitle("", p.name), facts([["Place", p.file || p.folder]]), ...fireButton(p), ...where];
}

// hostRows are the strange lines of the hosts file. All others are normal, like the ones of an ad blocker.
function hostRows(v) {
  const old = v.hostsClosed && v.hosts.length ? " Oopsdex can't read it right now, so this is from before." : "";
  part("net-lead", ["hosts", old], () => ($("net-lead").textContent = "This file decides where a name leads, before your computer asks a server. Here you see only lines that are strange." + old));
  answer("net");
  const rows = v.hosts.map((h, n) => ({ key: h.id ? "host " + h.id : "known host " + n, sign: h.id ? "bad" : "", name: h.name, cells: [h.text.split(" ")[0], String(h.line), h.id ? "Look at it" : "You know it"], host: h }));
  rows.sort((a, b) => (a.host.id ? 0 : 1) - (b.host.id ? 0 : 1));
  table("net", rows, {
    best: rows.length && rows[0].host.id ? rows[0].key : null, empty: !v.lookedAt ? "Oopsdex is looking." : v.hostsClosed ? "Oopsdex couldn't read the hosts file, so nobody knows." : "Oopsdex found no strange line in the hosts file.",
    shows: (r) => details("net", r && r.host, () => [
      detailTitle(r.host.id ? "bad" : "", r.host.name), make("p", "", r.host.why),
      r.host.id ? make("div", "acts", button("I know this line", "main", () => ask("host?id=" + r.host.id))) : null,
      make("h3", "", "What to do"), make("p", "", r.host.do),
      make("p", "q", "Line " + r.host.line + " of " + r.host.file), make("code", "box", r.host.text),
    ]),
  });
}

// ---- The programs that wait for a connection ----

// The tabs Open ports and Proxy and DNS only look at the computer while somebody has them open. Nothing there changes
// often, so they do it again only after some seconds.
const looks = { ports: { empty: { ports: [] } }, network: { empty: { settings: [] } } };
const looksPause = 5000;

// looksAt gives what a tab knows, or null before its first look.
function looksAt(tab) {
  const l = looks[tab];
  if (!l.busy && (!l.got || performance.now() - l.at > looksPause)) askAgain(tab, l);
  return l.got || null;
}

async function askAgain(tab, l) {
  l.busy = true;
  let now = null;
  try {
    const r = await fetch("/api/" + tab);
    if (r.ok) now = await r.json();
  } catch {} // the program is ending
  l.busy = false;
  l.at = performance.now();
  l.got = now || l.got || { ...l.empty, hidden: "Oopsdex couldn't look at this right now." };
  if (page === "net" && tabNow.net === tab) drawPage();
}

function portRows(ports) {
  heads("net", ["Program", "Normally for", "Who can reach it", "Port"]);
  const lead = (ports && ports.said ? ports.said + " " : "") + "These programs wait until somebody connects to them. Oopsdex can't see whether your firewall lets others in." + (ports && ports.hidden ? " " + ports.hidden : "");
  part("net-lead", ["ports", lead], () => ($("net-lead").textContent = lead));
  answer("net");
  const rows = (ports ? ports.ports : []).map((p) => ({
    key: "port " + p.port + p.name + p.file + p.pid, sign: p.risk ? "ask" : "", name: p.name || "Another program", port: p, finds: p.file,
    cells: [p.service ? upper(p.service) : "", p.open ? "Your network too" : "Only this computer", String(p.port)],
  }));
  table("net", rows, {
    best: rows.length && rows[0].port.risk ? rows[0].key : null, empty: !ports ? "Oopsdex is looking." : ports.hidden || "No program waits for a connection.",
    shows: (r) => details("net", r && [r.port, stopping], () => portDetails(r.port)),
  });
}

function portDetails(p) {
  const known = p.name ? [] : [make("p", "", "It belongs to another user or to the system. Only an administrator can see which program it is.")];
  const risk = p.risk ? [
    make("p", "", "This is the usual port of " + p.service + ". " + p.risk + " So normally, only your own computer should reach it."),
    make("h3", "", "What to do"),
    make("p", "", "If you use it only on this computer, let it wait at the address ", make("code", "", "127.0.0.1"), ". You find this in its settings. With Docker, write the address in front of the port, like ", make("code", "", "127.0.0.1:" + p.port + ":" + p.port), ". Then start it again."),
  ] : [];
  const buttons = [...stopButtons(p), ...fireButton(p).map((b) => b.firstElementChild)];
  return [
    detailTitle(p.risk ? "ask" : "", (p.name || "Another program") + ", port " + p.port), ...known, ...risk, ...(buttons.length ? [acts(...buttons)] : []), ...stopAdvice(p),
    facts([["Place", p.file], ["Number (PID)", p.pid ? String(p.pid) : ""], ["Waits at", p.at], ["Who can reach it", p.open ? "This computer, and others in your network if your firewall allows it" : "Only programs on this computer"], ["Normally for", p.service && !p.risk ? upper(p.service) : ""]]),
  ];
}

let stopping = 0; // the number of the program that ends right now

function stopButtons(p) {
  if (!p.stop) return [];
  if (stopping === p.stop) return [make("span", "q", "Stopping " + p.name + "…")];
  return [button(p.stuck ? "Stop it by force" : "Stop this program", "", () => askStop(p))];
}

// askStop says everything that ends, before anything happens.
function askStop(p) {
  const text = p.stuck
    ? "It got the question to end, and is still running. By force, it can't save anything any more, and a file that it writes right now can be damaged."
    : "The program ends, and not only this port. What you didn't save in it is lost, and everybody who uses it right now loses the connection.";
  const data = p.data ? " This is the usual port of " + p.service + ". For a database, its own command to stop it is better, because it saves everything first." : "";
  sure((p.stuck ? "Stop " + p.name + " by force?" : "Stop " + p.name + "?"), text + data, p.stuck ? "Stop it by force" : "Stop " + p.name, () => stopNow(p), [
    ["Program", p.file], ["Number (PID)", String(p.pid)], [p.also.length ? "Closes the ports" : "Closes the port", [p.port, ...p.also].join(", ")],
  ]);
}

async function stopNow(p) {
  stopping = p.stop;
  drawPage();
  await ask("ports/stop?sure=true&force=" + p.stuck + "&id=" + p.stop);
  stopping = 0;
  await askAgain("ports", looks.ports);
  if (!failed) $("heard-all").textContent = looks.ports.got.said || "";
}

// stopAdvice is for the programs that only hold a port for another one. To stop them would end much more.
function stopAdvice(p) {
  if (p.stops === "docker") return [make("p", "", "Docker holds this port for a container. To free it, stop the container. In PowerShell or a terminal, this does it:"), make("code", "box", "docker stop $(docker ps -q --filter publish=" + p.port + ")")];
  if (p.stops === "wsl") return [make("p", "", "Windows holds this port for a program in WSL. Stop the program there.")];
  return [];
}

// ---- The proxy and the DNS servers ----

const kinds = { proxy: "Proxy", script: "Proxy script", auto: "Proxy", dns: "DNS server" };
const aboutKind = {
  proxy: "Your web traffic goes through this proxy first. Companies, some VPNs and tools for developers use one. Malware can use one too, to see or change the websites that you open.",
  script: "This file decides which of your web traffic goes through a proxy. Companies use one. Malware can use one too, to see or change the websites that you open.",
  auto: "Your computer asks the network whether there is a proxy, and takes what it answers. On many computers this is on, and companies need it. In a network that you don't trust, somebody can answer with a wrong one. Then you can turn it off in the settings of your system.",
  dns: "It tells your computer which address a name like github.com has. Most people have the one of their router or of their provider. With a wrong one, a name can lead to a wrong page.",
};

function networkRows(network) {
  heads("net", ["What", "Used by", "Address", "Set by"]);
  const lead = "These settings decide where the internet leads. Oopsdex only shows them, because an address doesn't say whether it is a good one." + (network && network.hidden ? " " + network.hidden : "");
  part("net-lead", ["network", lead], () => ($("net-lead").textContent = lead));
  answer("net");
  const rows = (network ? network.settings : []).map((s, n) => ({
    key: "network " + n + s.kind + s.address + s.for, sign: s.strange ? "bad" : s.kind === "dns" && s.here ? "ask" : "", name: kinds[s.kind] || s.kind, setting: s, finds: s.maker + s.file,
    cells: [s.for || "Everything", s.kind === "auto" ? "Found automatically" : s.address, s.hand ? "By hand" : view.control.has ? "Your network" : "Not known"],
  }));
  if (network && network.noProxy) rows.unshift({ key: "no proxy", sign: "", name: "Proxy", cells: ["", "Oopsdex found none", ""] });
  const strange = rows.find((r) => r.sign);
  table("net", rows, {
    best: strange ? strange.key : null, empty: !network ? "Oopsdex is looking." : network.hidden || "Oopsdex found no such setting.",
    shows: (r) => details("net", r && r.setting, () => networkDetails(r.setting)),
  });
}

function networkDetails(s) {
  const local = s.kind === "dns" && s.here ? [make("p", "", "This one is a program on this computer" + (s.program ? ": " + s.program : ", and Oopsdex can't see which one") + ". An ad blocker, a VPN or a tool for developers does that, and sometimes malware. Do you know why?")]
    : s.program ? [make("p", s.strange ? "red" : "", "This proxy is the program " + s.program + " on this computer." + (s.strange ? " It is in a folder for downloads or temporary files. Installed programs are normally not there, but malware often is." : ""))] : [];
  return [
    detailTitle(s.strange ? "bad" : s.kind === "dns" && s.here ? "ask" : "", kinds[s.kind] + " " + (s.address || "that is found automatically")), make("p", "", aboutKind[s.kind]), ...local,
    facts([["Made by", s.maker], ["Where", s.near ? (s.kind === "dns" ? "In your own network, mostly your router" : "In your own network") : s.here ? "On this computer" : ""], ["Place", s.file], ["Set by", s.hand ? "Somebody or a program on this computer" : ""]]),
    make("h3", "", "If you don't know it"),
    make("p", "", "Ask the people who look after this computer. If nobody set it, take it out in the settings of your system, under the network, and scan the computer. Oopsdex never changes this setting."),
  ];
}

// Only Windows has the page Firewall.
const fireButton = (p) => (view.control.has && p.file ? [make("div", "acts", button("Show it in the firewall", "", () => inFirewall(p.file, p.name)))] : []);

const notesOf = (a) => [a.port === 443 ? "" : "port " + a.port, a.near ? "in your network" : "", a.times > 1 ? a.times + " times" : ""].filter(Boolean).join(", ");

// ---- The names of the addresses ----

// Names say which websites somebody visited. So only this page asks for them, while it is open, and only if there is a new address.
let names = {}, namesFor = "", naming = false;

async function askNames(v) {
  const want = [...new Set(v.programs.flatMap((p) => p.addresses.map((a) => a.address)))].sort().join(" ");
  if (naming || want === namesFor) return;
  naming = true;
  let got = {};
  try {
    const r = await fetch("/api/names");
    if (r.ok) got = (await r.json()).names;
  } catch {} // then the page shows only the addresses
  naming = false;
  namesFor = want;
  const same = JSON.stringify(got) === JSON.stringify(names);
  names = got;
  if (page !== "net") return;
  if (same) askNames(view); // there can be a new address since then
  else drawPage();
}

const namesOf = (address) => names[address] || [];
// The table has no place for both. The address is in the details. If there are more names, nobody knows which one the
// program asked for.
const withName = (address) => (namesOf(address).length ? namesOf(address)[0] + (namesOf(address).length > 1 ? " or another name" : "") : address);
const upper = (text) => text.slice(0, 1).toUpperCase() + text.slice(1);

// ---- The map ----

const mostAddresses = 5;
const rowHeight = 38; // of one address
const least = 74; // for a program with its folder

function drawMap() {
  const v = view;
  part("map", [names, v.programs, v.noProgram, v.hidden, v.stopped, [...open], $("map").clientWidth], () => {
    if (v.programs.length) {
      fill($("map"), map(v.programs, $("map").clientWidth));
      return;
    }
    const none = make("div", "net-empty", v.noProgram || v.hidden);
    if (v.stopped) none.append(button("Watch again", "", () => ask("start")));
    $("map").style.height = "";
    fill($("map"), [none]);
  });
  // Without a program, the sentence is above already.
  part("unseen", [v.unseen, v.hidden, !v.programs.length && !v.noProgram], () => {
    const says = v.hidden && (v.programs.length || v.noProgram) ? make("p", "", v.hidden) : null;
    again($("unseen"), v.unseen.length ? [more("Show the details (" + v.unseen.length + ")", codes(v.unseen))] : []);
    if (says) $("unseen").prepend(says);
  });
}

// map draws a line from each program to each of its addresses. Each program is next to its own ones.
function map(programs, width) {
  const narrow = width < 640; // then the names need the place more than the lines
  const from = Math.round(width * (narrow ? 0.37 : 0.257)), to = Math.round(width * (narrow ? 0.5 : 0.608));
  const svg = shape("svg", { "aria-hidden": "true" });
  const labels = [];
  let top = 0;
  for (const p of programs) {
    const key = p.name + p.file;
    const long = p.addresses.length > mostAddresses;
    const rows = !long || open.has(key) ? [...p.addresses] : p.addresses.slice(0, mostAddresses - 1);
    const rest = p.addresses.length - rows.length;
    if (long) rows.push(null); // the button
    const height = Math.max(least, rows.length * rowHeight + 20);
    const at = (n) => top + height / 2 + (n - (rows.length - 1) / 2) * rowHeight;
    // In the middle of its addresses. In a very long list, nobody would see it there.
    const y = rows.length <= mostAddresses ? top + height / 2 : at(2);

    const group = shape("g", {}, p.item ? "look" : "");
    const label = make("div", "program" + (p.item ? " look" : ""), named(p.name, p.file), make("span", "", p.item ? p.short : end(p.folder)));
    label.title = p.file || p.name;
    put(label, y, 14, from - 18 - 14);
    labels.push(label);
    rows.forEach((a, n) => {
      const half = (to - from) / 2;
      group.append(shape("path", { d: `M${from + 5} ${y} C${from + half * 0.9} ${y}, ${from + half * 1.15} ${at(n)}, ${to - 5} ${at(n)}` }));
      group.append(shape("circle", { cx: to, cy: at(n), r: 5 }, "ring"));
      const address = make("div", "address" + (p.item ? " look" : ""));
      if (a) {
        const name = namesOf(a.address)[0];
        const notes = [name && a.address, notesOf(a)].filter(Boolean).join(", ");
        address.append(name || a.address, ...(notes ? [make("span", "", "  " + notes)] : []));
        address.title = [a.address, namesOf(a.address).join(" or "), notesOf(a)].filter(Boolean).join(", ");
      } else {
        address.append(button(!rest ? "Show less" : rest === 1 ? "1 more address" : rest + " more addresses", "link", () => {
          const scroll = document.querySelector("#net-map .scroll"), at = scroll.scrollTop;
          const less = open.delete(key);
          if (!less) open.add(key);
          drawMap();
          if (!less) scroll.scrollTop = at; // not to the button at the end of the list
        }));
      }
      put(address, at(n), to + 18, width - to - 18 - 14);
      labels.push(address);
    });
    if (p.item) group.append(shape("path", { d: `M${from} ${y - 9}l9.5 16.5h-19z` }, "warning"), shape("path", { d: `M${from} ${y - 3.5}v5.5m0 2.8v.1` }, "bang"));
    else group.append(shape("circle", { cx: from, cy: y, r: 5 }, "dot"));
    svg.append(group);
    top += height;
  }
  $("map").style.height = top + "px";
  return [svg, ...labels];
}

function put(e, y, left, width) {
  e.style.top = y + "px";
  e.style.left = left + "px";
  e.style.width = width + "px";
}

function shape(tag, values, look) {
  const e = document.createElementNS("http://www.w3.org/2000/svg", tag);
  for (const [name, value] of Object.entries(values)) e.setAttribute(name, value);
  if (look) e.setAttribute("class", look);
  return e;
}

// end keeps the end of a long folder, because that says more than its start.
function end(folder) {
  return folder.length > 28 ? "…" + folder.slice(-27) : folder;
}
