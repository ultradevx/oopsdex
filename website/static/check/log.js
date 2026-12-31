// The box on the start page, for a long log: the line where the problem began, with the lines around it.
// The same code as "oopsdex cause" finds it, in the worker. Nothing leaves the browser.
import { startProgram } from "./program.js";
import { around, t } from "../texts.js";

const LONG = 40; // lines. A shorter text is searched for all errors that the handbook knows.
const SHORT = 2000; // lines. Up to here, the page can also search for them without a break.
const number = (count) => count.toLocaleString("en");
// A name from a log keeps its own direction in a sentence.
const name = (text) => `\u2068${text}\u2069`;

// isLong looks only at the beginning, because somebody can paste a very large log.
export function isLong(text, lines = LONG) {
  let at = -1;
  for (let n = 0; n < lines; n++) {
    at = text.indexOf("\n", at + 1);
    if (at < 0) return false;
  }
  return text.length > at + 1;
}

let program; // starts with the first long log, because it is big
const ask = (log) => {
  program ??= startProgram(t("It stopped. Load this page again, or try another browser."));
  return program.ask("cause", { log });
};

// Only the newest log counts. While somebody types in a long one, the ones in between are never read.
let newest = 0;
let last = Promise.resolve();
async function firstError(log) {
  const mine = ++newest;
  const before = last;
  let done;
  last = new Promise((resolve) => { done = resolve; });
  await before;
  try {
    return mine === newest ? await ask(log) : null;
  } finally {
    done();
  }
}

// readLong finds the first error in a long log, which is a text or a file. It returns what to say, the
// lines near the error and which one it is, more to say after them, the entries, and the mood of Oopsie. It
// returns null if a newer log came. text is the log if the page has it, and search and link are from page.js.
export async function readLong(log, text, search, link) {
  const found = await firstError(log);
  if (!found) return null;
  // Errors of the handbook that are somewhere in the log.
  const others = () => (isLong(text, SHORT) ? [] : search.explain(text).findings.map(({ entry }) => entry));
  if (!found.line) {
    const entries = others();
    return {
      words: [t("Read {1} lines. No error in them stopped anything.", number(found.lines)), ...(entries.length ? [" ", t("Also in this log:")] : [])],
      entries, mood: entries.length ? "similar" : "found",
    };
  }
  const where = [number(found.line), number(found.lines)];
  const words = [found.sure ? t("The problem began in line {1} of {2}.", ...where) : t("The problem probably began in line {1} of {2}.", ...where)];
  if (found.step) words.push(" ", t("It failed in the step {1}.", name(found.step)));
  const more = found.noReason ? [t("The log only says that it failed, not why. Look at the lines before it."), " "] : [];
  const known = search.entry(found.known);
  if (known) return { words, near: found.near, main: found.line, more: [...more, t("This is what it means:")], entries: [known], mood: "found" };
  const entries = others();
  more.push(...around(t("Oopsdex doesn't know this error yet, but it is the first one in this log. If you solve it, please <1>tell us how</1>, so the next person finds it here."), link));
  if (entries.length) more.push(" ", t("Also in this log:"));
  return { words, near: found.near, main: found.line, more, entries, mood: "unknown" };
}
