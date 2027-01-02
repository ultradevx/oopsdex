// The guided path: what needs somebody, one thing after the other, with one question each. It is for people who don't know
// what a process or a signature is. It uses the same buttons of Go as the pages Scan, Starts by itself and Connections, so
// nothing can be done here that isn't there too. Nothing happens without a click.
"use strict";

let trail = null; // { things, at, stage, thing, knows, moved, later }
let trailFrom = "home"; // the page where somebody began

const needsSomebody = (f) => !f.weak && !f.moved;

async function findingsOf(tab) {
  const r = await fetch("/api/scan?tab=" + tab);
  return r.ok ? (await r.json()).findings : [];
}

// startPath collects everything that needs somebody: first what the watcher found, because that runs on the computer already.
// If somebody asks about one program, it is the first of all.
async function startPath(first = 0) {
  trailFrom = page === "path" ? trailFrom : page;
  const things = view.items.map((i) => ({ item: i.id, name: i.name })).sort((a, b) => (b.item === first) - (a.item === first));
  try {
    for (const tab of scanTabs) for (const f of (await findingsOf(tab)).filter(needsSomebody)) things.push({ found: f.id, tab, name: f.name });
  } catch {
    return; // the program is ending
  }
  trail = { things, at: 0, stage: "ask", thing: null, knows: 0, moved: 0, later: 0 };
  await openThing();
}

// openThing gets the newest about the thing that comes now. One that is gone in the meantime is left out.
async function openThing() {
  const t = trail;
  for (; t.at < t.things.length; t.at++) {
    t.thing = await readThing(t.things[t.at]);
    if (t.thing) break;
  }
  if (t.at >= t.things.length) t.thing = null;
  t.stage = "ask";
  calmUntil = performance.now() + calm;
  go("path");
}

// readThing waits while Go still moves the file.
async function readThing(what) {
  if (what.item) return view.items.find((i) => i.id === what.item) || null;
  for (;;) {
    let f;
    try {
      f = (await findingsOf(what.tab)).find((f) => f.id === what.found);
    } catch {
      return null;
    }
    if (!f || !f.busy) return f || null;
    await new Promise((done) => setTimeout(done, 300));
  }
}

function pathStage(name) {
  trail.stage = name;
  calmUntil = performance.now() + calm; // another answer is at the same place now, and somebody can click twice
  go("path"); // the keyboard and a screen reader go on with the new text
}

async function nextThing(how) {
  const t = trail;
  if (how) t[how]++;
  if (view.top === "answer") await ask("next");
  t.at++;
  await openThing();
}

async function knowThing() {
  const what = trail.things[trail.at];
  await ask(what.item ? "know?id=" + what.item : "found/know?id=" + what.found);
  if (!failed) pathStage("known");
}

async function moveThing() {
  const what = trail.things[trail.at];
  await ask("found/move?id=" + what.found);
  if (failed) return;
  trail.thing = (await readThing(what)) || trail.thing;
  pathStage(trail.thing.moved ? "moved" : "stays");
}

async function undoThing() {
  const what = trail.things[trail.at];
  await ask(what.item ? "undo" : "found/undo?id=" + what.found);
  if (failed) return;
  trail.thing = (await readThing(what)) || trail.thing;
  pathStage("ask");
}

async function openedThing(yes) {
  const what = trail.things[trail.at], step = trail.thing.steps.find((s) => s.guide && (s.does === "opened" || s.does === "guide"));
  await ask("found/opened?yes=" + yes + "&id=" + what.found);
  if (failed) return;
  if (!yes) return nextThing("moved");
  await nextThing("moved"); // so Back leads to the next one
  if (step) openGuide(step.guide);
  else startHacked("file");
}

const pathSigns = { yes: "M4 10.5l4 4 8-9", no: "M5 5l10 10M15 5L5 15", ask: "M7 7.500a3 3 0 1 1 4.500 2.600c-1 .6-1.500 1.200-1.500 2.400M10 15.500v.1", later: "M10 5v5l3 2M10 17a7 7 0 1 0 0-14 7 7 0 0 0 0 14", box: "M3 6h14v11H3zM3 6l2-3h10l2 3M8 10h4" };

