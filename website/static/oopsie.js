// The chat on the page oopsie/. It looks for the answer in handbook/oopsie/ and in the errors here in the browser (bot/match.js and
// bot/search.js). Only a question that isn't there goes to our server (bot/chat.js), where an AI answers it. Another button sends a
// message to our support. Everything goes into the page as text, also what the AI wrote: it never becomes a link or HTML.
//
// This browser keeps the chat for a day, so that it is still there after a reload, on the next page and in another tab.
import "./face.js";
import { hide } from "./hide.js";
import { matcher, worth } from "./match.js";
import { explain, prepare } from "./search.js";

const ASK = "https://mcp.oopsdex.com/ask", MAIL = "https://mcp.oopsdex.com/mail";
const SUPPORT = "support@oopsdex.com";
const LONGEST = 1000; // letters of a question for the AI
const HOME = new URL(".", import.meta.url);

const chat = document.getElementById("chat"), form = document.getElementById("ask"), field = document.getElementById("question");
const KEPT = "oopsie"; // the name in localStorage. page.js deletes an old chat under this name too
const DAY = 24 * 60 * 60 * 1000;
const MOST = 60; // lines that stay
const REMEMBERS = 8; // questions with their answers that the AI gets too. bot/chat.js takes no more
const OLD = 160; // letters of each one, except for the last two

let lines = []; // everything that both said, see says
let before = []; // the last questions with their answers, so that the AI understands "and then?"
let busy = false;

// In the small window of another page (page.js), a link opens a new tab. So the chat stays, and the page too.
const small = "window" in document.documentElement.dataset;
if (small) {
  document.head.append(Object.assign(document.createElement("base"), { target: "_blank" }));
  addEventListener("keydown", (event) => { if (event.key === "Escape") parent.postMessage("close", location.origin); });
  if (location.hash !== "#quiet") field.focus();
}

// The face next to the field, see face.js.
const face = globalThis.oopsieFace.make();
document.getElementById("face").replaceChildren(face.element);
face.mood("hi");
setInterval(() => { if (!document.hidden) face.tick(); }, 250);

function make(tag, look, ...children) {
  const element = document.createElement(tag);
  if (look) element.className = look;
  element.append(...children.filter((child) => child !== null));
  return element;
}

function button(text, does, look = "") {
  const element = make("button", look, text);
  element.type = "button";
  element.onclick = does;
  return element;
}

// link leads to a page of our website, and never to something else, also if somebody changed the saved chat.
const link = (text, page) => Object.assign(make("a", "button", text), { href: HOME + String(page).split("/").map(encodeURIComponent).join("/") });

// fill puts a text into an element, always as text. `code` in it becomes a code.
function fill(element, text) {
  for (const [at, part] of text.split("`").entries()) {
    const into = at % 2 ? element.appendChild(document.createElement("code")) : element;
    into.append(part);
  }
  return element;
}

// written draws the small part of Markdown that the handbook uses. An AI doesn't always write it like that, so every new line
// that isn't a step is a new paragraph.
function written(text) {
  const out = [];
  let steps = null;
  for (const one of text.split(/\n+/).map((line) => line.trim()).filter(Boolean)) {
    const step = /^(\d+)\. +(.*)/.exec(one);
    if (!step) {
      steps = null;
      out.push(fill(make("p"), one));
      continue;
    }
    if (!steps) out.push((steps = Object.assign(make("ol", ""), { start: Number(step[1]) })));
    steps.append(fill(make("li"), step[2]));
  }
  return out;
}

// once gets a file the first time that somebody needs it. After a problem, the next question tries it again.
function once(name, use) {
  let loading;
  return () => (loading ??= (async () => {
    const response = await fetch(new URL(name, import.meta.url), { signal: AbortSignal.timeout(20_000) });
    if (!response.ok) throw new Error(`status ${response.status}`);
    return use(await response.json());
  })().catch((error) => {
    loading = null;
    throw error;
  }));
}

const topics = once("oopsie.json", (known) => ({ ...matcher(known), byId: (id) => known.topics.find((topic) => topic.id === id) }));
// All errors are a much larger file. Somebody who was hacked must not wait for it.
const errors = once("search.json", (handbook) => {
  for (const entry of handbook.errors) entry.match = entry.match.filter(canRead); // an older browser can't read every pattern
  const ready = prepare({ errors: handbook.errors, checks: [] }).errors;
  return (text) => explain(text, ready).findings[0]?.entry;
});

function canRead(pattern) {
  try {
    return Boolean(new RegExp(pattern.replace(/^\(\?i\)/, "")));
  } catch {
    return false;
  }
}

// now shows a line that doesn't stay, like "One moment".
function now(...children) {
  const line = make("div", "line", Object.assign(make("img", "avatar"), { src: `${HOME}logo.svg`, alt: "", width: 40, height: 40 }), ...children);
  chat.append(line);
  return line;
}

