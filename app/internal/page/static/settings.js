// The page Settings. Its links have a name, and Go knows the address, see links in page.go.
"use strict";

pages.settings = () => {
  $("startup").checked = view.startup;
  $("downloads").checked = view.downloads;
  $("weekly").checked = view.weekly;
  $("notices-all").checked = !view.onlyWarnings;
  $("notices-warnings").checked = view.onlyWarnings;
  $("look-same").checked = view.look === "";
  $("look-light").checked = view.look === "light";
  $("look-dark").checked = view.look === "dark";
  $("version").textContent = view.version;
};

$("startup").onchange = (e) => ask("startup?on=" + e.target.checked);
$("downloads").onchange = (e) => ask("downloads?on=" + e.target.checked);
$("weekly").onchange = (e) => ask("weekly?on=" + e.target.checked);
$("notices-all").onchange = () => ask("notices?only=false");
$("notices-warnings").onchange = () => ask("notices?only=true");
$("look-same").onchange = () => ask("look?is=");
$("look-light").onchange = () => ask("look?is=light");
$("look-dark").onchange = () => ask("look?is=dark");

for (const link of ["privacy", "license", "report", "star", "tasks", "donate"]) $(link).onclick = () => ask("link?to=" + link);

copier("Copy the link", () => ask("copy"), $("copy"));
