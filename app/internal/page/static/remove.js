// "Uninstall Oopsdex", in three steps. On Windows, the uninstaller does the same in its own window, so this page only
// opens it. What happened is in "done", see Result in internal/remove.
"use strict";

let leaving = null; // what Go knows, see View in internal/remove
let leaveStep = 0;
let leaves = {}; // what somebody chose

const inQuarantine = (n) => (n === 1 ? "1 file is in the quarantine" : n + " files are in the quarantine");
const goes = {
  app: ["The app", "it goes into the trash"],
  appimage: ["The program", "its file goes into the trash"],
  package: ["The program", "with one command, which you get at the end"],
  file: ["The program", "you delete its file at the end"],
};

const leaveSteps = [
  () => ({
    title: "Remove Oopsdex?",
    text: "After that, nobody watches your downloads and what starts by itself. Your antivirus program stays on.",
    list: ["This goes away", [
      marked("ok", ...(goes[leaving.kind] || goes.file)),
      marked("ok", "The start with the computer", "Oopsdex doesn't start by itself any more"),
      marked("ok", "What the window keeps", "its cache, and nothing of your browser"),
    ]],
    foot: [button("Cancel", "", () => go("settings")), button("Next", "main", () => toLeave(1))],
  }),
  () => {
    const files = leaving.files || leaving.unknown;
    return {
      title: leaving.unknown ? "Nobody can read the quarantine" : files ? inQuarantine(leaving.files) : "Your history and settings",
      text: leaving.unknown ? "So Oopsdex doesn't know whether files are in it, and leaves it as it is." : leaving.files === 1 ? "It was moved away because it can be dangerous. What should happen to it?" : files ? "They were moved away because they can be dangerous. What should happen to them?" : "No file is in the quarantine. What else should go away?",
      choices: true,
      foot: [button("Back", "", () => toLeave(0)), button("Uninstall", "main", leave)],
    };
  },
  () => {
    const d = leaving.done, trash = leaving.kind === "app" || leaving.kind === "appimage";
    const rows = [];
    if (d.left) rows.push(marked("ask", "The quarantine", inQuarantine(d.left) + ", in " + d.folder));
    if (d.settings) rows.push(marked("wait", "Your history and settings", "they are still here, for the next time"));
    if (d.known) rows.push(marked("wait", "The list of programs that you know", "the Oopsdex for the terminal uses it too"));
    for (const p of d.problems) rows.push(marked("bad", "This didn't work", p));
    const last = d.command
      ? ["Now remove the program", "Close Oopsdex, and type this in a terminal:", d.command, [copier("Copy it", () => ask("remove/copy"))]]
      : d.program ? ["Now delete the program", trash ? "The system didn't let Oopsdex move it into the trash. Close Oopsdex, and do it yourself:" : "Close Oopsdex, and delete this file:", d.program, [button("Show the folder", "", () => ask("remove/show"))]] : null;
    return {
      title: last ? "One step is left" : "Oopsdex is gone",
      text: last ? "Everything else that Oopsdex made is gone when you close this window." : "It is in the trash. The rest goes away when you close this window.",
      list: ["This is still here", rows],
      last,
      foot: [button("Finish", "main", () => ask("quit"))],
    };
  },
];

pages.remove = () => {
  const s = leaveSteps[leaveStep]();
  part("remove", [leaveStep, leaving], () => {
    $("remove-title").textContent = s.title;
    $("remove-text").textContent = s.text;
    [...$("remove-steps").children].forEach((li, n) => {
      li.className = n < leaveStep ? "done" : "";
      if (n === leaveStep) li.setAttribute("aria-current", "step");
      else li.removeAttribute("aria-current");
    });
    const [name, rows] = s.list || ["", []];
    $("remove-list").hidden = !rows.length;
    $("remove-list").querySelector("h2").textContent = name;
    fill($("remove-list").querySelector("ul"), rows);
    $("remove-choices").hidden = !s.choices;
    $("remove-files").hidden = !leaving.files || leaving.unknown;
    const [title, text, line, acts] = s.last || ["", "", "", []];
    $("remove-last").hidden = !s.last;
    $("remove-last").querySelector("h2").textContent = title;
    $("remove-last").querySelector("p").textContent = text;
    $("remove-command").textContent = line;
    fill($("remove-acts"), acts);
    $("remove-why").hidden = leaveStep !== 2;
    fill($("remove-foot"), s.foot);
  });
  $("remove-delete").checked = leaves.files === "delete";
  $("remove-back").checked = leaves.files === "back";
  $("remove-keep").checked = leaves.files === "keep";
  $("remove-settings").checked = leaves.settings;
  $("remove-known").checked = leaves.known;
};

function toLeave(step) {
  leaveStep = step;
  go("remove");
}

async function askLeaving() {
  try {
    leaving = await (await fetch("/api/remove")).json();
  } catch {
    // The program is ending.
  }
}

async function leave() {
  const files = leaving.unknown || !leaving.files ? "keep" : leaves.files;
  await ask("remove?sure=true&files=" + files + "&settings=" + leaves.settings + "&known=" + leaves.known);
  await askLeaving();
  if (leaving.done) return toLeave(2);
  $("remove-stay").hidden = false; // some files don't go where somebody wants. They can also stay
  drawPage();
}

$("uninstall").onclick = async () => {
  await askLeaving();
  if (!leaving) return;
  if (leaving.kind === "installer") return ask("remove/start");
  leaves = { files: "delete", settings: true, known: false };
  $("remove-stay").hidden = true;
  toLeave(leaving.done ? 2 : 0);
};
for (const files of ["delete", "back", "keep"]) $("remove-" + files).onchange = () => (leaves.files = files);
$("remove-settings").onchange = (e) => (leaves.settings = e.target.checked);
$("remove-known").onchange = (e) => (leaves.known = e.target.checked);
$("tell-why").onclick = () => ask("link?to=report");