// writing shows the three dots while Oopsie thinks and writes. They are always the last line.
let dots = null, since = 0;
function writing(on) {
  dots?.remove();
  dots = on ? now(make("p", "hidden", "Oopsie is writing"), make("span", "typing", make("i"), make("i"), make("i"))) : null;
  if (on) since = performance.now(), dots.scrollIntoView({ block: "nearest" });
}
const pause = (time) => (time > 0 ? new Promise((done) => setTimeout(done, time)) : null);

// varied chooses between the answers for small talk, so that Oopsie doesn't always say the same.
function varied(topic) {
  const all = [topic.answer, ...(topic.others ?? [])];
  return all[lines.filter((line) => all.includes(line.text)).length % all.length];
}

// The buttons below an answer. In a line, each one is only data.
const SUPPORT_PICK = { mail: true };
const asks = (topic) => ({ ask: topic.title });
function pick(one) {
  if (one.mail) return button("Write to support", writeMail);
  if (one.ask) return button(one.ask, () => ask(one.ask, true));
  if (one.topic) return button(one.title, () => run(async () => {
    const topic = await topicOf(one.topic);
    if (topic) await show(topic.title, topic);
  }).catch(() => {}));
  return link(one.title, one.page);
}

// draw shows a line. It is { mine } for what the person wrote. For Oopsie, it is { text } and maybe: by, a small sentence above it. picks,
// the buttons. also, more topics. doubt, the question that the AI could answer better. ai, if an AI wrote it. urgent. Each answer is
// one or more messages, see bubbles in face.js. What is urgent stays together.
function draw({ mine, text, by, picks = [], also = [], doubt, ai, urgent }) {
  if (mine !== undefined) {
    const line = make("div", "line mine", make("span", "hidden", "You: "), mine);
    chat.append(line);
    return [line];
  }
  const parts = written(text), groups = urgent ? [parts] : globalThis.oopsieFace.bubbles(parts, (part) => part.tagName === "OL");
  if (by) groups[0].unshift(make("p", "by", by));
  groups.at(-1).push(make("div", "picks", ...picks.map(pick)), ...(also.length > 0 ? [make("p", "by", "I also read about this in your message:"), make("div", "picks", ...also.map(pick))] : []),
    ...(doubt ? [make("p", "by", "Not what you mean? ", button("Ask the AI", () => run(() => askAI(doubt)), "text"))] : []), ...(ai ? [make("p", "by ai", "An AI wrote this, so it can be wrong.")] : []));
  return groups.map((group, at) => {
    const line = now(...group);
    line.classList.toggle("urgent", Boolean(urgent));
    line.classList.toggle("more", at > 0);
    return line;
  });
}

// says shows a line like somebody who thinks for a moment, and then writes one message after the other. kept is what stays, if that is
// something else.
async function says(line, kept = line) {
  if (line.mine === undefined && dots) await pause(globalThis.oopsieFace.thinks(line.urgent) - (performance.now() - since));
  lines.push(kept);
  keep(); // all of it, also if somebody leaves the page now
  const all = draw(line);
  for (const one of all.slice(1)) one.remove();
  for (const [at, one] of all.entries()) {
    if (at > 0 && dots) await pause(globalThis.oopsieFace.writes(one.textContent.length));
    one.classList.add("new"); // it comes in with a small movement, and an old one doesn't
    if (dots) dots.before(one), dots.scrollIntoView({ block: "nearest" });
    else chat.append(one);
  }
  since = performance.now();
  return all[0];
}

// ---- What this browser keeps ----

const forget = document.getElementById("forget"), hello = chat.firstElementChild;

function setBusy(is) {
  busy = forget.disabled = is; // an answer that is on its way would bring the chat back
}

function keep() {
  lines = lines.slice(-MOST);
  forget.hidden = lines.length === 0;
  try {
    if (lines.length > 0) localStorage.setItem(KEPT, JSON.stringify({ until: Date.now() + DAY, lines, before }));
    else localStorage.removeItem(KEPT);
  } catch {} // this browser keeps nothing. Then the chat is gone with the page
}

