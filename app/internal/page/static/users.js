// The page Users: who can do what on this computer. Passwords are only in the windows of Windows itself.
"use strict";

let users = null, usersAsked = 0, usersGot = 0;

pages.users = async () => {
  saidBar("users");
  if (users) drawUsers(); // at once, and again if something is new
  const v = await controlled("users", (n) => (n ? (usersGot = n) : [++usersAsked, usersGot]));
  if (v) users = v;
  if (users && page === "users") drawUsers();
};

const userActions = {
  password: ["Set a password", (u) => ask("users/password?id=" + u.id)],
  administrator: ["Make an administrator", (u) => sure("Make " + u.name + " an administrator?", u.name + " can change everything on this computer then: turn off the protection, open the files of everybody, and remove you as an administrator.", "Make an administrator", () => setUser(u, "administrator"))],
  normal: ["Make a normal user", (u) => setUser(u, "normal")],
  off: ["Turn off", (u) => sure("Turn " + u.name + " off?", "Nobody can sign in as " + u.name + " then. The files stay, and you can turn it on again here.", "Turn off", () => setUser(u, "off"))],
  on: ["Turn on", (u) => setUser(u, "on")],
};
const setUser = (u, to) => ask("users/set?id=" + u.id + "&to=" + to);

function drawUsers() {
  const v = users, busy = !!view.control.busy;
  part("users-locked", v.locked, () => {
    $("users-locked").hidden = !v.locked;
    $("users-locked").textContent = v.locked;
  });
  $("users-add").hidden = !!v.locked;
  table("users", v.users.map((u) => ({ key: "user " + u.id, sign: u.mark, name: u.name, cells: [u.can, u.password, u.last], user: u })), {
    best: v.users.length ? "user " + v.users[0].id : null, empty: "Windows shows no users.",
    shows: (r) => details("users", r && [r.user, busy], () => userDetails(r.user, busy)),
  });
}

function userDetails(u, busy) {
  const first = u.actions.includes("normal") ? "normal" : u.actions.includes("password") ? "password" : "";
  const buttons = u.actions.map((a) => button(userActions[a][0], a === first ? "main" : "", () => userActions[a][1](u)));
  return [
    detailTitle(u.mark, u.title), make("p", "", u.says), facts([["Account", u.account]]),
    busy || !buttons.length ? "" : make("div", "acts", ...buttons),
    u.why ? make("p", "q", u.why) : "",
    u.actions.includes("password") ? make("p", "q", "Windows opens its own window for the password, so Oopsdex never sees it. If you set a new one for somebody else, Windows can't open what it has locked with the old one, like saved passwords.") : "",
  ].filter(Boolean);
}

$("users-add").onclick = () => ask("users/add");
