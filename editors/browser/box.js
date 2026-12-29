// The small window: it explains the text that somebody selected or pasted. Everything it needs is in
// the extension, and the rules in manifest.json don't let it ask any other address.
import { markdown, node } from "./markdown.js";
import { explain, prepare } from "./search.js";

const WEBSITE = "https://oopsdex.ultradevx.dev/";
const text = document.querySelector("#text");
const answer = document.querySelector("#answer");

const search = fetch("handbook.json").then((response) => response.json()).then(prepare);

// Some browsers give a selected text as one long line, and the search only reads the start of a
// line. So a long one is searched in parts, which overlap for an error at such a place.
const PART = 900;
export const parts = (value) => value.split("\n").flatMap((line) => {
  const out = [];
  for (let at = 0; at === 0 || at + PART / 2 < line.length; at += PART / 2) out.push(line.slice(at, at + PART));
  return out;
}).join("\n");

const link = (href, ...words) => node("a", { href, target: "_blank", rel: "noreferrer" }, ...words);

const body = (entry) => [
  node("h3", {}, "Cause"), markdown(entry.why),
  node("h3", {}, "Fix"), markdown(entry.fix),
  node("p", {}, link(`${WEBSITE}${entry.id}/`, "Open it on the website"),
    ...entry.links.flatMap((href) => [" · ", link(href, new URL(href).hostname)])),
];

const short = (line) => line.length > 200 ? `${line.slice(0, 200)}…` : line;

async function show() {
  const { errors, similar } = await search;
  const value = text.value;
  if (!value.trim()) return answer.replaceChildren();
  const lines = parts(value);
  const { findings } = explain(lines, errors);
  if (findings.length) {
    return answer.replaceChildren(...findings.map(({ entry, line }) =>
      node("article", {}, node("h2", {}, entry.title), node("code", { className: "found" }, short(line)), ...body(entry))));
  }
  const close = similar(lines);
  if (close.length) {
    return answer.replaceChildren(node("h2", {}, "No known error, but this looks similar:"),
      ...close.map((entry) => node("details", {}, node("summary", {}, entry.title), ...body(entry))));
  }
  answer.replaceChildren(node("h2", {}, "Oopsdex doesn't know this error yet"),
    node("p", {}, "Is the whole message there? If you solve it, please ",
      link("https://github.com/ultradevx/oopsdex/issues/new/choose", "tell us how"), ", so the next person finds it here."));
}

let wait;
text.addEventListener("input", () => {
  clearTimeout(wait);
  wait = setTimeout(show, 200);
});

// The menu opened this window, and background.js has the text for it.
if (location.search) {
  text.value = await chrome.runtime.sendMessage(location.search.slice(1));
  show();
}