// pathPage says what is on the page: the title, the text, more below it, the choices and the buttons at the bottom.
function pathPage() {
  const t = trail, x = t.thing;
  if (!x) return pathEnd(t);
  const name = x.name, found = x.steps ? x : null, rest = t.things.length - t.at - 1;
  const malware = found && ["malware", "unwanted"].includes(found.result), mover = found && (found.move || found.steps.some((s) => s.does === "move"));
  const skip = button(rest ? "Skip this one" : "Later", "", () => nextThing("later"));
  const where = found ? found.where : isStart(x) ? "Starts with the computer" : "Is connected to the internet";
  switch (t.stage) {
    case "ask":
      if (malware) return {
        title: name + " is malware", text: [found.about, found.calls].filter(Boolean).join(" ") || "Your antivirus program warns about it.", facts: [["Where", where]],
        choices: mover ? [[pathSigns.box, "Move it to the quarantine", "It can't start there any more. Nothing is deleted.", moveThing, true]] : [], steps: mover ? null : found, acts: [skip],
      };
      if (found && found.result === "test file") return {
        title: name + " is only a test", text: "People use this file to try if an antivirus program works. It does nothing bad.", facts: [["Where", where]],
        choices: [[pathSigns.yes, "OK, next", "You don't need to do anything.", async () => { if (found.hide) await ask("found/hide?id=" + found.id); if (!failed) nextThing("knows"); }]], acts: [],
      };
      return {
        title: "Do you know " + name + "?", text: thingWhy(x), facts: thingFacts(x, where),
        choices: [
          found && !found.know ? null : [pathSigns.yes, "Yes, I know it", "You installed it, or you need it. Then I don't ask again.", knowThing],
          [pathSigns.no, "No, I don't know it", "Then I show you what to do.", () => pathStage("unknown")],
          [pathSigns.ask, "I'm not sure", "I help you to find it out.", () => pathStage("unsure")],
        ].filter(Boolean), acts: [skip],
      };
    case "unsure":
      return {
        title: "Let's find out what " + name + " is", text: "Look at these three things. It takes a minute.",
        list: [
          ["Did you install something on that day?", "Think of a game, a printer, or a program from school or work. Often, a part of it has another name."],
          ["Where is it?", thingPlace(x, where), x.folder ? button("Show its folder", "", () => ask((found ? "found/folder?id=" : "folder?id=") + x.id)) : null],
          ["Ask somebody, or search its name", "Write the name into a search engine, or ask a person who knows computers. If this computer is from work, ask there."],
        ],
        choices: [found && !found.know ? null : [pathSigns.yes, "Now I know it", "Then I don't ask again.", knowThing], [pathSigns.no, "I still don't know it", "Then I show you the careful way.", () => pathStage("unknown")]].filter(Boolean),
        acts: [button("Back", "", () => pathStage("ask")), skip],
      };
    case "unknown":
      if (mover) return {
        title: "Then put it away", text: "In the quarantine, it can't start any more. Nothing is deleted. If something is missing after that, you bring it back with one click.",
        choices: [[pathSigns.box, "Move it to the quarantine", "This is the careful way. I recommend it.", moveThing, true], [pathSigns.later, "Leave it there for now", "I ask you again the next time.", () => nextThing("later")]], acts: [button("Back", "", () => pathStage("ask"))],
      };
      return {
        title: "Do this with " + name, text: "Oopsdex can't move this one by itself. These steps help you.", steps: found, item: found ? null : x,
        choices: [[pathSigns.yes, "I did it, next", "You can read these steps again at any time.", () => nextThing("later")]], acts: [button("Back", "", () => pathStage("ask"))],
      };
    case "known":
      return { title: "Good, I don't ask about it again", text: "You find " + name + " on the page History. There you can take it back at any time.", choices: [[pathSigns.yes, rest ? "Show me the next one" : "Finish", rest ? stillOpen(rest) : "That was the last one.", () => nextThing("knows"), true]], acts: [view.top === "answer" ? button("Undo", "", undoThing) : null] };
    case "moved":
      return {
        title: name + " can't start any more", text: "It is in the quarantine now. One more question: did you open this file before today? Then it could already do something.",
        choices: [[pathSigns.no, "No, I never opened it", rest ? "Then everything is done here. " + stillOpen(rest) : "Then everything is done here.", () => openedThing(false)], [pathSigns.yes, "Yes, I opened it", "Then some more steps are important. I show them to you.", () => openedThing(true)], [pathSigns.ask, "I don't know", "Then the careful way is better: I show you the steps.", () => openedThing(true)]],
        acts: [button("Undo", "", undoThing)],
      };
    case "stays":
      return { title: name + " is still there", text: x.note || "Oopsdex couldn't move it. Maybe another program uses it right now. Restart the computer, and try it again.", choices: [[pathSigns.box, "Try it again", "", moveThing], [pathSigns.later, "Later", "I ask you again the next time.", () => nextThing("later")]], acts: [] };
  }
}

