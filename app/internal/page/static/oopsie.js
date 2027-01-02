// "Ask Oopsie": the chat, in a small window over every page. It stays there when somebody goes to another page. Go has what both said, see internal/oopsie, and everything that Oopsie can do. Before Oopsie does
// something, there is a card that says what happens, what the risk is and how to undo it. Only a click on its yes, or a typed
// "yes", does it. Everything here is text, also what an AI wrote: it never becomes a link or HTML.
"use strict";

const beginnings = [
  ["I think I have been hacked", true], ["Is this message a scam?"], ["Scan my computer"], ["Show my environment variables"], ["I want to talk to a real person"], ["Tell me a joke"],
];

let chat = null, chatBusy = false;
let chatSeen = 0; // how many messages were there already. A new one comes in with a small movement
let chatSaying = ""; // what somebody has just written, until Go has it
let chatParts = Infinity; // how many messages of the last answer are there already
let pause = (time) => new Promise((done) => setTimeout(done, time));

// ---- The window ----

const chatOpen = () => !$("oopsie").hidden;

async function openChat() {
  showChat(true);
  $("oopsie-text").focus();
  if (!chat) {
    try {
      chat = await (await fetch("/api/oopsie")).json(); // Go keeps the chat until somebody quits Oopsdex
      face.mood("hi");
    } catch {
      return; // the program is ending
    }
  }
  drawChat();
}

function showChat(open) {
  $("oopsie").hidden = !open;
  for (const id of ["oopsie-open", "to-oopsie"]) $(id).setAttribute("aria-expanded", String(open));
}

const closeChat = () => showChat(false);

// leaveChat is for somebody who closes it: the keyboard goes back to the button.
function leaveChat() {
  closeChat();
  $("oopsie-open").focus();
}

$("oopsie-open").onclick = () => (chatOpen() ? leaveChat() : openChat());
$("oopsie-close").onclick = leaveChat;
$("oopsie").onkeydown = (e) => {
  if (e.key === "Escape") leaveChat();
};

// ---- The face, see face.js ----

const face = oopsieFace.make();
$("oopsie-face").replaceChildren(face.element);
setInterval(() => { if (chatOpen() && !document.hidden) face.tick(); }, 250);

// react shows how Oopsie feels about the last answer.
function react(asked) {
  const last = chat.lines.at(-1), card = last && (last.cards || []).find((c) => c.state === "done" || c.state === "failed");
  if (!last) return face.serious(false), face.mood("hi");
  face.serious(last.urgent);
  const feeling = oopsieFace.moodOf(asked || "");
  if (last.urgent) face.mood("stress");
  else if (last.ai && oopsieFace.moods.includes(last.mood)) face.mood(last.mood);
  else if (card) face.mood(card.state === "done" ? "happy" : "sad");
  else if (feeling && feeling !== "stress") face.mood(feeling);
  else if (last.send && last.send.state === "asks") face.mood("wow");
  else if (last.send && last.send.state === "failed") face.mood("sad");
  else face.mood(last.ai || last.mail === "done" ? "happy" : "look");
}

function drawChat() {
  part("oopsie", [chat, chatBusy, chatSaying, chatParts], () => {
    const last = chat.lines.at(-1);
    const all = chat.lines.flatMap((l) => chatLine(l, l === last).slice(0, l === last ? chatParts : Infinity));
    if (chatSaying) all.push(...chatLine({ you: true, text: chatSaying }));
    for (const e of all.slice(chatSeen)) e.className += " new";
    chatSeen = all.length;
    fill($("oopsie-chat"), [...(all.length ? all : [hello()]), chatBusy ? make("li", "says wait", avatar(), make("p", "only-heard", "Oopsie is writing"), make("span", "typing", make("i"), make("i"), make("i"))) : null].filter(Boolean));
    $("oopsie-each").hidden = !chat.all;
    $("oopsie-note").textContent = chat.all ? "What I don't know goes to the AI on our server now, together with this chat." : "It stays on this computer. I always ask before I send or do something.";
    $("oopsie-forget").hidden = !chat.lines.length;
    // The last question stays at the top, so that nobody has to look for the begin of a long answer.
    const asked = [...$("oopsie-chat").querySelectorAll(".you")].pop();
    $("oopsie-scroll").scrollTop = asked ? asked.offsetTop - 14 : 0;
  });
}

