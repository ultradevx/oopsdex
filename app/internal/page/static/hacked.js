// "I think I have been hacked": one question, and then one step after the other. It has no menu, because somebody who is
// scared needs only the next step. Go remembers where they are, see internal/hacked. The steps are from the handbook.
"use strict";

// What somebody can say: the name for Go, the picture, the words, and more words.
const happened = [
  ["file", "M5 3h7l3 3v11H5zM12 3v4h3", "I opened a bad file", "or a program, a crack, or something from an email"],
  ["password", "M6 9V6.5a4 4 0 0 1 8 0V9M4.5 9h11v8h-11z", "My password is stolen", "or I typed it on a wrong page"],
  ["person", "M4 4h12v9H4zM7 17h6M10 13v4", "Somebody was on my computer", "they called me, or my mouse moves by itself"],
  ["locked", "M10 3l8 14H2zM10 8v4M10 14.5v.1", "My files are locked", "and somebody wants money for them"],
  ["account", "M10 10a3.5 3.5 0 1 0 0-7 3.5 3.5 0 0 0 0 7M3.5 17c.5-3.5 3-5 6.500-5s6 1.500 6.500 5", "Somebody uses my account", "strange posts, messages or orders"],
  ["command", "M6 4h8v2H6zM5 5H4v12h12V5h-1M7 10h6M7 13h4", "I pasted a command", "because a website told me to"],
];
const wordsOf = (what) => (happened.find((h) => h[0] === what) || [])[2] || "";

let asking = false; // somebody wants to choose again
let way = null; // the guide with its steps

async function startHacked(what) {
  await ask("hacked/start?what=" + what);
  if (failed) return;
  asking = false;
  await openHacked();
}

// openHacked shows the question, or the step where somebody is.
async function openHacked() {
  const h = view.hacked;
  way = null;
  if (h.what) {
    try {
      const r = await fetch("/api/guide?" + new URLSearchParams({ id: h.guide }));
      if (r.ok) way = await r.json();
    } catch {
      return; // the program is ending
    }
  }
  go("hacked");
}

async function hackedStep(does) {
  await ask("hacked/" + does);
  if (!failed) go("hacked"); // the keyboard and a screen reader go on with the new step
}

pages.hacked = () => {
  const h = view.hacked;
  const now = !h.what || asking || !way ? "ask" : h.step >= h.steps ? "end" : "step";
  const s = now === "step" ? way.steps[h.step] : null;
  part("hacked", [now, h, way && way.id], () => {
    $("hacked-title").textContent = now === "ask" ? "What happened?" : now === "end" ? (h.left.length ? "Some steps are still open" : "You did every step") : wordsOf(h.what);
    $("hacked-text").textContent = now === "ask" ? "Stay calm, and choose what fits best. Then I show you what to do, one step at a time."
      : now === "end" ? "Look at your accounts and your bank for some weeks. Nobody can promise that everything is gone, so come back here if something is strange again."
      : "Step " + (h.step + 1) + " of " + h.steps;
    $("hacked-bar").hidden = now === "ask";
    $("hacked-bar").max = h.steps || 1;
    $("hacked-bar").value = now === "end" ? h.steps : h.step;
    $("hacked-what").hidden = now !== "ask";
    $("hacked-step").hidden = now !== "step";
    $("hacked-left").hidden = now !== "end" || !h.left.length;
    if (now === "ask") fill($("hacked-what"), happened.map(([what, d, says, more]) => choice(d, says, more, () => startHacked(what))));
    if (s) {
      $("hacked-do").textContent = s.title;
      fill($("hacked-how"), [make("p", "", ...text(s.text)), s.commands ? make("code", "box", s.commands) : null, make("div", "acts",
        button("Done, next step", "main", () => hackedStep("done?n=" + h.step)), button("I can't do this", "", () => hackedStep("done?left=true&n=" + h.step)),
        s.commands ? copier("Copy", () => ask("commands?" + new URLSearchParams({ id: way.id, n: h.step }))) : null,
        s.link ? button(s.link, "", () => ask("step?" + new URLSearchParams({ id: way.id, n: h.step }))) : null)].filter(Boolean));
      const next = way.steps[h.step + 1];
      $("hacked-next").textContent = next ? "After that: " + next.title.toLowerCase().replace(/\.$/, "") + "." : "This is the last step.";
      const picture = "phone.svg?" + h.what; // another answer is another address
      if ($("hacked-phone").getAttribute("src") !== picture) $("hacked-phone").setAttribute("src", picture);
    }
    if (now === "end") fill($("hacked-left").querySelector("ul"), h.left.map((n) => make("li", "", make("b", "", way.steps[n].title), button("Show it", "", () => hackedStep("show?n=" + n)))));
    fill($("hacked-foot"), now === "ask" ? [button("I don't know, look for me", "", lookForMe), button("Back", "", leaveHacked)]
      : now === "end" ? [button("Scan this computer", "main", lookForMe), button("Finish", "", async () => { await ask("hacked/end"); if (!failed) go("home"); })]
      : [button("Back", "", () => (h.step ? hackedStep("show?n=" + (h.step - 1)) : chooseAgain())), button("Later", "", leaveHacked)]);
    $("hacked-note").textContent = now === "ask" ? "You can't break anything here." : now === "end" ? "" : "I remember where you are, also after a restart.";
  });
};

function choice(d, says, more, does) {
  const b = button("", "", does);
  b.append(lines(d), make("span", "", make("b", "", says), make("span", "q", more)));
  return b;
}

function lines(d) {
  const svg = document.createElementNS("http://www.w3.org/2000/svg", "svg"), line = document.createElementNS("http://www.w3.org/2000/svg", "path");
  svg.setAttribute("viewBox", "0 0 20 20");
  svg.setAttribute("aria-hidden", "true");
  svg.setAttribute("class", "ic");
  line.setAttribute("d", d);
  svg.append(line);
  return svg;
}

function chooseAgain() {
  asking = true;
  go("hacked");
}

function leaveHacked() {
  asking = false;
  go("home");
}

async function lookForMe() {
  asking = false;
  await ask("scan/start");
  if (!failed) go("computer");
}

// homeHacked is the line on Home.
function homeHacked(h) {
  part("sos", h, () => {
    $("sos-title").textContent = h.what ? wordsOf(h.what) : "Is something wrong?";
    $("sos-text").textContent = !h.what ? "Check a strange message, or tell me what happened."
      : h.step < h.steps ? "You are at step " + (h.step + 1) + " of " + h.steps + "." : h.left.length ? "Some steps are still open." : "You did every step.";
    fill($("sos-acts"), h.what ? [button("Go on", "", openHacked), button("Stop", "", () => sure("Do you want to stop?", "Oopsdex forgets where you are. You can begin again at any time.", "Stop", () => ask("hacked/end")))]
      : [button("I think I have been hacked", "", openHacked), button("Is this a scam?", "", openScam), button("Ask Oopsie", "", () => go("oopsie"))]);
  });
}
