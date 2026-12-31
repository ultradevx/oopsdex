// The new version: a button in the bar at the bottom, a line on Home, and a part of the settings. Go asks GitHub and
// installs, see internal/newer. Nothing is installed without a click on "Update".
"use strict";

function updateBar(u) {
  part("status-update", [u.state, u.version, u.percent], () => {
    $("status-update").hidden = !u.version;
    $("status-update").textContent = u.state === "new" ? "New version " + u.version : u.says;
  });
  $("status-update").onclick = () => { openTab("settings", "updates"); go("settings"); };
}

function updateHome(u) {
  part("home-update", [u.state, u.version, u.how, u.percent], () => {
    $("home-update").hidden = !u.version;
    if (!u.version) return;
    fill($("home-update"), [make("div", "says", make("h2", "", "Oopsdex " + u.version + " is here"), make("p", "", u.says)), make("div", "acts", ...updateActs(u, ""))]);
  });
}

// updateActs has a yellow button only in the settings: on Home, something else is more important.
function updateActs(u, look) {
  if (u.state !== "new") return [];
  return [
    button(u.how === "page" ? "Download it" : "Update", look, () => ask("update/install")),
    button("What is new", "", () => ask("link?to=news")),
    look && u.how !== "page" ? button("Download it myself", "", () => ask("link?to=install")) : null,
  ].filter(Boolean);
}

function updateSettings(u) {
  $("updates").checked = u.on;
  part("update", u, () => {
    fill($("update-says"), [mark(u.version ? "info" : u.looked && !u.failed ? "ok" : "ask"), make("span", "", u.says)]);
    fill($("update-acts"), [...updateActs(u, "main"), ...(u.state === "" && u.release ? [button("Look now", "", () => ask("update/look"))] : [])]);
  });
}

$("updates").onchange = (e) => ask("update/on?on=" + e.target.checked);