const avatar = () => Object.assign(make("img", "avatar"), { src: "oopsie.svg", alt: "" });

function hello() {
  return make("li", "says", avatar(), make("p", "", "Hi, I'm Oopsie! What's going on? Tell me in your own words."), make("p", "", "I answer on this computer, without the internet. Before I do something, I tell you the risk and wait for your yes. Never write a password here."),
    make("div", "acts", ...beginnings.map(([says, urgent]) => button(says, urgent ? "sos" : "", () => say(says)))));
}

// chatLine gives the messages of a line. An answer can be more than one, see bubbles in face.js, and the buttons are in the last one.
function chatLine(l, last) {
  if (l.you) return [make("li", "you", make("p", "", make("span", "only-heard", "You: "), l.text))];
  if (l.send && l.send.quiet && l.send.state !== "failed") return []; // somebody allowed it for the whole chat
  const parts = chatText(l.text), groups = l.urgent || l.send || l.mail ? [parts] : oopsieFace.bubbles(parts, (part) => (part.tagName || part.tag).toLowerCase() === "ol");
  if (l.got) groups[0].unshift(make("p", "by", "I understood: " + l.got));
  const all = groups.map((group, at) => make("li", "says" + (l.urgent ? " urgent" : "") + (at ? " more" : ""), make("span", "only-heard", "Oopsie: "), avatar(), ...group)), e = all.at(-1);
  if (l.blocks) e.append(...blocksOf(l.blocks));
  if (l.maybe && last && (l.ai || l.got)) e.append(make("p", "q", l.ai ? "People wrote more about this:" : "I also read about this in your message:"));
  if (l.maybe && last) e.append(make("div", "acts", ...l.maybe.map((title) => button(title, "", () => say(title)))));
  const offers = (l.cards || []).filter((c) => c.state === "offer" || c.state === "no"), open = (l.cards || []).filter((c) => !offers.includes(c));
  if (l.send) e.append(...sending(l));
  e.append(...open.map(cardOf));
  if (offers.length) e.append(make("div", "acts", ...offers.map((c) => button(c.title, "", () => talk("choose?id=" + c.id)))));
  if (l.mail) e.append(...letterOf(l));
  if (l.doubt && last) e.append(make("p", "q", "Not what you mean? ", button("Ask the AI", "link", () => talk("doubt?id=" + l.id))));
  if (l.ai) e.append(make("p", "by ai", "An AI wrote this, so it can be wrong."));
  return all;
}

// Steps with a number belong together, and every other new line is a new paragraph. An AI doesn't always write it like the handbook.
const chatText = (says) => paragraphs(says.replace(/\n+(?=\d+\. )/g, "\n").replace(/\n+(?=\S)(?!\d+\. )/g, "\n\n"));

// cardOf is the question before Oopsie does something, and how it went.
function cardOf(c) {
  const card = make("section", "may " + c.state);
  if (c.state === "asks") {
    card.append(make("h2", "", "May I do this? " + c.title), facts([["What I do", c.does], ["The risk", c.risk], ["Undo it", c.undo], ...(c.admin ? [["Your system asks too", "It wants a yes or the password of an administrator, in its own window. Only type it there. I never see it."]] : [])]),
      make("div", "acts", button(c.yes, "main", () => talk("answer?yes=true&id=" + c.id)), button("No", "", () => talk("answer?yes=false&id=" + c.id))));
    return card;
  }
  card.append(make("p", "state", mark({ done: "ok", failed: "bad" }[c.state] || "now"), make("span", "", make("b", "whole", c.title), " ", c.state === "busy" ? "I'm doing it …" : c.says)));
  if (c.rows && c.rows.length) card.append(facts(c.rows.map((r) => [r.name, r.value || "(empty)"])));
  else if (c.state === "done" && c.undo) card.append(make("p", "q", "Undo it: " + c.undo));
  return card;
}