// restore shows the chat of before. elsewhere means that another tab has just changed it.
function restore(elsewhere) {
  let kept = null;
  try {
    kept = JSON.parse(localStorage.getItem(KEPT));
  } catch {}
  const fresh = kept?.until > Date.now() && Array.isArray(kept.lines) && Array.isArray(kept.before);
  lines = fresh ? kept.lines : [];
  before = fresh ? kept.before : [];
  chat.replaceChildren(hello);
  for (const line of lines) draw(line);
  forget.hidden = lines.length === 0;
  const mine = lines.at(-1)?.mine;
  if (mine !== undefined && !elsewhere) {
    now(make("p", "", "The page closed before I could answer."), make("div", "picks", button("Ask me again", () => {
      if (busy) return;
      lines.pop();
      chat.lastElementChild.remove();
      chat.lastElementChild.remove();
      ask(mine);
    })));
  }
  const last = [...chat.querySelectorAll(".mine")].at(-1);
  if (small && last) chat.scrollTop = last.offsetTop - chat.offsetTop - 14;
}
restore(false);
addEventListener("storage", (event) => {
  // null is for a browser that deletes everything of our website
  if ((event.key === KEPT || event.key === null) && !busy && !document.getElementById("letter")) restore(true);
});

forget.onclick = () => {
  if (busy) return;
  lines = [];
  before = [];
  keep();
  chat.replaceChildren(hello);
  face.serious(false);
  face.mood("hi");
  field.focus();
};

// show answers with a topic of the handbook. clear means that the question was exactly this one. Otherwise, it says what it understood.
async function show(question, topic, { clear = true, also = [] } = {}) {
  const text = varied(topic);
  remember(question, text);
  await says({ by: clear ? "" : `I understood: ${topic.title}`, text, also: also.map(asks), urgent: Boolean(topic.urgent),
    picks: [topic.page && { title: "Open the page about it", page: topic.page }, topic.do?.includes("mail") && SUPPORT_PICK].filter(Boolean),
    doubt: clear && !topic.small && worth(question) ? question : "" });
  face.serious(Boolean(topic.urgent));
  const feeling = face.moodOf(question);
  face.mood(topic.urgent ? "stress" : feeling === "stress" ? "look" : feeling || "happy");
}

function remember(question, answer) {
  before.push({ question: question.slice(0, LONGEST), answer: answer.slice(0, 600) });
  before = before.slice(-REMEMBERS);
}

// ask is for what somebody wrote, or for a button with a question.
async function ask(text, isButton = false) {
  text = text.trim();
  if (!text || busy) return;
  setBusy(true);
  field.value = "";
  face.typing("", 0);
  face.mood("think", Infinity);
  const safe = hide(text), mine = await says({ mine: safe });
  if (safe !== text) draw({ text: "I hid a password or a key in your message. Nobody needs it, and I don't either. If you wrote it to somebody else, change it." });
  writing(true);
  try {
    await answer(safe, isButton);
  } catch {
    face.mood("sad");
    await says({ text: "This didn't work. Are you offline? Try it again, or write to us.", picks: [SUPPORT_PICK] });
  }
  writing(false);
  setBusy(false);
  // On a phone, the begin of a long answer would be above the screen.
  if (mine.getBoundingClientRect().top < 0 || chat.lastElementChild.getBoundingClientRect().bottom > Math.min(innerHeight, form.getBoundingClientRect().top)) mine.scrollIntoView({ block: "start" });
}

// answer decides what to do with a message:
//   1. An error that we know → its page.
//   2. Something urgent, small talk, a button, the way to a real person, or a clear question at the beginning → the answer of the handbook.
//   3. Something urgent in a longer story → what to do first, at once. Then the AI reads the whole story.
//   4. Everything else, and a chat that goes on → the AI thinks about it, because it knows what both said. It can choose an answer of the
//      handbook. If it can't answer, the handbook does.
async function answer(text, isButton) {
  const found = (await topics()).find(text), { topic, clear, also, maybe } = found;
  // "I have an error" is a topic too, and it is never better than the error itself.
  const error = !topic || topic.id === "oopsie/dev/error" || text.includes("\n") ? (await errors())(text) : null;
  if (!topic) face.serious(false);
  if (error) {
    face.mood("happy");
    remember(text, error.title);
    await says({ text: `I know this error: ${error.title}.\n${error.why}`, picks: [{ title: "See how to fix it", page: `${error.id}/` }] });
  } else if (topic && (text.length > LONGEST || (clear && (isButton || topic.urgent || topic.small || topic.do || before.length === 0)))) {
    await show(text, topic, { clear, also });
  } else if (topic?.urgent) {
    await show(text, topic, { clear, also });
    await askAI(text, { shown: topic });
  } else if (text.length > LONGEST) {
    face.mood("wow");
    await says({ text: "This is too long for me. Is it a log? Then use the box on our start page: it finds the first real error, and the log stays in your browser. Or ask me in one or two sentences.", picks: [{ title: "Open the start page", page: "" }] });
  } else if (!worth(text)) {
    face.mood("wow");
    await says({ text: "Hm, I don't understand that. Tell me in a few words what happened." });
  } else {
    await askAI(text, { instead: topic ? () => show(text, topic, { clear, also }) : maybe.length > 0 ? () => says({ text: "Do you mean one of these?", picks: [...maybe.map(asks), SUPPORT_PICK] }) : null });
  }
}

