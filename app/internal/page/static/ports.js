// The page Ports: which programs wait for a connection, who can reach them, and how to stop one.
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
    key: "port " + p.port + (p.udp ? " udp" : "") + p.name + p.file + p.pid, sign: p.risk ? "ask" : "", name: p.name || "Another program", port: p, finds: p.file,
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
  const buttons = [...stopButtons(p), ...fireButton(p).map((b) => b.firstElementChild)];
  return [
    detailTitle(p.risk ? "ask" : "", (p.name || "Another program") + ", port " + portName(p)), ...known, ...risk,
    p.name && !p.risk ? make("p", "", "You don't need to do anything." + (p.stop && !p.stuck ? " Stop it only if you need this port for something else, or don't want the program to run." : "")) : "", ...(buttons.length ? [acts(...buttons)] : []), ...stopAdvice(p),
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
  const closes = [portName(p), ...p.also.map(String), ...p.alsoUDP.map((n) => n + " UDP")];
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