// sending shows what would go to the AI.
function sending(l) {
  const s = l.send;
  const before = s.before || [];
  const more = before.length ? [make("details", "q", make("summary", "", "And what we both said before, so that it remembers it (" + before.length + ")"), ...before.map((one) => make("blockquote", "q", one.question + "\n\n" + one.answer)))] : [];
  return [make("blockquote", "", s.text), ...more, {
    asks: () => make("div", "acts", button("Yes, ask the AI", "main", () => talk("ask?yes=true&id=" + l.id)), button("Yes, for this whole chat", "", () => talk("ask?yes=true&all=true&id=" + l.id)), button("No, don't send it", "", () => talk("ask?yes=false&id=" + l.id))),
    busy: () => make("p", "q", "The AI is thinking …"), done: () => make("p", "q", "You sent this to the AI."), no: () => make("p", "q", "Nothing was sent. You can write to our support instead: type “support”."),
    failed: () => make("div", "acts", button("Try it again", "", () => talk("ask?yes=true&id=" + l.id))),
  }[s.state]()];
}

// letterOf is the field for a message to our support.
function letterOf(l) {
  if (l.mail === "done") return [make("p", "q", "You sent this message.")];
  const email = make("input", "field"), words = make("textarea", "field");
  Object.assign(email, { type: "email", id: "letter-email", maxLength: 200, placeholder: "name@example.com", value: letter.email, oninput: () => (letter.email = email.value) });
  Object.assign(words, { id: "letter-text", rows: 5, maxLength: 4000, placeholder: "What happened? What did you do before that?", value: letter.text, oninput: () => (letter.text = words.value) });
  const label = (text, field) => make("label", "", make("span", "", text), field);
  return [make("div", "letter", label("Your email address", email), label("Your message", words), make("div", "acts", button("Send", "main", sendLetter)))];
}
let letter = { email: "", text: "" }; // what somebody has written already

async function sendLetter() {
  await talk("mail", JSON.stringify(letter));
  if (!failed) letter = { email: letter.email, text: "" };
}

// talk tells Go something, and shows the answer. It is never in the address, because somebody's words are private.
async function talk(what, body = "") {
  if (chatBusy) return;
  chatBusy = true;
  const began = performance.now(), lines = chat.lines.length, speaks = ["say", "ask", "doubt"].includes(what.split("?")[0]) && !what.includes("yes=false");
  if (what === "say") chatSaying = body;
  face.mood("think", Infinity);
  drawChat();
  let to = "";
  try {
    const r = await fetch("/api/oopsie/" + what, { method: "POST", body });
    const says = await r.json();
    failed = r.ok ? null : says;
    if (r.ok) {
      const last = says.lines.at(-1);
      if (speaks && last && !last.you) await pause(Math.max(0, oopsieFace.thinks(last.urgent) - (performance.now() - began)));
      ({ page: to } = says);
      chat = { lines: says.lines, all: says.all };
      chatSaying = "";
      if (speaks && chat.lines.length > lines) { // one message after the other
        const all = chatLine(last, true);
        for (chatParts = 1; chatParts < all.length; chatParts++) {
          drawChat();
          await pause(oopsieFace.writes(all[chatParts].textContent.length));
        }
      }
    }
  } catch {
    failed = null; // the program is ending
  }
  chatParts = Infinity;
  chatSaying = "";
  chatBusy = false;
  await refresh(); // a switch or a scan can be another one now
  problem();
  drawChat();
  if (failed) face.mood("sad");
  else react(what === "say" ? body : "");
  if (to) openPage(to);
}

// openPage shows the page that somebody said yes to. Some of them have to get something first.
function openPage(to) {
  const opens = { hacked: openHacked, scam: openScam, checkup: openCheckup }[to];
  if (opens) opens();
  else go(to);
}

async function say(text) {
  if (!text.trim() || chatBusy) return;
  $("oopsie-text").value = "";
  face.typing("", 0);
  await talk("say", text);
  if (failed) $("oopsie-text").value = text;
  if (chatOpen()) $("oopsie-text").focus();
}

$("oopsie-send").onclick = () => say($("oopsie-text").value);
$("oopsie-text").onkeydown = (e) => {
  if (e.key !== "Enter" || e.shiftKey || e.isComposing) return;
  e.preventDefault();
  say($("oopsie-text").value);
};
$("oopsie-text").oninput = (e) => face.typing(e.target.value, e.target.value ? (e.target.selectionStart % 90) / 90 : 0);
$("oopsie-each").onclick = () => talk("ask-again");
$("oopsie-forget").onclick = () => sure("Forget this chat?", "Everything that we both said is gone then. Nobody can bring it back.", "Forget it", () => {
  letter = { email: "", text: "" };
  talk("forget");
});
