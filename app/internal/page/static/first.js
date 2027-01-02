// The first start, in four steps. It has no menu, and "Skip" is on each step. When somebody has finished or skipped it, it
// never comes back by itself. The settings can show it again. After the last step, it asks once for a tea.
"use strict";

let stepNow = 0; // the step that somebody sees
let greeted = false; // this window has shown it already
let readCopied = false; // somebody has seen that Oopsdex looks at what they copy

const steps = [
  () => ({
    title: "Hello, I'm Oopsie",
    text: "I watch your computer, and I tell you in simple words when something is wrong.",
    rows: [
      marked("ok", "I scan", "your downloads, the programs that run, and what starts by itself"),
      marked("ok", "I explain", "which malware it is, what it does, and what to do step by step"),
      marked("ok", "I ask first", "I never move a file or change a setting without your click"),
      marked("ok", "I send nothing about you", "no account and no tracking. I only ask GitHub once a day if there is a new version, and you can turn that off"),
    ],
    note: "You can't break anything here.",
    next: "Start",
  }),
  () => {
    const [title, text] = antivirusSays(view.protection);
    return { title, text, rows: protectionRows(view.protection), note: "You can do this later too. It stays on the page Home.", next: "Next" };
  },
  () => ({
    title: view.startup ? "I start with your computer" : "May I start with your computer?",
    text: view.startup ? "You can turn this off here, or later in the settings." : "Then I also watch after a restart. If you say no, I only watch after you open me.",
    acts: view.startup
      ? [button("Next", "main", () => toStep(3)), button("Turn it off", "", () => startsByItself(false))]
      : [button("Yes, start with the computer", "main", () => startsByItself(true)), button("No", "", () => toStep(3))],
    rows: [
      marked("ok", "New programs", "I tell you when a program wants to start by itself"),
      marked(view.downloads ? "ok" : "wait", "New downloads", view.downloads ? "I look at each new program and archive" : "off, you can turn this on in the settings"),
      view.copied.has && view.looksCopied !== "off" ? marked("ok", "Dangerous commands", "I look at what you copy, and warn you if a website put a trap there. I forget it at once") : null,
      marked("ok", "Where I am", view.tray ? "near the clock, and my window stays closed" : "in the background, and my window stays closed"),
    ].filter(Boolean),
    note: "No is fine too. You can change it in the settings.",
  }),
  () => ({
    title: "Your first scan",
    text: "I look at what starts by itself, the programs that run, your downloads and your desktop. The scan only reads, and sends nothing.",
    acts: view.scan.running
      ? [button("Show the scan", "main", () => endFirst("computer"))]
      : [button("Start the scan", "main", firstScan), button("Not now", "", () => endFirst("home", true))],
    rows: [
      marked("ok", "Keep working", "it takes some minutes, and goes on when you close the window"),
      marked("ok", "If I find something", "I explain it, and you decide what happens to the file"),
      marked("ok", "If I find nothing", "stay careful: new malware is often unknown for some days"),
    ],
    note: "You can scan at any time, on the page Scan.",
  }),
];

// antivirusSays never says that it is off if nobody could see it.
function antivirusSays(p) {
  const one = p.checks.find((c) => c.id === "antivirus");
  const together = "Oopsdex works together with it. Your antivirus knows millions of viruses, and Oopsdex explains what it finds.";
  if (!p.looked) return ["Looking for your antivirus", together];
  switch (one && one.state) {
    case "on": return ["Your antivirus is on", together];
    case "old": return ["Your antivirus needs an update", "Without a new list, it doesn't know new malware. Oopsdex works together with it, and can't replace it."];
    case "off": return ["No antivirus is on", "Oopsdex works together with an antivirus, and can't replace it. Turn one on first, it is free."];
  }
  return ["I can't see your antivirus", "Oopsdex works together with it, and can't replace it. Look yourself whether one is on."];
}

pages.first = () => {
  readCopied = readCopied || (stepNow === 2 && view.copied.has);
  const s = steps[stepNow]();
  part("first-title", s.title, () => ($("first-title").textContent = s.title));
  part("first-text", s.text, () => ($("first-text").textContent = s.text));
  const found = toLookAt();
  part("first-found", found, () => {
    $("first-found").hidden = !found;
    $("first-found").replaceChildren(found === 1 ? "I found something to look at already. " : "I found " + found + " things to look at already. ", button("Show it now", "link", () => endFirst("home")));
  });
  part("first-acts", [stepNow, view.startup, view.scan.running], () => {
    $("first-acts").hidden = !s.acts;
    fill($("first-acts"), s.acts || []);
  });
  part("first-steps", stepNow, () => {
    [...$("first-steps").children].forEach((li, n) => {
      li.className = n < stepNow ? "done" : "";
      if (n === stepNow) li.setAttribute("aria-current", "step");
      else li.removeAttribute("aria-current");
    });
  });
  part("first-rows", [stepNow, stepNow === 1 && view.protection, view.downloads, view.tray, view.copied.has, view.looksCopied], () => fill($("first-rows"), s.rows));
  part("first-foot", stepNow, () => {
    const foot = [button("Skip", "link", () => endFirst("home"))];
    if (stepNow) foot.push(button("Back", "", () => toStep(stepNow - 1)));
    if (s.next) foot.push(button(s.next, "main", () => toStep(stepNow + 1)));
    $("first-note").textContent = s.note;
    fill($("first-foot"), foot);
  });
};

function toStep(n) {
  stepNow = n;
  go("first");
}

// firstStart opens the steps by itself, once in each window until somebody ends them.
function firstStart() {
  if (greeted) return;
  greeted = true;
  if (view.first) toStep(0);
}

async function startsByItself(on) {
  await ask("startup?on=" + on);
  if (!failed && page === "first") toStep(3);
}

// asks says that somebody was at the last step, so the question for a tea may come.
async function endFirst(to, asks) {
  if (view.first) await ask("first/done" + (readCopied ? "?copied=true" : ""));
  if (!asks || !(await askForTea(to))) go(to);
}

async function firstScan() {
  if (view.first) await ask("first/done" + (readCopied ? "?copied=true" : ""));
  await ask("scan/start");
  if (!failed && !(await askForTea("computer"))) go("computer");
}

// ---- A tea ----

let afterTea = "home"; // the page that comes next
const toLookAt = () => view.items.length + view.scan.count;

// askForTea comes once in the life of the app. It is never there while there is something to look at: malware asks for
// money next to a warning, and nobody should mix them up.
async function askForTea(to) {
  if (!view.tea || toLookAt() || failed) return false;
  await ask("first/tea"); // before the page, so that it never comes a second time
  if (failed || toLookAt()) return false;
  afterTea = to;
  go("tea");
  return true;
}

pages.tea = () => {
  if (toLookAt()) { // the scan has found something
    calmUntil = performance.now() + calm;
    return go(afterTea);
  }
  part("tea", view.scan.running, () => {
    $("tea-text").textContent = (view.scan.running ? "The scan is running. " : "") + "Oopsdex is free, and we build it in our free time. If you want, the next tea can be from you. Nothing depends on it.";
  });
  part("tea-acts", afterTea, () => fill($("tea-acts"), [
    button("Donate", "main", async () => { await ask("link?to=donate"); go(afterTea); }), button("Not now", "", () => go(afterTea)),
  ]));
};

$("first-again").onclick = () => toStep(0);
