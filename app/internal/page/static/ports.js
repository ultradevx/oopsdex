// The page Ports: which programs wait for a connection, who can reach them, and how to stop, pause or open one.
"use strict";

pages.ports = () => {
  const ports = looksAt("ports");
  const said = ports ? ports.said : "";
  part("ports-answer", said, () => {
    $("ports-answer").hidden = !said;
    $("ports-answer").replaceChildren(...(said ? [mark("info"), make("p", "", said)] : []));
  });
  const lead = "These programs wait until somebody connects to them. Most of this is normal. Oopsdex can't see whether your firewall lets others in." + (ports && ports.hidden ? " " + ports.hidden : "");
  part("ports-lead", lead, () => ($("ports-lead").textContent = lead));
  const rows = (ports ? ports.ports : []).map((p) => ({
    key: "port " + p.port + (p.udp ? " udp" : "") + p.name + p.file + p.pid, sign: p.risk ? "ask" : "", name: (p.name || "Another program") + (p.paused ? ", paused" : ""), port: p, finds: p.file + " " + p.folder,
    cells: [p.service ? upper(p.service) : "", p.open ? "Your network too" : "Only this computer", portName(p)],
  }));
  table("ports", rows, {
    best: rows.length && rows[0].port.risk ? rows[0].key : null, empty: !ports ? "Oopsdex is looking." : ports.hidden || "No program waits for a connection.",
    shows: (r) => details("ports", r && [r.port, stopping], () => portDetails(r.port)),
  });
};

// portName is the number of a port, and UDP after it for one with UDP.
const portName = (p) => p.port + (p.udp ? " UDP" : "");

function portDetails(p) {
  const known = p.name ? [] : [make("p", "", "It belongs to another user or to the system. Only an administrator can see which program it is.")];
  const risk = p.risk ? [
    make("p", "", "This is the usual port of " + p.service + ". " + p.risk + " So normally, only your own computer should reach it."),
    make("h3", "", "What to do"),
    make("p", "", "If you use it only on this computer, let it wait at the address ", make("code", "", "127.0.0.1"), ". You find this in its settings. With Docker, write the address in front of the port, like ", make("code", "", "127.0.0.1:" + p.port + ":" + p.port), ". Then start it again."),
  ] : [];
  const buttons = [...openButtons(p), ...pauseButtons(p), ...stopButtons(p), ...placeButtons(p), ...fireButton(p).map((b) => b.firstElementChild)];
  return [
    detailTitle(p.risk ? "ask" : "", (p.name || "Another program") + ", port " + portName(p)), ...known, ...risk,
    p.paused ? make("p", "", "This program is paused. It keeps its port, but answers nobody until it goes on." + (p.pause ? "" : " Oopsdex can't wake it here.")) : "",
    p.name && !p.risk && !p.paused ? make("p", "", "You don't need to do anything." + (p.stop && !p.stuck ? " Stop it only if you need this port for something else, or don't want the program to run." : "")) : "", ...(buttons.length ? [acts(...buttons)] : []), ...stopAdvice(p),
    facts([["Place", p.file], ["Number (PID)", p.pid ? String(p.pid) : ""], ["Folder", p.folder], ["Runs", p.runs], ["Address", p.address], ["Waits at", p.at], ["Who can reach it", p.open ? "This computer, and others in your network if your firewall allows it" : "Only programs on this computer"], ["Normally for", p.service && !p.risk ? upper(p.service) : ""]]),
  ];
}

// openButtons opens the address in the browser. A program that doesn't look like a web app gets a question first.
function openButtons(p) {
  if (!p.address || p.paused) return [];
  const open = (yes) => ask("ports/open?sure=" + yes + "&port=" + p.port + "&pid=" + p.pid);
  return [button("Open it", "", () => p.web ? open(false) : sure("Open " + p.address + " in your browser?",
    "This doesn't look like a web app. Your browser sends it a request, and maybe shows only an error. Mostly nothing else happens, but Oopsdex doesn't know this program. To end it, close the page in your browser.",
    "Open it", () => open(true)))];
}

const placeButtons = (p) => [
  p.udp ? null : copier("Copy the address", () => ask("ports/copy?port=" + p.port + "&pid=" + p.pid)),
  p.folder && !p.udp ? button("Show the folder", "", () => ask("ports/folder?port=" + p.port + "&pid=" + p.pid)) : null,
].filter(Boolean);

// pauseButtons freezes a program, or lets it go on. Both ask first, and say how to undo it.
function pauseButtons(p) {
  if (!p.pause || stopping === p.stop) return [];
  const ports = portsOf(p), rows = [["Program", p.file], ["Number (PID)", String(p.pid)], ["Keeps the " + (ports.length > 1 ? "ports" : "port"), ports.join(", ")]];
  if (p.paused) {
    return [button("Go on", "", () => sure("Let " + p.name + " go on?", "It runs again from exactly where it was, and answers everybody who waited. If you started it in a terminal, type fg there, so that Ctrl+C works for it again. You can pause it again at any time.", "Go on", () => pauseNow(p, false), rows))];
  }
  return [button("Pause", "", () => sure("Pause " + p.name + "?", "The program freezes, and it keeps its port and everything in its memory. Whoever asks it for something waits until it goes on. To undo it, click on “Go on”. It stays paused, also after you quit Oopsdex. Then this command wakes it in a terminal.", "Pause " + p.name, () => pauseNow(p, true), [...rows, ["To wake it", "kill -CONT " + p.pid]]))];
}

async function pauseNow(p, on) {
  await ask("ports/pause?sure=true&on=" + on + "&id=" + p.stop);
  await askAgain("ports", looks.ports);
  if (!failed) $("heard-all").textContent = looks.ports.got.said || "";
}

const portsOf = (p) => [portName(p), ...p.also.map(String), ...p.alsoUDP.map((n) => n + " UDP")];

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
  const closes = portsOf(p);
  sure((p.stuck ? "Stop " + p.name + " by force?" : "Stop " + p.name + "?"), text + data, p.stuck ? "Stop it by force" : "Stop " + p.name, () => stopNow(p), [
    ["Program", p.file], ["Number (PID)", String(p.pid)], [closes.length > 1 ? "Closes the ports" : "Closes the port", closes.join(", ")],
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
  if (p.stops === "docker") return [make("p", "", "Docker holds this port for a container. To free it, stop the container. In PowerShell or a terminal, this does it:"), make("code", "box", "docker stop $(docker ps -q --filter publish=" + p.port + (p.udp ? "/udp" : "") + ")")];
  if (p.stops === "wsl") return [make("p", "", "Windows holds this port for a program in WSL. Stop the program there.")];
  return [];
}
