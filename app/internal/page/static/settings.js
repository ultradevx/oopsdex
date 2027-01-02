// The page Settings, and the page Buy Oopsie a tea. Their links have a name, and Go knows the address, see links in page.go.
"use strict";

pages.settings = () => {
  for (const tab of ["general", "updates", "about"]) $("settings-" + tab).hidden = tabNow.settings !== tab;
  $("startup").checked = view.startup;
  $("downloads").checked = view.downloads;
  $("weekly").checked = view.weekly;
  $("scan-weekly").checked = view.scanWeekly;
  $("disks").checked = view.asksDisks;
  $("disks-line").hidden = !view.hasDisks;
  $("copied").checked = view.looksCopied === "on";
  $("copied-line").hidden = !view.copied.has;
  $("notices-all").checked = !view.onlyWarnings;
  $("notices-warnings").checked = view.onlyWarnings;
  $("look-same").checked = view.look === "";
  $("look-light").checked = view.look === "light";
  $("look-dark").checked = view.look === "dark";
  $("menu-line").hidden = !view.menu;
  $("right-click").checked = view.menu === "on";
  $("version").textContent = view.version;
  updateSettings(view.update);
};

$("startup").onchange = (e) => ask("startup?on=" + e.target.checked);
$("downloads").onchange = (e) => ask("downloads?on=" + e.target.checked);
$("right-click").onchange = (e) => ask("menu?on=" + e.target.checked);
$("disks").onchange = (e) => ask("disks?on=" + e.target.checked);
$("copied").onchange = (e) => ask("copied?on=" + e.target.checked);
$("scan-weekly").onchange = (e) => ask("scanweekly?on=" + e.target.checked);
$("weekly").onchange = (e) => ask("weekly?on=" + e.target.checked);
$("notices-all").onchange = () => ask("notices?only=false");
$("notices-warnings").onchange = () => ask("notices?only=true");
$("look-same").onchange = () => ask("look?is=");
$("look-light").onchange = () => ask("look?is=light");
$("look-dark").onchange = () => ask("look?is=dark");

for (const link of ["privacy", "license", "report", "star", "tasks", "donate"]) $(link).onclick = () => ask("link?to=" + link);

copier("Copy the link", () => ask("copy"), $("copy"));