// run does something that takes a moment, once.
async function run(does) {
  if (busy) return;
  setBusy(true);
  writing(true);
  try {
    await does();
  } finally {
    writing(false);
    setBusy(false);
  }
}

const post = (address, body) => fetch(address, { method: "POST", signal: AbortSignal.timeout(40_000), headers: { "Content-Type": "application/json" }, body: JSON.stringify(body) }).catch(() => ({ ok: false, status: 0 }));

// askAI lets the AI think about a question. shown is a topic that is there already, and instead is what to do if the AI can't answer.
async function askAI(question, { shown = null, instead = null } = {}) {
  if (!shown) face.mood("think", Infinity);
  const earlier = (shown ? before.slice(0, -1) : before).map((one, at, all) => (at < all.length - 2 ? { question: one.question.slice(0, OLD), answer: one.answer.slice(0, OLD) } : one));
  const response = await post(ASK, { question: question.slice(0, LONGEST), before: earlier, where: "web" });
  const got = response.ok ? await response.json().catch(() => null) : null;
  if (typeof got?.answer !== "string" || !got.answer) {
    if (shown) return; // the most important part is there
    if (instead) return instead();
    face.mood("sad");
    const why = { 0: "I can't reach our server. Are you offline?", 429: "Those were a lot of questions for the AI. Try it again in a minute, or tomorrow." }[response.status] ?? "The AI can't answer right now. It has a limit for each day, so try it again tomorrow.";
    await says({ text: `${why} You can also write to us.`, picks: [SUPPORT_PICK] });
    return;
  }
  const feeling = face.moodOf(question), chosen = await topicOf(got.topic);
  face.mood(globalThis.oopsieFace.moods.includes(got.mood) ? got.mood : feeling === "stress" ? "look" : feeling || "happy");
  remember(question, got.answer);
  await says({ ai: true, text: got.answer, picks: chosen && chosen !== shown ? [{ title: chosen.title, topic: chosen.id }] : [] });
}

// topicOf gives the topic that the AI chose. People wrote it, so it is better than what an AI says.
const topicOf = async (id) => (id ? (await topics()).byId(id) : undefined);

// writeMail shows the field for a message to our support.
function writeMail() {
  document.getElementById("letter")?.closest(".line").remove(); // only one at a time
  const email = Object.assign(document.createElement("input"), { type: "email", required: true, maxLength: 200, autocomplete: "email", placeholder: "name@example.com" });
  const text = Object.assign(document.createElement("textarea"), { required: true, rows: 5, minLength: 10, maxLength: 4000, placeholder: "What happened? What did you do before that?" });
  const status = make("p", "problem"), send = make("button", "", "Send");
  status.setAttribute("role", "status");
  const letter = Object.assign(make("form", "", make("label", "", make("span", "", "Your email address"), email), make("label", "", make("span", "", "Your message"), text), send, status), { id: "letter", method: "dialog" });
  letter.onsubmit = async (event) => {
    event.preventDefault();
    if (send.disabled) return;
    send.disabled = true;
    status.replaceChildren("One moment …");
    const safe = hide(text.value), response = await post(MAIL, { email: email.value, text: safe, about: "the website" });
    send.disabled = false;
    face.mood(response.ok ? "cute" : "sad");
    if (response.ok) {
      const sent = (to) => ({ text: `Sent. A real person reads it, and answers ${to}. That can take some days. We never ask you for a password or money.` });
      letter.closest(".line").remove();
      says(sent(`to ${email.value.trim()}`), sent("by email")); // the address doesn't stay in this browser
      return;
    }
    const own = `mailto:${SUPPORT}?${new URLSearchParams({ subject: "A question", body: safe }).toString().replaceAll("+", "%20")}`;
    const why = { 400: "Look at your email address and your message again.", 429: "You sent us some messages already. Try it again in a minute, or tomorrow." }[response.status] ?? "Our server can't send it right now.";
    status.replaceChildren(`${why} You can also `, Object.assign(make("a", "", "send it with your own email program"), { href: own, target: "_top" }), ` to ${SUPPORT}.`);
  };
  now(make("p", "", `Your message goes to ${SUPPORT} through our server, with your address for the answer. Passwords and keys in it are hidden.`), letter);
  email.focus();
}

form.onsubmit = (event) => {
  event.preventDefault();
  ask(field.value);
};
field.onkeydown = (event) => {
  if (event.key !== "Enter" || event.shiftKey || event.isComposing) return;
  event.preventDefault();
  ask(field.value);
};
field.oninput = () => face.typing(field.value, field.value ? (field.selectionStart % 50) / 50 : 0);
for (const one of hello.querySelectorAll("button")) one.onclick = () => ask(one.textContent, true);