const stillOpen = (n) => (n === 1 ? "1 thing is left." : n + " things are left.");
const thingWhy = (x) => (x.steps ? (x.reasons[0] ? x.reasons[0].why : upper(x.short) + ".") : "It " + x.says + ". " + x.why);
const thingPlace = (x, where) => (x.steps ? "It is here: " + where + "." : x.from ? "It starts from here: " + x.from + "." : "It talks to the internet right now.") + " Does the name of the folder say something to you?";
function thingFacts(x, where) {
  const more = x.steps ? x.facts.filter((f) => f.name !== "SHA-256").slice(0, 3).map((f) => [f.name, upper(f.text)]) : [];
  return [["Where", where], ...more];
}

function pathEnd(t) {
  const says = [t.knows ? "You know " + t.knows + " of them." : "", t.moved ? t.moved + (t.moved === 1 ? " is" : " are") + " in the quarantine." : "", t.later ? t.later + (t.later === 1 ? " is" : " are") + " still open, and you can look at " + (t.later === 1 ? "it" : "them") + " later." : ""].filter(Boolean).join(" ");
  const nothing = !t.things.length;
  return {
    title: nothing ? "Nothing needs you right now" : t.later ? "That's enough for now" : "You looked at everything", text: nothing ? "If something new comes, I tell you." : says + " If something new comes, I tell you.",
    choices: [[pathSigns.yes, "Back to Home", "", () => go("home"), true], t.moved ? [pathSigns.box, "Show the quarantine", "You can bring files back there, or delete them.", () => go("quarantine")] : null, t.later ? [pathSigns.later, "Look at the open ones again", "", startPath] : null].filter(Boolean), acts: [], end: true,
  };
}

pages.path = () => {
  const t = trail;
  if (!t) return;
  part("path", [t.at, t.stage, t.thing, t.things.length, view.top], () => {
    const p = pathPage(), all = t.things.length;
    $("path-title").textContent = p.title;
    $("path-text").textContent = p.text;
    $("path-count").textContent = p.end ? "" : all === 1 ? "1 thing to look at" : "Thing " + (t.at + 1) + " of " + all;
    $("path-bar").hidden = !!p.end || all < 2;
    $("path-bar").max = all || 1;
    $("path-bar").value = t.at;
    const more = [];
    if (p.facts) more.push(facts(p.facts));
    if (p.list) more.push(make("ol", "do", ...p.list.map(([title, says, does], n) => make("li", "", make("span", "number", n + 1), make("div", "", make("b", "", title), make("span", "q", says)), does ? make("span", "does", does) : null))));
    if (p.steps) more.push(make("ol", "do", ...p.steps.steps.map((s, n) => scanStep(p.steps, s, n))));
    if (p.item) more.push(...paragraphs(p.item.do), ...(p.item.gone ? [] : turner(p.item)), ...(p.item.folder ? [make("div", "acts", button("Show its folder", "", () => ask("folder?id=" + p.item.id)))] : []));
    $("path-more").hidden = !more.length;
    fill($("path-more"), more);
    fill($("path-what"), p.choices.map(([d, says, about, does, best]) => {
      const b = choice(d, says, about, does);
      if (best) b.className = "best";
      return b;
    }));
    fill($("path-foot"), [...p.acts.filter(Boolean), p.end ? null : button("Stop here", "", leavePath)].filter(Boolean));
  });
};

async function leavePath() {
  if (view.top === "answer") await ask("next");
  go(trailFrom === "path" ? "home" : trailFrom);
}
